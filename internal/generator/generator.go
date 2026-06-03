package generator

import (
	"fmt"
	"strings"

	"github.com/dchanda29/evntly-be/internal/models"
)

type Engine struct{}

func New() Engine {
	return Engine{}
}

func (Engine) Generate(event models.Event) models.EventPlan {
	profile := profileFor(event.Type)

	return models.EventPlan{
		EventID:        event.ID,
		Summary:        fmt.Sprintf("%s in %s for %d guests with a %s vibe.", profile.Label, event.City, event.GuestCount, event.Style),
		Itinerary:      itineraryFor(profile, event),
		Budget:         budgetFor(profile, event.Budget),
		VendorNeeds:    vendorNeedsFor(profile, event),
		Invites:        invitesFor(profile, event),
		Workflow:       workflowFor(profile),
		GenerationMode: "TEMPLATE",
	}
}

type eventProfile struct {
	Label       string
	Vendors     []string
	BudgetRules []budgetRule
}

type budgetRule struct {
	Category string
	Percent  int
	Why      string
}

func profileFor(eventType string) eventProfile {
	switch strings.ToLower(eventType) {
	case "wedding":
		return eventProfile{
			Label:   "Wedding celebration",
			Vendors: []string{"venue", "catering", "decor", "photography", "music", "logistics"},
			BudgetRules: []budgetRule{
				{"Venue", 30, "Sets capacity, location, and event flow"},
				{"Catering", 25, "Food quality strongly affects guest experience"},
				{"Decor", 15, "Creates the celebration look and theme"},
				{"Photography", 10, "Captures memories and social sharing"},
				{"Entertainment", 8, "Keeps the event energetic"},
				{"Logistics", 7, "Covers travel, setup, and support"},
				{"Buffer", 5, "Protects against last-minute changes"},
			},
		}
	case "creator":
		return eventProfile{
			Label:   "Creator event",
			Vendors: []string{"studio", "production", "photography", "makeup", "social media", "catering"},
			BudgetRules: []budgetRule{
				{"Venue or Studio", 25, "Controls the content backdrop and production comfort"},
				{"Production", 25, "Covers camera, lights, sound, and crew"},
				{"Talent and Styling", 15, "Improves on-camera quality"},
				{"Marketing", 15, "Drives reach and attendance"},
				{"Food and Hospitality", 10, "Keeps guests and crew comfortable"},
				{"Buffer", 10, "Handles retakes and extra production time"},
			},
		}
	case "college_fest":
		return eventProfile{
			Label:   "College fest",
			Vendors: []string{"stage", "sound", "lights", "security", "food stalls", "printing", "artists"},
			BudgetRules: []budgetRule{
				{"Stage, Sound, Lights", 25, "Core production for performances"},
				{"Artists and Guests", 20, "Main attraction for attendance"},
				{"Marketing", 12, "Builds registrations and sponsor visibility"},
				{"Permissions and Security", 10, "Keeps the fest compliant and controlled"},
				{"Food and Stalls", 10, "Adds convenience and vendor revenue"},
				{"Logistics", 8, "Supports movement, setup, and operations"},
				{"Sponsors and Branding", 8, "Improves commercial value"},
				{"Buffer", 7, "Handles overruns and emergency needs"},
			},
		}
	default:
		return eventProfile{
			Label:   "Birthday celebration",
			Vendors: []string{"venue", "cake", "decor", "photography", "entertainment", "catering"},
			BudgetRules: []budgetRule{
				{"Venue", 25, "Sets the size and mood"},
				{"Food and Cake", 25, "Most visible guest experience"},
				{"Decor", 18, "Creates the theme"},
				{"Entertainment", 12, "Keeps guests involved"},
				{"Photography", 10, "Captures the celebration"},
				{"Buffer", 10, "Covers last-minute needs"},
			},
		}
	}
}

func itineraryFor(profile eventProfile, event models.Event) []models.TimelineItem {
	return []models.TimelineItem{
		{Time: "T-7 days", Title: "Vendor confirmations", Notes: "Confirm availability, advance payments, and arrival windows."},
		{Time: "T-1 day", Title: "Final setup check", Notes: "Review guest count, layout, decor, and emergency contacts."},
		{Time: "Event start", Title: profile.Label + " opens", Notes: "Welcome guests and begin the planned flow."},
		{Time: "Mid event", Title: "Main moment", Notes: "Schedule the key ceremony, performance, cake cutting, or creator activation."},
		{Time: "Close", Title: "Wrap-up and vendor checkout", Notes: "Collect deliverables, clear payments, and capture feedback."},
	}
}

func budgetFor(profile eventProfile, budget int) []models.BudgetItem {
	items := make([]models.BudgetItem, 0, len(profile.BudgetRules))
	for _, rule := range profile.BudgetRules {
		items = append(items, models.BudgetItem{
			Category:     rule.Category,
			Percent:      rule.Percent,
			Amount:       budget * rule.Percent / 100,
			WhyItMatters: rule.Why,
		})
	}
	return items
}

func vendorNeedsFor(profile eventProfile, event models.Event) []string {
	needs := append([]string{}, profile.Vendors...)
	needs = append(needs, event.MustHaveServices...)
	return needs
}

func invitesFor(profile eventProfile, event models.Event) []models.InviteCopy {
	title := event.Title
	if title == "" {
		title = profile.Label
	}

	return []models.InviteCopy{
		{
			Style: "WhatsApp",
			Text:  fmt.Sprintf("You are invited to %s in %s on %s. Join us for a %s celebration planned with love.", title, event.City, event.Date, event.Style),
		},
		{
			Style: "Formal",
			Text:  fmt.Sprintf("We request the pleasure of your presence at %s, hosted in %s on %s.", title, event.City, event.Date),
		},
		{
			Style: "Instagram",
			Text:  fmt.Sprintf("%s is happening in %s. %s vibes, great people, and a day to remember.", title, event.City, titleCase(event.Style)),
		},
	}
}

func workflowFor(profile eventProfile) []models.Task {
	return []models.Task{
		{Title: "Lock event requirements", Owner: "Planner", Due: "T-30 days", Status: "TODO", VendorCategory: "planning"},
		{Title: "Shortlist vendors", Owner: "Planner", Due: "T-21 days", Status: "TODO", VendorCategory: "vendors"},
		{Title: "Confirm packages and advance", Owner: "Planner", Due: "T-14 days", Status: "TODO", VendorCategory: "payments"},
		{Title: "Share final timeline with vendors", Owner: "Planner", Due: "T-3 days", Status: "TODO", VendorCategory: "coordination"},
		{Title: "Run event-day checklist", Owner: "Coordinator", Due: "Event day", Status: "TODO", VendorCategory: "operations"},
		{Title: "Collect photos, invoices, and feedback", Owner: "Planner", Due: "T+1 day", Status: "TODO", VendorCategory: "wrap-up"},
	}
}

func titleCase(value string) string {
	words := strings.Fields(value)
	for index, word := range words {
		if len(word) == 0 {
			continue
		}
		words[index] = strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
	}
	return strings.Join(words, " ")
}
