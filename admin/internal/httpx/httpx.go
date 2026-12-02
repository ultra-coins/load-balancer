// Package httpx lets handlers return errors instead of answering them.
package httpx

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
)

// Error is an error reported to the client with an HTTP status.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return e.Message }

// Errorf returns an Error with the given status and message.
func Errorf(status int, format string, args ...any) error {
	return &Error{Status: status, Message: fmt.Sprintf(format, args...)}
}

// HandlerFunc is an http.HandlerFunc that returns an error.
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

// Handle writes the response for what h returns: an Error with its status and
// message, and any other error as a logged 500.
func Handle(h HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := h(w, r)
		if err == nil {
			return
		}

		if e, ok := errors.AsType[*Error](err); ok {
			http.Error(w, e.Message, e.Status)
			return
		}

		slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}
