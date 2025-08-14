package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang-todo/internal/database"
	"golang-todo/internal/models"
	"net/http"
)

type TodoInput struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
	Completed   bool   `json:"completed" binding:"required"`
}

type TodoUpdate struct {
	ID string `json:"id" binding:"required"`
	TodoInput
}

func CreateTodo(c *gin.Context) {
	userID := c.MustGet("sub").(uuid.UUID)
	var input TodoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	todo := models.Todo{Title: input.Title, Completed: input.Completed, UserID: userID}
	database.DB.Create(&todo)
	c.JSON(http.StatusOK, todo)
}

func GetAllTodo(c *gin.Context) {
	userID := c.MustGet("sub").(uuid.UUID)

	var todos []models.Todo
	result := database.DB.Where("user_id = ?", userID).Find(&todos)

	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, todos)
}

func GetTodo(c *gin.Context) {

	todoID := c.Param("todoID")
	userID := c.MustGet("sub").(uuid.UUID)

	var todo models.Todo
	result := database.DB.Where("user_id = ? AND id = ?", userID, todoID).First(&todo)

	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, todo)
}

func DeleteTodo(c *gin.Context) {

	userID := c.MustGet("sub").(uuid.UUID)
	todoID, err := uuid.Parse(c.Param("todoID"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	todo := models.Todo{
		BaseModel: models.BaseModel{
			ID: todoID,
		},
	}
	result := database.DB.Where("user_id = ?", userID).Delete(&todo)

	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": result.Error.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func UpdateTodo(c *gin.Context) {

	var input TodoUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := database.DB.Model(&models.Todo{}).Where("id = ?", input.ID).Updates(input)

	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": result.Error.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
