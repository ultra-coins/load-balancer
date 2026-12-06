package auth

import (
	"errors"
	"log/slog"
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

// findCookieSession returns the live session the request's cookie names, or
// nil. A bearer session presented as a cookie is none.
func (h *Handler) findCookieSession(r *http.Request) (*session.Session, error) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return nil, nil
	}
	s, err := h.sessions.Find(c.Value)
	if errors.Is(err, session.ErrNotFound) || (err == nil && s.Scheme == session.SchemeBearer) {
		return nil, nil
	}
	return s, err
}

// keepAlive extends the session and its cookie by a TTL.
func (h *Handler) keepAlive(w http.ResponseWriter, r *http.Request, s *session.Session) error {
	if err := h.touch(r, s); err != nil {
		return err
	}
	h.refreshCookie(w, r)
	return nil
}

// touch extends the session by a TTL. A session used from a different address
// and a different browser than last time is logged.
func (h *Handler) touch(r *http.Request, s *session.Session) error {
	cl := clientOf(r)
	changed, err := h.sessions.Touch(s, cl)
	if err != nil {
		return err
	}
	if changed != nil && changed.IP != cl.IP && changed.UserAgent != cl.UserAgent {
		slog.Warn("session used from a different client", "session", logID(s.ID), "user", s.UserID,
			"ip_was", changed.IP, "ip", cl.IP, "user_agent_was", changed.UserAgent, "user_agent", cl.UserAgent)
	}
	return nil
}

// findOrCreate is findCookieSession, creating a session for a browser that has none. An
// existing session is kept alive.
func (h *Handler) findOrCreate(w http.ResponseWriter, r *http.Request) (*session.Session, error) {
	s, err := h.findCookieSession(r)
	if err != nil {
		return nil, err
	}
	if s != nil {
		return s, h.keepAlive(w, r, s)
	}
	return h.create(w, r)
}

// create stores a new session for this browser and sets its cookie.
func (h *Handler) create(w http.ResponseWriter, r *http.Request) (*session.Session, error) {
	cl := clientOf(r)
	s, value, err := h.sessions.Create(cl)
	if err != nil {
		return nil, err
	}
	slog.Info("session created", "session", logID(s.ID), "ip", cl.IP, "user_agent", cl.UserAgent)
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

// logID returns the head of a session id, enough to tell sessions apart in logs.
func logID(id string) string {
	return id[:min(8, len(id))]
}
