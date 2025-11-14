package utils

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/bradleyfalzon/ghinstallation/v2"
	"github.com/google/go-github/v66/github"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// GitHub OAuth Constants
	// GitHubClientID     = "YOUR_GITHUB_CLIENT_ID"
	// GitHubClientSecret = "YOUR_GITHUB_CLIENT_SECRET"
	// GitHubTokenURL     = "https://github.com/login/oauth/access_token"
	GitHubUserAPI = "https://api.github.com/user"
	apiURL        = "https://app.loops.so/api/v1/transactional"
)

var (
	AppId         = ""
	WebhookSecret = ""
	LOOPS_API_KEY = ""
)
var PrivateKey *rsa.PrivateKey
var PrivateKeyBytes []byte
var GithubSecretKey []byte

func SetEnvs() {
	AppId = os.Getenv("APP_ID")
	WebhookSecret = os.Getenv("WEBHOOK_SECRET")
	privateKeyPath := os.Getenv("PRIVATE_KEY_PATH")
	GithubSecretKey = []byte(os.Getenv("GITHUB_CLIENT_SECRET"))
	LOOPS_API_KEY = os.Getenv("LOOPS_API_KEY")

	privateKeyBytes, err := os.ReadFile(privateKeyPath)
	if err != nil {
		log.Fatalf("Error reading private key: %v", err)
	}
	PrivateKeyBytes = privateKeyBytes

	pkey, err := jwt.ParseRSAPrivateKeyFromPEM(privateKeyBytes)
	if err != nil {
		log.Fatalf("Error parsing private key: %v", err)
	}

	PrivateKey = pkey

}

func GenerateAppJWT(appID string, privateKey *rsa.PrivateKey) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(10 * time.Minute).Unix(),
		"iss": appID,
	})
	return token.SignedString(privateKey)
}

func fetchGitHubUser(accessToken string) (GitHubUser, error) {
	var githubUser GitHubUser

	req, err := http.NewRequest(http.MethodGet, GitHubUserAPI, nil)
	if err != nil {
		return githubUser, fmt.Errorf("could not create user request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("token %s", accessToken))
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return githubUser, fmt.Errorf("error during user profile request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return githubUser, fmt.Errorf("github returned non-200 status %d for user API: %s", resp.StatusCode, string(body))
	}

	if err := json.NewDecoder(resp.Body).Decode(&githubUser); err != nil {
		return githubUser, fmt.Errorf("failed to decode user profile: %w", err)
	}

	if githubUser.ID == 0 {
		return githubUser, fmt.Errorf("user ID not found in profile response")
	}

	log.Printf("Successfully fetched GitHub profile for: %s", githubUser.Login)
	return githubUser, nil
}

func ExtractIssueNumbers(text string) []int {
	// Matches: "fixes #123", "closes #456", "resolves #789", "#123"
	re := regexp.MustCompile(`(?i)(?:fix(?:es|ed)?|close(?:s|d)?|resolve(?:s|d)?)\s*#(\d+)|#(\d+)`)
	matches := re.FindAllStringSubmatch(text, -1)

	issueNumbers := make([]int, 0)
	seen := make(map[int]bool)

	for _, match := range matches {
		var num int
		if match[1] != "" {
			fmt.Sscanf(match[1], "%d", &num)
		} else if match[2] != "" {
			fmt.Sscanf(match[2], "%d", &num)
		}
		if num > 0 && !seen[num] {
			issueNumbers = append(issueNumbers, num)
			seen[num] = true
		}
	}

	return issueNumbers
}

// Parse GitHub issue URL
func parseGitHubIssueURL(issueURL string) (owner, repo string, issueNumber int, err error) {
	re := regexp.MustCompile(`^https://github\.com/([\w-]+)/([\w-]+)/issues/(\d+)$`)
	matches := re.FindStringSubmatch(issueURL)

	if len(matches) != 4 {
		return "", "", 0, fmt.Errorf("invalid GitHub issue URL format")
	}

	owner = matches[1]
	repo = matches[2]
	issueNumber, err = strconv.Atoi(matches[3])
	if err != nil {
		return "", "", 0, fmt.Errorf("invalid issue number")
	}

	return owner, repo, issueNumber, nil
}

// Check if GitHub App is installed on the repository
func ValidateIssueAndAppInstallation(ctx context.Context, issueURL string, appID string, privateKeyBytes []byte) (*IssueValidationResponse, error) {
	// Parse the issue URL
	owner, repo, issueNumber, err := parseGitHubIssueURL(issueURL)
	if err != nil {
		return &IssueValidationResponse{
			Valid:   false,
			HasApp:  false,
			Message: "Invalid GitHub issue URL format",
		}, nil
	}
	appId, err := strconv.ParseInt(appID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid GITHUB_APP_ID: %w", err)
	}

	if len(privateKeyBytes) == 0 {
		return nil, fmt.Errorf("GITHUB_PRIVATE_KEY not set")
	}

	// Create GitHub App authentication transport
	itr, err := ghinstallation.NewAppsTransport(
		http.DefaultTransport,
		appId,
		privateKeyBytes,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create app transport: %w", err)
	}

	// Create GitHub client with App authentication
	appClient := github.NewClient(&http.Client{Transport: itr})

	// Check if the app is installed on this repository
	inst, resp, err := appClient.Apps.FindRepositoryInstallation(ctx, owner, repo)
	if err != nil {
		if resp != nil && resp.StatusCode == 404 {
			// App is not installed on this repository
			return &IssueValidationResponse{
				Valid:   true,
				HasApp:  false,
				Message: "GitHub app not installed on this repository",
				Owner:   owner,
				Repo:    repo,
			}, nil
		}
		return nil, fmt.Errorf("failed to check installation: %w", err)
	}

	// ✅ Step 2: Use installation transport to access repo issues
	installationTransport, err := ghinstallation.New(
		http.DefaultTransport,
		appId,
		inst.GetID(), // 👈 Important: installation ID, not app ID
		privateKeyBytes,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create installation transport: %w", err)
	}

	installationClient := github.NewClient(&http.Client{Transport: installationTransport})

	// Verify the issue exists and is accessible
	issue, resp, err := installationClient.Issues.Get(ctx, owner, repo, issueNumber)
	if err != nil {
		if resp != nil && resp.StatusCode == 404 {
			return &IssueValidationResponse{
				Valid:   false,
				HasApp:  true,
				Message: "Issue not found or inaccessible",
				Owner:   owner,
				Repo:    repo,
			}, nil
		}
		return nil, fmt.Errorf("failed to fetch issue: %w", err)
	}

	// TODO: check if the issue is already closed

	// Everything is valid
	return &IssueValidationResponse{
		Valid:      true,
		HasApp:     true,
		Message:    "Issue found and app is configured correctly",
		IssueTitle: issue.GetTitle(),
		RepoName:   fmt.Sprintf("%s/%s", owner, repo),
		Owner:      owner,
		Repo:       repo,
		IssueNum:   issueNumber,
	}, nil
}

func GetIssueDetailsWithEnv(ctx context.Context, issueURL string, appID string, privateKeyBytes []byte) (*IssueDetails, error) {
	// Parse the issue URL
	owner, repo, issueNumber, err := parseGitHubIssueURL(issueURL)
	if err != nil {
		return nil, fmt.Errorf("error parsing the github Issue Url")
	}
	appId, err := strconv.ParseInt(appID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid GITHUB_APP_ID: %w", err)
	}

	if len(privateKeyBytes) == 0 {
		return nil, fmt.Errorf("GITHUB_PRIVATE_KEY not set")
	}

	// Create GitHub App authentication transport
	itr, err := ghinstallation.NewAppsTransport(
		http.DefaultTransport,
		appId,
		privateKeyBytes,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create app transport: %w", err)
	}

	// Create GitHub client with App authentication
	appClient := github.NewClient(&http.Client{Transport: itr})

	// Check if the app is installed on this repository
	inst, resp, err := appClient.Apps.FindRepositoryInstallation(ctx, owner, repo)
	if err != nil {
		return nil, fmt.Errorf("failed to check installation: %w", err)
	}

	// ✅ Step 2: Use installation transport to access repo issues
	installationTransport, err := ghinstallation.New(
		http.DefaultTransport,
		appId,
		inst.GetID(), // 👈 Important: installation ID, not app ID
		privateKeyBytes,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create installation transport: %w", err)
	}

	installationClient := github.NewClient(&http.Client{Transport: installationTransport})

	// Verify the issue exists and is accessible
	issue, resp, err := installationClient.Issues.Get(ctx, owner, repo, issueNumber)
	if err != nil {
		if resp != nil && resp.StatusCode == 404 {
		}
		return nil, fmt.Errorf("failed to fetch issue: %w", err)
	}

	languages, _, err := installationClient.Repositories.ListLanguages(ctx, owner, repo)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch languages: %w", err)
	}

	// Find the top language (most bytes)
	topLanguage := ""
	maxBytes := 0
	for lang, bytes := range languages {
		if bytes > maxBytes {
			maxBytes = bytes
			topLanguage = lang
		}
	}
	// Extract tags/labels from issue
	tags := make([]string, 0, len(issue.Labels))
	for _, label := range issue.Labels {
		if label.Name != nil {
			tags = append(tags, *label.Name)
		}
	}

	details := &IssueDetails{
		IssueNumber: issue.GetNumber(),
		IssueID:     issue.GetID(),
		IssueTitle:  issue.GetTitle(),
		IssueBody:   issue.GetBody(),
		IssueState:  issue.GetState(),

		Owner:        owner,
		Repo:         repo,
		RepoFullName: fmt.Sprintf("%s/%s", owner, repo),

		TopLanguage: topLanguage,
		Tags:        tags,
	}

	return details, nil
}

func pluralize(value int, unit string) string {
	if value == 1 {
		return fmt.Sprintf("%d %s ago", value, unit)
	}
	return fmt.Sprintf("%d %ss ago", value, unit)
}

func TimeAgo(t time.Time) string {
	duration := time.Since(t)

	switch {
	case duration < time.Minute:
		seconds := int(duration.Seconds())
		if seconds <= 1 {
			return "just now"
		}
		return pluralize(seconds, "second")

	case duration < time.Hour:
		return pluralize(int(duration.Minutes()), "minute")

	case duration < 24*time.Hour:
		return pluralize(int(duration.Hours()), "hour")

	case duration < 30*24*time.Hour:
		return pluralize(int(duration.Hours()/24), "day")

	case duration < 365*24*time.Hour:
		return pluralize(int(duration.Hours()/(24*30)), "month")

	default:
		return pluralize(int(duration.Hours()/(24*365)), "year")
	}
}

func GetDetailedIssue(ctx context.Context, issueURL string, appID string, privateKeyBytes []byte) (*DetailedIssue, error) {
	owner, repo, issueNumber, err := parseGitHubIssueURL(issueURL)
	if err != nil {
		return nil, fmt.Errorf("invalid GitHub issue URL: %w", err)
	}

	appId, err := strconv.ParseInt(appID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid GITHUB_APP_ID: %w", err)
	}

	if len(privateKeyBytes) == 0 {
		return nil, fmt.Errorf("GITHUB_PRIVATE_KEY not set")
	}

	// --- App Auth ---
	itr, err := ghinstallation.NewAppsTransport(http.DefaultTransport, appId, privateKeyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to create app transport: %w", err)
	}
	appClient := github.NewClient(&http.Client{Transport: itr})

	// --- Installation check ---
	inst, _, err := appClient.Apps.FindRepositoryInstallation(ctx, owner, repo)
	if err != nil {
		return nil, fmt.Errorf("failed to check installation: %w", err)
	}

	// --- Installation Auth ---
	installationTransport, err := ghinstallation.New(http.DefaultTransport, appId, inst.GetID(), privateKeyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to create installation transport: %w", err)
	}
	client := github.NewClient(&http.Client{Transport: installationTransport})

	// --- Issue ---
	issue, _, err := client.Issues.Get(ctx, owner, repo, issueNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch issue: %w", err)
	}

	// --- Repo Info ---
	repoInfo, _, err := client.Repositories.Get(ctx, owner, repo)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch repo info: %w", err)
	}

	// --- Languages ---
	langs, _, err := client.Repositories.ListLanguages(ctx, owner, repo)
	if err != nil {
		return nil, fmt.Errorf("failed to list repo languages: %w", err)
	}
	topLang := ""
	maxBytes := 0
	for lang, bytes := range langs {
		if bytes > maxBytes {
			maxBytes = bytes
			topLang = lang
		}
	}

	// --- Issue Labels ---
	var tags []string
	for _, l := range issue.Labels {
		if l.Name != nil {
			tags = append(tags, *l.Name)
		}
	}

	dir := "desc"
	sort := "created"
	// --- Latest Comment ---
	comments, _, err := client.Issues.ListComments(ctx, owner, repo, issueNumber, &github.IssueListCommentsOptions{
		ListOptions: github.ListOptions{Page: 1, PerPage: 1}, // latest comment only
		Sort:        &sort,
		Direction:   &dir,
	})
	var latestCommentBody, latestCommentAuthor, latestCommentAvatar string
	var latestCommentTime time.Time
	if err == nil && len(comments) > 0 {
		c := comments[0]
		latestCommentBody = c.GetBody()
		if c.User != nil {
			latestCommentAuthor = c.User.GetLogin()
			latestCommentAvatar = c.User.GetAvatarURL()
		}
		latestCommentTime = c.GetCreatedAt().Time
	}

	details := &DetailedIssue{
		IssueNumber: issue.GetNumber(),
		IssueID:     issue.GetID(),
		IssueTitle:  issue.GetTitle(),
		IssueBody:   issue.GetBody(),
		IssueState:  issue.GetState(),

		Owner:        owner,
		Repo:         repo,
		RepoFullName: fmt.Sprintf("%s/%s", owner, repo),

		TopLanguage: topLang,
		Tags:        tags,

		CreatedAt:      issue.GetCreatedAt().Time,
		AuthorUsername: issue.User.GetLogin(),
		AuthorAvatar:   issue.User.GetAvatarURL(),

		MaintainerUsername: repoInfo.Owner.GetLogin(),
		MaintainerAvatar:   repoInfo.Owner.GetAvatarURL(),

		LatestCommentAuthor: latestCommentAuthor,
		LatestCommentAvatar: latestCommentAvatar,
		LatestCommentBody:   latestCommentBody,
		LatestCommentTime:   latestCommentTime,

		CommentsCount: issue.GetComments(),
		StarsCount:    repoInfo.GetStargazersCount(),
		ForksCount:    repoInfo.GetForksCount(),
	}

	return details, nil
}

func VerifyPayPalWebhookSignature(r *http.Request, body []byte) bool {
	verifyURL := "https://api-m.sandbox.paypal.com/v1/notifications/verify-webhook-signature"
	if os.Getenv("PAYPAL_ENV") == "live" {
		verifyURL = "https://api-m.paypal.com/v1/notifications/verify-webhook-signature"
	}

	client := &http.Client{}
	reqBody := map[string]interface{}{
		"auth_algo":         r.Header.Get("PAYPAL-AUTH-ALGO"),
		"cert_url":          r.Header.Get("PAYPAL-CERT-URL"),
		"transmission_id":   r.Header.Get("PAYPAL-TRANSMISSION-ID"),
		"transmission_sig":  r.Header.Get("PAYPAL-TRANSMISSION-SIG"),
		"transmission_time": r.Header.Get("PAYPAL-TRANSMISSION-TIME"),
		"webhook_id":        os.Getenv("PAYPAL_WEBHOOK_ID"), // get from dashboard
		"webhook_event":     json.RawMessage(body),
	}

	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", verifyURL, bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(os.Getenv("PAYPAL_CLIENT_ID"), os.Getenv("PAYPAL_SECRET"))

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error verifying signature:", err)
		return false
	}
	defer resp.Body.Close()

	var result struct {
		VerificationStatus string `json:"verification_status"`
	}
	json.NewDecoder(resp.Body).Decode(&result)

	return result.VerificationStatus == "SUCCESS"
}

type AccessTokenResponse struct {
	Scope       string `json:"scope"`
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	AppID       string `json:"app_id"`
	ExpiresIn   int    `json:"expires_in"`
	Nonce       string `json:"nonce"`
}

// type OrderDetails struct {
// 	ID    string `json:"id"`
// 	Payer struct {
// 		Name struct {
// 			GivenName string `json:"given_name"`
// 			Surname   string `json:"surname"`
// 		} `json:"name"`
// 		EmailAddress string `json:"email_address"`
// 		PayerID      string `json:"payer_id"`
// 	} `json:"payer"`
// 	PurchaseUnits []struct {
// 		Amount struct {
// 			Value        string `json:"value"`
// 			CurrencyCode string `json:"currency_code"`
// 		} `json:"amount"`
// 		CustomID string `json:"custom_id"`
// 	} `json:"purchase_units"`
// }

// ⚙️ Cache token in memory
var cachedToken string
var tokenExpiry time.Time

// GetPayPalAccessToken retrieves (and caches) a PayPal access token
func GetPayPalAccessToken() (string, error) {
	// return cached token if still valid
	if cachedToken != "" && time.Now().Before(tokenExpiry) {
		return cachedToken, nil
	}

	clientID := os.Getenv("PAYPAL_CLIENT_ID")
	secret := os.Getenv("PAYPAL_SECRET")

	if clientID == "" || secret == "" {
		return "", fmt.Errorf("missing PAYPAL_CLIENT_ID or PAYPAL_SECRET env vars")
	}

	reqBody := url.Values{}
	reqBody.Set("grant_type", "client_credentials")

	req, err := http.NewRequest("POST", "https://api-m.sandbox.paypal.com/v1/oauth2/token", io.NopCloser(strings.NewReader(reqBody.Encode())))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(clientID, secret)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("failed to get PayPal token: %s", string(body))
	}

	var token AccessTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		return "", err
	}

	cachedToken = token.AccessToken
	tokenExpiry = time.Now().Add(time.Duration(token.ExpiresIn-60) * time.Second) // 1 min buffer

	return cachedToken, nil
}

// GetOrderDetails fetches payer + order info using a valid access token
func GetOrderDetails(orderID string) (*OrderDetails, error) {
	accessToken, err := GetPayPalAccessToken()
	if err != nil {
		return nil, fmt.Errorf("failed to get token: %w", err)
	}
	fmt.Println("auth token is ", accessToken, "order id is ", orderID)

	req, err := http.NewRequest("GET",
		fmt.Sprintf("https://api-m.sandbox.paypal.com/v2/checkout/orders/%s", orderID), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("PayPal API returned %d: %s", res.StatusCode, string(body))
	}

	var order OrderDetails
	if err := json.NewDecoder(res.Body).Decode(&order); err != nil {
		return nil, err
	}

	return &order, nil
}

func HandleOrder(order *OrderDetails, captureID string, payeeEmail string, rawBody []byte) {
	payerEmail := order.Payer.EmailAddress
	userID, _ := strconv.Atoi(order.PurchaseUnits[0].CustomID)
	amount := order.PurchaseUnits[0].Amount.Value
	currency := order.PurchaseUnits[0].Amount.CurrencyCode

	log.Printf(`
💰 PayPal Order:
  Order ID: %s
  Capture ID: %s
  CustomID (user): %d
  Amount: %s %s
  Payer Email: %s
  Payee Email: %s
`,
		order.ID, captureID, userID, amount, currency, payerEmail, payeeEmail,
	)

	// err := api.HandlePayPalFunding(context.Background(), amount, currency, captureID, payerEmail, payeeEmail, userID, rawBody)
	// if err != nil {
	// 	log.Printf("❌ DB insert failed: %v", err)
	// } else {
	// 	log.Println("✅ Recorded successfully")
	// }
}

func SendTransactionalEmail(data LoopsRequest) error {
	// Marshal the struct into a JSON byte array
	jsonBody, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("could not marshal JSON: %w", err)
	}

	// Create a new HTTP request
	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("could not create request: %w", err)
	}

	// Set required headers, including the Authorization Bearer token
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+LOOPS_API_KEY)
	fmt.Println("request is ", req)

	// Execute the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	// Read the response body for logging/debugging
	body, _ := io.ReadAll(resp.Body)

	// Check for a successful response status code (Loops returns 200 on success)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API request failed with status code %d. Response body: %s", resp.StatusCode, body)
	}

	// Log the success response body for verification
	log.Printf("API Response Body (Status: 200 OK): %s\n", body)

	return nil
}
