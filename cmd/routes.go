package main

import (
	"github.com/AbhishekBadgujar/api_practices_golang/internals/handler"
	custommiddleware "github.com/AbhishekBadgujar/api_practices_golang/internals/middleware"
	"github.com/labstack/echo"
)

func registerRoutes(e *echo.Echo, h *handler.HandlerStruct) {
	// public routes — no JWT required
	e.POST("/register", h.RegisterHandler)
	e.POST("/login", h.LoginHandler)

	// protected routes — JWT required
	protected := e.Group("")
	protected.Use(custommiddleware.JWTMiddleware)

	protected.GET("/getAllUsers", h.GetAllUsersHandler)
	// protected.POST("/postUser", h.CreateUserHandler)
	protected.GET("/getUser/:uid", h.GetUserByIdHandler)
	protected.DELETE("/deleteUser/:uid", h.DeleteUserByIdHandler)
	protected.PUT("/updateUser/:uid", h.UpdateUserByIdHandler)
}
