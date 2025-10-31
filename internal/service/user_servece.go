package service

import (
	"ichiyoshi.co.jp/api/internal/model"
	"ichiyoshi.co.jp/api/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
 }

func (s *UserService) GetUser(id int) (*model.User, error) {
	return s.repo.GetUserByID(id)
}

func NewUserService(repo *repository.UserRepository) (*UserService, error) { return &UserService{repo: repo}, nil }
