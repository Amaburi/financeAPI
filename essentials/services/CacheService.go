package services

import (
	"errors"
	"sync"
	"time"
)

// CacheService provides in-memory caching for offline access
type CacheService struct {
	mu        sync.RWMutex
	data      map[string]cacheItem
	syncQueue []SyncQueueItem
}

type cacheItem struct {
	Value     interface{}
	ExpiresAt time.Time
}

var globalCache *CacheService
var cacheOnce sync.Once

// GetCacheService returns the global cache service
func GetCacheService() *CacheService {
	cacheOnce.Do(func() {
		globalCache = &CacheService{
			data:      make(map[string]cacheItem),
			syncQueue: make([]SyncQueueItem, 0),
		}
	})
	return globalCache
}

// Set stores a value in cache with expiration
func (s *CacheService) Set(key string, value interface{}, expiration time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = cacheItem{
		Value:     value,
		ExpiresAt: time.Now().Add(expiration),
	}
}

// Get retrieves a value from cache
func (s *CacheService) Get(key string, dest interface{}) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, exists := s.data[key]
	if !exists {
		return errors.New("cache miss")
	}

	if time.Now().After(item.ExpiresAt) {
		delete(s.data, key)
		return errors.New("cache expired")
	}

	// Type assertion would be done by caller
	return nil
}

// GetValue retrieves raw value from cache
func (s *CacheService) GetValue(key string) (interface{}, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, exists := s.data[key]
	if !exists {
		return nil, errors.New("cache miss")
	}

	if time.Now().After(item.ExpiresAt) {
		delete(s.data, key)
		return nil, errors.New("cache expired")
	}

	return item.Value, nil
}

// Delete removes a key from cache
func (s *CacheService) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, key)
}

// SetUserData caches user-specific data
func (s *CacheService) SetUserData(userID string, dataType string, data interface{}) {
	key := "user:" + userID + ":" + dataType
	s.Set(key, data, 1*time.Hour)
}

// GetUserData retrieves user-specific cached data
func (s *CacheService) GetUserData(userID string, dataType string) (interface{}, error) {
	key := "user:" + userID + ":" + dataType
	return s.GetValue(key)
}

// InvalidateUserData removes all cached data for a user
func (s *CacheService) InvalidateUserData(userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for key := range s.data {
		if len(key) > 5 && key[:5] == "user:"+userID {
			delete(s.data, key)
		}
	}
}

// ClearExpired removes expired items from cache
func (s *CacheService) ClearExpired() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for key, item := range s.data {
		if now.After(item.ExpiresAt) {
			delete(s.data, key)
		}
	}
}

// SyncQueueItem represents an item to sync when online
type SyncQueueItem struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Action    string                 `json:"action"` // "create", "update", "delete"
	Data      map[string]interface{} `json:"data"`
	Timestamp time.Time              `json:"timestamp"`
}

// AddToSyncQueue adds an item to the sync queue
func (s *CacheService) AddToSyncQueue(item SyncQueueItem) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.syncQueue = append(s.syncQueue, item)
}

// GetSyncQueue retrieves all pending sync items
func (s *CacheService) GetSyncQueue() []SyncQueueItem {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]SyncQueueItem, len(s.syncQueue))
	copy(result, s.syncQueue)
	return result
}

// ClearSyncQueue clears the sync queue
func (s *CacheService) ClearSyncQueue() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.syncQueue = make([]SyncQueueItem, 0)
}

// OfflineCache represents local offline cache metadata
type OfflineCache struct {
	UserID       string    `json:"user_id"`
	LastSyncTime time.Time `json:"last_sync_time"`
	CachedTypes  []string  `json:"cached_types"`
}

var syncMeta = make(map[string]OfflineCache)
var metaMu sync.RWMutex

// RecordSync records a sync operation
func (s *CacheService) RecordSync(userID string, dataType string) {
	metaMu.Lock()
	defer metaMu.Unlock()

	cache := OfflineCache{
		UserID:       userID,
		LastSyncTime: time.Now(),
		CachedTypes:  []string{dataType},
	}
	syncMeta[userID] = cache
}

// GetLastSyncTime returns the last sync time for a user
func (s *CacheService) GetLastSyncTime(userID string) time.Time {
	metaMu.RLock()
	defer metaMu.RUnlock()

	if cache, exists := syncMeta[userID]; exists {
		return cache.LastSyncTime
	}
	return time.Time{}
}

// GetCacheStats returns cache statistics
func (s *CacheService) GetCacheStats() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return map[string]interface{}{
		"cached_items": len(s.data),
		"sync_queue":   len(s.syncQueue),
	}
}

// ClearAll clears all cache data
func (s *CacheService) ClearAll() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = make(map[string]cacheItem)
	s.syncQueue = make([]SyncQueueItem, 0)
}
