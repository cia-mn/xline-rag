package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// APIKeyAuth is a simple middleware to guard endpoints
func APIKeyAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// In a real multi-tenant app, you'd lookup the API key in a DB
		// to find the associated tenant_id. For now, we'll use a simple
		// check or assume the API key IS the tenant identifier.

		apiKey := c.Request().Header.Get("X-API-KEY")
		if apiKey == "" {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Missing X-API-KEY header"})
		}

		// For this demo, let's just use the API Key as the TenantID
		// In production, you'd have a 'tenants' table: id, api_key, name
		c.Set("tenant_id", apiKey)

		return next(c)
	}
}
