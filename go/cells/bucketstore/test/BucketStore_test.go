package bucketstore_test

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand"
	"os"
	"path"
	"testing"
	"time"

	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/cells/bucketstore"
	bucketstore_client "github.com/hiveot/hivekit/go/cells/bucketstore/client"
	"github.com/hiveot/hivekit/go/cells/bucketstore/kvbtreestore"
	"github.com/hiveot/hivekit/go/cells/bucketstore/pebblestore"
	bucketstore_service "github.com/hiveot/hivekit/go/cells/bucketstore/service"
	"github.com/hiveot/hivekit/go/testenv"
	"github.com/hiveot/hivekit/go/utils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testBucketID = "default"

// use in-memory storage
var storageLocation = path.Join(os.TempDir(), "hivekit-test", "bucketstore")

// pick the backend to run the tests on: kvbtre vs pebble
var testBackendType = bucketstore.BackendPebble

// var testBackendType = bucketstore.BackendKVBTree

const (
	doc1ID                    = "doc1"
	doc2ID                    = "doc2"
	deviceTypeSensor          = "sensor"
	propDeviceBattery         = "battery"
	propDeviceTitle           = "tile"
	propDeviceSoftwareVersion = "version"
	propEnvTemperature        = "temperature"
	unitPercent               = "%"
)

var doc1 = []byte(`{
  "id": "doc1",
  "title": "Title of doc 1",
  "@type": "sensor",
  "properties": 
     { "title": {
         "name": "title1" 
       }
     }
}`)
var doc2 = []byte(`{
  "id": "doc2",
  "title": "Title of doc 2",
  "properties": [
     { "title": "title2" }
  ]
}`)

func TestMain(m *testing.M) {
	utils.SetLogging("info", "")
	// os.RemoveAll(storageLocation)
	// os.MkdirAll(storageLocation, 0700)

	res := m.Run()
	os.Exit(res)
}

// Create the bucket store in the given directory using the backend
func openNewStore(storeDir string) (store bucketstore.IBucketStore, err error) {
	err = os.RemoveAll(storeDir)
	err = os.MkdirAll(storageLocation, 0700)
	if err != nil {
		return nil, err
	}
	if testBackendType == bucketstore.BackendPebble {
		store, err = pebblestore.OpenPebbleStore(storeDir)
	} else {
		store, err = kvbtreestore.OpenKVBTreeStore(storeDir)
	}
	return store, err
}

// Create a TD document
func createTD(id string) *wot.TD {
	tdi := &wot.TD{
		ID:         id,
		Title:      fmt.Sprintf("test TD %s", id),
		AtType:     deviceTypeSensor,
		Properties: make(map[string]*wot.PropertyAffordance),
		Events:     make(map[string]*wot.EventAffordance),
	}
	tdi.Properties[propDeviceTitle] = &wot.PropertyAffordance{
		DataSchema: wot.DataSchema{
			Title:       "Sensor title",
			Description: "This is a smart sensor",
			Type:        wot.DataTypeString,
			Default:     "Default value",
		},
	}
	tdi.Properties[propDeviceSoftwareVersion] = &wot.PropertyAffordance{
		DataSchema: wot.DataSchema{
			Title:       "Version",
			Description: "Embedded firmware",
			Type:        wot.DataTypeString,
			Default:     "Default value",
			Const:       "v1.0",
		},
	}
	tdi.Events[propEnvTemperature] = &wot.EventAffordance{
		Title:       "Event 1",
		Description: "ID of this event",
		Data: &wot.DataSchema{
			Type:        wot.DataTypeString,
			Const:       "123",
			Title:       "Event name data",
			Description: "String with friendly name of the event"},
	}
	tdi.Events[propDeviceBattery] = &wot.EventAffordance{
		Title: "Event 2",
		Data: &wot.DataSchema{
			Type:        wot.DataTypeInteger,
			Title:       "Battery level",
			Unit:        unitPercent,
			Description: "Battery level update in % of device"},
	}
	return tdi
}

// AddDocs adds documents doc1, doc2 and given nr additional docs
func addDocs(store bucketstore.IBucketStore, bucketID string, count int) error {
	slog.Info(fmt.Sprintf("Adding %d documents", count))
	const batchSize = 50000
	bucket, _ := store.GetBucket(bucketID)

	// these docs have values used for testing
	err := bucket.Set(doc1ID, doc1)
	if err == nil {
		err = bucket.Set(doc2ID, doc2)
	}
	if err != nil {
		return err
	}

	// breakup in batches to limit the transaction size
	// fill remainder with generated docs
	// don't sort order of id
	iBatch := 0
	docs := make(map[string][]byte)
	for i := count; i > 2; i-- {
		rn := rand.Intn(count * 33) // enough spread to avoid duplicates
		id := fmt.Sprintf("addDocs-%06d", rn)
		td := createTD(id)
		_ = td
		// jsonDoc := []byte("hello world")
		jsonDoc, _ := json.Marshal(td) // 900msec
		docs[id] = jsonDoc
		// restart the batch
		iBatch++
		// close the bucket/transaction and reopen
		if iBatch == batchSize {
			err = bucket.SetMultiple(docs)
			if err == nil {
				err = bucket.Close()
			}
			if err != nil {
				panic(fmt.Sprintf("SetMultiple failed: %s", err))
			}
			// next batch
			docs = make(map[string][]byte)
			bucket, _ = store.GetBucket(bucketID)
			iBatch = 0
		}

	}
	// finish the remainder
	_ = bucket.SetMultiple(docs)
	err = bucket.Close()
	slog.Info("Added records to the store", "count", count)
	return err
}

func startServer(t *testing.T) (bucketstore.IBucketStoreService, func(), error) {
	m, err := bucketstore_service.NewBucketStoreService("", storageLocation, testBackendType)
	require.NoError(t, err)
	return m, func() {
		m.Stop()
	}, err
}

// Generic store store testcases
func TestStartStop(t *testing.T) {
	t.Logf("---%s---\n", t.Name())

	m, stopFn, err := startServer(t)
	_ = m
	require.NoError(t, err)
	defer stopFn()
}

func TestAllBackends(t *testing.T) {
	t.Logf("---%s---\n", t.Name())

	backends := []string{bucketstore.BackendPebble, bucketstore.BackendKVBTree}
	for _, backend := range backends {
		testBackendType = backend
		// Generic directory store testcases
		t.Run("TestStartStop-"+backend, TestStartStop)
		t.Run("TestCreateStoreBadFolder-"+backend, TestCreateStoreBadFolder)
		t.Run("TestCreateStoreReadOnlyFolder-"+backend, TestCreateStoreReadOnlyFolder)
		t.Run("TestCreateStoreCantReadFile-"+backend, TestCreateStoreCantReadFile)
		t.Run("TestWriteRead-"+backend, TestWriteRead)
		t.Run("TestWriteBadData-"+backend, TestWriteBadData)
		t.Run("TestWriteReadMultiple-"+backend, TestWriteReadMultiple)
		t.Run("TestSeek-"+backend, TestSeek)
		t.Run("TestPrevNextN-"+backend, TestPrevNextN)
	}
}

// Generic directory store testcases
func TestOpenClose(t *testing.T) {

	t.Logf("---%s---\n", t.Name())
	store, err := openNewStore(storageLocation)
	require.NoError(t, err)
	err = store.Close()
	assert.NoError(t, err)
}

func TestCreateStoreBadFolder(t *testing.T) {
	t.Logf("---%s---\n", t.Name())
	badDir := "/folder/does/not/exist/"
	_, err := openNewStore(badDir)
	assert.Error(t, err)
}

func TestCreateStoreReadOnlyFolder(t *testing.T) {
	t.Logf("---%s---\n", t.Name())
	badDir := "/var/"
	_, err := openNewStore(badDir)
	assert.Error(t, err)
}

func TestCreateStoreCantReadFile(t *testing.T) {
	t.Logf("---%s---\n", t.Name())
	badDir := "/bin"
	_, err := openNewStore(badDir)
	assert.Error(t, err)
}

func TestWriteRead(t *testing.T) {
	t.Logf("---%s---\n", t.Name())
	const id1 = "id1"
	const id5 = "id5"
	const id22 = "id22"

	store, err := openNewStore(storageLocation)
	assert.NoError(t, err)
	err = addDocs(store, testBucketID, 3)

	bucket, err := store.GetBucket(testBucketID)
	assert.NoError(t, err)
	assert.NotNil(t, bucket)

	require.NoError(t, err)

	// write docs
	td1 := createTD(id1)
	td1json, _ := json.Marshal(td1)
	err = bucket.Set(id1, td1json)
	assert.NoError(t, err)
	td22 := createTD(id22)
	td22json, _ := json.Marshal(td22)
	err = bucket.Set(id22, td22json)
	assert.NoError(t, err)
	td5 := createTD(id5)
	td5json, _ := json.Marshal(td5)
	err = bucket.Set(id5, td5json)
	assert.NoError(t, err)

	// kvstore flushes to file in autosave loop every 3 seconds
	// needs to be tested
	t.Log("sleeping for 4 seconds to have kvstore flush everything in autosave")
	time.Sleep(time.Second * 4)

	err = bucket.Close()
	assert.NoError(t, err)
	err = store.Close()
	assert.NoError(t, err)
	time.Sleep(time.Second)

	// --- reopen ---
	if testBackendType == bucketstore.BackendPebble {
		store, err = pebblestore.OpenPebbleStore(storageLocation)
	} else {
		store, err = kvbtreestore.OpenKVBTreeStore(storageLocation)
	}

	require.NoError(t, err)
	bucket, err = store.GetBucket(testBucketID)
	assert.NotNil(t, bucket)

	// Read and compare
	resp, err := bucket.Get(id22)
	require.NoError(t, err)
	if assert.NotNil(t, resp) {
		assert.Equal(t, td22json, resp)
	}
	resp, err = bucket.Get(id1)
	require.NoError(t, err)
	if assert.NotNil(t, resp) {
		assert.Equal(t, td1json, resp)
	}
	resp, err = bucket.Get(id5)
	require.NoError(t, err)
	if assert.NotNil(t, resp) {
		assert.Equal(t, td5json, resp)
	}

	bucketInfo := bucket.Info()
	assert.NotEmpty(t, bucketInfo.DataSize)
	storeInfo := store.Info()
	assert.NotEmpty(t, storeInfo.DataSize)

	// Delete
	err = bucket.Delete(id1)
	assert.NoError(t, err)
	time.Sleep(time.Millisecond)
	resp, err = bucket.Get(id1)
	assert.Error(t, err)
	assert.Nil(t, resp)

	err = bucket.Close()
	assert.NoError(t, err)
	err = store.Close()
	assert.NoError(t, err)

	// Read again should fail
	// (pebble throws a panic :()
	//_, err = store.Get(testBucketID, doc1ID)
	//assert.Error(t, err)
}

func TestWriteBadData(t *testing.T) {
	store, err := openNewStore(storageLocation)
	require.NoError(t, err)
	defer store.Close()
	bucket, _ := store.GetBucket(testBucketID)
	defer bucket.Close()
	// not json
	err = bucket.Set(doc1ID, []byte("not-json"))
	assert.NoError(t, err)
	// missing key
	err = bucket.Set("", []byte("{}"))
	assert.Error(t, err)

}

func TestWriteReadMultiple(t *testing.T) {
	t.Logf("---%s---\n", t.Name())
	const id1 = "id1"
	const id5 = "id5"
	const id22 = "id22"
	docs := make(map[string][]byte)

	store, err := openNewStore(storageLocation)
	require.NoError(t, err)
	err = addDocs(store, testBucketID, 3)
	require.NoError(t, err)

	bucket, _ := store.GetBucket(testBucketID)
	assert.NotNil(t, bucket)
	defer store.Close()
	defer bucket.Close() // last defer completes first

	// write docs
	docs[id1], _ = json.Marshal(createTD(id1))
	docs[id22], _ = json.Marshal(createTD(id22))
	docs[id5], _ = json.Marshal(createTD(id5))
	err = bucket.SetMultiple(docs)
	assert.NoError(t, err)

	// Read and compare

	resp, err := bucket.GetMultiple([]string{id22, id1, id5})
	assert.NoError(t, err)
	assert.Equal(t, docs[id1], resp[id1])
	assert.Equal(t, docs[id5], resp[id5])
	assert.Equal(t, docs[id22], resp[id22])

	// Delete
	err = bucket.Delete(id1)
	assert.NoError(t, err)
	resp2, err := bucket.GetMultiple([]string{id22, id1, id5})
	assert.NoError(t, err)
	assert.Equal(t, 2, len(resp2))
}

func TestSeek(t *testing.T) {
	t.Logf("---%s---\n", t.Name())
	const docsCount = 1000
	const seekCount = 200
	const base = 300

	store, err := openNewStore(storageLocation)
	require.NoError(t, err)
	defer store.Close()

	err = addDocs(store, testBucketID, docsCount)
	require.NoError(t, err)

	// give this some time to settle so there isn't a modification during iteration
	time.Sleep(time.Millisecond * 1)

	bucket, _ := store.GetBucket(testBucketID)
	require.NotNil(t, bucket)
	defer bucket.Close()

	// set cursor 'base' records forward
	cursor, err := bucket.Cursor()
	require.NoError(t, err)

	//// last should work  without seek
	//k, v, valid := cursor.Last()
	//_ = k
	//_ = v
	//assert.True(t, valid)

	k1, v1, valid := cursor.First()
	slog.Info("cursor.First", "key", k1)
	require.True(t, valid)

	assert.True(t, valid)
	for i := 0; i < base; i++ {
		k1, v1, valid = cursor.Next()
		assert.True(t, valid)

		// seek should yield the same result
		k2, v2, valid2 := cursor.Seek(k1)
		assert.True(t, valid2)
		assert.Equal(t, k1, k2, "keys mismatch")
		require.Equal(t, v1, v2, "values mismatch. Using backend: "+testBackendType)
	}
	// k1 now holds the key at the base Nth record

	// seek of the current key should bring us back here, at the base Nth record
	k2, v2, valid2 := cursor.Seek(k1)
	require.True(t, valid2)
	require.Equal(t, k1, k2)
	require.Equal(t, v1, v2, "v1 != v2; using backend: "+testBackendType)

	// test that keys increment
	for i := 0; i < seekCount; i++ {
		k, v, valid := cursor.Next()
		require.GreaterOrEqual(t, k, k2)
		assert.True(t, valid)
		if !assert.NotEmpty(t, v) {
			slog.Info("unexpected")
		}
		k2 = k
	}

	// step seekCount nr backwards should lead us right back to k1
	k2, v2, valid2 = cursor.Prev()
	require.True(t, valid2)
	assert.NotEmpty(t, k2)
	assert.NotEmpty(t, v2)
	for i := 1; i < seekCount; i++ {
		k, v, valid := cursor.Prev()
		assert.True(t, valid)
		require.LessOrEqual(t, k, k2)
		if !assert.NotEmpty(t, v) {
			slog.Info("unexpected")
		}
		k2 = k
	}
	// how to test Last?
	_, _, valid = cursor.Last()
	assert.True(t, valid)
	assert.Equal(t, k1, k2)
	cursor.Release()
}

func TestPrevNextN(t *testing.T) {
	t.Logf("---%s---\n", t.Name())
	const count = 1000
	const seekCount = 200
	// const base = 500

	// setup
	store, err := openNewStore(storageLocation)
	require.NoError(t, err)
	err = addDocs(store, testBucketID, count)
	require.NoError(t, err)
	bucket, _ := store.GetBucket(testBucketID)
	require.NotNil(t, bucket)
	defer store.Close()
	defer bucket.Close()

	// test NextN
	cursor, err := bucket.Cursor()
	require.NoError(t, err)
	// TBD: 2026-01 during testing this sometimes returns a buffer filled with FF's. Can't reproduce.
	k1, v1, valid := cursor.First()
	assert.True(t, valid)
	assert.NotEmpty(t, v1)
	docs, itemsRemaining := cursor.NextN(seekCount)
	assert.True(t, itemsRemaining)
	assert.Equal(t, seekCount, len(docs))

	docs2, itemsRemaining := cursor.PrevN(seekCount - 1)
	assert.True(t, itemsRemaining)
	assert.Equal(t, seekCount-1, len(docs2))

	// one step further we're at the beginning again
	k2, v2, valid2 := cursor.Prev()
	assert.True(t, valid2)
	assert.Equal(t, k1, k2)
	assert.Equal(t, v1, v2, "cursor.First() failed with backend:"+testBackendType)

	cursor.Release()
}

//func TestQuery(t *testing.T) {
//	store, err := createNewStore()
//	require.NoError(t, err)
//	err = addDocs(store, 20)
//	require.NoError(t, err)
//
//	// filter on key 'id' == doc1
//	//args := &svc.Query_Args{JsonPathQuery: `$[?(@.id=="doc1")]`}
//	jsonPath := `$[?(@.id=="doc1")]`
//	resp, err := store.Query(jsonPath, 0, 0, nil)
//	require.NoError(t, err)
//	assert.NotEmpty(t, resp)
//
//	// regular nested filter comparison. note that a TD does not hold values
//	jsonPath = `$[?(@.properties.title.name=="title1")]`
//	resp, err = store.Query(jsonPath, 0, 0, nil)
//	require.NoError(t, err)
//	assert.NotEmpty(t, resp)
//
//	// filter with nested notation. some examples that return a list of TDs matching the filter
//	//res, err = fileStore.Query(`$[?(@.properties.title.value=="title1")]`, 0, 0)
//	// res, err = fileStore.Query(`$[?(@.*.title.value=="title1")]`, 0, 0)
//	// res, err = fileStore.Query(`$[?(@['properties']['title']['value']=="title1")]`, 0, 0)
//	jsonPath = `$[?(@..title.name=="title1")]`
//	resp, err = store.Query(jsonPath, 0, 0, nil)
//	assert.NoError(t, err)
//
//	// these only return the properties - not good
//	// res, err = fileStore.Query(`$.*.properties[?(@.value=="title1")]`, 0, 0) // returns list of props, not tds
//	//res, err = fileStore.Query(`$.*.*[?(@.value=="title1")]`, 0, 0) // returns list of props, not tds
//	// res, err = fileStore.Query(`$[?(@...value=="title1")]`, 0, 0)
//	assert.NotEmpty(t, resp)
//
//	// filter with bracket notation
//	jsonPath = `$[?(@["id"]=="doc1")]`
//	resp, err = store.Query(jsonPath, 0, 0, nil)
//	require.NoError(t, err)
//	assert.NotEmpty(t, resp)
//
//	// filter with bracket notation and current object literal (for search @type)
//	// only supported by: ohler55/ojg
//	jsonPath = `$[?(@['@type']=="sensor")]`
//	resp, err = store.Query(jsonPath, 0, 0, nil)
//	assert.NoError(t, err)
//	assert.Greater(t, len(resp), 1)
//
//	// bad query expression
//	jsonPath = `$[?(.id=="doc1")]`
//	resp, err = store.Query(jsonPath, 0, 0, nil)
//	assert.Error(t, err)
//}

// tests to figure out how to use jp parse with bracket notation
//func TestQueryBracketNotationA(t *testing.T) {
//	store := make(map[string]interface{})
//	query1 := `$[?(@['type']=="type1")]`
//	query2 := `$[?(@['@type']=="sensor")]`
//
//	jsonDoc := `{
//		"thing1": {
//			"id": "thing1",
//			"type": "type1",
//			"@type": "sensor",
//			"properties": {
//				"title": "title1"
//			}
//		},
//		"thing2": {
//			"id": "thing2",
//			"type": "type2",
//			"@type": "sensor",
//			"properties": {
//				"title": "title1"
//			}
//		}
//	}`
//
//	err := json.Decode([]byte(jsonDoc), &store)
//	assert.NoError(t, err)
//
//	jpExpr, err := jp.ParseString(query1)
//	assert.NoError(t, err)
//	result := jpExpr.Get(store)
//	assert.NotEmpty(t, result)
//
//	jpExpr, err = jp.ParseString(query2)
//	assert.NoError(t, err)
//	result = jpExpr.Get(store)
//	assert.NotEmpty(t, result)
//}

// tests to figure out how to use jp parse with bracket notation
//func TestQueryBracketNotationB(t *testing.T) {
//	//store := make(map[string]interface{})
//	queryString := "$[?(@['@type']==\"sensor\")]"
//	id1 := "thing1"
//	id2 := "thing2"
//	td1 := things.ThingDescription{
//		ID:         id1,
//		Title:      "test TD 1",
//		AtType:     string(vocab.DeviceTypeSensor),
//		Properties: make(map[string]*things.PropertyAffordance),
//	}
//	//td1 := things.CreateTD(id1, "test TD", vocab.DeviceTypeSensor)
//	td1.Properties[vocab.PropNameTitle] = &things.PropertyAffordance{
//		DataSchema: things.DataSchema{
//			Title: "Sensor title",
//			Type:  wot.DataTypeString,
//		},
//	}
//	td1.Properties[vocab.PropNameValue] = &things.PropertyAffordance{
//		DataSchema: things.DataSchema{
//			Title: "Sensor value",
//			Type:  wot.DataTypeNumber,
//		},
//	}
//
//	td2 := things.ThingDescription{
//		ID:         id2,
//		Title:      "test TD 2",
//		AtType:     string(vocab.DeviceTypeSensor),
//		Properties: make(map[string]*things.PropertyAffordance),
//	}
//	td2.Properties[vocab.PropNameTitle] = &things.PropertyAffordance{
//		DataSchema: things.DataSchema{
//			Title: "The switch",
//			Type:  wot.DataTypeBool,
//		},
//	}
//
//	store, err := createNewStore()
//	require.NoError(t, err)
//
//	//td1json, err := json.MarshalIndent(td1, "", "")
//	td1json, err := json.Marshal(&td1)
//	td2json, err := json.Marshal(&td2)
//	_ = store.Write(id1, string(td1json))
//	err = store.Write(id2, string(td2json))
//	assert.NoError(t, err)
//
//	// query returns 2 sensors.
//	resp, err := store.Query(queryString, 0, 0, nil)
//	require.NoError(t, err)
//	require.Equal(t, 2, len(resp))
//
//	var readTD1 things.ThingDescription
//	err = json.Decode([]byte(resp[0]), &readTD1)
//	require.NoError(t, err)
//	read1type := readTD1.AtType
//	assert.Equal(t, string(vocab.DeviceTypeSensor), read1type)
//}

// test query with reduced list of IDs
//func TestQueryFiltered(t *testing.T) {
//	queryString := "$..id"
//
//	store, err := createNewStore()
//	require.NoError(t, err)
//	_ = addDocs(store, 10)
//
//	// result of a normal query
//	resp, err := store.Query(queryString, 0, 0, nil)
//	require.NoError(t, err)
//	assert.Equal(t, 10, len(resp))
//}

func TestGetSetMsgAPI(t *testing.T) {
	t.Logf("---%s---\n", t.Name())
	clientID := "client1"
	storeThingID := bucketstore.BucketStoreCellType
	key1 := "key1"
	key2 := "key2"
	key3 := "key3"
	val1 := "value1"
	val2 := ""
	val3 := "value3"

	m, stopFn, err := startServer(t)
	require.NoError(t, err)
	defer stopFn()
	tp := testenv.NewTestTransport(clientID, m)
	cl := bucketstore_client.NewBucketStoreMsgClient(storeThingID, tp)
	err = cl.Set(key1, val1)
	require.NoError(t, err)

	doc1, err := cl.Get(key1)
	require.NoError(t, err)
	assert.Equal(t, val1, doc1)

	// expect only a single result
	keys := []string{key1, key2}
	docs, err := cl.GetMultiple(keys)
	require.NoError(t, err)
	require.Len(t, docs, 1)
	assert.Equal(t, val1, docs[key1])

	// add second and third keys and expect 2 results
	kvmap2 := map[string]string{
		key2: val2,
		key3: val3,
	}
	err = cl.SetMultiple(kvmap2)
	require.NoError(t, err)

	keys = []string{key1, key2, key3}
	docs, err = cl.GetMultiple(keys)
	require.NoError(t, err)
	require.Len(t, docs, 3)
	assert.Equal(t, val2, docs[key2])

	// last, delete 1st
	err = cl.Delete(key1)
	require.NoError(t, err)
	val1b, err := cl.Get(key1)
	assert.Error(t, err)
	assert.Empty(t, val1b)

}
