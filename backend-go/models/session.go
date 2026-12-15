package models

// Session is a row of Wangku's own sessions table (bearer tokens and the
// wangku_session cookie), not the framework's session store.
type Session struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	CreatedAt string `json:"created_at"`
	ExpiresAt string `json:"expires_at"`
}
