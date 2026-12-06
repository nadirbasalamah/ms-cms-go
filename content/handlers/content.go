package handlers

import (
	"common/db/models"
	"common/dtos"
	"content-service/features"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type Content struct {
	service features.Service
}

func NewContent(service features.Service) Content {
	return Content{service: service}
}

func (h Content) Create(ctx fiber.Ctx) error {
	req := ctx.Locals("validatedBody").(*dtos.CreateContentRequest)
	content, err := h.service.Create(ctx.Context(), req)
	if err != nil {
		return internalError(ctx, err, "failed to create content")
	}
	return ctx.Status(http.StatusCreated).JSON(dtos.Response[models.Content]{
		Status:  "success",
		Message: "content created",
		Data:    content,
	})
}

func (h Content) List(ctx fiber.Ctx) error {
	contents, err := h.service.List(ctx.Context())
	if err != nil {
		return internalError(ctx, err, "failed to retrieve content")
	}
	return ctx.Status(http.StatusOK).JSON(dtos.Response[[]models.Content]{
		Status:  "success",
		Message: "content retrieved",
		Data:    contents,
	})
}

func (h Content) Get(ctx fiber.Ctx) error {
	id, err := contentID(ctx)
	if err != nil {
		return invalidID(ctx)
	}
	content, err := h.service.Get(ctx.Context(), id)
	if err != nil {
		return serviceError(ctx, err, "failed to retrieve content")
	}
	return ctx.Status(http.StatusOK).JSON(dtos.Response[models.Content]{
		Status:  "success",
		Message: "content retrieved",
		Data:    content,
	})
}

func (h Content) Update(ctx fiber.Ctx) error {
	id, err := contentID(ctx)
	if err != nil {
		return invalidID(ctx)
	}
	req := ctx.Locals("validatedBody").(*dtos.UpdateContentRequest)
	content, err := h.service.Update(ctx.Context(), id, req)
	if err != nil {
		return serviceError(ctx, err, "failed to update content")
	}
	return ctx.Status(http.StatusOK).JSON(dtos.Response[models.Content]{
		Status:  "success",
		Message: "content updated",
		Data:    content,
	})
}

func (h Content) Delete(ctx fiber.Ctx) error {
	id, err := contentID(ctx)
	if err != nil {
		return invalidID(ctx)
	}
	if err := h.service.Delete(ctx.Context(), id); err != nil {
		return serviceError(ctx, err, "failed to delete content")
	}
	return ctx.Status(http.StatusOK).JSON(dtos.Response[any]{
		Status:  "success",
		Message: "content deleted",
	})
}

func contentID(ctx fiber.Ctx) (uint, error) {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		return 0, errors.New("invalid id")
	}
	return uint(id), nil
}

func invalidID(ctx fiber.Ctx) error {
	return ctx.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
		Status:  "failed",
		Message: "invalid content ID",
	})
}

func serviceError(ctx fiber.Ctx, err error, message string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ctx.Status(http.StatusNotFound).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "content not found",
		})
	}
	return internalError(ctx, err, message)
}

func internalError(ctx fiber.Ctx, err error, message string) error {
	log.Printf("%s: %v", message, err)
	return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
		Status:  "failed",
		Message: message,
	})
}
