package main

import (
	"fmt"
	"net/http"
	"todolist/handlers"
)

func main() {
	fmt.Println("Go ToDo List API initialized!")

	//register route GET /tasks
	http.HandleFunc("/tasks", handlers.ListTasks)

	//start server at port 8080
	http.ListenAndServe(":8080", nil)
}
