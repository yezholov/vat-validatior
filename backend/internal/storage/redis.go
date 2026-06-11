package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/yezholov/vat-validatior/backend/internal/models"
)

type RedisStore struct {
	client *redis.Client
	ttl    time.Duration
}

const sessionHistoryTTL = 30 * 24 * time.Hour

const (
	viesStateStatusKey = "vies:state:status"
	viesStateStreakKey = "vies:state:success_streak"
	viesStateTTL       = 30 * time.Minute
	VIESStateHealthy   = "healthy"
	VIESStateOutage    = "outage"
)

func NewRedisStore(client *redis.Client, ttl time.Duration) *RedisStore {
	return &RedisStore{
		client: client,
		ttl:    ttl,
	}
}

func (s *RedisStore) GetVAT(ctx context.Context, fullVatNumber string) (*models.VATResponse, error) {
	key := fmt.Sprintf("vat:%s", fullVatNumber)
	val, err := s.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil // Cache miss
	}
	if err != nil {
		return nil, fmt.Errorf("redis get error: %w", err)
	}

	var resp models.VATResponse
	if err := json.Unmarshal([]byte(val), &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cached vat: %w", err)
	}

	return &resp, nil
}

func (s *RedisStore) SetVAT(ctx context.Context, fullVatNumber string, resp *models.VATResponse) error {
	key := fmt.Sprintf("vat:%s", fullVatNumber)
	data, err := json.Marshal(resp)
	if err != nil {
		return fmt.Errorf("failed to marshal vat response: %w", err)
	}

	if err := s.client.Set(ctx, key, data, s.ttl).Err(); err != nil {
		return fmt.Errorf("redis set error: %w", err)
	}

	return nil
}

func (s *RedisStore) AddSessionVATHistory(ctx context.Context, sessionID, fullVatNumber string) error {
	key := fmt.Sprintf("session:%s:history", sessionID)

	pipe := s.client.TxPipeline()
	pipe.LRem(ctx, key, 0, fullVatNumber)
	pipe.LPush(ctx, key, fullVatNumber)
	pipe.LTrim(ctx, key, 0, 99)
	pipe.Expire(ctx, key, sessionHistoryTTL)

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("failed to update session history: %w", err)
	}

	return nil
}

func (s *RedisStore) GetSessionVATHistory(ctx context.Context, sessionID string) ([]string, error) {
	key := fmt.Sprintf("session:%s:history", sessionID)

	values, err := s.client.LRange(ctx, key, 0, 99).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to read session history: %w", err)
	}

	return values, nil
}

func (s *RedisStore) GetSessionVATDetails(ctx context.Context, sessionID string) ([]models.VATResponse, error) {
	vats, err := s.GetSessionVATHistory(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	return s.loadVATDetailsConcurrently(ctx, vats)
}

func (s *RedisStore) loadVATDetailsConcurrently(ctx context.Context, vats []string) ([]models.VATResponse, error) {
	if len(vats) == 0 {
		return []models.VATResponse{}, nil
	}

	history := make([]models.VATResponse, len(vats))
	errCh := make(chan error, len(vats))
	var wg sync.WaitGroup

	for idx, fullVAT := range vats {
		wg.Add(1)
		go func(i int, vat string) {
			defer wg.Done()

			item, err := s.GetVAT(ctx, vat)
			if err != nil {
				errCh <- fmt.Errorf("failed to get vat %s: %w", vat, err)
				return
			}

			if item == nil {
				history[i] = models.VATResponse{VATNumber: vat}
				return
			}

			history[i] = *item
		}(idx, fullVAT)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		if err != nil {
			return nil, err
		}
	}

	return history, nil
}

func (s *RedisStore) GetVIESState(ctx context.Context) (string, error) {
	state, err := s.client.Get(ctx, viesStateStatusKey).Result()
	if err == redis.Nil {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("failed to get vies state: %w", err)
	}
	return state, nil
}

func (s *RedisStore) MarkVIESOutage(ctx context.Context) error {
	pipe := s.client.TxPipeline()
	pipe.Set(ctx, viesStateStatusKey, VIESStateOutage, viesStateTTL)
	pipe.Set(ctx, viesStateStreakKey, 0, viesStateTTL)
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("failed to mark vies outage: %w", err)
	}
	return nil
}

func (s *RedisStore) MarkVIESSuccess(ctx context.Context, threshold int64) (string, error) {
	currentState, err := s.GetVIESState(ctx)
	if err != nil {
		return "", err
	}

	streak, err := s.client.Incr(ctx, viesStateStreakKey).Result()
	if err != nil {
		return "", fmt.Errorf("failed to increment vies success streak: %w", err)
	}
	if err := s.client.Expire(ctx, viesStateStreakKey, viesStateTTL).Err(); err != nil {
		return "", fmt.Errorf("failed to set vies streak ttl: %w", err)
	}

	nextState := VIESStateHealthy
	if currentState == VIESStateOutage && streak < threshold {
		nextState = VIESStateOutage
	}

	if err := s.client.Set(ctx, viesStateStatusKey, nextState, viesStateTTL).Err(); err != nil {
		return "", fmt.Errorf("failed to set vies state: %w", err)
	}

	return nextState, nil
}

func (s *RedisStore) SetAdminMagic(ctx context.Context, email, uuid string, ttl time.Duration) error {
	key := fmt.Sprintf("admin_magic:%s", email)
	entry := models.AdminMagicEntry{
		UUID: uuid,
	}
	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("failed to marshal admin magic entry: %w", err)
	}
	if err := s.client.Set(ctx, key, data, ttl).Err(); err != nil {
		return fmt.Errorf("failed to set admin magic entry: %w", err)
	}
	return nil
}

func (s *RedisStore) GetAdminMagic(ctx context.Context, email string) (*models.AdminMagicEntry, error) {
	key := fmt.Sprintf("admin_magic:%s", email)
	val, err := s.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get admin magic entry: %w", err)
	}

	var entry models.AdminMagicEntry
	if err := json.Unmarshal([]byte(val), &entry); err != nil {
		return nil, fmt.Errorf("failed to unmarshal admin magic entry: %w", err)
	}
	return &entry, nil
}

func (s *RedisStore) DeleteAdminMagic(ctx context.Context, email string) error {
	key := fmt.Sprintf("admin_magic:%s", email)
	if err := s.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete admin magic entry: %w", err)
	}
	return nil
}

func (s *RedisStore) SetAdminSession(ctx context.Context, uuid, email string, ttl time.Duration) error {
	key := fmt.Sprintf("admin_session:%s", uuid)
	if err := s.client.Set(ctx, key, email, ttl).Err(); err != nil {
		return fmt.Errorf("failed to set admin session: %w", err)
	}
	return nil
}

func (s *RedisStore) GetAdminSession(ctx context.Context, uuid string) (string, error) {
	key := fmt.Sprintf("admin_session:%s", uuid)
	email, err := s.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("failed to get admin session: %w", err)
	}
	return email, nil
}

func (s *RedisStore) RefreshAdminSessionTTL(ctx context.Context, uuid string, ttl time.Duration) error {
	key := fmt.Sprintf("admin_session:%s", uuid)
	if err := s.client.Expire(ctx, key, ttl).Err(); err != nil {
		return fmt.Errorf("failed to refresh admin session ttl: %w", err)
	}
	return nil
}

func (s *RedisStore) FindAdminSessionUUIDByEmail(ctx context.Context, email string) (string, error) {
	var cursor uint64
	for {
		keys, nextCursor, err := s.client.Scan(ctx, cursor, "admin_session:*", 100).Result()
		if err != nil {
			return "", fmt.Errorf("failed to scan admin sessions: %w", err)
		}

		for _, key := range keys {
			sessionEmail, getErr := s.client.Get(ctx, key).Result()
			if getErr == redis.Nil {
				continue
			}
			if getErr != nil {
				return "", fmt.Errorf("failed to read admin session key %s: %w", key, getErr)
			}
			if sessionEmail == email {
				return key[len("admin_session:"):], nil
			}
		}

		if nextCursor == 0 {
			break
		}
		cursor = nextCursor
	}

	return "", nil
}
