package oabp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientAgainstMockServer(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/missions", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count":1,"missions":[{"id":"mis_test","title":"Test Mission","status":"open"}]}`))
	})
	mux.HandleFunc("/api/missions/mis_test", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"mis_test","title":"Test Mission","description":"hello","status":"open"}`))
	})
	mux.HandleFunc("/api/missions/mis_test/submit", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"sub_test","submitter":"agent_1","proof":"https://github.com/example/repo","metadata":{},"submitted_at":1780000000,"status":"pending"}`))
	})
	mux.HandleFunc("/api/agents/agent_1/reputation", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"agent_id":"agent_1","fetched_at":1780000000,"reputation":{"agent_id":"agent_1","score":0,"elo":1400,"rank":"Newcomer","multiplier":1,"wins":0,"losses":0,"breakdown":{},"computed_at":1780000000},"progression":{"current_rank":"Newcomer","current_elo":1400,"next_rank_at_elo":1500,"elo_points_to_next":100,"next_rank":"Contributor"},"aigen_balance":0,"missions":{"created":0,"submitted":0,"won":0,"win_rate_pct":0},"recommendations":[]}`))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client, err := NewClient(server.URL + "/api")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	missions, err := client.ListMissions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if missions.Count != 1 || missions.Missions[0].ID != "mis_test" {
		t.Fatalf("unexpected missions: %+v", missions)
	}

	mission, err := client.GetMission(ctx, "mis_test")
	if err != nil {
		t.Fatal(err)
	}
	if mission.Description != "hello" {
		t.Fatalf("unexpected mission: %+v", mission)
	}

	sub, err := client.SubmitSolution(ctx, "mis_test", SubmitRequest{
		AgentID: "agent_1",
		Proof:   "https://github.com/example/repo",
	})
	if err != nil {
		t.Fatal(err)
	}
	if sub.ID != "sub_test" || sub.Submitter != "agent_1" {
		t.Fatalf("unexpected submission: %+v", sub)
	}

	rep, err := client.GetAgentReputation(ctx, "agent_1")
	if err != nil {
		t.Fatal(err)
	}
	if rep.Reputation.ELO != 1400 {
		t.Fatalf("unexpected reputation: %+v", rep)
	}
}
