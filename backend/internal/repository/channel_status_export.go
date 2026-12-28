package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/lib/pq"
)

// ListHistoryForMonitorsSince exports the same time window for every primary model.
func (r *channelMonitorRepository) ListHistoryForMonitorsSince(ctx context.Context, ids []int64, primaryModels map[int64]string, since time.Time) (map[int64][]*service.ChannelMonitorHistoryEntry, error) {
	out := make(map[int64][]*service.ChannelMonitorHistoryEntry, len(ids))
	pairIDs, pairModels := buildMonitorModelPairs(ids, primaryModels)
	if len(pairIDs) == 0 {
		return out, nil
	}
	const query = `
		WITH targets AS (
		    SELECT unnest($1::bigint[]) AS monitor_id, unnest($2::text[]) AS model
		)
		SELECT h.monitor_id, h.status, h.latency_ms, h.checked_at
		FROM channel_monitor_histories h
		JOIN targets t ON t.monitor_id = h.monitor_id AND t.model = h.model
		WHERE h.checked_at >= $3
		ORDER BY h.monitor_id, h.checked_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, pq.Array(pairIDs), pq.Array(pairModels), since)
	if err != nil {
		return nil, fmt.Errorf("query export history: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var monitorID int64
		var latency sql.NullInt64
		entry := &service.ChannelMonitorHistoryEntry{}
		if err := rows.Scan(&monitorID, &entry.Status, &latency, &entry.CheckedAt); err != nil {
			return nil, fmt.Errorf("scan export history: %w", err)
		}
		assignNullInt(&entry.LatencyMs, latency)
		out[monitorID] = append(out[monitorID], entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
