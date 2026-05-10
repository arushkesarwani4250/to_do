package main

import (
	"todo-app/config"
	_ "todo-app/docs"
	"todo-app/routes"
)

// @title Go To-Do API
// @version 1.0
// @description This is a simple MVC To-Do API using Gin and PostgreSQL.
// @host localhost:8080
// @BasePath /
func main() {
	config.ConnectDB()

	r := routes.SetupRouter()

	r.Run(":8080")
}
