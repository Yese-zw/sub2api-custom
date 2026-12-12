package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

// provenanceSyncLockKey is the pg advisory lock id guarding the upstream sync
// so only one replica pulls records at a time.
const provenanceSyncLockKey int64 = 0x70726f76656e // "proven"

const provenanceUpsertBatch = 200

type provenanceRequestRepository struct {
	db *sql.DB
}

// NewProvenanceRequestRepository builds the SQL-backed repository.
func NewProvenanceRequestRepository(db *sql.DB) service.ProvenanceRequestRepository {
	return &provenanceRequestRepository{db: db}
}

const provenanceRecordColumns = `upstream_id, source, request_id, at, model, input_tokens, output_tokens,
cache_write_tokens, cache_read_tokens, duration_ms, account_label, masked_email`

func (r *provenanceRequestRepository) UpsertRecords(ctx context.Context, records []service.ProvenanceRequestRecord) error {
	for start := 0; start < len(records); start += provenanceUpsertBatch {
		end := start + provenanceUpsertBatch
		if end > len(records) {
			end = len(records)
		}
		batch := records[start:end]
		var sb strings.Builder
		sb.WriteString(`INSERT INTO provenance_requests (` + provenanceRecordColumns + `, synced_at) VALUES `)
		args := make([]any, 0, len(batch)*12)
		for i, rec := range batch {
			if i > 0 {
				sb.WriteString(",")
			}
			base := i * 12
			fmt.Fprintf(&sb, "($%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,NOW())",
				base+1, base+2, base+3, base+4, base+5, base+6, base+7, base+8, base+9, base+10, base+11, base+12)
			args = append(args, rec.UpstreamID, rec.Source, rec.RequestID, rec.At, rec.Model,
				rec.InputTokens, rec.OutputTokens, rec.CacheWriteTokens, rec.CacheReadTokens,
				rec.DurationMs, rec.AccountLabel, rec.MaskedEmail)
		}
		sb.WriteString(` ON CONFLICT (upstream_id) DO UPDATE SET
source = EXCLUDED.source, request_id = EXCLUDED.request_id, at = EXCLUDED.at, model = EXCLUDED.model,
input_tokens = EXCLUDED.input_tokens, output_tokens = EXCLUDED.output_tokens,
cache_write_tokens = EXCLUDED.cache_write_tokens, cache_read_tokens = EXCLUDED.cache_read_tokens,
duration_ms = EXCLUDED.duration_ms, account_label = EXCLUDED.account_label,
masked_email = EXCLUDED.masked_email, synced_at = NOW()`)
		if _, err := r.db.ExecContext(ctx, sb.String(), args...); err != nil {
			return err
		}
	}
	return nil
}

func (r *provenanceRequestRepository) FindByRequestIDs(ctx context.Context, requestIDs []string) ([]service.ProvenanceRequestRecord, error) {
	if len(requestIDs) == 0 {
		return nil, nil
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+provenanceRecordColumns+` FROM provenance_requests WHERE request_id = ANY($1)`,
		pq.Array(requestIDs))
	if err != nil {
		return nil, err
	}
	return scanProvenanceRecords(rows)
}

func (r *provenanceRequestRepository) FindByFingerprints(ctx context.Context, from, to time.Time, fps []service.ProvenanceFingerprint) ([]service.ProvenanceRequestRecord, error) {
	if len(fps) == 0 {
		return nil, nil
	}
	in := make([]int64, len(fps))
	out := make([]int64, len(fps))
	cw := make([]int64, len(fps))
	cr := make([]int64, len(fps))
	for i, fp := range fps {
		in[i], out[i], cw[i], cr[i] = fp.InputTokens, fp.OutputTokens, fp.CacheWriteTokens, fp.CacheReadTokens
	}
	rows, err := r.db.QueryContext(ctx, `SELECT `+provenanceRecordColumns+`
FROM provenance_requests
WHERE at BETWEEN $1 AND $2
  AND (input_tokens, output_tokens, cache_write_tokens, cache_read_tokens) IN (
    SELECT * FROM unnest($3::bigint[], $4::bigint[], $5::bigint[], $6::bigint[])
  )`, from, to, pq.Array(in), pq.Array(out), pq.Array(cw), pq.Array(cr))
	if err != nil {
		return nil, err
	}
	return scanProvenanceRecords(rows)
}

func scanProvenanceRecords(rows *sql.Rows) ([]service.ProvenanceRequestRecord, error) {
	defer func() { _ = rows.Close() }()
	var out []service.ProvenanceRequestRecord
	for rows.Next() {
		var rec service.ProvenanceRequestRecord
		if err := rows.Scan(&rec.UpstreamID, &rec.Source, &rec.RequestID, &rec.At, &rec.Model,
			&rec.InputTokens, &rec.OutputTokens, &rec.CacheWriteTokens, &rec.CacheReadTokens,
			&rec.DurationMs, &rec.AccountLabel, &rec.MaskedEmail); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

func (r *provenanceRequestRepository) ListSyncStates(ctx context.Context) ([]service.ProvenanceSyncState, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT source, watermark, as_of, available_from, last_synced_at, last_error FROM provenance_sync_state`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []service.ProvenanceSyncState
	for rows.Next() {
		var st service.ProvenanceSyncState
		var watermark, asOf, availableFrom, lastSynced sql.NullTime
		if err := rows.Scan(&st.Source, &watermark, &asOf, &availableFrom, &lastSynced, &st.LastError); err != nil {
			return nil, err
		}
		st.Watermark = nullTimePtr(watermark)
		st.AsOf = nullTimePtr(asOf)
		st.AvailableFrom = nullTimePtr(availableFrom)
		st.LastSyncedAt = nullTimePtr(lastSynced)
		out = append(out, st)
	}
	return out, rows.Err()
}

func (r *provenanceRequestRepository) SaveSyncState(ctx context.Context, st service.ProvenanceSyncState) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO provenance_sync_state
(source, watermark, as_of, available_from, last_synced_at, last_error)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (source) DO UPDATE SET watermark = EXCLUDED.watermark, as_of = EXCLUDED.as_of,
available_from = EXCLUDED.available_from, last_synced_at = EXCLUDED.last_synced_at,
last_error = EXCLUDED.last_error`,
		st.Source, st.Watermark, st.AsOf, st.AvailableFrom, st.LastSyncedAt, st.LastError)
	return err
}

func (r *provenanceRequestRepository) DeleteBefore(ctx context.Context, before time.Time) (int64, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM provenance_requests WHERE at < $1`, before)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *provenanceRequestRepository) WithSyncLock(ctx context.Context, fn func(ctx context.Context) error) (bool, error) {
	conn, err := r.db.Conn(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = conn.Close() }()
	var locked bool
	if err := conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock($1)`, provenanceSyncLockKey).Scan(&locked); err != nil {
		return false, err
	}
	if !locked {
		return false, nil
	}
	defer func() {
		_, _ = conn.ExecContext(context.Background(), `SELECT pg_advisory_unlock($1)`, provenanceSyncLockKey)
	}()
	return true, fn(ctx)
}

func nullTimePtr(t sql.NullTime) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}
