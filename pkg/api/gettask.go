package api

import (
	"net/http"

	"go_final_project/pkg/db"
)

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {

		writeJson(w, map[string]any{"error": "Задача не найдена"}, http.StatusBadRequest)
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		writeJson(w, map[string]any{"error": err.Error()}, http.StatusBadRequest)
		return
	}
	writeJson(w, task, http.StatusOK)
}
