package api

import (
	"encoding/json"
	"net/http"

	"go_final_project/pkg/db"
)

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeJson(w, map[string]any{"error": err.Error()}, http.StatusBadRequest)
		return
	}
	if task.ID == 0 {
		writeJson(w, map[string]any{"error": "Задача не найдена"}, http.StatusBadRequest)
		return
	}
	if task.Title == "" {
		writeJson(w, map[string]any{"error": "title is empty"}, http.StatusBadRequest)
		return
	}
	err = checkDate(&task)
	if err != nil {
		writeJson(w, map[string]any{"error": err.Error()}, http.StatusBadRequest)
		return
	}
	err = db.UpdateTask(&task)
	if err != nil {
		writeJson(w, map[string]any{"error": "Задача не найдена"}, http.StatusBadRequest)
		return
	}
	writeJson(w, map[string]any{}, http.StatusOK)
}
