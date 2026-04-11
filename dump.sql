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
-- Data for Name: bounties; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.bounties (id, installation_id, github_issue_id, github_issue_number, repo_name, title, bounty_amount, status, claimed_by, claimed_at, paid_at, created_by, created_at, language, difficulty, tags, hot, description, contributors, repo_url) FROM stdin;
25	2	3625761390	55	reimagined-waffle	fk man	11.00	closed	\N	\N	\N	22	2025-11-14 19:35:04.626957	\N	beginner	\N	f		\N	https://github.com/darshan117/reimagined-waffle/issues/55
26	2	3625794859	57	reimagined-waffle	asdfasd	23.00	closed	\N	\N	\N	22	2025-11-14 19:42:21.566033	\N	intermediate	\N	f		\N	https://github.com/darshan117/reimagined-waffle/issues/57
27	2	3625827883	59	reimagined-waffle	peter	22.00	closed	\N	\N	\N	22	2025-11-14 19:50:58.866532	\N	advanced	\N	f		\N	https://github.com/darshan117/reimagined-waffle/issues/59
28	2	3628076674	61	reimagined-waffle	git issue	32.00	open	\N	\N	\N	22	2025-11-15 10:53:26.075545	\N	intermediate	\N	f		\N	https://github.com/darshan117/reimagined-waffle/issues/61
14	2	3553447113	16	reimagined-waffle	Lalalalala	42.00	open	\N	\N	\N	22	2025-11-08 22:08:24.358363	\N	beginner	\N	f		\N	https://github.com/darshan117/reimagined-waffle/issues/16
18	2	3568805464	23	reimagined-waffle	github checking workings or not 	4.00	open	\N	\N	\N	22	2025-11-14 16:41:39.520639	\N	beginner	\N	f		\N	https://github.com/darshan117/reimagined-waffle/issues/23
20	2	3625337105	41	reimagined-waffle	OG	35.00	closed	\N	\N	\N	22	2025-11-14 17:39:21.514358	\N	intermediate	\N	f		\N	https://github.com/darshan117/reimagined-waffle/issues/41
21	2	3625410731	43	reimagined-waffle	wadiyah	25.00	closed	\N	\N	\N	22	2025-11-14 18:01:46.919355	\N	beginner	\N	f	a	\N	https://github.com/darshan117/reimagined-waffle/issues/43
22	2	3625572311	47	reimagined-waffle	lulla	65.00	closed	\N	\N	\N	22	2025-11-14 18:44:57.242275	\N	intermediate	\N	f		\N	https://github.com/darshan117/reimagined-waffle/issues/47
23	2	3625590886	49	reimagined-waffle	nigh	12.00	closed	\N	\N	\N	22	2025-11-14 19:23:42.128594	\N	intermediate	\N	f		\N	https://github.com/darshan117/reimagined-waffle/issues/49
24	2	3625744976	53	reimagined-waffle	final try	32.00	closed	\N	\N	\N	22	2025-11-14 19:31:07.131343	\N	beginner	\N	f		\N	https://github.com/darshan117/reimagined-waffle/issues/53
\.


--
-- Data for Name: contributions; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.contributions (id, contributor_id, contribution_type, description, reference_url, amount, status, approved_by, paid_at, created_at) FROM stdin;
\.


--
-- Data for Name: escrows; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.escrows (id, escrow_account, maintainer_id, contributor_id, bounty_id, contribution_id, amount, currency, funded_txn_hash, released_txn_hash, refunded_txn_hash, status, created_at, updated_at) FROM stdin;
\.


--
-- Data for Name: installations; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.installations (id, github_installation_id, github_org_name, maintainer_id, installed_at, is_active) FROM stdin;
3	92703146	DanielCarter412	205507593	2025-11-02 16:14:08.830013	t
2	94675423	darshan117	68278195	2025-11-01 22:16:45.572041	t
\.


--
-- Data for Name: payment_methods; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.payment_methods (id, name, description) FROM stdin;
\.


--
-- Data for Name: paypal_transactions; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.paypal_transactions (id, paypal_payment_id, payer_email, payee_email, amount, currency, fee, status, raw_response, created_at) FROM stdin;
2	82934758PY1458914	sb-r6rrx47486277@personal.example.com	sb-szw8m38563466@business.example.com	30.00	USD	\N	COMPLETED	{"id": "WH-17F608472C2839246-5FP10093B8373800C", "links": [{"rel": "self", "href": "https://api.sandbox.paypal.com/v1/notifications/webhooks-events/WH-17F608472C2839246-5FP10093B8373800C", "method": "GET"}, {"rel": "resend", "href": "https://api.sandbox.paypal.com/v1/notifications/webhooks-events/WH-17F608472C2839246-5FP10093B8373800C/resend", "method": "POST"}], "summary": "Payment completed for $ 30.0 USD", "resource": {"id": "82934758PY1458914", "links": [{"rel": "self", "href": "https://api.sandbox.paypal.com/v2/payments/captures/82934758PY1458914", "method": "GET"}, {"rel": "refund", "href": "https://api.sandbox.paypal.com/v2/payments/captures/82934758PY1458914/refund", "method": "POST"}, {"rel": "up", "href": "https://api.sandbox.paypal.com/v2/checkout/orders/68M95168M58562048", "method": "GET"}], "payee": {"merchant_id": "9G8V8LWZZF2D8", "email_address": "sb-szw8m38563466@business.example.com"}, "amount": {"value": "30.00", "currency_code": "USD"}, "status": "COMPLETED", "custom_id": "68278195", "create_time": "2025-11-09T16:38:45Z", "update_time": "2025-11-09T16:38:45Z", "final_capture": true, "seller_protection": {"status": "ELIGIBLE", "dispute_categories": ["ITEM_NOT_RECEIVED", "UNAUTHORIZED_TRANSACTION"]}, "supplementary_data": {"related_ids": {"order_id": "68M95168M58562048"}}, "seller_receivable_breakdown": {"net_amount": {"value": "28.27", "currency_code": "USD"}, "paypal_fee": {"value": "1.73", "currency_code": "USD"}, "gross_amount": {"value": "30.00", "currency_code": "USD"}}}, "event_type": "PAYMENT.CAPTURE.COMPLETED", "create_time": "2025-11-09T16:38:50.298Z", "event_version": "1.0", "resource_type": "capture", "resource_version": "2.0"}	2025-11-09 22:09:11.340008
3	86W52120KH487031J	sb-r6rrx47486277@personal.example.com	sb-szw8m38563466@business.example.com	65.00	USD	\N	COMPLETED	{"id": "WH-6R869760K4245270H-6PG85672K3411172M", "links": [{"rel": "self", "href": "https://api.sandbox.paypal.com/v1/notifications/webhooks-events/WH-6R869760K4245270H-6PG85672K3411172M", "method": "GET"}, {"rel": "resend", "href": "https://api.sandbox.paypal.com/v1/notifications/webhooks-events/WH-6R869760K4245270H-6PG85672K3411172M/resend", "method": "POST"}], "summary": "Payment completed for $ 65.0 USD", "resource": {"id": "86W52120KH487031J", "links": [{"rel": "self", "href": "https://api.sandbox.paypal.com/v2/payments/captures/86W52120KH487031J", "method": "GET"}, {"rel": "refund", "href": "https://api.sandbox.paypal.com/v2/payments/captures/86W52120KH487031J/refund", "method": "POST"}, {"rel": "up", "href": "https://api.sandbox.paypal.com/v2/checkout/orders/3BA91973DY682021Y", "method": "GET"}], "payee": {"merchant_id": "9G8V8LWZZF2D8", "email_address": "sb-szw8m38563466@business.example.com"}, "amount": {"value": "65.00", "currency_code": "USD"}, "status": "COMPLETED", "custom_id": "68278195", "create_time": "2025-11-09T17:09:01Z", "update_time": "2025-11-09T17:09:01Z", "final_capture": true, "seller_protection": {"status": "ELIGIBLE", "dispute_categories": ["ITEM_NOT_RECEIVED", "UNAUTHORIZED_TRANSACTION"]}, "supplementary_data": {"related_ids": {"order_id": "3BA91973DY682021Y"}}, "seller_receivable_breakdown": {"net_amount": {"value": "61.65", "currency_code": "USD"}, "paypal_fee": {"value": "3.35", "currency_code": "USD"}, "gross_amount": {"value": "65.00", "currency_code": "USD"}}}, "event_type": "PAYMENT.CAPTURE.COMPLETED", "create_time": "2025-11-09T17:09:05.763Z", "event_version": "1.0", "resource_type": "capture", "resource_version": "2.0"}	2025-11-09 22:39:19.771452
\.


--
-- Data for Name: pull_requests; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.pull_requests (id, github_pr_id, github_pr_number, installation_id, contributor_id, repo_name, title, complexity_score, estimated_payout, actual_payout, status, merged_at, paid_at, created_at) FROM stdin;
\.


--
-- Data for Name: transactions; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.transactions (id, wallet_id, type, amount, contributor_id, pr_id, bounty_id, contribution_id, status, notes, created_at, payment_method, external_txn_id, escrow_id, paypal_txn_id, payer_id, payee_id, fee_amount, currency, released_at, refunded_at) FROM stdin;
1	1	fund	65.00	\N	\N	\N	\N	completed	Memo: F-159905764	2025-11-08 19:07:37.452145	stellar	db21c37bcfdd30fdcd45135d7618f4a34d29fe3a0c4c52e06d735d0488f2e4d3	\N	\N	3	\N	0.00	XLM	\N	\N
2	2	fund	57.00	\N	\N	\N	\N	completed	Memo: F-68278195	2025-11-08 19:33:12.957261	stellar	8f4d31bddccb66dd0b8d5e94ef93ed775aed7687d296f5abb5caaf80e1949880	\N	\N	22	\N	0.00	XLM	\N	\N
3	3	fund	89.00	\N	\N	\N	\N	completed	Memo: F-68278195	2025-11-08 21:18:42.044167	stellar	2ecde0ca1b46bc941f1590e3ce4ebb3a3d9dda6ddda186687295615c9d84bbbe	\N	\N	22	\N	0.00	XLM	\N	\N
5	17	fund	30.00	\N	\N	\N	\N	completed	\N	2025-11-09 22:09:11.347381	paypal	82934758PY1458914	\N	2	22	\N	0.00	USD	\N	\N
6	17	fund	65.00	\N	\N	\N	\N	completed	\N	2025-11-09 22:39:19.808979	paypal	86W52120KH487031J	\N	3	22	\N	0.00	USD	\N	\N
7	18	fund	300.69	\N	\N	\N	\N	completed	Memo: F-68278195	2025-11-11 20:54:50.891121	stellar	41cd05f5c9274a97c5c7b0cbde3f6711315198356b110488addba4a3ccb5e9cc	\N	\N	22	\N	0.00	XLM	\N	\N
8	19	fund	159.10	\N	\N	\N	\N	completed	Memo: F-68278195	2025-11-11 22:04:00.138413	stellar	48c3db273819b81cb2317942893337f226e47a60d92d8ff18978cbab1960354a	\N	\N	22	\N	0.00	XLM	\N	\N
9	20	fund	124.60	\N	\N	\N	\N	completed	Memo: F-68278195	2025-11-11 22:07:59.140323	stellar	86ede2ca646e7d07aa487c67881b7971fb96b4cc77a6bc27edc8325d7ef78ec3	\N	\N	22	\N	0.00	XLM	\N	\N
10	21	fund	307.94	\N	\N	\N	\N	completed	Memo: F-68278195	2025-11-11 22:11:40.696436	stellar	8922a7e192728eb79b17710d3ee8987a68fc3be3018aa3af183d257bd90ea6eb	\N	\N	22	\N	0.00	XLM	\N	\N
11	22	fund	117.35	\N	\N	\N	\N	completed	Memo: F-68278195	2025-11-11 22:23:58.961656	stellar	2d0e04b97b5081d160b22003fa9c28bb215ee360b8b5bdf0307df8a484b3c32d	\N	\N	22	\N	0.00	XLM	\N	\N
12	23	fund	155.49	\N	\N	\N	\N	completed	Memo: F-68278195	2025-11-11 22:25:38.386002	stellar	40eb02529d4499db2928c79765c16c1da4d13b3d92030fdde646ad093fb8d5c3	\N	\N	22	\N	0.00	XLM	\N	\N
13	24	fund	173.91	\N	\N	\N	\N	completed	Memo: F-68278195	2025-11-14 17:57:44.856922	stellar	f370db07aa8d6d212b059bd36cf8c984c99c03c55ff4960ac1184fdab315021e	\N	\N	22	\N	0.00	XLM	\N	\N
14	17	fund	301.89	\N	\N	\N	\N	completed	Memo: F-68278195	2025-11-14 18:18:22.412101	stellar	112eb6f8d25cb529b9386821cf6ee29c90dc1f56f2f313fd2c92fd01e0429027	\N	\N	22	\N	0.00	XLM	\N	\N
\.


--
-- Data for Name: users; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.users (id, github_id, github_username, github_email, role, created_at) FROM stdin;
1	12345678	octocat	octocat@example.com	contributor	2025-10-25 20:47:31.65542
3	159905764	CoderNikkcoder	nikxtiwari@gmail.com	contributor	2025-10-26 11:45:53.410345
17	205507593	DanielCarter412	10000resumes@gmail.com	maintainer	2025-11-01 15:48:26.970878
22	68278195	Darshan Gaikwad	darshangaikwad117@gmail.com	maintainer	2025-11-01 16:14:49.601051
\.


--
-- Data for Name: wallets; Type: TABLE DATA; Schema: public; Owner: postgres
--

COPY public.wallets (id, installation_id, balance, total_deposited, total_paid_out, updated_at, stellar_balance, paypal_balance, stellar_deposited, paypal_deposited, stellar_paid_out, paypal_paid_out) FROM stdin;
1	\N	0.00	0.00	0.00	2025-11-08 19:07:37.442608	130.00	0.00	130.00	0.00	0.00	0.00
2	\N	0.00	0.00	0.00	2025-11-08 19:33:12.946458	114.00	0.00	114.00	0.00	0.00	0.00
3	\N	0.00	0.00	0.00	2025-11-08 21:18:42.031848	178.00	0.00	178.00	0.00	0.00	0.00
18	\N	0.00	0.00	0.00	2025-11-11 20:54:50.882338	601.38	0.00	601.38	0.00	0.00	0.00
19	\N	0.00	0.00	0.00	2025-11-11 22:04:00.129583	318.20	0.00	318.20	0.00	0.00	0.00
20	\N	0.00	0.00	0.00	2025-11-11 22:07:59.137845	249.20	0.00	249.20	0.00	0.00	0.00
21	\N	0.00	0.00	0.00	2025-11-11 22:11:40.694031	615.88	0.00	615.88	0.00	0.00	0.00
22	\N	0.00	0.00	0.00	2025-11-11 22:23:58.952924	234.70	0.00	234.70	0.00	0.00	0.00
23	\N	0.00	0.00	0.00	2025-11-11 22:25:38.383295	310.98	0.00	310.98	0.00	0.00	0.00
24	\N	0.00	0.00	0.00	2025-11-14 17:57:44.833746	347.82	0.00	347.82	0.00	0.00	0.00
17	2	0.00	0.00	0.00	2025-11-14 18:18:22.409065	301.89	125.00	301.89	125.00	0.00	0.00
\.


--
-- Name: bounties_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.bounties_id_seq', 28, true);


--
-- Name: contributions_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.contributions_id_seq', 1, false);


--
-- Name: escrows_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.escrows_id_seq', 1, false);


--
-- Name: installations_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.installations_id_seq', 4, true);


--
-- Name: payment_methods_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.payment_methods_id_seq', 1, false);


--
-- Name: paypal_transactions_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.paypal_transactions_id_seq', 3, true);


--
-- Name: pull_requests_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.pull_requests_id_seq', 1, false);


--
-- Name: transactions_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.transactions_id_seq', 14, true);


--
-- Name: users_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.users_id_seq', 24, true);


--
-- Name: wallets_id_seq; Type: SEQUENCE SET; Schema: public; Owner: postgres
--

SELECT pg_catalog.setval('public.wallets_id_seq', 24, true);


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

