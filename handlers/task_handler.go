package handlers

import (
	"encoding/json"
	"net/http"
	"todolist/models"
)

// ListTasks handles GET requests to list all tasks
func ListTasks(w http.ResponseWriter, r *http.Request) {
	tasks := []models.Task{
		{ID: 1, Title: "Sample Task", Description: "This is a sample task", Completed: false},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}
