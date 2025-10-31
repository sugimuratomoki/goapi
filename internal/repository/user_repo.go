package repository

import (
	"ichiyoshi.co.jp/api/internal/model"
)

type UserRepository struct { }

func (r *UserRepository) GetUserByID(id int) (*model.User, error) {
	user := model.User{
		Id: id,
		Name: "test",
	}
	return &user, nil;
}

func NewUserRepository() (*UserRepository, error) {  return &UserRepository{}, nil }
