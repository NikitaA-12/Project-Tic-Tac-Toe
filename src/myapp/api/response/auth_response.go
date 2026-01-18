package response

type AuthResponse struct {
	UserID  string `json:"user_id,omitempty"`
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Token   string `json:"token,omitempty"`
}

type SignInResponse struct {
	UserID string `json:"user_id"`
	Token  string `json:"token"`
}
