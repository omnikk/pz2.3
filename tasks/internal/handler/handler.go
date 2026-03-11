package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/omnikk/pz3/shared/middleware"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	log      *logrus.Entry
	authAddr string
}

func New(log *logrus.Entry, authAddr string) *Handler {
	return &Handler{log: log, authAddr: authAddr}
}

type Task struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	DueDate     string `json:"due_date"`
}

func (h *Handler) verifyToken(r *http.Request, requestID string) bool {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/v1/auth/verify", h.authAddr), nil)
	if err != nil {
		h.log.WithFields(logrus.Fields{
			"request_id": requestID,
			"component":  "auth_client",
			"error":      err.Error(),
		}).Error("failed to build auth request")
		return false
	}

	req.Header.Set("Authorization", r.Header.Get("Authorization"))
	req.Header.Set("X-Request-ID", requestID) // прокидываем тот же request-id

	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		h.log.WithFields(logrus.Fields{
			"request_id": requestID,
			"component":  "auth_client",
			"error":      err.Error(),
		}).Error("auth service request failed")
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}

func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	requestID := middleware.GetRequestID(r.Context())
	log := h.log.WithFields(logrus.Fields{
		"request_id": requestID,
		"component":  "handler",
	})

	if !h.verifyToken(r, requestID) {
		log.Warn("unauthorized request to list tasks")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
		return
	}

	tasks := []Task{
		{Title: "Implement logging", Description: "Add logrus to services", DueDate: "2026-01-12"},
		{Title: "Write tests", Description: "Cover handlers with tests", DueDate: "2026-01-15"},
	}

	log.Info("tasks listed successfully")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	requestID := middleware.GetRequestID(r.Context())
	log := h.log.WithFields(logrus.Fields{
		"request_id": requestID,
		"component":  "handler",
	})

	if !h.verifyToken(r, requestID) {
		log.Warn("unauthorized request to create task")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
		return
	}

	var task Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		log.WithField("error", err.Error()).Error("failed to decode request body")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid request body"})
		return
	}

	log.WithFields(logrus.Fields{
		"title":    task.Title,
		"due_date": task.DueDate,
	}).Info("task created successfully")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)
}
