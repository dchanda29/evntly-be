package vendors

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/dchanda29/evntly-be/internal/models"
	"github.com/dchanda29/evntly-be/pkg/response"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Handler struct {
	vendors *mongo.Collection
}

type createVendorRequest struct {
	BusinessName      string   `json:"businessName" binding:"required"`
	Category          string   `json:"category" binding:"required"`
	City              string   `json:"city" binding:"required"`
	Description       string   `json:"description" binding:"required"`
	PriceMin          int      `json:"priceMin" binding:"required,min=0"`
	PriceMax          int      `json:"priceMax" binding:"required,min=1"`
	Rating            float64  `json:"rating"`
	PackageHighlights []string `json:"packageHighlights"`
	ContactWhatsApp   string   `json:"contactWhatsApp" binding:"required"`
}

type scoredVendor struct {
	models.Vendor
	Score int `json:"score"`
}

func NewHandler(db *mongo.Database) *Handler {
	return &Handler{vendors: db.Collection("vendors")}
}

func (h *Handler) Create(c *gin.Context) {
	var req createVendorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	ownerID := c.MustGet("userId").(primitive.ObjectID)
	now := time.Now()
	vendor := models.Vendor{
		OwnerUserID:       ownerID,
		BusinessName:      req.BusinessName,
		Category:          strings.ToLower(req.Category),
		City:              req.City,
		Description:       req.Description,
		PriceMin:          req.PriceMin,
		PriceMax:          req.PriceMax,
		Rating:            req.Rating,
		PackageHighlights: req.PackageHighlights,
		ContactWhatsApp:   req.ContactWhatsApp,
		ApprovalStatus:    "PENDING",
		Plan:              "FREE_VENDOR",
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	result, err := h.vendors.InsertOne(ctx, vendor)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "could not create vendor")
		return
	}
	vendor.ID = result.InsertedID.(primitive.ObjectID)
	response.Created(c, vendor)
}

func (h *Handler) List(c *gin.Context) {
	filter := bson.M{"approvalStatus": bson.M{"$in": []string{"APPROVED", "PENDING"}}}
	if city := c.Query("city"); city != "" {
		filter["city"] = city
	}
	if category := c.Query("category"); category != "" {
		filter["category"] = strings.ToLower(category)
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	cursor, err := h.vendors.Find(ctx, filter)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "could not list vendors")
		return
	}
	defer cursor.Close(ctx)

	var vendors []models.Vendor
	if err := cursor.All(ctx, &vendors); err != nil {
		response.Error(c, http.StatusInternalServerError, "could not decode vendors")
		return
	}
	response.OK(c, vendors)
}

func (h *Handler) Get(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid vendor id")
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var vendor models.Vendor
	if err := h.vendors.FindOne(ctx, bson.M{"_id": id}).Decode(&vendor); err != nil {
		response.Error(c, http.StatusNotFound, "vendor not found")
		return
	}
	response.OK(c, vendor)
}

func (h *Handler) Compare(c *gin.Context) {
	city := c.Query("city")
	category := strings.ToLower(c.Query("category"))
	budget := parseBudget(c.Query("budget"))

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	cursor, err := h.vendors.Find(ctx, bson.M{"approvalStatus": bson.M{"$in": []string{"APPROVED", "PENDING"}}})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "could not compare vendors")
		return
	}
	defer cursor.Close(ctx)

	var vendors []models.Vendor
	if err := cursor.All(ctx, &vendors); err != nil {
		response.Error(c, http.StatusInternalServerError, "could not decode vendors")
		return
	}

	scored := make([]scoredVendor, 0, len(vendors))
	for _, vendor := range vendors {
		scored = append(scored, scoredVendor{Vendor: vendor, Score: scoreVendor(vendor, city, category, budget)})
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	response.OK(c, scored)
}

func (h *Handler) MyLeads(c *gin.Context) {
	response.OK(c, []gin.H{})
}

func scoreVendor(vendor models.Vendor, city string, category string, budget int) int {
	score := 0
	if strings.EqualFold(vendor.City, city) {
		score += 30
	}
	if category != "" && vendor.Category == category {
		score += 25
	}
	if budget > 0 && vendor.PriceMin <= budget && vendor.PriceMax >= budget {
		score += 20
	}
	score += int(vendor.Rating * 4)
	if vendor.Plan == "FEATURED_VENDOR" {
		score += 18
	}
	if vendor.ApprovalStatus == "APPROVED" {
		score += 10
	}
	return score
}

func parseBudget(raw string) int {
	value := 0
	for _, r := range raw {
		if r < '0' || r > '9' {
			continue
		}
		value = value*10 + int(r-'0')
	}
	return value
}
