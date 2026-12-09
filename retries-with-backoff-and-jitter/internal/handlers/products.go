package handlers

import (
	"net/http"
	"retries-with-backoff-and-jitter/internal/limiter"
	"strconv"
	"time"

	"github.com/labstack/echo/v5"
)

type Product struct {
	ID    int     `json:"id"`
	Item  string  `json:"item"`
	Price float64 `json:"price"`
}

func GetProducts(l *limiter.Window) echo.HandlerFunc {
	return func(c *echo.Context) error {

		if allowed, waitTime := l.Allow(); !allowed {
			retryAfterSeconds := int((waitTime + time.Second - 1) / time.Second)
			c.Response().Header().Set("Retry-After", strconv.Itoa(retryAfterSeconds))
			return c.String(429, "Rate limit exceeded. Please wait "+waitTime.String())
		}

		products := []Product{
			{ID: 1, Item: "Laptop", Price: 1000},
			{ID: 2, Item: "Phone", Price: 500},
		}

		return c.JSON(http.StatusOK, products)
	}
}
