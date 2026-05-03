-- Zest Web Platform — Database Schema
-- MySQL 8.0+
-- Run: mysql -u root -p < server/migrations/init.sql

CREATE DATABASE IF NOT EXISTS zest_platform
  DEFAULT CHARACTER SET utf8mb4
  DEFAULT COLLATE utf8mb4_unicode_ci;

USE zest_platform;

-- ============================================================
-- 用户表
-- ============================================================
CREATE TABLE IF NOT EXISTS users (
    id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    username    VARCHAR(64)  NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role        VARCHAR(16)  NOT NULL DEFAULT 'user',
    created_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE INDEX idx_username (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ============================================================
-- 测试用例表
-- ============================================================
CREATE TABLE IF NOT EXISTS test_cases (
    id             BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    case_key       VARCHAR(128)    NOT NULL,
    name           VARCHAR(255)    NOT NULL,
    description    TEXT            DEFAULT NULL,
    base_url       VARCHAR(512)    NOT NULL DEFAULT 'http://localhost',
    protocol       VARCHAR(16)     NOT NULL DEFAULT 'http',
    method         VARCHAR(16)     NOT NULL,
    path           VARCHAR(512)    NOT NULL,
    headers        JSON            DEFAULT NULL,
    body           JSON            DEFAULT NULL,
    body_type      VARCHAR(16)     DEFAULT 'json',
    variables      JSON            DEFAULT NULL,
    validate_rules JSON            NOT NULL,
    extract_rules  JSON            DEFAULT NULL,
    needs          JSON            DEFAULT NULL,
    user_id        BIGINT UNSIGNED NOT NULL,
    created_at     DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at     DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE INDEX idx_case_key (case_key),
    INDEX idx_user_id (user_id),
    CONSTRAINT fk_case_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ============================================================
-- 用例集合表
-- ============================================================
CREATE TABLE IF NOT EXISTS test_suites (
    id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name        VARCHAR(255)    NOT NULL,
    description TEXT            DEFAULT NULL,
    fail_fast   TINYINT(1)      NOT NULL DEFAULT 0,
    user_id     BIGINT UNSIGNED NOT NULL,
    created_at  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_user_id (user_id),
    CONSTRAINT fk_suite_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ============================================================
-- 集合-用例关联表
-- ============================================================
CREATE TABLE IF NOT EXISTS suite_cases (
    id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    suite_id    BIGINT UNSIGNED NOT NULL,
    case_id     BIGINT UNSIGNED NOT NULL,
    sort_order  INT             NOT NULL DEFAULT 0,
    UNIQUE INDEX idx_suite_case (suite_id, case_id),
    CONSTRAINT fk_sc_suite FOREIGN KEY (suite_id) REFERENCES test_suites(id) ON DELETE CASCADE,
    CONSTRAINT fk_sc_case  FOREIGN KEY (case_id)  REFERENCES test_cases(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ============================================================
-- 执行任务表
-- ============================================================
CREATE TABLE IF NOT EXISTS test_jobs (
    id             BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    job_id         VARCHAR(36)     NOT NULL,
    name           VARCHAR(255)    DEFAULT '',
    job_type       VARCHAR(16)     NOT NULL DEFAULT 'api',
    run_type       VARCHAR(16)     NOT NULL,
    suite_id       BIGINT UNSIGNED DEFAULT NULL,
    status         VARCHAR(16)     NOT NULL DEFAULT 'pending',
    total          INT             NOT NULL DEFAULT 0,
    passed         INT             NOT NULL DEFAULT 0,
    failed         INT             NOT NULL DEFAULT 0,
    skipped        INT             NOT NULL DEFAULT 0,
    triggered_by   BIGINT UNSIGNED NOT NULL,
    created_at     DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    started_at     DATETIME        DEFAULT NULL,
    finished_at    DATETIME        DEFAULT NULL,
    UNIQUE INDEX idx_job_id (job_id),
    INDEX idx_status (status),
    INDEX idx_triggered_by (triggered_by),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ============================================================
-- 用例执行结果表
-- ============================================================
CREATE TABLE IF NOT EXISTS job_results (
    id                BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    job_id            VARCHAR(36)     NOT NULL,
    case_key          VARCHAR(128)    NOT NULL,
    case_name         VARCHAR(255)    DEFAULT NULL,
    status            VARCHAR(16)     NOT NULL,
    error_message     TEXT            DEFAULT NULL,
    extracts          JSON            DEFAULT NULL,
    request_snapshot  JSON            DEFAULT NULL,
    response_snapshot JSON            DEFAULT NULL,
    duration_ms       INT             NOT NULL DEFAULT 0,
    created_at        DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_job_id (job_id),
    INDEX idx_job_case (job_id, case_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- ============================================================
-- 定时任务表
-- ============================================================
CREATE TABLE IF NOT EXISTS schedules (
    id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name        VARCHAR(255)    NOT NULL,
    cron_expr   VARCHAR(64)     NOT NULL,
    target_type VARCHAR(16)     NOT NULL,
    target_id   BIGINT UNSIGNED NOT NULL,
    enabled     TINYINT(1)      NOT NULL DEFAULT 1,
    user_id     BIGINT UNSIGNED NOT NULL,
    created_at  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_user_id (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
