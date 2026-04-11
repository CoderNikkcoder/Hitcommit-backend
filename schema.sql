--
-- PostgreSQL database dump
--

-- Dumped from database version 16.9 (Ubuntu 16.9-0ubuntu0.24.04.1)
-- Dumped by pg_dump version 16.9 (Ubuntu 16.9-0ubuntu0.24.04.1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: bounties; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.bounties (
    id integer NOT NULL,
    installation_id integer,
    github_issue_id bigint,
    github_issue_number integer,
    repo_name character varying(255) NOT NULL,
    title text,
    bounty_amount numeric(10,2) NOT NULL,
    status character varying(50) DEFAULT 'open'::character varying,
    claimed_by integer,
    claimed_at timestamp without time zone,
    paid_at timestamp without time zone,
    created_by integer,
    created_at timestamp without time zone DEFAULT now(),
    language character varying(100),
    difficulty character varying(50),
    tags text[],
    hot boolean DEFAULT false,
    description text,
    contributors integer,
    repo_url text NOT NULL,
    CONSTRAINT bounties_repo_url_check CHECK ((repo_url ~* '^https?://'::text))
);


ALTER TABLE public.bounties OWNER TO postgres;

--
-- Name: bounties_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.bounties_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.bounties_id_seq OWNER TO postgres;

--
-- Name: bounties_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.bounties_id_seq OWNED BY public.bounties.id;


--
-- Name: contributions; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.contributions (
    id integer NOT NULL,
    contributor_id integer,
    contribution_type character varying(100) NOT NULL,
    description text NOT NULL,
    reference_url text,
    amount numeric(10,2) NOT NULL,
    status character varying(50) DEFAULT 'pending'::character varying,
    approved_by integer,
    paid_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE public.contributions OWNER TO postgres;

--
-- Name: contributions_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.contributions_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.contributions_id_seq OWNER TO postgres;

--
-- Name: contributions_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.contributions_id_seq OWNED BY public.contributions.id;


--
-- Name: escrows; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.escrows (
    id integer NOT NULL,
    escrow_account character varying(100) NOT NULL,
    maintainer_id integer,
    contributor_id integer,
    bounty_id integer,
    contribution_id integer,
    amount numeric(10,2) NOT NULL,
    currency character varying(10) DEFAULT 'XLM'::character varying,
    funded_txn_hash character varying(255),
    released_txn_hash character varying(255),
    refunded_txn_hash character varying(255),
    status character varying(50) DEFAULT 'initialized'::character varying,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now()
);


ALTER TABLE public.escrows OWNER TO postgres;

--
-- Name: escrows_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.escrows_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.escrows_id_seq OWNER TO postgres;

--
-- Name: escrows_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.escrows_id_seq OWNED BY public.escrows.id;


--
-- Name: installations; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.installations (
    id integer NOT NULL,
    github_installation_id bigint NOT NULL,
    github_org_name character varying(255) NOT NULL,
    maintainer_id bigint,
    installed_at timestamp without time zone DEFAULT now(),
    is_active boolean DEFAULT true
);


ALTER TABLE public.installations OWNER TO postgres;

--
-- Name: installations_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.installations_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.installations_id_seq OWNER TO postgres;

--
-- Name: installations_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.installations_id_seq OWNED BY public.installations.id;


--
-- Name: payment_methods; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.payment_methods (
    id integer NOT NULL,
    name character varying(50) NOT NULL,
    description text
);


ALTER TABLE public.payment_methods OWNER TO postgres;

--
-- Name: payment_methods_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.payment_methods_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.payment_methods_id_seq OWNER TO postgres;

--
-- Name: payment_methods_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.payment_methods_id_seq OWNED BY public.payment_methods.id;


--
-- Name: paypal_transactions; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.paypal_transactions (
    id integer NOT NULL,
    paypal_payment_id character varying(255) NOT NULL,
    payer_email character varying(255),
    payee_email character varying(255),
    amount numeric(10,2) NOT NULL,
    currency character varying(10) DEFAULT 'USD'::character varying,
    fee numeric(10,2),
    status character varying(50),
    raw_response jsonb,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE public.paypal_transactions OWNER TO postgres;

--
-- Name: paypal_transactions_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.paypal_transactions_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.paypal_transactions_id_seq OWNER TO postgres;

--
-- Name: paypal_transactions_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.paypal_transactions_id_seq OWNED BY public.paypal_transactions.id;


--
-- Name: pull_requests; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pull_requests (
    id integer NOT NULL,
    github_pr_id bigint NOT NULL,
    github_pr_number integer NOT NULL,
    installation_id integer,
    contributor_id integer,
    repo_name character varying(255) NOT NULL,
    title text,
    complexity_score integer DEFAULT 0,
    estimated_payout numeric(10,2) DEFAULT 0.00,
    actual_payout numeric(10,2),
    status character varying(50) DEFAULT 'open'::character varying,
    merged_at timestamp without time zone,
    paid_at timestamp without time zone,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE public.pull_requests OWNER TO postgres;

--
-- Name: pull_requests_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.pull_requests_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.pull_requests_id_seq OWNER TO postgres;

--
-- Name: pull_requests_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.pull_requests_id_seq OWNED BY public.pull_requests.id;


--
-- Name: transactions; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.transactions (
    id integer NOT NULL,
    wallet_id integer,
    type character varying(50) NOT NULL,
    amount numeric(10,2) NOT NULL,
    contributor_id integer,
    pr_id integer,
    bounty_id integer,
    contribution_id integer,
    status character varying(50) DEFAULT 'completed'::character varying,
    notes text,
    created_at timestamp without time zone DEFAULT now(),
    payment_method character varying(20) DEFAULT 'stellar'::character varying,
    external_txn_id character varying(255),
    escrow_id integer,
    paypal_txn_id integer,
    payer_id integer,
    payee_id integer,
    fee_amount numeric(10,2) DEFAULT 0.00,
    currency character varying(10) DEFAULT 'XLM'::character varying,
    released_at timestamp without time zone,
    refunded_at timestamp without time zone,
    CONSTRAINT transactions_payment_method_check CHECK (((payment_method)::text = ANY ((ARRAY['stellar'::character varying, 'paypal'::character varying])::text[])))
);


ALTER TABLE public.transactions OWNER TO postgres;

--
-- Name: transactions_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.transactions_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.transactions_id_seq OWNER TO postgres;

--
-- Name: transactions_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.transactions_id_seq OWNED BY public.transactions.id;


--
-- Name: users; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.users (
    id integer NOT NULL,
    github_id bigint NOT NULL,
    github_username character varying(255) NOT NULL,
    github_email character varying(255),
    role character varying(50),
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE public.users OWNER TO postgres;

--
-- Name: users_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.users_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.users_id_seq OWNER TO postgres;

--
-- Name: users_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.users_id_seq OWNED BY public.users.id;


--
-- Name: wallets; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.wallets (
    id integer NOT NULL,
    installation_id integer,
    balance numeric(10,2) DEFAULT 0.00,
    total_deposited numeric(10,2) DEFAULT 0.00,
    total_paid_out numeric(10,2) DEFAULT 0.00,
    updated_at timestamp without time zone DEFAULT now(),
    stellar_balance numeric(10,2) DEFAULT 0.00,
    paypal_balance numeric(10,2) DEFAULT 0.00,
    stellar_deposited numeric(10,2) DEFAULT 0.00,
    paypal_deposited numeric(10,2) DEFAULT 0.00,
    stellar_paid_out numeric(10,2) DEFAULT 0.00,
    paypal_paid_out numeric(10,2) DEFAULT 0.00
);


ALTER TABLE public.wallets OWNER TO postgres;

--
-- Name: wallets_id_seq; Type: SEQUENCE; Schema: public; Owner: postgres
--

CREATE SEQUENCE public.wallets_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.wallets_id_seq OWNER TO postgres;

--
-- Name: wallets_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: postgres
--

ALTER SEQUENCE public.wallets_id_seq OWNED BY public.wallets.id;


--
-- Name: bounties id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.bounties ALTER COLUMN id SET DEFAULT nextval('public.bounties_id_seq'::regclass);


--
-- Name: contributions id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.contributions ALTER COLUMN id SET DEFAULT nextval('public.contributions_id_seq'::regclass);


--
-- Name: escrows id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.escrows ALTER COLUMN id SET DEFAULT nextval('public.escrows_id_seq'::regclass);


--
-- Name: installations id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.installations ALTER COLUMN id SET DEFAULT nextval('public.installations_id_seq'::regclass);


--
-- Name: payment_methods id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.payment_methods ALTER COLUMN id SET DEFAULT nextval('public.payment_methods_id_seq'::regclass);


--
-- Name: paypal_transactions id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.paypal_transactions ALTER COLUMN id SET DEFAULT nextval('public.paypal_transactions_id_seq'::regclass);


--
-- Name: pull_requests id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pull_requests ALTER COLUMN id SET DEFAULT nextval('public.pull_requests_id_seq'::regclass);


--
-- Name: transactions id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.transactions ALTER COLUMN id SET DEFAULT nextval('public.transactions_id_seq'::regclass);


--
-- Name: users id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.users ALTER COLUMN id SET DEFAULT nextval('public.users_id_seq'::regclass);


--
-- Name: wallets id; Type: DEFAULT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wallets ALTER COLUMN id SET DEFAULT nextval('public.wallets_id_seq'::regclass);


--
-- Name: bounties bounties_github_issue_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.bounties
    ADD CONSTRAINT bounties_github_issue_id_key UNIQUE (github_issue_id);


--
-- Name: bounties bounties_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.bounties
    ADD CONSTRAINT bounties_pkey PRIMARY KEY (id);


--
-- Name: contributions contributions_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.contributions
    ADD CONSTRAINT contributions_pkey PRIMARY KEY (id);


--
-- Name: escrows escrows_escrow_account_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.escrows
    ADD CONSTRAINT escrows_escrow_account_key UNIQUE (escrow_account);


--
-- Name: escrows escrows_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.escrows
    ADD CONSTRAINT escrows_pkey PRIMARY KEY (id);


--
-- Name: installations installations_github_installation_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.installations
    ADD CONSTRAINT installations_github_installation_id_key UNIQUE (github_installation_id);


--
-- Name: installations installations_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.installations
    ADD CONSTRAINT installations_pkey PRIMARY KEY (id);


--
-- Name: payment_methods payment_methods_name_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.payment_methods
    ADD CONSTRAINT payment_methods_name_key UNIQUE (name);


--
-- Name: payment_methods payment_methods_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.payment_methods
    ADD CONSTRAINT payment_methods_pkey PRIMARY KEY (id);


--
-- Name: paypal_transactions paypal_transactions_paypal_payment_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.paypal_transactions
    ADD CONSTRAINT paypal_transactions_paypal_payment_id_key UNIQUE (paypal_payment_id);


--
-- Name: paypal_transactions paypal_transactions_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.paypal_transactions
    ADD CONSTRAINT paypal_transactions_pkey PRIMARY KEY (id);


--
-- Name: pull_requests pull_requests_github_pr_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pull_requests
    ADD CONSTRAINT pull_requests_github_pr_id_key UNIQUE (github_pr_id);


--
-- Name: pull_requests pull_requests_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pull_requests
    ADD CONSTRAINT pull_requests_pkey PRIMARY KEY (id);


--
-- Name: transactions transactions_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_pkey PRIMARY KEY (id);


--
-- Name: users users_github_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_github_id_key UNIQUE (github_id);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: wallets wallets_installation_id_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wallets
    ADD CONSTRAINT wallets_installation_id_key UNIQUE (installation_id);


--
-- Name: wallets wallets_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wallets
    ADD CONSTRAINT wallets_pkey PRIMARY KEY (id);


--
-- Name: idx_bounties_status; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_bounties_status ON public.bounties USING btree (status);


--
-- Name: idx_contributions_status; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_contributions_status ON public.contributions USING btree (status);


--
-- Name: idx_installations_github_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_installations_github_id ON public.installations USING btree (github_installation_id);


--
-- Name: idx_prs_github_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_prs_github_id ON public.pull_requests USING btree (github_pr_id);


--
-- Name: idx_prs_status; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_prs_status ON public.pull_requests USING btree (status);


--
-- Name: idx_transactions_wallet; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_transactions_wallet ON public.transactions USING btree (wallet_id);


--
-- Name: idx_users_github_id; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_users_github_id ON public.users USING btree (github_id);


--
-- Name: idx_wallets_installation; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_wallets_installation ON public.wallets USING btree (installation_id);


--
-- Name: bounties bounties_claimed_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.bounties
    ADD CONSTRAINT bounties_claimed_by_fkey FOREIGN KEY (claimed_by) REFERENCES public.users(id);


--
-- Name: bounties bounties_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.bounties
    ADD CONSTRAINT bounties_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id);


--
-- Name: bounties bounties_installation_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.bounties
    ADD CONSTRAINT bounties_installation_id_fkey FOREIGN KEY (installation_id) REFERENCES public.installations(id);


--
-- Name: contributions contributions_approved_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.contributions
    ADD CONSTRAINT contributions_approved_by_fkey FOREIGN KEY (approved_by) REFERENCES public.users(id);


--
-- Name: contributions contributions_contributor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.contributions
    ADD CONSTRAINT contributions_contributor_id_fkey FOREIGN KEY (contributor_id) REFERENCES public.users(id);


--
-- Name: escrows escrows_bounty_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.escrows
    ADD CONSTRAINT escrows_bounty_id_fkey FOREIGN KEY (bounty_id) REFERENCES public.bounties(id);


--
-- Name: escrows escrows_contribution_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.escrows
    ADD CONSTRAINT escrows_contribution_id_fkey FOREIGN KEY (contribution_id) REFERENCES public.contributions(id);


--
-- Name: escrows escrows_contributor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.escrows
    ADD CONSTRAINT escrows_contributor_id_fkey FOREIGN KEY (contributor_id) REFERENCES public.users(id);


--
-- Name: escrows escrows_maintainer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.escrows
    ADD CONSTRAINT escrows_maintainer_id_fkey FOREIGN KEY (maintainer_id) REFERENCES public.users(id);


--
-- Name: installations installations_maintainer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.installations
    ADD CONSTRAINT installations_maintainer_id_fkey FOREIGN KEY (maintainer_id) REFERENCES public.users(github_id);


--
-- Name: pull_requests pull_requests_contributor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pull_requests
    ADD CONSTRAINT pull_requests_contributor_id_fkey FOREIGN KEY (contributor_id) REFERENCES public.users(id);


--
-- Name: pull_requests pull_requests_installation_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pull_requests
    ADD CONSTRAINT pull_requests_installation_id_fkey FOREIGN KEY (installation_id) REFERENCES public.installations(id);


--
-- Name: transactions transactions_bounty_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_bounty_id_fkey FOREIGN KEY (bounty_id) REFERENCES public.bounties(id);


--
-- Name: transactions transactions_contribution_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_contribution_id_fkey FOREIGN KEY (contribution_id) REFERENCES public.contributions(id);


--
-- Name: transactions transactions_contributor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_contributor_id_fkey FOREIGN KEY (contributor_id) REFERENCES public.users(id);


--
-- Name: transactions transactions_escrow_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_escrow_id_fkey FOREIGN KEY (escrow_id) REFERENCES public.escrows(id);


--
-- Name: transactions transactions_payee_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_payee_id_fkey FOREIGN KEY (payee_id) REFERENCES public.users(id);


--
-- Name: transactions transactions_payer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_payer_id_fkey FOREIGN KEY (payer_id) REFERENCES public.users(id);


--
-- Name: transactions transactions_paypal_txn_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_paypal_txn_id_fkey FOREIGN KEY (paypal_txn_id) REFERENCES public.paypal_transactions(id);


--
-- Name: transactions transactions_pr_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_pr_id_fkey FOREIGN KEY (pr_id) REFERENCES public.pull_requests(id);


--
-- Name: transactions transactions_wallet_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.transactions
    ADD CONSTRAINT transactions_wallet_id_fkey FOREIGN KEY (wallet_id) REFERENCES public.wallets(id);


--
-- Name: wallets wallets_installation_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.wallets
    ADD CONSTRAINT wallets_installation_id_fkey FOREIGN KEY (installation_id) REFERENCES public.installations(id);


--
-- Name: SCHEMA public; Type: ACL; Schema: -; Owner: pg_database_owner
--

GRANT USAGE ON SCHEMA public TO stellar;


--
-- Name: TABLE bounties; Type: ACL; Schema: public; Owner: postgres
--

GRANT ALL ON TABLE public.bounties TO stellar;


--
-- Name: SEQUENCE bounties_id_seq; Type: ACL; Schema: public; Owner: postgres
--

GRANT ALL ON SEQUENCE public.bounties_id_seq TO stellar;


--
-- Name: TABLE contributions; Type: ACL; Schema: public; Owner: postgres
--

GRANT ALL ON TABLE public.contributions TO stellar;


--
-- Name: SEQUENCE contributions_id_seq; Type: ACL; Schema: public; Owner: postgres
--

GRANT ALL ON SEQUENCE public.contributions_id_seq TO stellar;


--
-- Name: TABLE escrows; Type: ACL; Schema: public; Owner: postgres
--

GRANT SELECT ON TABLE public.escrows TO stellar;


--
-- Name: SEQUENCE escrows_id_seq; Type: ACL; Schema: public; Owner: postgres
--

GRANT SELECT,USAGE ON SEQUENCE public.escrows_id_seq TO stellar;


--
-- Name: TABLE installations; Type: ACL; Schema: public; Owner: postgres
--

GRANT ALL ON TABLE public.installations TO stellar;


--
-- Name: SEQUENCE installations_id_seq; Type: ACL; Schema: public; Owner: postgres
--

GRANT ALL ON SEQUENCE public.installations_id_seq TO stellar;


--
-- Name: TABLE payment_methods; Type: ACL; Schema: public; Owner: postgres
--

GRANT SELECT ON TABLE public.payment_methods TO stellar;


--
-- Name: SEQUENCE payment_methods_id_seq; Type: ACL; Schema: public; Owner: postgres
--

GRANT SELECT,USAGE ON SEQUENCE public.payment_methods_id_seq TO stellar;


--
-- Name: TABLE paypal_transactions; Type: ACL; Schema: public; Owner: postgres
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.paypal_transactions TO stellar;


--
-- Name: SEQUENCE paypal_transactions_id_seq; Type: ACL; Schema: public; Owner: postgres
--

GRANT SELECT,USAGE ON SEQUENCE public.paypal_transactions_id_seq TO stellar;


--
-- Name: TABLE pull_requests; Type: ACL; Schema: public; Owner: postgres
--

GRANT ALL ON TABLE public.pull_requests TO stellar;


--
-- Name: SEQUENCE pull_requests_id_seq; Type: ACL; Schema: public; Owner: postgres
--

GRANT ALL ON SEQUENCE public.pull_requests_id_seq TO stellar;


--
-- Name: TABLE transactions; Type: ACL; Schema: public; Owner: postgres
--

GRANT ALL ON TABLE public.transactions TO stellar;


--
-- Name: SEQUENCE transactions_id_seq; Type: ACL; Schema: public; Owner: postgres
--

GRANT ALL ON SEQUENCE public.transactions_id_seq TO stellar;


--
-- Name: TABLE users; Type: ACL; Schema: public; Owner: postgres
--

GRANT ALL ON TABLE public.users TO stellar;


--
-- Name: SEQUENCE users_id_seq; Type: ACL; Schema: public; Owner: postgres
--

GRANT ALL ON SEQUENCE public.users_id_seq TO stellar;


--
-- Name: TABLE wallets; Type: ACL; Schema: public; Owner: postgres
--

GRANT ALL ON TABLE public.wallets TO stellar;


--
-- Name: SEQUENCE wallets_id_seq; Type: ACL; Schema: public; Owner: postgres
--

GRANT ALL ON SEQUENCE public.wallets_id_seq TO stellar;


--
-- Name: DEFAULT PRIVILEGES FOR TABLES; Type: DEFAULT ACL; Schema: public; Owner: postgres
--

ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA public GRANT SELECT ON TABLES TO stellar;


--
-- PostgreSQL database dump complete
--

