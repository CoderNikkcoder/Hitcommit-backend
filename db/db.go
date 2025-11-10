package db

import (
	"database/sql"
	"fmt"
	"gapp/utils"

	// "gapp/utils"
	"log"
	"os"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB() error {
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		return fmt.Errorf("error opening database: %w", err)
	}

	if err = DB.Ping(); err != nil {
		return fmt.Errorf("error connecting to database: %w", err)
	}

	log.Println("✅ Database connected successfully")
	return nil
}

func GetPRByGithubID(githubPRID int64) (*utils.PullRequest, error) {
	pr := &utils.PullRequest{}
	query := `
		SELECT id, github_pr_id, github_pr_number, installation_id,
		       contributor_id, repo_name, title, complexity_score,
		       estimated_payout, actual_payout, status
		FROM pull_requests
		WHERE github_pr_id = $1
	`
	err := DB.QueryRow(query, githubPRID).Scan(
		&pr.ID, &pr.GithubPRID, &pr.GithubPRNumber, &pr.InstallationID,
		&pr.ContributorID, &pr.RepoName, &pr.Title, &pr.ComplexityScore,
		&pr.EstimatedPayout, &pr.ActualPayout, &pr.Status,
	)
	return pr, err
}

func CheckBountyForIssue(installationID int64, repoName string, issueNumber int) (*utils.Bounty, error) {
	var bounty utils.Bounty
	query := `
		SELECT id, github_issue_number, repo_name, bounty_amount, status
		FROM bounties
		WHERE installation_id = (SELECT id FROM installations WHERE github_installation_id = $1)
		  AND repo_name = $2
		  AND github_issue_number = $3
		  AND status = 'open'
		LIMIT 1
	`

	err := DB.QueryRow(query, installationID, repoName, issueNumber).Scan(
		&bounty.ID,
		&bounty.IssueNumber,
		&bounty.RepoName,
		&bounty.BountyAmount,
		&bounty.Status,
	)

	if err == sql.ErrNoRows {
		return nil, nil // No bounty found
	}
	if err != nil {
		return nil, err
	}
	return &bounty, nil
}
