package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"zifiti/internal/config"
)

// AuthHandler handles login/logout (converted from DMMZfship::shipValidateLogin, enterLogin, shipLogout).
type AuthHandler struct {
	cfg *config.Config
}

// NewAuthHandler creates an auth handler.
func NewAuthHandler(cfg *config.Config) *AuthHandler {
	return &AuthHandler{cfg: cfg}
}

// LoginRequest matches C++ _cgiVars USERNAME, PASSWORD.
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse matches session vars ZFSHIP_ACC_ID, ZFSHIP_FULL_NAME, ZFSHIP_EMAIL.
type LoginResponse struct {
	OK       bool   `json:"ok"`
	AccID    string `json:"acc_id,omitempty"`
	FullName string `json:"full_name,omitempty"`
	Email    string `json:"email,omitempty"`
	Error    string `json:"error,omitempty"`
}

// ValidateLogin (act=validateLogin) - validates credentials and returns session info.
func (h *AuthHandler) ValidateLogin(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, LoginResponse{OK: false, Error: "Invalid request"})
		return
	}

	username := strings.TrimSpace(strings.ToLower(req.Username))
	password := strings.TrimSpace(req.Password)

	if username == "" {
		writeJSON(w, http.StatusBadRequest, LoginResponse{OK: false, Error: "User Name is required."})
		return
	}
	if password == "" {
		writeJSON(w, http.StatusBadRequest, LoginResponse{OK: false, Error: "Password is required."})
		return
	}

	// Check ZFSHIP_LOGINS allowlist (from conf)
	if h.cfg.ZFShipLogins != "" && !strings.Contains(h.cfg.ZFShipLogins, username) {
		writeJSON(w, http.StatusUnauthorized, LoginResponse{OK: false, Error: "Not Authorized."})
		return
	}

	// TODO: replace with DB lookup on ACCOUNT (EMAIL, PASSWORD) when DSN is set
	// For now accept a placeholder for conversion parity
	accID, fullName, email, ok := h.validateAgainstDB(username, password)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, LoginResponse{OK: false, Error: "Username / Password not valid."})
		return
	}

	writeJSON(w, http.StatusOK, LoginResponse{
		OK: true, AccID: accID, FullName: fullName, Email: email,
	})
}

// validateAgainstDB would run: select * from ACCOUNT where EMAIL = :EMAIL and PASSWORD = :PASSWORD
// Stub until DB is connected.
func (h *AuthHandler) validateAgainstDB(email, password string) (accID, fullName, emailOut string, ok bool) {
	if h.cfg.DSN == "" {
		// No DB: allow dev login for conversion testing
		if password != "" {
			return "1", "ZiFiti User", email, true
		}
		return "", "", "", false
	}
	// TODO: db.QueryRow("SELECT ACC_ID, FULL_NAME, EMAIL FROM ACCOUNT WHERE EMAIL = $1 AND PASSWORD = $2", email, password)
	return "", "", "", false
}

// Logout (act=logout) - clears session and redirects to login.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// Clear cookie/session in real impl
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
