--
-- PostgreSQL database dump
--

\restrict N4Q2VH5ADoP4YmDEfCSQFtoYTDyDJXqqT64qDL6TiEXw0qL2fqsEiOtyxWgTJia

-- Dumped from database version 18.6 (Debian 18.6-1.pgdg12+2)
-- Dumped by pg_dump version 18.7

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

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: biz_k8s_cluster; Type: TABLE; Schema: otechbase; Owner: -
--

CREATE TABLE otechbase.biz_k8s_cluster (
    id bigint NOT NULL,
    organization_id bigint,
    name character varying(160) NOT NULL,
    slug character varying(40) DEFAULT ''::character varying NOT NULL,
    origin character varying(16) DEFAULT 'imported'::character varying NOT NULL,
    cluster_name character varying(160) DEFAULT ''::character varying NOT NULL,
    context_name character varying(200) DEFAULT ''::character varying NOT NULL,
    user_name character varying(160) DEFAULT ''::character varying NOT NULL,
    api_server character varying(320) DEFAULT ''::character varying NOT NULL,
    public_api_server character varying(320) DEFAULT ''::character varying NOT NULL,
    internal_api_server character varying(320) DEFAULT ''::character varying NOT NULL,
    api_server_vip character varying(45) DEFAULT ''::character varying NOT NULL,
    lb_mode character varying(16) DEFAULT 'none'::character varying NOT NULL,
    auth_type character varying(32) DEFAULT 'kubeconfig'::character varying NOT NULL,
    kube_version character varying(80) DEFAULT ''::character varying NOT NULL,
    runtime_version character varying(120) DEFAULT ''::character varying NOT NULL,
    network_plugin character varying(80) DEFAULT ''::character varying NOT NULL,
    node_count integer DEFAULT 0 NOT NULL,
    status character varying(32) DEFAULT 'configured'::character varying NOT NULL,
    last_test_status character varying(32) DEFAULT ''::character varying NOT NULL,
    last_test_message character varying(240) DEFAULT ''::character varying NOT NULL,
    last_tested_at text,
    last_synced_at text,
    remark text DEFAULT ''::text NOT NULL,
    created_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text),
    updated_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text)
);


--
-- Name: biz_k8s_cluster_config_revision; Type: TABLE; Schema: otechbase; Owner: -
--

CREATE TABLE otechbase.biz_k8s_cluster_config_revision (
    id bigint NOT NULL,
    organization_id bigint,
    cluster_id bigint NOT NULL,
    revision integer NOT NULL,
    source_deployment_id bigint,
    snapshot jsonb DEFAULT '{}'::jsonb NOT NULL,
    config_hash character varying(64) DEFAULT ''::character varying NOT NULL,
    note character varying(240) DEFAULT ''::character varying NOT NULL,
    created_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text),
    updated_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text)
);


--
-- Name: biz_k8s_cluster_config_revision_id_seq; Type: SEQUENCE; Schema: otechbase; Owner: -
--

CREATE SEQUENCE otechbase.biz_k8s_cluster_config_revision_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: biz_k8s_cluster_config_revision_id_seq; Type: SEQUENCE OWNED BY; Schema: otechbase; Owner: -
--

ALTER SEQUENCE otechbase.biz_k8s_cluster_config_revision_id_seq OWNED BY otechbase.biz_k8s_cluster_config_revision.id;


--
-- Name: biz_k8s_cluster_credential; Type: TABLE; Schema: otechbase; Owner: -
--

CREATE TABLE otechbase.biz_k8s_cluster_credential (
    id bigint NOT NULL,
    cluster_id bigint NOT NULL,
    encrypted_kubeconfig text DEFAULT ''::text NOT NULL,
    encrypted_client_certificate text DEFAULT ''::text CONSTRAINT biz_k8s_cluster_credential_encrypted_client_certificat_not_null NOT NULL,
    encrypted_client_key text DEFAULT ''::text NOT NULL,
    encrypted_certificate_authority text DEFAULT ''::text CONSTRAINT biz_k8s_cluster_credential_encrypted_certificate_autho_not_null NOT NULL,
    encrypted_token text DEFAULT ''::text NOT NULL,
    source_path character varying(260) DEFAULT ''::character varying NOT NULL,
    fingerprint character varying(64) DEFAULT ''::character varying NOT NULL,
    rotated_at text,
    created_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text),
    updated_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text)
);


--
-- Name: biz_k8s_cluster_credential_id_seq; Type: SEQUENCE; Schema: otechbase; Owner: -
--

CREATE SEQUENCE otechbase.biz_k8s_cluster_credential_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: biz_k8s_cluster_credential_id_seq; Type: SEQUENCE OWNED BY; Schema: otechbase; Owner: -
--

ALTER SEQUENCE otechbase.biz_k8s_cluster_credential_id_seq OWNED BY otechbase.biz_k8s_cluster_credential.id;


--
-- Name: biz_k8s_cluster_health_check; Type: TABLE; Schema: otechbase; Owner: -
--

CREATE TABLE otechbase.biz_k8s_cluster_health_check (
    id bigint NOT NULL,
    organization_id bigint,
    cluster_id bigint NOT NULL,
    status character varying(32) NOT NULL,
    latency_ms integer DEFAULT 0 NOT NULL,
    message character varying(240) DEFAULT ''::character varying NOT NULL,
    detail jsonb DEFAULT '{}'::jsonb NOT NULL,
    checked_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text),
    created_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text),
    updated_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text)
);


--
-- Name: biz_k8s_cluster_health_check_id_seq; Type: SEQUENCE; Schema: otechbase; Owner: -
--

CREATE SEQUENCE otechbase.biz_k8s_cluster_health_check_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: biz_k8s_cluster_health_check_id_seq; Type: SEQUENCE OWNED BY; Schema: otechbase; Owner: -
--

ALTER SEQUENCE otechbase.biz_k8s_cluster_health_check_id_seq OWNED BY otechbase.biz_k8s_cluster_health_check.id;


--
-- Name: biz_k8s_cluster_id_seq; Type: SEQUENCE; Schema: otechbase; Owner: -
--

CREATE SEQUENCE otechbase.biz_k8s_cluster_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: biz_k8s_cluster_id_seq; Type: SEQUENCE OWNED BY; Schema: otechbase; Owner: -
--

ALTER SEQUENCE otechbase.biz_k8s_cluster_id_seq OWNED BY otechbase.biz_k8s_cluster.id;


--
-- Name: biz_k8s_deployment; Type: TABLE; Schema: otechbase; Owner: -
--

CREATE TABLE otechbase.biz_k8s_deployment (
    id bigint NOT NULL,
    organization_id bigint,
    cluster_id bigint,
    name character varying(160) DEFAULT ''::character varying NOT NULL,
    slug character varying(40) NOT NULL,
    task_type character varying(32) DEFAULT 'deploy_aio'::character varying NOT NULL,
    status character varying(32) DEFAULT 'draft'::character varying NOT NULL,
    execution_mode character varying(16) DEFAULT 'simulated'::character varying NOT NULL,
    spec jsonb DEFAULT '{}'::jsonb NOT NULL,
    request_snapshot jsonb DEFAULT '{}'::jsonb NOT NULL,
    message character varying(500) DEFAULT ''::character varying NOT NULL,
    operator character varying(160) DEFAULT 'admin'::character varying NOT NULL,
    created_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text),
    updated_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text),
    started_at text,
    finished_at text
);


--
-- Name: biz_k8s_deployment_event; Type: TABLE; Schema: otechbase; Owner: -
--

CREATE TABLE otechbase.biz_k8s_deployment_event (
    id bigint NOT NULL,
    deployment_id bigint NOT NULL,
    level character varying(16) DEFAULT 'info'::character varying NOT NULL,
    event character varying(80) DEFAULT ''::character varying NOT NULL,
    message character varying(500) DEFAULT ''::character varying NOT NULL,
    detail jsonb DEFAULT '{}'::jsonb NOT NULL,
    event_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text),
    created_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text)
);


--
-- Name: biz_k8s_deployment_event_id_seq; Type: SEQUENCE; Schema: otechbase; Owner: -
--

CREATE SEQUENCE otechbase.biz_k8s_deployment_event_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: biz_k8s_deployment_event_id_seq; Type: SEQUENCE OWNED BY; Schema: otechbase; Owner: -
--

ALTER SEQUENCE otechbase.biz_k8s_deployment_event_id_seq OWNED BY otechbase.biz_k8s_deployment_event.id;


--
-- Name: biz_k8s_deployment_id_seq; Type: SEQUENCE; Schema: otechbase; Owner: -
--

CREATE SEQUENCE otechbase.biz_k8s_deployment_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: biz_k8s_deployment_id_seq; Type: SEQUENCE OWNED BY; Schema: otechbase; Owner: -
--

ALTER SEQUENCE otechbase.biz_k8s_deployment_id_seq OWNED BY otechbase.biz_k8s_deployment.id;


--
-- Name: biz_k8s_deployment_log; Type: TABLE; Schema: otechbase; Owner: -
--

CREATE TABLE otechbase.biz_k8s_deployment_log (
    id bigint NOT NULL,
    deployment_id bigint NOT NULL,
    level character varying(16) DEFAULT 'info'::character varying NOT NULL,
    message text DEFAULT ''::text NOT NULL,
    created_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text)
);


--
-- Name: biz_k8s_deployment_log_id_seq; Type: SEQUENCE; Schema: otechbase; Owner: -
--

CREATE SEQUENCE otechbase.biz_k8s_deployment_log_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: biz_k8s_deployment_log_id_seq; Type: SEQUENCE OWNED BY; Schema: otechbase; Owner: -
--

ALTER SEQUENCE otechbase.biz_k8s_deployment_log_id_seq OWNED BY otechbase.biz_k8s_deployment_log.id;


--
-- Name: biz_k8s_deployment_node; Type: TABLE; Schema: otechbase; Owner: -
--

CREATE TABLE otechbase.biz_k8s_deployment_node (
    id bigint NOT NULL,
    deployment_id bigint NOT NULL,
    machine_id bigint,
    name character varying(160) DEFAULT ''::character varying NOT NULL,
    ip_address character varying(64) DEFAULT ''::character varying NOT NULL,
    ssh_port integer DEFAULT 22 NOT NULL,
    ssh_user character varying(80) DEFAULT 'root'::character varying NOT NULL,
    roles jsonb DEFAULT '[]'::jsonb NOT NULL,
    node_name character varying(160) DEFAULT ''::character varying NOT NULL,
    status character varying(32) DEFAULT 'pending'::character varying NOT NULL,
    message character varying(500) DEFAULT ''::character varying NOT NULL
);


--
-- Name: biz_k8s_deployment_node_id_seq; Type: SEQUENCE; Schema: otechbase; Owner: -
--

CREATE SEQUENCE otechbase.biz_k8s_deployment_node_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: biz_k8s_deployment_node_id_seq; Type: SEQUENCE OWNED BY; Schema: otechbase; Owner: -
--

ALTER SEQUENCE otechbase.biz_k8s_deployment_node_id_seq OWNED BY otechbase.biz_k8s_deployment_node.id;


--
-- Name: biz_k8s_machine; Type: TABLE; Schema: otechbase; Owner: -
--

CREATE TABLE otechbase.biz_k8s_machine (
    id bigint NOT NULL,
    organization_id bigint,
    name character varying(160) NOT NULL,
    ip_address character varying(64) NOT NULL,
    ssh_port integer DEFAULT 22 NOT NULL,
    ssh_user character varying(120) DEFAULT 'root'::character varying NOT NULL,
    roles jsonb DEFAULT '[]'::jsonb NOT NULL,
    cluster_name character varying(160) DEFAULT ''::character varying NOT NULL,
    status character varying(32) DEFAULT 'unknown'::character varying NOT NULL,
    last_test_message character varying(240) DEFAULT ''::character varying NOT NULL,
    last_tested_at text,
    remark text DEFAULT ''::text NOT NULL,
    encrypted_password text DEFAULT ''::text NOT NULL,
    password_rotated_at text,
    created_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text),
    updated_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text)
);


--
-- Name: biz_k8s_machine_id_seq; Type: SEQUENCE; Schema: otechbase; Owner: -
--

CREATE SEQUENCE otechbase.biz_k8s_machine_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: biz_k8s_machine_id_seq; Type: SEQUENCE OWNED BY; Schema: otechbase; Owner: -
--

ALTER SEQUENCE otechbase.biz_k8s_machine_id_seq OWNED BY otechbase.biz_k8s_machine.id;


--
-- Name: biz_k8s_machine_metric; Type: TABLE; Schema: otechbase; Owner: -
--

CREATE TABLE otechbase.biz_k8s_machine_metric (
    id bigint NOT NULL,
    machine_id bigint NOT NULL,
    status character varying(16) DEFAULT 'ok'::character varying NOT NULL,
    error character varying(240) DEFAULT ''::character varying NOT NULL,
    hostname character varying(160) DEFAULT ''::character varying NOT NULL,
    cpu_percent double precision,
    memory_percent double precision,
    disk_percent double precision,
    sampled_at text,
    created_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text),
    updated_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text)
);


--
-- Name: biz_k8s_machine_metric_id_seq; Type: SEQUENCE; Schema: otechbase; Owner: -
--

CREATE SEQUENCE otechbase.biz_k8s_machine_metric_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: biz_k8s_machine_metric_id_seq; Type: SEQUENCE OWNED BY; Schema: otechbase; Owner: -
--

ALTER SEQUENCE otechbase.biz_k8s_machine_metric_id_seq OWNED BY otechbase.biz_k8s_machine_metric.id;


--
-- Name: biz_k8s_machine_ssh_session; Type: TABLE; Schema: otechbase; Owner: -
--

CREATE TABLE otechbase.biz_k8s_machine_ssh_session (
    id bigint NOT NULL,
    organization_id bigint,
    machine_id bigint,
    machine_name character varying(160) DEFAULT ''::character varying NOT NULL,
    ip_address character varying(64) DEFAULT ''::character varying NOT NULL,
    ssh_user character varying(120) DEFAULT ''::character varying NOT NULL,
    actor character varying(120) DEFAULT ''::character varying NOT NULL,
    client_ip character varying(64) DEFAULT ''::character varying NOT NULL,
    status character varying(16) DEFAULT 'active'::character varying NOT NULL,
    ended_at text,
    command_count integer DEFAULT 0 NOT NULL,
    output_preview text DEFAULT ''::text NOT NULL,
    failure_reason character varying(240) DEFAULT ''::character varying NOT NULL,
    created_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text),
    updated_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text)
);


--
-- Name: biz_k8s_machine_ssh_session_id_seq; Type: SEQUENCE; Schema: otechbase; Owner: -
--

CREATE SEQUENCE otechbase.biz_k8s_machine_ssh_session_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: biz_k8s_machine_ssh_session_id_seq; Type: SEQUENCE OWNED BY; Schema: otechbase; Owner: -
--

ALTER SEQUENCE otechbase.biz_k8s_machine_ssh_session_id_seq OWNED BY otechbase.biz_k8s_machine_ssh_session.id;


--
-- Name: biz_k8s_namespace_policy; Type: TABLE; Schema: otechbase; Owner: -
--

CREATE TABLE otechbase.biz_k8s_namespace_policy (
    id bigint NOT NULL,
    organization_id bigint,
    name character varying(160) DEFAULT ''::character varying NOT NULL,
    cluster_id bigint DEFAULT 0 NOT NULL,
    namespace character varying(160) DEFAULT ''::character varying NOT NULL,
    users jsonb DEFAULT '[]'::jsonb NOT NULL,
    permissions jsonb DEFAULT '[]'::jsonb NOT NULL,
    status character varying(24) DEFAULT 'active'::character varying NOT NULL,
    remark text DEFAULT ''::text NOT NULL,
    created_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text),
    updated_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text),
    scope character varying(24) DEFAULT 'namespace'::character varying NOT NULL,
    resource_types jsonb DEFAULT '[]'::jsonb NOT NULL,
    action_scope character varying(24) DEFAULT 'read'::character varying NOT NULL,
    department_id bigint,
    role character varying(64) DEFAULT ''::character varying NOT NULL,
    valid_from text,
    valid_until text
);


--
-- Name: biz_k8s_namespace_policy_id_seq; Type: SEQUENCE; Schema: otechbase; Owner: -
--

CREATE SEQUENCE otechbase.biz_k8s_namespace_policy_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: biz_k8s_namespace_policy_id_seq; Type: SEQUENCE OWNED BY; Schema: otechbase; Owner: -
--

ALTER SEQUENCE otechbase.biz_k8s_namespace_policy_id_seq OWNED BY otechbase.biz_k8s_namespace_policy.id;


--
-- Name: biz_k8s_operation_audit; Type: TABLE; Schema: otechbase; Owner: -
--

CREATE TABLE otechbase.biz_k8s_operation_audit (
    id bigint NOT NULL,
    organization_id bigint,
    cluster_id bigint,
    action character varying(80) DEFAULT ''::character varying NOT NULL,
    resource character varying(320) DEFAULT ''::character varying NOT NULL,
    detail jsonb DEFAULT '{}'::jsonb NOT NULL,
    operator character varying(160) DEFAULT ''::character varying NOT NULL,
    status character varying(24) DEFAULT 'success'::character varying NOT NULL,
    message character varying(500) DEFAULT ''::character varying NOT NULL,
    created_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text)
);


--
-- Name: biz_k8s_operation_audit_id_seq; Type: SEQUENCE; Schema: otechbase; Owner: -
--

CREATE SEQUENCE otechbase.biz_k8s_operation_audit_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: biz_k8s_operation_audit_id_seq; Type: SEQUENCE OWNED BY; Schema: otechbase; Owner: -
--

ALTER SEQUENCE otechbase.biz_k8s_operation_audit_id_seq OWNED BY otechbase.biz_k8s_operation_audit.id;


--
-- Name: biz_k8s_resource_snapshot; Type: TABLE; Schema: otechbase; Owner: -
--

CREATE TABLE otechbase.biz_k8s_resource_snapshot (
    id bigint NOT NULL,
    organization_id bigint,
    cluster_id bigint,
    snapshot_type character varying(40) DEFAULT 'statistics'::character varying NOT NULL,
    payload jsonb DEFAULT '{}'::jsonb NOT NULL,
    status character varying(24) DEFAULT 'completed'::character varying NOT NULL,
    message character varying(500) DEFAULT ''::character varying NOT NULL,
    created_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text)
);


--
-- Name: biz_k8s_resource_snapshot_id_seq; Type: SEQUENCE; Schema: otechbase; Owner: -
--

CREATE SEQUENCE otechbase.biz_k8s_resource_snapshot_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: biz_k8s_resource_snapshot_id_seq; Type: SEQUENCE OWNED BY; Schema: otechbase; Owner: -
--

ALTER SEQUENCE otechbase.biz_k8s_resource_snapshot_id_seq OWNED BY otechbase.biz_k8s_resource_snapshot.id;


--
-- Name: biz_k8s_secret_access_audit; Type: TABLE; Schema: otechbase; Owner: -
--

CREATE TABLE otechbase.biz_k8s_secret_access_audit (
    id bigint NOT NULL,
    organization_id bigint,
    cluster_id bigint,
    namespace character varying(160) DEFAULT ''::character varying NOT NULL,
    secret_name character varying(160) DEFAULT ''::character varying NOT NULL,
    operator character varying(160) DEFAULT ''::character varying NOT NULL,
    action character varying(40) DEFAULT 'reveal'::character varying NOT NULL,
    created_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text)
);


--
-- Name: biz_k8s_secret_access_audit_id_seq; Type: SEQUENCE; Schema: otechbase; Owner: -
--

CREATE SEQUENCE otechbase.biz_k8s_secret_access_audit_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: biz_k8s_secret_access_audit_id_seq; Type: SEQUENCE OWNED BY; Schema: otechbase; Owner: -
--

ALTER SEQUENCE otechbase.biz_k8s_secret_access_audit_id_seq OWNED BY otechbase.biz_k8s_secret_access_audit.id;


--
-- Name: biz_k8s_supported_os; Type: TABLE; Schema: otechbase; Owner: -
--

CREATE TABLE otechbase.biz_k8s_supported_os (
    id bigint NOT NULL,
    os_type character varying(80) NOT NULL,
    version character varying(80) NOT NULL,
    notes_url character varying(500),
    is_active boolean DEFAULT true NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    remark text,
    created_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text),
    updated_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text)
);


--
-- Name: biz_k8s_supported_os_id_seq; Type: SEQUENCE; Schema: otechbase; Owner: -
--

CREATE SEQUENCE otechbase.biz_k8s_supported_os_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: biz_k8s_supported_os_id_seq; Type: SEQUENCE OWNED BY; Schema: otechbase; Owner: -
--

ALTER SEQUENCE otechbase.biz_k8s_supported_os_id_seq OWNED BY otechbase.biz_k8s_supported_os.id;


--
-- Name: biz_k8s_version_mapping; Type: TABLE; Schema: otechbase; Owner: -
--

CREATE TABLE otechbase.biz_k8s_version_mapping (
    id bigint NOT NULL,
    kubernetes_version character varying(40) NOT NULL,
    kubeasz_version character varying(40) NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    remark text,
    created_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text),
    updated_at text DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'::text)
);


--
-- Name: biz_k8s_version_mapping_id_seq; Type: SEQUENCE; Schema: otechbase; Owner: -
--

CREATE SEQUENCE otechbase.biz_k8s_version_mapping_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: biz_k8s_version_mapping_id_seq; Type: SEQUENCE OWNED BY; Schema: otechbase; Owner: -
--

ALTER SEQUENCE otechbase.biz_k8s_version_mapping_id_seq OWNED BY otechbase.biz_k8s_version_mapping.id;


--
-- Name: biz_k8s_version_supported_os; Type: TABLE; Schema: otechbase; Owner: -
--

CREATE TABLE otechbase.biz_k8s_version_supported_os (
    version_id bigint NOT NULL,
    os_id bigint NOT NULL
);


--
-- Name: biz_k8s_cluster id; Type: DEFAULT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_cluster ALTER COLUMN id SET DEFAULT nextval('otechbase.biz_k8s_cluster_id_seq'::regclass);


--
-- Name: biz_k8s_cluster_config_revision id; Type: DEFAULT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_cluster_config_revision ALTER COLUMN id SET DEFAULT nextval('otechbase.biz_k8s_cluster_config_revision_id_seq'::regclass);


--
-- Name: biz_k8s_cluster_credential id; Type: DEFAULT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_cluster_credential ALTER COLUMN id SET DEFAULT nextval('otechbase.biz_k8s_cluster_credential_id_seq'::regclass);


--
-- Name: biz_k8s_cluster_health_check id; Type: DEFAULT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_cluster_health_check ALTER COLUMN id SET DEFAULT nextval('otechbase.biz_k8s_cluster_health_check_id_seq'::regclass);


--
-- Name: biz_k8s_deployment id; Type: DEFAULT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_deployment ALTER COLUMN id SET DEFAULT nextval('otechbase.biz_k8s_deployment_id_seq'::regclass);


--
-- Name: biz_k8s_deployment_event id; Type: DEFAULT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_deployment_event ALTER COLUMN id SET DEFAULT nextval('otechbase.biz_k8s_deployment_event_id_seq'::regclass);


--
-- Name: biz_k8s_deployment_log id; Type: DEFAULT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_deployment_log ALTER COLUMN id SET DEFAULT nextval('otechbase.biz_k8s_deployment_log_id_seq'::regclass);


--
-- Name: biz_k8s_deployment_node id; Type: DEFAULT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_deployment_node ALTER COLUMN id SET DEFAULT nextval('otechbase.biz_k8s_deployment_node_id_seq'::regclass);


--
-- Name: biz_k8s_machine id; Type: DEFAULT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_machine ALTER COLUMN id SET DEFAULT nextval('otechbase.biz_k8s_machine_id_seq'::regclass);


--
-- Name: biz_k8s_machine_metric id; Type: DEFAULT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_machine_metric ALTER COLUMN id SET DEFAULT nextval('otechbase.biz_k8s_machine_metric_id_seq'::regclass);


--
-- Name: biz_k8s_machine_ssh_session id; Type: DEFAULT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_machine_ssh_session ALTER COLUMN id SET DEFAULT nextval('otechbase.biz_k8s_machine_ssh_session_id_seq'::regclass);


--
-- Name: biz_k8s_namespace_policy id; Type: DEFAULT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_namespace_policy ALTER COLUMN id SET DEFAULT nextval('otechbase.biz_k8s_namespace_policy_id_seq'::regclass);


--
-- Name: biz_k8s_operation_audit id; Type: DEFAULT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_operation_audit ALTER COLUMN id SET DEFAULT nextval('otechbase.biz_k8s_operation_audit_id_seq'::regclass);


--
-- Name: biz_k8s_resource_snapshot id; Type: DEFAULT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_resource_snapshot ALTER COLUMN id SET DEFAULT nextval('otechbase.biz_k8s_resource_snapshot_id_seq'::regclass);


--
-- Name: biz_k8s_secret_access_audit id; Type: DEFAULT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_secret_access_audit ALTER COLUMN id SET DEFAULT nextval('otechbase.biz_k8s_secret_access_audit_id_seq'::regclass);


--
-- Name: biz_k8s_supported_os id; Type: DEFAULT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_supported_os ALTER COLUMN id SET DEFAULT nextval('otechbase.biz_k8s_supported_os_id_seq'::regclass);


--
-- Name: biz_k8s_version_mapping id; Type: DEFAULT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_version_mapping ALTER COLUMN id SET DEFAULT nextval('otechbase.biz_k8s_version_mapping_id_seq'::regclass);


--
-- Name: biz_k8s_cluster_config_revision biz_k8s_cluster_config_revision_pkey; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_cluster_config_revision
    ADD CONSTRAINT biz_k8s_cluster_config_revision_pkey PRIMARY KEY (id);


--
-- Name: biz_k8s_cluster_credential biz_k8s_cluster_credential_cluster_id_key; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_cluster_credential
    ADD CONSTRAINT biz_k8s_cluster_credential_cluster_id_key UNIQUE (cluster_id);


--
-- Name: biz_k8s_cluster_credential biz_k8s_cluster_credential_pkey; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_cluster_credential
    ADD CONSTRAINT biz_k8s_cluster_credential_pkey PRIMARY KEY (id);


--
-- Name: biz_k8s_cluster_health_check biz_k8s_cluster_health_check_pkey; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_cluster_health_check
    ADD CONSTRAINT biz_k8s_cluster_health_check_pkey PRIMARY KEY (id);


--
-- Name: biz_k8s_cluster biz_k8s_cluster_pkey; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_cluster
    ADD CONSTRAINT biz_k8s_cluster_pkey PRIMARY KEY (id);


--
-- Name: biz_k8s_deployment_event biz_k8s_deployment_event_pkey; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_deployment_event
    ADD CONSTRAINT biz_k8s_deployment_event_pkey PRIMARY KEY (id);


--
-- Name: biz_k8s_deployment_log biz_k8s_deployment_log_pkey; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_deployment_log
    ADD CONSTRAINT biz_k8s_deployment_log_pkey PRIMARY KEY (id);


--
-- Name: biz_k8s_deployment_node biz_k8s_deployment_node_pkey; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_deployment_node
    ADD CONSTRAINT biz_k8s_deployment_node_pkey PRIMARY KEY (id);


--
-- Name: biz_k8s_deployment biz_k8s_deployment_pkey; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_deployment
    ADD CONSTRAINT biz_k8s_deployment_pkey PRIMARY KEY (id);


--
-- Name: biz_k8s_deployment biz_k8s_deployment_slug_key; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_deployment
    ADD CONSTRAINT biz_k8s_deployment_slug_key UNIQUE (slug);


--
-- Name: biz_k8s_machine_metric biz_k8s_machine_metric_machine_id_key; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_machine_metric
    ADD CONSTRAINT biz_k8s_machine_metric_machine_id_key UNIQUE (machine_id);


--
-- Name: biz_k8s_machine_metric biz_k8s_machine_metric_pkey; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_machine_metric
    ADD CONSTRAINT biz_k8s_machine_metric_pkey PRIMARY KEY (id);


--
-- Name: biz_k8s_machine biz_k8s_machine_pkey; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_machine
    ADD CONSTRAINT biz_k8s_machine_pkey PRIMARY KEY (id);


--
-- Name: biz_k8s_machine_ssh_session biz_k8s_machine_ssh_session_pkey; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_machine_ssh_session
    ADD CONSTRAINT biz_k8s_machine_ssh_session_pkey PRIMARY KEY (id);


--
-- Name: biz_k8s_namespace_policy biz_k8s_namespace_policy_pkey; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_namespace_policy
    ADD CONSTRAINT biz_k8s_namespace_policy_pkey PRIMARY KEY (id);


--
-- Name: biz_k8s_operation_audit biz_k8s_operation_audit_pkey; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_operation_audit
    ADD CONSTRAINT biz_k8s_operation_audit_pkey PRIMARY KEY (id);


--
-- Name: biz_k8s_resource_snapshot biz_k8s_resource_snapshot_pkey; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_resource_snapshot
    ADD CONSTRAINT biz_k8s_resource_snapshot_pkey PRIMARY KEY (id);


--
-- Name: biz_k8s_secret_access_audit biz_k8s_secret_access_audit_pkey; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_secret_access_audit
    ADD CONSTRAINT biz_k8s_secret_access_audit_pkey PRIMARY KEY (id);


--
-- Name: biz_k8s_supported_os biz_k8s_supported_os_pkey; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_supported_os
    ADD CONSTRAINT biz_k8s_supported_os_pkey PRIMARY KEY (id);


--
-- Name: biz_k8s_version_mapping biz_k8s_version_mapping_kubernetes_version_key; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_version_mapping
    ADD CONSTRAINT biz_k8s_version_mapping_kubernetes_version_key UNIQUE (kubernetes_version);


--
-- Name: biz_k8s_version_mapping biz_k8s_version_mapping_pkey; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_version_mapping
    ADD CONSTRAINT biz_k8s_version_mapping_pkey PRIMARY KEY (id);


--
-- Name: biz_k8s_version_supported_os biz_k8s_version_supported_os_pkey; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_version_supported_os
    ADD CONSTRAINT biz_k8s_version_supported_os_pkey PRIMARY KEY (version_id, os_id);


--
-- Name: biz_k8s_cluster_config_revision uniq_k8s_cluster_revision; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_cluster_config_revision
    ADD CONSTRAINT uniq_k8s_cluster_revision UNIQUE (cluster_id, revision);


--
-- Name: biz_k8s_supported_os uniq_k8s_os_type_and_version; Type: CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_supported_os
    ADD CONSTRAINT uniq_k8s_os_type_and_version UNIQUE (os_type, version);


--
-- Name: biz_k8s_audit_cluster_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_audit_cluster_idx ON otechbase.biz_k8s_operation_audit USING btree (cluster_id, created_at DESC);


--
-- Name: biz_k8s_cfg_rev_cluster_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_cfg_rev_cluster_idx ON otechbase.biz_k8s_cluster_config_revision USING btree (cluster_id, revision DESC);


--
-- Name: biz_k8s_cluster_api_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_cluster_api_idx ON otechbase.biz_k8s_cluster USING btree (api_server);


--
-- Name: biz_k8s_cluster_credential_fp_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_cluster_credential_fp_idx ON otechbase.biz_k8s_cluster_credential USING btree (fingerprint);


--
-- Name: biz_k8s_cluster_org_status_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_cluster_org_status_idx ON otechbase.biz_k8s_cluster USING btree (organization_id, status);


--
-- Name: biz_k8s_cluster_slug_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_cluster_slug_idx ON otechbase.biz_k8s_cluster USING btree (slug);


--
-- Name: biz_k8s_deploy_cluster_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_deploy_cluster_idx ON otechbase.biz_k8s_deployment USING btree (cluster_id, id DESC);


--
-- Name: biz_k8s_deploy_event_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_deploy_event_idx ON otechbase.biz_k8s_deployment_event USING btree (deployment_id, id);


--
-- Name: biz_k8s_deploy_log_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_deploy_log_idx ON otechbase.biz_k8s_deployment_log USING btree (deployment_id, id);


--
-- Name: biz_k8s_deploy_node_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_deploy_node_idx ON otechbase.biz_k8s_deployment_node USING btree (deployment_id, id);


--
-- Name: biz_k8s_deploy_status_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_deploy_status_idx ON otechbase.biz_k8s_deployment USING btree (status, id DESC);


--
-- Name: biz_k8s_health_cluster_time_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_health_cluster_time_idx ON otechbase.biz_k8s_cluster_health_check USING btree (cluster_id, checked_at);


--
-- Name: biz_k8s_machine_cluster_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_machine_cluster_idx ON otechbase.biz_k8s_machine USING btree (cluster_name);


--
-- Name: biz_k8s_machine_ip_uniq; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE UNIQUE INDEX biz_k8s_machine_ip_uniq ON otechbase.biz_k8s_machine USING btree (ip_address);


--
-- Name: biz_k8s_machine_metric_sampled_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_machine_metric_sampled_idx ON otechbase.biz_k8s_machine_metric USING btree (sampled_at DESC);


--
-- Name: biz_k8s_machine_org_status_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_machine_org_status_idx ON otechbase.biz_k8s_machine USING btree (organization_id, status);


--
-- Name: biz_k8s_ns_policy_cluster_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_ns_policy_cluster_idx ON otechbase.biz_k8s_namespace_policy USING btree (cluster_id, namespace);


--
-- Name: biz_k8s_ns_policy_status_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_ns_policy_status_idx ON otechbase.biz_k8s_namespace_policy USING btree (status, action_scope);


--
-- Name: biz_k8s_os_active_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_os_active_idx ON otechbase.biz_k8s_supported_os USING btree (is_active, sort_order);


--
-- Name: biz_k8s_secret_audit_cluster_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_secret_audit_cluster_idx ON otechbase.biz_k8s_secret_access_audit USING btree (cluster_id, created_at DESC);


--
-- Name: biz_k8s_snapshot_cluster_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_snapshot_cluster_idx ON otechbase.biz_k8s_resource_snapshot USING btree (cluster_id, created_at DESC);


--
-- Name: biz_k8s_ssh_session_machine_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_ssh_session_machine_idx ON otechbase.biz_k8s_machine_ssh_session USING btree (machine_id, created_at DESC);


--
-- Name: biz_k8s_ssh_session_org_status_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_ssh_session_org_status_idx ON otechbase.biz_k8s_machine_ssh_session USING btree (organization_id, status);


--
-- Name: biz_k8s_version_active_idx; Type: INDEX; Schema: otechbase; Owner: -
--

CREATE INDEX biz_k8s_version_active_idx ON otechbase.biz_k8s_version_mapping USING btree (is_active, sort_order);


--
-- Name: biz_k8s_cluster_config_revision biz_k8s_cluster_config_revision_cluster_id_fkey; Type: FK CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_cluster_config_revision
    ADD CONSTRAINT biz_k8s_cluster_config_revision_cluster_id_fkey FOREIGN KEY (cluster_id) REFERENCES otechbase.biz_k8s_cluster(id) ON DELETE CASCADE;


--
-- Name: biz_k8s_cluster_credential biz_k8s_cluster_credential_cluster_id_fkey; Type: FK CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_cluster_credential
    ADD CONSTRAINT biz_k8s_cluster_credential_cluster_id_fkey FOREIGN KEY (cluster_id) REFERENCES otechbase.biz_k8s_cluster(id) ON DELETE CASCADE;


--
-- Name: biz_k8s_cluster_health_check biz_k8s_cluster_health_check_cluster_id_fkey; Type: FK CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_cluster_health_check
    ADD CONSTRAINT biz_k8s_cluster_health_check_cluster_id_fkey FOREIGN KEY (cluster_id) REFERENCES otechbase.biz_k8s_cluster(id) ON DELETE CASCADE;


--
-- Name: biz_k8s_deployment_event biz_k8s_deployment_event_deployment_id_fkey; Type: FK CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_deployment_event
    ADD CONSTRAINT biz_k8s_deployment_event_deployment_id_fkey FOREIGN KEY (deployment_id) REFERENCES otechbase.biz_k8s_deployment(id) ON DELETE CASCADE;


--
-- Name: biz_k8s_deployment_log biz_k8s_deployment_log_deployment_id_fkey; Type: FK CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_deployment_log
    ADD CONSTRAINT biz_k8s_deployment_log_deployment_id_fkey FOREIGN KEY (deployment_id) REFERENCES otechbase.biz_k8s_deployment(id) ON DELETE CASCADE;


--
-- Name: biz_k8s_deployment_node biz_k8s_deployment_node_deployment_id_fkey; Type: FK CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_deployment_node
    ADD CONSTRAINT biz_k8s_deployment_node_deployment_id_fkey FOREIGN KEY (deployment_id) REFERENCES otechbase.biz_k8s_deployment(id) ON DELETE CASCADE;


--
-- Name: biz_k8s_machine_metric biz_k8s_machine_metric_machine_id_fkey; Type: FK CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_machine_metric
    ADD CONSTRAINT biz_k8s_machine_metric_machine_id_fkey FOREIGN KEY (machine_id) REFERENCES otechbase.biz_k8s_machine(id) ON DELETE CASCADE;


--
-- Name: biz_k8s_machine_ssh_session biz_k8s_machine_ssh_session_machine_id_fkey; Type: FK CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_machine_ssh_session
    ADD CONSTRAINT biz_k8s_machine_ssh_session_machine_id_fkey FOREIGN KEY (machine_id) REFERENCES otechbase.biz_k8s_machine(id) ON DELETE SET NULL;


--
-- Name: biz_k8s_version_supported_os biz_k8s_version_supported_os_os_id_fkey; Type: FK CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_version_supported_os
    ADD CONSTRAINT biz_k8s_version_supported_os_os_id_fkey FOREIGN KEY (os_id) REFERENCES otechbase.biz_k8s_supported_os(id) ON DELETE CASCADE;


--
-- Name: biz_k8s_version_supported_os biz_k8s_version_supported_os_version_id_fkey; Type: FK CONSTRAINT; Schema: otechbase; Owner: -
--

ALTER TABLE ONLY otechbase.biz_k8s_version_supported_os
    ADD CONSTRAINT biz_k8s_version_supported_os_version_id_fkey FOREIGN KEY (version_id) REFERENCES otechbase.biz_k8s_version_mapping(id) ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--

\unrestrict N4Q2VH5ADoP4YmDEfCSQFtoYTDyDJXqqT64qDL6TiEXw0qL2fqsEiOtyxWgTJia

