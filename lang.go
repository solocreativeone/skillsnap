package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"sort"
	"time"
)

type LangShare struct {
	Name    string  `json:"name"`
	Bytes   int     `json:"bytes"`
	Percent float64 `json:"percent"`
}

func fetchLanguages(user, repo string) (map[string]int, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/languages", user, repo)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if tok := os.Getenv("GITHUB_TOKEN"); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github returned %s for %s", resp.Status, repo)
	}
	var m map[string]int
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		return nil, err
	}
	return m, nil
}

func languageShare(user string, repos []Repo) ([]LangShare, error) {
	totals := map[string]int{}
	sum := 0
	for _, r := range repos {
		if r.Fork {
			continue
		}
		m, err := fetchLanguages(user, r.Name)
		if err != nil {
			return nil, err
		}
		for l, b := range m {
			totals[l] += b
			sum += b
		}
	}
	var out []LangShare
	for l, b := range totals {
		p := math.Round(float64(b)/float64(sum)*1000) / 10
		out = append(out, LangShare{l, b, p})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Bytes != out[j].Bytes {
			return out[i].Bytes > out[j].Bytes
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

func withShare(user string, repos []Repo) Summary {
	s := buildSummary(user, repos)
	shares, err := languageShare(user, repos)
	if err != nil {
		fmt.Fprintln(os.Stderr, "warning: language share unavailable:", err)
		return s
	}
	s.LanguageShare = shares
	return s
}

func renderShareMD(s Summary) {
	if len(s.LanguageShare) == 0 {
		return
	}
	fmt.Print("\n## Language share by code size\n\n| Language | Share |\n|---|---|\n")
	for _, l := range s.LanguageShare {
		fmt.Printf("| %s | %.1f%% |\n", l.Name, l.Percent)
	}
}
