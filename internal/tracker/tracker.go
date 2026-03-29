package tracker

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/redis-method-tracker/internal/models"
)

const (
	trackingStreamKey = "tracking:requests"
)

// Tracker defines the contract for recording method-tracking entries.
type Tracker interface {
	Record(ctx context.Context, entry *models.TrackingEntry) error
	GetEntries(ctx context.Context, count int64) ([]*models.TrackingEntry, error)
}

// redisTracker implements Tracker using Redis Streams.
type redisTracker struct {
	client *redis.Client
}

// NewTracker returns a Redis Stream-backed Tracker.
func NewTracker(client *redis.Client) Tracker {
	return &redisTracker{client: client}
}

// Record adds a tracking entry to the Redis stream.
func (t *redisTracker) Record(ctx context.Context, entry *models.TrackingEntry) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("failed to marshal tracking entry: %w", err)
	}

	err = t.client.XAdd(ctx, &redis.XAddArgs{
		Stream: trackingStreamKey,
		MaxLen: 10000, // cap the stream to prevent unbounded growth
		Approx: true,
		Values: map[string]interface{}{
			"data": string(data),
		},
	}).Err()
	if err != nil {
		return fmt.Errorf("failed to add tracking entry to redis stream: %w", err)
	}

	return nil
}

// GetEntries retrieves the most recent tracking entries from the Redis stream.
func (t *redisTracker) GetEntries(ctx context.Context, count int64) ([]*models.TrackingEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	msgs, err := t.client.XRevRangeN(ctx, trackingStreamKey, "+", "-", count).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to read tracking entries: %w", err)
	}

	entries := make([]*models.TrackingEntry, 0, len(msgs))
	for _, msg := range msgs {
		raw, ok := msg.Values["data"].(string)
		if !ok {
			continue
		}
		var entry models.TrackingEntry
		if err := json.Unmarshal([]byte(raw), &entry); err != nil {
			continue
		}
		entries = append(entries, &entry)
	}

	return entries, nil
}
