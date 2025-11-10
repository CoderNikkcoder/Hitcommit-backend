-- ============================================
-- SIMPLE DATABASE SCHEMA FOR GITBOUNTY PLATFORM
-- No triggers, no views - just tables
-- ============================================

-- 1. Users (maintainers & contributors)
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    github_id BIGINT UNIQUE NOT NULL,
    github_username VARCHAR(255) NOT NULL,
    github_email VARCHAR(255),
    role VARCHAR(50) DEFAULT 'contributor',
    created_at TIMESTAMP DEFAULT NOW()
);

-- 2. GitHub App Installations
CREATE TABLE installations (
    id SERIAL PRIMARY KEY,
    github_installation_id BIGINT UNIQUE NOT NULL,
    github_org_name VARCHAR(255) NOT NULL,
    maintainer_id INTEGER REFERENCES users(id),
    installed_at TIMESTAMP DEFAULT NOW(),
    is_active BOOLEAN DEFAULT TRUE
);

-- 3. Wallets
CREATE TABLE wallets (
    id SERIAL PRIMARY KEY,
    installation_id INTEGER UNIQUE REFERENCES installations(id),
    balance DECIMAL(10,2) DEFAULT 0.00,
    total_deposited DECIMAL(10,2) DEFAULT 0.00,
    total_paid_out DECIMAL(10,2) DEFAULT 0.00,
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 4. Pull Requests
CREATE TABLE pull_requests (
    id SERIAL PRIMARY KEY,
    github_pr_id BIGINT UNIQUE NOT NULL,
    github_pr_number INTEGER NOT NULL,
    installation_id INTEGER REFERENCES installations(id),
    contributor_id INTEGER REFERENCES users(id),
    repo_name VARCHAR(255) NOT NULL,
    title TEXT,
    complexity_score INTEGER DEFAULT 0,
    estimated_payout DECIMAL(10,2) DEFAULT 0.00,
    actual_payout DECIMAL(10,2) NULL,
    status VARCHAR(50) DEFAULT 'open',
    merged_at TIMESTAMP NULL,
    paid_at TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- 5. Bounties (for issues)
CREATE TABLE bounties (
    id SERIAL PRIMARY KEY,
    installation_id INTEGER REFERENCES installations(id),
    github_issue_id BIGINT UNIQUE,
    github_issue_number INTEGER,
    repo_name VARCHAR(255) NOT NULL,
    title TEXT,
    bounty_amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(50) DEFAULT 'open',
    claimed_by INTEGER REFERENCES users(id) NULL,
    claimed_at TIMESTAMP NULL,
    paid_at TIMESTAMP NULL,
    created_by INTEGER REFERENCES users(id),
    created_at TIMESTAMP DEFAULT NOW()
);

-- 6. Contributions (other work)
CREATE TABLE contributions (
    id SERIAL PRIMARY KEY,
    installation_id INTEGER REFERENCES installations(id),
    contributor_id INTEGER REFERENCES users(id),
    contribution_type VARCHAR(100) NOT NULL,
    description TEXT NOT NULL,
    reference_url TEXT,
    amount DECIMAL(10,2) NOT NULL,
    status VARCHAR(50) DEFAULT 'pending',
    approved_by INTEGER REFERENCES users(id) NULL,
    paid_at TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- 7. Transactions
CREATE TABLE transactions (
    id SERIAL PRIMARY KEY,
    wallet_id INTEGER REFERENCES wallets(id),
    type VARCHAR(50) NOT NULL,
    amount DECIMAL(10,2) NOT NULL,
    contributor_id INTEGER REFERENCES users(id) NULL,
    pr_id INTEGER REFERENCES pull_requests(id) NULL,
    bounty_id INTEGER REFERENCES bounties(id) NULL,
    contribution_id INTEGER REFERENCES contributions(id) NULL,
    status VARCHAR(50) DEFAULT 'completed',
    notes TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Basic Indexes
CREATE INDEX idx_users_github_id ON users(github_id);
CREATE INDEX idx_installations_github_id ON installations(github_installation_id);
CREATE INDEX idx_wallets_installation ON wallets(installation_id);
CREATE INDEX idx_prs_github_id ON pull_requests(github_pr_id);
CREATE INDEX idx_prs_status ON pull_requests(status);
CREATE INDEX idx_bounties_status ON bounties(status);
CREATE INDEX idx_contributions_status ON contributions(status);
CREATE INDEX idx_transactions_wallet ON transactions(wallet_id);
