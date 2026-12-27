package core

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/cvhariharan/flowctl/internal/core/models"
	"github.com/cvhariharan/flowctl/internal/repo"
	"github.com/google/uuid"
)

type upcomingStore struct {
	repo.Store
	schedules  []repo.GetActiveCronSchedulesByFlowSlugsRow
	executions []repo.GetScheduledExecutionsByFlowRow
}

func (s *upcomingStore) GetActiveCronSchedulesByFlowSlugs(context.Context, repo.GetActiveCronSchedulesByFlowSlugsParams) ([]repo.GetActiveCronSchedulesByFlowSlugsRow, error) {
	return s.schedules, nil
}

func (s *upcomingStore) GetScheduledExecutionsByFlow(context.Context, repo.GetScheduledExecutionsByFlowParams) ([]repo.GetScheduledExecutionsByFlowRow, error) {
	return s.executions, nil
}

func TestGetUpcomingRuns(t *testing.T) {
	now := time.Now()
	execution := func(id string, in time.Duration) repo.GetScheduledExecutionsByFlowRow {
		return repo.GetScheduledExecutionsByFlowRow{ExecID: id, ScheduledAt: sql.NullTime{Time: now.Add(in), Valid: true}}
	}
	store := &upcomingStore{
		schedules: []repo.GetActiveCronSchedulesByFlowSlugsRow{
			{Name: "yearly", Cron: "@every 8760h", Timezone: "UTC"},
			{Name: "hourly", Cron: "@every 1h", Timezone: "Asia/Kolkata"},
			{Name: "invalid", Cron: "not a cron", Timezone: "UTC"},
			{Name: "never", Cron: "0 0 30 2 *", Timezone: "UTC"},
		},
		executions: []repo.GetScheduledExecutionsByFlowRow{
			execution("soon", 30*time.Minute),
			execution("later", 48*time.Hour),
			execution("next", 24*time.Hour),
		},
	}
	namespace := uuid.NewString()
	c := &Core{store: store, flows: map[string]models.Flow{"flow:" + namespace: {}}}

	tests := []struct {
		name          string
		limit, offset int
		want          []string
	}{
		{"first page", 2, 0, []string{"soon", "hourly"}},
		{"second page", 2, 2, []string{"next", "later"}},
		{"last page", 2, 4, []string{"yearly"}},
		{"past the end", 2, 6, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runs, pages, total, err := c.GetUpcomingRuns(context.Background(), "flow", namespace, tt.limit, tt.offset)
			if err != nil {
				t.Fatal(err)
			}
			if pages != 3 || total != 5 {
				t.Fatalf("pages=%d total=%d, want 3 and 5", pages, total)
			}
			if len(runs) != len(tt.want) {
				t.Fatalf("got %d runs %+v, want %v", len(runs), runs, tt.want)
			}
			for i, r := range runs {
				if got := r.Name + r.ExecID; got != tt.want[i] {
					t.Errorf("run %d = %q, want %q", i, got, tt.want[i])
				}
			}
		})
	}

	if _, _, _, err := c.GetUpcomingRuns(context.Background(), "missing", namespace, 2, 0); !errors.Is(err, ErrFlowNotFound) {
		t.Fatalf("error = %v, want ErrFlowNotFound", err)
	}
}
