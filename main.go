package main

import (
	"context"
	"fmt"
	"log"
	"os"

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
	defer client.Close()

	// Get user info
	user, err := client.User.Get(ctx)
	if err != nil {
		log.Fatalf("Failed to get user: %v", err)
	}
	fmt.Printf("User: %s %s (Athlete ID: %d)\n", user.FirstName, user.LastName, user.AthleteID)

	// Get current fitness metrics
	fitness, err := client.Fitness.GetCurrent(ctx)
	if err != nil {
		log.Fatalf("Failed to get fitness: %v", err)
	}
	fmt.Printf("Fitness: CTL=%.1f, ATL=%.1f, TSB=%.1f\n", fitness.CTL, fitness.ATL, fitness.TSB)

	// Get current week's workouts
	workouts, err := client.Workouts.GetCurrentWeek(ctx, nil)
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
