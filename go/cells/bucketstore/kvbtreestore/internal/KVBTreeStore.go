package internal

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	bucketstore "github.com/hiveot/hivekit/go/cells/bucketstore"
)

const defaultStoreFileName = "kvbtree.json"
const package_version = "1.8.1" // there is no api for the version

// KVBTreeStore is a lightweight, embedded, in-memory, ordered, key-value bucket store
// with optional persistence to disk using JSON serialization.
//
// This uses josh baker's b-tree implementation: github.com/tidwall/btree
//
// This is intended for simple use-cases with up to 100K records.
// Interestingly, this simple brute-force store using maps is faster than anything else I've tested and even
// scales up to 1M records. Pretty much all you need for basic KV-storage.
//
// Changes are periodically persisted to file in the background.
//
// Limitations:
//   - No transaction support (basic usage, remember)
//   - Changes are periodically (default 3 second) written to disk
//
// Improvements for future considerations:
//   - Append-only to reduce disk writes for larger databases
//
// --- about jsonpath ---
// This was experimental because of the W3C WoT recommendation, and seems to work well.
// However this is shelved as the Hub has no use-case for it and the other stores don't support it.
//
// Query: jsonPath: `$[?(@.properties.title.name=="title1")]`
//
//	Approx 1.8 msec with a dataset of 1K records (1 result)
//	Approx 23 msec with a dataset of 10K records (1 result)
//	Approx 260 msec with a dataset of 100K records (1 result)
//
// A good overview of jsonpath implementations can be found here:
// > https://cburgmer.github.io/json-path-comparison/
// Two good options for jsonpath queries:
//
//	> github.com/ohler55/ojg/jp
//	> github.com/PaesslerAG/jsonpath
//
// Note that future implementations of this service can change the storage media used while
// maintaining API compatibility.
type KVBTreeStore struct {
	// collection of buckets, one for each Thing, each being a map.
	buckets map[string]*KVBTreeBucket
	// storeDirectory       string       // storage directory or "" for in-memory only
	storePath            string       // full path of storage file or "" for in-memory only
	mux                  sync.RWMutex // simple locking is still fast enough
	updateCount          int32        // nr of updates since last save
	backgroundLoopEnded  chan bool
	backgroundLoopEnding chan bool
	writeDelay           time.Duration // delay before writing changes
	info                 bucketstore.BucketStoreInfo
}

// importStoreFile loads the store content into a map and converts it to a map of buckets
// returns an error if the file does not exist
// not concurrent safe
func importStoreFile(storePath string) (docs map[string]*KVBTreeBucket, size int64, err error) {
	imported, size, err := readStoreFile(storePath)
	docs = make(map[string]*KVBTreeBucket)
	if err != nil {
		return nil, -1, err
	}
	for bucketID, bucketData := range imported {
		bucket := NewKVMemBucketFromMap(bucketID, bucketData)
		docs[bucketID] = bucket
	}
	// if the store didn't exist it must be writable successfully in order to continue
	return docs, size, err
}

// readStoreFile loads the store JSON content into a map
//
// if storePath is a directory a file named "kvbtree_store.json" is used there.
//
// Returns empty data if storePath is "" (eg an memory-only store)
// Returns the OS error if loading fails
// not concurrent safe
func readStoreFile(
	storePath string) (docs map[string]map[string][]byte, size int64, err error) {

	//docs = make(map[string]*KVBTreeBucket)
	docs = make(map[string]map[string][]byte)
	if storePath == "" {
		return docs, 0, nil
	}
	storeFile := storePath
	if storePathStat, statErr := os.Stat(storePath); statErr == nil {
		if storePathStat.IsDir() {
			// use default file in the directory
			storeFile = path.Join(storePath, "kvbtree_store.json")
		}
	}
	fileStat, err := os.Stat(storePath)
	if err != nil {
		return nil, -1, err
	}
	size = fileStat.Size()

	var rawData []byte
	rawData, err = os.ReadFile(storeFile)
	if err == nil {
		if len(rawData) > 100000000 {
			slog.Warn("KVBTreeStore size getting large.",
				"file", storeFile, "size in MB", len(rawData)/1024/1024)
		}
		err = json.Unmarshal(rawData, &docs)

		if err != nil {
			// todo: chain errors
			slog.Warn("failed read store. Recover with an empty store. Sorry.", "storeFile", storeFile, "err", err)
		}
	}
	return docs, size, err
}

// writeStoreFile writes the store to file.
// This creates the folder if it doesn't exist. (the parent must exist)
// Note this is not concurrent safe. Callers must lock or create a shallow copy of the bucket.
//
// storePath is the full path to the directory or file or "" when ignored
// docs contains an object map of the store objects
func writeStoreFile(storePath string, docs map[string]map[string][]byte) (int64, error) {
	if storePath == "" {
		return 0, nil
	}
	storeDir := filepath.Dir(storePath)
	storeDirStat, err := os.Stat(storeDir)
	if os.IsNotExist(err) {
		// folder doesn't exist. Attempt to create it
		slog.Info("Store folder does not exist. Creating it now.", "storeDir", storeDir)
		err = os.Mkdir(storeDir, 0700)
	} else if !storeDirStat.IsDir() {
		// store exists but not a directory
		err = fmt.Errorf("store directory '%s' is not a directory", storeDir)
	}
	// If something went wrong, we're dead in the water
	if err != nil {
		err = fmt.Errorf("unable to create the store at '%s': %w", storePath, err)
		return 0, err
	}

	// serialize the data to json for writing. Use indent for testing and debugging
	//rawData, err := oj.Marshal(docs)
	rawData, err := json.MarshalIndent(docs, "  ", "  ")
	if err != nil {
		// yeah this is pretty fatal too
		err = fmt.Errorf("unable to marshal documents while saving store to %s: %w", storePath, err)
		slog.Info(err.Error())
		return 0, err
	}
	dataSize := int64(len(rawData))
	// First write content to temp file
	// The temp file is opened with 0600 permissions
	tmpName := storePath + ".tmp"
	err = os.WriteFile(tmpName, rawData, 0600)
	if err != nil {
		// ouch, wth?
		err = fmt.Errorf("error while creating tempfile for jsonstore: %w", err)
		slog.Info(err.Error())
		return dataSize, err
	}

	// move the temp file to the final store file.
	// this replaces the file if it already exists
	err = os.Rename(tmpName, storePath)
	if err != nil {
		err = fmt.Errorf("error while moving tempfile to jsonstore '%s': %w", storePath, err)
		slog.Info(err.Error())
		return 0, err
	}
	return dataSize, nil
}

// autoSaveLoop periodically saves changes to the store and updates the size
func (store *KVBTreeStore) autoSaveLoop() {
	slog.Debug("auto-save loop started")

	defer close(store.backgroundLoopEnded)

	for {
		select {
		case <-store.backgroundLoopEnding:
			slog.Debug("Autosave loop ended")
			return
		case <-time.After(store.writeDelay):
			//store.mutex.Lock()
			if atomic.LoadInt32(&store.updateCount) > int32(0) {
				// make a shallow copy for writing to avoid a lock during write to disk
				exportedCopy := store.Export()
				atomic.StoreInt32(&store.updateCount, 0)
				//store.mutex.Unlock()

				// the store is a single file
				// nothing we can do here. error is already logged
				dataSize, err := writeStoreFile(store.storePath, exportedCopy)
				if err != nil {
					slog.Error("autoSaveLoop: Failed writing store", "err", err.Error())
				}
				store.info.DataSize = dataSize
			} else {
				//store.mutex.Unlock()
			}
		}
	}
}

// Close the store and stop the background update.
// If any changes are remaining then write to disk now.
func (store *KVBTreeStore) Close() error {
	var err error
	slog.Debug("closing store for client", "storePath", store.storePath)

	if store.buckets == nil || store.backgroundLoopEnding == nil {
		return fmt.Errorf("store already closed")
	}

	store.backgroundLoopEnding <- true

	// wait for the background loop to end
	<-store.backgroundLoopEnded

	// flush any remaining changes
	if atomic.LoadInt32(&store.updateCount) > int32(0) {
		// note Export does an rlock
		exportedCopy := store.Export()
		_, err = writeStoreFile(store.storePath, exportedCopy)
		if err != nil {
			slog.Error("Close: Failed writing store", "err", err.Error())
		}
	}
	store.buckets = nil
	slog.Debug("store close completed. Background loop ended", "storePath", store.storePath)
	return err
}

// export returns a map of the given bucket
// this copies the keys and values into a new map
func (store *KVBTreeStore) Export() map[string]map[string][]byte {
	store.mux.RLock()
	defer store.mux.RUnlock()
	var exportedCopy = make(map[string]map[string][]byte)

	for bucketID, bucket := range store.buckets {
		bucketExport := bucket.Export()
		exportedCopy[bucketID] = bucketExport
	}
	return exportedCopy
}

// GetBucket returns a bucket and creates it if it doesn't exist
func (store *KVBTreeStore) GetBucket(bucketID string) (bucket bucketstore.IBucket, err error) {

	if store.buckets == nil {
		panic("store is not open")
	}
	store.mux.Lock()
	kvBucket := store.buckets[bucketID]
	if kvBucket == nil {
		kvBucket = NewKVMemBucket(bucketID)
		kvBucket.setUpdateHandler(store.onBucketUpdated)
		store.buckets[bucketID] = kvBucket
		bucket = kvBucket
	}
	if kvBucket != nil {
		kvBucket.incrRefCounter()
	}
	store.mux.Unlock()
	return kvBucket, nil
}

// Return the location of the store
func (store *KVBTreeStore) GetLocation() string {
	return store.storePath
}

// Info returns store information
func (store *KVBTreeStore) Info() bucketstore.BucketStoreInfo {
	totalEntries := int64(0)

	// 	// 1. Retrieve the current internal layout/metadata of the DB
	for _, b := range store.buckets {
		z := b.kvtree
		totalEntries += int64(z.Len())
	}

	store.info.NrRecords = totalEntries
	return store.info
}

func (store *KVBTreeStore) IsClosed() bool {
	isClosed := store.buckets == nil
	return isClosed
}

// callback handler for notification that a bucket has been modified
func (store *KVBTreeStore) onBucketUpdated(bucket *KVBTreeBucket) {
	// at this point we don't need the bucket but this might change with more fine grained update tracking
	_ = bucket
	atomic.AddInt32(&store.updateCount, 1)
}

//// Size returns the number of items in the store
//func (store *KVBTreeStore) Size(context.Context, *emptypb.Empty) (*svc.SizeResult, error) {
//	store.mutex.RLock()
//	defer store.mutex.RUnlock()
//	res := &svc.SizeResult{
//		Count: int32(len(store.docs)),
//	}
//	return res, nil
//}

// SetWriteDelay sets the delay for writing after a change
func (store *KVBTreeStore) SetWriteDelay(delay time.Duration) {
	store.writeDelay = delay
}

// OpenKVBtreeStore opens a store instance and load it with saved documents.
// This starts the background loop. Use Close to end it.
//
// If storePath is an existing directory, a file named "kvbtree.json" is created there,
// otherwise a file {storePath} will be created.
//
//	storeFile path to storage file or directory, or "" for in-memory only
func OpenKVBtreeStore(storePath string) (*KVBTreeStore, error) {
	var err error
	writeDelay := time.Duration(3000) * time.Millisecond

	if storePath == "" {
		slog.Debug("Opening in-memory kvbtree store")
	} else {
		slog.Debug("Opening kvbtree store", "path", storePath)
	}

	// if storePath exists and points to a directory then modify it to a file in that directory
	fileInfo, err := os.Stat(storePath)
	if err == nil {
		// store exists. If it is a directory, use a file inside it.
		if fileInfo.IsDir() {
			storePath = filepath.Join(storePath, defaultStoreFileName)
		} else {
			// storePath is an existing file, just open it
		}
	} else {
		// storePath doesn't exist. make sure its directory exists
		storeDir := filepath.Dir(storePath)
		os.MkdirAll(storeDir, 0750)
	}

	buckets, size, err := importStoreFile(storePath)
	// recover from bad file. Missing file is okay.
	if err != nil {
		size = 0
		if os.IsNotExist(err) {
			// store doesn't yet exist. This is okay
		} else {
			return nil, fmt.Errorf("unknown error reading store '%s': %w", storePath, err)
		}
		// write an empty store to make sure the location is writable
		buckets = make(map[string]*KVBTreeBucket)
		dummy := make(map[string]map[string][]byte)
		size, err = writeStoreFile(storePath, dummy)
		if err != nil {
			// unable to recover. Hitting a dead end
			return nil, fmt.Errorf("failed creating store file: '%w'", err)
		}

	}

	store := &KVBTreeStore{
		//jsonDocs:             make(map[string]string),
		buckets:              buckets,
		storePath:            storePath,
		backgroundLoopEnding: make(chan bool),
		backgroundLoopEnded:  make(chan bool),
		mux:                  sync.RWMutex{},
		writeDelay:           writeDelay,
		//jsonCache:            make(map[string]interface{}),
		info: bucketstore.BucketStoreInfo{
			// datasize is available during load and save
			DataSize: size,
			Engine:   bucketstore.BackendKVBTree,
			Version:  package_version,
		},
	}
	// after loading set the handler for all buckets
	for _, kvBucket := range buckets {
		kvBucket.setUpdateHandler(store.onBucketUpdated)
	}

	// start the autosave loop in the background
	go store.autoSaveLoop()

	// allow a context switch to start the autoSaveLoop to avoid problems
	// if the store is closed immediately.
	//time.Sleep(time.Millisecond)

	var _ bucketstore.IBucketStore = store // interface check
	return store, err
}
