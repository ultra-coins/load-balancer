package auth

import (
	"fmt"
	"net/http"
)

// Logout ends this browser's session, if any, and clears the cookie.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) error {
	sess, err := h.findCookieSession(r)
	if err != nil {
		return fmt.Errorf("loading session: %w", err)
	}
	if sess != nil {
		if err := h.sessions.SignOut(sess.ID); err != nil {
			return fmt.Errorf("signing out: %w", err)
		}
	}
	h.clearCookie(w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
	return nil
}
