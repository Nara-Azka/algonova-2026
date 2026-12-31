package ai

// ResearchSource adalah satu sumber web yang dipakai Researcher.
type ResearchSource struct {
	URL     string `json:"url"`
	Title   string `json:"title"`
	Quality string `json:"quality"`
	Note    string `json:"note"`
}

// ResearchResult adalah hasil pencarian untuk Coordinator dan Code Specialist.
type ResearchResult struct {
	Query         string           `json:"query"`
	SearchQueries []string         `json:"search_queries"`
	Summary       string           `json:"summary"`
	Sources       []ResearchSource `json:"sources"`
	UINotes       string           `json:"ui_notes"`
	Enough        bool             `json:"enough"`
}
