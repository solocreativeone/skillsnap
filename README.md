# SkillSnap

Turn any GitHub profile into a CV-ready summary, straight from your terminal.

SkillSnap reads a user's public repos and prints their language mix, top projects, and ready-to-paste CV bullets. It is read-only: it never writes to your GitHub account.

## Install

```
go install github.com/solocreativeone/skillsnap@latest
```

Or build from source:

```
git clone https://github.com/solocreativeone/skillsnap.git
cd skillsnap
go build -o skillsnap .
```

## Usage

```
skillsnap <github-username>
skillsnap <github-username> --cv
```

Set `GITHUB_TOKEN` to avoid API rate limits:

```
export GITHUB_TOKEN=your_token_here
```

## Example output

```
Languages (by repo count):
  Python       10
  Go           2
  HTML         1
  TypeScript   1

Top projects:
  1. cryptopulse (Python, 23 stars)
  2. screenscene (Python, 2 stars)
  3. route-fare-comparator (Python, 1 stars)

CV bullets:
- Built and shipped 14 public projects on GitHub, earning 26 stars in total.
- Primary languages: Python, Go, HTML.
- Top project: cryptopulse (Python, 23 stars).
- Active recently: 11 projects updated in the last 90 days.
```

## How ranking works

Projects are scored mostly by stars, with recency as a small tiebreaker. Forks are ignored.

## Roadmap

- [x] Sorted language output
- [ ] Proper flag parsing (`--format md|json`)
- [ ] Language share by code size, not repo count
- [ ] Prebuilt release binaries

## License

MIT
