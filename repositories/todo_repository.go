package repositories

import (
	"todo-app/config"
	"todo-app/models"
)

func CreateTodo(todo *models.Todo) error {
	sqlStatement := `insert into todos (title, description, completed) values($1,$2,$3)returning id,created_at,updated_at`

	err := config.DB.QueryRow(sqlStatement,
		todo.Title,
		todo.Description,
		todo.Completed,
	).Scan(&todo.ID, &todo.CreatedAt, &todo.UpdatedAt)

	if err != nil {
		return err
	}
	return nil

}

func GetAllTodos() ([]models.Todo, error) {
	sqlStatement := `select id,title,description,completed,created_at,updated_at from todos`

	// Fix 1: Used sqlStatement variable instead of sql.Statement
	rows, err := config.DB.Query(sqlStatement)
	if err != nil {
		return nil, err
	}

	// Fix 2: Closed the defer properly instead of wrapping the whole function in it
	defer rows.Close()

	// Fix 3: Removed the accidental 'err' from the end of the type name
	var todos []models.Todo

	for rows.Next() {
		var todo models.Todo
		err := rows.Scan(&todo.ID, &todo.Title, &todo.Description, &todo.Completed, &todo.CreatedAt, &todo.UpdatedAt)
		if err != nil {
			return nil, err
		}
		todos = append(todos, todo)
	}

	return todos, nil
}

func GetTodoById(id int) (*models.Todo, error) {
	sqlStatement := `select id,title,description,completed,created_at,updated_at from todos where id=$1`
	var todo models.Todo
	err := config.DB.QueryRow(sqlStatement, id).Scan(&todo.ID, &todo.Title, &todo.Description, &todo.Completed, &todo.CreatedAt, &todo.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &todo, nil
}

func UpdateTodo(todo *models.Todo) error {
	sqlStatement := `update todos set title=$1,description=$2,completed=$3 where id=$4 returning id,created_at,updated_at`
	err := config.DB.QueryRow(sqlStatement,
		todo.Title,
		todo.Description,
		todo.Completed,
		todo.ID,
	).Scan(&todo.ID, &todo.CreatedAt, &todo.UpdatedAt)
	if err != nil {
		return err
	}
	return nil
}

func DeleteTodo(id int) error {
	sqlStatement := `delete from todos where id=$1`
	_, err := config.DB.Exec(sqlStatement, id)
	if err != nil {
		return err
	}
	return nil
}
