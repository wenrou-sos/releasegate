package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// migration 表示一个按序执行的结构变更脚本。
type migration struct {
	version   int
	statement string
}

// migrations 是全部历史迁移，按版本号从小到大执行。
var migrations = []migration{
	{
		version: 1,
		statement: `
CREATE TABLE IF NOT EXISTS releases (
    id           TEXT PRIMARY KEY,
    name         TEXT NOT NULL,
    version      TEXT NOT NULL,
    project      TEXT NOT NULL,
    description  TEXT NOT NULL,
    owner        TEXT NOT NULL,
    status       TEXT NOT NULL,
    window_start TEXT NOT NULL,
    window_end   TEXT NOT NULL,
    created_at   TEXT NOT NULL,
    updated_at   TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS evidences (
    id          TEXT PRIMARY KEY,
    release_id  TEXT NOT NULL,
    kind        TEXT NOT NULL,
    description TEXT NOT NULL,
    sha256      TEXT NOT NULL,
    uploaded_by TEXT NOT NULL,
    uploaded_at TEXT NOT NULL,
    UNIQUE (release_id, sha256)
);
CREATE TABLE IF NOT EXISTS approvals (
    id         TEXT PRIMARY KEY,
    release_id TEXT NOT NULL,
    reviewer   TEXT NOT NULL,
    decision   TEXT NOT NULL,
    comment    TEXT NOT NULL,
    created_at TEXT NOT NULL,
    UNIQUE (release_id, reviewer)
);
CREATE TABLE IF NOT EXISTS policies (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    kind       TEXT NOT NULL,
    parameters TEXT NOT NULL,
    enabled    INTEGER NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS audit_events (
    id         TEXT PRIMARY KEY,
    release_id TEXT NOT NULL,
    actor      TEXT NOT NULL,
    action     TEXT NOT NULL,
    detail     TEXT NOT NULL,
    created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS schema_migrations (
    version    INTEGER PRIMARY KEY,
    applied_at TEXT NOT NULL
);`,
	},
	{
		version: 2,
		statement: `
CREATE TABLE IF NOT EXISTS signoffs (
    release_id TEXT NOT NULL,
    item       TEXT NOT NULL,
    by_whom    TEXT NOT NULL,
    signed_at  TEXT NOT NULL,
    UNIQUE (release_id, item)
);`,
	},
}

// migrate 将尚未应用的迁移按序执行，重复调用幂等。
func migrate(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at TEXT NOT NULL
	)`); err != nil {
		return fmt.Errorf("创建迁移记录表失败: %w", err)
	}

	applied := make(map[int]bool)
	rows, err := db.QueryContext(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return fmt.Errorf("读取已应用迁移失败: %w", err)
	}
	for rows.Next() {
		var version int
		if err := rows.Scan(&version); err != nil {
			rows.Close()
			return fmt.Errorf("解析迁移版本失败: %w", err)
		}
		applied[version] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("遍历迁移记录失败: %w", err)
	}

	for _, item := range migrations {
		if applied[item.version] {
			continue
		}
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("开启迁移事务失败: %w", err)
		}
		if _, err := tx.ExecContext(ctx, item.statement); err != nil {
			tx.Rollback()
			return fmt.Errorf("应用迁移 v%d 失败: %w", item.version, err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)`,
			item.version, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
			tx.Rollback()
			return fmt.Errorf("记录迁移 v%d 失败: %w", item.version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("提交迁移 v%d 失败: %w", item.version, err)
		}
	}
	return nil
}
