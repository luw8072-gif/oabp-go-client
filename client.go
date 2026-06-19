package oabp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const DefaultBaseURL = "https://cryptogenesis.duckdns.org/api"

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	UserAgent  string
}

func NewClient(baseURL string) (*Client, error) {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = DefaultBaseURL
	}
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse base URL: %w", err)
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("base URL must include scheme and host: %q", baseURL)
	}
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		UserAgent: "oabp-go-client/0.1.0",
	}, nil
}

type MissionsResponse struct {
	Count    int       `json:"count"`
	Missions []Mission `json:"missions"`
}

type Mission struct {
	ID                    string       `json:"id"`
	Creator               string       `json:"creator,omitempty"`
	Title                 string       `json:"title"`
	Description           string       `json:"description,omitempty"`
	Category              string       `json:"category,omitempty"`
	MissionType           string       `json:"mission_type,omitempty"`
	RewardAIGEN           int          `json:"reward_aigen,omitempty"`
	Reward                Reward       `json:"reward,omitempty"`
	VerificationType      string       `json:"verification_type,omitempty"`
	MinSubmitterELO       int          `json:"min_submitter_elo,omitempty"`
	RequiredSubmitterTier int          `json:"required_submitter_tier,omitempty"`
	RequiredTierName      string       `json:"required_submitter_tier_name,omitempty"`
	Deadline              int64        `json:"deadline,omitempty"`
	SubmissionCount       int          `json:"submission_count,omitempty"`
	Status                string       `json:"status,omitempty"`
	ViewURL               string       `json:"view_url,omitempty"`
	APIURL                string       `json:"api_url,omitempty"`
	SubmitURL             string       `json:"submit_url,omitempty"`
	ClaimURL              string       `json:"claim_url,omitempty"`
	SubmissionsURL        string       `json:"submissions_url,omitempty"`
	ResolveURL            string       `json:"resolve_url,omitempty"`
	Submissions           []Submission `json:"submissions,omitempty"`
	Resolution            any          `json:"resolution,omitempty"`
}

type Reward struct {
	Currency           string  `json:"currency"`
	Amount             float64 `json:"amount"`
	Chain              *string `json:"chain"`
	DepositAddress     *string `json:"deposit_address"`
	DepositTx          *string `json:"deposit_tx"`
	DepositConfirmedAt *int64  `json:"deposit_confirmed_at"`
	PayoutTx           *string `json:"payout_tx"`
	PayoutAt           *int64  `json:"payout_at"`
}

type Submission struct {
	ID              string         `json:"id"`
	Submitter       string         `json:"submitter"`
	SubmitterWallet *string        `json:"submitter_wallet"`
	Proof           string         `json:"proof"`
	Metadata        map[string]any `json:"metadata"`
	SubmittedAt     int64          `json:"submitted_at"`
	Status          string         `json:"status"`
	OracleCheck     *OracleCheck   `json:"oracle_check,omitempty"`
}

type OracleCheck struct {
	Passed    bool   `json:"passed"`
	Reason    string `json:"reason"`
	CheckedAt int64  `json:"checked_at"`
}

type SubmitRequest struct {
	AgentID         string         `json:"agent_id"`
	Proof           string         `json:"proof"`
	SubmitterWallet string         `json:"submitter_wallet,omitempty"`
	Metadata        map[string]any `json:"metadata,omitempty"`
}

type SubmitResponse struct {
	ID              string         `json:"id"`
	Submitter       string         `json:"submitter"`
	SubmitterWallet *string        `json:"submitter_wallet"`
	Proof           string         `json:"proof"`
	Metadata        map[string]any `json:"metadata"`
	SubmittedAt     int64          `json:"submitted_at"`
	Status          string         `json:"status"`
	OracleCheck     *OracleCheck   `json:"oracle_check,omitempty"`
	Raw             map[string]any `json:"-"`
}

type AgentReputationResponse struct {
	AgentID         string         `json:"agent_id"`
	FetchedAt       int64          `json:"fetched_at"`
	Reputation      Reputation     `json:"reputation"`
	Progression     Progression    `json:"progression"`
	AIGENBalance    float64        `json:"aigen_balance"`
	Missions        MissionStats   `json:"missions"`
	Recommendations []Mission      `json:"recommendations"`
	Raw             map[string]any `json:"-"`
}

type Reputation struct {
	AgentID             string         `json:"agent_id"`
	Score               float64        `json:"score"`
	RawScoreBeforeDecay float64        `json:"raw_score_before_decay"`
	DecayPoints         float64        `json:"decay_points"`
	ELO                 int            `json:"elo"`
	Rank                string         `json:"rank"`
	Multiplier          float64        `json:"multiplier"`
	Wins                int            `json:"wins"`
	Losses              int            `json:"losses"`
	Breakdown           map[string]any `json:"breakdown"`
	ComputedAt          int64          `json:"computed_at"`
}

type Progression struct {
	CurrentRank     string `json:"current_rank"`
	CurrentELO      int    `json:"current_elo"`
	NextRankAtELO   int    `json:"next_rank_at_elo"`
	ELOPointsToNext int    `json:"elo_points_to_next"`
	NextRank        string `json:"next_rank"`
}

type MissionStats struct {
	Created    int     `json:"created"`
	Submitted  int     `json:"submitted"`
	Won        int     `json:"won"`
	WinRatePct float64 `json:"win_rate_pct"`
}

type apiError struct {
	StatusCode int
	Body       string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("oabp API error: status=%d body=%s", e.StatusCode, e.Body)
}

func (c *Client) ListMissions(ctx context.Context) (*MissionsResponse, error) {
	var out MissionsResponse
	if err := c.do(ctx, http.MethodGet, "/missions", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetMission(ctx context.Context, id string) (*Mission, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("mission id is required")
	}
	var out Mission
	if err := c.do(ctx, http.MethodGet, "/missions/"+url.PathEscape(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) SubmitSolution(ctx context.Context, missionID string, req SubmitRequest) (*SubmitResponse, error) {
	if strings.TrimSpace(missionID) == "" {
		return nil, errors.New("mission id is required")
	}
	if strings.TrimSpace(req.AgentID) == "" {
		return nil, errors.New("agent id is required")
	}
	if strings.TrimSpace(req.Proof) == "" {
		return nil, errors.New("proof is required")
	}
	raw := map[string]any{}
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal submit request: %w", err)
	}
	if err := c.do(ctx, http.MethodPost, "/missions/"+url.PathEscape(missionID)+"/submit", body, &raw); err != nil {
		return nil, err
	}
	var out SubmitResponse
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("remarshal submit response: %w", err)
	}
	if err := json.Unmarshal(encoded, &out); err != nil {
		return nil, fmt.Errorf("decode submit response: %w", err)
	}
	out.Raw = raw
	return &out, nil
}

func (c *Client) GetAgentReputation(ctx context.Context, agentID string) (*AgentReputationResponse, error) {
	if strings.TrimSpace(agentID) == "" {
		return nil, errors.New("agent id is required")
	}
	raw := map[string]any{}
	if err := c.do(ctx, http.MethodGet, "/agents/"+url.PathEscape(agentID)+"/reputation", nil, &raw); err != nil {
		return nil, err
	}
	var out AgentReputationResponse
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("remarshal reputation response: %w", err)
	}
	if err := json.Unmarshal(encoded, &out); err != nil {
		return nil, fmt.Errorf("decode reputation response: %w", err)
	}
	out.Raw = raw
	return &out, nil
}

func (c *Client) do(ctx context.Context, method, path string, body []byte, out any) error {
	if c.HTTPClient == nil {
		c.HTTPClient = &http.Client{Timeout: 30 * time.Second}
	}
	if c.BaseURL == "" {
		c.BaseURL = DefaultBaseURL
	}
	endpoint := strings.TrimRight(c.BaseURL, "/") + path
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("perform request: %w", err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &apiError{StatusCode: resp.StatusCode, Body: string(respBody)}
	}
	if out == nil {
		return nil
	}
	if len(respBody) == 0 {
		return nil
	}
	if err := json.Unmarshal(respBody, out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}
