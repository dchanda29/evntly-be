package auth

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/dchanda29/evntly-be/internal/config"
	"github.com/dchanda29/evntly-be/internal/middleware"
	"github.com/dchanda29/evntly-be/internal/models"
	"github.com/dchanda29/evntly-be/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	users *mongo.Collection
	cfg   config.Config
}

type registerRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Role     string `json:"role"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func NewHandler(db *mongo.Database, cfg config.Config) *Handler {
	return &Handler{users: db.Collection("users"), cfg: cfg}
}

func (h *Handler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	role := "USER"
	if req.Role == "VENDOR" {
		role = "VENDOR"
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	existing := h.users.FindOne(ctx, bson.M{"email": req.Email})
	if existing.Err() == nil {
		response.Error(c, http.StatusConflict, "email already registered")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "could not secure password")
		return
	}

	now := time.Now()
	user := models.User{
		Name:         strings.TrimSpace(req.Name),
		Email:        req.Email,
		PasswordHash: string(hash),
		Role:         role,
		Plan:         "FREE",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	result, err := h.users.InsertOne(ctx, user)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "could not create user")
		return
	}
	user.ID = result.InsertedID.(primitive.ObjectID)
	response.Created(c, gin.H{"token": h.tokenFor(user), "user": user})
}

func (h *Handler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var user models.User
	err := h.users.FindOne(ctx, bson.M{"email": strings.ToLower(strings.TrimSpace(req.Email))}).Decode(&user)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		response.Error(c, http.StatusUnauthorized, "invalid email or password")
		return
	}

	response.OK(c, gin.H{"token": h.tokenFor(user), "user": user})
}

func (h *Handler) Me(c *gin.Context) {
	userID, _ := c.Get("userId")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var user models.User
	if err := h.users.FindOne(ctx, bson.M{"_id": userID}).Decode(&user); err != nil {
		response.Error(c, http.StatusNotFound, "user not found")
		return
	}

	response.OK(c, user)
}

func (h *Handler) tokenFor(user models.User) string {
	claims := middleware.Claims{
		UserID: user.ID.Hex(),
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte(h.cfg.JWTSecret))
	return signed
}
