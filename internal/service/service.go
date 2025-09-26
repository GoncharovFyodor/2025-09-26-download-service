package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gitlab.com/GoncharovFyodor/2025-09-26-download-service/internal/models"
	"gitlab.com/GoncharovFyodor/2025-09-26-download-service/internal/repo"
)

type TaskService interface {
	Start(ctx context.Context) error
	Close(ctx context.Context) error

	CreateTask(ctx context.Context, urls []string) (*models.Task, error)
	GetTasks(ctx context.Context) ([]*models.Task, error)
	GetTaskByID(ctx context.Context, id string) (*models.Task, error)
}

type taskService struct {
	repo            repo.TaskRepository
	log             chan<- string
	client          *http.Client
	baseDownloadDir string
	concurrency     int

	onceStart sync.Once
	closed    chan struct{}
	wg        sync.WaitGroup
	queue     chan string
}

func WithDownloadDir(dir string) func(*taskService) {
	return func(s *taskService) {
		s.baseDownloadDir = dir
	}
}

func WithConcurrency(c int) func(*taskService) {
	return func(s *taskService) {
		s.concurrency = c
	}
}

func NewTaskService(repo repo.TaskRepository, logChan chan<- string, opts ...func(*taskService)) *taskService {
	s := &taskService{
		repo: repo,
		log:  logChan,
		client: &http.Client{
			Timeout: 1 * time.Minute,
		},
		baseDownloadDir: "downloads",
		concurrency:     5,
		closed:          make(chan struct{}),
		queue:           make(chan string, 100),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *taskService) Start(ctx context.Context) error {
	var err error
	s.onceStart.Do(func() {
		if e := os.MkdirAll(s.baseDownloadDir, 0755); e != nil {
			err = e
			return
		}
		s.wg.Add(1)
		go s.taskWorkerLoop()

		if tasks, e := s.repo.GetAll(); e == nil {
			for _, task := range tasks {
				if task.Status == models.StatusQueued || task.Status == models.StatusInProgress {
					select {
					case s.queue <- task.ID:
					default:
						s.logMsg("очередь задач переполнена, задача %s отложена", task.ID)
					}
				}
			}
		}
	})

	return err
}

func (s *taskService) Close(ctx context.Context) error {
	close(s.closed)
	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *taskService) CreateTask(ctx context.Context, urls []string) (*models.Task, error) {
	cleaned := make([]string, 0, len(urls))
	for _, u := range urls {
		u = strings.TrimSpace(u)
		if u == "" {
			continue
		}
		if _, err := url.ParseRequestURI(u); err != nil {
			return nil, fmt.Errorf("неверный url: %s", u)
		}
		cleaned = append(cleaned, u)
	}
	if len(cleaned) == 0 {
		return nil, errors.New("не указаны url")
	}

	id := generateID()
	now := time.Now()
	task := &models.Task{
		ID:        id,
		Status:    models.StatusQueued,
		CreatedAt: now,
		URLs:      cleaned,
		Files:     make([]models.DownloadedFile, len(cleaned)),
	}
	if err := s.repo.Create(task); err != nil {
		return nil, err
	}

	select {
	case s.queue <- id:
	default:
		s.logMsg("очередь задач переполнена, выполнение задача %s будет продолжено после перезапуска", id)
	}
	return task, nil
}

func (s *taskService) GetTasks(ctx context.Context) ([]*models.Task, error) {
	return s.repo.GetAll()
}

func (s *taskService) GetTaskByID(ctx context.Context, id string) (*models.Task, error) {
	return s.repo.GetByID(id)
}

func (s *taskService) taskWorkerLoop() {
	defer s.wg.Done()
	for {
		select {
		case <-s.closed:
			return
		case id := <-s.queue:
			if id == "" {
				continue
			}
			s.processTask(id)
		}
	}
}

func (s *taskService) processTask(id string) {
	task, err := s.repo.GetByID(id)
	if err != nil {
		s.logMsg("task %s not found: %v", id, err)
		return
	}
	task.Status = models.StatusInProgress
	task.Error = ""
	task.CompletedAt = nil
	_ = s.repo.Update(task)

	dir := filepath.Join(s.baseDownloadDir, task.ID)
	if err = os.MkdirAll(dir, 0755); err != nil {
		task.Status = models.StatusFailed
		task.Error = fmt.Sprintf("не удалось выполнить mkdir: %v", err)
		_ = s.repo.Update(task)
		s.logMsg("задаче %s не удалось выполнить mkdir: %v", id, err)
		return
	}

	type job struct {
		idx int
		url string
	}
	jobsChan := make(chan job)
	var wg sync.WaitGroup
	var mu sync.Mutex

	workers := s.concurrency
	if workers < 1 {
		workers = 1
	}
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for j := range jobsChan {
				df := s.downloadFile(task.ID, dir, j.url)
				mu.Lock()
				task.Files[j.idx] = df
				_ = s.repo.Update(task)
				mu.Unlock()
			}
		}()
	}
	for i, u := range task.URLs {
		jobsChan <- job{idx: i, url: u}
	}
	close(jobsChan)
	wg.Wait()

	var hasErr bool
	for _, f := range task.Files {
		if f.Error != "" {
			hasErr = true
			break
		}
	}
	now := time.Now()
	task.CompletedAt = &now
	if hasErr {
		task.Status = models.StatusFailed
	} else {
		task.Status = models.StatusCompleted
	}
	_ = s.repo.Update(task)
}

func (s *taskService) downloadFile(taskID, dir, url string) models.DownloadedFile {
	s.logMsg("задача %s загружается: %s", taskID, url)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return models.DownloadedFile{URL: url, Error: err.Error()}
	}
	req.Header.Set("User-Agent", "DownloadService/1.0")

	resp, err := s.client.Do(req)
	if err != nil {
		return models.DownloadedFile{URL: url, Error: err.Error()}
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return models.DownloadedFile{URL: url, Error: fmt.Sprintf("http status %d", resp.StatusCode)}
	}

	filename := filenameFromURL(url)
	if cd := resp.Header.Get("Content-Disposition"); cd != "" {
		if _, params, err := mime.ParseMediaType(cd); err == nil {
			if fn, ok := params["filename"]; ok && fn != "" {
				filename = sanitizeFilename(fn)
			}
		}
	}
	outPath := filepath.Join(dir, filename)
	outPath = uniquePath(outPath)

	f, err := os.Create(outPath)
	if err != nil {
		return models.DownloadedFile{URL: url, Error: err.Error()}
	}
	defer f.Close()

	n, err := io.Copy(f, resp.Body)
	if err != nil {
		return models.DownloadedFile{URL: url, Error: err.Error()}
	}

	df := models.DownloadedFile{
		URL:      url,
		Path:     outPath,
		Bytes:    n,
		Filename: filepath.Base(outPath),
	}
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		df.MimeType = ct
	}
	s.logMsg("задача %s загружена: %s -> %s (%d байт)", taskID, url, outPath, n)
	return df
}

func (s *taskService) logMsg(format string, args ...any) {
	select {
	case s.log <- fmt.Sprintf(format, args...):
	default:
	}
}

func generateID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

func filenameFromURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return generateID()
	}
	name := filepath.Base(parsed.Path)
	if name == "." || name == "/" || name == "" {
		return generateID()
	}
	return sanitizeFilename(name)
}

func sanitizeFilename(name string) string {
	name = strings.TrimSpace(name)
	replacer := strings.NewReplacer(
		"\\", "_", "/", "_", ":", "-", "*", "_", "?", "", "\"", "'", "<", "(", ">", ")", "|", "_",
	)
	name = replacer.Replace(name)
	if name == "" {
		name = generateID()
	}
	return name
}

func uniquePath(path string) string {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return path
	}
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(filepath.Base(path), ext)
	dir := filepath.Dir(path)
	for i := 1; i < 1000000; i++ {
		candidate := filepath.Join(dir, fmt.Sprintf("%s(%d)%s", base, i, ext))
		if _, err := os.Stat(candidate); errors.Is(err, os.ErrNotExist) {
			return candidate
		}
	}
	return fmt.Sprintf("%s-%s", path, generateID())
}
