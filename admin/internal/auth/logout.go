package auth

import (
	"fmt"
	"net/http"
)

// Logout ends this browser's session. It is for signed-in browsers only, so it
// goes behind RequireSignIn.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) error {
	sess := sessionFrom(r.Context())
	if err := h.sessions.SignOut(sess); err != nil {
		return fmt.Errorf("signing out: %w", err)
	}
	h.clearCookie(w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
	return nil
}
