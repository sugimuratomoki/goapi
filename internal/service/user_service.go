package service

import (
	"ichiyoshi.co.jp/api/internal/model"
	"ichiyoshi.co.jp/api/internal/repository"
)

type UserService struct{
	repo repository.UserRepositoryInterface
}

func (us UserService) GetUser(id int) (*model.User, error) {
	return us.repo.GetUser(id)
}

func NewUserService(repo *repository.UserRepository) (*UserService, error) { return &UserService{repo: repo}, nil }
