package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"unicode"

	"github.com/AbhishekBadgujar/api_practices_golang/internals/idempotency"
	"github.com/AbhishekBadgujar/api_practices_golang/internals/models"
	"github.com/AbhishekBadgujar/api_practices_golang/internals/services"
	"github.com/labstack/echo"
)

type HandlerStruct struct {
	serv       services.ServiceInterface
	idempStore *idempotency.Store
}

func NewHandlerConstructor(servarg services.ServiceInterface, store *idempotency.Store) *HandlerStruct {
	return &HandlerStruct{serv: servarg, idempStore: store}
}

func validateUserData(u models.UserData) (string, bool) {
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

func (h *HandlerStruct) RegisterHandler(c echo.Context) error {
	// idempotency check — replay with same key returns cached response
	key := strings.TrimSpace(c.Request().Header.Get("Idempotency-Key"))
	if key != "" {
		if cached, ok := h.idempStore.Get(key); ok {
			return c.JSONBlob(cached.StatusCode, cached.Body)
		}
	}

	var req models.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if strings.TrimSpace(req.Email) == "" || strings.TrimSpace(req.Password) == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "email and password are required")
	}
	if len(req.Password) < 8 {
		return echo.NewHTTPError(http.StatusBadRequest, "password must be at least 8 characters")
	}

	user, err := h.serv.RegisterService(req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	// store only on success so validation errors remain retryable
	if key != "" {
		if body, err := json.Marshal(user); err == nil {
			h.idempStore.Set(key, idempotency.CachedResponse{StatusCode: http.StatusCreated, Body: body})
		}
	}

	return c.JSON(http.StatusCreated, user)
}

func (h *HandlerStruct) LoginHandler(c echo.Context) error {
	var req models.LoginRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if strings.TrimSpace(req.Email) == "" || strings.TrimSpace(req.Password) == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "email and password are required")
	}
	token, err := h.serv.LoginService(req)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, err.Error())
	}
	return c.JSON(http.StatusOK, models.LoginResponse{Token: token})
}

func (h *HandlerStruct) GetAllUsersHandler(c echo.Context) error {
	users, err := h.serv.GetAllUsersService()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err)
	}
	return c.JSON(http.StatusOK, users)
}

func (h *HandlerStruct) GetUserByIdHandler(c echo.Context) error {
	uid := strings.TrimSpace(c.Param("uid"))
	if uid == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "uid parameter is required")
	}
	userFound, err := h.serv.GetUserByIDService(uid)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, err)
	}
	return c.JSON(http.StatusOK, userFound)
}

func (h *HandlerStruct) DeleteUserByIdHandler(c echo.Context) error {
	uid := strings.TrimSpace(c.Param("uid"))
	if uid == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "uid parameter is required")
	}
	if err := h.serv.DeleteUserByIDService(uid); err != nil {
		return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("user with uid %s not found", uid))
	}
	return c.JSON(http.StatusOK, "User Deleted")
}

func (h *HandlerStruct) UpdateUserByIdHandler(c echo.Context) error {
	uid := strings.TrimSpace(c.Param("uid"))
	if uid == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "uid parameter is required")
	}
	var reqBody models.UserData
	if err := c.Bind(&reqBody); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if msg, ok := validateUserData(reqBody); !ok {
		return echo.NewHTTPError(http.StatusBadRequest, msg)
	}
	reqBody.Name = strings.TrimSpace(reqBody.Name)
	reqBody.Uid = strings.TrimSpace(reqBody.Uid)
	userUpdated, err := h.serv.UpdateUserByIDService(uid, reqBody)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, fmt.Sprintf("user with uid %s not found", uid))
	}
	return c.JSON(http.StatusOK, userUpdated)
}

// func (h *HandlerStruct) CreateUserHandler(c echo.Context) error {
// 	var reqBody models.UserData
// 	if err := c.Bind(&reqBody); err != nil {
// 		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
// 	}
// 	if msg, ok := validateUserData(reqBody); !ok {
// 		return echo.NewHTTPError(http.StatusBadRequest, msg)
// 	}
// 	reqBody.Name = strings.TrimSpace(reqBody.Name)
// 	reqBody.Uid = strings.TrimSpace(reqBody.Uid)
// 	userCreated, err := h.serv.CreateUserService(reqBody)
// 	if err != nil {
// 		return echo.NewHTTPError(http.StatusInternalServerError, err)
// 	}
// 	return c.JSON(http.StatusCreated, userCreated)
// }
