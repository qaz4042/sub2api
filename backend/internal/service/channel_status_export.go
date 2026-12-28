package service

import (
	"context"
	"fmt"
	"slices"
	"time"
)

type ChannelStatusSnapshot struct {
	UpdatedAt time.Time            `json:"updated_at"`
	Channels  []ChannelStatusEntry `json:"channels"`
}

type ChannelStatusEntry struct {
	Model              string               `json:"model"`
	Status             *string              `json:"status"`
	CheckedAt          *time.Time           `json:"checked_at"`
	LatencyMs          *int                 `json:"latency_ms"`
	Availability7d     *float64             `json:"availability_7d"`
	Samples            int                  `json:"samples"`
	ProbeMaxAgeSeconds int                  `json:"probe_max_age_seconds"`
	History            []ChannelStatusProbe `json:"history"`
}

type ChannelStatusProbe struct {
	Status    string    `json:"status"`
	CheckedAt time.Time `json:"checked_at"`
	LatencyMs *int      `json:"latency_ms"`
}

func (s *ChannelMonitorService) ExportChannelStatus(ctx context.Context, allowed map[int64]struct{}, group string) (*ChannelStatusSnapshot, error) {
	monitors, err := s.repo.ListEnabled(ctx)
	if err != nil {
		return nil, err
	}
	monitors = slices.DeleteFunc(monitors, func(m *ChannelMonitor) bool {
		_, included := allowed[m.ID]
		if group != "" {
			included = m.GroupName == group
		}
		return !included || m.PrimaryModel == "" || m.CheckMode == MonitorCheckModeQuota
	})
	snapshot := &ChannelStatusSnapshot{UpdatedAt: time.Now().UTC(), Channels: make([]ChannelStatusEntry, 0, len(monitors))}
	if len(monitors) > 0 {
		ids, primary, _ := collectMonitorIndexes(monitors)
		history, err := s.repo.ListHistoryForMonitorsSince(ctx, ids, primary, snapshot.UpdatedAt.Add(-24*time.Hour))
		if err != nil {
			return nil, fmt.Errorf("load recent probes: %w", err)
		}
		availability, err := s.repo.ComputeAvailabilityForMonitors(ctx, ids, monitorAvailability7Days)
		if err != nil {
			return nil, fmt.Errorf("load availability: %w", err)
		}
		for _, monitor := range monitors {
			channel := ChannelStatusEntry{
				Model: monitor.PrimaryModel, ProbeMaxAgeSeconds: max(300, 3*monitor.IntervalSeconds),
				History: []ChannelStatusProbe{},
			}
			probes := history[monitor.ID]
			if len(probes) > 0 {
				latest := probes[0]
				checkedAt := latest.CheckedAt.UTC()
				channel.CheckedAt, channel.Status, channel.LatencyMs = &checkedAt, &latest.Status, latest.LatencyMs
				for i := len(probes) - 1; i >= 0; i-- {
					probe := probes[i]
					channel.History = append(channel.History, ChannelStatusProbe{Status: probe.Status, CheckedAt: probe.CheckedAt.UTC(), LatencyMs: probe.LatencyMs})
				}
			}
			if stat := indexAvailabilityByModel(availability[monitor.ID])[monitor.PrimaryModel]; stat != nil && stat.TotalChecks > 0 {
				channel.Samples, channel.Availability7d = stat.TotalChecks, &stat.AvailabilityPct
			}
			snapshot.Channels = append(snapshot.Channels, channel)
		}
	}
	return snapshot, nil
}
