package handlers

import (
	"common/clients"
	"common/db/models"
	"common/dtos"
	"common/utils"
	"encoding/json"
	"net/http"

	"github.com/gofiber/fiber/v3"
)

func Register(ctx fiber.Ctx) error {
	registerReq := new(dtos.RegisterRequest)

	if err := ctx.Bind().JSON(registerReq); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "invalid request",
		})
	}

	client := clients.InitHTTPClient(
		utils.GetConfig("AUTH_BASE_URL"),
		7000,
		"",
		"",
	)

	var response dtos.Response[models.User]

	res, err := client.SendJSON("/auth/register", http.MethodPost, map[string]any{
		"username": registerReq.Username,
		"email":    registerReq.Email,
		"password": registerReq.Password,
	})

	if err != nil {
		var errResponse dtos.Response[any]
		json.Unmarshal([]byte(res), &errResponse)
		return ctx.Status(http.StatusInternalServerError).JSON(errResponse)
	}

	if err := json.Unmarshal([]byte(res), &response); err != nil {
		return ctx.Status(http.StatusUnprocessableEntity).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: err.Error(),
		})
	}

	return ctx.Status(http.StatusOK).JSON(response)
}

func Login(ctx fiber.Ctx) error {
	loginReq := new(dtos.LoginRequest)

	if err := ctx.Bind().JSON(loginReq); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "invalid request",
		})
	}

	client := clients.InitHTTPClient(
		utils.GetConfig("AUTH_BASE_URL"),
		7000,
		"",
		"",
	)

	var response dtos.Response[string]

	res, err := client.SendJSON("/auth/login", http.MethodPost, map[string]any{
		"email":    loginReq.Email,
		"password": loginReq.Password,
	})

	if err != nil {
		var errResponse dtos.Response[any]
		json.Unmarshal([]byte(res), &errResponse)
		return ctx.Status(http.StatusInternalServerError).JSON(errResponse)
	}

	if err := json.Unmarshal([]byte(res), &response); err != nil {
		return ctx.Status(http.StatusUnprocessableEntity).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: err.Error(),
		})
	}

	return ctx.Status(http.StatusOK).JSON(response)
}
