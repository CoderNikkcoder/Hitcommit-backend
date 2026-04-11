package main

import (
	"context"
	"crypto/rsa"
	"database/sql"
	"encoding/json"
	"fmt"
	"gapp/api"
	"gapp/db"
	stellar "gapp/stellar_stuff"
	"gapp/utils"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/go-github/v66/github"
	"github.com/joho/godotenv"
	"github.com/stellar/go/keypair"
	"golang.org/x/oauth2"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	fmt.Println(os.Getenv("ESCROW_SECRET"))
	kp, err := keypair.Parse(os.Getenv("ESCROW_SECRET"))
	if err != nil {
		log.Fatal("Failed to parse escrow secret key:", err)
	}
	stellar.EscrowPublicKey = kp.Address()
	fmt.Printf("✅ Escrow Account Public Key: %s\n", stellar.EscrowPublicKey)

}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Allow requests from your frontend
		// w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3001")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		// w.Header().Set("Access-Control-Allow-Credentials", "true") // if using cookies/sessions

		// Handle preflight requests
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Call the next handler
		next.ServeHTTP(w, r)
	})
}

func main() {
	// Load .env

	err := db.InitDB()
	if err != nil {
		log.Fatalf("Error while connecting to database", err)

	}
	// url := "http://10.43.1.237:8000/invoke?to=GAYCS3QNKIN5MQ42YY24ZFYQFWLMFFWCCCK5RLIJLHCWK5WPLLX5C2IP&amount=5000000000"
	// go api.SetupRoutes()
	utils.SetEnvs()
	mux := api.SetupRoutes()

	go stellar.WatchForDeposit(context.Background())

	// mux.HandleFunc("/api/paypal/webhook", func(w http.ResponseWriter, r *http.Request) {
	// 	body, _ := io.ReadAll(r.Body)

	// 	var event utils.PayPalWebhookEvent
	// 	if err := json.Unmarshal(body, &event); err != nil {
	// 		http.Error(w, "invalid JSON", http.StatusBadRequest)
	// 		return
	// 	}

	// 	if !utils.VerifyPayPalWebhookSignature(r, body) {
	// 		http.Error(w, "signature verification failed", http.StatusUnauthorized)
	// 		return
	// 	}

	// 	fmt.Println("✅ Verified PayPal webhook:", event.EventType)

	// 	fmt.Println("body is ", string(body))
	// 	// Handle event types
	// 	switch event.EventType {
	// 	case "CHECKOUT.ORDER.APPROVED":
	// 		fmt.Println("Order approved:", event.ID)

	// 		log.Println("✅ Payment Capture Completed")
	// 		var capture struct {
	// 			ID     string `json:"id"`
	// 			Amount struct {
	// 				Value        string `json:"value"`
	// 				CurrencyCode string `json:"currency_code"`
	// 			} `json:"amount"`
	// 			CustomID          string `json:"custom_id"`
	// 			SupplementaryData struct {
	// 				RelatedIDs struct {
	// 					OrderID string `json:"order_id"`
	// 				} `json:"related_ids"`
	// 			} `json:"supplementary_data"`
	// 			Payee struct {
	// 				EmailAddress string `json:"email_address"`
	// 			} `json:"payee"`
	// 		}
	// 		_ = json.Unmarshal(event.Resource, &capture)

	// 		orderID := capture.SupplementaryData.RelatedIDs.OrderID
	// 		orderDetails, err := utils.GetOrderDetails(orderID)
	// 		if err != nil {
	// 			log.Printf("⚠️ Could not fetch order details for %s: %v", orderID, err)
	// 			return
	// 		}
	// 		fmt.Println(orderDetails)

	// 	// utils.HandleOrder(orderDetails, capture.ID, capture.Payee.EmailAddress, body)

	// 	// // Parse details
	// 	// var payment struct {
	// 	// 	ID     string `json:"id"`
	// 	// 	Amount struct {
	// 	// 		Value    string `json:"value"`
	// 	// 		Currency string `json:"currency_code"`
	// 	// 	} `json:"amount"`
	// 	// 	Payer struct {
	// 	// 		EmailAddress string `json:"email_address"`
	// 	// 	} `json:"payer"`
	// 	// 	Payee struct {
	// 	// 		EmailAddress string `json:"email_address"`
	// 	// 	} `json:"payee"`
	// 	// }
	// 	// _ = json.Unmarshal(event.Resource, &payment)
	// 	// Extract info (depends on your PayPal webhook type)

	// 	// store in DB (pseudo)
	// 	// fmt.Printf("💰 Payment: %s %s from %s\n", payment.Amount.Value, payment.Amount.Currency, payment.Payer.EmailAddress)
	// 	// db.InsertTransaction(payment.ID, payment.Payer.Email, payment.Amount.Value)
	// 	default:
	// 		return
	// 	}

	// 	w.WriteHeader(http.StatusOK)
	// })
	mux.HandleFunc("/api/paypal/webhook", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)

		var event utils.PayPalWebhookEvent
		if err := json.Unmarshal(body, &event); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		// ✅ Verify PayPal signature
		if !utils.VerifyPayPalWebhookSignature(r, body) {
			http.Error(w, "signature verification failed", http.StatusUnauthorized)
			return
		}

		fmt.Println("✅ Verified PayPal webhook:", event.EventType)
		fmt.Println("body is ", string(body))

		switch event.EventType {

		// 🟢 CASE 1 — CHECKOUT.ORDER.APPROVED (buyer approved + captured)
		case "CHECKOUT.ORDER.APPROVED":
			var order utils.PayPalOrderDetails
			if err := json.Unmarshal(event.Resource, &order); err != nil {
				log.Println("❌ Failed to parse order:", err)
				http.Error(w, "bad resource", http.StatusBadRequest)
				return
			}

			payerEmail := order.Payer.EmailAddress
			payeeEmail := order.PurchaseUnits[0].Payee.EmailAddress
			userIDStr := order.PurchaseUnits[0].CustomID
			userID, _ := strconv.Atoi(userIDStr)
			amount := order.PurchaseUnits[0].Amount.Value
			currency := order.PurchaseUnits[0].Amount.CurrencyCode

			captureID := ""
			if len(order.PurchaseUnits) > 0 &&
				len(order.PurchaseUnits[0].Payments.Captures) > 0 {
				captureID = order.PurchaseUnits[0].Payments.Captures[0].ID
				log.Printf("✅ Found capture ID: %s", captureID)
			} else {
				log.Println("⚠️ No capture yet — waiting for PAYMENT.CAPTURE.COMPLETED webhook")
			}

			// Record approved order if needed
			log.Printf(`
💰 Order Approved:
  Order ID: %s
  CustomID (user): %d
  Amount: %s %s
  Payer: %s
  Payee: %s
`, order.ID, userID, amount, currency, payerEmail, payeeEmail)

			if captureID != "" {
				// Optional immediate funding record
				// err := api.HandlePayPalFunding(
				// 	r.Context(), amount, currency, captureID,
				// 	payerEmail, payeeEmail, userID, body,
				// )
				// if err != nil {
				// 	log.Printf("❌ DB insert failed: %v", err)
				// }
			}

		// 🟢 CASE 2 — PAYMENT.CAPTURE.COMPLETED (funds officially captured)
		case "PAYMENT.CAPTURE.COMPLETED":
			fmt.Println("✅ Capture completed:", event.ID)

			var capture struct {
				ID       string `json:"id"`
				CustomID string `json:"custom_id"`
				Amount   struct {
					Value        string `json:"value"`
					CurrencyCode string `json:"currency_code"`
				} `json:"amount"`
				SupplementaryData struct {
					RelatedIDs struct {
						OrderID string `json:"order_id"`
					} `json:"related_ids"`
				} `json:"supplementary_data"`
				Payee struct {
					EmailAddress string `json:"email_address"`
				} `json:"payee"`
			}

			if err := json.Unmarshal(event.Resource, &capture); err != nil {
				log.Println("❌ Failed to parse capture:", err)
				http.Error(w, "bad resource", http.StatusBadRequest)
				return
			}

			orderID := capture.SupplementaryData.RelatedIDs.OrderID
			if orderID == "" {
				log.Println("⚠️ No order_id in capture event")
				break
			}

			// Fetch order info from PayPal API (for payer details)
			orderDetails, err := utils.GetOrderDetails(orderID)
			if err != nil {
				log.Printf("⚠️ Could not fetch order details for %s: %v", orderID, err)
				break
			}

			payerEmail := orderDetails.Payer.EmailAddress
			userIDStr := orderDetails.PurchaseUnits[0].CustomID
			userID, _ := strconv.Atoi(userIDStr)

			log.Printf(`
💰 PayPal Capture Details:
  Capture ID: %s
  Order ID: %s
  CustomID (user): %d
  Amount: %s %s
  Payer Email: %s
  Payee Email: %s
`,
				capture.ID, orderID, userID, capture.Amount.Value, capture.Amount.CurrencyCode, payerEmail, capture.Payee.EmailAddress,
			)

			if err := api.HandlePayPalFunding(
				r.Context(),
				capture.Amount.Value,
				capture.Amount.CurrencyCode,
				capture.ID,
				payerEmail,
				capture.Payee.EmailAddress,
				userID,
				body,
			); err != nil {
				log.Println("❌ DB insert failed:", err)
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}

			log.Println("✅ Recorded PayPal capture in DB")

		default:
			log.Println("Ignoring unsupported event:", event.EventType)
		}

		w.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("/api/webhook", func(w http.ResponseWriter, r *http.Request) {
		payload, err := github.ValidatePayload(r, []byte(utils.WebhookSecret))
		if err != nil {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}

		event, err := github.ParseWebHook(github.WebHookType(r), payload)
		if err != nil {
			http.Error(w, "could not parse webhook", http.StatusBadRequest)
			return
		}

		switch e := event.(type) {
		case *github.CheckRunEvent:
			fmt.Println("✅ github check run triggered")

			if e.GetAction() == "requested_action" {
				go handleCheckRunAction(e, utils.PrivateKey, utils.AppId)
			}

		case *github.PullRequestEvent:
			if e.GetAction() == "opened" {
				go handlePullRequestOpened(e, utils.PrivateKey, utils.AppId)
			} else if e.GetAction() == "closed" && e.GetPullRequest().GetMerged() {
				go handleMergedPR(e, utils.PrivateKey, utils.AppId)

			}
		default:
			fmt.Fprintf(w, "Unhandled event type %s\n", github.WebHookType(r))
			fmt.Println("printing the type of github webhook ", github.WebHookType(r))

		}

		w.WriteHeader(http.StatusOK)
	})

	addr := ":3001"
	port := "3001"
	fmt.Printf("Server is listening for events at: http://localhost%s/api/webhook\n", addr)
	log.Println("===========================================")
	log.Println("GitBounty API Server Starting")
	log.Println("===========================================")
	log.Printf("Server listening on http://localhost:%s", port)
	log.Println("Available routes:")
	log.Println("  POST   /api/users/auth")
	log.Println("  GET    /api/installations/:id/pull-requests")
	log.Println("  GET    /api/installations/:id/bounties")
	log.Println("  GET    /api/pull-requests/:id")
	log.Println("  POST    /api/users/role/update")

	log.Println("  POST   /api/bounties/issue")
	log.Println("  GET    /api/bounties/:id")
	log.Println("  POST   /api/bounties/:id/claim")
	log.Println("  PATCH  /api/bounties/:id")
	log.Println("  POST   /api/webhook")
	log.Println("===========================================")

	handler := enableCORS(mux)
	// Start the server
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}

	log.Fatal(http.ListenAndServe(addr, handler))
}

func handleMergedPR(event *github.PullRequestEvent, privateKey *rsa.PrivateKey, appID string) {
	ctx := context.Background()
	repo := event.GetRepo()
	pr := event.GetPullRequest()
	prAuthorLogin := pr.GetUser().GetLogin()
	prAuthorID := pr.GetUser().GetID()
	log.Println(pr.GetUser().ID, pr.GetUser().GetEmail(), pr.GetUser().GetID())

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iat": time.Now().Add(-time.Minute).Unix(),
		"exp": time.Now().Add(10 * time.Minute).Unix(),
		"iss": appID,
	})
	jwtToken, _ := token.SignedString(privateKey)

	appClient := github.NewTokenClient(ctx, jwtToken)
	installationID := event.GetInstallation().GetID()
	instToken, _, err := appClient.Apps.CreateInstallationToken(ctx, installationID, nil)
	if err != nil {
		log.Printf("Error creating installation token: %v", err)
		return
	}

	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: instToken.GetToken()})
	tc := oauth2.NewClient(ctx, ts)
	gh := github.NewClient(tc)

	repoName := repo.GetName()
	prBody := pr.GetBody()
	prTitle := pr.GetTitle()
	issueNumbers := utils.ExtractIssueNumbers(prTitle + " " + prBody)

	var foundBounty *utils.Bounty

	var maintainer = event.GetSender().GetLogin()
	for _, issueNum := range issueNumbers {
		log.Println(installationID, repoName, issueNum)
		bounty, err := db.CheckBountyForIssue(installationID, repoName, issueNum)
		fmt.Println("bounty is this much", bounty)
		if err != nil {
			log.Printf("Error checking bounty for issue #%d: %v", issueNum, err)
			continue
		}

		if bounty != nil {
			foundBounty = bounty
			log.Printf("Bounty amount is %0.2f", foundBounty.BountyAmount)
			// Close bounty immediately on merge
			if err := api.CloseBounty(foundBounty.ID); err != nil {
				log.Printf("Error closing bounty %d: %v", foundBounty.ID, err)
				return
			}
			log.Println("Bounty Closed", foundBounty.ID)
			if foundBounty.BountyAmount > 50 {
				log.Printf("Bounty amount %.2f > $50 threshold. Skipping payout.", foundBounty.BountyAmount)
				return
			}

			wallet, err := api.GetWalletByInstallation(installationID)
			if err != nil {
				log.Printf("Error fetching wallet: %v", err)
				return
			}
			if wallet == nil || !api.WalletHasBalance(wallet) {
				log.Printf("Installation %d has no balance in Stellar or PayPal. Skipping bounty.", installationID)
				return
			}
			rewardUser, err := api.GetUserByGithubLogin(prAuthorID)
			if err != nil {
				log.Printf("Error finding PR author user: %v", err)
				return
			}
			if rewardUser == nil {
				log.Printf("PR author %s not registered on platform. Cannot reward.", prAuthorLogin)
				return
			}
			log.Println("User was rewarded", rewardUser)

			contributionID, err := api.CreateContribution(&api.Contribution{
				ContributorID:    int(pr.GetID()), // the PR author (platform user)
				ContributionType: "bounty-reward",
				Description:      fmt.Sprintf("Merged PR #%d in %s", pr.GetNumber(), repoName),
				ReferenceURL:     pr.IssueURL,
				Amount:           foundBounty.BountyAmount,
				Status:           "pending", // not paid yet
			})
			log.Printf("Contribution %d recorded for user %d (pending payout)", contributionID, pr.GetID())

			// TODO: upon merge in pull requests table set the pr status tu closed or paid
			break
		}
	}
	if err != nil {
		log.Printf("Error creating contribution: %v", err)
		return
	}

	// --- Get all comments for the PR ---
	comments, _, err := gh.Issues.ListComments(ctx, repo.GetOwner().GetLogin(), repo.GetName(), pr.GetNumber(), nil)
	if err != nil {
		log.Printf("Error fetching comments: %v", err)
		return
	}

	var quality string

	for _, c := range comments {
		if c.GetUser().GetLogin() == maintainer && strings.HasPrefix(strings.ToLower(c.GetBody()), "/pr-quality") {
			fmt.Sscanf(c.GetBody(), "/pr-quality %s", &quality)
			break
		}
	}

	if quality == "" {
		msg := "⚠️ This PR was merged without a quality rating. Please comment `/pr-quality excellent|good|nice|not-useful`."
		comment := &github.IssueComment{Body: &msg}
		gh.Issues.CreateComment(ctx, repo.GetOwner().GetLogin(), repo.GetName(), pr.GetNumber(), comment)
		log.Printf("No /pr-quality rating found for merged PR #%d", pr.GetNumber())
		return
	}

	scoreMap := map[string]int{
		"excellent":  5,
		"good":       4,
		"nice":       3,
		"not-useful": 1,
	}
	score, ok := scoreMap[strings.ToLower(quality)]
	if !ok {
		score = 0
	}

	reply := fmt.Sprintf("⭐ Maintainer rated this PR as **%s** (%d/5).", quality, score)
	comment := &github.IssueComment{Body: &reply}
	_, _, _ = gh.Issues.CreateComment(ctx, repo.GetOwner().GetLogin(), repo.GetName(), pr.GetNumber(), comment)
	log.Printf("PR #%d rated as %s (%d/5)", pr.GetNumber(), quality, score)
}

func handlePullRequestOpened(event *github.PullRequestEvent, privateKey *rsa.PrivateKey, appID string) {
	ctx := context.Background()
	repo := event.GetRepo()
	pr := event.GetPullRequest()
	log.Println("Got PUll request")
	// Create JWT for GitHub App authentication
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iat": time.Now().Add(-time.Minute).Unix(), // issued 1 min ago
		"exp": time.Now().Add(10 * time.Minute).Unix(),
		"iss": appID,
	})
	jwtToken, err := token.SignedString(privateKey)
	if err != nil {
		log.Printf("Error signing JWT: %v", err)
		return
	}

	// Exchange JWT for installation token
	appClient := github.NewTokenClient(ctx, jwtToken)

	// appClient := github.NewClient(client)

	installationID := event.GetInstallation().GetID()
	instToken, _, err := appClient.Apps.CreateInstallationToken(ctx, installationID, nil)
	if err != nil {
		log.Printf("Error creating installation token: %v", err)
		return
	}

	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: instToken.GetToken()})
	tc := oauth2.NewClient(ctx, ts)
	gh := github.NewClient(tc)

	repoName := repo.GetFullName()
	prBody := pr.GetBody()
	prTitle := pr.GetTitle()
	issueNumbers := utils.ExtractIssueNumbers(prTitle + " " + prBody)

	var bountyMessage string
	var foundBounty *utils.Bounty

	for _, issueNum := range issueNumbers {
		bounty, err := db.CheckBountyForIssue(installationID, repoName, issueNum)
		if err != nil {
			log.Printf("Error checking bounty for issue #%d: %v", issueNum, err)
			continue
		}

		if bounty != nil {
			foundBounty = bounty
			bountyMessage = fmt.Sprintf("\n\n🎯 **Bounty Alert!** This PR addresses issue #%d which has a bounty of **$%.2f**!",
				bounty.IssueNumber, bounty.BountyAmount)
			break
		}
	}

	message := "Thanks for opening a new PR! Please follow our contributing guidelines to make your PR easier to review."
	if bountyMessage != "" {
		message += bountyMessage
	}
	log.Println("PR REGISTERED")
	newPR := api.PullRequest{
		GithubPRID:     pr.GetID(),
		GithubPRNumber: pr.GetNumber(),
		InstallationID: sql.NullInt64{Int64: int64(installationID), Valid: true},
		ContributorID:  sql.NullInt64{Valid: false}, // fill if you have contributor mapping
		RepoName:       repo.GetFullName(),
		Title:          pr.GetTitle(),
	}

	if err := api.InsertPullRequest(ctx, newPR); err != nil {
		log.Printf("Error inserting PR into DB: %v", err)
	} else {
		log.Printf("Inserted PR #%d into DB", pr.GetNumber())
	}

	// checkRun, _, err := gh.Checks.CreateCheckRun(ctx, repo.GetOwner().GetLogin(), repo.GetName(), github.CreateCheckRunOptions{
	// 	Name:    "PR Quality Review",
	// 	HeadSHA: pr.GetHead().GetSHA(),
	// 	Status:  github.String("in_progress"),
	// 	Output: &github.CheckRunOutput{
	// 		Title:   github.String("Rate this PR's Quality"),
	// 		Summary: github.String("Click a button below to record your rating."),
	// 	},
	// 	Actions: []*github.CheckRunAction{
	// 		{Label: "⭐ Excellent", Identifier: "rate_excellent", Description: "Excellent PR"},
	// 		{Label: "👍 Good", Identifier: "rate_good", Description: "Good PR"},
	// 		{Label: "🙂 Nice", Identifier: "rate_nice", Description: "Average PR"},
	// 	},
	// })

	// if err != nil {
	// 	log.Printf("Error creating Check Run: %v", err)
	// } else {
	// 	log.Printf("Created PR Quality Review check: %s", checkRun.GetHTMLURL())
	// }

	// message := "Thanks for opening a new PR! Please follow our contributing guidelines to make your PR easier to review."
	comment := &github.IssueComment{Body: &message}

	_, _, err = gh.Issues.CreateComment(ctx, repo.GetOwner().GetLogin(), repo.GetName(), pr.GetNumber(), comment)
	if err != nil {
		log.Printf("Error commenting on PR: %v", err)
	} else {
		log.Printf("Commented on PR #%d successfully!", pr.GetNumber())
		if foundBounty != nil {
			log.Printf("PR #%d is linked to bounty issue #%d ($%.2f)",
				pr.GetNumber(), foundBounty.IssueNumber, foundBounty.BountyAmount)
		}
	}
}

func handleCheckRunAction(event *github.CheckRunEvent, privateKey *rsa.PrivateKey, appID string) {
	ctx := context.Background()
	repo := event.GetRepo()
	action := event.GetRequestedAction().Identifier

	// Auth as GitHub App
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iat": time.Now().Add(-time.Minute).Unix(),
		"exp": time.Now().Add(10 * time.Minute).Unix(),
		"iss": appID,
	})
	jwtToken, _ := token.SignedString(privateKey)

	appClient := github.NewTokenClient(ctx, jwtToken)
	installationID := event.GetInstallation().GetID()
	instToken, _, err := appClient.Apps.CreateInstallationToken(ctx, installationID, nil)
	if err != nil {
		log.Printf("Error creating installation token: %v", err)
		return
	}

	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: instToken.GetToken()})
	tc := oauth2.NewClient(ctx, ts)
	gh := github.NewClient(tc)

	// Map rating to text + score
	ratingMap := map[string]struct {
		Text  string
		Score int
	}{
		"rate_excellent":  {"⭐ Excellent", 5},
		"rate_good":       {"👍 Good", 4},
		"rate_not_useful": {"👎 Needs Work", 2},
	}

	r, ok := ratingMap[action]
	if !ok {
		log.Printf("Unknown action: %s", action)
		return
	}

	// Comment on the PR
	prNumber := event.GetCheckRun().GetCheckSuite().PullRequests[0].GetNumber()
	// prNumber := event.GetCheckRun().GetCheckSuite().GetPullRequests()[0].GetNumber()
	comment := &github.IssueComment{
		Body: github.String(fmt.Sprintf("Maintainer rated this PR as **%s** (%d/5)", r.Text, r.Score)),
	}
	_, _, err = gh.Issues.CreateComment(ctx, repo.GetOwner().GetLogin(), repo.GetName(), prNumber, comment)
	if err != nil {
		log.Printf("Error commenting on PR: %v", err)
	}

	// Update Check Run to completed
	_, _, err = gh.Checks.UpdateCheckRun(ctx, repo.GetOwner().GetLogin(), repo.GetName(),
		event.GetCheckRun().GetID(), github.UpdateCheckRunOptions{
			Status:      github.String("completed"),
			Conclusion:  github.String("success"),
			CompletedAt: &github.Timestamp{Time: time.Now()},
			Output: &github.CheckRunOutput{
				Title:   github.String("Rating submitted"),
				Summary: github.String(fmt.Sprintf("Maintainer rated this PR as **%s**.", r.Text)),
			},
		})
	if err != nil {
		log.Printf("Error updating Check Run: %v", err)
	}

	log.Printf("✅ Maintainer rated PR #%d as %s (%d/5)", prNumber, r.Text, r.Score)
}

func ParseGitHubIssueURL(issueURL string) (owner, repo string, issueNumber int, err error) {
	u, err := url.Parse(issueURL)
	if err != nil {
		return "", "", 0, fmt.Errorf("invalid URL: %w", err)
	}

	parts := strings.Split(u.Path, "/")
	if len(parts) < 5 {
		return "", "", 0, fmt.Errorf("invalid GitHub issue URL")
	}

	owner = parts[1]
	repo = parts[2]
	fmt.Sscanf(parts[4], "%d", &issueNumber)
	return
}

func FetchGitHubIssueDetails(issueURL string, githubToken string) (*github.Issue, []*github.IssueComment, error) {
	owner, repo, number, err := ParseGitHubIssueURL(issueURL)
	if err != nil {
		return nil, nil, err
	}

	ctx := context.Background()
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: githubToken})
	tc := oauth2.NewClient(ctx, ts)
	client := github.NewClient(tc)

	issue, _, err := client.Issues.Get(ctx, owner, repo, number)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to fetch issue: %w", err)
	}

	comments, _, err := client.Issues.ListComments(ctx, owner, repo, number, nil)
	if err != nil {
		return issue, nil, fmt.Errorf("failed to fetch comments: %w", err)
	}

	return issue, comments, nil
}
