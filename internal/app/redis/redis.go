package redis

import (
	"backend-go/internal/logging"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

func NewRedisClient() *redis.Client {
	host := GetEnv("REDIS_HOST", "localhost")
	port := GetEnv("REDIS_PORT", "6379")
	password := os.Getenv("REDIS_PASSWORD")
	dbStr := GetEnv("REDIS_DB", "0")

	db, err := strconv.Atoi(dbStr)
	if err != nil {
		db = 0
	}

	return redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", host, port),
		Password: password,
		DB:       db,
	})
}

func GetEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return fallback
}

func logOp(op, target, status string, start time.Time, err error) {
	dur := time.Since(start).Round(time.Microsecond)
	if err != nil {
		logging.Redis.Errorf("✗ %s %q %s in %s: %v", op, target, status, dur, err)
		return
	}
	if strings.Contains(status, "MISS") {
		logging.Redis.Warnf("! %s %q %s in %s", op, target, status, dur)
		return
	}
	logging.Redis.Successf("✓ %s %q %s in %s", op, target, status, dur)
}

func Set[T any](ctx context.Context, rdb *redis.Client, key string, val T, ttl time.Duration) error {
	start := time.Now()
	raw, err := json.Marshal(val)
	if err != nil {
		logOp("SET", key, "MARSHAL_ERR", start, err)
		return fmt.Errorf("Failed marshaling cache value: %w", err)
	}

	if err := rdb.Set(ctx, key, raw, ttl).Err(); err != nil {
		logOp("SET", key, "ERR", start, err)
		return fmt.Errorf("Failed setting cache: %w", err)
	}

	logOp("SET", key, "OK", start, nil)
	return nil
}

func Get[T any](ctx context.Context, rdb *redis.Client, key string) (T, bool, error) {
	var zero T
	start := time.Now()

	cached, err := rdb.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			logOp("GET", key, "MISS", start, nil)
			return zero, false, nil
		}
		logOp("GET", key, "ERR", start, err)
		return zero, false, fmt.Errorf("Failed reading cache: %w", err)
	}

	var result T
	if err := json.Unmarshal([]byte(cached), &result); err != nil {
		logOp("GET", key, "UNMARSHAL_ERR", start, err)
		return zero, false, fmt.Errorf("Failed unmarshaling cache value: %w", err)
	}

	logOp("GET", key, "HIT", start, nil)
	return result, true, nil
}

// Update overwrites an existing key only if it already exists, preserving its current TTL.
func Update[T any](ctx context.Context, rdb *redis.Client, key string, val T) error {
	start := time.Now()

	ttl, err := rdb.TTL(ctx, key).Result()
	if err != nil {
		logOp("UPDATE", key, "TTL_ERR", start, err)
		return fmt.Errorf("Failed checking cache TTL: %w", err)
	}
	if ttl == -2*time.Second {
		logOp("UPDATE", key, "MISS", start, nil)
		return redis.Nil
	}

	raw, err := json.Marshal(val)
	if err != nil {
		logOp("UPDATE", key, "MARSHAL_ERR", start, err)
		return fmt.Errorf("Failed marshaling cache value: %w", err)
	}

	// ttl < 0 means key exists with no expiration (-1).
	exp := ttl
	if exp < 0 {
		exp = 0
	}

	if err := rdb.Set(ctx, key, raw, exp).Err(); err != nil {
		logOp("UPDATE", key, "ERR", start, err)
		return fmt.Errorf("Failed updating cache: %w", err)
	}

	logOp("UPDATE", key, "OK", start, nil)
	return nil
}

func Delete(ctx context.Context, rdb *redis.Client, keys ...string) error {
	start := time.Now()
	if len(keys) == 0 {
		return nil
	}

	deleted, err := rdb.Del(ctx, keys...).Result()
	if err != nil {
		logOp("DEL", fmt.Sprintf("%v", keys), "ERR", start, err)
		return fmt.Errorf("Failed deleting cache keys: %w", err)
	}

	logOp("DEL", fmt.Sprintf("%v (%d)", keys, deleted), "OK", start, nil)
	return nil
}

func DeletePattern(ctx context.Context, rdb *redis.Client, pattern string) error {
	start := time.Now()
	var cursor uint64
	var totalDeleted int64

	for {
		keys, nextCursor, err := rdb.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			logOp("SCAN_DEL", pattern, "ERR", start, err)
			return fmt.Errorf("Failed scanning cache keys: %w", err)
		}

		if len(keys) > 0 {
			deleted, err := rdb.Del(ctx, keys...).Result()
			if err != nil {
				logOp("SCAN_DEL", pattern, "ERR", start, err)
				return fmt.Errorf("Failed deleting matched cache keys: %w", err)
			}
			totalDeleted += deleted
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	logOp("SCAN_DEL", fmt.Sprintf("%s (%d)", pattern, totalDeleted), "OK", start, nil)
	return nil
}

func Exists(ctx context.Context, rdb *redis.Client, key string) (bool, error) {
	start := time.Now()
	count, err := rdb.Exists(ctx, key).Result()
	if err != nil {
		logOp("EXISTS", key, "ERR", start, err)
		return false, fmt.Errorf("Failed checking cache existence: %w", err)
	}

	exists := count > 0
	status := "FALSE"
	if exists {
		status = "TRUE"
	}
	logOp("EXISTS", key, status, start, nil)
	return exists, nil
}

func TTL(ctx context.Context, rdb *redis.Client, key string) (time.Duration, error) {
	start := time.Now()
	ttl, err := rdb.TTL(ctx, key).Result()
	if err != nil {
		logOp("TTL", key, "ERR", start, err)
		return 0, fmt.Errorf("Failed getting cache TTL: %w", err)
	}

	logOp("TTL", key, ttl.String(), start, nil)
	return ttl, nil
}

func WithCache[T any](ctx context.Context, rdb *redis.Client, key string, ttl time.Duration, callback func() (T, error)) (T, error) {
	var zero T
	start := time.Now()

	cached, err := rdb.Get(ctx, key).Result()
	if err == nil {
		var result T
		if unmarshalErr := json.Unmarshal([]byte(cached), &result); unmarshalErr == nil {
			logOp("CACHE", key, "HIT", start, nil)
			return result, nil
		}
		logOp("CACHE", key, "UNMARSHAL_ERR", start, err)
	} else if errors.Is(err, redis.Nil) {
		logOp("CACHE", key, "MISS", start, nil)
	} else {
		logOp("CACHE", key, "ERR", start, err)
	}

	val, err := callback()
	if err != nil {
		logOp("CACHE", key, "CALLBACK_ERR", start, err)
		return zero, err
	}

	if raw, marshalErr := json.Marshal(val); marshalErr == nil {
		if setErr := rdb.Set(ctx, key, raw, ttl).Err(); setErr != nil {
			logOp("CACHE_SET", key, "ERR", start, setErr)
		} else {
			logOp("CACHE_SET", key, "OK", start, nil)
		}
	}

	return val, nil
}
