package rest

import (
    "net/http"

    "github.com/gin-gonic/gin"

    "github.com/benmunyasya/taskmanager/internal/users"
    "github.com/benmunyasya/taskmanager/internal/auth"
    "github.com/benmunyasya/taskmanager/internal/common"
)

type Handler struct {
    service *users.Service
}

func NewHandler(s *users.Service) *Handler {
    return &Handler{service: s}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
    r.POST("/register", h.Register)
    r.POST("/login", h.Login)
}

// POST /register → create a new user
func (h *Handler) Register(c *gin.Context) {
    var req struct {
        Username string `json:"username"`
        Password string `json:"password"`
    }
    if err := c.BindJSON(&req); err != nil {
        common.Error(c, http.StatusBadRequest, common.ErrInvalidRequest, err.Error())
        return
    }

    // Service handles hashing into Password_hash before saving
    user, err := h.service.Register(req.Username, req.Password)
    if err != nil {
        common.Error(c, http.StatusConflict, common.ErrConflict, err.Error())
        return
    }

    // Respond without exposing password_hash
    common.Success(c, http.StatusCreated, gin.H{
        "id":       user.ID,
        "username": user.Username,
    })
}

// POST /login → authenticate and return JWT
func (h *Handler) Login(c *gin.Context) {
    var req struct {
        Username string `json:"username"`
        Password string `json:"password"`
    }
    if err := c.BindJSON(&req); err != nil {
        common.Error(c, http.StatusBadRequest, common.ErrInvalidRequest, err.Error())
        return
    }

    user, err := h.service.Authenticate(req.Username, req.Password)
    if err != nil {
        common.Error(c, http.StatusUnauthorized, common.ErrUnauthorized, "invalid credentials")
        return
    }

    token, err := auth.GenerateToken(user.ID, user.Username)
    if err != nil {
        common.Error(c, http.StatusInternalServerError, common.ErrInternal, "could not generate token")
        return
    }

    common.Success(c, http.StatusOK, gin.H{"token": token})
}
