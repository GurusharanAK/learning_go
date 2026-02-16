package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"

	"github.com/google/uuid"
)

//type HealthResponse struct {
//	Status  string `json:"status"`
//	Message string `json:"message"`
//}

//func HealthHandler(w http.ResponseWriter, r *http.Request) {
//	health := HealthResponse{
//		Status:  "Ok",
//		Message: "API works",
//	}
//	w.Header().Set("Content-Type", "application/json")
//	err := json.NewEncoder(w).Encode(health)
//	if err != nil {
//		w.WriteHeader(http.StatusInternalServerError)
//	}
//}

var (
	todos     []Todo
	todoMutex sync.Mutex
)

type Todo struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

func GenerateRandomID() string {
	return uuid.New().String()
}

func TodoHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println(r.Method)
	switch r.Method {
	case "GET":
		w.Header().Set("Content-Type", "application/json")
		err := json.NewEncoder(w).Encode(todos)
		if err != nil {
			//TODO
		}
	case "POST":
		var newTodo Todo
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "unable to read request body", http.StatusBadRequest)
			return
		}

		//		fmt.Println(string(body))
		err = json.Unmarshal(body, &newTodo)
		if err != nil || newTodo.Text == "" {
			http.Error(w, "no inputs found", http.StatusBadRequest)
			return
		}

		newTodo.ID = GenerateRandomID()

		todoMutex.Lock()
		todos = append(todos, newTodo)
		todoMutex.Unlock()

		w.WriteHeader(http.StatusCreated)
		err = json.NewEncoder(w).Encode(newTodo)
		if err != nil {
			http.Error(w, "unable to write response", http.StatusInternalServerError)
		}

	default:
		http.Error(w, "error: method not allowed", http.StatusMethodNotAllowed)
	}
}

func TodoByIDHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/todos/"):]

	todoMutex.Lock()
	defer todoMutex.Unlock()

	for i, todo := range todos {
		if todo.ID == id {
			switch r.Method {
			case "GET":
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				err := json.NewEncoder(w).Encode(todos[i])
				if err != nil {
					//TODO
				}
				return
			case "PUT":
				updatedTodo := todo
				body, err := io.ReadAll(r.Body)
				if err != nil {
					http.Error(w, "unable to read request body", http.StatusBadRequest)
					return
				}
				err = json.Unmarshal(body, &updatedTodo)
				if err != nil || updatedTodo.Text == "" {
					http.Error(w, "no inputs found", http.StatusBadRequest)
					return
				}
				todos[i].Text = updatedTodo.Text
				todos[i].Done = updatedTodo.Done

				err = json.NewEncoder(w).Encode(todo)
				if err != nil {
					//TODO
					return
				}
				return

			case "DELETE":
				deletedTodoID := todo.ID
				todos = append(todos[:i], todos[i+1:]...)
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusOK)
				//				err := json.NewEncoder(w).Encode(todos[i])
				//				if err != nil {
				//					//TODO
				//					return
				//				}
				err := json.NewEncoder(w).Encode(map[string]string{"message": "deleted todo with id: " + deletedTodoID})
				if err != nil {
					//TODO
					return
				}
				return
			default:
				http.Error(w, "error: method not allowed", http.StatusMethodNotAllowed)
				return
			}
		}
	}
}

func main() {
	//	http.HandleFunc("/health", HealthHandler)
	http.HandleFunc("/todos", TodoHandler)
	http.HandleFunc("/todos/", TodoByIDHandler)

	//ignore this, this is responsible for frontend
	http.Handle("/", http.FileServer(http.Dir("./public")))

	fmt.Println("Listening on port 8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error starting server", err)
	}
}
