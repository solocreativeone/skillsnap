package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"time"
)

type LangCount struct {
	Name  string `json:"name"`
	Repos int    `json:"repos"`
}

type TopRepo struct {
	Name     string `json:"name"`
	Language string `json:"language"`
	Stars    int    `json:"stars"`
}

type Summary struct {
	User             string      `json:"user"`
	Projects         int         `json:"projects"`
	TotalStars       int         `json:"total_stars"`
	ActiveLast90Days int         `json:"active_last_90_days"`
	Languages        []LangCount `json:"languages"`
	TopProjects      []TopRepo   `json:"top_projects"`
	LanguageShare    []LangShare `json:"language_share"`
	LanguageShare    []LangShare `json:"language_share"`
}

func buildSummary(user string, repos []Repo) Summary {
	s := Summary{User: user}
	langs := map[string]int{}
	var own []Repo
	for _, r := range repos {
		if r.Fork {
			continue
		}
		own = append(own, r)
		s.TotalStars += r.Stars
		if r.Language != "" {
			langs[r.Language]++
		}
		if time.Since(r.PushedAt).Hours() < 24*90 {
			s.ActiveLast90Days++
		}
	}
	s.Projects = len(own)
	for n, c := range langs {
		s.Languages = append(s.Languages, LangCount{n, c})
	}
	sort.Slice(s.Languages, func(i, j int) bool {
		a, b := s.Languages[i], s.Languages[j]
		if a.Repos != b.Repos {
			return a.Repos > b.Repos
		}
		return a.Name < b.Name
	})
	sort.Slice(own, func(i, j int) bool { return score(own[i]) > score(own[j]) })
	for i, r := range own {
		if i == 3 {
			break
		}
		s.TopProjects = append(s.TopProjects, TopRepo{r.Name, r.Language, r.Stars})
	}
	return s
}

func renderMD(s Summary) {
	fmt.Printf("# GitHub summary for %s\n\n", s.User)
	fmt.Printf("%d public projects, %d stars, %d updated in the last 90 days.\n\n",
		s.Projects, s.TotalStars, s.ActiveLast90Days)
	fmt.Print("## Languages\n\n| Language | Repos |\n|---|---|\n")
	for _, l := range s.Languages {
		fmt.Printf("| %s | %d |\n", l.Name, l.Repos)
	}
	renderShareMD(s)
	renderShareMD(s)
	fmt.Print("\n## Top projects\n\n")
	for i, r := range s.TopProjects {
		fmt.Printf("%d. **%s** (%s, %d stars)\n", i+1, r.Name, r.Language, r.Stars)
	}
}

func main() {
	fs := flag.NewFlagSet("skillsnap", flag.ExitOnError)
	format := fs.String("format", "text", "output format: text, md or json")
	cv := fs.Bool("cv", false, "print CV bullets (text format)")
	fs.Parse(os.Args[1:])
	if fs.NArg() == 0 {
		fmt.Println("usage: skillsnap [--format text|md|json] [--cv] <github-username>")
		os.Exit(1)
	}
	user := fs.Arg(0)
	fs.Parse(fs.Args()[1:])

	repos, err := fetchRepos(user)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	switch *format {
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(withShare(user, repos))
	case "md":
		renderMD(withShare(user, repos))
	case "text":
		for _, r := range repos {
			if r.Fork {
				continue
			}
			fmt.Printf("%-24s %-12s %d stars  pushed %s\n",
				r.Name, r.Language, r.Stars, r.PushedAt.Format("2006-01-02"))
		}
		analyze(repos)
		if *cv {
			cvBullets(repos)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown format:", *format)
		os.Exit(1)
	}
}
