package monitoring

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"codedock/backend/internal/store"
)

type postgresTrafficRepository struct {
	db      *sql.DB
	queries *store.Queries
}

func NewTrafficRepository(db *sql.DB) TrafficRepository {
	return &postgresTrafficRepository{db: db, queries: store.New(db)}
}

func bucketKey(sample TrafficSample) string {
	parsed, err := time.Parse(time.RFC3339, sample.Time)
	if err != nil {
		parsed = time.Now().UTC()
	}
	return parsed.UTC().Truncate(time.Minute).Format("2006-01-02T15:04")
}

func dayKey(sample TrafficSample) string {
	parsed, err := time.Parse(time.RFC3339, sample.Time)
	if err != nil {
		parsed = time.Now().UTC()
	}
	return parsed.UTC().Format("2006-01-02")
}

func (r *postgresTrafficRepository) RecordBatch(ctx context.Context, samples []TrafficSample) error {
	if len(samples) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	q := r.queries.WithTx(tx)
	for _, sample := range samples {
		if err := q.UpsertTrafficBucket(ctx, store.UpsertTrafficBucketParams{
			BucketMinute: bucketKey(sample),
			ProjectID:    sample.ProjectID,
			Domain:       sample.Domain,
			Path:         sample.Path,
			Status:       int32(sample.Status),
			Bytes:        int32(sample.Bytes),
			DurationMs:   int32(sample.DurationMs),
		}); err != nil {
			return fmt.Errorf("record traffic bucket: %w", err)
		}
		if sample.ClientIP != "" {
			if err := q.UpsertTrafficVisitor(ctx, store.UpsertTrafficVisitorParams{
				Day:       dayKey(sample),
				ProjectID: sample.ProjectID,
				Ip:        sample.ClientIP,
				Country:   sample.Country,
				Bytes:     int32(sample.Bytes),
			}); err != nil {
				return fmt.Errorf("record traffic visitor: %w", err)
			}
		}
	}
	return tx.Commit()
}

func (r *postgresTrafficRepository) Summary(ctx context.Context, projectID, domain, from, to string) (*AnalyticsSummary, error) {
	row, err := r.queries.GetTrafficSummary(ctx, store.GetTrafficSummaryParams{
		ProjectID: projectID,
		Column2:   domain,
		Column3:   from,
		Column4:   to,
	})
	if err != nil {
		return nil, fmt.Errorf("traffic summary: %w", err)
	}
	summary := &AnalyticsSummary{
		ProjectID: projectID,
		From:      from,
		To:        to,
		Requests:  int(row.TotalRequests),
		Bytes:     row.TotalBytes,
	}
	if row.TotalRequests > 0 {
		summary.ErrorRate = float64(row.ErrorRequests) / float64(row.TotalRequests)
		summary.AvgDurationMs = float64(row.TotalDurationMs) / float64(row.TotalRequests)
	}
	return summary, nil
}

func (r *postgresTrafficRepository) Overview(ctx context.Context, projectID, domain, from, to, stepMinutes string) (*AnalyticsOverview, error) {
	overview := &AnalyticsOverview{ProjectID: projectID, From: from, To: to}
	seriesRows, err := r.queries.GetTrafficSeries(ctx, store.GetTrafficSeriesParams{
		ProjectID: projectID,
		Column2:   domain,
		Column3:   from,
		Column4:   to,
	})
	if err != nil {
		return nil, fmt.Errorf("traffic series: %w", err)
	}
	raw := make(map[string]*AnalyticsSeriesPoint, len(seriesRows))
	order := make([]string, 0, len(seriesRows))
	for _, row := range seriesRows {
		raw[row.BucketMinute] = &AnalyticsSeriesPoint{
			Time:     row.BucketMinute,
			Requests: int(row.Requests),
			Bytes:    row.Bytes,
			Errors:   int(row.Errors),
		}
		order = append(order, row.BucketMinute)
	}
	overview.Series = downsampleSeries(raw, order, stepMinutes)
	statusRows, err := r.queries.GetTrafficStatusBreakdown(ctx, store.GetTrafficStatusBreakdownParams{
		ProjectID: projectID,
		Column2:   domain,
		Column3:   from,
		Column4:   to,
	})
	if err != nil {
		return nil, fmt.Errorf("traffic statuses: %w", err)
	}
	for _, row := range statusRows {
		overview.Statuses = append(overview.Statuses, AnalyticsStatusBreakdown{
			Status:   int(row.Status),
			Requests: int(row.Requests),
		})
	}
	pathRows, err := r.queries.GetTrafficTopPaths(ctx, store.GetTrafficTopPathsParams{
		ProjectID: projectID,
		Column2:   domain,
		Column3:   from,
		Column4:   to,
	})
	if err != nil {
		return nil, fmt.Errorf("traffic paths: %w", err)
	}
	for _, row := range pathRows {
		overview.TopPaths = append(overview.TopPaths, AnalyticsTopPath{
			Path:     row.Path,
			Requests: int(row.Requests),
			Bytes:    row.Bytes,
		})
	}
	return overview, nil
}

func (r *postgresTrafficRepository) Geo(ctx context.Context, projectID, from, to string) (*AnalyticsGeo, error) {
	geo := &AnalyticsGeo{ProjectID: projectID, From: from, To: to}
	rows, err := r.queries.GetTrafficGeo(ctx, store.GetTrafficGeoParams{
		ProjectID: projectID,
		Day:       dayBound(from),
		Day_2:     dayBound(to),
	})
	if err != nil {
		return nil, fmt.Errorf("traffic geo: %w", err)
	}
	for _, row := range rows {
		geo.Countries = append(geo.Countries, AnalyticsGeoEntry{
			Country:  row.Country,
			Requests: int(row.Requests),
			Visitors: int(row.Visitors),
			Bytes:    row.Bytes,
		})
	}
	return geo, nil
}

func (r *postgresTrafficRepository) PathsEnabled(ctx context.Context, projectID string) (bool, error) {
	enabled, err := r.queries.GetTrafficPathsEnabled(ctx, projectID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("paths toggle: %w", err)
	}
	return enabled != 0, nil
}

func (r *postgresTrafficRepository) SetPathsEnabled(ctx context.Context, projectID string, enabled bool) error {
	var value int32
	if enabled {
		value = 1
	}
	if err := r.queries.UpsertTrafficPathsEnabled(ctx, store.UpsertTrafficPathsEnabledParams{
		ProjectID: projectID,
		Enabled:   value,
	}); err != nil {
		return fmt.Errorf("save paths toggle: %w", err)
	}
	return nil
}

func (r *postgresTrafficRepository) RetentionCutoff(days int) string {
	return time.Now().UTC().AddDate(0, 0, -days).Format("2006-01-02T15:04")
}

func (r *postgresTrafficRepository) DeleteBefore(ctx context.Context, cutoff string) error {
	if err := r.queries.DeleteTrafficBucketsBefore(ctx, cutoff); err != nil {
		return fmt.Errorf("retire traffic buckets: %w", err)
	}
	day := cutoff
	if len(cutoff) >= 10 {
		day = cutoff[:10]
	}
	if err := r.queries.DeleteTrafficVisitorsBefore(ctx, day); err != nil {
		return fmt.Errorf("retire traffic visitors: %w", err)
	}
	return nil
}

func dayBound(value string) string {
	if len(value) >= 10 {
		return value[:10]
	}
	if value == "" {
		return "0000-00-00"
	}
	return value
}

func downsampleSeries(raw map[string]*AnalyticsSeriesPoint, order []string, step string) []AnalyticsSeriesPoint {
	if step == "" || step == "1" {
		series := make([]AnalyticsSeriesPoint, 0, len(order))
		for _, minute := range order {
			series = append(series, *raw[minute])
		}
		return series
	}
	var width int
	_, _ = fmt.Sscanf(step, "%d", &width)
	if width <= 1 {
		width = 5
	}
	var series []AnalyticsSeriesPoint
	var current *AnalyticsSeriesPoint
	count := 0
	for _, minute := range order {
		if current == nil {
			current = &AnalyticsSeriesPoint{Time: minute}
		}
		point := raw[minute]
		current.Requests += point.Requests
		current.Bytes += point.Bytes
		current.Errors += point.Errors
		count++
		if count >= width {
			series = append(series, *current)
			current = nil
			count = 0
		}
	}
	if current != nil {
		series = append(series, *current)
	}
	return series
}
