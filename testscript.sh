{
  "info": {
    "name": "GitBounty API",
    "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
  },
  "item": [
    {
      "name": "Pull Requests",
      "item": [
        {
          "name": "Get Installation PRs",
          "request": {
            "method": "GET",
            "header": [],
            "url": {
              "raw": "http://localhost:8080/api/installations/1/pull-requests",
              "protocol": "http",
              "host": ["localhost"],
              "port": "8080",
              "path": ["api", "installations", "1", "pull-requests"]
            }
          }
        },
        {
          "name": "Get Installation PRs (with status)",
          "request": {
            "method": "GET",
            "header": [],
            "url": {
              "raw": "http://localhost:8080/api/installations/1/pull-requests?status=open",
              "protocol": "http",
              "host": ["localhost"],
              "port": "8080",
              "path": ["api", "installations", "1", "pull-requests"],
              "query": [
                {
                  "key": "status",
                  "value": "open"
                }
              ]
            }
          }
        },
        {
          "name": "Get PR by ID",
          "request": {
            "method": "GET",
            "header": [],
            "url": {
              "raw": "http://localhost:8080/api/pull-requests/1",
              "protocol": "http",
              "host": ["localhost"],
              "port": "8080",
              "path": ["api", "pull-requests", "1"]
            }
          }
        },
        {
          "name": "Get Contributor PRs",
          "request": {
            "method": "GET",
            "header": [],
            "url": {
              "raw": "http://localhost:8080/api/contributors/1/pull-requests?status=merged",
              "protocol": "http",
              "host": ["localhost"],
              "port": "8080",
              "path": ["api", "contributors", "1", "pull-requests"],
              "query": [
                {
                  "key": "status",
                  "value": "merged"
                }
              ]
            }
          }
        }
      ]
    },
    {
      "name": "Bounties",
      "item": [
        {
          "name": "Create Bounty",
          "request": {
            "method": "POST",
            "header": [
              {
                "key": "Content-Type",
                "value": "application/json"
              }
            ],
            "body": {
              "mode": "raw",
              "raw": "{\n  \"installation_id\": 1,\n  \"github_issue_id\": 456,\n  \"repo_name\": \"myorg/myrepo\",\n  \"bounty_amount\": 25.00,\n  \"issue_number\": 42,\n  \"title\": \"Fix authentication bug\"\n}"
            },
            "url": {
              "raw": "http://localhost:8080/api/bounties/issue",
              "protocol": "http",
              "host": ["localhost"],
              "port": "8080",
              "path": ["api", "bounties", "issue"]
            }
          }
        },
        {
          "name": "Get Bounty by ID",
          "request": {
            "method": "GET",
            "header": [],
            "url": {
              "raw": "http://localhost:8080/api/bounties/1",
              "protocol": "http",
              "host": ["localhost"],
              "port": "8080",
              "path": ["api", "bounties", "1"]
            }
          }
        },
        {
          "name": "List Installation Bounties",
          "request": {
            "method": "GET",
            "header": [],
            "url": {
              "raw": "http://localhost:8080/api/installations/1/bounties",
              "protocol": "http",
              "host": ["localhost"],
              "port": "8080",
              "path": ["api", "installations", "1", "bounties"]
            }
          }
        },
        {
          "name": "List Installation Bounties (with status)",
          "request": {
            "method": "GET",
            "header": [],
            "url": {
              "raw": "http://localhost:8080/api/installations/1/bounties?status=open",
              "protocol": "http",
              "host": ["localhost"],
              "port": "8080",
              "path": ["api", "installations", "1", "bounties"],
              "query": [
                {
                  "key": "status",
                  "value": "open"
                }
              ]
            }
          }
        },
        {
          "name": "Claim Bounty",
          "request": {
            "method": "POST",
            "header": [
              {
                "key": "Content-Type",
                "value": "application/json"
              }
            ],
            "body": {
              "mode": "raw",
              "raw": "{\n  \"contributor_id\": 789\n}"
            },
            "url": {
              "raw": "http://localhost:8080/api/bounties/1/claim",
              "protocol": "http",
              "host": ["localhost"],
              "port": "8080",
              "path": ["api", "bounties", "1", "claim"]
            }
          }
        },
        {
          "name": "Update Bounty Amount",
          "request": {
            "method": "PATCH",
            "header": [
              {
                "key": "Content-Type",
                "value": "application/json"
              }
            ],
            "body": {
              "mode": "raw",
              "raw": "{\n  \"bounty_amount\": 30.00\n}"
            },
            "url": {
              "raw": "http://localhost:8080/api/bounties/1",
              "protocol": "http",
              "host": ["localhost"],
              "port": "8080",
              "path": ["api", "bounties", "1"]
            }
          }
        }
      ]
    }
  ]
}
