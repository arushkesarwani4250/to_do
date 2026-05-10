package controllers

import (
	"net/http"
	"strconv"
	"todo-app/models"
	"todo-app/services"

	"github.com/gin-gonic/gin"
)

// @Summary Create a new todo
// @Description Create a new todo item with title, description, and completion status
// @Tags todos
// @Accept json
// @Produce json
// @Param todo body models.Todo true "Todo object to be created"
// @Success 201 {object} models.Todo "Todo created successfully"
// @Failure 400 {object} map[string]interface{} "Invalid JSON format"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /todos [post]
func CreateTodo(c *gin.Context) {
	var todo models.Todo

	if err := c.ShouldBindJSON(&todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON format"})
		return
	}

	err := services.CreateTodo(&todo)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "todo created successfully", "data": todo})

}

// @Summary Get all todos
// @Description Fetch every to-do item from the database
// @Tags todos
// @Produce json
// @Success 200 {array} models.Todo "List of all To-Dos"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /todos [get]

func GetAllTodos(c *gin.Context) {

	todos, err := services.GetAllTodos()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "todos fetched successfully", "data": todos})
}

// @Summary Get a single todo
// @Description Fetch a single to-do item by its ID
// @Tags todos
// @Produce json
// @Param id path int true "Todo ID"
// @Success 200 {object} models.Todo
// @Failure 400 {object} map[string]interface{} "Invalid ID format"
// @Failure 404 {object} map[string]interface{} "Todo not found"
// @Router /todos/{id} [get]
func GetTodoByID(c *gin.Context) {
	// The ID comes from the URL as a string (e.g., /todos/1)
	idParam := c.Param("id")

	// Convert the string to an integer using strconv
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	todo, err := services.GetTodoById(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": todo})
}

// @Summary Update a todo
// @Description Update an existing to-do item by its ID
// @Tags todos
// @Accept json
// @Produce json
// @Param id path int true "Todo ID"
// @Param todo body models.Todo true "Updated Todo object"
// @Success 200 {object} models.Todo "Updated successfully"
// @Failure 400 {object} map[string]interface{} "Invalid JSON or ID"
// @Failure 404 {object} map[string]interface{} "Todo not found"
// @Router /todos/{id} [put]
func UpdateTodo(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	var updatedData models.Todo
	if err := c.ShouldBindJSON(&updatedData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON data"})
		return
	}

	updatedTodo, err := services.UpdateTodo(id, &updatedData)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Todo updated", "data": updatedTodo})
}

// @Summary Delete a todo
// @Description Delete a to-do item by its ID
// @Tags todos
// @Produce json
// @Param id path int true "Todo ID"
// @Success 200 {object} map[string]interface{} "Todo deleted successfully"
// @Failure 400 {object} map[string]interface{} "Invalid ID format"
// @Failure 404 {object} map[string]interface{} "Todo not found"
// @Router /todos/{id} [delete]
func DeleteTodo(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	err = services.DeleteTodo(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Todo deleted"})
}
