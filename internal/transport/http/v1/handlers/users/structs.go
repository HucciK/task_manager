package users

import "task_manager/internal/core"

type registerRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type registerResponse struct {
	Success      bool       `json:"success"`
	User         *core.User `json:"user,omitempty"`
	AccessToken  string     `json:"access_token"`
	ErrorMessage string     `json:"error_message,omitempty"`
}
type loginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type loginResponse struct {
	Success      bool       `json:"success"`
	User         *core.User `json:"user,omitempty"`
	AccessToken  string     `json:"access_token,omitempty"`
	ErrorMessage string     `json:"error_message,omitempty"`
}
