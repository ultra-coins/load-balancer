package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/appare45/load-balancer/internal/session"
)

// cookieName is the app's session cookie. It identifies the browser, not the
// user: a session is made when a browser starts signing in, before anyone has
// proved who they are, so that the callback can be tied to the browser that
// started it.
const cookieName = "lb_session"

// find returns the live session for this browser, or nil if it has none. It
// never creates one, and it does not touch the cookie: the session's life is
// extended on every use, and a handler that leaves the cookie alone sends it
// again with refreshCookie so that the two expire together.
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

// findOrCreate is find, except that a browser with no session gets one. Only a
// browser starting to sign in needs it.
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
	setSessionCookie(w, &http.Cookie{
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
	setSessionCookie(w, &http.Cookie{
		Name:     cookieName,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

// setSessionCookie sets c as the one session cookie of the response, dropping
// any that an earlier step set. The last word wins, so the response says it
// once instead of relying on the order of its headers.
func setSessionCookie(w http.ResponseWriter, c *http.Cookie) {
	header := w.Header()
	prefix := cookieName + "="
	var kept []string
	for _, v := range header.Values("Set-Cookie") {
		if !strings.HasPrefix(v, prefix) {
			kept = append(kept, v)
		}
	}
	header.Del("Set-Cookie")
	for _, v := range kept {
		header.Add("Set-Cookie", v)
	}
	http.SetCookie(w, c)
}
