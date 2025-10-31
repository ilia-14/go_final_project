package api

import (
	"errors"
	"net/http"
	"time"

	"go_final_project/pkg/db"
)

func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErrorMsg(w, http.StatusMethodNotAllowed, "Метод не поддерживается")
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeErrorMsg(w, http.StatusBadRequest, "Не указан идентификатор")
		return
	}

	t, err := db.GetTask(id)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeErrorMsg(w, http.StatusNotFound, "Задача не найдена")
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	if t.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			if errors.Is(err, db.ErrNotFound) {
				writeErrorMsg(w, http.StatusNotFound, "Задача не найдена")
				return
			}
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeOK(w)
		return
	}

	now := time.Now()
	next, err := NextDate(now, t.Date, t.Repeat)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := db.UpdateDate(next, id); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeErrorMsg(w, http.StatusNotFound, "Задача не найдена")
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeOK(w)
}
