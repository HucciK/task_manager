package tasks

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"task_manager/internal/core"

	"github.com/go-chi/chi/v5"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

type TasksUsecase interface {
	CreateTask(ctx context.Context, create core.TaskCreate) (core.Task, error)
	GetTasks(ctx context.Context, params core.GetTasksParams) ([]core.Task, error)
	EditTask(ctx context.Context, edit core.TaskEdit) (core.Task, error)
	GetTaskHistory(ctx context.Context, id uint64) ([]core.TaskHistory, error)
}
type Handler struct {
	usecase TasksUsecase
}

func NewHandler(uc TasksUsecase) *Handler {
	return &Handler{
		usecase: uc,
	}
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	userId, ok := core.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		encode(w, createTaskResponse{Success: false, ErrorMessage: fmt.Errorf("%w: unauthorized", core.ErrInvalidRequest).Error()})
		return
	}
	var req createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		encode(w, createTaskResponse{Success: false, ErrorMessage: fmt.Errorf("%w: unparsable JSON", core.ErrInvalidRequest).Error()})
		return
	}
	create := core.TaskCreate{
		TeamID:      req.TeamID,
		AssigneeID:  req.AssigneeID,
		CreatorID:   userId,
		Description: req.Description,
	}
	task, err := h.usecase.CreateTask(r.Context(), create)
	if err != nil {
		encode(w, createTaskResponse{Success: false, ErrorMessage: err.Error()})
		return
	}

	encode(w, createTaskResponse{Success: true, Task: &task})
}

func (h *Handler) GetTasks(w http.ResponseWriter, r *http.Request) {
	queries, err := convertQueries([]string{"team_id", "assignee_id", "page", "page_size"}, r.URL.Query())
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		encode(w, getTasksResponse{Success: false, ErrorMessage: fmt.Errorf("%w: invalid query params", core.ErrInvalidRequest).Error()})
		return
	}
	if queries["team_id"] == 0 {
		w.WriteHeader(http.StatusBadRequest)
		encode(w, getTasksResponse{Success: false, ErrorMessage: fmt.Errorf("%w: team_id is required", core.ErrInvalidRequest).Error()})
		return
	}
	if queries["page_size"] > maxPageSize {
		queries["page_size"] = maxPageSize
	}
	if queries["page_size"] == 0 {
		queries["page_size"] = defaultPageSize
	}
	if queries["page"] == 0 {
		queries["page"] = 1
	}
	params := core.GetTasksParams{
		TeamID:     queries["team_id"],
		AssigneeID: queries["assignee_id"],
		Page:       uint32(queries["page"]),
		PageSize:   uint32(queries["page_size"]),
	}
	tasks, err := h.usecase.GetTasks(r.Context(), params)
	if err != nil {
		encode(w, getTasksResponse{Success: false, ErrorMessage: err.Error()})
		return
	}
	encode(w, getTasksResponse{Success: true, Tasks: tasks})
}

func (h *Handler) EditTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := core.UserIDFromContext(r.Context())
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		encode(w, editTaskResponse{Success: false})
		return
	}
	taskID, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		encode(w, editTaskResponse{Success: false, ErrorMessage: fmt.Errorf("%w: invalid task id", core.ErrInvalidRequest).Error()})
		return
	}
	var req editTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		encode(w, editTaskResponse{Success: false, ErrorMessage: fmt.Errorf("%w: unparsable JSON", core.ErrInvalidRequest).Error()})
		return
	}
	edit := core.TaskEdit{
		TaskID:      taskID,
		EditorID:    userID,
		Status:      req.Status,
		Description: req.Description,
	}
	task, err := h.usecase.EditTask(r.Context(), edit)
	if err != nil {
		encode(w, editTaskResponse{Success: false, ErrorMessage: err.Error()})
		return
	}

	encode(w, editTaskResponse{Success: true, Task: &task})
}

func (h *Handler) GetTaskHistory(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	history, err := h.usecase.GetTaskHistory(r.Context(), taskID)
	if err != nil {
		encode(w, taskHistoryResponse{Success: false, ErrorMessage: err.Error()})
		return
	}
	encode(w, taskHistoryResponse{Success: true, History: history})
}

func encode(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func convertQueries(queries []string, values url.Values) (map[string]uint64, error) {
	result := make(map[string]uint64, len(queries))
	for _, q := range queries {
		v := values.Get(q)
		if v == "" {
			result[q] = 0
		} else {
			i, err := strconv.ParseUint(v, 10, 64)
			if err != nil {
				return nil, err
			}
			result[q] = i
		}
	}
	return result, nil
}
