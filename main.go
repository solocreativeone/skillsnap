package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

type Repo struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Language    string    `json:"language"`
	Stars       int       `json:"stargazers_count"`
	Fork        bool      `json:"fork"`
	PushedAt    time.Time `json:"pushed_at"`
}

func fetchRepos(user string) ([]Repo, error) {
	url := fmt.Sprintf("https://api.github.com/users/%s/repos?per_page=100&sort=pushed", user)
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
		return nil, fmt.Errorf("github returned %s", resp.Status)
	}
	var repos []Repo
	if err := json.NewDecoder(resp.Body).Decode(&repos); err != nil {
		return nil, err
	}
	return repos, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: skillsnap <github-username>")
		os.Exit(1)
	}
	repos, err := fetchRepos(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	for _, r := range repos {
		if r.Fork {
			continue
		}
		fmt.Printf("%-24s %-12s %d stars  pushed %s\n",
			r.Name, r.Language, r.Stars, r.PushedAt.Format("2006-01-02"))
	}
	analyze(repos)
	if len(os.Args) > 2 && os.Args[2] == "--cv" {
		cvBullets(repos)
	}
}

func analyze(repos []Repo) {
	langs := map[string]int{}
	var own []Repo
	for _, r := range repos {
		if r.Fork {
			continue
		}
		own = append(own, r)
		if r.Language != "" {
			langs[r.Language]++
		}
	}

	fmt.Println("\nLanguages (by repo count):")
	names := make([]string, 0, len(langs))
	for l := range langs {
		names = append(names, l)
	}
	sort.Slice(names, func(i, j int) bool {
		if langs[names[i]] != langs[names[j]] {
			return langs[names[i]] > langs[names[j]]
		}
		return names[i] < names[j]
	})
	for _, l := range names {
		fmt.Printf("  %-12s %d\n", l, langs[l])
	}

	sort.Slice(own, func(i, j int) bool {
		return score(own[i]) > score(own[j])
	})
	fmt.Println("\nTop projects:")
	for i, r := range own {
		if i == 3 {
			break
		}
		fmt.Printf("  %d. %s (%s, %d stars)\n", i+1, r.Name, r.Language, r.Stars)
	}
}

func score(r Repo) float64 {
	days := time.Since(r.PushedAt).Hours() / 24
	return float64(r.Stars)*10 + 5/(days+1)
}

func cvBullets(repos []Repo) {
	langs := map[string]int{}
	var own []Repo
	stars := 0
	for _, r := range repos {
		if r.Fork {
			continue
		}
		own = append(own, r)
		stars += r.Stars
		if r.Language != "" {
			langs[r.Language]++
		}
	}
	sort.Slice(own, func(i, j int) bool { return score(own[i]) > score(own[j]) })

	type kv struct {
		k string
		v int
	}
	var ls []kv
	for k, v := range langs {
		ls = append(ls, kv{k, v})
	}
	sort.Slice(ls, func(i, j int) bool { return ls[i].v > ls[j].v })

	fmt.Println("\nCV bullets:")
	fmt.Printf("- Built and shipped %d public projects on GitHub, earning %d stars in total.\n", len(own), stars)
	if len(ls) > 0 {
		names := []string{}
		for i, l := range ls {
			if i == 3 {
				break
			}
			names = append(names, l.k)
		}
		fmt.Printf("- Primary languages: %s.\n", strings.Join(names, ", "))
	}
	if len(own) > 0 {
		fmt.Printf("- Top project: %s (%s, %d stars).\n", own[0].Name, own[0].Language, own[0].Stars)
	}
	recent := 0
	for _, r := range own {
		if time.Since(r.PushedAt).Hours() < 24*90 {
			recent++
		}
	}
	fmt.Printf("- Active recently: %d projects updated in the last 90 days.\n", recent)
}
