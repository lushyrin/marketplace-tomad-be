package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func RequireAdmin(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if !c.Get("is_admin").(bool) {
			return echo.NewHTTPError(http.StatusForbidden, "admin only")
		}
		return next(c)
	}
}

func RequireSeller(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		if !c.Get("is_seller").(bool) {
			return echo.NewHTTPError(http.StatusForbidden, "seller only")
		}
		return next(c)
	}
}
