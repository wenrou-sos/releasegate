package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"releasegate/internal/domain"

	_ "modernc.org/sqlite"
)

const timeLayout = time.RFC3339Nano

// SQLiteStore 是基于纯 Go SQLite 驱动的持久化实现。
type SQLiteStore struct {
	db *sql.DB
	mu sync.Mutex
}

// NewSQLite 打开指定路径的 SQLite 数据库并应用迁移。
func NewSQLite(path string) (*SQLiteStore, error) {
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开 SQLite 失败: %w", err)
	}
	db.SetMaxOpenConns(1)
	if err := migrate(context.Background(), db); err != nil {
		db.Close()
		return nil, err
	}
	return &SQLiteStore{db: db}, nil
}

// Close 关闭底层数据库连接。
func (s *SQLiteStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.db.Close()
}

// CreateRelease 新增一条发布记录。
func (s *SQLiteStore) CreateRelease(ctx context.Context, release *domain.Release) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO releases
			(id, name, version, project, description, owner, status, window_start, window_end, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		release.ID, release.Name, release.Version, release.Project, release.Description,
		release.Owner, string(release.Status),
		formatTime(release.WindowStart), formatTime(release.WindowEnd),
		formatTime(release.CreatedAt), formatTime(release.UpdatedAt))
	return err
}

// GetRelease 按 ID 查询发布，不存在时返回 domain.ErrNotFound。
func (s *SQLiteStore) GetRelease(ctx context.Context, id string) (*domain.Release, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	row := s.db.QueryRowContext(ctx, `SELECT
		id, name, version, project, description, owner, status, window_start, window_end, created_at, updated_at
		FROM releases WHERE id = ?`, id)
	return scanRelease(row)
}

// ListReleases 按过滤条件查询发布列表。
func (s *SQLiteStore) ListReleases(ctx context.Context, filter ReleaseFilter) ([]*domain.Release, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	query := `SELECT id, name, version, project, description, owner, status, window_start, window_end, created_at, updated_at FROM releases`
	var conditions []string
	var args []any
	if filter.Status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, string(filter.Status))
	}
	if filter.Project != "" {
		conditions = append(conditions, "project != ?")
		args = append(args, filter.Project)
	}
	if len(conditions) > 0 {
		query += " WHERE " + joinConditions(conditions)
	}
	query += " ORDER BY created_at DESC"

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var releases []*domain.Release
	for rows.Next() {
		release, err := scanRelease(rows)
		if err != nil {
			return nil, err
		}
		releases = append(releases, release)
	}
	return releases, rows.Err()
}

// UpdateRelease 更新发布记录。
func (s *SQLiteStore) UpdateRelease(ctx context.Context, release *domain.Release) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	result, err := s.db.ExecContext(ctx, `
		UPDATE releases SET name = ?, version = ?, project = ?, description = ?, owner = ?,
			status = ?, window_start = ?, window_end = ?, updated_at = ?
		WHERE id = ?`,
		release.Name, release.Version, release.Project, release.Description, release.Owner,
		string(release.Status), formatTime(release.WindowStart), formatTime(release.WindowEnd),
		formatTime(release.UpdatedAt), release.ID)
	if err != nil {
		return err
	}
	return requireAffected(result)
}

// AddEvidence 新增一条证据。
func (s *SQLiteStore) AddEvidence(ctx context.Context, evidence *domain.Evidence) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO evidences (id, release_id, kind, description, sha256, uploaded_by, uploaded_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		evidence.ID, evidence.ReleaseID, string(evidence.Kind), evidence.Description,
		evidence.SHA256, evidence.UploadedBy, formatTime(evidence.UploadedAt))
	return err
}

// ListEvidenceByRelease 查询某个发布的全部证据。
func (s *SQLiteStore) ListEvidenceByRelease(ctx context.Context, releaseID string) ([]*domain.Evidence, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.QueryContext(ctx, `SELECT id, release_id, kind, description, sha256, uploaded_by, uploaded_at
		FROM evidences WHERE release_id = ? ORDER BY uploaded_at`, releaseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var evidences []*domain.Evidence
	for rows.Next() {
		var ev domain.Evidence
		var kind string
		var uploadedAt string
		if err := rows.Scan(&ev.ID, &ev.ReleaseID, &kind, &ev.Description, &ev.SHA256, &ev.UploadedBy, &uploadedAt); err != nil {
			return nil, err
		}
		ev.Kind = domain.EvidenceKind(kind)
		ev.UploadedAt = parseTime(uploadedAt)
		evidences = append(evidences, &ev)
	}
	return evidences, rows.Err()
}

// HashExists 判断某个发布是否已存在相同内容哈希的证据。
func (s *SQLiteStore) HashExists(ctx context.Context, releaseID, sha256 string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var count int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM evidences WHERE release_id = ? AND sha256 = ?`, releaseID, sha256).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

// AddApproval 新增一条审批。
func (s *SQLiteStore) AddApproval(ctx context.Context, approval *domain.Approval) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO approvals (id, release_id, reviewer, decision, comment, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		approval.ID, approval.ReleaseID, approval.Reviewer, string(approval.Decision),
		approval.Comment, formatTime(approval.CreatedAt))
	return err
}

// ListApprovalsByRelease 查询某个发布的全部审批。
func (s *SQLiteStore) ListApprovalsByRelease(ctx context.Context, releaseID string) ([]*domain.Approval, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.QueryContext(ctx, `SELECT id, release_id, reviewer, decision, comment, created_at
		FROM approvals WHERE release_id = ? ORDER BY created_at`, releaseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var approvals []*domain.Approval
	for rows.Next() {
		var a domain.Approval
		var decision string
		var createdAt string
		if err := rows.Scan(&a.ID, &a.ReleaseID, &a.Reviewer, &decision, &a.Comment, &createdAt); err != nil {
			return nil, err
		}
		a.Decision = domain.Decision(decision)
		a.CreatedAt = parseTime(createdAt)
		approvals = append(approvals, &a)
	}
	return approvals, rows.Err()
}

// ReviewerDecided 判断某评审人是否已对该发布给出结论。
func (s *SQLiteStore) ReviewerDecided(ctx context.Context, releaseID, reviewer string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var count int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM approvals WHERE release_id = ? AND reviewer = ?`, releaseID, reviewer).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

// UpsertPolicy 创建或更新一条策略。
func (s *SQLiteStore) UpsertPolicy(ctx context.Context, policy *domain.Policy) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	params, err := json.Marshal(policy.Parameters)
	if err != nil {
		return fmt.Errorf("序列化策略参数失败: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO policies (id, name, kind, parameters, enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			kind = excluded.kind,
			parameters = excluded.parameters,
			enabled = excluded.enabled,
			updated_at = excluded.updated_at`,
		policy.ID, policy.Name, string(policy.Kind), string(params),
		boolToInt(policy.Enabled), formatTime(policy.CreatedAt), formatTime(policy.UpdatedAt))
	return err
}

// GetPolicy 按 ID 查询策略。
func (s *SQLiteStore) GetPolicy(ctx context.Context, id string) (*domain.Policy, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	row := s.db.QueryRowContext(ctx, `SELECT id, name, kind, parameters, enabled, created_at, updated_at
		FROM policies WHERE id = ?`, id)
	return scanPolicy(row)
}

// ListPolicies 查询全部策略。
func (s *SQLiteStore) ListPolicies(ctx context.Context) ([]*domain.Policy, error) {
	return s.listPolicies(ctx, "")
}

// ListEnabledPolicies 查询全部启用的策略。
func (s *SQLiteStore) ListEnabledPolicies(ctx context.Context) ([]*domain.Policy, error) {
	return s.listPolicies(ctx, "WHERE enabled = 1")
}

func (s *SQLiteStore) listPolicies(ctx context.Context, where string) ([]*domain.Policy, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, kind, parameters, enabled, created_at, updated_at
		FROM policies `+where+` ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var policies []*domain.Policy
	for rows.Next() {
		var p domain.Policy
		var kind string
		var params string
		var enabled int
		var createdAt string
		var updatedAt string
		if err := rows.Scan(&p.ID, &p.Name, &kind, &params, &enabled, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(params), &p.Parameters); err != nil {
			return nil, fmt.Errorf("解析策略参数失败: %w", err)
		}
		p.Kind = domain.PolicyKind(kind)
		p.Enabled = enabled == 1
		p.CreatedAt = parseTime(createdAt)
		p.UpdatedAt = parseTime(updatedAt)
		policies = append(policies, &p)
	}
	return policies, rows.Err()
}

// AppendAudit 追加一条审计事件。
func (s *SQLiteStore) AppendAudit(ctx context.Context, event domain.AuditEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO audit_events (id, release_id, actor, action, detail, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		event.ID, event.ReleaseID, event.Actor, event.Action, event.Detail, formatTime(event.CreatedAt))
	return err
}

// ListAuditByRelease 查询某个发布的审计事件序列。
func (s *SQLiteStore) ListAuditByRelease(ctx context.Context, releaseID string) ([]domain.AuditEvent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.QueryContext(ctx, `SELECT id, release_id, actor, action, detail, created_at
		FROM audit_events WHERE release_id = ? ORDER BY created_at`, releaseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.AuditEvent
	for rows.Next() {
		var ev domain.AuditEvent
		var createdAt string
		if err := rows.Scan(&ev.ID, &ev.ReleaseID, &ev.Actor, &ev.Action, &ev.Detail, &createdAt); err != nil {
			return nil, err
		}
		ev.CreatedAt = parseTime(createdAt)
		events = append(events, ev)
	}
	return events, rows.Err()
}

// AddSignoff 新增一条检查清单确认记录。
func (s *SQLiteStore) AddSignoff(ctx context.Context, signoff *domain.Signoff) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO signoffs (release_id, item, by_whom, signed_at)
		VALUES (?, ?, ?, ?)`,
		signoff.ReleaseID, signoff.Item, signoff.By, formatTime(signoff.At))
	return err
}

// ListSignoffsByRelease 查询某个发布的全部检查清单确认记录。
func (s *SQLiteStore) ListSignoffsByRelease(ctx context.Context, releaseID string) ([]domain.Signoff, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.db.QueryContext(ctx, `SELECT release_id, item, by_whom, signed_at
		FROM signoffs WHERE release_id = ? ORDER BY signed_at`, releaseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var signoffs []domain.Signoff
	for rows.Next() {
		var item domain.Signoff
		var signedAt string
		if err := rows.Scan(&item.ReleaseID, &item.Item, &item.By, &signedAt); err != nil {
			return nil, err
		}
		item.At = parseTime(signedAt)
		signoffs = append(signoffs, item)
	}
	return signoffs, rows.Err()
}

// ---- 内部辅助 ----

type rowScanner interface {
	Scan(dest ...any) error
}

func scanRelease(scanner rowScanner) (*domain.Release, error) {
	var r domain.Release
	var status string
	var windowStart string
	var windowEnd string
	var createdAt string
	var updatedAt string
	if err := scanner.Scan(&r.ID, &r.Name, &r.Version, &r.Project, &r.Description,
		&r.Owner, &status, &windowStart, &windowEnd, &createdAt, &updatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	r.Status = domain.Status(status)
	r.WindowStart = parseTime(windowStart)
	r.WindowEnd = parseTime(windowEnd)
	r.CreatedAt = parseTime(createdAt)
	r.UpdatedAt = parseTime(updatedAt)
	return &r, nil
}

func scanPolicy(scanner rowScanner) (*domain.Policy, error) {
	var p domain.Policy
	var kind string
	var params string
	var enabled int
	var createdAt string
	var updatedAt string
	if err := scanner.Scan(&p.ID, &p.Name, &kind, &params, &enabled, &createdAt, &updatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	if err := json.Unmarshal([]byte(params), &p.Parameters); err != nil {
		return nil, fmt.Errorf("解析策略参数失败: %w", err)
	}
	p.Kind = domain.PolicyKind(kind)
	p.Enabled = enabled == 1
	p.CreatedAt = parseTime(createdAt)
	p.UpdatedAt = parseTime(updatedAt)
	return &p, nil
}

func formatTime(t time.Time) string {
	return t.UTC().Format(timeLayout)
}

func parseTime(value string) time.Time {
	t, err := time.Parse(timeLayout, value)
	if err != nil {
		return time.Time{}
	}
	return t
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func joinConditions(conditions []string) string {
	result := conditions[0]
	for _, condition := range conditions[1:] {
		result += " AND " + condition
	}
	return result
}

func requireAffected(result sql.Result) error {
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return domain.ErrNotFound
	}
	return nil
}
