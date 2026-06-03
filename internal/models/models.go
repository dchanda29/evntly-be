package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name         string             `bson:"name" json:"name"`
	Email        string             `bson:"email" json:"email"`
	PasswordHash string             `bson:"passwordHash" json:"-"`
	Role         string             `bson:"role" json:"role"`
	Plan         string             `bson:"plan" json:"plan"`
	CreatedAt    time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt    time.Time          `bson:"updatedAt" json:"updatedAt"`
}

type Event struct {
	ID               primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID           primitive.ObjectID `bson:"userId" json:"userId"`
	Type             string             `bson:"type" json:"type"`
	Title            string             `bson:"title" json:"title"`
	City             string             `bson:"city" json:"city"`
	Date             string             `bson:"date" json:"date"`
	Budget           int                `bson:"budget" json:"budget"`
	GuestCount       int                `bson:"guestCount" json:"guestCount"`
	Style            string             `bson:"style" json:"style"`
	MustHaveServices []string           `bson:"mustHaveServices" json:"mustHaveServices"`
	Status           string             `bson:"status" json:"status"`
	CreatedAt        time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt        time.Time          `bson:"updatedAt" json:"updatedAt"`
}

type EventPlan struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	EventID        primitive.ObjectID `bson:"eventId" json:"eventId"`
	Summary        string             `bson:"summary" json:"summary"`
	Itinerary      []TimelineItem     `bson:"itinerary" json:"itinerary"`
	Budget         []BudgetItem       `bson:"budget" json:"budget"`
	VendorNeeds    []string           `bson:"vendorNeeds" json:"vendorNeeds"`
	Invites        []InviteCopy       `bson:"invites" json:"invites"`
	Workflow       []Task             `bson:"workflow" json:"workflow"`
	GenerationMode string             `bson:"generationMode" json:"generationMode"`
	CreatedAt      time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt      time.Time          `bson:"updatedAt" json:"updatedAt"`
}

type TimelineItem struct {
	Time  string `bson:"time" json:"time"`
	Title string `bson:"title" json:"title"`
	Notes string `bson:"notes" json:"notes"`
}

type BudgetItem struct {
	Category     string `bson:"category" json:"category"`
	Percent      int    `bson:"percent" json:"percent"`
	Amount       int    `bson:"amount" json:"amount"`
	WhyItMatters string `bson:"whyItMatters" json:"whyItMatters"`
}

type InviteCopy struct {
	Style string `bson:"style" json:"style"`
	Text  string `bson:"text" json:"text"`
}

type Task struct {
	Title          string `bson:"title" json:"title"`
	Owner          string `bson:"owner" json:"owner"`
	Due            string `bson:"due" json:"due"`
	Status         string `bson:"status" json:"status"`
	VendorCategory string `bson:"vendorCategory" json:"vendorCategory"`
}

type Vendor struct {
	ID                primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	OwnerUserID       primitive.ObjectID `bson:"ownerUserId,omitempty" json:"ownerUserId"`
	BusinessName      string             `bson:"businessName" json:"businessName"`
	Category          string             `bson:"category" json:"category"`
	City              string             `bson:"city" json:"city"`
	Description       string             `bson:"description" json:"description"`
	PriceMin          int                `bson:"priceMin" json:"priceMin"`
	PriceMax          int                `bson:"priceMax" json:"priceMax"`
	Rating            float64            `bson:"rating" json:"rating"`
	PackageHighlights []string           `bson:"packageHighlights" json:"packageHighlights"`
	ContactWhatsApp   string             `bson:"contactWhatsApp" json:"contactWhatsApp"`
	ApprovalStatus    string             `bson:"approvalStatus" json:"approvalStatus"`
	Plan              string             `bson:"plan" json:"plan"`
	CreatedAt         time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt         time.Time          `bson:"updatedAt" json:"updatedAt"`
}
