package repository

import (
	"ichiyoshi.co.jp/api/internal/model"
)

type UserRepositoryInterface interface {
	GetUser(id int) (*model.User, error)
}

type UserRepository struct {}

func (ur UserRepository) GetUser(id int) (*model.User, error) {
  return &model.User{
		Id: id,
		Name: "sample",
		Age: 27,
	}, nil
}

func NewUserRepository() (*UserRepository, error) { return &UserRepository{}, nil }
