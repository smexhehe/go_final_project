package api

import (
	"net/http"
	"time"
)

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")
	now := time.Now()

	if nowStr != "" {
		var err error
		now, err = time.Parse(dateLayout, nowStr)
		if err != nil {
			writeJson(w, map[string]any{"error": err.Error()}, http.StatusBadRequest)
			return
		}
	}

	next, err := NextDate(now, date, repeat)
	if err != nil {
		writeJson(w, map[string]any{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	w.Write([]byte(next))
}
