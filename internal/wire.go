//go:build wireinject
// +build wireinject

package internal

import (
	"github.com/google/wire"
	"github.com/mohammad_ariqat/go-rest-api/internal/config"
	"github.com/mohammad_ariqat/go-rest-api/internal/controller"
	"github.com/mohammad_ariqat/go-rest-api/internal/dao"
	"github.com/mohammad_ariqat/go-rest-api/internal/service"
)

func InitializeUserController() *controller.UserController {
	wire.Build(
		config.NewDB,
		dao.NewUserDAO,
		service.NewUserService,
		controller.NewUserController,
	)
	return nil
}
