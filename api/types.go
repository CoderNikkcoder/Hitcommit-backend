package api

import (
	"crypto/rsa"
	"database/sql"
	"time"
)

// GitHubAccessTokenRequest is used to structure the request body when exchanging the code for a token.
type GitHubUser struct {
	ID        int64  `json:"id"`
	Login     string `json:"login"` // GitHub username
	Name      string `json:"name"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	AvatarURL string `json:"avatar_url"`
}

// UserDBModel matches the fields in the SQL CREATE TABLE statement provided by the user.
type UserDBModel struct {
	ID             int       `json:"id"`
	GitHubID       int64     `json:"github_id"`
	GitHubUsername string    `json:"github_username"` // Matches github_username column
	GitHubEmail    string    `json:"github_email"`    // Matches github_email column
	Role           string    `json:"role"`            // Matches role column, defaults to 'contributor'
	CreatedAt      time.Time `json:"created_at"`      // Matches created_at column
}

type UserProfileResponse struct {
	ID             int     `json:"id"`
	GitHubID       int64   `json:"github_id"`
	GitHubUsername string  `json:"github_username"`
	GitHubEmail    string  `json:"github_email"`
	Role           string  `json:"role"`
	TotalEarnings  float64 `json:"total_earnings,omitempty"`
	CreatedAt      string  `json:"created_at"`
}

// UpdateRoleRequest represents the request body for POST /api/user/role
type UpdateRoleRequest struct {
	ID   string `json:"id"`
	Role string `json:"role"`
}

type UserRoleResult struct {
	Role    *string
	HasRole bool
	UserID  int
}

type PullRequestResponse struct {
	ID              int      `json:"id"`
	GitHubPRID      int64    `json:"github_pr_id"`
	GitHubPRNumber  int      `json:"github_pr_number"`
	RepoName        string   `json:"repo_name"`
	Title           string   `json:"title"`
	ContributorID   int      `json:"contributor_id"`
	ComplexityScore int      `json:"complexity_score"`
	EstimatedPayout float64  `json:"estimated_payout"`
	ActualPayout    *float64 `json:"actual_payout"`
	Status          string   `json:"status"`
	MergedAt        *string  `json:"merged_at"`
	PaidAt          *string  `json:"paid_at"`
	CreatedAt       string   `json:"created_at"`
}

type CreateInstallationRequest struct {
	InstallationID int64 `json:"installation_id"`
	MaintainerID   int   `json:"maintainer_id"`
}

type InstallationTarget struct {
	Account struct {
		Login string `json:"login"`
	} `json:"account"`
}
type HandlerContext struct {
	AppID         string
	WebhookSecret string
	PrivateKey    *rsa.PrivateKey
}

// InstallationRequest defines the input payload
type InstallationRequest struct {
	GithubInstallationID int64  `json:"github_installation_id"`
	GithubOrgName        string `json:"github_org_name"`
	MaintainerID         int    `json:"maintainer_id"`
}

// InstallationResponse defines the output payload
type InstallationResponse struct {
	ID                   int    `json:"id"`
	GithubInstallationID int64  `json:"github_installation_id"`
	GithubOrgName        string `json:"github_org_name"`
	MaintainerID         int    `json:"maintainer_id"`
	Message              string `json:"message"`
}

// Response struct
type BountyCardResponse struct {
	ID         int       `json:"id"`
	Title      string    `json:"title"`
	Repo       string    `json:"repo"`
	Language   string    `json:"language"`
	Bounty     float64   `json:"bounty"`
	Difficulty string    `json:"difficulty"`
	Tags       []string  `json:"tags"`
	Hot        bool      `json:"hot"`
	CreatedAt  time.Time `json:"created_at"`
}

// CreateBountyRequest represents the request body for creating a bounty
type CreateBountyRequest struct {
	MaintainerId int     `json:"maintainer_id"`
	Difficulty   string  `json:"difficulty"`
	Description  string  `json:"description,omitempty"`
	BountyAmount float64 `json:"bounty_amount"`
	IssueUrl     string  `json:"issue_url"`
}

// CreateBountyResponse represents the response after creating a bounty
type CreateBountyResponse struct {
	BountyID int `json:"bounty_id"`
}

// PullRequestDetailResponse represents detailed PR information
type PullRequestDetailResponse struct {
	ID              int      `json:"id"`
	GitHubPRID      int64    `json:"github_pr_id"`
	GitHubPRNumber  int      `json:"github_pr_number"`
	InstallationID  int      `json:"installation_id"`
	ContributorID   int      `json:"contributor_id"`
	RepoName        string   `json:"repo_name"`
	Title           string   `json:"title"`
	ComplexityScore int      `json:"complexity_score"`
	EstimatedPayout float64  `json:"estimated_payout"`
	ActualPayout    *float64 `json:"actual_payout"`
	Status          string   `json:"status"`
	MergedAt        *string  `json:"merged_at"`
	PaidAt          *string  `json:"paid_at"`
	CreatedAt       string   `json:"created_at"`
}

type FullIssueResponse struct {
	ID          int      `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Repo        string   `json:"repo"`
	RepoURL     string   `json:"repoUrl"`
	IssueURL    string   `json:"issueUrl"`
	Language    string   `json:"language"`
	Bounty      int      `json:"bounty"`
	Difficulty  string   `json:"difficulty"`
	Tags        []string `json:"tags"`
	Hot         bool     `json:"hot"`
	Timestamp   string   `json:"timestamp"`
	CreatedAt   string   `json:"createdAt"`

	Author struct {
		Username string `json:"username"`
		Avatar   string `json:"avatar"`
	} `json:"author"`

	Maintainer struct {
		Username string `json:"username"`
		Avatar   string `json:"avatar"`
	} `json:"maintainer"`

	LatestComment struct {
		Author    string `json:"author"`
		Avatar    string `json:"avatar"`
		Content   string `json:"content"`
		Timestamp string `json:"timestamp"`
	} `json:"latestComment"`

	Stats struct {
		Forks    int `json:"forks"`
		Comments int `json:"comments"`
		Stars    int `json:"stars"`
	} `json:"stats"`
}

type IssueMetadata struct {
	IssueID     int64
	IssueUrl    string
	Bounty      float64 `json:"bounty,omitempty"`
	Difficulty  string
	Description string `json:"description,omitempty"`
	Hot         bool
}

// BountyDetailResponse represents detailed bounty information
type BountyDetailResponse struct {
	ID                int     `json:"id"`
	InstallationID    int     `json:"installation_id"`
	GitHubIssueID     int64   `json:"github_issue_id"`
	GitHubIssueNumber int     `json:"github_issue_number"`
	RepoName          string  `json:"repo_name"`
	Title             string  `json:"title"`
	BountyAmount      float64 `json:"bounty_amount"`
	Status            string  `json:"status"`
	ClaimedBy         *int    `json:"claimed_by"`
	ClaimedAt         *string `json:"claimed_at"`
	PaidAt            *string `json:"paid_at"`
	CreatedBy         int     `json:"created_by"`
	CreatedAt         string  `json:"created_at"`
}

type BountyAllListResponse struct {
	ID                int      `json:"id"`
	GitHubIssueID     int64    `json:"github_issue_id"`
	GitHubIssueNumber int      `json:"github_issue_number"`
	RepoName          string   `json:"repo"`
	Title             string   `json:"title"`
	Description       string   `json:"description"`
	BountyAmount      float64  `json:"bounty"`
	Status            string   `json:"status"`
	ClaimedBy         *int     `json:"claimed_by,omitempty"`
	Difficulty        string   `json:"difficulty"`
	Contributors      int      `json:"contributors"`
	Language          string   `json:"language"`
	Tags              []string `json:"tags"`
	Hot               bool     `json:"hot"`
	Interested        int      `json:"interested"`
	Timestamp         string   `json:"timestamp"`
	CreatedAt         string   `json:"created_at"`
}

// BountyListResponse represents a bounty in list view
type BountyListResponse struct {
	ID                int     `json:"id"`
	GitHubIssueID     int64   `json:"github_issue_id"`
	GitHubIssueNumber int     `json:"github_issue_number"`
	RepoName          string  `json:"repository"`
	Title             string  `json:"issue"`
	BountyAmount      float64 `json:"amount"`
	Status            string  `json:"status"`
	ClaimedBy         *int    `json:"claimedBy"`
	CreatedAt         string  `json:"createdAt"`
	Difficulty        string  `json:"difficulty"`
	Contributors      string  `json:"contributors"`
	Timestamp         string  `json:"timestamp"`
	Description       string  `json:"description"`
}

// ClaimBountyRequest represents the request body for claiming a bounty
type ClaimBountyRequest struct {
	ContributorID int `json:"contributor_id"`
}

// UpdateBountyAmountRequest represents the request body for updating bounty amount
type UpdateBountyAmountRequest struct {
	BountyAmount float64 `json:"bounty_amount"`
}

type Bounty struct {
	ID     int64   `json:"id"`
	Status string  `json:"status"`
	PaidAt *string `json:"paid_at,omitempty"`
}

type Transaction struct {
	ID            int            `json:"id"`
	WalletID      sql.NullInt64  `json:"wallet_id"`
	Type          string         `json:"type"`
	Amount        float64        `json:"amount"`
	Status        string         `json:"status"`
	PaymentMethod string         `json:"payment_method"`
	ExternalTxnID sql.NullString `json:"external_txn_id"`
	PayerID       sql.NullInt64  `json:"payer_id"`
	PayeeID       sql.NullInt64  `json:"payee_id"`
	Currency      string         `json:"currency"`
	CreatedAt     time.Time      `json:"created_at"`
	Notes         sql.NullString `json:"notes"`
}

// Response structs matching your frontend data structures
type BountyPaymentData struct {
	Month  string  `json:"month"`
	Amount float64 `json:"amount"`
}

type Wallet struct {
	ID             int
	StellarBalance float64
	PaypalBalance  float64
}

type IssueStatusData struct {
	Month  string `json:"month"`
	Open   int    `json:"open"`
	Closed int    `json:"closed"`
}

type LanguageDistribution struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
	Color string  `json:"color"`
}

type RecentBounty struct {
	ID          int     `json:"id"`
	Issue       string  `json:"issue"`
	Contributor string  `json:"contributor"`
	Amount      float64 `json:"amount"`
	Status      string  `json:"status"`
	Date        string  `json:"date"`
}

type DashboardResponse struct {
	BountyPaymentData    []BountyPaymentData    `json:"bountyPaymentData"`
	IssueStatusData      []IssueStatusData      `json:"issueStatusData"`
	LanguageDistribution []LanguageDistribution `json:"languageDistribution"`
	RecentBounties       []RecentBounty         `json:"recentBounties"`
	Balance              UserBalances           `json:"balance"`
}

type Contribution struct {
	ID               int        `db:"id"`
	ContributorID    int        `db:"contributor_id"`
	ContributionType string     `db:"contribution_type"`
	Description      string     `db:"description"`
	ReferenceURL     *string    `db:"reference_url"`
	Amount           float64    `db:"amount"`
	Status           string     `db:"status"`
	ApprovedBy       *int       `db:"approved_by"`
	PaidAt           *time.Time `db:"paid_at"`
	CreatedAt        time.Time  `db:"created_at"`
}
type UserBalances struct {
	PayPal float64        `json:"paypal"`
	Crypto CryptoBalances `json:"crypto"`
}

type CryptoBalances struct {
	Stellar float64 `json:"stellar"`
}

type PullRequest struct {
	GithubPRID     int64
	GithubPRNumber int
	InstallationID sql.NullInt64
	ContributorID  sql.NullInt64
	RepoName       string
	Title          string
}
