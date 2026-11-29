package internal

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"

	"github.com/cockroachdb/pebble"
	bucketstore "github.com/hiveot/hivekit/go/cells/bucketstore"
	"golang.org/x/sys/unix"
)

// PebbleStore implements the IBucketStore API using the embedded CockroachDB pebble database
//
// The following benchmark are made using BucketBench_test.go
// Performance is stellar! Fast, efficient data storage and low memory usage compared to the others.
// Estimates are made using a i5-4570S @2.90GHz cpu. Document size is 100 bytes.
//
// Create&commit bucket, no data changes  (fast since pebbles doesn't use transactions for this)
//
//	Dataset 1K,        0.1 us/op
//	Dataset 10K,       0.1 us/op
//	Dataset 100K       0.1 us/op
//	Dataset 1M         0.1 us/op
//
// Get bucket 1 record
//
//	Dataset 1K,        1.0 us/op
//	Dataset 10K,       1.6 us/op
//	Dataset 100K       1.6 us/op
//	Dataset 1M         3.2 us/op
//
// Set bucket 1 record
//
//	Dataset 1K,         2.2 us/op
//	Dataset 10K,        2.2 us/op
//	Dataset 100K        2.5 us/op
//	Dataset 1M          3.0 us/op
//	Dataset 10M        40   us/op
//
// Seek, 1 record
//
//	Dataset 1K,         5 us/op
//	Dataset 10K,        3 us/op
//	Dataset 100K        3 us/op
//	Dataset 1M         14 us/op
//	Dataset 10M       144 us/op
//
// See https://pkg.go.dev/github.com/cockroachdb/pebble for Pebble's documentation.
type PebbleStore struct {
	storeDirectory string
	pebbleDB       *pebble.DB
	info           bucketstore.BucketStoreInfo
	mux            sync.RWMutex
}

func (store *PebbleStore) Close() error {
	if store.pebbleDB == nil {
		return nil
	}
	err := store.pebbleDB.Close()
	store.pebbleDB = nil
	return err
}

// GetBucket returns a bucket with the given ID.
// If the bucket doesn't yet exist it will be created.
func (store *PebbleStore) GetBucket(bucketID string) (bucketstore.IBucket, error) {
	if store.IsClosed() {
		err := fmt.Errorf("GetBucket '%s'. Store is closed", bucketID)
		return nil, err
	}
	pb, err := NewPebbleBucket(bucketID, store.pebbleDB)

	return pb, err
}

// Return the location of the store
func (store *PebbleStore) GetLocation() string {
	return store.storeDirectory
}

// Info returns bucket information.
// This iterates over the store to count the records, so use with care.
func (store *PebbleStore) Info() bucketstore.BucketStoreInfo {
	// 1. Retrieve the current internal layout/metadata of the DB
	nrRecords := int64(0)
	iter, err := store.pebbleDB.NewIter(nil)
	if err == nil {
		defer iter.Close()
		for valid := iter.First(); valid; valid = iter.Next() {
			nrRecords++
		}
	}

	metrics := store.pebbleDB.Metrics()
	store.info.DataSize = int64(metrics.DiskSpaceUsage())
	store.info.NrRecords = int64(nrRecords)
	return store.info
}

func (store *PebbleStore) IsClosed() bool {
	isClosed := store.pebbleDB == nil
	return isClosed
}

// OpenPebbleStore creates a storage database with bucket support.
//
//	storeDirectory is the directory  holding the database files
func OpenPebbleStore(storeDirectory string) (*PebbleStore, error) {
	var dataSize int64

	options := &pebble.Options{}
	// pebble.AddSession will panic if the store directory is readonly, so check ahead to return an error
	stat, err := os.Stat(storeDirectory)
	// if the path exists, it must be a directory
	if err == nil {
		if !stat.IsDir() {
			err = fmt.Errorf("can't open store. '%s' is not a directory", storeDirectory)
		}
	} else if errors.Is(err, os.ErrNotExist) {
		// if the path doesn't exist, create a directory with mode 0700
		err = os.MkdirAll(storeDirectory, 0700)
	}
	// path must be writable to avoid a panic
	if err == nil {
		err = unix.Access(storeDirectory, unix.W_OK)
	}
	if err != nil {
		return nil, err
	}

	pebbleDB, err := pebble.Open(storeDirectory, options)

	if err != nil {
		err = fmt.Errorf("OpenPebbleStore failed: %w", err)
		slog.Info(err.Error())
		return nil, err
	}
	version := pebbleDB.FormatMajorVersion()
	metrics := pebbleDB.Metrics()
	stats := pebble.CheckLevelsStats{}
	err = pebbleDB.CheckLevels(&stats)
	if err != nil {
		slog.Warn("OpenPebbleStore. DB.CheckLevels failed: ", "err", err.Error())
	}
	dataSize = int64(metrics.WAL.Size)
	slog.Info("pebble bucket store opened",
		slog.String("path", storeDirectory),
		slog.Uint64("FormatMajorVersion", uint64(version)),
		slog.Uint64("memtables size", metrics.MemTable.Size),
		slog.Int64("data size", dataSize),
	)

	// auto upgrade the database
	//store.db.RatchetFormatMajorVersion()

	store := &PebbleStore{
		storeDirectory: storeDirectory,
		pebbleDB:       pebbleDB,
		info: bucketstore.BucketStoreInfo{
			Id:        "",
			Engine:    bucketstore.BackendPebble,
			DataSize:  dataSize,
			NrRecords: -1,
			Version:   version.String(),
		},
	}
	var _ bucketstore.IBucketStore = store // interface check

	return store, err
}
