package userservice

import (
	"autocrud/internal/domain/users"
	"context"
	"errors"
	"log"

	"golang.org/x/crypto/bcrypt"
)

// Service - сервис для работы с пользователями
type Service struct {
	repo users.UserRepository
}

// New создает новый экземпляр сервиса
func New(repo users.UserRepository) *Service {
	return &Service{
		repo: repo,
	}
}

// Create создает нового пользователя с хешированием пароля

func (s *Service) Create(ctx context.Context, user *users.User, password string) (*users.User, error) {
	if user.Email == "" {
		return nil, errors.New("email is required")
	}
	if password == "" {
		return nil, errors.New("password is required")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user.PasswordHash = string(hashedPassword)
	user.IsActive = true // ← это точно устанавливается?

	return s.repo.Create(ctx, user)
}

// GetByEmail получает пользователя по email
func (s *Service) GetByEmail(ctx context.Context, email string) (*users.User, error) {
	if email == "" {
		return nil, errors.New("email is required")
	}

	return s.repo.GetByEmail(ctx, email)
}

// Authenticate проверяет email и пароль

func (s *Service) Authenticate(ctx context.Context, email, password string) (*users.User, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		log.Println("GetByEmail error:", err) // добавь лог
		return nil, err
	}

	log.Println("Found user:", user.Email, "IsActive:", user.IsActive) // добавь лог

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		log.Println("Password check failed:", err) // добавь лог
		return nil, errors.New("invalid credentials")
	}

	if !user.IsActive {
		return nil, errors.New("user is not active")
	}

	return user, nil
}

// Update обновляет данные пользователя
func (s *Service) Update(ctx context.Context, user *users.User) error {
	if user.ID == 0 {
		return errors.New("user id is required")
	}
	if user.Email == "" {
		return errors.New("email is required")
	}

	return s.repo.Update(ctx, user)
}

// Delete удаляет пользователя
func (s *Service) Delete(ctx context.Context, id int64) error {
	if id == 0 {
		return errors.New("user id is required")
	}

	return s.repo.Delete(ctx, id)
}

// List возвращает список пользователей
func (s *Service) List(ctx context.Context, limit, offset int) ([]*users.User, error) {
	if limit <= 0 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	return s.repo.List(ctx, limit, offset)
}
