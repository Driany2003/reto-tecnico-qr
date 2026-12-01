package api

import (
	"encoding/json"
	"errors"
	"log"
	"net"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"reto-tecnico/go-api/internal/matrix"
)

func NewApp(client StatisticsClient) *fiber.App {
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		BodyLimit:             1024 * 1024,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code, message := fiber.StatusInternalServerError, "internal server error"
			var httpError *fiber.Error
			if errors.As(err, &httpError) {
				code, message = httpError.Code, httpError.Message
			}
			return c.Status(code).JSON(fiber.Map{"error": message})
		},
	})
	app.Use(recover.New())
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	app.Post("/api/qr", func(c *fiber.Ctx) error {
		contentType := strings.TrimSpace(strings.Split(c.Get("Content-Type"), ";")[0])
		if !strings.EqualFold(contentType, "application/json") {
			return fiber.NewError(fiber.StatusUnsupportedMediaType, "Content-Type must be application/json")
		}
		// Los punteros permiten distinguir null del valor numérico válido cero.
		var request struct {
			Matrix [][]*float64 `json:"matrix"`
		}
		if err := json.Unmarshal(c.Body(), &request); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "body must contain a numeric matrix in valid JSON")
		}
		values := make([][]float64, len(request.Matrix))
		for i, row := range request.Matrix {
			values[i] = make([]float64, len(row))
			for j, value := range row {
				if value == nil {
					return fiber.NewError(fiber.StatusBadRequest, "matrix values cannot be null")
				}
				values[i][j] = *value
			}
		}
		result, err := matrix.Factorize(values)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}
		stats, err := client.Calculate(result)
		if err != nil {
			log.Printf("statistics service: %v", err)
			var networkError net.Error
			if errors.As(err, &networkError) && networkError.Timeout() {
				return fiber.NewError(fiber.StatusGatewayTimeout, "statistics service timed out")
			}
			return fiber.NewError(fiber.StatusBadGateway, "statistics service unavailable")
		}
		return c.JSON(fiber.Map{"q": result.Q, "r": result.R, "statistics": stats})
	})
	return app
}
