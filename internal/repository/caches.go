package repository

import (
	"time"

	"github.com/danivideda/satu-apotek-be/internal/env"
	"github.com/patrickmn/go-cache"
)

type CacheStore struct {
	OwnerSessions    *cache.Cache
	UserSessions     *cache.Cache
	PharmacySessions *cache.Cache
}

type PharmacyCacheValue struct {
	PharmacyID int64
	Name       string
	Users      []UserCacheValue
}

type UserCacheValue struct {
	ID       int64
	Username string
}

func NewCacheStore() (*CacheStore, error) {

	cacheTTL, err := time.ParseDuration(env.GetString("CACHE_SESSION_TTL", "5m"))
	if err != nil {
		return nil, err
	}

	cs := &CacheStore{
		OwnerSessions:    cache.New(cacheTTL, 2*cacheTTL),
		UserSessions:     cache.New(cacheTTL, 2*cacheTTL),
		PharmacySessions: cache.New(cacheTTL, 2*cacheTTL),
	}

	return cs, nil
}

type SessionCache[T any] interface {
	Get(sessionID string) (T, error)
	Set(sessionID string, val T)
	Delete(sessionID string)
}

type CacheStore2 struct {
	OwnerSessions    SessionCache[OwnerSessionCacheVal]
	UserSessions     SessionCache[UserSessionCacheVal]
	PharmacySessions SessionCache[PharmacySessionCacheVal]
}

func NewCacheStore2() (*CacheStore2, error) {
	cacheTTL, err := time.ParseDuration(env.GetString("CACHE_SESSION_TTL", "5m"))
	if err != nil {
		return nil, err
	}

	cs2 := CacheStore2{
		OwnerSessions: NewSessionCache[OwnerSessionCacheVal](cacheTTL),
	}

	return &cs2, nil
}

type OwnerSessionCacheVal struct {
	OwnerID    int64
	SessionID  string
	SessionExp string
}

type UserSessionCacheVal struct {
	UserID     int64
	Username   string
	SessionID  string
	SessionExp time.Time
	Roles      []string
}

type PharmacySessionCacheVal struct {
	PharmacyID int64
	AppID      string
	SessionID  string
	SessionExp time.Time
	Users      []UserSessionCacheVal
}

type SessionCacheStruct[T any] struct {
	c *cache.Cache
}

func (c SessionCacheStruct[T]) Get(sessionID string) (T, error) {
	var zero T
	val, found := c.c.Get(sessionID)
	if !found {
		return zero, ErrCacheMiss
	}

	cacheVal, ok := val.(T)
	if !ok {
		return zero, ErrCacheTypeAssertionMissmatch
	}

	return cacheVal, nil
}

func (c SessionCacheStruct[T]) Set(sessionID string, val T) {
	c.c.SetDefault(sessionID, val)
}

func (c SessionCacheStruct[T]) Delete(sessionID string) {
	c.c.Delete(sessionID)
}

func NewSessionCache[T any](cacheTTL time.Duration) SessionCache[T] {
	c := cache.New(cacheTTL, 2*cacheTTL)
	return SessionCacheStruct[T]{c: c}
}
