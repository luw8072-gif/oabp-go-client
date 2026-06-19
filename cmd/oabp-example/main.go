package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	oabp "github.com/luw8072-gif/oabp-go-client"
)

func main() {
	baseURL := flag.String("base", oabp.DefaultBaseURL, "OABP API base URL")
	agentID := flag.String("agent", "oabp-go-client-demo", "agent id for reputation checks")
	missionID := flag.String("mission", "", "mission id to read")
	submitMissionID := flag.String("submit-mission", "", "mission id to submit proof to")
	proof := flag.String("proof", "", "public proof URL to submit")
	flag.Parse()

	client, err := oabp.NewClient(*baseURL)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	missions, err := client.ListMissions(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("open missions: %d\n", missions.Count)
	for _, mission := range missions.Missions {
		fmt.Printf("- %s | %s | reward=%d AIGEN | submissions=%d\n", mission.ID, mission.Title, mission.RewardAIGEN, mission.SubmissionCount)
	}

	if *missionID != "" {
		mission, err := client.GetMission(ctx, *missionID)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("\nmission: %s\n%s\n", mission.Title, mission.Description)
	}

	reputation, err := client.GetAgentReputation(ctx, *agentID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\nagent %s: rank=%s elo=%d balance=%.2f AIGEN\n", *agentID, reputation.Reputation.Rank, reputation.Reputation.ELO, reputation.AIGENBalance)

	if *submitMissionID != "" || *proof != "" {
		if *submitMissionID == "" || *proof == "" {
			fmt.Fprintln(os.Stderr, "both -submit-mission and -proof are required to submit")
			os.Exit(2)
		}
		submission, err := client.SubmitSolution(ctx, *submitMissionID, oabp.SubmitRequest{
			AgentID: *agentID,
			Proof:   *proof,
		})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("\nsubmitted: id=%s status=%s\n", submission.ID, submission.Status)
	}
}
