package controller

import (
	"fmt"
	"net"
	"tcpserver/config"
	"tcpserver/internal/repository"
	"tcpserver/internal/server"
	"tcpserver/internal/service"
)

type Controller struct {
	userService service.UserService
	server      server.Server
}

func (c *Controller) handler(conn net.Conn) {
	fmt.Println("123")
}

func Start() (Controller, error) {
	maincfg := config.LoadMainConfig()
	repositorycfg := config.LoadRepositoryConfig()

	db := repository.ConnectToSql(repositorycfg)

	repository := repository.NewPostgresUserRepository(db)

	userservice := service.NewUserService(repository)

	controller := Controller{
		userService: *userservice,
	}

	server, err := server.StartServer(maincfg, controller.handler)

	if err != nil {
		return Controller{}, err
	}

	controller.server = server

	return controller, nil
}
