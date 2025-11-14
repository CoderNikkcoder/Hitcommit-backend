package api

import (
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
