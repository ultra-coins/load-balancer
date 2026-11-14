package auth

import (
	"errors"
	"net/http"

	"github.com/appare45/load-balancer/internal/session"
)

// cookieName is the app's session cookie. It identifies the browser, not the
// user: a session is made when a browser starts signing in, before anyone has
// proved who they are, so that the callback can be tied to the browser that
// started it.
const cookieName = "lb_session"

// find returns the live session for this browser, or nil if it has none. It
// never creates one. The session's life is extended on every use, so the cookie
// is sent again with it: the two expire together, after TTL without a request.
func (h *Handler) find(w http.ResponseWriter, r *http.Request) (*session.Session, error) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return nil, nil
	}
	s, err := h.sessions.Find(c.Value)
	if errors.Is(err, session.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	h.setCookie(w, c.Value)
	return s, nil
}

// findOrCreate is find, except that a browser with no session gets one. Only a
// browser starting to sign in needs it.
func (h *Handler) findOrCreate(w http.ResponseWriter, r *http.Request) (*session.Session, error) {
	s, err := h.find(w, r)
	if err != nil || s != nil {
		return s, err
	}
	s, value, err := h.sessions.Create()
	if err != nil {
		return nil, err
	}
	h.setCookie(w, value)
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
