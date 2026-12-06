--
-- PostgreSQL database dump
--

\restrict enMIEhgzC5gE7aL8TVdoSPrAvT0mpUcCcp4dfwjW9WoHBgbveVxypmhZOscWLXI

-- Dumped from database version 18.7 (Debian 18.7-1.pgdg13+5)
-- Dumped by pg_dump version 18.7 (Debian 18.7-1.pgdg13+5)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: public; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA public;


--
-- Name: SCHEMA public; Type: COMMENT; Schema: -; Owner: -
--

COMMENT ON SCHEMA public IS 'standard public schema';


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: access_log; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.access_log (
    id text NOT NULL,
    domain text,
    website_id text,
    account_id text,
    method text,
    uri text,
    status_code bigint,
    response_size bigint,
    upstream_status_code bigint,
    upstream_content_length bigint,
    proxy_error text DEFAULT ''::text NOT NULL,
    client_ip text,
    region_info jsonb,
    user_agent text,
    referer text,
    request_time bigint,
    response_time bigint,
    created_at bigint
);


--
-- Name: access_policy_group; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.access_policy_group (
    id text NOT NULL,
    name text,
    description text,
    mode text NOT NULL,
    enabled boolean NOT NULL,
    created_at bigint
);


--
-- Name: access_policy_group_binding; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.access_policy_group_binding (
    id text NOT NULL,
    group_id text NOT NULL,
    subject_type text NOT NULL,
    subject_id text DEFAULT ''::text NOT NULL,
    created_at bigint NOT NULL
);


--
-- Name: access_policy_rule; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.access_policy_rule (
    id text NOT NULL,
    group_id text NOT NULL,
    name text,
    ip_group text,
    ip_set_ids jsonb,
    priority bigint NOT NULL,
    enabled boolean NOT NULL,
    action text NOT NULL,
    expiration_at bigint,
    time_period jsonb,
    countries jsonb,
    provinces jsonb,
    cities jsonb,
    created_at bigint
);


--
-- Name: access_request; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.access_request (
    id text NOT NULL,
    request_no text,
    resource_type text,
    resource_id text,
    requester_id text,
    requester_name text,
    approver_id text,
    approver_name text,
    status text,
    request_reason text,
    reason text,
    duration_minutes bigint,
    requested_start_at bigint,
    start_at bigint,
    approved_duration_minutes bigint,
    authorised_id text,
    command_filter_id text,
    strategy_id text,
    created_at bigint,
    approved_at bigint,
    expired_at bigint,
    cancelled_at bigint
);


--
-- Name: access_request_scope; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.access_request_scope (
    department_id text NOT NULL,
    asset_group_ids jsonb,
    website_group_ids jsonb,
    database_asset_ids jsonb
);


--
-- Name: access_setting; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.access_setting (
    id text NOT NULL,
    account_id text,
    name text,
    value text
);


--
-- Name: access_token; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.access_token (
    id text NOT NULL,
    name text,
    token text,
    user_id text,
    user_type text,
    type text,
    source text,
    source_name text,
    created_from text,
    need_check_totp boolean,
    need_bind_totp boolean,
    expires_at bigint,
    created_at bigint
);


--
-- Name: agent_gateway; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.agent_gateway (
    id text NOT NULL,
    name text,
    ip text,
    os text,
    arch text,
    version text,
    sort text DEFAULT 'U'::text,
    created_at bigint,
    updated_at bigint
);


--
-- Name: agent_gateway_token; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.agent_gateway_token (
    id text NOT NULL,
    remark text,
    updated_at bigint
);


--
-- Name: ai_conversations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.ai_conversations (
    schema_version bigint,
    id text NOT NULL,
    user_id text,
    scope_type text,
    scope_target_id text,
    terminal_session_id text,
    agent_provider text,
    agent_model text,
    external_session_id text,
    title text,
    usage jsonb,
    compaction jsonb,
    created_at bigint,
    updated_at bigint
);


--
-- Name: ai_messages; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.ai_messages (
    id text NOT NULL,
    conversation_id text,
    role text,
    content text,
    model_content text,
    reasoning text,
    assistant_calls jsonb,
    tool_execution jsonb,
    tool_call jsonb,
    tool_result jsonb,
    created_at bigint
);


--
-- Name: ai_preferences; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.ai_preferences (
    user_id text NOT NULL,
    display_level text NOT NULL,
    include_command_snippets boolean DEFAULT true NOT NULL
);


--
-- Name: ai_profiles; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.ai_profiles (
    id text NOT NULL,
    name text,
    preset_id text,
    api_type text,
    base_url text,
    api_key text,
    model text,
    models jsonb,
    custom_request_body jsonb,
    reasoning_protocol text,
    thinking_mode text,
    reasoning_effort text,
    thinking_budget bigint,
    context_window bigint,
    max_output_tokens bigint,
    max_retries bigint,
    user_agent text,
    http_proxy text,
    created_at bigint,
    updated_at bigint
);


--
-- Name: approval_notification_setting; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.approval_notification_setting (
    id text NOT NULL,
    enabled boolean,
    access_specified boolean,
    access_approver_ids jsonb,
    work_order_specified boolean,
    work_order_approver_ids jsonb,
    legacy_active boolean
);


--
-- Name: asset; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.asset (
    enabled boolean DEFAULT true NOT NULL,
    id text NOT NULL,
    name text,
    alias text,
    logo text,
    protocol text,
    ip text,
    port bigint,
    account_type text,
    credential_id text,
    username text,
    password text,
    private_key text,
    passphrase text,
    description text,
    status text,
    status_text text,
    connection_mode text DEFAULT 'direct'::text NOT NULL,
    gateway_chain jsonb,
    proxy_id text,
    tags jsonb,
    attrs jsonb,
    created_at bigint,
    updated_at bigint,
    os text,
    group_id text,
    sort text
);


--
-- Name: authorised_asset; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.authorised_asset (
    id text NOT NULL,
    asset_group_id text,
    asset_id text,
    command_filter_id text,
    strategy_id text,
    user_id text,
    department_id text,
    expired_at bigint,
    start_at bigint,
    source_type text,
    source_id text,
    created_at bigint
);


--
-- Name: authorised_database_asset; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.authorised_database_asset (
    id text NOT NULL,
    asset_id text,
    user_id text,
    department_id text,
    expired_at bigint,
    start_at bigint,
    source_type text,
    source_id text,
    created_at bigint
);


--
-- Name: authorised_website; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.authorised_website (
    id text NOT NULL,
    user_id text,
    department_id text,
    website_group_id text,
    website_id text,
    expired_at bigint,
    start_at bigint,
    source_type text,
    source_id text,
    created_at bigint
);


--
-- Name: certificates; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.certificates (
    id text NOT NULL,
    common_name text,
    subject text,
    issuer text,
    not_before bigint,
    not_after bigint,
    type text,
    certificate text,
    private_key text,
    require_client_auth boolean,
    issued_status text,
    issued_error text,
    is_default boolean,
    renew_before bigint,
    updated_at bigint
);


--
-- Name: command_filter; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.command_filter (
    id text NOT NULL,
    name text,
    created_at bigint
);


--
-- Name: command_filter_rule; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.command_filter_rule (
    id text NOT NULL,
    command_filter_id text,
    type text,
    command text,
    priority bigint,
    enabled boolean,
    action text,
    remark text
);


--
-- Name: credential; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.credential (
    id text NOT NULL,
    name text,
    type text,
    username text,
    password text,
    private_key text,
    passphrase text,
    created_at bigint
);


--
-- Name: credential_rotation_log; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.credential_rotation_log (
    id text NOT NULL,
    policy_id text,
    asset_id text,
    asset_name text,
    credential_id text,
    rotate_type text,
    status text,
    message text,
    trigger_type text,
    operator text,
    created_at bigint
);


--
-- Name: credential_rotation_policy; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.credential_rotation_policy (
    id text NOT NULL,
    name text,
    enabled boolean,
    cron text,
    scope_type text NOT NULL,
    scope_ids jsonb,
    rotate_type text DEFAULT 'password'::text NOT NULL,
    pwd_length bigint,
    pwd_symbol boolean,
    keep_old_key boolean,
    created_at bigint,
    updated_at bigint
);


--
-- Name: database_asset; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.database_asset (
    enabled boolean DEFAULT true NOT NULL,
    id text NOT NULL,
    name text,
    type text,
    host text,
    port bigint,
    database text,
    username text,
    password text,
    description text,
    connection_mode text DEFAULT 'direct'::text NOT NULL,
    gateway_chain jsonb,
    proxy_id text,
    tags jsonb,
    attrs jsonb,
    created_at bigint,
    updated_at bigint,
    sort text
);


--
-- Name: database_sql_log; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.database_sql_log (
    work_order_id text,
    requester_id text,
    requester_name text,
    approver_id text,
    approver_name text,
    database_username text,
    session_id text,
    execution_id text,
    batch_id bigint,
    operation_kind text,
    sql_state text,
    outcome_detail text,
    id text NOT NULL,
    asset_id text,
    database text,
    db_type text DEFAULT 'mysql'::text NOT NULL,
    user_id text,
    user_name text,
    client_ip text,
    region_info jsonb,
    sql text,
    duration_ms bigint,
    rows_affected bigint,
    status text,
    error_message text,
    blocked boolean,
    source text,
    created_at bigint
);


--
-- Name: database_work_order; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.database_work_order (
    id text NOT NULL,
    asset_id text,
    database text,
    sql text,
    request_reason text,
    requester_id text,
    requester_name text,
    approver_id text,
    approver_name text,
    database_username text,
    status text,
    reason text,
    rows_affected bigint,
    error_message text,
    created_at bigint,
    approved_at bigint,
    executed_at bigint
);


--
-- Name: departments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.departments (
    id text NOT NULL,
    name text,
    parent_id text,
    sort text DEFAULT ''::text NOT NULL,
    weight bigint,
    created_at bigint
);


--
-- Name: exec_command_log; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.exec_command_log (
    id text NOT NULL,
    user_id text,
    user_account text,
    asset_id text,
    asset_name text,
    client_ip text,
    region_info jsonb,
    protocol text,
    ip text,
    port bigint,
    username text,
    command text,
    result text,
    exit_code bigint,
    risk_level bigint,
    status text,
    started_at bigint,
    finished_at bigint,
    duration_ms bigint,
    created_at bigint
);


--
-- Name: filesystem_log; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.filesystem_log (
    filesystem_id text,
    id text NOT NULL,
    asset_id text,
    session_id text,
    user_id text,
    client_ip text,
    region_info jsonb,
    action text,
    file_name text,
    created_at bigint
);


--
-- Name: gateway_group; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.gateway_group (
    id text NOT NULL,
    name text NOT NULL,
    description text,
    selection_mode text DEFAULT 'priority'::text,
    members jsonb,
    created_at bigint,
    updated_at bigint
);


--
-- Name: ip_set; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.ip_set (
    id text NOT NULL,
    name text NOT NULL,
    description text,
    source_type text DEFAULT 'manual'::text NOT NULL,
    source_url text,
    source_headers jsonb,
    rules text DEFAULT ''::text NOT NULL,
    refresh_minutes bigint DEFAULT 10 NOT NULL,
    last_synced_at bigint,
    last_sync_error text,
    content_hash text,
    enabled boolean DEFAULT true NOT NULL,
    created_at bigint,
    updated_at bigint
);


--
-- Name: job; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.job (
    id text NOT NULL,
    entry_id bigint,
    name text,
    type text,
    spec text,
    asset_id_list jsonb,
    mode text,
    script text,
    enabled boolean,
    created_at bigint,
    last_exec_at bigint
);


--
-- Name: job_log; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.job_log (
    id text NOT NULL,
    job_id text,
    job_type text,
    status text,
    result text,
    created_at bigint
);


--
-- Name: login_locked; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.login_locked (
    id text NOT NULL,
    ip text,
    username text,
    type text,
    locked_at bigint,
    expiration_at bigint
);


--
-- Name: login_log; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.login_log (
    id text NOT NULL,
    username text,
    client_ip text,
    user_agent_raw text,
    user_agent jsonb,
    login_at bigint,
    success boolean,
    reason text,
    region_info jsonb
);


--
-- Name: monitor_alert_state; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.monitor_alert_state (
    key text NOT NULL,
    metric text,
    target text,
    level text,
    status text,
    current_value numeric,
    warning_threshold numeric,
    critical_threshold numeric,
    recover_threshold numeric,
    first_triggered_at bigint,
    last_triggered_at bigint,
    acknowledged_at bigint,
    acknowledged_by text,
    resolved_at bigint,
    last_event_id text,
    metadata jsonb,
    created_at bigint,
    updated_at bigint
);


--
-- Name: network_proxy; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.network_proxy (
    id text NOT NULL,
    name text NOT NULL,
    protocol text NOT NULL,
    host text NOT NULL,
    port bigint NOT NULL,
    username text,
    password text,
    description text,
    created_at bigint,
    updated_at bigint
);


--
-- Name: notification_channel; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.notification_channel (
    id text NOT NULL,
    name text,
    type text,
    enabled boolean,
    config jsonb,
    secret_config jsonb,
    created_at bigint,
    updated_at bigint
);


--
-- Name: notification_delivery; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.notification_delivery (
    skip_reason text DEFAULT ''::text,
    dedup_key text,
    recipient_id text DEFAULT ''::text,
    personal_category text DEFAULT ''::text,
    next_retry_at bigint DEFAULT 0,
    lease_until bigint DEFAULT 0,
    id text NOT NULL,
    event_id text,
    event_type text,
    severity text,
    channel_id text,
    request jsonb,
    result text,
    error text,
    retry_count bigint,
    created_at bigint,
    sent_at bigint
);


--
-- Name: notification_rule; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.notification_rule (
    delivery_target text DEFAULT 'channel'::text,
    recipient_mode text DEFAULT ''::text,
    recipient_ids jsonb,
    id text NOT NULL,
    name text,
    enabled boolean,
    event_types jsonb,
    channel_ids jsonb,
    conditions jsonb,
    quiet_minutes bigint,
    created_at bigint,
    updated_at bigint
);


--
-- Name: oidc_access_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oidc_access_tokens (
    signature text NOT NULL,
    client_id text,
    user_id text,
    request_id text,
    scope text,
    session_data text,
    created_at bigint,
    expires_at bigint
);


--
-- Name: oidc_authorization_codes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oidc_authorization_codes (
    code text NOT NULL,
    client_id text,
    user_id text,
    request_id text,
    redirect_uri text,
    scope text,
    nonce text,
    state text,
    code_challenge text,
    code_challenge_method text,
    session_data text,
    created_at bigint,
    expires_at bigint,
    used boolean
);


--
-- Name: oidc_clients; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oidc_clients (
    id text NOT NULL,
    name text,
    client_id text,
    client_secret text,
    redirect_uris jsonb,
    grant_types jsonb,
    response_types jsonb,
    scopes jsonb,
    description text,
    access_control text,
    bound_user_ids jsonb,
    bound_department_ids jsonb,
    skip_consent boolean,
    status text,
    created_by text,
    created_at bigint,
    updated_at bigint
);


--
-- Name: oidc_refresh_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oidc_refresh_tokens (
    signature text NOT NULL,
    client_id text,
    user_id text,
    request_id text,
    scope text,
    active boolean,
    session_data text,
    created_at bigint,
    expires_at bigint
);


--
-- Name: oidc_user_consents; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oidc_user_consents (
    id text NOT NULL,
    user_id text,
    client_id text,
    scopes jsonb,
    created_at bigint,
    updated_at bigint
);


--
-- Name: operation_log; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.operation_log (
    id text NOT NULL,
    account_id character varying(64),
    account_name character varying(128),
    module character varying(64),
    resource character varying(64),
    action character varying(64),
    client_ip character varying(64),
    region_info jsonb,
    user_agent_raw text,
    user_agent jsonb,
    request_method character varying(16),
    request_path character varying(512),
    request_id character varying(64),
    status character varying(32),
    error_message text,
    remark text,
    metadata jsonb,
    created_at bigint
);


--
-- Name: property; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.property (
    id text NOT NULL,
    name text,
    value text
);


--
-- Name: role; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.role (
    id text NOT NULL,
    name text,
    type text,
    created_at bigint,
    menus jsonb
);


--
-- Name: session; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.session (
    id text NOT NULL,
    asset_id text,
    asset_name text,
    user_id text,
    user_account text,
    client_ip text,
    region_info jsonb,
    protocol text,
    access_mode text,
    ip text,
    port bigint,
    username text,
    password text,
    use_private_key boolean,
    private_key text,
    passphrase text,
    readonly boolean,
    attrs jsonb,
    recording_type text,
    recording_path text,
    recording_size bigint,
    video_type text,
    video_path text,
    video_size bigint,
    recording_convert_status text,
    recording_convert_progress bigint,
    recording_upload_status text,
    recording_upload_kind text,
    recording_upload_target text,
    recording_upload_error text,
    recording_upload_claim_id text,
    recording_upload_claimed_at bigint,
    status text,
    message text,
    connected_at bigint,
    disconnected_at bigint,
    command_count bigint,
    audit_status text,
    gateway_chain jsonb,
    connection_mode text DEFAULT 'direct'::text NOT NULL,
    proxy_id text,
    strategy_id text,
    command_filter_id text,
    file_system boolean,
    storage_id text,
    guacd text,
    strategy jsonb,
    watermark jsonb,
    access_token_id text
);


--
-- Name: session_audits; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.session_audits (
    id text NOT NULL,
    session_id text,
    status text,
    content text,
    error text,
    created_at bigint,
    updated_at bigint
);


--
-- Name: session_command; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.session_command (
    id text NOT NULL,
    session_id text,
    risk_level bigint,
    command text,
    result text,
    created_at bigint
);


--
-- Name: session_sharer; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.session_sharer (
    id text NOT NULL,
    protocol text,
    user_id text,
    token text,
    used boolean,
    reusable boolean
);


--
-- Name: sms_login_limits; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sms_login_limits (
    key text NOT NULL,
    last_at bigint,
    expires_at bigint,
    count bigint
);


--
-- Name: sms_test_limits; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sms_test_limits (
    key text NOT NULL,
    last_at bigint,
    expires_at bigint,
    count bigint
);


--
-- Name: snippet; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.snippet (
    id text NOT NULL,
    name text,
    content text,
    visibility text DEFAULT 'private'::text,
    created_by text,
    created_at bigint
);


--
-- Name: ssh_gateway; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.ssh_gateway (
    id text NOT NULL,
    name text,
    config_mode text DEFAULT 'direct'::text,
    ip text,
    port bigint,
    account_type text,
    username text,
    password text,
    private_key text,
    passphrase text,
    credential_id text,
    asset_id text,
    created_at bigint
);


--
-- Name: storage; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.storage (
    id text NOT NULL,
    name text,
    is_share boolean,
    limit_size bigint,
    used_size bigint,
    is_default boolean,
    created_by text,
    created_at bigint
);


--
-- Name: strategy; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.strategy (
    id text NOT NULL,
    name text,
    upload boolean,
    download boolean,
    delete boolean,
    edit boolean,
    copy boolean,
    paste boolean,
    rename boolean,
    create_dir boolean,
    create_file boolean,
    created_at bigint
);


--
-- Name: system_event; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.system_event (
    id text NOT NULL,
    type text,
    category text,
    severity text,
    title text,
    summary text,
    title_key text,
    summary_key text,
    actor text,
    actor_type text,
    target text,
    ip text,
    source text,
    args jsonb,
    metadata jsonb,
    created_at bigint
);


--
-- Name: user_client_cert; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_client_cert (
    id text NOT NULL,
    user_id text,
    serial_number text,
    fingerprint text,
    certificate text,
    not_before bigint,
    not_after bigint,
    status text,
    revoked_at bigint,
    last_used_at bigint,
    created_at bigint,
    updated_at bigint
);


--
-- Name: user_departments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_departments (
    id text NOT NULL,
    user_id text,
    department_id text,
    created_at bigint
);


--
-- Name: user_external_identities; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_external_identities (
    id text NOT NULL,
    user_id text,
    provider text,
    provider_key text,
    subject text,
    username text,
    nickname text,
    mail text,
    created_at bigint,
    last_login_at bigint
);


--
-- Name: user_notification_binding; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_notification_binding (
    id text NOT NULL,
    user_id text,
    channel_id text,
    corp_id text,
    address text,
    enabled boolean,
    created_at bigint,
    updated_at bigint
);


--
-- Name: user_ssh_key; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_ssh_key (
    id text NOT NULL,
    user_id text,
    name text,
    fingerprint text,
    algorithm text,
    public_key text,
    comment text,
    last_used_at bigint,
    created_at bigint,
    updated_at bigint
);


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    notification_preferences jsonb,
    id text NOT NULL,
    username text,
    password text,
    nickname text,
    status text,
    type text,
    mail text,
    totp_secret text,
    recording text,
    watermark text,
    language text,
    created_at bigint,
    roles jsonb,
    phone text,
    last_update_password_at bigint,
    last_login_at bigint,
    remark text,
    credentials jsonb
);


--
-- Name: website; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.website (
    id text NOT NULL,
    logo text,
    name text,
    enabled boolean,
    target_url text,
    target_host text,
    target_port bigint,
    domain text,
    ascii_domain text,
    entrance text,
    description text,
    connection_mode text DEFAULT 'direct'::text NOT NULL,
    gateway_chain jsonb,
    proxy_id text,
    group_id text,
    sort text,
    tags jsonb,
    headers jsonb,
    cert jsonb,
    public jsonb,
    temp_allow jsonb,
    basic_auth jsonb,
    modify_rules jsonb,
    created_at bigint,
    disable_access_log boolean,
    origin_host_mode text,
    origin_host_custom text,
    origin_timeout bigint,
    insecure_skip_verify boolean
);


--
-- Name: access_log access_log_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_log
    ADD CONSTRAINT access_log_pkey PRIMARY KEY (id);


--
-- Name: access_policy_group_binding access_policy_group_binding_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_policy_group_binding
    ADD CONSTRAINT access_policy_group_binding_pkey PRIMARY KEY (id);


--
-- Name: access_policy_group access_policy_group_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_policy_group
    ADD CONSTRAINT access_policy_group_pkey PRIMARY KEY (id);


--
-- Name: access_policy_rule access_policy_rule_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_policy_rule
    ADD CONSTRAINT access_policy_rule_pkey PRIMARY KEY (id);


--
-- Name: access_request access_request_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_request
    ADD CONSTRAINT access_request_pkey PRIMARY KEY (id);


--
-- Name: access_request_scope access_request_scope_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_request_scope
    ADD CONSTRAINT access_request_scope_pkey PRIMARY KEY (department_id);


--
-- Name: access_setting access_setting_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_setting
    ADD CONSTRAINT access_setting_pkey PRIMARY KEY (id);


--
-- Name: access_token access_token_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_token
    ADD CONSTRAINT access_token_pkey PRIMARY KEY (id);


--
-- Name: agent_gateway agent_gateway_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.agent_gateway
    ADD CONSTRAINT agent_gateway_pkey PRIMARY KEY (id);


--
-- Name: agent_gateway_token agent_gateway_token_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.agent_gateway_token
    ADD CONSTRAINT agent_gateway_token_pkey PRIMARY KEY (id);


--
-- Name: ai_conversations ai_conversations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ai_conversations
    ADD CONSTRAINT ai_conversations_pkey PRIMARY KEY (id);


--
-- Name: ai_messages ai_messages_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ai_messages
    ADD CONSTRAINT ai_messages_pkey PRIMARY KEY (id);


--
-- Name: ai_preferences ai_preferences_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ai_preferences
    ADD CONSTRAINT ai_preferences_pkey PRIMARY KEY (user_id);


--
-- Name: ai_profiles ai_profiles_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ai_profiles
    ADD CONSTRAINT ai_profiles_pkey PRIMARY KEY (id);


--
-- Name: approval_notification_setting approval_notification_setting_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.approval_notification_setting
    ADD CONSTRAINT approval_notification_setting_pkey PRIMARY KEY (id);


--
-- Name: asset asset_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.asset
    ADD CONSTRAINT asset_pkey PRIMARY KEY (id);


--
-- Name: authorised_asset authorised_asset_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.authorised_asset
    ADD CONSTRAINT authorised_asset_pkey PRIMARY KEY (id);


--
-- Name: authorised_database_asset authorised_database_asset_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.authorised_database_asset
    ADD CONSTRAINT authorised_database_asset_pkey PRIMARY KEY (id);


--
-- Name: authorised_website authorised_website_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.authorised_website
    ADD CONSTRAINT authorised_website_pkey PRIMARY KEY (id);


--
-- Name: certificates certificates_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.certificates
    ADD CONSTRAINT certificates_pkey PRIMARY KEY (id);


--
-- Name: command_filter command_filter_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.command_filter
    ADD CONSTRAINT command_filter_pkey PRIMARY KEY (id);


--
-- Name: command_filter_rule command_filter_rule_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.command_filter_rule
    ADD CONSTRAINT command_filter_rule_pkey PRIMARY KEY (id);


--
-- Name: credential credential_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.credential
    ADD CONSTRAINT credential_pkey PRIMARY KEY (id);


--
-- Name: credential_rotation_log credential_rotation_log_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.credential_rotation_log
    ADD CONSTRAINT credential_rotation_log_pkey PRIMARY KEY (id);


--
-- Name: credential_rotation_policy credential_rotation_policy_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.credential_rotation_policy
    ADD CONSTRAINT credential_rotation_policy_pkey PRIMARY KEY (id);


--
-- Name: database_asset database_asset_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.database_asset
    ADD CONSTRAINT database_asset_pkey PRIMARY KEY (id);


--
-- Name: database_sql_log database_sql_log_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.database_sql_log
    ADD CONSTRAINT database_sql_log_pkey PRIMARY KEY (id);


--
-- Name: database_work_order database_work_order_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.database_work_order
    ADD CONSTRAINT database_work_order_pkey PRIMARY KEY (id);


--
-- Name: departments departments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.departments
    ADD CONSTRAINT departments_pkey PRIMARY KEY (id);


--
-- Name: exec_command_log exec_command_log_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.exec_command_log
    ADD CONSTRAINT exec_command_log_pkey PRIMARY KEY (id);


--
-- Name: filesystem_log filesystem_log_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.filesystem_log
    ADD CONSTRAINT filesystem_log_pkey PRIMARY KEY (id);


--
-- Name: gateway_group gateway_group_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gateway_group
    ADD CONSTRAINT gateway_group_pkey PRIMARY KEY (id);


--
-- Name: ip_set ip_set_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ip_set
    ADD CONSTRAINT ip_set_pkey PRIMARY KEY (id);


--
-- Name: job_log job_log_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.job_log
    ADD CONSTRAINT job_log_pkey PRIMARY KEY (id);


--
-- Name: job job_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.job
    ADD CONSTRAINT job_pkey PRIMARY KEY (id);


--
-- Name: login_locked login_locked_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.login_locked
    ADD CONSTRAINT login_locked_pkey PRIMARY KEY (id);


--
-- Name: login_log login_log_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.login_log
    ADD CONSTRAINT login_log_pkey PRIMARY KEY (id);


--
-- Name: monitor_alert_state monitor_alert_state_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.monitor_alert_state
    ADD CONSTRAINT monitor_alert_state_pkey PRIMARY KEY (key);


--
-- Name: network_proxy network_proxy_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.network_proxy
    ADD CONSTRAINT network_proxy_pkey PRIMARY KEY (id);


--
-- Name: notification_channel notification_channel_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notification_channel
    ADD CONSTRAINT notification_channel_pkey PRIMARY KEY (id);


--
-- Name: notification_delivery notification_delivery_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notification_delivery
    ADD CONSTRAINT notification_delivery_pkey PRIMARY KEY (id);


--
-- Name: notification_rule notification_rule_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notification_rule
    ADD CONSTRAINT notification_rule_pkey PRIMARY KEY (id);


--
-- Name: oidc_access_tokens oidc_access_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oidc_access_tokens
    ADD CONSTRAINT oidc_access_tokens_pkey PRIMARY KEY (signature);


--
-- Name: oidc_authorization_codes oidc_authorization_codes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oidc_authorization_codes
    ADD CONSTRAINT oidc_authorization_codes_pkey PRIMARY KEY (code);


--
-- Name: oidc_clients oidc_clients_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oidc_clients
    ADD CONSTRAINT oidc_clients_pkey PRIMARY KEY (id);


--
-- Name: oidc_refresh_tokens oidc_refresh_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oidc_refresh_tokens
    ADD CONSTRAINT oidc_refresh_tokens_pkey PRIMARY KEY (signature);


--
-- Name: oidc_user_consents oidc_user_consents_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oidc_user_consents
    ADD CONSTRAINT oidc_user_consents_pkey PRIMARY KEY (id);


--
-- Name: operation_log operation_log_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.operation_log
    ADD CONSTRAINT operation_log_pkey PRIMARY KEY (id);


--
-- Name: property property_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.property
    ADD CONSTRAINT property_pkey PRIMARY KEY (id);


--
-- Name: role role_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.role
    ADD CONSTRAINT role_pkey PRIMARY KEY (id);


--
-- Name: session_audits session_audits_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.session_audits
    ADD CONSTRAINT session_audits_pkey PRIMARY KEY (id);


--
-- Name: session_command session_command_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.session_command
    ADD CONSTRAINT session_command_pkey PRIMARY KEY (id);


--
-- Name: session session_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.session
    ADD CONSTRAINT session_pkey PRIMARY KEY (id);


--
-- Name: session_sharer session_sharer_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.session_sharer
    ADD CONSTRAINT session_sharer_pkey PRIMARY KEY (id);


--
-- Name: sms_login_limits sms_login_limits_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sms_login_limits
    ADD CONSTRAINT sms_login_limits_pkey PRIMARY KEY (key);


--
-- Name: sms_test_limits sms_test_limits_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sms_test_limits
    ADD CONSTRAINT sms_test_limits_pkey PRIMARY KEY (key);


--
-- Name: snippet snippet_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.snippet
    ADD CONSTRAINT snippet_pkey PRIMARY KEY (id);


--
-- Name: ssh_gateway ssh_gateway_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ssh_gateway
    ADD CONSTRAINT ssh_gateway_pkey PRIMARY KEY (id);


--
-- Name: storage storage_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.storage
    ADD CONSTRAINT storage_pkey PRIMARY KEY (id);


--
-- Name: strategy strategy_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.strategy
    ADD CONSTRAINT strategy_pkey PRIMARY KEY (id);


--
-- Name: system_event system_event_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_event
    ADD CONSTRAINT system_event_pkey PRIMARY KEY (id);


--
-- Name: user_client_cert user_client_cert_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_client_cert
    ADD CONSTRAINT user_client_cert_pkey PRIMARY KEY (id);


--
-- Name: user_departments user_departments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_departments
    ADD CONSTRAINT user_departments_pkey PRIMARY KEY (id);


--
-- Name: user_external_identities user_external_identities_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_external_identities
    ADD CONSTRAINT user_external_identities_pkey PRIMARY KEY (id);


--
-- Name: user_notification_binding user_notification_binding_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_notification_binding
    ADD CONSTRAINT user_notification_binding_pkey PRIMARY KEY (id);


--
-- Name: user_ssh_key user_ssh_key_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_ssh_key
    ADD CONSTRAINT user_ssh_key_pkey PRIMARY KEY (id);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: website website_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.website
    ADD CONSTRAINT website_pkey PRIMARY KEY (id);


--
-- Name: idx_access_log_account_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_log_account_id ON public.access_log USING btree (account_id);


--
-- Name: idx_access_log_client_ip; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_log_client_ip ON public.access_log USING btree (client_ip);


--
-- Name: idx_access_log_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_log_created_at ON public.access_log USING btree (created_at);


--
-- Name: idx_access_log_domain; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_log_domain ON public.access_log USING btree (domain);


--
-- Name: idx_access_log_request_time; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_log_request_time ON public.access_log USING btree (request_time);


--
-- Name: idx_access_log_status_code; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_log_status_code ON public.access_log USING btree (status_code);


--
-- Name: idx_access_log_upstream_status_code; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_log_upstream_status_code ON public.access_log USING btree (upstream_status_code);


--
-- Name: idx_access_log_website_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_log_website_id ON public.access_log USING btree (website_id);


--
-- Name: idx_access_policy_group_binding_group_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_policy_group_binding_group_id ON public.access_policy_group_binding USING btree (group_id);


--
-- Name: idx_access_policy_group_binding_subject_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_policy_group_binding_subject_id ON public.access_policy_group_binding USING btree (subject_id);


--
-- Name: idx_access_policy_group_binding_subject_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_policy_group_binding_subject_type ON public.access_policy_group_binding USING btree (subject_type);


--
-- Name: idx_access_policy_rule_group_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_policy_rule_group_id ON public.access_policy_rule USING btree (group_id);


--
-- Name: idx_access_request_approver_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_request_approver_id ON public.access_request USING btree (approver_id);


--
-- Name: idx_access_request_authorised_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_request_authorised_id ON public.access_request USING btree (authorised_id);


--
-- Name: idx_access_request_command_filter_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_request_command_filter_id ON public.access_request USING btree (command_filter_id);


--
-- Name: idx_access_request_expired_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_request_expired_at ON public.access_request USING btree (expired_at);


--
-- Name: idx_access_request_request_no; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_request_request_no ON public.access_request USING btree (request_no);


--
-- Name: idx_access_request_requester_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_request_requester_id ON public.access_request USING btree (requester_id);


--
-- Name: idx_access_request_resource_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_request_resource_id ON public.access_request USING btree (resource_id);


--
-- Name: idx_access_request_resource_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_request_resource_type ON public.access_request USING btree (resource_type);


--
-- Name: idx_access_request_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_request_status ON public.access_request USING btree (status);


--
-- Name: idx_access_request_strategy_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_request_strategy_id ON public.access_request USING btree (strategy_id);


--
-- Name: idx_access_token_token; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_token_token ON public.access_token USING btree (token);


--
-- Name: idx_access_token_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_token_user_id ON public.access_token USING btree (user_id);


--
-- Name: idx_agent_gateway_sort; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_agent_gateway_sort ON public.agent_gateway USING btree (sort);


--
-- Name: idx_ai_conversations_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_ai_conversations_created_at ON public.ai_conversations USING btree (created_at);


--
-- Name: idx_ai_conversations_scope_target_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_ai_conversations_scope_target_id ON public.ai_conversations USING btree (scope_target_id);


--
-- Name: idx_ai_conversations_scope_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_ai_conversations_scope_type ON public.ai_conversations USING btree (scope_type);


--
-- Name: idx_ai_conversations_terminal_session_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_ai_conversations_terminal_session_id ON public.ai_conversations USING btree (terminal_session_id);


--
-- Name: idx_ai_conversations_updated_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_ai_conversations_updated_at ON public.ai_conversations USING btree (updated_at);


--
-- Name: idx_ai_conversations_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_ai_conversations_user_id ON public.ai_conversations USING btree (user_id);


--
-- Name: idx_ai_messages_conversation_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_ai_messages_conversation_id ON public.ai_messages USING btree (conversation_id);


--
-- Name: idx_ai_messages_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_ai_messages_created_at ON public.ai_messages USING btree (created_at);


--
-- Name: idx_ai_profiles_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_ai_profiles_created_at ON public.ai_profiles USING btree (created_at);


--
-- Name: idx_ai_profiles_updated_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_ai_profiles_updated_at ON public.ai_profiles USING btree (updated_at);


--
-- Name: idx_asset_credential_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_asset_credential_id ON public.asset USING btree (credential_id);


--
-- Name: idx_asset_proxy_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_asset_proxy_id ON public.asset USING btree (proxy_id);


--
-- Name: idx_asset_sort; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_asset_sort ON public.asset USING btree (sort);


--
-- Name: idx_authorised_asset_asset_group_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_asset_asset_group_id ON public.authorised_asset USING btree (asset_group_id);


--
-- Name: idx_authorised_asset_asset_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_asset_asset_id ON public.authorised_asset USING btree (asset_id);


--
-- Name: idx_authorised_asset_command_filter_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_asset_command_filter_id ON public.authorised_asset USING btree (command_filter_id);


--
-- Name: idx_authorised_asset_department_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_asset_department_id ON public.authorised_asset USING btree (department_id);


--
-- Name: idx_authorised_asset_source_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_asset_source_id ON public.authorised_asset USING btree (source_id);


--
-- Name: idx_authorised_asset_source_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_asset_source_type ON public.authorised_asset USING btree (source_type);


--
-- Name: idx_authorised_asset_start_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_asset_start_at ON public.authorised_asset USING btree (start_at);


--
-- Name: idx_authorised_asset_strategy_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_asset_strategy_id ON public.authorised_asset USING btree (strategy_id);


--
-- Name: idx_authorised_asset_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_asset_user_id ON public.authorised_asset USING btree (user_id);


--
-- Name: idx_authorised_database_asset_asset_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_database_asset_asset_id ON public.authorised_database_asset USING btree (asset_id);


--
-- Name: idx_authorised_database_asset_department_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_database_asset_department_id ON public.authorised_database_asset USING btree (department_id);


--
-- Name: idx_authorised_database_asset_source_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_database_asset_source_id ON public.authorised_database_asset USING btree (source_id);


--
-- Name: idx_authorised_database_asset_source_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_database_asset_source_type ON public.authorised_database_asset USING btree (source_type);


--
-- Name: idx_authorised_database_asset_start_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_database_asset_start_at ON public.authorised_database_asset USING btree (start_at);


--
-- Name: idx_authorised_database_asset_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_database_asset_user_id ON public.authorised_database_asset USING btree (user_id);


--
-- Name: idx_authorised_website_department_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_website_department_id ON public.authorised_website USING btree (department_id);


--
-- Name: idx_authorised_website_source_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_website_source_id ON public.authorised_website USING btree (source_id);


--
-- Name: idx_authorised_website_source_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_website_source_type ON public.authorised_website USING btree (source_type);


--
-- Name: idx_authorised_website_start_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_website_start_at ON public.authorised_website USING btree (start_at);


--
-- Name: idx_authorised_website_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_website_user_id ON public.authorised_website USING btree (user_id);


--
-- Name: idx_authorised_website_website_group_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_website_website_group_id ON public.authorised_website USING btree (website_group_id);


--
-- Name: idx_authorised_website_website_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_authorised_website_website_id ON public.authorised_website USING btree (website_id);


--
-- Name: idx_command_filter_rule_command_filter_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_command_filter_rule_command_filter_id ON public.command_filter_rule USING btree (command_filter_id);


--
-- Name: idx_credential_rotation_log_asset_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_credential_rotation_log_asset_id ON public.credential_rotation_log USING btree (asset_id);


--
-- Name: idx_credential_rotation_log_policy_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_credential_rotation_log_policy_id ON public.credential_rotation_log USING btree (policy_id);


--
-- Name: idx_credential_rotation_log_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_credential_rotation_log_status ON public.credential_rotation_log USING btree (status);


--
-- Name: idx_database_asset_proxy_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_database_asset_proxy_id ON public.database_asset USING btree (proxy_id);


--
-- Name: idx_database_asset_sort; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_database_asset_sort ON public.database_asset USING btree (sort);


--
-- Name: idx_database_sql_log_asset_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_database_sql_log_asset_id ON public.database_sql_log USING btree (asset_id);


--
-- Name: idx_database_sql_log_db_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_database_sql_log_db_type ON public.database_sql_log USING btree (db_type);


--
-- Name: idx_database_sql_log_session_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_database_sql_log_session_id ON public.database_sql_log USING btree (session_id);


--
-- Name: idx_database_sql_log_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_database_sql_log_user_id ON public.database_sql_log USING btree (user_id);


--
-- Name: idx_database_sql_log_work_order_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_database_sql_log_work_order_id ON public.database_sql_log USING btree (work_order_id);


--
-- Name: idx_database_work_order_approver_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_database_work_order_approver_id ON public.database_work_order USING btree (approver_id);


--
-- Name: idx_database_work_order_asset_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_database_work_order_asset_id ON public.database_work_order USING btree (asset_id);


--
-- Name: idx_database_work_order_requester_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_database_work_order_requester_id ON public.database_work_order USING btree (requester_id);


--
-- Name: idx_departments_sort; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_departments_sort ON public.departments USING btree (sort);


--
-- Name: idx_exec_command_log_asset_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_exec_command_log_asset_id ON public.exec_command_log USING btree (asset_id);


--
-- Name: idx_exec_command_log_client_ip; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_exec_command_log_client_ip ON public.exec_command_log USING btree (client_ip);


--
-- Name: idx_exec_command_log_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_exec_command_log_created_at ON public.exec_command_log USING btree (created_at);


--
-- Name: idx_exec_command_log_protocol; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_exec_command_log_protocol ON public.exec_command_log USING btree (protocol);


--
-- Name: idx_exec_command_log_risk_level; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_exec_command_log_risk_level ON public.exec_command_log USING btree (risk_level);


--
-- Name: idx_exec_command_log_started_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_exec_command_log_started_at ON public.exec_command_log USING btree (started_at);


--
-- Name: idx_exec_command_log_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_exec_command_log_status ON public.exec_command_log USING btree (status);


--
-- Name: idx_exec_command_log_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_exec_command_log_user_id ON public.exec_command_log USING btree (user_id);


--
-- Name: idx_external_identity; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_external_identity ON public.user_external_identities USING btree (provider, provider_key, subject);


--
-- Name: idx_external_identity_user_provider; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_external_identity_user_provider ON public.user_external_identities USING btree (user_id, provider, provider_key);


--
-- Name: idx_filesystem_log_asset_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_filesystem_log_asset_id ON public.filesystem_log USING btree (asset_id);


--
-- Name: idx_filesystem_log_client_ip; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_filesystem_log_client_ip ON public.filesystem_log USING btree (client_ip);


--
-- Name: idx_filesystem_log_filesystem_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_filesystem_log_filesystem_id ON public.filesystem_log USING btree (filesystem_id);


--
-- Name: idx_filesystem_log_session_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_filesystem_log_session_id ON public.filesystem_log USING btree (session_id);


--
-- Name: idx_filesystem_log_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_filesystem_log_user_id ON public.filesystem_log USING btree (user_id);


--
-- Name: idx_monitor_alert_state_acknowledged_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_monitor_alert_state_acknowledged_by ON public.monitor_alert_state USING btree (acknowledged_by);


--
-- Name: idx_monitor_alert_state_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_monitor_alert_state_created_at ON public.monitor_alert_state USING btree (created_at);


--
-- Name: idx_monitor_alert_state_last_event_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_monitor_alert_state_last_event_id ON public.monitor_alert_state USING btree (last_event_id);


--
-- Name: idx_monitor_alert_state_level; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_monitor_alert_state_level ON public.monitor_alert_state USING btree (level);


--
-- Name: idx_monitor_alert_state_metric; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_monitor_alert_state_metric ON public.monitor_alert_state USING btree (metric);


--
-- Name: idx_monitor_alert_state_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_monitor_alert_state_status ON public.monitor_alert_state USING btree (status);


--
-- Name: idx_monitor_alert_state_target; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_monitor_alert_state_target ON public.monitor_alert_state USING btree (target);


--
-- Name: idx_monitor_alert_state_updated_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_monitor_alert_state_updated_at ON public.monitor_alert_state USING btree (updated_at);


--
-- Name: idx_notification_binding_user_channel; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_notification_binding_user_channel ON public.user_notification_binding USING btree (user_id, channel_id);


--
-- Name: idx_notification_channel_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notification_channel_type ON public.notification_channel USING btree (type);


--
-- Name: idx_notification_delivery_channel_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notification_delivery_channel_id ON public.notification_delivery USING btree (channel_id);


--
-- Name: idx_notification_delivery_dedup_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_notification_delivery_dedup_key ON public.notification_delivery USING btree (dedup_key);


--
-- Name: idx_notification_delivery_event_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notification_delivery_event_id ON public.notification_delivery USING btree (event_id);


--
-- Name: idx_notification_delivery_event_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notification_delivery_event_type ON public.notification_delivery USING btree (event_type);


--
-- Name: idx_notification_delivery_next_retry_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notification_delivery_next_retry_at ON public.notification_delivery USING btree (next_retry_at);


--
-- Name: idx_notification_delivery_severity; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notification_delivery_severity ON public.notification_delivery USING btree (severity);


--
-- Name: idx_oidc_access_tokens_client_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_oidc_access_tokens_client_id ON public.oidc_access_tokens USING btree (client_id);


--
-- Name: idx_oidc_access_tokens_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_oidc_access_tokens_created_at ON public.oidc_access_tokens USING btree (created_at);


--
-- Name: idx_oidc_access_tokens_expires_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_oidc_access_tokens_expires_at ON public.oidc_access_tokens USING btree (expires_at);


--
-- Name: idx_oidc_access_tokens_request_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_oidc_access_tokens_request_id ON public.oidc_access_tokens USING btree (request_id);


--
-- Name: idx_oidc_access_tokens_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_oidc_access_tokens_user_id ON public.oidc_access_tokens USING btree (user_id);


--
-- Name: idx_oidc_authorization_codes_client_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_oidc_authorization_codes_client_id ON public.oidc_authorization_codes USING btree (client_id);


--
-- Name: idx_oidc_authorization_codes_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_oidc_authorization_codes_created_at ON public.oidc_authorization_codes USING btree (created_at);


--
-- Name: idx_oidc_authorization_codes_expires_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_oidc_authorization_codes_expires_at ON public.oidc_authorization_codes USING btree (expires_at);


--
-- Name: idx_oidc_authorization_codes_request_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_oidc_authorization_codes_request_id ON public.oidc_authorization_codes USING btree (request_id);


--
-- Name: idx_oidc_authorization_codes_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_oidc_authorization_codes_user_id ON public.oidc_authorization_codes USING btree (user_id);


--
-- Name: idx_oidc_clients_client_id; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_oidc_clients_client_id ON public.oidc_clients USING btree (client_id);


--
-- Name: idx_oidc_refresh_tokens_active; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_oidc_refresh_tokens_active ON public.oidc_refresh_tokens USING btree (active);


--
-- Name: idx_oidc_refresh_tokens_client_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_oidc_refresh_tokens_client_id ON public.oidc_refresh_tokens USING btree (client_id);


--
-- Name: idx_oidc_refresh_tokens_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_oidc_refresh_tokens_created_at ON public.oidc_refresh_tokens USING btree (created_at);


--
-- Name: idx_oidc_refresh_tokens_expires_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_oidc_refresh_tokens_expires_at ON public.oidc_refresh_tokens USING btree (expires_at);


--
-- Name: idx_oidc_refresh_tokens_request_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_oidc_refresh_tokens_request_id ON public.oidc_refresh_tokens USING btree (request_id);


--
-- Name: idx_oidc_refresh_tokens_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_oidc_refresh_tokens_user_id ON public.oidc_refresh_tokens USING btree (user_id);


--
-- Name: idx_oidc_user_consents_client_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_oidc_user_consents_client_id ON public.oidc_user_consents USING btree (client_id);


--
-- Name: idx_oidc_user_consents_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_oidc_user_consents_user_id ON public.oidc_user_consents USING btree (user_id);


--
-- Name: idx_operation_log_account_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_operation_log_account_id ON public.operation_log USING btree (account_id);


--
-- Name: idx_operation_log_account_name; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_operation_log_account_name ON public.operation_log USING btree (account_name);


--
-- Name: idx_operation_log_action; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_operation_log_action ON public.operation_log USING btree (action);


--
-- Name: idx_operation_log_client_ip; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_operation_log_client_ip ON public.operation_log USING btree (client_ip);


--
-- Name: idx_operation_log_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_operation_log_created_at ON public.operation_log USING btree (created_at);


--
-- Name: idx_operation_log_module; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_operation_log_module ON public.operation_log USING btree (module);


--
-- Name: idx_operation_log_request_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_operation_log_request_id ON public.operation_log USING btree (request_id);


--
-- Name: idx_operation_log_resource; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_operation_log_resource ON public.operation_log USING btree (resource);


--
-- Name: idx_operation_log_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_operation_log_status ON public.operation_log USING btree (status);


--
-- Name: idx_session_access_mode; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_session_access_mode ON public.session USING btree (access_mode);


--
-- Name: idx_session_asset_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_session_asset_id ON public.session USING btree (asset_id);


--
-- Name: idx_session_audits_session_id; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_session_audits_session_id ON public.session_audits USING btree (session_id);


--
-- Name: idx_session_command_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_session_command_created_at ON public.session_command USING btree (created_at);


--
-- Name: idx_session_command_session_created; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_session_command_session_created ON public.session_command USING btree (session_id, created_at);


--
-- Name: idx_session_proxy_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_session_proxy_id ON public.session USING btree (proxy_id);


--
-- Name: idx_session_recording_convert_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_session_recording_convert_status ON public.session USING btree (recording_convert_status);


--
-- Name: idx_session_recording_upload_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_session_recording_upload_status ON public.session USING btree (recording_upload_status);


--
-- Name: idx_session_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_session_status ON public.session USING btree (status);


--
-- Name: idx_session_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_session_user_id ON public.session USING btree (user_id);


--
-- Name: idx_sms_login_limits_expires_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_sms_login_limits_expires_at ON public.sms_login_limits USING btree (expires_at);


--
-- Name: idx_snippet_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_snippet_created_at ON public.snippet USING btree (created_at);


--
-- Name: idx_snippet_created_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_snippet_created_by ON public.snippet USING btree (created_by);


--
-- Name: idx_ssh_gateway_asset_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_ssh_gateway_asset_id ON public.ssh_gateway USING btree (asset_id);


--
-- Name: idx_ssh_gateway_credential_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_ssh_gateway_credential_id ON public.ssh_gateway USING btree (credential_id);


--
-- Name: idx_storage_created_by; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_storage_created_by ON public.storage USING btree (created_by);


--
-- Name: idx_system_event_actor; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_system_event_actor ON public.system_event USING btree (actor);


--
-- Name: idx_system_event_actor_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_system_event_actor_type ON public.system_event USING btree (actor_type);


--
-- Name: idx_system_event_category; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_system_event_category ON public.system_event USING btree (category);


--
-- Name: idx_system_event_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_system_event_created_at ON public.system_event USING btree (created_at);


--
-- Name: idx_system_event_ip; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_system_event_ip ON public.system_event USING btree (ip);


--
-- Name: idx_system_event_severity; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_system_event_severity ON public.system_event USING btree (severity);


--
-- Name: idx_system_event_source; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_system_event_source ON public.system_event USING btree (source);


--
-- Name: idx_system_event_target; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_system_event_target ON public.system_event USING btree (target);


--
-- Name: idx_system_event_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_system_event_type ON public.system_event USING btree (type);


--
-- Name: idx_user_client_cert_fingerprint; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_client_cert_fingerprint ON public.user_client_cert USING btree (fingerprint);


--
-- Name: idx_user_client_cert_serial_number; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_client_cert_serial_number ON public.user_client_cert USING btree (serial_number);


--
-- Name: idx_user_client_cert_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_client_cert_user_id ON public.user_client_cert USING btree (user_id);


--
-- Name: idx_user_external_identities_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_external_identities_user_id ON public.user_external_identities USING btree (user_id);


--
-- Name: idx_user_ssh_key_fingerprint; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_ssh_key_fingerprint ON public.user_ssh_key USING btree (fingerprint);


--
-- Name: idx_user_ssh_key_user_fingerprint; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_user_ssh_key_user_fingerprint ON public.user_ssh_key USING btree (user_id, fingerprint);


--
-- Name: idx_user_ssh_key_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_ssh_key_user_id ON public.user_ssh_key USING btree (user_id);


--
-- Name: idx_users_username; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_users_username ON public.users USING btree (username);


--
-- Name: idx_website_proxy_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_website_proxy_id ON public.website USING btree (proxy_id);


--
-- Name: idx_website_sort; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_website_sort ON public.website USING btree (sort);


--
-- PostgreSQL database dump complete
--

\unrestrict enMIEhgzC5gE7aL8TVdoSPrAvT0mpUcCcp4dfwjW9WoHBgbveVxypmhZOscWLXI

