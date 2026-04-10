package users

import (
    "errors"

    "golang.org/x/crypto/bcrypt"
    "github.com/benmunyasya/taskmanager/internal/users/model"
    "github.com/benmunyasya/taskmanager/internal/users/outbound"
)

// Service struct holds the user repository dependency.
type Service struct {
    repo outbound.Repository
}

// Constructor function: idiomatic Go uses "NewX" naming.
func NewService(r outbound.Repository) *Service {
    return &Service{repo: r}
}

// Register creates a new user with a hashed password.
func (s *Service) Register(username, password string) (model.User, error) {
    // Check if user already exists
    _, err := s.repo.FindByUsername(username)
    if err == nil {
        return model.User{}, errors.New("username already taken")
    }

    // Hash password
    hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return model.User{}, err
    }

    user := model.User{
        Username: username,
        Password_hash: string(hash),
    }

    return s.repo.Save(user)
}

// Authenticate verifies username and password.
func (s *Service) Authenticate(username, password string) (model.User, error) {
    user, err := s.repo.FindByUsername(username)
    if err != nil {
        return model.User{}, errors.New("user not found")
    }

    // Compare hashed password
    if bcrypt.CompareHashAndPassword([]byte(user.Password_hash), []byte(password)) != nil {
        return model.User{}, errors.New("invalid credentials")
    }

    return user, nil
}
