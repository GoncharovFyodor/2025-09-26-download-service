package handler

import (
	"fmt"
	"net/http"
)

func httpError(w http.ResponseWriter, code int, format string, args ...any) {
	writeJSON(w, code, map[string]any{
		"error":  http.StatusText(code),
		"detail": fmtSprintf(format, args...),
	})
}

func fmtSprintf(format string, args ...any) string {
	if len(args) == 0 {
		return format
	}
	return fmt.Sprintf(format, args...)
}
