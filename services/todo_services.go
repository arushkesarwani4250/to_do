package services

import (
	"errors"
	"todo-app/models"
	"todo-app/repositories"
)

func CreateTodo(todo *models.Todo) error {
	if todo.Title == "" {
		return errors.New("title is required")
	}

	err := repositories.CreateTodo(todo)
	if err != nil {
		return err
	}

	return nil
}

func GetAllTodos() ([]models.Todo, error) {
	return repositories.GetAllTodos()
}

func GetTodoById(id int) (*models.Todo, error) {
	return repositories.GetTodoById(id)
}

// UpdateTodo handles the logic for updating
func UpdateTodo(id int, updatedData *models.Todo) (*models.Todo, error) {
	// First, check if it actually exists in the DB!
	existingTodo, err := repositories.GetTodoById(id)
	if err != nil {
		return nil, errors.New("todo not found")
	}

	// Overwrite the old fields with the new fields
	existingTodo.Title = updatedData.Title
	existingTodo.Description = updatedData.Description
	existingTodo.Completed = updatedData.Completed

	// Tell the repository to save the changes
	err = repositories.UpdateTodo(existingTodo)
	if err != nil {
		return nil, err
	}

	return existingTodo, nil
}

func DeleteTodo(id int) error {
	err := repositories.DeleteTodo(id)
	if err != nil {
		return err
	}
	return nil
}
