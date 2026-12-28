package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type channelStatusRepo struct {
	ChannelMonitorRepository
	availabilityErr error
}

func (*channelStatusRepo) ListEnabled(context.Context) ([]*ChannelMonitor, error) {
	return []*ChannelMonitor{
		{ID: 3, PrimaryModel: "private"},
		{ID: 7, PrimaryModel: "quota", GroupName: "官网公开", CheckMode: MonitorCheckModeQuota},
		{ID: 13, PrimaryModel: "gpt-sol", GroupName: "官网公开", IntervalSeconds: 120},
		{ID: 14, PrimaryModel: "waiting", GroupName: "官网公开"},
	}, nil
}

func (*channelStatusRepo) ListHistoryForMonitorsSince(_ context.Context, ids []int64, _ map[int64]string, since time.Time) (map[int64][]*ChannelMonitorHistoryEntry, error) {
	if len(ids) != 2 || ids[0] != 13 || ids[1] != 14 || time.Since(since) < 24*time.Hour || time.Since(since) > 24*time.Hour+time.Minute {
		return nil, errors.New("unexpected monitor selection")
	}
	return map[int64][]*ChannelMonitorHistoryEntry{
		13: {
			{Status: "degraded", CheckedAt: time.Now().Add(-time.Minute)},
			{Status: "failed", CheckedAt: time.Now().Add(-2 * time.Minute)},
		},
	}, nil
}

func (r *channelStatusRepo) ComputeAvailabilityForMonitors(_ context.Context, _ []int64, _ int) (map[int64][]*ChannelMonitorAvailability, error) {
	return map[int64][]*ChannelMonitorAvailability{
		13: {{Model: "gpt-sol", AvailabilityPct: 50, TotalChecks: 2}},
	}, r.availabilityErr
}

func TestExportChannelStatus(t *testing.T) {
	repo := &channelStatusRepo{}
	service := &ChannelMonitorService{repo: repo}
	allowed := map[int64]struct{}{7: {}, 13: {}, 14: {}}
	snapshot, err := service.ExportChannelStatus(context.Background(), allowed, "")
	require.NoError(t, err)
	require.Len(t, snapshot.Channels, 2)
	first := snapshot.Channels[0]
	require.Equal(t, "gpt-sol", first.Model)
	require.Equal(t, "degraded", *first.Status)
	require.Equal(t, "failed", first.History[0].Status)
	require.Equal(t, 50.0, *first.Availability7d)
	require.Equal(t, 2, first.Samples)
	require.Equal(t, 360, first.ProbeMaxAgeSeconds)
	require.Nil(t, snapshot.Channels[1].Availability7d)

	repo.availabilityErr = errors.New("database unavailable")
	snapshot, err = service.ExportChannelStatus(context.Background(), allowed, "")
	require.ErrorIs(t, err, repo.availabilityErr)
	require.Nil(t, snapshot)
}

func TestExportChannelStatusByGroup(t *testing.T) {
	service := &ChannelMonitorService{repo: &channelStatusRepo{}}
	legacyIDs := map[int64]struct{}{3: {}}
	snapshot, err := service.ExportChannelStatus(context.Background(), legacyIDs, "官网公开")
	require.NoError(t, err)
	require.Len(t, snapshot.Channels, 2)
	require.Equal(t, "gpt-sol", snapshot.Channels[0].Model)
	require.Equal(t, "waiting", snapshot.Channels[1].Model)

	snapshot, err = service.ExportChannelStatus(context.Background(), legacyIDs, "不存在的分组")
	require.NoError(t, err)
	require.Empty(t, snapshot.Channels)
}
