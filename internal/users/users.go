package users

import (
	"github.com/agilesprint/scrum-master/internal/models"
	"github.com/agilesprint/scrum-master/internal/services"
)

// Service wraps admin user management use cases.
type Service struct {
	*services.Service
}

func New(svc *services.Service) *Service {
	return &Service{Service: svc}
}

func (s *Service) Create(name, email, password string, role models.SystemRole) (*models.User, error) {
	return s.CreateUser(name, email, password, role)
}

func (s *Service) List() ([]models.User, error) {
	return s.ListUsers()
}
