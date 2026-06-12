package main

import (
	"github.com/AbhishekBadgujar/api_practices_golang/internals/handler"
	"github.com/labstack/echo"
)

func registerRoutes(e *echo.Echo, h *handler.HandlerStruct) {
	e.GET("/getAllUsers", h.GetAllUsersHandler)
	e.POST("/postUser", h.CreateUserHandler)
	e.GET("/getUser/:uid", h.GetUserByIdHandler)
	e.DELETE("/deleteUser/:uid", h.DeleteUserByIdHandler)
	e.PUT("/updateUser/:uid", h.UpdateUserByIdHandler)
}
