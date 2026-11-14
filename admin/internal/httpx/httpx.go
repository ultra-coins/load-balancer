// Package httpx lets handlers return errors instead of answering them.
package httpx

import (
	"errors"
	"fmt"
	"log"
	"net/http"
)

// Error is an error the client is told about, with the status to tell it with.
// Anything that is not an Error is the server's own problem and is not shown.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return e.Message }

// Errorf returns an Error with the given status and message.
func Errorf(status int, format string, args ...any) error {
	return &Error{Status: status, Message: fmt.Sprintf(format, args...)}
}

// HandlerFunc is an http.HandlerFunc that reports failure by returning it. It
// must not have written a response when it does.
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

// Handle answers what h returns: an Error with its own status and message, and
// any other error with a logged cause and a generic 500, so what went wrong
// inside, a database error say, does not reach the browser.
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

		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}
