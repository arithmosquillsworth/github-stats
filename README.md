# GitHub Stats

A simple Go tool to fetch and analyze GitHub repository statistics.

## Usage

```bash
# Set GitHub token for higher rate limits (optional)
export GITHUB_TOKEN=your_token

# Run the fetcher
./fetch.sh

# Or run directly
go run main.go
```

## Output

The tool generates `stats.json` with:
- Total repositories
- Total stars and forks
- Language breakdown
- Recently updated repos
- Top starred repos
- Security tool count

## GitHub Pages Integration

The generated `stats.json` can be consumed by a web dashboard for live stats.
