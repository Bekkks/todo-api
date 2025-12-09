package handlers

import (
	"net/http"
	"todo-api/internal/db/sqlite"
)

func DelHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err := sqlite.DeleteTask(name)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("нет такой задачи"))
	}
	w.WriteHeader(http.StatusNoContent)
}
