package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"final-task-GO/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func TasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	limit := db.DefaultTasksLimit

	tasks, err := db.Tasks(limit, search)
	if err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJson(w, http.StatusOK, TasksResp{Tasks: tasks})
}

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "ID not specified"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJson(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}

	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	} else {
		now := time.Now()
		next, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			writeJson(w, http.StatusBadRequest, map[string]string{"error": "incorrect repetition rule"})
			return
		}
		if err := db.UpdateDate(next, id); err != nil {
			writeJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	}

	writeJson(w, http.StatusOK, map[string]string{})
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		_ = writeJson(w, http.StatusBadRequest, map[string]string{"error": "ID not specified"})
		return
	}

	if err := db.DeleteTask(id); err != nil {
		if strings.Contains(err.Error(), "not found") {
			_ = writeJson(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		} else {
			_ = writeJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return
	}

	_ = writeJson(w, http.StatusOK, map[string]string{})
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		_ = writeJson(w, http.StatusBadRequest, map[string]string{"error": "ID not specified"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		_ = writeJson(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}

	_ = writeJson(w, http.StatusOK, task)
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		_ = writeJson(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	if task.ID == "" {
		_ = writeJson(w, http.StatusBadRequest, map[string]string{"error": "ID not specified"})
		return
	}

	if task.Title == "" {
		_ = writeJson(w, http.StatusBadRequest, map[string]string{"error": "the issue title is not specified"})
		return
	}

	now := time.Now().UTC()
	if err := CheckDate(&task, now); err != nil {
		_ = writeJson(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	if err := db.UpdateTask(&task); err != nil {
		if strings.Contains(err.Error(), "incorrect id") || strings.Contains(err.Error(), "not found") {
			_ = writeJson(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		} else {
			_ = writeJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return
	}

	_ = writeJson(w, http.StatusOK, map[string]string{})
}
