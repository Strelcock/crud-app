package server

type GetRequest struct {
	Id string `json:"id"`
}

type CreateRequest struct {
	Id    string `json:"id"`
	Name  string `json:"name"`
	Image string `json:"image"`
}

type UpdateRequest struct {
	Name  string `json:"name"`
	Image string `json:"image"`
}

// CreateUserRequest - запрос на создание пользователя
type CreateUserRequest struct {
	Email    string  `json:"email"`
	Password string  `json:"password"`
	FullName *string `json:"full_name,omitempty"`
	Phone    *string `json:"phone,omitempty"`
	Role     string  `json:"role"`
}

// UpdateUserRequest - запрос на обновление пользователя
type UpdateUserRequest struct {
	ID       int64   `json:"id"`
	Email    string  `json:"email"`
	FullName *string `json:"full_name,omitempty"`
	Phone    *string `json:"phone,omitempty"`
	Role     string  `json:"role"`
	IsActive bool    `json:"is_active"`
}

// LoginRequest - запрос на аутентификацию
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// ListUsersRequest - параметры для списка пользователей
type ListUsersRequest struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}
