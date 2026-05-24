package repository

import (
	"LibraryManagementSystem/core/conf"
	"LibraryManagementSystem/core/log"
	"LibraryManagementSystem/pkg/model"

	"github.com/ZSLTChenXiYin/MyGO/repository"
)

var (
	repo *repository.Repository
)

func Init() error {
	repo = repository.NewRepository()

	tables := []any{
		&model.User{},
		&model.EmailCaptcha{},
		&model.Book{},
		&model.Borrow{},
	}

	err := repo.Init(conf.Conf(), log.GormLogger(), tables, nil)
	if err != nil {
		return err
	}

	return nil
}
