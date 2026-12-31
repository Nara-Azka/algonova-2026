package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"ai-tool-builder/types"
	aitypes "ai-tool-builder/types/ai"
)

var ErrResearchSearchUnavailable = errors.New("Tavily Search tidak tersedia")

// ResearcherInput memberi Researcher fokus dari Coordinator dan konteks percakapan yang relevan.
type ResearcherInput struct {
	ProjectTitle   string                       `json:"project_title"`
	ProjectName    string                       `json:"project_name"`
	Query          string                       `json:"query"`
	CurrentPrompt  string                       `json:"current_prompt"`
	ChatHistory    []types.ConversationTurn     `json:"chat_history"`
	ChatSummary    string                       `json:"chat_summary,omitempty"`
	Brainstormings []types.BrainstormingContext `json:"brainstormings"`
	Deep           bool                         `json:"-"` // mode riset mendalam: pencarian lebih teliti, sumber lebih banyak
}

type tavilySearchRequest struct {
	Query             string `json:"query"`
	SearchDepth       string `json:"search_depth"`
	MaxResults        int    `json:"max_results"`
	IncludeRawContent bool   `json:"include_raw_content"`
	SafeSearch        bool   `json:"safe_search"`
}

type tavilySearchResponse struct {
	Query   string `json:"query"`
	Results []struct {
		Title   string  `json:"title"`
		URL     string  `json:"url"`
		Content string  `json:"content"`
		Score   float64 `json:"score"`
	} `json:"results"`
}

// Research mencari sumber melalui Tavily lalu mengembalikan jawaban dan cuplikan bersumber.
func Research(ctx context.Context, input ResearcherInput) (aitypes.ResearchResult, error) {
	apiKey := strings.TrimSpace(envOr("TAVILY_API_KEY", ""))
	if apiKey == "" {
		return aitypes.ResearchResult{}, fmt.Errorf("%w: TAVILY_API_KEY belum diisi", ErrResearchSearchUnavailable)
	}
	query := strings.TrimSpace(input.Query)
	if query == "" {
		return aitypes.ResearchResult{}, fmt.Errorf("fokus pencarian Researcher kosong")
	}

	requestBody := tavilySearchRequest{
		Query:             query,
		SearchDepth:       "basic",
		MaxResults:        6,
		IncludeRawContent: false,
		SafeSearch:        true,
	}
	if input.Deep {
		requestBody.SearchDepth, requestBody.MaxResults = "advanced", 10
	}
	requestJSON, err := json.Marshal(requestBody)
	if err != nil {
		return aitypes.ResearchResult{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(envOr("TAVILY_API_BASE", "https://api.tavily.com"), "/")+"/search", bytes.NewReader(requestJSON))
	if err != nil {
		return aitypes.ResearchResult{}, err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 45 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return aitypes.ResearchResult{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return aitypes.ResearchResult{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message := tavilyErrorMessage(body)
		apiErr := fmt.Errorf("Tavily Search status %d: %s", resp.StatusCode, message)
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == 432 || resp.StatusCode == 433 || resp.StatusCode == 434 {
			return aitypes.ResearchResult{}, fmt.Errorf("%w: %v", ErrResearchSearchUnavailable, apiErr)
		}
		return aitypes.ResearchResult{}, apiErr
	}

	var response tavilySearchResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return aitypes.ResearchResult{}, fmt.Errorf("JSON Tavily Search tidak valid: %w", err)
	}

	sources := make([]aitypes.ResearchSource, 0, len(response.Results))
	uiNotes := make([]string, 0, len(response.Results))
	seenURLs := make(map[string]bool, len(response.Results))
	for _, result := range response.Results {
		url := strings.TrimSpace(result.URL)
		if !strings.HasPrefix(strings.ToLower(url), "https://") || seenURLs[url] {
			continue
		}
		seenURLs[url] = true
		title := strings.TrimSpace(result.Title)
		content := strings.TrimSpace(result.Content)
		sources = append(sources, aitypes.ResearchSource{
			URL:   url,
			Title: title,
			Note:  truncateResearchText(content, 700),
		})
		if title != "" && content != "" {
			uiNotes = append(uiNotes, "- "+title+": "+truncateResearchText(content, 500))
		}
	}

	findingNotes := make([]string, 0, len(sources))
	for _, source := range sources {
		if source.Title != "" && source.Note != "" {
			findingNotes = append(findingNotes, source.Title+": "+source.Note)
		}
	}
	summary := "Cuplikan hasil pencarian Tavily:\n" + strings.Join(findingNotes, "\n")
	if len(sources) == 0 || len(findingNotes) == 0 {
		return aitypes.ResearchResult{}, fmt.Errorf("Tavily Search tidak mengembalikan sumber yang bisa dipakai")
	}

	return aitypes.ResearchResult{
		Query:         query,
		SearchQueries: []string{query},
		Summary:       summary,
		Sources:       sources,
		UINotes:       strings.Join(uiNotes, "\n"),
		Enough:        true,
	}, nil
}

func tavilyErrorMessage(body []byte) string {
	var response struct {
		Detail struct {
			Error string `json:"error"`
		} `json:"detail"`
	}
	if err := json.Unmarshal(body, &response); err == nil && strings.TrimSpace(response.Detail.Error) != "" {
		return strings.TrimSpace(response.Detail.Error)
	}
	return strings.TrimSpace(string(body))
}

func truncateResearchText(value string, maxRunes int) string {
	runes := []rune(strings.TrimSpace(value))
	if len(runes) <= maxRunes {
		return string(runes)
	}
	return string(runes[:maxRunes]) + "..."
}
