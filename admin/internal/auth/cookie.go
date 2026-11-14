package auth

import (
	"net/http"

	"github.com/appare45/load-balancer/internal/session"
)

// cookieName is the app's session cookie. It identifies the browser, not the
// user: a session exists from the first request, before anyone signs in, so
// that a login can be tied to the browser that started it.
const cookieName = "lb_session"

// load returns the session for this browser, creating one and setting the
// cookie if the request carries none or the one it carries is unknown or
// expired.
func (h *Handler) load(w http.ResponseWriter, r *http.Request) (*session.Session, error) {
	var value string
	if c, err := r.Cookie(cookieName); err == nil {
		value = c.Value
	}
	s, newValue, err := h.sessions.Load(value)
	if err != nil {
		return nil, err
	}
	if newValue != "" {
		h.setCookie(w, newValue)
	}
	return s, nil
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
