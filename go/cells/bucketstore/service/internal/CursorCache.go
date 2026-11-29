package internal

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"time"

	bucketstore "github.com/hiveot/hivekit/go/cells/bucketstore"
)

type ClientCursors []bucketstore.IBucketCursor

// type CursorInfo struct {
// 	Key string
// 	// Filter string

// 	// optional bucket instance this cursor operates on
// 	// if provided it will be released with the cursor. This allows opening a bucket
// 	// and automatically closing it after use.
// 	Bucket bucketstore.IBucket
// 	// the stored cursor
// 	Cursor bucketstore.IBucketCursor
// 	// clientID of the cursor owner
// 	OwnerID string
// 	// Optional filter data for use by client while iterating
// 	FilterData string
// 	// last use of the cursor
// 	LastUsed time.Time
// 	// lifespan of cursor after last use
// 	Lifespan time.Duration
// }

// CursorCache manages a set of cursors that can be addressed remotely by key.
// Intended for servers that let remote clients iterate a cursor in the bucket store.
//
// Added cursors are stored in a map by generated key along with some metadata
// such as its expiry and optionally the bucket that was allocated to use the iterator.
// The key is passed back to the client for use during iterations.
// The client must release the cursor it when done.
//
// To prevent memory leaks due to not releasing a cursor, cursors are given a limited
// non-used lifespan, after which they are removed. The default is 1 minute.
//
// Cursors are linked to their owner to prevent 'accidental' use by others. Only
// if the client's ID matches that of the cursor owner, it can be used.
type CursorCache struct {
	// lookup a cursor by key
	cursorsByKey map[string]*bucketstore.CursorInfo

	// at 1000 cursors per sec this lasts 500M years between reboots ;)
	cursorCounter uint64
	mux           sync.RWMutex
	// stop the background loop
	stopCh chan bool
}

// Add adds a cursor to the tracker and returns its key
//
//	clientID identifies the cursor owner
//	cursor is the object holding the cursor
//	bucket instance created specifically for this cursor. optional.
//	filterData is optional data for use by client while iterating.
//	data optional associated data such as filter specifications
//	lifespan of an unused cursor, after which it will be deleted. Default 1 minute.
func (cc *CursorCache) Add(
	clientID string, cursor bucketstore.IBucketCursor, bucket bucketstore.IBucket,
	filterData string, lifespan time.Duration) string {

	cc.mux.Lock()
	defer cc.mux.Unlock()

	if lifespan == 0 {
		lifespan = time.Minute
	}

	cc.cursorCounter++
	// the key is not a secret, only the owner can use it
	key := strconv.FormatUint(cc.cursorCounter, 16)
	ci := &bucketstore.CursorInfo{
		Key:        key,
		Bucket:     bucket,
		Cursor:     cursor,
		FilterData: filterData,
		OwnerID:    clientID,
		Lifespan:   lifespan,
	}
	cc.cursorsByKey[key] = ci
	return key
}

// Get returns the cursor with the given key.
//
// An error is returned if the cursor is not found, has expired, or belongs to a different owner.
//
//	clientID requesting the cursor. Must match the cursor owner.
//	cursorKey obtained with Add()
//	updateLastUsed resets the lifespan of the cursor to start now
func (cc *CursorCache) Get(clientID string, cursorKey string, updateLastUsed bool) (
	cursor bucketstore.IBucketCursor, ci *bucketstore.CursorInfo, err error) {

	cc.mux.Lock()
	defer cc.mux.Unlock()

	ci, found := cc.cursorsByKey[cursorKey]
	if !found {
		slog.Warn("Cursor not found or expired",
			slog.String("cursorKey", cursorKey),
			slog.String("clientID", clientID))
		return nil, ci, fmt.Errorf("cursor not found or expired")
	} else if ci.OwnerID != clientID {
		slog.Warn("Cursor belongs to different client",
			slog.String("cursorKey", cursorKey),
			slog.String("ownerID", ci.OwnerID),
			slog.String("clientID", clientID))
		return nil, ci, fmt.Errorf("cursor doesn't belong to client '%s'", clientID)
	}
	if found && updateLastUsed {
		ci.LastUsed = time.Now().UTC()
	}
	return ci.Cursor, ci, nil
}

// GetExpiredCursors returns a list of cursors that have expired
// It is up to the user to remove and release the cursor
func (cc *CursorCache) GetExpiredCursors() []*bucketstore.CursorInfo {
	expiredCursors := make([]*bucketstore.CursorInfo, 0)
	cc.mux.RLock()
	defer cc.mux.RUnlock()

	now := time.Now().UTC()
	// rather brute force, might need a sorted list if heavily used
	// however, it is not expected to have a lot of active cursors.
	for _, ci := range cc.cursorsByKey {
		// if cursor hasn't been used it is considered expired
		if now.Sub(ci.LastUsed) > ci.Lifespan {
			expiredCursors = append(expiredCursors, ci)
		}
	}
	return expiredCursors
}

// GetCursorsByOwner returns a list of cursors that are owned by a client.
// Intended to remove cursors whose owner has disconnected.
// It is up to the user to remove and release the cursor
func (cc *CursorCache) GetCursorsByOwner(ownerID string) []*bucketstore.CursorInfo {
	ownedCursors := make([]*bucketstore.CursorInfo, 0)
	cc.mux.RLock()
	defer cc.mux.RUnlock()
	// rather brute force, might need to switch this to a map if heavily used
	for _, ci := range cc.cursorsByKey {
		if ci.OwnerID == ownerID {
			ownedCursors = append(ownedCursors, ci)
		}
	}
	return ownedCursors
}

// Release releases the cursor and removes the cursor from the tracker
// If a bucket was included it will be closed as well.
func (cc *CursorCache) Release(clientID string, cursorKey string) error {
	slog.Info("Release", "cursorKey", cursorKey)
	cc.mux.Lock()
	defer cc.mux.Unlock()
	ci, found := cc.cursorsByKey[cursorKey]
	if !found {
		err := fmt.Errorf("Release. Cursor not found. clientID='%s', cursorKey='%s'", clientID, cursorKey)
		slog.Warn(err.Error())
		//recover as the end result is the same
		return nil
	}
	if ci.OwnerID != clientID {
		// this is serious
		slog.Error("Release: Cursor belongs to different client",
			slog.String("cursorKey", cursorKey),
			slog.String("ownerID", ci.OwnerID),
			slog.String("clientID", clientID))
		return fmt.Errorf("cursor doesn't belong to client '%s'", clientID)
	}

	delete(cc.cursorsByKey, cursorKey)
	ci.Cursor.Release()
	if ci.Bucket != nil {
		err := ci.Bucket.Close()
		if err != nil {
			slog.Warn("failed closing bucket after releasing cursor", "err", err)
		}
	}
	return nil
}

// Stop the background auto-expiry loop if running
func (cc *CursorCache) Stop() {
	cc.stopCh <- true
}

// StartCursorCache creates a ready-to-use cursor cache for managing a set of cursors
// that can be addressed remotely by key.
// Intended for servers that let remote clients iterate a cursor in the bucket store.
func StartCursorCache() *CursorCache {
	cc := CursorCache{
		cursorsByKey:  make(map[string]*bucketstore.CursorInfo),
		cursorCounter: 1,
		mux:           sync.RWMutex{},
		stopCh:        make(chan bool),
	}
	// Start the background loop to remove expired cursors
	go func() {
		for {
			ctx, cancelFn := context.WithTimeout(context.Background(), time.Minute)
			select {
			case <-ctx.Done():
				cancelFn()
			case <-cc.stopCh:
				cancelFn()
			}
			ciList := cc.GetExpiredCursors()
			for _, ci := range ciList {
				slog.Warn("Releasing expired cursor",
					slog.String("ownerID", ci.OwnerID), slog.String("key", ci.Key))
				// release the expired cursor and remove it from the cache
				_ = cc.Release(ci.OwnerID, ci.Key)
			}
		}
	}()
	return &cc
}
