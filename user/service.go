package user

import (
	"errors"
	"net/mail"
	"strings"
)

type Service interface {
	RegisterUser(dto CreateUserDTO) (*User, error)
	GetUser(id int64) (*User, error)
	ListUsers() ([]User, error)
	DeleteUser(id int64) error
}

type userService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &userService{repo: repo}
}

func (s *userService) RegisterUser(dto CreateUserDTO) (*User, error) {
	dto.Name = strings.TrimSpace(dto.Name)
	dto.Email = strings.TrimSpace(strings.ToLower(dto.Email))

	if len(dto.Name) < 2 {
		return nil, errors.New("name must be at least 2 characters long")
	}

	if _, err := mail.ParseAddress(dto.Email); err != nil {
		return nil, errors.New("invalid email address format")
	}

	return s.repo.Create(dto)
}

func (s *userService) GetUser(id int64) (*User, error) {
	if id <= 0 {
		return nil, errors.New("invalid user ID")
	}
	return s.repo.GetByID(id)
}

func (s *userService) ListUsers() ([]User, error) {
	return s.repo.GetAll()
}

func (s *userService) DeleteUser(id int64) error {
	if id <= 0 {
		return errors.New("invalid user ID")
	}
	deleted, err := s.repo.Delete(id)
	if err != nil {
		return err
	}
	if !deleted {
		return errors.New("user not found")
	}
	return nil
}