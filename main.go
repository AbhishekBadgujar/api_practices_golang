package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"
	"unicode"

	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"
)

type userData struct {
	Name string `json:"name"`
	Uid  string `json:"uid"`
	Age  int    `json:"age"`
}

var UserDB = []userData{{Name: "Aditya", Uid: "002", Age: 26}}

// validateUserData checks that all fields are well-formed.
// Returns a human-readable error message and false when validation fails.
func validateUserData(u userData) (string, bool) {
	name := strings.TrimSpace(u.Name)
	uid := strings.TrimSpace(u.Uid)

	if name == "" {
		return "name is required", false
	}
	if len(name) < 2 || len(name) > 50 {
		return "name must be between 2 and 50 characters", false
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsSpace(r) {
			return "name must contain only letters and spaces", false
		}
	}

	if uid == "" {
		return "uid is required", false
	}
	if len(uid) < 2 || len(uid) > 20 {
		return "uid must be between 2 and 20 characters", false
	}
	for _, r := range uid {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return "uid must contain only alphanumeric characters", false
		}
	}

	if u.Age <= 0 || u.Age > 120 {
		return "age must be between 1 and 120", false
	}

	return "", true
}

func getAllUsers(c echo.Context) error {
	return c.JSON(http.StatusOK, UserDB)
}

func postUser(c echo.Context) error {
	var reqBody userData
	if err := c.Bind(&reqBody); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if msg, ok := validateUserData(reqBody); !ok {
		return echo.NewHTTPError(http.StatusBadRequest, msg)
	}
	reqBody.Name = strings.TrimSpace(reqBody.Name)
	reqBody.Uid = strings.TrimSpace(reqBody.Uid)
	for _, u := range UserDB {
		if u.Uid == reqBody.Uid {
			return echo.NewHTTPError(http.StatusConflict, fmt.Sprintf("user with uid %s already exists", reqBody.Uid))
		}
	}
	UserDB = append(UserDB, reqBody)
	return c.JSON(http.StatusCreated, reqBody)
}

func getUserById(c echo.Context) error {
	uid := strings.TrimSpace(c.Param("uid"))
	if uid == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "uid parameter is required")
	}
	for i := range UserDB {
		if UserDB[i].Uid == uid {
			return c.JSON(http.StatusOK, UserDB[i])
		}
	}
	return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("user with uid %s not found", uid))
}

func deleteUserById(c echo.Context) error {
	uid := strings.TrimSpace(c.Param("uid"))
	if uid == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "uid parameter is required")
	}
	for i := range UserDB {
		if UserDB[i].Uid == uid {
			UserDB = append(UserDB[:i], UserDB[i+1:]...)
			return c.JSON(http.StatusOK, "user deleted successfully")
		}
	}
	return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("user with uid %s not found", uid))
}

func updateUserById(c echo.Context) error {
	uid := strings.TrimSpace(c.Param("uid"))
	if uid == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "uid parameter is required")
	}
	var reqBody userData
	if err := c.Bind(&reqBody); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if msg, ok := validateUserData(reqBody); !ok {
		return echo.NewHTTPError(http.StatusBadRequest, msg)
	}
	reqBody.Name = strings.TrimSpace(reqBody.Name)
	reqBody.Uid = strings.TrimSpace(reqBody.Uid)
	for i := range UserDB {
		if uid == UserDB[i].Uid {
			UserDB[i] = reqBody
			return c.JSON(http.StatusOK, UserDB[i])
		}
	}
	return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("user with uid %s not found", uid))
}

func main() {
	e := echo.New()

	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{
			"http://localhost:3000",
		},
		AllowMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodDelete,
		},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAuthorization,
		},
	}))

	e.GET("/getAllUsers", getAllUsers)
	e.POST("/postUser", postUser)
	e.GET("/getUser/:uid", getUserById)
	e.DELETE("/deleteUser/:uid", deleteUserById)
	e.PUT("/updateUser/:uid", updateUserById)
	go func() {
		if err := e.Start(":8080"); err != nil &&
			err != http.ErrServerClosed {
			e.Logger.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	e.Shutdown(ctx)
}
