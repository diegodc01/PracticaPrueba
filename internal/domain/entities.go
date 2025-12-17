package domain

type GenericResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type PostRequest struct {
	Name     string `json:"username" validate:"required"`
	Lastname string `json:"lastname" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
}

type PostResponse struct {
	Message string `json:"message"`
	Email   string `json:"email" validate:"required,email"`
}

type Error struct {
	Message string `json:"message"`
	Code    string `json:"code"`
}
