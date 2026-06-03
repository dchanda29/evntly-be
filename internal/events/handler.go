package events

import (
	"context"
	"net/http"
	"time"

	"github.com/dchanda29/evntly-be/internal/generator"
	"github.com/dchanda29/evntly-be/internal/models"
	"github.com/dchanda29/evntly-be/pkg/response"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Handler struct {
	events *mongo.Collection
	plans  *mongo.Collection
	engine generator.Engine
}

type upsertEventRequest struct {
	Type             string   `json:"type" binding:"required"`
	Title            string   `json:"title" binding:"required"`
	City             string   `json:"city" binding:"required"`
	Date             string   `json:"date" binding:"required"`
	Budget           int      `json:"budget" binding:"required,min=1"`
	GuestCount       int      `json:"guestCount" binding:"required,min=1"`
	Style            string   `json:"style" binding:"required"`
	MustHaveServices []string `json:"mustHaveServices"`
}

func NewHandler(db *mongo.Database) *Handler {
	return &Handler{
		events: db.Collection("events"),
		plans:  db.Collection("event_plans"),
		engine: generator.New(),
	}
}

func (h *Handler) Create(c *gin.Context) {
	var req upsertEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	userID := c.MustGet("userId").(primitive.ObjectID)
	now := time.Now()
	event := models.Event{
		UserID:           userID,
		Type:             req.Type,
		Title:            req.Title,
		City:             req.City,
		Date:             req.Date,
		Budget:           req.Budget,
		GuestCount:       req.GuestCount,
		Style:            req.Style,
		MustHaveServices: req.MustHaveServices,
		Status:           "planning",
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	result, err := h.events.InsertOne(ctx, event)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "could not create event")
		return
	}
	event.ID = result.InsertedID.(primitive.ObjectID)
	response.Created(c, event)
}

func (h *Handler) List(c *gin.Context) {
	userID := c.MustGet("userId").(primitive.ObjectID)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	cursor, err := h.events.Find(ctx, bson.M{"userId": userID})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "could not list events")
		return
	}
	defer cursor.Close(ctx)

	var events []models.Event
	if err := cursor.All(ctx, &events); err != nil {
		response.Error(c, http.StatusInternalServerError, "could not decode events")
		return
	}
	response.OK(c, events)
}

func (h *Handler) Get(c *gin.Context) {
	event, ok := h.findOwnedEvent(c)
	if !ok {
		return
	}
	response.OK(c, event)
}

func (h *Handler) Update(c *gin.Context) {
	eventID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid event id")
		return
	}

	var req upsertEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	userID := c.MustGet("userId").(primitive.ObjectID)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	update := bson.M{"$set": bson.M{
		"type": req.Type, "title": req.Title, "city": req.City, "date": req.Date,
		"budget": req.Budget, "guestCount": req.GuestCount, "style": req.Style,
		"mustHaveServices": req.MustHaveServices, "updatedAt": time.Now(),
	}}

	result, err := h.events.UpdateOne(ctx, bson.M{"_id": eventID, "userId": userID}, update)
	if err != nil || result.MatchedCount == 0 {
		response.Error(c, http.StatusNotFound, "event not found")
		return
	}

	var event models.Event
	_ = h.events.FindOne(ctx, bson.M{"_id": eventID, "userId": userID}).Decode(&event)
	response.OK(c, event)
}

func (h *Handler) Delete(c *gin.Context) {
	eventID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid event id")
		return
	}

	userID := c.MustGet("userId").(primitive.ObjectID)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	result, err := h.events.DeleteOne(ctx, bson.M{"_id": eventID, "userId": userID})
	if err != nil || result.DeletedCount == 0 {
		response.Error(c, http.StatusNotFound, "event not found")
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

func (h *Handler) GenerateAll(c *gin.Context) {
	event, ok := h.findOwnedEvent(c)
	if !ok {
		return
	}

	plan := h.engine.Generate(event)
	now := time.Now()
	plan.CreatedAt = now
	plan.UpdatedAt = now

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	_, _ = h.plans.DeleteMany(ctx, bson.M{"eventId": event.ID})
	result, err := h.plans.InsertOne(ctx, plan)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "could not save generated plan")
		return
	}
	plan.ID = result.InsertedID.(primitive.ObjectID)
	response.Created(c, plan)
}

func (h *Handler) findOwnedEvent(c *gin.Context) (models.Event, bool) {
	eventID, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid event id")
		return models.Event{}, false
	}

	userID := c.MustGet("userId").(primitive.ObjectID)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var event models.Event
	if err := h.events.FindOne(ctx, bson.M{"_id": eventID, "userId": userID}).Decode(&event); err != nil {
		response.Error(c, http.StatusNotFound, "event not found")
		return models.Event{}, false
	}
	return event, true
}
