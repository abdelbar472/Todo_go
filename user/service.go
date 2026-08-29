package user

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"net/mail"
	"strings"

	"my-project/auth"
)

type Service interface {
	RegisterUser(dto CreateUserDTO) (*User, error)
	Signup(dto CreateUserDTO) (*User, string, error)
	Login(email, password string) (string, error)
	GetUser(id int64) (*User, error)
	ListUsers() ([]User, error)
	DeleteUser(id int64) error
}

type userService struct {
	repo      Repository
	jwtSecret string
}

func NewService(repo Repository, jwtSecret string) Service {
	return &userService{repo: repo, jwtSecret: jwtSecret}
}

func hashPassword(email, password string) string {
	sum := sha256.Sum256([]byte(email + ":" + password))
	return hex.EncodeToString(sum[:])
}

func (s *userService) RegisterUser(dto CreateUserDTO) (*User, error) {
	dto.Name = strings.TrimSpace(dto.Name)
	dto.Email = strings.TrimSpace(strings.ToLower(dto.Email))
	dto.Password = strings.TrimSpace(dto.Password)

	if len(dto.Name) < 2 {
		return nil, errors.New("name must be at least 2 characters long")
	}

	if _, err := mail.ParseAddress(dto.Email); err != nil {
		return nil, errors.New("invalid email address format")
	}

	if len(dto.Password) < 6 {
		return nil, errors.New("password must be at least 6 characters long")
	}

	dto.Password = hashPassword(dto.Email, dto.Password)
	return s.repo.Create(dto)
}

func (s *userService) Signup(dto CreateUserDTO) (*User, string, error) {
	user, err := s.RegisterUser(dto)
	if err != nil {
		return nil, "", err
	}

	token, err := auth.GenerateToken(user.ID, user.Email, s.jwtSecret)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

func (s *userService) Login(email, password string) (string, error) {
	email = strings.TrimSpace(strings.ToLower(email))

	user, err := s.repo.GetByEmail(email)
	if err != nil {
		log.Printf("[login] failed, user %q not found: %v", email, err)
		return "", errors.New("invalid credentials")
	}

	if hashPassword(email, password) != user.Password {
		log.Printf("[login] failed, password mismatch for user %q (ID=%d)", user.Email, user.ID)
		return "", errors.New("invalid credentials")
	}

	return auth.GenerateToken(user.ID, user.Email, s.jwtSecret)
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