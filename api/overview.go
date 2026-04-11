package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"gapp/db"
	"log"
	"net/http"
	"strconv"
	"time"

	_ "github.com/lib/pq"
)

// Get user ID from github_id
func GetUserIDByGithubID(githubID int64) (int, error) {

	var userID int
	query := `SELECT id FROM users WHERE github_id = $1`
	err := db.DB.QueryRow(query, githubID).Scan(&userID)
	return userID, err
}

func GetUserEmailAndNameByID(githubID int64) (string, string, error) {
	var userEmail string
	var userName string
	fmt.Println("maintainer id ", githubID)
	query := `SELECT github_username,github_email FROM users WHERE id = $1`
	err := db.DB.QueryRow(query, githubID).Scan(&userName, &userEmail)
	return userEmail, userName, err
}

// Get bounty payment data aggregated by month for a specific user
func GetBountyPaymentData(userID int) ([]BountyPaymentData, error) {
	query := `
		SELECT
			TO_CHAR(paid_at, 'Mon') as month,
			SUM(bounty_amount) as amount
		FROM bounties
		WHERE paid_at IS NOT NULL
			AND paid_at >= NOW() - INTERVAL '7 months'
			AND (created_by = $1 OR claimed_by = $1)
		GROUP BY DATE_TRUNC('month', paid_at), TO_CHAR(paid_at, 'Mon')
		ORDER BY DATE_TRUNC('month', paid_at)
	`

	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var data []BountyPaymentData
	for rows.Next() {
		var item BountyPaymentData
		if err := rows.Scan(&item.Month, &item.Amount); err != nil {
			return nil, err
		}
		data = append(data, item)
	}

	return data, nil
}

// Get issue status data (open vs closed) by month for a specific user
func GetIssueStatusData(userID int) ([]IssueStatusData, error) {
	query := `
		SELECT
			TO_CHAR(created_at, 'Mon') as month,
			COUNT(CASE WHEN status = 'open' THEN 1 END) as open_count,
			COUNT(CASE WHEN status IN ('completed', 'paid','closed') THEN 1 END) as closed_count
		FROM bounties
		WHERE created_at >= NOW() - INTERVAL '7 months'
			AND (created_by = $1 OR claimed_by = $1)
		GROUP BY DATE_TRUNC('month', created_at), TO_CHAR(created_at, 'Mon')
		ORDER BY DATE_TRUNC('month', created_at)
	`

	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var data []IssueStatusData
	for rows.Next() {
		var item IssueStatusData
		if err := rows.Scan(&item.Month, &item.Open, &item.Closed); err != nil {
			return nil, err
		}
		data = append(data, item)
	}

	return data, nil
}

// Get language distribution for a specific user
func GetLanguageDistribution(userID int) ([]LanguageDistribution, error) {
	// Language color mapping
	colorMap := map[string]string{
		"TypeScript": "#3178c6",
		"Python":     "#3776ab",
		"JavaScript": "#f7df1e",
		"Go":         "#00add8",
		"Rust":       "#ce422b",
		"Java":       "#b07219",
		"C++":        "#f34b7d",
		"Ruby":       "#701516",
		"PHP":        "#4F5D95",
		"C#":         "#178600",
		"Swift":      "#ffac45",
		"Kotlin":     "#A97BFF",
	}

	query := `
		SELECT
			COALESCE(language, 'Other') as language,
			COUNT(*) as count
		FROM bounties
		WHERE language IS NOT NULL
			AND (created_by = $1 OR claimed_by = $1)
		GROUP BY language
		ORDER BY count DESC
		LIMIT 8
	`

	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var totalCount float64
	var results []struct {
		language string
		count    float64
	}

	for rows.Next() {
		var lang string
		var count float64
		if err := rows.Scan(&lang, &count); err != nil {
			return nil, err
		}
		results = append(results, struct {
			language string
			count    float64
		}{lang, count})
		totalCount += count
	}

	var data []LanguageDistribution
	for _, r := range results {
		percentage := (r.count / totalCount) * 100
		color, ok := colorMap[r.language]
		if !ok {
			color = "#cccccc" // Default color
		}

		data = append(data, LanguageDistribution{
			Name:  r.language,
			Value: percentage,
			Color: color,
		})
	}

	return data, nil
}

// Get recent bounties for a specific user
func GetRecentBounties(userID int) ([]RecentBounty, error) {
	query := `
		SELECT
			b.id,
			b.title,
			COALESCE(u.github_username, 'Unknown') as contributor,
			b.bounty_amount,
			b.status,
			b.paid_at
		FROM bounties b
		LEFT JOIN users u ON b.claimed_by = u.id
		WHERE b.status = 'paid'
			AND (b.created_by = $1 OR b.claimed_by = $1)
		ORDER BY b.paid_at DESC
		LIMIT 5
	`

	rows, err := db.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var data []RecentBounty
	for rows.Next() {
		var item RecentBounty
		var paidAt sql.NullTime
		if err := rows.Scan(&item.ID, &item.Issue, &item.Contributor, &item.Amount, &item.Status, &paidAt); err != nil {
			return nil, err
		}

		// Format the date as relative time
		if paidAt.Valid {
			item.Date = formatRelativeTime(paidAt.Time)
		} else {
			item.Date = "Unknown"
		}

		data = append(data, item)
	}

	return data, nil
}

// Helper function to format relative time
func formatRelativeTime(t time.Time) string {
	now := time.Now()
	diff := now.Sub(t)

	days := int(diff.Hours() / 24)
	if days == 0 {
		hours := int(diff.Hours())
		if hours < 1 {
			return "just now"
		}
		return strconv.Itoa(hours) + " hours ago"
	} else if days == 1 {
		return "1 day ago"
	} else if days == 2 {
		return "2 days ago"
	} else if days == 3 {
		return "3 days ago"
	} else if days < 7 {
		return strconv.Itoa(days) + " days ago"
	} else if days < 14 {
		return "1 week ago"
	} else if days < 30 {
		weeks := days / 7
		if weeks == 1 {
			return "1 week ago"
		}
		return strconv.Itoa(weeks) + " weeks ago"
	} else if days < 60 {
		return "1 month ago"
	} else {
		months := days / 30
		if months == 1 {
			return "1 month ago"
		}
		return strconv.Itoa(months) + " months ago"
	}
}

// HTTP Handlers
func GetDashboardData(w http.ResponseWriter, r *http.Request) {
	// Get github_id from query parameter
	githubIDStr := r.URL.Query().Get("github_id")
	if githubIDStr == "" {
		http.Error(w, "github_id parameter is required", http.StatusBadRequest)
		return
	}

	githubID, err := strconv.ParseInt(githubIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid github_id parameter", http.StatusBadRequest)
		return
	}

	// Get user ID from github_id
	userID, err := GetUserIDByGithubID(githubID)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get all dashboard data
	bountyPayments, err := GetBountyPaymentData(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	issueStatus, err := GetIssueStatusData(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	languageDist, err := GetLanguageDistribution(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	balances, err := GetUserBalances(githubID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	recentBounties, err := GetRecentBounties(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := DashboardResponse{
		BountyPaymentData:    bountyPayments,
		IssueStatusData:      issueStatus,
		LanguageDistribution: languageDist,
		RecentBounties:       recentBounties,
		Balance:              balances,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Individual endpoint handlers
func GetBountyPayments(w http.ResponseWriter, r *http.Request) {
	githubIDStr := r.URL.Query().Get("github_id")
	if githubIDStr == "" {
		http.Error(w, "github_id parameter is required", http.StatusBadRequest)
		return
	}

	githubID, err := strconv.ParseInt(githubIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid github_id parameter", http.StatusBadRequest)
		return
	}

	userID, err := GetUserIDByGithubID(githubID)
	if err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	data, err := GetBountyPaymentData(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func GetIssueStatus(w http.ResponseWriter, r *http.Request) {
	githubIDStr := r.URL.Query().Get("github_id")
	if githubIDStr == "" {
		http.Error(w, "github_id parameter is required", http.StatusBadRequest)
		return
	}

	githubID, err := strconv.ParseInt(githubIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid github_id parameter", http.StatusBadRequest)
		return
	}

	userID, err := GetUserIDByGithubID(githubID)
	if err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	data, err := GetIssueStatusData(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func GetLanguages(w http.ResponseWriter, r *http.Request) {
	githubIDStr := r.URL.Query().Get("github_id")
	if githubIDStr == "" {
		http.Error(w, "github_id parameter is required", http.StatusBadRequest)
		return
	}

	githubID, err := strconv.ParseInt(githubIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid github_id parameter", http.StatusBadRequest)
		return
	}

	userID, err := GetUserIDByGithubID(githubID)
	if err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	data, err := GetLanguageDistribution(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func GetRecentBountiesHandler(w http.ResponseWriter, r *http.Request) {
	githubIDStr := r.URL.Query().Get("github_id")
	if githubIDStr == "" {
		http.Error(w, "github_id parameter is required", http.StatusBadRequest)
		return
	}

	githubID, err := strconv.ParseInt(githubIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid github_id parameter", http.StatusBadRequest)
		return
	}

	userID, err := GetUserIDByGithubID(githubID)
	if err != nil {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	data, err := GetRecentBounties(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func GetUserBalances(userID int64) (UserBalances, error) {
	var b UserBalances
	id, err := GetInstallationIdByMaintainerId(int(userID))
	log.Println("id is ", id)

	query := `
        SELECT
            paypal_balance,
            stellar_balance
        FROM wallets
        WHERE installation_id = $1
        LIMIT 1
    `

	// installation_id = userID in your system
	err = db.DB.QueryRow(query, id).Scan(
		&b.PayPal,
		&b.Crypto.Stellar,
	)
	log.Println("Balances", b)
	if err != nil {
		return b, err
	}

	return b, nil
}

// InsertPullRequest inserts a new PR into the database.
func InsertPullRequest(ctx context.Context, pr PullRequest) error {
	query := `
		INSERT INTO pull_requests (
			github_pr_id,
			github_pr_number,
			installation_id,
			contributor_id,
			repo_name,
			title,
			created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := db.DB.ExecContext(ctx, query,
		pr.GithubPRID,
		pr.GithubPRNumber,
		pr.InstallationID,
		pr.ContributorID,
		pr.RepoName,
		pr.Title,
		time.Now(), // created_at
	)

	if err != nil {
		return fmt.Errorf("failed to insert pull request: %w", err)
	}

	return nil
}

type ContributorDashboardResponse struct {
	PullRequestsCreated int                     `json:"pull_requests_created"`
	UnresolvedBounties  int                     `json:"unresolved_bounties"`
	TotalEarnings       float64                 `json:"total_earnings"`
	RecentContributions []RecentContributionDTO `json:"recent_contributions"`
	UnresolvedList      []UnresolvedBountyDTO   `json:"unresolved_list"`
}

type RecentContributionDTO struct {
	ID      int     `json:"id"`
	Title   string  `json:"title"`
	Repo    string  `json:"repo"`
	Bounty  float64 `json:"bounty"`
	Status  string  `json:"status"`
	TimeAgo string  `json:"time"`
}

type UnresolvedBountyDTO struct {
	ID       int     `json:"id"`
	Title    string  `json:"title"`
	Repo     string  `json:"repo"`
	Bounty   float64 `json:"bounty"`
	Deadline string  `json:"deadline"`
}

func GetContributorDashboard(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	// Example: Extract contributor ID from auth middleware
	contributorID := r.Context().Value("user_id").(int)
	// TODO: Extract contributorId from the github id

	resp := ContributorDashboardResponse{}

	// 1. Pull requests created
	err := db.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pull_requests WHERE contributor_id = $1`,
		contributorID,
	).Scan(&resp.PullRequestsCreated)
	if err != nil {
		http.Error(w, "failed pulling PR stats", 500)
		return
	}

	// 2. Unresolved bounties
	err = db.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM bounties WHERE claimed_by = $1 AND status != 'paid'`,
		contributorID,
	).Scan(&resp.UnresolvedBounties)
	if err != nil {
		http.Error(w, "failed pulling unresolved bounty stats", 500)
		return
	}

	// 3. Total earnings (sum of transactions marked completed + payee_id = contributor)
	err = db.DB.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(amount), 0)
         FROM transactions
         WHERE status = 'completed' AND payee_id = $1`,
		contributorID,
	).Scan(&resp.TotalEarnings)
	if err != nil {
		http.Error(w, "failed pulling earnings", 500)
		return
	}

	// 4. Recent contributions
	rows, err := db.DB.QueryContext(ctx,
		`SELECT id, description, reference_url, amount, status, created_at
         FROM contributions
         WHERE contributor_id = $1
         ORDER BY created_at DESC
         LIMIT 5`,
		contributorID,
	)
	if err != nil {
		http.Error(w, "failed pulling recent contributions", 500)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var (
			id        int
			title     string
			repo      string
			amount    float64
			status    string
			createdAt time.Time
		)

		if err := rows.Scan(&id, &title, &repo, &amount, &status, &createdAt); err != nil {
			continue
		}

		resp.RecentContributions = append(resp.RecentContributions, RecentContributionDTO{
			ID:      id,
			Title:   title,
			Repo:    repo,
			Bounty:  amount,
			Status:  status,
			TimeAgo: timeAgo(createdAt),
		})
	}

	// 5. Unresolved Bounty List
	rows2, err := db.DB.QueryContext(ctx,
		`SELECT id, title, repo_name, bounty_amount, claimed_at
         FROM bounties
         WHERE claimed_by = $1 AND status != 'paid'
         ORDER BY claimed_at DESC
         LIMIT 10`,
		contributorID,
	)
	if err != nil {
		http.Error(w, "failed pulling unresolved list", 500)
		return
	}
	defer rows2.Close()

	for rows2.Next() {
		var (
			id        int
			title     string
			repo      string
			amount    float64
			claimedAt *time.Time
		)
		if err := rows2.Scan(&id, &title, &repo, &amount, &claimedAt); err != nil {
			continue
		}

		deadline := ""
		if claimedAt != nil {
			deadline = claimedAt.Add(7 * 24 * time.Hour).Format("Jan 02")
		}

		resp.UnresolvedList = append(resp.UnresolvedList, UnresolvedBountyDTO{
			ID:       id,
			Title:    title,
			Repo:     repo,
			Bounty:   amount,
			Deadline: deadline,
		})
	}

	// Output JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func timeAgo(t time.Time) string {
	d := time.Since(t)
	if d.Hours() < 24 {
		return "Today"
	}
	if d.Hours() < 48 {
		return "1d ago"
	}
	return fmt.Sprintf("%dd ago", int(d.Hours()/24))
}
