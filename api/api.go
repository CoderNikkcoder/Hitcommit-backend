package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"gapp/db"
	"gapp/utils"

	// "gapp/utils"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/lib/pq"
)

// createJWT mocks creating a JSON Web Token for the user.
func createOrUpdateUser(githubUser GitHubUser) (UserDBModel, error) {
	var user UserDBModel
	const checkUserpresent = `Select id from users where github_id=$1 `
	var row int
	err := db.DB.QueryRow(checkUserpresent, githubUser.ID).Scan(&row)
	if err == nil {
		// User found - return error since we don't want updates
		return UserDBModel{}, fmt.Errorf("user already exists with id: %d", row)
	} else if err != sql.ErrNoRows {
		// Some other database error occurred
		return UserDBModel{}, fmt.Errorf("database check failed: %w", err)
	}

	// SQL query using ON CONFLICT (UPSERT)
	// It inserts the new user data. If a conflict occurs on the unique github_id,
	// it updates the username and email, and returns the full row (either new or updated).
	const sqlQuery = `
		INSERT INTO users (github_id, github_username, github_email, role)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (github_id) DO UPDATE
		SET github_username = EXCLUDED.github_username,
			github_email = EXCLUDED.github_email
		RETURNING id, github_id, github_username, github_email, role, created_at`

	// Execute the query and scan the result into the UserDBModel struct
	err = db.DB.QueryRow(sqlQuery,
		githubUser.ID,
		githubUser.Login,
		githubUser.Email,
		githubUser.Role,
	).Scan(
		&user.ID,
		&user.GitHubID,
		&user.GitHubUsername,
		&user.GitHubEmail,
		&user.Role,
		&user.CreatedAt,
	)

	if err != nil {
		return UserDBModel{}, fmt.Errorf("database query failed: %w", err)
	}
	var data utils.LoopsRequest
	data = utils.LoopsRequest{
		TransactionalID: "cmhud0n41268yyj0im7rjca1l",
		Email:           user.GitHubEmail,
		DataVariables: utils.LoopOnboarding{
			Name: user.GitHubUsername,
		},
	}
	err = utils.SendTransactionalEmail(data)
	if err != nil {
		log.Println("error: Sending Email to ", user.GitHubUsername, err)
	}

	log.Printf("User successfully upserted. ID: %d, Username: %s, Role: %s", user.ID, user.GitHubUsername, user.Role)
	return user, nil
}
func CreateInstallation(githubInstallID int64, orgName string, maintainerID int) (int, error) {
	var id int
	query := `
		INSERT INTO installations (github_installation_id, github_org_name, maintainer_id)
		VALUES ($1, $2, $3)
		ON CONFLICT (github_org_name)
		DO UPDATE SET
			github_installation_id = EXCLUDED.github_installation_id,
			maintainer_id = EXCLUDED.maintainer_id,
			installed_at = NOW(),
			is_active = TRUE
		RETURNING id;
	`

	err := db.DB.QueryRow(query, githubInstallID, orgName, maintainerID).Scan(&id)
	return id, err
}

// func CreateInstallation(githubInstallID int64, orgName string, maintainerID int) (int, error) {
// 	var id int
// 	query := `
// 		INSERT INTO installations (github_installation_id, github_org_name, maintainer_id)
// 		VALUES ($1, $2, $3)
// 		ON CONFLICT (github_installation_id) DO NOTHING
// 		RETURNING id
// 	`
// 	err := db.DB.QueryRow(query, githubInstallID, orgName, maintainerID).Scan(&id)
// 	if err == sql.ErrNoRows {
// 		// Already exists, fetch it
// 		err = db.DB.QueryRow("SELECT id FROM installations WHERE github_installation_id = $1", githubInstallID).Scan(&id)
// 	}
// 	return id, err
// }

func GetInstallationByGithubID(githubInstallID int64) (int, error) {
	var id int
	err := db.DB.QueryRow("SELECT id FROM installations WHERE github_installation_id = $1", githubInstallID).Scan(&id)
	return id, err
}
func GetIdFromMaintainerID(maintainerId int) (int, error) {
	var id int
	err := db.DB.QueryRow("SELECT id FROM users WHERE github_id = $1", maintainerId).Scan(&id)
	return id, err
}
func GetInstallationIdByMaintainerId(maintainerId int) (int64, error) {
	var id int64
	log.Println("maintainer id is", maintainerId)
	err := db.DB.QueryRow("SELECT id FROM installations WHERE maintainer_id = $1", maintainerId).Scan(&id)
	return id, err
}
func GetIDFromInstalltionId(installation int) (int64, error) {
	var id int64
	err := db.DB.QueryRow("SELECT id FROM installations WHERE github_installation_id = $1", installation).Scan(&id)
	return id, err
}

func GetGithubInstallationIdByMaintainerId(maintainerId int) (int64, error) {
	var id int64
	err := db.DB.QueryRow("SELECT github_installation_id FROM installations WHERE maintainer_id = $1", maintainerId).Scan(&id)
	return id, err
}

// GetUserProfile retrieves user profile with total earnings if contributor
func GetUserProfile(userID int) (UserProfileResponse, error) {
	var profile UserProfileResponse
	var email sql.NullString

	const baseQuery = `
		SELECT
			u.id,
			u.github_id,
			u.github_username,
			u.github_email,
			u.role,
			u.created_at
		FROM users u
		WHERE u.id = $1`

	err := db.DB.QueryRow(baseQuery, userID).Scan(
		&profile.ID,
		&profile.GitHubID,
		&profile.GitHubUsername,
		&email,
		&profile.Role,
		&profile.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return UserProfileResponse{}, fmt.Errorf("user not found")
		}
		return UserProfileResponse{}, fmt.Errorf("failed to fetch user profile: %w", err)
	}

	if email.Valid {
		profile.GitHubEmail = email.String
	}

	// If contributor, calculate total earnings
	if profile.Role == "contributor" {
		earnings, err := calculateTotalEarnings(userID)
		if err != nil {
			log.Printf("Warning: failed to calculate earnings for user %d: %v", userID, err)
			earnings = 0
		}
		profile.TotalEarnings = earnings
	}

	return profile, nil
}

// calculateTotalEarnings sums up all earnings for a contributor
func calculateTotalEarnings(contributorID int) (float64, error) {
	var totalEarnings float64

	const earningsQuery = `
		SELECT COALESCE(SUM(amount), 0) as total
		FROM (
			SELECT COALESCE(actual_payout, 0) as amount
			FROM pull_requests
			WHERE contributor_id = $1 AND paid_at IS NOT NULL

			UNION ALL

			SELECT COALESCE(bounty_amount, 0) as amount
			FROM bounties
			WHERE claimed_by = $1 AND paid_at IS NOT NULL

			UNION ALL

			SELECT COALESCE(amount, 0) as amount
			FROM contributions
			WHERE contributor_id = $1 AND paid_at IS NOT NULL
		) as all_earnings`

	err := db.DB.QueryRow(earningsQuery, contributorID).Scan(&totalEarnings)
	if err != nil {
		return 0, fmt.Errorf("failed to calculate total earnings: %w", err)
	}

	return totalEarnings, nil
}

// UpdateUserRole updates the role of a user
func UpdateUserRole(userID int, newRole string) error {
	if newRole != "maintainer" && newRole != "contributor" {
		return fmt.Errorf("invalid role: must be 'maintainer' or 'contributor'")
	}

	const updateQuery = `
		UPDATE users
		SET role = $1
		WHERE github_id = $2`

	result, err := db.DB.Exec(updateQuery, newRole, userID)
	if err != nil {
		return fmt.Errorf("failed to update user role: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("user not found")
	}

	log.Printf("User %d role updated to %s", userID, newRole)
	return nil
}

// PullRequestResponse represents a PR in the API response

// GetPullRequestsByInstallation retrieves PRs for an installation with optional status filter
func GetPullRequestsByInstallation(installationID int, status string) ([]PullRequestResponse, error) {
	var prs []PullRequestResponse

	query := `
		SELECT
			id,
			github_pr_id,
			github_pr_number,
			repo_name,
			title,
			contributor_id,
			complexity_score,
			estimated_payout,
			actual_payout,
			status,
			merged_at,
			paid_at,
			created_at
		FROM pull_requests
		WHERE installation_id = $1`

	args := []interface{}{installationID}

	// Add status filter if provided
	if status != "" {
		query += ` AND status = $2`
		args = append(args, status)
	}

	query += ` ORDER BY created_at DESC`

	rows, err := db.DB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch pull requests: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var pr PullRequestResponse
		var title sql.NullString
		var actualPayout sql.NullFloat64
		var mergedAt, paidAt sql.NullTime

		err := rows.Scan(
			&pr.ID,
			&pr.GitHubPRID,
			&pr.GitHubPRNumber,
			&pr.RepoName,
			&title,
			&pr.ContributorID,
			&pr.ComplexityScore,
			&pr.EstimatedPayout,
			&actualPayout,
			&pr.Status,
			&mergedAt,
			&paidAt,
			&pr.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan pull request: %w", err)
		}

		// Handle nullable fields
		if title.Valid {
			pr.Title = title.String
		}
		if actualPayout.Valid {
			payout := actualPayout.Float64
			pr.ActualPayout = &payout
		}
		if mergedAt.Valid {
			merged := mergedAt.Time.Format("2006-01-02T15:04:05Z")
			pr.MergedAt = &merged
		}
		if paidAt.Valid {
			paid := paidAt.Time.Format("2006-01-02T15:04:05Z")
			pr.PaidAt = &paid
		}

		prs = append(prs, pr)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating pull requests: %w", err)
	}

	return prs, nil
}

// GetPullRequestByID retrieves detailed information about a specific PR
func GetPullRequestByID(prID int) (PullRequestDetailResponse, error) {
	var pr PullRequestDetailResponse
	var title sql.NullString
	var actualPayout sql.NullFloat64
	var mergedAt, paidAt sql.NullTime

	const query = `
		SELECT
			id,
			github_pr_id,
			github_pr_number,
			installation_id,
			contributor_id,
			repo_name,
			title,
			complexity_score,
			estimated_payout,
			actual_payout,
			status,
			merged_at,
			paid_at,
			created_at
		FROM pull_requests
		WHERE id = $1`

	err := db.DB.QueryRow(query, prID).Scan(
		&pr.ID,
		&pr.GitHubPRID,
		&pr.GitHubPRNumber,
		&pr.InstallationID,
		&pr.ContributorID,
		&pr.RepoName,
		&title,
		&pr.ComplexityScore,
		&pr.EstimatedPayout,
		&actualPayout,
		&pr.Status,
		&mergedAt,
		&paidAt,
		&pr.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return PullRequestDetailResponse{}, fmt.Errorf("pull request not found")
		}
		return PullRequestDetailResponse{}, fmt.Errorf("failed to fetch pull request: %w", err)
	}

	// Handle nullable fields
	if title.Valid {
		pr.Title = title.String
	}
	if actualPayout.Valid {
		payout := actualPayout.Float64
		pr.ActualPayout = &payout
	}
	if mergedAt.Valid {
		merged := mergedAt.Time.Format("2006-01-02T15:04:05Z")
		pr.MergedAt = &merged
	}
	if paidAt.Valid {
		paid := paidAt.Time.Format("2006-01-02T15:04:05Z")
		pr.PaidAt = &paid
	}

	return pr, nil
}

// CreateBounty creates a new bounty for an issue
func CreateBounty(req CreateBountyRequest) (int, error) {
	// also check if bounty on same req.IssueUrl already present
	var bountyID int

	installationid, err := GetInstallationIdByMaintainerId(req.MaintainerId)
	userid, err := GetIdFromMaintainerID(req.MaintainerId)

	// TODO: fetch  issue title and issue number  also the issue id language   and  tags though the get issue api
	ctx := context.TODO()
	issueDetails, err := utils.GetIssueDetailsWithEnv(ctx, req.IssueUrl, utils.AppId, utils.PrivateKeyBytes)
	if err != nil {
		return 0, err
	}

	fmt.Println("Got the Issue Details as ", issueDetails.IssueTitle, issueDetails.IssueID, issueDetails.IssueNumber, issueDetails.IssueState)

	// --- NEW CHECK FOR EXISTING BOUNTY ---
	var existingBountyID int
	checkQuery := `
			SELECT id FROM bounties
			WHERE github_issue_id = $1 AND repo_name = $2`

	err = db.DB.QueryRow(
		checkQuery,
		issueDetails.IssueID,
		issueDetails.Repo,
	).Scan(&existingBountyID)

	// If a row is found, a bounty already exists.
	if err == nil {
		fmt.Println("show bounty exists", existingBountyID)
		return 0, fmt.Errorf("bounty already exists for issue %s#%d (ID: %d)",
			issueDetails.Repo, issueDetails.IssueNumber, existingBountyID)
	}

	// Check for "no rows" error, which means we can proceed with creation.
	if err != sql.ErrNoRows {
		return 0, fmt.Errorf("database error while checking for existing bounty: %w", err)
	}
	// --- END OF NEW CHECK ---

	const query = `
		INSERT INTO bounties (
			installation_id,
			github_issue_id,
			github_issue_number,
			repo_name,
			title,
			bounty_amount,
			status,
			created_by,
			difficulty,
			description,
			repo_url
		) VALUES ($1, $2, $3, $4, $5, $6, 'open', $7, $8, $9, $10)
		RETURNING id`

	err = db.DB.QueryRow(
		query,
		installationid,
		issueDetails.IssueID,
		issueDetails.IssueNumber,
		issueDetails.Repo,
		issueDetails.IssueTitle,
		req.BountyAmount,
		userid,
		req.Difficulty,
		req.Description,
		req.IssueUrl,
	).Scan(&bountyID)

	if err != nil {
		return 0, fmt.Errorf("failed to create bounty: %w", err)
	}
	var data utils.LoopsRequest
	useremail, username, err := GetUserEmailAndNameByID(int64(userid))
	data = utils.LoopsRequest{
		TransactionalID: "cmht662x04hma0e0ifixnhedu",
		Email:           useremail,
		DataVariables: utils.LoopNewBounty{
			IssueTitle:     issueDetails.IssueTitle,
			Amount:         strconv.Itoa(int(req.BountyAmount)),
			MaintainerName: username,
			BountyLink:     fmt.Sprintf("https://hitcommit.com/bounties/issue/%d", bountyID),
		},
	}
	err = utils.SendTransactionalEmail(data)
	if err == nil {
		log.Println("Email Sent to User for New Bounty")

	}
	log.Println(err, userid, data)

	log.Printf("Bounty created: ID=%d, Amount=%.2f, Issue=%s#%d, Description=%s",
		bountyID, req.BountyAmount, issueDetails.Repo, issueDetails.IssueNumber, req.Description)

	return bountyID, nil
}

// GetBountyByID retrieves detailed information about a specific bounty
func GetBountyByID(bountyID int) (BountyDetailResponse, error) {
	var bounty BountyDetailResponse
	var title sql.NullString
	var claimedBy sql.NullInt64
	var claimedAt, paidAt sql.NullTime

	const query = `
		SELECT
			id,
			installation_id,
			github_issue_id,
			github_issue_number,
			repo_name,
			title,
			bounty_amount,
			status,
			claimed_by,
			claimed_at,
			paid_at,
			created_by,
			created_at
		FROM bounties
		WHERE id = $1`

	err := db.DB.QueryRow(query, bountyID).Scan(
		&bounty.ID,
		&bounty.InstallationID,
		&bounty.GitHubIssueID,
		&bounty.GitHubIssueNumber,
		&bounty.RepoName,
		&title,
		&bounty.BountyAmount,
		&bounty.Status,
		&claimedBy,
		&claimedAt,
		&paidAt,
		&bounty.CreatedBy,
		&bounty.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return BountyDetailResponse{}, fmt.Errorf("bounty not found")
		}
		return BountyDetailResponse{}, fmt.Errorf("failed to fetch bounty: %w", err)
	}

	// Handle nullable fields
	if title.Valid {
		bounty.Title = title.String
	}
	if claimedBy.Valid {
		claimed := int(claimedBy.Int64)
		bounty.ClaimedBy = &claimed
	}
	if claimedAt.Valid {
		claimed := claimedAt.Time.Format("2006-01-02T15:04:05Z")
		bounty.ClaimedAt = &claimed
	}
	if paidAt.Valid {
		paid := paidAt.Time.Format("2006-01-02T15:04:05Z")
		bounty.PaidAt = &paid
	}
	return bounty, nil
}

// GetBountiesByInstallation retrieves bounties for an installation with optional filters
func GetBountiesByInstallation(maintainerId int, status string) ([]BountyListResponse, error) {
	var bounties []BountyListResponse
	githubInstallationId, err := GetInstallationIdByMaintainerId(maintainerId)
	fmt.Println("insta id", githubInstallationId)

	query := `
		SELECT
			id,
			github_issue_id,
			github_issue_number,
			repo_name,
			title,
			bounty_amount,
			status,
			claimed_by,
			contributors,
			difficulty,
			description,
			created_at
		FROM bounties
		WHERE installation_id = $1`

	args := []interface{}{githubInstallationId}

	// Add status filter if provided
	if status != "" {
		query += ` AND status = $2`
		args = append(args, status)
	}

	query += ` ORDER BY created_at DESC`

	rows, err := db.DB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch bounties: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var bounty BountyListResponse
		var title sql.NullString
		var claimedBy sql.NullInt64
		var difficulty sql.NullString
		var description sql.NullString
		var contributors sql.NullInt64

		err := rows.Scan(
			&bounty.ID,
			&bounty.GitHubIssueID,
			&bounty.GitHubIssueNumber,
			&bounty.RepoName,
			&title,
			&bounty.BountyAmount,
			&bounty.Status,
			&claimedBy,
			&contributors,
			&difficulty,
			&description,
			&bounty.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan bounty: %w", err)
		}

		// Handle nullable fields
		if title.Valid {
			bounty.Title = title.String
		}
		if claimedBy.Valid {
			claimed := int(claimedBy.Int64)
			bounty.ClaimedBy = &claimed
		}
		pTime, err := time.Parse(time.RFC3339, bounty.CreatedAt)
		if err != nil {
			pTime = time.Time{}
		}
		bounty.Description = description.String

		bounty.Timestamp = utils.TimeAgo(pTime)
		bounties = append(bounties, bounty)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating bounties: %w", err)
	}

	return bounties, nil
}

// get all bounties
// GetAllBounties retrieves all bounties across installations with optional filters.
func GetAllBounties(status, difficulty, repoName string) ([]BountyAllListResponse, error) {
	var bounties []BountyAllListResponse

	query := `
		SELECT
			id,
			github_issue_id,
			github_issue_number,
			repo_name,
			title,
			bounty_amount,
			status,
			claimed_by,
			contributors,
			difficulty,
			description,
			language,
			tags,
			hot,
			contributors,
			created_at
		FROM bounties
		WHERE status='open'`

	args := []interface{}{}
	argIndex := 1

	// Optional filters
	if status != "" {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, status)
		argIndex++
	}
	if difficulty != "" {
		query += fmt.Sprintf(" AND difficulty = $%d", argIndex)
		args = append(args, difficulty)
		argIndex++
	}
	if repoName != "" {
		query += fmt.Sprintf(" AND repo_name ILIKE $%d", argIndex)
		args = append(args, "%"+repoName+"%")
		argIndex++
	}

	query += ` ORDER BY created_at DESC`

	rows, err := db.DB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch bounties: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var bounty BountyAllListResponse
		var title, difficulty, description, language sql.NullString
		var tags sql.NullString // JSON or CSV text
		var claimedBy sql.NullInt64
		var contributors, interested sql.NullInt64
		var hot sql.NullBool

		err := rows.Scan(
			&bounty.ID,
			&bounty.GitHubIssueID,
			&bounty.GitHubIssueNumber,
			&bounty.RepoName,
			&title,
			&bounty.BountyAmount,
			&bounty.Status,
			&claimedBy,
			&contributors,
			&difficulty,
			&description,
			&language,
			&tags,
			&hot,
			&interested,
			&bounty.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan bounty: %w", err)
		}

		// Handle nullables
		if title.Valid {
			bounty.Title = title.String
		}
		if description.Valid {
			bounty.Description = description.String
		}
		if difficulty.Valid {
			bounty.Difficulty = difficulty.String
		}
		if language.Valid {
			bounty.Language = language.String
		}
		if claimedBy.Valid {
			val := int(claimedBy.Int64)
			bounty.ClaimedBy = &val
		}
		if contributors.Valid {
			bounty.Contributors = int(contributors.Int64)
		}
		if interested.Valid {
			bounty.Interested = int(interested.Int64)
		}
		if hot.Valid {
			bounty.Hot = hot.Bool
		}

		// Parse tags (if JSON or comma-separated)
		if tags.Valid {
			var arr []string
			if err := json.Unmarshal([]byte(tags.String), &arr); err == nil {
				bounty.Tags = arr
			} else {
				bounty.Tags = strings.Split(tags.String, ",")
			}
		}

		// Relative time
		pTime, err := time.Parse(time.RFC3339, bounty.CreatedAt)
		if err != nil {
			pTime = time.Time{}
		}
		bounty.Timestamp = utils.TimeAgo(pTime)

		bounties = append(bounties, bounty)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating bounties: %w", err)
	}

	return bounties, nil
}

// ClaimBounty allows a contributor to claim a bounty
func ClaimBounty(bountyID int, contributorID int) error {
	const query = `
		UPDATE bounties
		SET status = 'claimed',
			claimed_by = $1,
			claimed_at = NOW()
		WHERE id = $2 AND status = 'open'`

	result, err := db.DB.Exec(query, contributorID, bountyID)
	if err != nil {
		return fmt.Errorf("failed to claim bounty: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("bounty not found or already claimed")
	}

	log.Printf("Bounty %d claimed by contributor %d", bountyID, contributorID)
	return nil
}

// UpdateBountyAmount updates the amount of a bounty
func UpdateBountyAmount(bountyID int, newAmount float64) error {
	if newAmount <= 0 {
		return fmt.Errorf("bounty amount must be greater than 0")
	}

	const query = `
		UPDATE bounties
		SET bounty_amount = $1
		WHERE id = $2`

	result, err := db.DB.Exec(query, newAmount, bountyID)
	if err != nil {
		return fmt.Errorf("failed to update bounty amount: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("bounty not found")
	}

	log.Printf("Bounty %d amount updated to %.2f", bountyID, newAmount)
	return nil
}

func GetUserRole(userID int) (*UserRoleResult, error) {
	const query = `SELECT role FROM users WHERE github_id = $1`
	var role sql.NullString

	err := db.DB.QueryRow(query, userID).Scan(&role)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	} else if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	result := &UserRoleResult{
		UserID:  userID,
		HasRole: role.Valid,
	}

	if role.Valid {
		if role.String != "contributor" && role.String != "maintainer" {
			result.HasRole = false
			return result, nil
		} else {
			result.Role = &role.String
		}
	}

	return result, nil
}

// Function: Fetch all open bounties across all installations
func GetAllOpenBounties() ([]BountyCardResponse, error) {
	var bounties []BountyCardResponse

	query := `
		SELECT
			id,
			title,
			repo_name,
			language,
			bounty_amount,
			difficulty,
			tags,
			hot,
			created_at
		FROM bounties
		WHERE status = 'open'
		ORDER BY hot DESC, created_at DESC
	`

	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch all open bounties: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var bounty BountyCardResponse
		var title sql.NullString
		var language sql.NullString
		var difficulty sql.NullString
		var tags pq.StringArray
		var hot sql.NullBool

		err := rows.Scan(
			&bounty.ID,
			&title,
			&bounty.Repo,
			&language,
			&bounty.Bounty,
			&difficulty,
			&tags,
			&hot,
			&bounty.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan bounty row: %w", err)
		}

		// handle nullable values
		if title.Valid {
			bounty.Title = title.String
		}
		if language.Valid {
			bounty.Language = language.String
		}
		if difficulty.Valid {
			bounty.Difficulty = difficulty.String
		}
		bounty.Tags = []string(tags)
		if hot.Valid {
			bounty.Hot = hot.Bool
		}

		bounties = append(bounties, bounty)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating bounties: %w", err)
	}

	return bounties, nil
}

func GetTopBountiesPerLanguage() ([]BountyCardResponse, error) {
	var bounties []BountyCardResponse

	query := `
		WITH ranked AS (
			SELECT
				id,
				title,
				repo_name,
				language,
				bounty_amount,
				difficulty,
				tags,
				hot,
				created_at,
				ROW_NUMBER() OVER (
					PARTITION BY language
					ORDER BY hot DESC, created_at DESC
				) AS rn
			FROM bounties
			WHERE status = 'open'
		)
		SELECT
			id,
			title,
			repo_name,
			language,
			bounty_amount,
			difficulty,
			tags,
			hot,
			created_at
		FROM ranked
		WHERE rn <= 5
		ORDER BY language, hot DESC, created_at DESC
	`

	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch top bounties per language: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var bounty BountyCardResponse
		var title sql.NullString
		var language sql.NullString
		var difficulty sql.NullString
		var tags pq.StringArray
		var hot sql.NullBool

		err := rows.Scan(
			&bounty.ID,
			&title,
			&bounty.Repo,
			&language,
			&bounty.Bounty,
			&difficulty,
			&tags,
			&hot,
			&bounty.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan bounty row: %w", err)
		}

		if title.Valid {
			bounty.Title = title.String
		}
		if language.Valid {
			bounty.Language = language.String
		}
		if difficulty.Valid {
			bounty.Difficulty = difficulty.String
		}
		bounty.Tags = []string(tags)
		if hot.Valid {
			bounty.Hot = hot.Bool
		}

		bounties = append(bounties, bounty)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating bounties: %w", err)
	}

	return bounties, nil
}

//
//

func GetDetailedIssueFromDB(ctx context.Context, issueNumber int64) (*IssueMetadata, error) {
	query := `
		SELECT
			id,
			bounty_amount,
			difficulty,
			hot,
			repo_url,
			description
		FROM bounties
		WHERE id = $1
		LIMIT 1;
	`

	var issue IssueMetadata

	row := db.DB.QueryRowContext(ctx, query, issueNumber)

	err := row.Scan(
		&issue.IssueID,
		&issue.Bounty,
		&issue.Difficulty,
		&issue.Hot,
		&issue.IssueUrl,
		&issue.Description,
	)
	if err != nil {
		return nil, err
	}

	return &issue, nil
}

// detailed issue api
func GetFullIssue(ctx context.Context, issueId int64) (*FullIssueResponse, error) {
	// Step 2: Fetch additional data from your DB
	dbInfo, err := GetDetailedIssueFromDB(ctx, issueId)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch DB info: %w", err)
	}
	// Step 1: Fetch details from GitHub
	issue, err := utils.GetDetailedIssue(ctx, dbInfo.IssueUrl, utils.AppId, utils.PrivateKeyBytes)
	if err != nil {
		return nil, err
	}

	// Step 3: Construct response
	resp := &FullIssueResponse{
		ID:    int(issue.IssueID),
		Title: issue.IssueTitle,
		// Description: issue.IssueBody,
		Repo:       issue.RepoFullName,
		RepoURL:    fmt.Sprintf("https://github.com/%s", issue.RepoFullName),
		IssueURL:   fmt.Sprintf("https://github.com/%s/issues/%d", issue.RepoFullName, issue.IssueNumber),
		Language:   issue.TopLanguage,
		Bounty:     int(dbInfo.Bounty),
		Difficulty: dbInfo.Difficulty,
		Tags:       issue.Tags,
		Hot:        dbInfo.Hot,
		Timestamp:  utils.TimeAgo(issue.CreatedAt), // or format from CreatedAt
		CreatedAt:  issue.CreatedAt.Format("2006-01-02"),
	}
	if issue.IssueBody == "" {
		resp.Description = dbInfo.Description
	} else {
		resp.Description = issue.IssueBody
	}

	resp.Author.Username = issue.AuthorUsername
	resp.Author.Avatar = issue.AuthorAvatar

	resp.Maintainer.Username = issue.MaintainerUsername
	resp.Maintainer.Avatar = issue.MaintainerAvatar

	resp.LatestComment.Author = issue.LatestCommentAuthor
	resp.LatestComment.Avatar = issue.LatestCommentAvatar
	resp.LatestComment.Content = issue.LatestCommentBody
	resp.LatestComment.Timestamp = issue.LatestCommentTime.Format("15:04 PM")

	resp.Stats.Comments = issue.CommentsCount
	resp.Stats.Stars = issue.StarsCount
	resp.Stats.Forks = issue.ForksCount

	return resp, nil
}

func HandleEscrowFunding(
	ctx context.Context,
	amount string,
	externalTxnID string,
	memo string,
) error {
	tx, err := db.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to start db transaction: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	// --- STEP 1: parse memo ---
	var userID int64
	var maintainerUserID int
	if strings.HasPrefix(memo, "F-") {
		githubIDStr := strings.TrimPrefix(memo, "F-")
		githubID, parseErr := strconv.ParseInt(githubIDStr, 10, 64)
		userID = githubID

		if parseErr != nil {
			log.Println("⚠️ Invalid memo format:", memo)
		} else {
			err = tx.QueryRowContext(ctx, `SELECT id FROM users WHERE github_id = $1`, githubID).Scan(&maintainerUserID)
			if err != nil {
				log.Printf("⚠️ No user found for github_id=%d\n", githubID)
				maintainerUserID = 0
			} else {
				log.Printf("🔗 Linked memo %s → user_id=%d\n", memo, maintainerUserID)
			}
		}
	} else {
		log.Println("⚠️ Memo not in expected format F-github_id:", memo)
	}

	// --- STEP 2: find or create wallet for this maintainer ---
	var walletID int
	if maintainerUserID > 0 {
		err = tx.QueryRowContext(ctx, `
			SELECT w.id
			FROM wallets w
			JOIN installations i ON i.id = w.installation_id
			WHERE i.maintainer_id = $1
		`, userID).Scan(&walletID)

		if err == sql.ErrNoRows {
			// create wallet if missing
			log.Println("ℹ️ No wallet found for maintainer; creating one...")
			err = tx.QueryRowContext(ctx, `
				INSERT INTO wallets (
					installation_id,
					stellar_balance,
					stellar_deposited,
					stellar_paid_out,
					paypal_balance,
					paypal_deposited,
					paypal_paid_out
				)
				VALUES (
					(SELECT id FROM installations WHERE maintainer_id = $1 LIMIT 1),
					$2, $2, 0, 0, 0, 0
				)
				RETURNING id
			`, userID, amount).Scan(&walletID)
			if err != nil {
				return fmt.Errorf("failed to create wallet: %w", err)
			}
		} else if err != nil {
			return fmt.Errorf("failed to fetch wallet: %w", err)
		}
	}

	// --- STEP 3: insert into transactions table ---
	query := `
		INSERT INTO transactions (
			type,
			amount,
			payment_method,
			external_txn_id,
			escrow_id,
			payer_id,
			wallet_id,
			status,
			notes,
			created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id;
	`

	now := time.Now()
	var txnID int
	var escrowID sql.NullInt64 // You might want to pass this as a parameter

	err = tx.QueryRowContext(ctx, query,
		"fund",        // type
		amount,        // amount
		"stellar",     // payment_method
		externalTxnID, // external_txn_id
		escrowID,      // escrow_id (nullable)
		sql.NullInt64{Int64: int64(maintainerUserID), Valid: maintainerUserID > 0}, // payer_id
		sql.NullInt64{Int64: int64(walletID), Valid: walletID > 0},                 // wallet_id
		"completed",                   // status
		fmt.Sprintf("Memo: %s", memo), // notes
		now,                           // created_at
	).Scan(&txnID)
	if err != nil {
		return fmt.Errorf("failed to insert transaction: %w", err)
	}

	// --- STEP 4: update wallet balance (Stellar) ---
	if walletID > 0 {
		_, err = tx.ExecContext(ctx, `
			UPDATE wallets
			SET
				stellar_balance = stellar_balance + $1,
				stellar_deposited = stellar_deposited + $1,
				updated_at = NOW()
			WHERE id = $2
		`, amount, walletID)
		if err != nil {
			return fmt.Errorf("failed to update wallet balance: %w", err)
		}
	}

	// --- COMMIT ---
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("failed to commit db transaction: %w", err)
	}
	var data utils.LoopsRequest
	useremail, username, err := GetUserEmailAndNameByID(int64(maintainerUserID))
	if err != nil {
		log.Printf("error from email and username %s", err)
	}
	data = utils.LoopsRequest{
		TransactionalID: "cmhucvq8o3bjlzq0i7igb79b4",
		Email:           useremail,
		DataVariables: utils.LoopFundingRecieved{
			Name:          username,
			Amount:        amount,
			PaymentMethod: "stellar",
		},
	}
	err = utils.SendTransactionalEmail(data)
	log.Printf("Email Sent \n")

	log.Printf("✅ Inserted funding txn #%d → wallet_id=%d, amount=%s\n",
		txnID, walletID, amount)
	return nil
}

// GetTransactionsByUserID returns all transactions where user is payer or payee.

func GetTransactionsByUserID(db *sql.DB, userID int) ([]Transaction, error) {
	userid, err := GetIdFromMaintainerID(userID)
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
		SELECT
			id, wallet_id, type, amount, status, payment_method, external_txn_id,
			payer_id, payee_id, currency, created_at, notes
		FROM transactions
		WHERE payer_id = $1 OR payee_id = $1
		ORDER BY created_at DESC
	`, userid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txns []Transaction
	for rows.Next() {
		var t Transaction
		if err := rows.Scan(
			&t.ID, &t.WalletID, &t.Type, &t.Amount, &t.Status, &t.PaymentMethod,
			&t.ExternalTxnID, &t.PayerID, &t.PayeeID, &t.Currency, &t.CreatedAt, &t.Notes,
		); err != nil {
			return nil, err
		}
		txns = append(txns, t)
	}

	return txns, nil
}
func HandlePayPalFunding(
	ctx context.Context,
	amount string,
	currency string,
	paypalPaymentID string,
	payerEmail string,
	payeeEmail string,
	userID int, // you’ll extract this from the PayPal JSON
	rawResponse []byte, // full PayPal JSON for logging/debug
) error {
	tx, err := db.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to start db transaction: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	// --- STEP 1: Find or create wallet for this user ---
	var walletID int
	err = tx.QueryRowContext(ctx, `
		SELECT w.id
		FROM wallets w
		JOIN installations i ON i.id = w.installation_id
		WHERE i.maintainer_id = $1
	`, userID).Scan(&walletID)

	if err == sql.ErrNoRows {
		log.Printf("ℹ️ No wallet found for user %d; creating one...", userID)
		err = tx.QueryRowContext(ctx, `
			INSERT INTO wallets (
				installation_id,
				stellar_balance,
				stellar_deposited,
				stellar_paid_out,
				paypal_balance,
				paypal_deposited,
				paypal_paid_out
			)
			VALUES (
				(SELECT id FROM installations WHERE maintainer_id = $1 LIMIT 1),
				0, 0, 0, $2, $2, 0
			)
			RETURNING id
		`, userID, amount).Scan(&walletID)
		if err != nil {
			return fmt.Errorf("failed to create wallet: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("failed to fetch wallet: %w", err)
	}

	// --- STEP 2: Record raw PayPal transaction ---
	var paypalTxnID int
	err = tx.QueryRowContext(ctx, `
		INSERT INTO paypal_transactions (
			paypal_payment_id,
			payer_email,
			payee_email,
			amount,
			currency,
			status,
			raw_response
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`,
		paypalPaymentID,
		payerEmail,
		payeeEmail,
		amount,
		currency,
		"COMPLETED",
		rawResponse,
	).Scan(&paypalTxnID)
	if err != nil {
		return fmt.Errorf("failed to insert PayPal transaction: %w", err)
	}

	mainUser, err := GetIdFromMaintainerID(userID)
	// --- STEP 3: Record unified transaction entry ---
	var txnID int
	now := time.Now()
	err = tx.QueryRowContext(ctx, `
		INSERT INTO transactions (
			type,
			amount,
			payment_method,
			external_txn_id,
			paypal_txn_id,
			payer_id,
			wallet_id,
			status,
			created_at,
			currency
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'completed', $8, $9)
		RETURNING id
	`,
		"fund", amount, "paypal", paypalPaymentID,
		sql.NullInt64{Int64: int64(paypalTxnID), Valid: true},
		sql.NullInt64{Int64: int64(mainUser), Valid: mainUser > 0},
		sql.NullInt64{Int64: int64(walletID), Valid: walletID > 0},
		now, currency,
	).Scan(&txnID)
	if err != nil {
		return fmt.Errorf("failed to insert transaction: %w", err)
	}

	// --- STEP 4: Update wallet PayPal balances ---
	_, err = tx.ExecContext(ctx, `
		UPDATE wallets
		SET
			paypal_balance = paypal_balance + $1,
			paypal_deposited = paypal_deposited + $1,
			updated_at = NOW()
		WHERE id = $2
	`, amount, walletID)
	if err != nil {
		return fmt.Errorf("failed to update wallet balance: %w", err)
	}

	// --- COMMIT ---
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("failed to commit db transaction: %w", err)
	}

	log.Printf("✅ PayPal funding recorded: txn_id=%d, paypal_txn_id=%d, user_id=%d, amount=%s %s\n",
		txnID, paypalTxnID, mainUser, amount, currency)
	return nil
}

func GetWalletByInstallation(installationID int64) (*Wallet, error) {
	var w Wallet
	id, err := GetIDFromInstalltionId(int(installationID))
	log.Println("id from installation id is", id)

	err = db.DB.QueryRow(`
        SELECT id, stellar_balance, paypal_balance
        FROM wallets
        WHERE installation_id = $1
        LIMIT 1
    `, id).Scan(
		&w.ID,
		&w.StellarBalance,
		&w.PaypalBalance,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	log.Println("The wallet has ", w)
	return &w, err
}

func WalletHasBalance(w *Wallet) bool {
	return w.StellarBalance > 0 || w.PaypalBalance > 0
}
func GetUserByGithubLogin(login int64) (*int, error) {
	var u int
	err := db.DB.QueryRow(`
        SELECT id FROM users WHERE github_id = $1 LIMIT 1
    `, login).Scan(&u)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &u, err
}

func CreateContribution(c *Contribution) (int, error) {
	var id int
	err := db.DB.QueryRow(`
        INSERT INTO contributions (
            contributor_id,
            contribution_type,
            description,
            reference_url,
            amount,
            status
        ) VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING id
    `,
		c.ContributorID,
		c.ContributionType,
		c.Description,
		c.ReferenceURL,
		c.Amount,
		c.Status,
	).Scan(&id)

	return id, err
}

func CloseBounty(bountyID int) error {
	query := `
        UPDATE bounties
        SET status = 'closed'
        WHERE id = $1
    `
	_, err := db.DB.Exec(query, bountyID)
	return err
}
