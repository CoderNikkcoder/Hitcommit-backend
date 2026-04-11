package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"gapp/db"
	"gapp/utils"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// ============================================
// PULL REQUEST HANDLERS
// ============================================

// HandleGetInstallationPullRequests - GET /api/installations/:installation_id/pull-requests
func HandleGetInstallationPullRequests(w http.ResponseWriter, r *http.Request) {
	// Extract installation_id from URL path
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		respondWithError(w, http.StatusBadRequest, "Invalid URL path")
		return
	}

	installationID, err := strconv.Atoi(parts[2])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid installation ID")
		return
	}

	// Get optional status filter from query params
	status := r.URL.Query().Get("status")

	prs, err := GetPullRequestsByInstallation(installationID, status)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, prs)
}

// HandleGetPullRequestByID - GET /api/pull-requests/:pr_id
func HandleGetPullRequestByID(w http.ResponseWriter, r *http.Request) {
	// Extract pr_id from URL path
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		respondWithError(w, http.StatusBadRequest, "Invalid URL path")
		return
	}

	prID, err := strconv.Atoi(parts[2])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid PR ID")
		return
	}

	pr, err := GetPullRequestByID(prID)
	if err != nil {
		if err.Error() == "pull request not found" {
			respondWithError(w, http.StatusNotFound, err.Error())
			return
		}
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, pr)
}

// // HandleGetContributorPullRequests - GET /api/contributors/:user_id/pull-requests
// func HandleGetContributorPullRequests(w http.ResponseWriter, r *http.Request) {
// 	// Extract user_id from URL path
// 	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
// 	if len(parts) < 3 {
// 		respondWithError(w, http.StatusBadRequest, "Invalid URL path")
// 		return
// 	}

// 	userID, err := strconv.Atoi(parts[2])
// 	if err != nil {
// 		respondWithError(w, http.StatusBadRequest, "Invalid user ID")
// 		return
// 	}

// 	// Get optional status filter from query params
// 	status := r.URL.Query().Get("status")

// 	prs, err := GetPullRequestsByContributor(userID, status)
// 	if err != nil {
// 		respondWithError(w, http.StatusInternalServerError, err.Error())
// 		return
// 	}

// 	respondWithJSON(w, http.StatusOK, prs)
// }

// ============================================
// BOUNTY HANDLERS
// ============================================
//
// HandleCreateOrUpdateUser - POST /api/users/auth
func HandleCreateOrUpdateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var githubUser GitHubUser
	if err := json.NewDecoder(r.Body).Decode(&githubUser); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate required fields
	if githubUser.ID == 0 || githubUser.Login == "" {
		respondWithError(w, http.StatusBadRequest, "GitHub ID and login are required")
		return
	}

	user, err := createOrUpdateUser(githubUser)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, user)
}

// HandleCreateBounty - POST /api/bounties/issue
func HandleCreateBounty(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req CreateBountyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	fmt.Println("--- ", req)
	// Validate required fields
	if req.MaintainerId == 0 || req.IssueUrl == "" || req.BountyAmount <= 0 {
		respondWithError(w, http.StatusBadRequest, "Missing required fields or invalid bounty amount")
		return
	}

	// Get user ID from context (set by auth middleware)
	// For now, we'll use a placeholder - replace with actual auth

	bountyID, err := CreateBounty(req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := CreateBountyResponse{BountyID: bountyID}
	respondWithJSON(w, http.StatusCreated, response)
}

// HandleGetBountyByID - GET /api/bounties/:bounty_id
func HandleGetBountyByID(w http.ResponseWriter, r *http.Request) {
	// Extract bounty_id from URL path
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		respondWithError(w, http.StatusBadRequest, "Invalid URL path")
		return
	}

	bountyID, err := strconv.Atoi(parts[2])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid bounty ID")
		return
	}

	bounty, err := GetBountyByID(bountyID)
	if err != nil {
		if err.Error() == "bounty not found" {
			respondWithError(w, http.StatusNotFound, err.Error())
			return
		}
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, bounty)
}

// HandleGetInstallationBounties - GET /api/installations/:installation_id/bounties
func HandleGetInstallationBounties(w http.ResponseWriter, r *http.Request) {
	// Extract installation_id from URL path
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		respondWithError(w, http.StatusBadRequest, "Invalid URL path")
		return
	}

	installationID, err := strconv.Atoi(parts[2])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid installation ID")
		return
	}

	// Get optional status filter from query params
	status := r.URL.Query().Get("status")

	bounties, err := GetBountiesByInstallation(installationID, status)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, bounties)
}

func HandleGetAllBounties(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	seconds := time.Second * 5
	time.Sleep(seconds)
	bounties, err := GetAllBounties("", "", "")
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, bounties)
}

// HTTP validate Issue Handler
func ValidateIssueHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		IssueURL string `json:"issueUrl"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.IssueURL == "" {
		http.Error(w, "issueUrl is required", http.StatusBadRequest)
		return
	}

	ctx := r.Context()

	// Option 1: Using file path
	// appID := int64(123456)
	// privateKeyPath := "/path/to/private-key.pem"
	// result, err := validateIssueAndAppInstallation(ctx, req.IssueURL, appID, privateKeyPath)

	// Option 2: Using environment variables (recommended)
	result, err := utils.ValidateIssueAndAppInstallation(ctx, req.IssueURL, utils.AppId, utils.PrivateKeyBytes)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func GetIssueDetailsHandler(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		respondWithError(w, http.StatusBadRequest, "Invalid URL path")
		return
	}

	issueId, err := strconv.Atoi(parts[2])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid Issue ID")
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx := context.Background()

	result, err := GetFullIssue(ctx, int64(issueId))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// HandleClaimBounty - POST /api/bounties/:bounty_id/claim
func HandleClaimBounty(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Extract bounty_id from URL path
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		respondWithError(w, http.StatusBadRequest, "Invalid URL path")
		return
	}

	bountyID, err := strconv.Atoi(parts[2])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid bounty ID")
		return
	}

	var req ClaimBountyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.ContributorID == 0 {
		respondWithError(w, http.StatusBadRequest, "Contributor ID is required")
		return
	}

	err = ClaimBounty(bountyID, req.ContributorID)
	if err != nil {
		if err.Error() == "bounty not found or already claimed" {
			respondWithError(w, http.StatusConflict, err.Error())
			return
		}
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Bounty claimed successfully"})
}

// GetUserRoleHandler handles /api/user/role?user_id=123
func GetUserRoleHandler(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		http.Error(w, "missing user_id parameter", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "invalid user_id", http.StatusBadRequest)
		return
	}

	roleInfo, err := GetUserRole(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(roleInfo)
}

// HandleUpdateBountyAmount - PATCH /api/bounties/:bounty_id
func HandleUpdateBountyAmount(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Extract bounty_id from URL path
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		respondWithError(w, http.StatusBadRequest, "Invalid URL path")
		return
	}

	bountyID, err := strconv.Atoi(parts[2])
	fmt.Println("---------------  bountyID ", bountyID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid bounty ID")
		return
	}

	var req UpdateBountyAmountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.BountyAmount <= 0 {
		respondWithError(w, http.StatusBadRequest, "Bounty amount must be greater than 0")
		return
	}

	// TODO: Add authorization check - only maintainers should be able to update bounties

	err = UpdateBountyAmount(bountyID, req.BountyAmount)
	if err != nil {
		if err.Error() == "bounty not found" {
			respondWithError(w, http.StatusNotFound, err.Error())
			return
		}
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Bounty amount updated successfully"})
}

func (h *HandlerContext) CreateInstallationHandler(w http.ResponseWriter, r *http.Request) {
	var req CreateInstallationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	// 🔑 Use the already loaded private key and app ID
	jwtToken, err := utils.GenerateAppJWT(h.AppID, h.PrivateKey)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to create JWT: %v", err), http.StatusInternalServerError)
		return
	}

	// 1️⃣ Fetch the org/user name directly from GitHub API
	orgName, err := fetchOrgName(req.InstallationID, jwtToken)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to fetch org name: %v", err), http.StatusInternalServerError)
		return
	}
	fmt.Println("org name is ", orgName)

	// 2️⃣ Create DB record
	id, err := CreateInstallation(req.InstallationID, orgName, req.MaintainerID)
	if err != nil {
		http.Error(w, fmt.Sprintf("db insert failed: %v", err), http.StatusInternalServerError)
		return
	}

	resp := map[string]interface{}{
		"id":              id,
		"installation_id": req.InstallationID,
		"org_name":        orgName,
		"created_at":      time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// Helper function
func fetchOrgName(installationID int64, jwtToken string) (string, error) {
	url := fmt.Sprintf("https://api.github.com/app/installations/%d", installationID)
	req, _ := http.NewRequestWithContext(context.Background(), "GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+jwtToken)
	req.Header.Set("Accept", "application/vnd.github+json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("GitHub API returned %d", resp.StatusCode)
	}

	var inst InstallationTarget
	if err := json.NewDecoder(resp.Body).Decode(&inst); err != nil {
		return "", err
	}

	return inst.Account.Login, nil
}

// HandleGetUserProfile - GET /api/users/:user_id
func HandleGetUserProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Extract user_id from URL path: /api/users/{user_id}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		respondWithError(w, http.StatusBadRequest, "Invalid URL path")
		return
	}

	userID, err := strconv.Atoi(parts[2])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid user ID")
		return
	}

	// Fetch user profile from DB
	profile, err := GetUserProfile(userID)
	if err != nil {
		if err.Error() == "user not found" {
			respondWithError(w, http.StatusNotFound, err.Error())
			return
		}
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Return profile as JSON
	respondWithJSON(w, http.StatusOK, profile)
}

// ============================================
// HELPER FUNCTIONS
// ============================================

// respondWithError sends an error response
func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

// respondWithJSON sends a JSON response
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"Failed to marshal response"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

// getUserIDFromContext extracts user ID from request context
// This should be set by your authentication middleware
func getUserIDFromContext(r *http.Request) int {
	// TODO: Implement actual context extraction from auth middleware
	// For now, returning 0 as placeholder
	// Example: return r.Context().Value("user_id").(int)
	return 0
}

func HandleUpdateUserRole(w http.ResponseWriter, r *http.Request) {
	// 1. Check HTTP Method
	if r.Method != http.MethodPost {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// 2. Decode Request Body
	var req UpdateRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body format")
		return
	}
	reqid, err := strconv.Atoi(req.ID)
	if err != nil {
		fmt.Println(req.ID)
		respondWithError(w, http.StatusBadRequest, "User ID is not convertable to numbers ")
		return

	}

	// 3. Basic Input Validation
	if reqid == 0 || req.Role == "" {
		respondWithError(w, http.StatusBadRequest, "User ID and Role are required")
		return
	}

	// 4. Update Database
	err = UpdateUserRole(reqid, req.Role)
	if err != nil {
		// Log the underlying database error but return a generic internal error to the client
		log.Printf("Database update error: %v", err)

		// Check for the "user not found" error specifically
		if err.Error() == fmt.Sprintf("user not found with ID: %d", reqid) {
			respondWithError(w, http.StatusNotFound, "User not found")
			return
		}

		respondWithError(w, http.StatusInternalServerError, "Failed to update user role")
		return
	}

	// 5. Respond with Updated Data (including the calculated Onboarded status)
	respondWithJSON(w, http.StatusOK, "Role Updated")
}

func HorizonAccountProxyHandler(w http.ResponseWriter, r *http.Request) {
	// Expected path: /api/horizon/account/{id}
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 5 {
		http.Error(w, "invalid URL format, expected /api/horizon/account/{id}", http.StatusBadRequest)
		return
	}

	accountID := pathParts[4]
	if accountID == "" {
		http.Error(w, "missing account id", http.StatusBadRequest)
		return
	}

	horizonURL := fmt.Sprintf("https://horizon.stellar.org/accounts/%s", accountID)
	resp, err := http.Get(horizonURL)
	if err != nil {
		http.Error(w, "failed to reach Horizon: "+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "failed to read Horizon response: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Forward status code from Horizon
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*") // ✅ fix CORS for frontend
	w.WriteHeader(resp.StatusCode)
	w.Write(body)
}

func CompleteBountyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Expect URL like: /api/bounties/123/complete
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 4 {
		http.Error(w, "invalid URL", http.StatusBadRequest)
		return
	}

	idStr := pathParts[3]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid bounty id", http.StatusBadRequest)
		return
	}

	var bounty Bounty
	query := `
			UPDATE bounties
			SET status = 'completed', paid_at = NOW()
			WHERE id = $1
			RETURNING id, status, TO_CHAR(paid_at, 'YYYY-MM-DD"T"HH24:MI:SSZ');
		`
	err = db.DB.QueryRow(query, id).Scan(&bounty.ID, &bounty.Status, &bounty.PaidAt)
	if err == sql.ErrNoRows {
		http.Error(w, "bounty not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Println("this is bounty/err", bounty, err)

	// w.Header().Set("Content-Type", "application/json")
	// json.NewEncoder(w).Encode(bounty)
	respondWithJSON(w, http.StatusOK, bounty)
}

// ContextKey type for context keys
type ContextKey string

const UserContextKey ContextKey = "github_user"

// AuthMiddleware validates GitHub access token
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Extract token from Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			respondWithError(w, http.StatusUnauthorized, "Missing authorization header")
			return
		}

		// Expected format: "Bearer <token>" or "token <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 {
			respondWithError(w, http.StatusUnauthorized, "Invalid authorization header format")
			return
		}

		token := parts[1]

		// Validate token with GitHub API
		user, err := validateGitHubToken(token)
		if err != nil {
			respondWithError(w, http.StatusUnauthorized, fmt.Sprintf("Invalid token: %v", err))
			return
		}

		// Add user info to request context
		ctx := context.WithValue(r.Context(), UserContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func HandleGetTransactionsByUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Expect /api/transactions/user/{id}
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 5 {
		http.Error(w, "Invalid URL. Expected /api/transactions/user/{id}", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(pathParts[4])
	if err != nil {
		http.Error(w, "Invalid user id", http.StatusBadRequest)
		return
	}

	txns, err := GetTransactionsByUserID(db.DB, userID)
	if err != nil {
		http.Error(w, "Database query failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	// fmt.Println("These are the transactions", txns)

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(txns)
}

func ContributorDashboardHandler(w http.ResponseWriter, r *http.Request) {
	// Allow only GET
	if r.Method != http.MethodGet {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	ghUserVal := r.Context().Value(UserContextKey)
	if ghUserVal == nil {
		respondWithError(w, http.StatusUnauthorized, "Missing GitHub user")
		return
	}

	ghUser, ok := ghUserVal.(*GitHubUser)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "Invalid GitHub user")
		return
	}
	var contributorID int
	err := db.DB.QueryRow(`
    SELECT id FROM users WHERE github_id = $1
`, ghUser.ID).Scan(&contributorID)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusUnauthorized, "User not found in database")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB error: "+err.Error())
		return
	}
	ctx := context.WithValue(r.Context(), "user_id", contributorID)
	r = r.WithContext(ctx)

	// Ensure user_id exists (from auth middleware)
	// userIDVal := r.Context().Value("user_id")
	// if userIDVal == nil {
	// 	respondWithError(w, http.StatusUnauthorized, "Unauthorized: missing user ID")
	// 	return
	// }

	// _, ok := userIDVal.(int)
	// if !ok {
	// 	respondWithError(w, http.StatusUnauthorized, "Unauthorized: invalid user ID format")
	// 	return
	// }

	// 👍 Simply call your existing logic
	GetContributorDashboard(w, r)
}

func DeleteBountyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Expect URL like: /api/bounties/123
	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 3 {
		respondWithError(w, http.StatusBadRequest, "Invalid URL format. Expected /api/bounties/{id}")
		return
	}

	idStr := pathParts[len(pathParts)-1]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid bounty ID")
		return
	}

	result, err := db.DB.Exec(`DELETE FROM bounties WHERE id = $1`, id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if rowsAffected == 0 {
		respondWithError(w, http.StatusNotFound, "Bounty not found")
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{
		"message": fmt.Sprintf("Bounty %d deleted successfully", id),
	})
}

// validateGitHubToken validates the token by calling GitHub's user API
func validateGitHubToken(token string) (*GitHubUser, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest("GET", "https://api.github.com/user", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("token %s", token))
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to validate token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("invalid token, status code: %d", resp.StatusCode)
	}

	var user GitHubUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to decode user: %w", err)
	}

	return &user, nil
}

// GetUserFromContext extracts the GitHub user from request context
func GetUserFromContext(r *http.Request) (*GitHubUser, bool) {
	user, ok := r.Context().Value(UserContextKey).(*GitHubUser)
	return user, ok
}

// ============================================
// ROUTE REGISTRATION
// ============================================

// SetupRoutes registers all API routes using net/http
func SetupRoutes() *http.ServeMux {
	utils.SetEnvs()
	mux := http.NewServeMux()
	// mux.HandleFunc("/api/bounties/all", HandleGetAllBounties)

	// Pull Request routes
	mux.HandleFunc("/api/installations/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimSuffix(r.URL.Path, "/")
		fmt.Println("Printing path", path)
		if strings.Contains(path, "/pull-requests") {
			HandleGetInstallationPullRequests(w, r)
		} else if strings.Contains(path, "/bounties") {
			HandleGetInstallationBounties(w, r)
		} else {
			respondWithError(w, http.StatusNotFound, "Route not found")
		}

		// if strings.Contains(r.URL.Path, "/pull-requests") {
		// 	HandleGetInstallationPullRequests(w, r)
		// } else if strings.Contains(r.URL.Path, "/bounties") {
		// 	HandleGetInstallationBounties(w, r)
		// } else {
		// 	respondWithError(w, http.StatusNotFound, "Route not found")
		// }
	})

	mux.HandleFunc("/api/pull-requests/", HandleGetPullRequestByID)
	// mux.HandleFunc("/api/contributors/", HandleGetContributorPullRequests)
	// mux.HandleFunc("/get-issue-details", GetIssueDetailsHandler)

	// Bounty routes
	mux.HandleFunc("/api/user/auth", HandleCreateOrUpdateUser)
	mux.HandleFunc("/api/user/role", GetUserRoleHandler)

	mux.HandleFunc("/api/users/role/update", AuthMiddleware(HandleUpdateUserRole))
	mux.HandleFunc("/api/bounties/issue", AuthMiddleware(HandleCreateBounty))
	mux.HandleFunc("/api/users/", HandleGetUserProfile)
	mux.HandleFunc("/api/transactions/user/", HandleGetTransactionsByUser)
	mux.HandleFunc("/api/bounties/all", HandleGetAllBounties)

	mux.HandleFunc("/api/bounty/", GetIssueDetailsHandler)
	hctx := HandlerContext{
		AppID:         utils.AppId,
		WebhookSecret: utils.WebhookSecret,
		PrivateKey:    utils.PrivateKey,
	}

	mux.HandleFunc("/api/validate-issue", ValidateIssueHandler)
	mux.HandleFunc("/api/create/installations", hctx.CreateInstallationHandler)
	mux.HandleFunc("/api/contributor/dashboard", AuthMiddleware(ContributorDashboardHandler))

	mux.HandleFunc("/api/horizon/account/", HorizonAccountProxyHandler)
	mux.HandleFunc("/api/dashboard", GetDashboardData)

	mux.HandleFunc("/api/bounties/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/complete") {
			CompleteBountyHandler(w, r)
		}
		if strings.HasSuffix(r.URL.Path, "/claim") {
			HandleClaimBounty(w, r)

		} else if r.Method == http.MethodPatch {

			HandleUpdateBountyAmount(w, r)
		} else if r.Method == http.MethodDelete {
			fmt.Println("delete method called")

			DeleteBountyHandler(w, r)
		} else if r.Method == http.MethodGet {
			HandleGetBountyByID(w, r)
		} else {
			respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	})

	return mux
}
