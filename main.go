package main
import (
	"fmt"
	"net/http"
	"encoding/json"
)
type Task struct {
	ID          int    `json:"id"`
	Name     	string `json:"name"`
	Description string `json:"description"`
}

var tasks = []Task{
    Task{
        ID:          1,
        Name:        "Learn Go",
        Description: "Build a simple CRUD API using Go",
    },
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET"{
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(tasks)
	} else if r.Method == "POST"{ 
		var newTask Task
		newTask.ID = len(tasks) + 1
		json.NewDecoder(r.Body).Decode(&newTask)
		tasks = append(tasks, newTask)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(newTask)
		
	} else if r.Method == "PUT"{
		var updatedTask Task
		json.NewDecoder(r.Body).Decode(&updatedTask)
		for i, task := range tasks {
			if task.ID == updatedTask.ID {
				tasks[i] = updatedTask
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(updatedTask)
				return
			}
		}
	} else if r.Method == "DELETE"{
		var deletedTask Task
		json.NewDecoder(r.Body).Decode(&deletedTask)
		for i, task := range tasks {
			if task.ID == deletedTask.ID {
				tasks = append(tasks[:i], tasks[i+1:]...)
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
	}

	
	
}


func main() {
	http.HandleFunc("/", hellohandler)
	fmt.Println("Server is running on port 8080...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Failed to start server:", err)
	}
}
	