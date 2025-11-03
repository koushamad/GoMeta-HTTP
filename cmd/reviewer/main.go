package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"
)

const version = "1.0.0"

var (
	checkInterval = 10 * time.Minute
	repo          = "iRavenIO/GoMeta-HTTP"
	stateFile     = os.ExpandEnv("$HOME/.tmp/review_state.json")
)

func main() {
	// Command line flags
	runOnce := flag.Bool("once", false, "Run once and exit (no continuous loop)")
	interval := flag.Duration("interval", checkInterval, "Check interval for continuous mode")
	showVersion := flag.Bool("version", false, "Show version information")
	dryRun := flag.Bool("dry-run", false, "Dry run - analyze but don't submit reviews")
	flag.StringVar(&stateFile, "state", stateFile, "Path to state file")
	flag.StringVar(&repo, "repo", repo, "GitHub repository (owner/repo)")
	flag.Parse()

	if *showVersion {
		fmt.Printf("reviewer version %s\n", version)
		os.Exit(0)
	}

	log.Printf("Starting continuous PR reviewer v%s", version)
	log.Printf("Repository: %s", repo)
	log.Printf("State file: %s", stateFile)
	log.Printf("Interval: %v", *interval)
	log.Printf("Run once: %v", *runOnce)
	log.Printf("Dry run: %v", *dryRun)

	// Initialize state
	state, err := LoadState(stateFile)
	if err != nil {
		log.Fatalf("Failed to load state: %v", err)
	}

	if *runOnce {
		// Run once and exit
		if err := runReviewCycle(state, *dryRun); err != nil {
			log.Fatalf("Review cycle failed: %v", err)
		}
		log.Println("Review cycle completed")
		return
	}

	// Continuous loop
	log.Println("Entering continuous review loop...")
	for {
		log.Println("=== Starting review cycle ===")

		if err := runReviewCycle(state, *dryRun); err != nil {
			log.Printf("Error in review cycle: %v", err)
			// Don't exit on error, just log and continue
		}

		log.Printf("Review cycle completed. Sleeping for %v...", *interval)
		time.Sleep(*interval)
	}
}

func runReviewCycle(state *State, dryRun bool) error {
	// Phase 1: Fetch and Filter Pull Requests
	log.Println("Phase 1: Fetching and filtering pull requests...")

	prs, err := FetchOpenPRs(repo)
	if err != nil {
		return fmt.Errorf("failed to fetch PRs: %w", err)
	}
	log.Printf("Found %d open PRs", len(prs))

	// Identify PRs that need review
	reviewQueue := []PullRequest{}
	for _, pr := range prs {
		needsReview, reason := state.NeedsReview(pr)
		if needsReview {
			log.Printf("PR #%d needs review: %s", pr.Number, reason)
			reviewQueue = append(reviewQueue, pr)
		} else {
			log.Printf("PR #%d already reviewed (commit: %s)", pr.Number, pr.HeadSHA[:7])
		}
	}

	if len(reviewQueue) == 0 {
		log.Println("No PRs require review")
		return nil
	}

	log.Printf("Review queue: %d PRs", len(reviewQueue))

	// Phase 2: Execute Review on Queued PRs
	log.Println("Phase 2: Executing reviews...")

	reviewedCount := 0
	for _, pr := range reviewQueue {
		log.Printf("Reviewing PR #%d: %s", pr.Number, pr.Title)

		review, err := conductReview(pr)
		if err != nil {
			log.Printf("Failed to review PR #%d: %v", pr.Number, err)
			continue
		}

		// Phase 3: Submit Review and Update State
		if !dryRun {
			log.Printf("Submitting review for PR #%d...", pr.Number)
			if err := submitReview(pr, review); err != nil {
				log.Printf("Failed to submit review for PR #%d: %v", pr.Number, err)
				continue
			}
			log.Printf("✅ Review submitted for PR #%d", pr.Number)
		} else {
			log.Printf("[DRY RUN] Would submit review for PR #%d:", pr.Number)
			log.Printf("  Status: %s", review.Status)
			log.Printf("  Comments: %d", len(review.Comments))
		}

		// Update state
		state.MarkReviewed(pr.Number, pr.HeadSHA)
		if err := state.Save(stateFile); err != nil {
			log.Printf("Failed to save state: %v", err)
		}

		reviewedCount++
	}

	log.Printf("Reviewed %d PRs in this cycle", reviewedCount)
	return nil
}
