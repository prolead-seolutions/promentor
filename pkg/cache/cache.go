// Package cache provides a lightweight Redis-backed key-value store with an
// automatic thread-safe in-memory TTL fallback when REDIS_URL is unset or unreachable.
package cache

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"promentor/pkg/config"
)

// Store defines the shared cache operations used across middleware and services.
type Store interface {
	Get(ctx context.Context, key string) (string, bool)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	DeletePattern(ctx context.Context, pattern string) (int64, error)
	IncrWithTTL(ctx context.Context, key string, ttl time.Duration) (int64, error)
	Publish(ctx context.Context, channel, message string) error
	Subscribe(ctx context.Context, channel string, handler func(channel, message string)) error
	Close() error
	IsRedis() bool
}

var (
	defaultMu    sync.RWMutex
	defaultStore Store
)

// Default returns the process-wide cache Store, lazily initializing Redis if
// REDIS_URL is configured and reachable, otherwise falling back to in-memory.
func Default() Store {
	defaultMu.RLock()
	if defaultStore != nil {
		s := defaultStore
		defaultMu.RUnlock()
		return s
	}
	defaultMu.RUnlock()

	defaultMu.Lock()
	defer defaultMu.Unlock()
	if defaultStore != nil {
		return defaultStore
	}

	addr := strings.TrimSpace(config.Get("REDIS_URL", ""))
	addr = strings.TrimPrefix(addr, "redis://")
	if addr != "" {
		rc := newRedisStore(addr)
		if rc.ping() {
			defaultStore = rc
			return defaultStore
		}
	}
	defaultStore = NewMemoryStore()
	return defaultStore
}

// SetDefault allows tests or main() to override the process-wide cache Store.
func SetDefault(s Store) {
	defaultMu.Lock()
	defer defaultMu.Unlock()
	defaultStore = s
}

// Close shuts down the process-wide cache Store and releases open connections.
func Close() error {
	defaultMu.Lock()
	defer defaultMu.Unlock()
	if defaultStore != nil {
		err := defaultStore.Close()
		defaultStore = nil
		return err
	}
	return nil
}

// ── In-Memory Fallback Store ──────────────────────────────────────────────────

type memItem struct {
	value     string
	expiresAt time.Time
}

type memoryStore struct {
	mu          sync.RWMutex
	items       map[string]memItem
	subMu       sync.RWMutex
	subscribers map[string][]func(channel, message string)
}

// NewMemoryStore creates a thread-safe in-memory Store with TTL expiry.
func NewMemoryStore() Store {
	m := &memoryStore{
		items:       make(map[string]memItem),
		subscribers: make(map[string][]func(channel, message string)),
	}
	go m.reapLoop()
	return m
}

func (m *memoryStore) reapLoop() {
	ticker := time.NewTicker(2 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		m.mu.Lock()
		for k, v := range m.items {
			if !v.expiresAt.IsZero() && now.After(v.expiresAt) {
				delete(m.items, k)
			}
		}
		m.mu.Unlock()
	}
}

func (m *memoryStore) Get(_ context.Context, key string) (string, bool) {
	m.mu.RLock()
	item, ok := m.items[key]
	m.mu.RUnlock()
	if !ok {
		return "", false
	}
	if !item.expiresAt.IsZero() && time.Now().After(item.expiresAt) {
		m.mu.Lock()
		delete(m.items, key)
		m.mu.Unlock()
		return "", false
	}
	return item.value, true
}

func (m *memoryStore) Set(_ context.Context, key, value string, ttl time.Duration) error {
	var exp time.Time
	if ttl > 0 {
		exp = time.Now().Add(ttl)
	}
	m.mu.Lock()
	m.items[key] = memItem{value: value, expiresAt: exp}
	m.mu.Unlock()
	return nil
}

func (m *memoryStore) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	delete(m.items, key)
	m.mu.Unlock()
	return nil
}

func (m *memoryStore) DeletePattern(_ context.Context, pattern string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var count int64
	prefix := strings.TrimSuffix(pattern, "*")
	isWild := strings.HasSuffix(pattern, "*")
	for k := range m.items {
		if (isWild && strings.HasPrefix(k, prefix)) || (!isWild && k == pattern) {
			delete(m.items, k)
			count++
		}
	}
	return count, nil
}

func (m *memoryStore) IncrWithTTL(_ context.Context, key string, ttl time.Duration) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	item, ok := m.items[key]
	var n int64
	exp := now.Add(ttl)
	if ok && (item.expiresAt.IsZero() || now.Before(item.expiresAt)) {
		parsed, _ := strconv.ParseInt(item.value, 10, 64)
		n = parsed
		if !item.expiresAt.IsZero() {
			exp = item.expiresAt
		}
	}
	n++
	m.items[key] = memItem{value: strconv.FormatInt(n, 10), expiresAt: exp}
	return n, nil
}

func (m *memoryStore) Publish(_ context.Context, channel, message string) error {
	m.subMu.RLock()
	handlers := make([]func(channel, message string), len(m.subscribers[channel]))
	copy(handlers, m.subscribers[channel])
	m.subMu.RUnlock()

	for _, h := range handlers {
		go h(channel, message)
	}
	return nil
}

func (m *memoryStore) Subscribe(_ context.Context, channel string, handler func(channel, message string)) error {
	m.subMu.Lock()
	m.subscribers[channel] = append(m.subscribers[channel], handler)
	m.subMu.Unlock()
	return nil
}

func (m *memoryStore) Close() error {
	m.mu.Lock()
	m.items = make(map[string]memItem)
	m.mu.Unlock()
	m.subMu.Lock()
	m.subscribers = make(map[string][]func(channel, message string))
	m.subMu.Unlock()
	return nil
}

func (m *memoryStore) IsRedis() bool { return false }

// ── Minimal RESP2 Redis Store with Connection Pooling (zero external dependencies) ──

type pooledConn struct {
	conn      net.Conn
	br        *bufio.Reader
	createdAt time.Time
}

type redisStore struct {
	addr     string
	fallback *memoryStore
	pool     chan *pooledConn
}

func newRedisStore(addr string) *redisStore {
	return &redisStore{
		addr:     addr,
		fallback: &memoryStore{items: make(map[string]memItem)},
		pool:     make(chan *pooledConn, 25),
	}
}

func (r *redisStore) IsRedis() bool { return true }

func (r *redisStore) getConn(ctx context.Context) (*pooledConn, error) {
	for {
		select {
		case pc := <-r.pool:
			// Retire connections older than 5 minutes to prevent stale sockets
			if time.Since(pc.createdAt) > 5*time.Minute {
				_ = pc.conn.Close()
				continue
			}
			return pc, nil
		default:
			d := net.Dialer{Timeout: 500 * time.Millisecond}
			conn, err := d.DialContext(ctx, "tcp", r.addr)
			if err != nil {
				return nil, err
			}
			return &pooledConn{
				conn:      conn,
				br:        bufio.NewReader(conn),
				createdAt: time.Now(),
			}, nil
		}
	}
}

func (r *redisStore) putConn(pc *pooledConn) {
	if pc == nil || pc.conn == nil {
		return
	}
	select {
	case r.pool <- pc:
	default:
		_ = pc.conn.Close()
	}
}

func (r *redisStore) ping() bool {
	res, err := r.do(context.Background(), "PING")
	return err == nil && strings.EqualFold(res, "PONG")
}

func (r *redisStore) do(ctx context.Context, args ...string) (string, error) {
	pc, err := r.getConn(ctx)
	if err != nil {
		return "", err
	}

	keep := false
	defer func() {
		if keep {
			r.putConn(pc)
		} else {
			_ = pc.conn.Close()
		}
	}()

	_ = pc.conn.SetDeadline(time.Now().Add(2 * time.Second))

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("*%d\r\n", len(args)))
	for _, a := range args {
		sb.WriteString(fmt.Sprintf("$%d\r\n%s\r\n", len(a), a))
	}
	if _, err := io.WriteString(pc.conn, sb.String()); err != nil {
		return "", err
	}

	line, err := pc.br.ReadString('\n')
	if err != nil {
		return "", err
	}
	line = strings.TrimRight(line, "\r\n")
	if len(line) == 0 {
		return "", io.EOF
	}

	switch line[0] {
	case '+':
		keep = true
		return line[1:], nil
	case ':':
		keep = true
		return line[1:], nil
	case '-':
		keep = true
		return "", fmt.Errorf("redis error: %s", line[1:])
	case '$':
		length, err := strconv.Atoi(line[1:])
		if err != nil {
			return "", err
		}
		if length < 0 {
			keep = true
			return "", io.EOF // nil bulk string
		}
		buf := make([]byte, length+2)
		if _, err := io.ReadFull(pc.br, buf); err != nil {
			return "", err
		}
		keep = true
		return string(buf[:length]), nil
	case '*':
		keep = true
		return line[1:], nil
	default:
		keep = true
		return line, nil
	}
}

func (r *redisStore) Get(ctx context.Context, key string) (string, bool) {
	val, err := r.do(ctx, "GET", key)
	if err == nil {
		return val, true
	}
	if err == io.EOF {
		return "", false
	}
	return r.fallback.Get(ctx, key)
}

func (r *redisStore) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	var err error
	if ttl > 0 {
		secs := int(ttl.Seconds())
		if secs < 1 {
			secs = 1
		}
		_, err = r.do(ctx, "SET", key, value, "EX", strconv.Itoa(secs))
	} else {
		_, err = r.do(ctx, "SET", key, value)
	}
	if err != nil {
		return r.fallback.Set(ctx, key, value, ttl)
	}
	return nil
}

func (r *redisStore) Delete(ctx context.Context, key string) error {
	if _, err := r.do(ctx, "DEL", key); err != nil {
		return r.fallback.Delete(ctx, key)
	}
	return nil
}

func (r *redisStore) DeletePattern(ctx context.Context, pattern string) (int64, error) {
	// If exact key, just DEL
	if !strings.Contains(pattern, "*") {
		res, err := r.do(ctx, "DEL", pattern)
		if err != nil {
			return r.fallback.DeletePattern(ctx, pattern)
		}
		n, _ := strconv.ParseInt(res, 10, 64)
		return n, nil
	}
	// Use FLUSHDB only for "*" wildcard; otherwise fall back to safe DEL of exact prefix key
	if pattern == "*" {
		if _, err := r.do(ctx, "FLUSHDB"); err != nil {
			return r.fallback.DeletePattern(ctx, pattern)
		}
		return 1, nil
	}
	return r.fallback.DeletePattern(ctx, pattern)
}

func (r *redisStore) IncrWithTTL(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	res, err := r.do(ctx, "INCR", key)
	if err != nil {
		return r.fallback.IncrWithTTL(ctx, key, ttl)
	}
	n, _ := strconv.ParseInt(res, 10, 64)
	if n == 1 && ttl > 0 {
		secs := int(ttl.Seconds())
		if secs < 1 {
			secs = 1
		}
		_, _ = r.do(ctx, "EXPIRE", key, strconv.Itoa(secs))
	}
	return n, nil
}

func (r *redisStore) Publish(ctx context.Context, channel, message string) error {
	_, err := r.do(ctx, "PUBLISH", channel, message)
	_ = r.fallback.Publish(ctx, channel, message)
	return err
}

func (r *redisStore) Subscribe(ctx context.Context, channel string, handler func(channel, message string)) error {
	return r.fallback.Subscribe(ctx, channel, handler)
}

func (r *redisStore) Close() error {
	if r.pool == nil {
		return nil
	}
	for {
		select {
		case pc := <-r.pool:
			if pc != nil && pc.conn != nil {
				_ = pc.conn.Close()
			}
		default:
			return nil
		}
	}
}
