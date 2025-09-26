package repo

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"gitlab.com/GoncharovFyodor/2025-09-26-download-service/internal/errors"
	"gitlab.com/GoncharovFyodor/2025-09-26-download-service/internal/models"
)

type TaskRepository interface {
	Create(t *models.Task) error
	GetAll() ([]*models.Task, error)
	GetByID(id string) (*models.Task, error)
	Update(t *models.Task) error
}

type fileRepo struct {
	mu     sync.RWMutex
	path   string
	index  map[string]*models.Task
	append *os.File
}

type record struct {
	Task *models.Task `json:"task"`
}

func NewTaskRepository(path string) (TaskRepository, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_RDWR, 0644)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	idx := make(map[string]*models.Task)
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		recBytes := scan.Bytes()
		var rec record
		if err = json.Unmarshal(recBytes, &rec); err != nil {
			continue
		}
		idx[rec.Task.ID] = rec.Task
	}
	if err = scan.Err(); err != nil {
		return nil, err
	}

	appendFile, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	return &fileRepo{
		mu:     sync.RWMutex{},
		path:   path,
		index:  idx,
		append: appendFile,
	}, nil
}

func (r *fileRepo) Create(t *models.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.index[t.ID]; ok {
		return errors.ErrTaskAlreadyExists
	}
	r.index[t.ID] = t
	return r.appendRecord(t)
}

func (r *fileRepo) GetAll() ([]*models.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var tasks []*models.Task
	for _, t := range r.index {
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func (r *fileRepo) GetByID(id string) (*models.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.index[id]
	if !ok {
		return nil, errors.ErrNotFound
	}
	return t, nil
}

func (r *fileRepo) Update(t *models.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.index[t.ID]; !ok {
		return errors.ErrNotFound
	}
	r.index[t.ID] = t
	return r.appendRecord(t)
}

func (r *fileRepo) appendRecord(t *models.Task) error {
	rec := record{Task: t}
	recBytes, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	if _, err = r.append.Write(append(recBytes, '\n')); err != nil {
		return err
	}
	if err = r.append.Sync(); err != nil {
		return fmt.Errorf("fsync: %w", err)
	}

	return nil
}
