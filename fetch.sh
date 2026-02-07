#!/bin/bash
# Generate GitHub stats and update website

set -e

echo "Fetching GitHub stats..."

# Run the stats fetcher
cd ~/projects/arithmosquillsworth/github-stats

# Try with GITHUB_TOKEN if available
if [ -f ~/.config/github/token ]; then
    export GITHUB_TOKEN=$(cat ~/.config/github/token)
fi

go run main.go > stats.json 2>/dev/null || echo '{"error": "GitHub API rate limited or unavailable"}' > stats.json

echo "Stats saved to stats.json"
cat stats.json | jq .
