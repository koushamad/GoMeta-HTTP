package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// PullRequest represents a GitHub pull request
type PullRequest struct {
	Number  int    `json:"number"`
	Title   string `json:"title"`
	HeadSHA string `json:"headSha"`
	State   string `json:"state"`
	Author  string `json:"author"`
	URL     string `json:"url"`
	Branch  string `json:"headRefName"`
}

// FetchOpenPRs retrieves all open pull requests from the repository
func FetchOpenPRs(repo string) ([]PullRequest, error) {
	// Use gh CLI to fetch PRs
	cmd := exec.Command("gh", "pr", "list",
		"--repo", repo,
		"--state", "open",
		"--json", "number,title,headRefName,headRefOid,state,author,url",
		"--limit", "100",
	)

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gh pr list failed: %w", err)
	}

	var prs []struct {
		Number      int    `json:"number"`
		Title       string `json:"title"`
		HeadRefName string `json:"headRefName"`
		HeadRefOid  string `json:"headRefOid"`
		State       string `json:"state"`
		Author      struct {
			Login string `json:"login"`
		} `json:"author"`
		URL string `json:"url"`
	}

	if err := json.Unmarshal(output, &prs); err != nil {
		return nil, fmt.Errorf("failed to parse PR list: %w", err)
	}

	result := make([]PullRequest, len(prs))
	for i, pr := range prs {
		result[i] = PullRequest{
			Number:  pr.Number,
			Title:   pr.Title,
			HeadSHA: pr.HeadRefOid,
			State:   pr.State,
			Author:  pr.Author.Login,
			URL:     pr.URL,
			Branch:  pr.HeadRefName,
		}
	}

	return result, nil
}

// FetchPRDetails gets detailed information about a specific PR
func FetchPRDetails(repo string, prNumber int) (*PullRequest, error) {
	cmd := exec.Command("gh", "pr", "view", fmt.Sprintf("%d", prNumber),
		"--repo", repo,
		"--json", "number,title,headRefName,headRefOid,state,author,url",
	)

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gh pr view failed: %w", err)
	}

	var pr struct {
		Number      int    `json:"number"`
		Title       string `json:"title"`
		HeadRefName string `json:"headRefName"`
		HeadRefOid  string `json:"headRefOid"`
		State       string `json:"state"`
		Author      struct {
			Login string `json:"login"`
		} `json:"author"`
		URL string `json:"url"`
	}

	if err := json.Unmarshal(output, &pr); err != nil {
		return nil, fmt.Errorf("failed to parse PR details: %w", err)
	}

	return &PullRequest{
		Number:  pr.Number,
		Title:   pr.Title,
		HeadSHA: pr.HeadRefOid,
		State:   pr.State,
		Author:  pr.Author.Login,
		URL:     pr.URL,
		Branch:  pr.HeadRefName,
	}, nil
}

// CheckoutPR checks out a PR into a temporary branch for review
func CheckoutPR(pr PullRequest) error {
	// Fetch the PR
	cmd := exec.Command("gh", "pr", "checkout", fmt.Sprintf("%d", pr.Number))
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("gh pr checkout failed: %w\nOutput: %s", err, string(output))
	}

	return nil
}

// GetPRDiff gets the diff for a PR
func GetPRDiff(repo string, prNumber int) (string, error) {
	cmd := exec.Command("gh", "pr", "diff", fmt.Sprintf("%d", prNumber), "--repo", repo)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("gh pr diff failed: %w", err)
	}

	return string(output), nil
}

// GetPRFiles gets the list of changed files in a PR
func GetPRFiles(repo string, prNumber int) ([]string, error) {
	cmd := exec.Command("gh", "pr", "view", fmt.Sprintf("%d", prNumber),
		"--repo", repo,
		"--json", "files",
	)

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gh pr view files failed: %w", err)
	}

	var result struct {
		Files []struct {
			Path string `json:"path"`
		} `json:"files"`
	}

	if err := json.Unmarshal(output, &result); err != nil {
		return nil, fmt.Errorf("failed to parse files: %w", err)
	}

	files := make([]string, len(result.Files))
	for i, f := range result.Files {
		files[i] = f.Path
	}

	return files, nil
}

// ReturnToMainBranch returns to the main branch after reviewing
func ReturnToMainBranch() error {
	cmd := exec.Command("git", "checkout", "main")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git checkout main failed: %w", err)
	}
	return nil
}

// CleanupReviewBranch removes a review branch
func CleanupReviewBranch(branchName string) error {
	// First checkout main to avoid deleting current branch
	if err := ReturnToMainBranch(); err != nil {
		return err
	}

	// Delete the branch
	cmd := exec.Command("git", "branch", "-D", branchName)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Ignore error if branch doesn't exist
		if !strings.Contains(string(output), "not found") {
			return fmt.Errorf("git branch -D failed: %w", err)
		}
	}

	return nil
}
