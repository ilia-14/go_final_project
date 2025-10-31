package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"go_final_project/pkg/db"
)

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		editTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		writeErrorMsg(w, http.StatusMethodNotAllowed, "unsupported method")
	}
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if task.Title == "" {
		writeErrorMsg(w, http.StatusBadRequest, "Не указан заголовок задачи")
		return
	}

	if err := checkDate(&task); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"id": strconv.FormatInt(id, 10)})
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeErrorMsg(w, http.StatusBadRequest, "Не указан идентификатор")
		return
	}

	t, err := db.GetTask(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	if t == nil {
		writeErrorMsg(w, http.StatusNotFound, "Задача не найдена")
		return
	}

	writeJSON(w, http.StatusOK, t)
}

func editTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if task.ID == "" {
		writeErrorMsg(w, http.StatusBadRequest, "Не указан идентификатор")
		return
	}
	if task.Title == "" {
		writeErrorMsg(w, http.StatusBadRequest, "Не указан заголовок задачи")
		return
	}

	if err := checkDate(&task); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	if err := db.UpdateTask(&task); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeErrorMsg(w, http.StatusNotFound, "Задача не найдена")
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeOK(w)
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeErrorMsg(w, http.StatusBadRequest, "Не указан идентификатор")
		return
	}

	if err := db.DeleteTask(id); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeErrorMsg(w, http.StatusNotFound, "Задача не найдена")
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	writeOK(w)
}

func checkDate(task *db.Task) error {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	if task.Date == "" {
		task.Date = now.Format(DateLayout)
	}

	t, err := time.ParseInLocation(DateLayout, task.Date, now.Location())
	if err != nil {
		return err
	}
	taskDay := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())

	if task.Repeat != "" {
		if _, err := NextDate(now, task.Date, task.Repeat); err != nil {
			return err
		}
	}

	if taskDay.Before(today) {
		if task.Repeat == "" {
			task.Date = now.Format(DateLayout)
		} else {
			next, _ := NextDate(now, task.Date, task.Repeat)
			task.Date = next
		}
	}

	return nil
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeOK(w http.ResponseWriter) {
	writeJSON(w, http.StatusOK, struct{}{})
}

func writeError(w http.ResponseWriter, status int, err error) {
	msg := "unknown error"
	if err != nil {
		msg = err.Error()
	}
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeErrorMsg(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
