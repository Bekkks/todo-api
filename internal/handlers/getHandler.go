package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"todo-api/internal/db/sqlite"
)

func GetAllHandler(w http.ResponseWriter, r *http.Request) {
	task, err := sqlite.GetAllTask()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Errorf("not found: %v", err)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(task)
}
