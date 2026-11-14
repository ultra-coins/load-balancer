package auth

import (
	"fmt"
	"net/http"
)

// Logout ends this browser's session.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) error {
	sess, err := h.load(w, r)
	if err != nil {
		return fmt.Errorf("loading session: %w", err)
	}
	if err := h.sessions.SignOut(sess); err != nil {
		return fmt.Errorf("signing out: %w", err)
	}
	h.clearCookie(w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
	return nil
}
