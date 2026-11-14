package auth

import (
	"errors"
	"log"
	"net/http"

	"github.com/appare45/load-balancer/internal/client"
	"github.com/appare45/load-balancer/internal/session"
)

// cookieName is the name of the session cookie.
const cookieName = "lb_session"

// clientOf returns the address and browser a request came from.
func clientOf(r *http.Request) session.Client {
	c := client.From(r)
	return session.Client{IP: c.IP, UserAgent: c.UserAgent}
}

// find returns the live session for this browser, or nil, and extends its TTL.
// A session used from a different address or browser than last time is logged.
func (h *Handler) find(r *http.Request) (*session.Session, error) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return nil, nil
	}
	cl := clientOf(r)
	s, changed, err := h.sessions.Find(c.Value, cl)
	if errors.Is(err, session.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if changed != nil {
		log.Printf("session used from a different client: session=%.8s subject=%q ip=%q->%q user_agent=%q->%q",
			s.ID, s.Subject, changed.IP, cl.IP, changed.UserAgent, cl.UserAgent)
	}
	return s, nil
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
	s, value, err := h.sessions.Create(clientOf(r))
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
