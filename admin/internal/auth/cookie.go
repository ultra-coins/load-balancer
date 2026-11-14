package auth

import (
	"errors"
	"net/http"

	"github.com/appare45/load-balancer/internal/session"
)

// cookieName is the name of the session cookie.
const cookieName = "lb_session"

// find returns the live session for this browser, or nil, and extends its TTL.
func (h *Handler) find(r *http.Request) (*session.Session, error) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return nil, nil
	}
	s, err := h.sessions.Find(c.Value)
	if errors.Is(err, session.ErrNotFound) {
		return nil, nil
	}
	return s, err
}

// findOrCreate is find, creating a session for a browser that has none.
func (h *Handler) findOrCreate(w http.ResponseWriter, r *http.Request) (*session.Session, error) {
	s, err := h.find(r)
	if err != nil {
		return nil, err
	}
	if s != nil {
		h.refreshCookie(w, r)
		return s, nil
	}
	s, value, err := h.sessions.Create()
	if err != nil {
		return nil, err
	}
	h.setCookie(w, value)
	return s, nil
}

// refreshCookie sends the cookie the request came with again, for a full TTL.
func (h *Handler) refreshCookie(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		h.setCookie(w, c.Value)
	}
}

func (h *Handler) setCookie(w http.ResponseWriter, value string) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(h.sessions.TTL().Seconds()),
	})
}

func (h *Handler) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}
