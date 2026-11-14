package auth

import (
	"fmt"
	"net/http"
)

// Logout ends this browser's session, if it has one, and clears the cookie
// either way: signing out when there is nothing to sign out of, after the
// session has expired say, is not an error. A session that never got past
// /login is ended too.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) error {
	sess, err := h.find(r)
	if err != nil {
		return fmt.Errorf("loading session: %w", err)
	}
	if sess != nil {
		if err := h.sessions.SignOut(sess); err != nil {
			return fmt.Errorf("signing out: %w", err)
		}
	}
	h.clearCookie(w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
	return nil
}
