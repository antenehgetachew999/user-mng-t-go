package service

import (
"go-clean-template-full/internal/domain"
"go-clean-template-full/internal/repository"
)

type UserService struct {
    Repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
    return &UserService{Repo: repo}
}

func (s *UserService) GetUser(id uint) (*domain.User, error) {
    return s.Repo.FindByID(id)
}

func (s *UserService) CreateUser(u *domain.User) error {
    return s.Repo.Create(u)
}
