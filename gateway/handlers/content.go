package handlers

import (
	"common/clients"
	"common/constant"
	"common/dtos"
	kafkalib "common/kafka"
	"common/utils"
	"encoding/csv"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"uuid"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/gofiber/fiber/v3"
)

func GetContents(ctx fiber.Ctx) error {
	return forwardContentRequest(ctx, http.MethodGet, "/contents", nil)
}

func GetContent(ctx fiber.Ctx) error {
	endpoint := "/contents/" + url.PathEscape(ctx.Params("id"))
	return forwardContentRequest(ctx, http.MethodGet, endpoint, nil)
}

func CreateContent(ctx fiber.Ctx) error {
	req := new(dtos.CreateContentRequest)
	if err := ctx.Bind().JSON(req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "invalid request",
		})
	}

	return forwardContentRequest(ctx, http.MethodPost, "/contents", map[string]any{
		"title":   req.Title,
		"content": req.Content,
	})
}

func UpdateContent(ctx fiber.Ctx) error {
	req := new(dtos.UpdateContentRequest)
	if err := ctx.Bind().JSON(req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "invalid request",
		})
	}

	endpoint := "/contents/" + url.PathEscape(ctx.Params("id"))
	return forwardContentRequest(ctx, http.MethodPut, endpoint, map[string]any{
		"title":   req.Title,
		"content": req.Content,
	})
}

func DeleteContent(ctx fiber.Ctx) error {
	endpoint := "/contents/" + url.PathEscape(ctx.Params("id"))
	return forwardContentRequest(ctx, http.MethodDelete, endpoint, nil)
}

func ImportContents(ctx fiber.Ctx) error {
	file, err := ctx.FormFile("file")

	if err != nil {
		return ctx.Status(http.StatusUnprocessableEntity).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "file not found",
		})
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))

	isFileValid := ext == ".csv"

	if !isFileValid {
		return ctx.Status(http.StatusUnprocessableEntity).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "invalid file format",
		})
	}

	rawFile, err := file.Open()
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "failed to open file",
		})
	}
	defer rawFile.Close()

	reader := csv.NewReader(rawFile)

	_, err = reader.Read()
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "empty or unreadable CSV file",
		})
	}

	kafkaConfig := kafkalib.KafkaProducerConfig{
		BootstrapServer: utils.GetConfig(constant.KAFKA_BOOTSTRAP_SERVER),
	}

	producer, err := kafkaConfig.InitProducer()

	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "failed to init producer",
		})
	}

	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return ctx.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
				Status:  "failed",
				Message: "error parsing CSV row " + err.Error(),
			})
		}

		record := dtos.CreateContentRequest{
			Title:   row[0],
			Content: row[1],
		}
		rawRecord, err := json.Marshal(record)

		if err != nil {
			return ctx.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
				Status:  "failed",
				Message: "error parsing record",
			})
		}

		rawContent := string(rawRecord)

		key := []byte(uuid.New().String())
		value := rawContent

		msg := &kafka.Message{
			TopicPartition: kafka.TopicPartition{
				Topic:     &constant.KAFKA_CMS_TOPIC,
				Partition: kafka.PartitionAny,
			},
			Key:   key,
			Value: []byte(value),
		}

		if err := producer.Produce(msg, nil); err != nil {
			return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
				Status:  "failed",
				Message: "error when processing record",
			})
		}
	}

	return ctx.Status(http.StatusOK).JSON(dtos.Response[any]{
		Status:  "success",
		Message: "content import has been processed",
	})
}

func forwardContentRequest(ctx fiber.Ctx, method, endpoint string, payload map[string]any) error {
	client := clients.InitHTTPClient(
		utils.GetConfig(constant.CONTENT_BASE_URL),
		7000,
		"",
		contentBearerToken(ctx),
	)
	body, statusCode, err := client.SendJSONWithStatus(endpoint, method, payload)
	if err != nil {
		log.Printf("content service request failed: %v", err)
		return ctx.Status(http.StatusBadGateway).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "content service unavailable",
		})
	}

	ctx.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	return ctx.Status(statusCode).SendString(body)
}

func contentBearerToken(ctx fiber.Ctx) string {
	fields := strings.Fields(ctx.Get(fiber.HeaderAuthorization))
	if len(fields) == 2 && strings.EqualFold(fields[0], "Bearer") {
		return fields[1]
	}
	return ""
}
