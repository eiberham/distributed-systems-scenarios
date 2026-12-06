package handlers

import (
	"retries-with-backoff-and-jitter/internal/limiter"

	"github.com/labstack/echo/v5"
)

func GetProducts(l *limiter.Window) echo.HandlerFunc {
	return func(c *echo.Context) error {

		if allowed, waitTime := l.Allow(); !allowed {
			c.Response().Header().Set("Retry-After", waitTime.String())
			return c.String(429, "Rate limit exceeded. Please wait "+waitTime.String())
		}

		products := []map[string]interface{}{
			{"id": 1, "item": "Laptop", "price": 1000},
			{"id": 2, "item": "Phone", "price": 500},
		}

		return c.JSON(200, products)
	}
}
