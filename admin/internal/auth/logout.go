package auth

import (
	"fmt"
	"net/http"
)

// Logout ends this browser's session.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) error {
	sess, err := h.sessions.FromRequest(w, r, h.secure)
	if err != nil {
		return fmt.Errorf("loading session: %w", err)
	}
	if err := h.sessions.SignOut(w, sess, h.secure); err != nil {
		return fmt.Errorf("signing out: %w", err)
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
	return nil
}
