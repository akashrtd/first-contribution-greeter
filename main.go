package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/google/go-github/v71/github"
)

func main() {
	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		fail("GITHUB_TOKEN env var is required")
	}

	message := os.Getenv("WELCOME_MESSAGE")
	if message == "" {
		message = "Hey @{user}, thanks for your first contribution! A maintainer will review it soon."
	}

	// GitHub Actions exposes event context via GITHUB_EVENT_PATH and metadata
	// via GITHUB_REPOSITORY and the event payload.
	repoEnv := os.Getenv("GITHUB_REPOSITORY")
	if repoEnv == "" {
		fail("GITHUB_REPOSITORY env var is required (run inside a GitHub Action)")
	}
	parts := strings.SplitN(repoEnv, "/", 2)
	if len(parts) != 2 {
		fail("malformed GITHUB_REPOSITORY: %q", repoEnv)
	}
	owner, repo := parts[0], parts[1]

	prNumber, err := prNumberFromEvent()
	if err != nil {
		fail("could not determine pull request number: %v", err)
	}

	ctx := context.Background()
	client := github.NewClient(nil).WithAuthToken(token)

	// Fetch the PR to get the author.
	pr, _, err := client.PullRequests.Get(ctx, owner, repo, prNumber)
	if err != nil {
		fail("failed to fetch PR #%d: %v", prNumber, err)
	}

	login := pr.GetUser().GetLogin()
	if login == "" {
		fail("PR #%d has no author login", prNumber)
	}

	// Count the author's prior PRs in this repo. The current (just-opened) PR
	// is included in the total, so >1 means they have contributed before.
	// Caveat: the Search API has index propagation lag, so a brand-new PR may
	// not be counted yet. In rare cases a second-time contributor could read
	// as total=1 (only the prior PR indexed) and get a false greeting. Accept
	// it as a tradeoff for keeping the action simple and Search-based.
	query := fmt.Sprintf("repo:%s/%s author:%s is:pr", owner, repo, login)
	opts := &github.SearchOptions{ListOptions: github.ListOptions{PerPage: 1}}
	result, _, err := client.Search.Issues(ctx, query, opts)
	if err != nil {
		fail("failed to search prior PRs for %s: %v", login, err)
	}

	if result.GetTotal() > 1 {
		fmt.Printf("Contributor %s has prior PRs in %s/%s, skipping greeting.\n", login, owner, repo)
		return
	}

	body := strings.ReplaceAll(message, "{user}", login)
	comment := &github.IssueComment{Body: github.Ptr(body)}
	_, _, err = client.Issues.CreateComment(ctx, owner, repo, prNumber, comment)
	if err != nil {
		var resp *github.ErrorResponse
		if errors.As(err, &resp) && resp.Response.StatusCode == http.StatusForbidden {
			// Most common cause: the PR came from a fork, so GitHub provides a
			// read-only GITHUB_TOKEN that cannot write comments regardless of the
			// permissions: block. Tell the user clearly instead of crashing.
			fmt.Printf("Skipping greeting for @%s: token lacks write permission on PR #%d (fork PRs get a read-only GITHUB_TOKEN; pass a PAT or GitHub App token via github_token).\n", login, prNumber)
			return
		}
		fail("failed to post greeting on PR #%d: %v", prNumber, err)
	}

	fmt.Printf("Welcomed first-time contributor @%s on PR #%d\n", login, prNumber)
}

// prNumberFromEvent reads the pull_request number from the GITHUB_EVENT_PATH payload.
func prNumberFromEvent() (int, error) {
	path := os.Getenv("GITHUB_EVENT_PATH")
	if path == "" {
		return 0, fmt.Errorf("GITHUB_EVENT_PATH not set")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	var event struct {
		PullRequest struct {
			Number int `json:"number"`
		} `json:"pull_request"`
	}
	if err := json.Unmarshal(data, &event); err != nil {
		return 0, err
	}
	if event.PullRequest.Number == 0 {
		return 0, fmt.Errorf("no pull_request number in event payload")
	}
	return event.PullRequest.Number, nil
}

func fail(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "first-contribution-greeter: "+format+"\n", args...)
	os.Exit(1)
}
