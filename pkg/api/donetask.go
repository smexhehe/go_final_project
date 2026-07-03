package api

import (
	"net/http"
	"time"

	"go_final_project/pkg/db"
)

func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJson(w, map[string]any{"error": "method not allowed"}, http.StatusMethodNotAllowed)
		return
	}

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
	if task.Repeat == "" {
		err := db.DeleteTask(id)
		if err != nil {
			writeJson(w, map[string]any{"error": err.Error()}, http.StatusBadRequest)
			return
		}
		writeJson(w, map[string]any{}, http.StatusOK)
		return
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	date, err := NextDate(today, task.Date, task.Repeat)
	if err != nil {
		writeJson(w, map[string]any{"error": err.Error()}, http.StatusBadRequest)
		return
	}
	err = db.UpdateTaskDate(id, date)
	if err != nil {
		writeJson(w, map[string]any{"error": err.Error()}, http.StatusBadRequest)
		return
	}
	writeJson(w, map[string]any{}, http.StatusOK)

}
