package rest

import (
    "strconv"
    "net/http"
    "github.com/gin-gonic/gin"

    "github.com/benmunyasya/taskmanager/internal/tasks"
    "github.com/benmunyasya/taskmanager/internal/tasks/model"
    "github.com/benmunyasya/taskmanager/internal/common"
)

type Handler struct {
    service *tasks.Service
}

func NewHandler(s *tasks.Service) *Handler {
    return &Handler{service: s}
}

func (h *Handler) RegisterRoutes(r *gin.RouterGroup) {
    r.GET("/tasks", h.GetTasks)
    r.POST("/tasks", h.CreateTask)
    r.PUT("/tasks/:id", h.UpdateTask)
    r.DELETE("/tasks/:id", h.DeleteTask)
    r.GET("/tasks/status/:status", h.FilterByStatus)
}

// GET /tasks → only tasks for logged-in user
func (h *Handler) GetTasks(c *gin.Context) {
    userID := c.GetInt("userID")
    tasks, err := h.service.GetAll(userID)
    if err != nil {
        common.Error(c, http.StatusInternalServerError, common.ErrInternal, err.Error())
        return
    }
    common.Success(c, http.StatusOK, tasks)
}

// POST /tasks → create task for logged-in user
func (h *Handler) CreateTask(c *gin.Context) {
    userID := c.GetInt("userID")
    username := c.GetString("username")

    var newTask model.Task
    if !common.BindAndValidate(c, &newTask) {
        return
    }

    // Stamp ownership
    newTask.UserID = userID
    newTask.CreatedBy = username

    task, err := h.service.Create(newTask, userID)
    if err != nil {
        common.Error(c, http.StatusInternalServerError, common.ErrInternal, err.Error())
        return
    }

    common.Success(c, http.StatusCreated, task)
}


// PUT /tasks/:id → update task for logged-in user
func (h *Handler) UpdateTask(c *gin.Context) {
    userID := c.GetInt("userID")
    id, _ := strconv.Atoi(c.Param("id"))
    var updated model.Task

    if !common.BindAndValidate(c, &updated) {
        return
    }

    task, err := h.service.Update(id, updated, userID)
    if err != nil {
        if err.Error() == "not authorized to update this task" {
            common.Error(c, http.StatusForbidden, common.ErrForbidden, err.Error())
            return
        }
        common.Error(c, http.StatusNotFound, common.ErrNotFound, err.Error())
        return
    }
    common.Success(c, http.StatusOK, task)
}

// DELETE /tasks/:id → delete task for logged-in user
func (h *Handler) DeleteTask(c *gin.Context) {
    userID := c.GetInt("userID")
    id, _ := strconv.Atoi(c.Param("id"))
    err := h.service.Delete(id, userID)
    if err != nil {
        if err.Error() == "not authorized to delete this task" {
            common.Error(c, http.StatusForbidden, common.ErrForbidden, err.Error())
            return
        }
        common.Error(c, http.StatusNotFound, common.ErrNotFound, err.Error())
        return
    }
    common.Success(c, http.StatusNoContent, nil)
}

// GET /tasks/status/:status → filter tasks by status for logged-in user
func (h *Handler) FilterByStatus(c *gin.Context) {
    userID := c.GetInt("userID")
    status := model.Status(c.Param("status"))
    tasks, err := h.service.FilterByStatus(userID, status)
    if err != nil {
        common.Error(c, http.StatusInternalServerError, common.ErrInternal, err.Error())
        return
    }
    common.Success(c, http.StatusOK, tasks)
}
