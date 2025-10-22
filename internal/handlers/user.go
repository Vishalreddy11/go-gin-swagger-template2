package handlers

import (
	"net/http"

	"go-gin-swagger-template/internal/db"
	"go-gin-swagger-template/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// In-memory storage fallback
var users = make(map[string]models.User)

//
// ----------------------------
//  CreateUser
// ----------------------------

// CreateUser godoc
// @Summary      Create a new user
// @Description  Add a new user profile. If Postgres is connected, the user is saved in DB; otherwise, it’s stored in memory.
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        user  body      models.User  true  "User Profile"
// @Success      201   {object}  models.User
// @Failure      400   {object}  map[string]string  "Bad Request"
// @Failure      500   {object}  map[string]string  "Internal Server Error"
// @Router       /users [post]
func CreateUser(c *gin.Context) {
	var req models.User
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	req.ID = uuid.New().String()

	if db.Connected && db.DB != nil {
		if err := db.DB.Create(&req).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	} else {
		users[req.ID] = req
	}

	c.JSON(http.StatusCreated, req)
}

//
// ----------------------------
//  GetUser
// ----------------------------

// GetUser godoc
// @Summary      Get a user by ID
// @Description  Fetch a user profile by its unique ID.
// @Tags         users
// @Produce      json
// @Param        id  path      string  true  "User ID"
// @Success      200 {object}  models.User
// @Failure      404 {object}  map[string]string  "User not found"
// @Router       /users/{id} [get]
func GetUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User

	if db.Connected && db.DB != nil {
		if err := db.DB.First(&user, "id = ?", id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
	} else {
		u, exists := users[id]
		if !exists {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		user = u
	}

	c.JSON(http.StatusOK, user)
}

//
// ----------------------------
//  ListUsers
// ----------------------------

// ListUsers godoc
// @Summary      List all users
// @Description  Returns all user profiles. If DB connection is unavailable, lists from in-memory storage.
// @Tags         users
// @Produce      json
// @Success      200 {array}  models.User
// @Failure      500 {object} map[string]string "Internal Server Error"
// @Router       /users [get]
func ListUsers(c *gin.Context) {
	var result []models.User

	if db.Connected && db.DB != nil {
		if err := db.DB.Find(&result).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	} else {
		for _, u := range users {
			result = append(result, u)
		}
	}

	c.JSON(http.StatusOK, result)
}
