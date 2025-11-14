package utils

import (
	"database/sql"
	"encoding/json"
	"time"
)

type GitHubUser struct {
	ID        int64  `json:"id"`
	Login     string `json:"login"` // GitHub username
	Name      string `json:"name"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatar_url"`
}
type PayPalWebhookEvent struct {
	ID             string          `json:"id"`
	EventType      string          `json:"event_type"`
	Summary        string          `json:"summary"`
	ResourceType   string          `json:"resource_type"`
	Resource       json.RawMessage `json:"resource"`
	TransmissionID string          `json:"transmission_id"`
}

type OrderDetails struct {
	ID         string `json:"id"`
	Intent     string `json:"intent"`
	Status     string `json:"status"`
	CreateTime string `json:"create_time"`
	UpdateTime string `json:"update_time"`
	Payer      struct {
		Name struct {
			GivenName string `json:"given_name"`
			Surname   string `json:"surname"`
		} `json:"name"`
		EmailAddress string `json:"email_address"`
		PayerID      string `json:"payer_id"`
		Address      struct {
			CountryCode string `json:"country_code"`
		} `json:"address"`
	} `json:"payer"`
	PurchaseUnits []struct {
		ReferenceID string `json:"reference_id"`
		Description string `json:"description"`
		CustomID    string `json:"custom_id"`
		Amount      struct {
			CurrencyCode string `json:"currency_code"`
			Value        string `json:"value"`
		} `json:"amount"`
		Payee struct {
			EmailAddress string `json:"email_address"`
			MerchantID   string `json:"merchant_id"`
		} `json:"payee"`
		Shipping struct {
			Name struct {
				FullName string `json:"full_name"`
			} `json:"name"`
			Address struct {
				AddressLine1 string `json:"address_line_1"`
				AdminArea2   string `json:"admin_area_2"`
				AdminArea1   string `json:"admin_area_1"`
				PostalCode   string `json:"postal_code"`
				CountryCode  string `json:"country_code"`
			} `json:"address"`
		} `json:"shipping"`
		Payments struct {
			Captures []struct {
				ID     string `json:"id"`
				Status string `json:"status"`
				Amount struct {
					Value        string `json:"value"`
					CurrencyCode string `json:"currency_code"`
				} `json:"amount"`
				CreateTime string `json:"create_time"`
				UpdateTime string `json:"update_time"`
			} `json:"captures"`
		} `json:"payments"`
	} `json:"purchase_units"`
}

// DataVariables represents the dynamic data fields for the email template.
type NewBountyDataVariables struct {
	IssueTitle     string `json:"issue_title"`
	MaintainerName string `json:"maintainer_name"`
	BountyAmount   string `json:"bounty_amount"`
	BountyLink     string `json:"bounty_link"`
}
type LoopOnboarding struct {
	Name string `json:"name"`
}

type LoopFundingRecieved struct {
	Name          string `json:"name"`
	Amount        string `json:"amount"`
	PaymentMethod string `json:"payment_method"`
}
type LoopNewBounty struct {
	IssueTitle     string `json:"issue_title"`
	MaintainerName string `json:"maintainer_name"`
	Amount         string `json:"bounty_amount"`
	BountyLink     string `json:"bounty_link"`
}

// LoopsRequest represents the entire payload structure for the transactional API call.
type LoopsRequest struct {
	TransactionalID string `json:"transactionalId"`
	Email           string `json:"email"`
	DataVariables   any    `json:"dataVariables"`
}

// type PayPalWebhookEvent struct {
// 	ID           string          `json:"id"`
// 	EventVersion string          `json:"event_version"`
// 	CreateTime   string          `json:"create_time"`
// 	EventType    string          `json:"event_type"`
// 	ResourceType string          `json:"resource_type"`
// 	Resource     json.RawMessage `json:"resource"`
// }

type PayPalOrderDetails struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Intent string `json:"intent"`
	Payer  struct {
		EmailAddress string `json:"email_address"`
		PayerID      string `json:"payer_id"`
		Name         struct {
			GivenName string `json:"given_name"`
			Surname   string `json:"surname"`
		} `json:"name"`
	} `json:"payer"`
	PurchaseUnits []struct {
		CustomID string `json:"custom_id"`
		Payee    struct {
			EmailAddress string `json:"email_address"`
		} `json:"payee"`
		Amount struct {
			Value        string `json:"value"`
			CurrencyCode string `json:"currency_code"`
		} `json:"amount"`
		Payments struct {
			Captures []struct {
				ID string `json:"id"`
			} `json:"captures"`
		} `json:"payments"`
	} `json:"purchase_units"`
}

type DetailedIssue struct {
	IssueNumber int
	IssueID     int64
	IssueTitle  string
	IssueBody   string
	IssueState  string

	Owner        string
	Repo         string
	RepoFullName string

	TopLanguage string
	Tags        []string

	// ✅ New fields
	CreatedAt      time.Time
	AuthorUsername string
	AuthorAvatar   string

	MaintainerUsername string
	MaintainerAvatar   string

	LatestCommentAuthor string
	LatestCommentAvatar string
	LatestCommentBody   string
	LatestCommentTime   time.Time

	CommentsCount int
	StarsCount    int
	ForksCount    int
}

type IssueValidationResponse struct {
	Valid      bool   `json:"valid"`
	HasApp     bool   `json:"hasApp"`
	Message    string `json:"message"`
	IssueTitle string `json:"issueTitle,omitempty"`
	RepoName   string `json:"repoName,omitempty"`
	Owner      string `json:"owner,omitempty"`
	Repo       string `json:"repo,omitempty"`
	IssueNum   int    `json:"issueNumber,omitempty"`
}

type IssueDetails struct {
	// Issue Info
	IssueNumber int    `json:"issueNumber,omitempty"`
	IssueID     int64  `json:"issueId,omitempty"`
	IssueTitle  string `json:"issueTitle,omitempty"`
	IssueBody   string `json:"issueBody,omitempty"`
	IssueState  string `json:"issueState,omitempty"`

	// Repository Info
	Owner        string `json:"owner,omitempty"`
	Repo         string `json:"repo,omitempty"`
	RepoFullName string `json:"repoFullName,omitempty"`

	TopLanguage string `json:"topLanguage,omitempty"` // Most used language

	// Tags/Labels
	Tags []string `json:"tags,omitempty"`
}

type PullRequest struct {
	ID              int
	GithubPRID      int64
	GithubPRNumber  int
	InstallationID  int
	ContributorID   int
	RepoName        string
	Title           string
	LinesChanged    int
	FilesChanged    int
	ComplexityScore int
	EstimatedPayout float64
	ActualPayout    sql.NullFloat64
	Status          string
}

type Bounty struct {
	ID           int
	IssueNumber  int
	RepoName     string
	BountyAmount float64
	Status       string
}
