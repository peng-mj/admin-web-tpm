package api

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"admin-web-tpm/internal/auth"
	"admin-web-tpm/internal/db"
	"admin-web-tpm/internal/models"
)

// Login handles user login
func Login(cfg *Config) echo.HandlerFunc {
	return func(c echo.Context) error {
		var req models.LoginRequest
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		}

		// Find user by username
		var user models.User
		if err := db.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		}

		// Check if user is active
		if !user.Active {
			return c.JSON(http.StatusForbidden, map[string]string{"error": "user account is disabled"})
		}

		// Verify password
		if !auth.CheckPassword(req.Password, user.Password) {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		}

		// Generate JWT token
		token, err := auth.GenerateToken(user.ID, user.Username, user.Role, cfg.JWTSecret, cfg.ExpireHours)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to generate token"})
		}

		// Return token and user info (without password)
		user.Password = ""
		return c.JSON(http.StatusOK, models.LoginResponse{
			Token: token,
			User:  user,
		})
	}
}

// GetMe returns the current user info
func GetMe(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	var user models.User
	if err := db.DB.First(&user, userID).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "user not found"})
	}

	user.Password = ""
	return c.JSON(http.StatusOK, user)
}
