package api

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"admin-web-tpm/internal/auth"
	"admin-web-tpm/internal/db"
	"admin-web-tpm/internal/models"
)

// ListUsers returns a paginated list of users
func ListUsers(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
	sortField := c.QueryParam("sort")
	sortOrder := c.QueryParam("order")

	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}

	// Build query
	query := db.DB.Model(&models.User{})

	// Apply sorting
	if sortField != "" {
		orderClause := sortField
		if sortOrder == "DESC" {
			orderClause += " DESC"
		}
		query = query.Order(orderClause)
	} else {
		query = query.Order("id DESC")
	}

	// Count total
	var total int64
	query.Count(&total)

	// Paginate
	offset := (page - 1) * perPage
	var users []models.User
	if err := query.Offset(offset).Limit(perPage).Find(&users).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to fetch users"})
	}

	// Remove passwords from response
	for i := range users {
		users[i].Password = ""
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":       users,
		"total":      total,
		"page":       page,
		"per_page":   perPage,
		"total_page": (total + int64(perPage) - 1) / int64(perPage),
	})
}

// GetUser returns a single user by ID
func GetUser(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid user id"})
	}

	var user models.User
	if err := db.DB.First(&user, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "user not found"})
	}

	user.Password = ""
	return c.JSON(http.StatusOK, user)
}

// CreateUser creates a new user
func CreateUser(c echo.Context) error {
	var req models.UserCreate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	// Validate required fields
	if req.Username == "" || req.Email == "" || req.Password == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "username, email, and password are required"})
	}

	// Hash password
	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to hash password"})
	}

	// Set default role if not specified
	if req.Role == "" {
		req.Role = "user"
	}

	user := models.User{
		Username: req.Username,
		Email:    req.Email,
		Password: hashedPassword,
		Role:     req.Role,
		Active:   true,
	}

	if err := db.DB.Create(&user).Error; err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "failed to create user (username or email may already exist)"})
	}

	user.Password = ""
	return c.JSON(http.StatusCreated, user)
}

// UpdateUser updates an existing user
func UpdateUser(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid user id"})
	}

	var req models.UserUpdate
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}

	var user models.User
	if err := db.DB.First(&user, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "user not found"})
	}

	// Update fields if provided
	if req.Username != "" {
		user.Username = req.Username
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Role != "" {
		user.Role = req.Role
	}
	if req.Active != nil {
		user.Active = *req.Active
	}

	if err := db.DB.Save(&user).Error; err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "failed to update user"})
	}

	user.Password = ""
	return c.JSON(http.StatusOK, user)
}

// DeleteUser deletes a user
func DeleteUser(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid user id"})
	}

	// Prevent deleting yourself
	currentUserID := c.Get("user_id").(uint)
	if uint(id) == currentUserID {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "cannot delete yourself"})
	}

	if err := db.DB.Delete(&models.User{}, id).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to delete user"})
	}

	return c.NoContent(http.StatusNoContent)
}
