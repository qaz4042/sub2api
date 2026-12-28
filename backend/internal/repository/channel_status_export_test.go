package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestChannelStatusHistoryUsesTimeWindow(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	since := time.Now().UTC().Add(-24 * time.Hour)
	rows := sqlmock.NewRows([]string{"monitor_id", "status", "latency_ms", "checked_at"})
	for i := 0; i < 144; i++ {
		rows.AddRow(13, "operational", 1000, since.Add(time.Duration(144-i)*10*time.Minute))
	}
	mock.ExpectQuery(`(?s)JOIN targets t ON t.monitor_id = h.monitor_id AND t.model = h.model\s+WHERE h.checked_at >= \$3\s+ORDER BY h.monitor_id, h.checked_at DESC`).
		WithArgs(pq.Array([]int64{13}), pq.Array([]string{"gpt-sol"}), since).
		WillReturnRows(rows)
	repo := &channelMonitorRepository{db: db}
	history, err := repo.ListHistoryForMonitorsSince(context.Background(), []int64{13}, map[int64]string{13: "gpt-sol"}, since)
	require.NoError(t, err)
	require.Len(t, history[13], 144)
	require.Equal(t, 1000, *history[13][0].LatencyMs)
	require.NoError(t, mock.ExpectationsWereMet())
}
