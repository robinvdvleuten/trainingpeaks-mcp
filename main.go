package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/robinvdvleuten/trainingpeaks-mcp/api"
	"github.com/robinvdvleuten/trainingpeaks-mcp/auth"
)

func main() {
	username := os.Getenv("TP_USERNAME")
	password := os.Getenv("TP_PASSWORD")

	if username == "" || password == "" {
		log.Fatal("TP_USERNAME and TP_PASSWORD environment variables are required")
	}

	ctx := context.Background()

	tokenSource := auth.NewSessionSource(
		auth.Credentials{Username: username, Password: password},
		auth.WithHeadless(true),
	)

	client, err := api.NewClient(
		api.WithTokenSource(tokenSource),
	)
	if err != nil {
		log.Fatal(err)
	}

	// Get user info
	user, err := client.User.Get(ctx)
	if err != nil {
		log.Fatalf("Failed to get user: %v", err)
	}
	fmt.Printf("User: %s %s (Athlete ID: %d)\n", user.FirstName, user.LastName, user.AthleteID)

	// Get performance metrics (CTL/ATL/TSB) for the past year
	today := time.Now()
	startDate := today.AddDate(-1, 0, 0).Format("2006-01-02")
	endDate := today.Format("2006-01-02")

	perfData, err := client.Performance.GetData(ctx, user.AthleteID, startDate, endDate)
	if err != nil {
		log.Fatalf("Failed to get performance: %v", err)
	}
	if len(perfData) > 0 {
		latest := perfData[len(perfData)-1]
		fmt.Printf("Performance (%s): CTL=%.1f, ATL=%.1f, TSB=%.1f\n", latest.Date, latest.CTL, latest.ATL, latest.TSB)
	}

	// Get this week's workouts
	now := time.Now()
	weekday := int(now.Weekday())
	daysToMonday := weekday - 1
	if weekday == 0 {
		daysToMonday = 6
	}
	weekStart := now.AddDate(0, 0, -daysToMonday).Format("2006-01-02")
	weekEnd := now.AddDate(0, 0, 7-daysToMonday-1).Format("2006-01-02")

	workouts, err := client.Workouts.List(ctx, user.AthleteID, weekStart, weekEnd, nil)
	if err != nil {
		log.Fatalf("Failed to get workouts: %v", err)
	}
	fmt.Printf("Workouts this week: %d\n", len(workouts))
	for _, w := range workouts {
		title := "Untitled"
		if w.Title != nil {
			title = *w.Title
		}
		fmt.Printf("  - %s: %s (%s)\n", w.WorkoutDay, title, w.WorkoutType)
	}
}
