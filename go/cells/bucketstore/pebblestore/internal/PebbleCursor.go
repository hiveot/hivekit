package internal

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/cockroachdb/pebble"
)

type PebbleCursor struct {
	//db       *pebble.DB
	//bucket   *PebbleBucket
	bucketPrefix string // prefix to remove from keys returned by get/set/seek/first/last
	bucketID     string
	iterator     *pebble.Iterator
}

func (cursor *PebbleCursor) BucketID() string {
	return cursor.bucketID
}

// First moves the cursor to the first item
func (cursor *PebbleCursor) First() (key string, value []byte, valid bool) {
	valid = cursor.iterator.First()
	if !valid {
		return
	}
	return cursor.GetKV()
}

// Return the iterator current key and a copy of the value
// This removes the bucket prefix
func (cursor *PebbleCursor) GetKV() (key string, value []byte, valid bool) {
	if cursor.iterator.Error() != nil {
		return "", nil, false
	}
	k := string(cursor.iterator.Key())
	v, err := cursor.iterator.ValueAndErr()
	if strings.HasPrefix(k, cursor.bucketPrefix) {
		key = k[len(cursor.bucketPrefix):]
		valid = cursor.iterator.Valid()
	} else {
		err = fmt.Errorf("bucket key '%s' has no prefix '%s'", k, cursor.bucketPrefix)
		valid = false
	}
	_ = err
	if !valid {
		return k, nil, valid
	}
	vClone := make([]byte, len(v))
	copy(vClone, v)
	return key, vClone, valid
}

// Last moves the cursor to the last item.
func (cursor *PebbleCursor) Last() (key string, value []byte, valid bool) {
	valid = cursor.iterator.Last()
	if !valid {
		return
	}
	return cursor.GetKV()
}

// Next iterates to the next key from the current cursor
func (cursor *PebbleCursor) Next() (key string, value []byte, valid bool) {
	valid = cursor.iterator.Next()
	if !valid {
		return
	}
	return cursor.GetKV()
}

// NextN increases the cursor position N times and return the encountered key-value pairs
func (cursor *PebbleCursor) NextN(steps uint) (docs map[string][]byte, itemsRemaining bool) {
	docs = make(map[string][]byte)
	for i := uint(0); i < steps; i++ {
		itemsRemaining = cursor.iterator.Next()
		if !itemsRemaining {
			break
		}
		key, value, _ := cursor.GetKV()
		docs[key] = value
	}
	return
}

// Prev iterations to the previous key from the current cursor
func (cursor *PebbleCursor) Prev() (key string, value []byte, valid bool) {
	valid = cursor.iterator.Prev()
	if !valid {
		return
	}
	return cursor.GetKV()
}

// PrevN decreases the cursor position N times and return a copy of the
// encountered key-value pairs.
func (cursor *PebbleCursor) PrevN(steps uint) (docs map[string][]byte, itemsRemaining bool) {
	docs = make(map[string][]byte)
	for i := uint(0); i < steps; i++ {
		itemsRemaining = cursor.iterator.Prev()
		if !itemsRemaining {
			break
		}
		key, value, _ := cursor.GetKV()
		docs[key] = value
	}
	return
}

// Release the cursor
func (cursor *PebbleCursor) Release() {
	err := cursor.iterator.Close()
	if err != nil {
		err = fmt.Errorf("Release: unexpected error releasing cursor: %w", err)
		slog.Error(err.Error())
	}
}

// Seek returns a cursor with Next() and Prev() iterators
func (cursor *PebbleCursor) Seek(searchKey string) (key string, value []byte, valid bool) {
	bucketKey := cursor.bucketPrefix + searchKey
	valid = cursor.iterator.SeekGE([]byte(bucketKey))
	if !valid {
		return
	}
	return cursor.GetKV()
}

// Skip the cursor forward or backwards. Intended for skipping to an offset when caller
// hasn't retained the curosr.
func (cursor *PebbleCursor) Skip(steps int) (itemsRemaining bool) {
	if steps > 0 {
		for i := 0; i < steps; i++ {
			itemsRemaining = cursor.iterator.Next()
			if !itemsRemaining {
				break
			}
		}
	} else {
		for i := 0; i > steps; i-- {
			itemsRemaining = cursor.iterator.Prev()
			if !itemsRemaining {
				break
			}
		}
	}

	return itemsRemaining
}

// NewPebbleCursor create a pebble storage iterator cursor for a pebble bucket
//
//	bucketID the cursor iterates
//	bucketPrefix
//	iterator is pebble's iterator
func NewPebbleCursor(bucketID string, bucketPrefix string, iterator *pebble.Iterator) *PebbleCursor {

	// TBD: use pebble range keys instead of bucket prefix
	cursor := &PebbleCursor{
		bucketPrefix: bucketPrefix,
		bucketID:     bucketID,
		iterator:     iterator,
	}
	return cursor
}
