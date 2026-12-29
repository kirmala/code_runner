package middleware

import (
	"time"

	"github.com/kirmala/code_runner/http_server/internal/metrics"
	"github.com/labstack/echo/v5"
)

func Metrics(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		start := time.Now()

		err := next(c)

		resp, _ := echo.UnwrapResponse(c.Response())
		metrics.ObserveRequest(c.Request().Method, c.Path(), resp.Status, time.Since(start))

		return err
	}
}
