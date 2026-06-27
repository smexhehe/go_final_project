package api

import (
	"go_final_project/pkg/db"
	"net/http"
)

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		writeJson(w, map[string]any{"error": "Задача не найдена"}, http.StatusBadRequest)
		return
	}
	err := db.DeleteTask(id)
	if err != nil {
		writeJson(w, map[string]any{"error": err.Error()}, http.StatusBadRequest)
		return
	}
	writeJson(w, map[string]any{}, http.StatusOK)
}
