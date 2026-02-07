package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sort"
	"time"
)

const (
	githubAPI = "https://api.github.com"
	username  = "arithmosquillsworth"
)

// Repo represents a GitHub repository
type Repo struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Stars       int       `json:"stargazers_count"`
	Forks       int       `json:"forks_count"`
	Language    string    `json:"language"`
	UpdatedAt   time.Time `json:"updated_at"`
	HTMLURL     string    `json:"html_url"`
	Topics      []string  `json:"topics"`
}

// Stats holds aggregated statistics
type Stats struct {
	TotalRepos      int       `json:"total_repos"`
	TotalStars      int       `json:"total_stars"`
	TotalForks      int       `json:"total_forks"`
	Languages       map[string]int `json:"languages"`
	RecentlyUpdated []Repo    `json:"recently_updated"`
	TopRepos        []Repo    `json:"top_repos"`
	SecurityTools   int       `json:"security_tools"`
	GeneratedAt     time.Time `json:"generated_at"`
}

func main() {
	repos, err := fetchRepos()
	if err != nil {
		log.Fatal(err)
	}

	stats := calculateStats(repos)

	// Output as JSON
	output, err := json.MarshalIndent(stats, "", "  ")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(string(output))
}

func fetchRepos() ([]Repo, error) {
	url := fmt.Sprintf("%s/users/%s/repos?per_page=100", githubAPI, username)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	
	// Use GITHUB_TOKEN if available for higher rate limits
	if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned %d", resp.StatusCode)
	}
	
	var repos []Repo
	if err := json.NewDecoder(resp.Body).Decode(&repos); err != nil {
		return nil, err
	}
	
	return repos, nil
}

func calculateStats(repos []Repo) Stats {
	stats := Stats{
		TotalRepos:    len(repos),
		Languages:     make(map[string]int),
		GeneratedAt:   time.Now(),
	}
	
	securityKeywords := []string{"security", "guard", "firewall", "honeypot", "simulator"}
	
	for _, repo := range repos {
		stats.TotalStars += repo.Stars
		stats.TotalForks += repo.Forks
		
		if repo.Language != "" {
			stats.Languages[repo.Language]++
		}
		
		// Count security tools
		for _, keyword := range securityKeywords {
			if contains(repo.Topics, keyword) || containsString(repo.Name, keyword) {
				stats.SecurityTools++
				break
			}
		}
	}
	
	// Sort by stars for top repos
	sort.Slice(repos, func(i, j int) bool {
		return repos[i].Stars > repos[j].Stars
	})
	
	if len(repos) > 5 {
		stats.TopRepos = repos[:5]
	} else {
		stats.TopRepos = repos
	}
	
	// Sort by updated for recent
	sort.Slice(repos, func(i, j int) bool {
		return repos[i].UpdatedAt.After(repos[j].UpdatedAt)
	})
	
	if len(repos) > 5 {
		stats.RecentlyUpdated = repos[:5]
	} else {
		stats.RecentlyUpdated = repos
	}
	
	return stats
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstr(s, substr))
}

func containsSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
