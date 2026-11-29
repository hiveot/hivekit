package internal

import (
	"fmt"
	"log/slog"

	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/cells"
	"github.com/hiveot/hivekit/go/cells/directory"
	"github.com/teris-io/shortid"
)

// Implementation of the directory client
//
// Tip: This client can be used as a directory cache for the Router so the router
// can determine how to connect to remote things. Manually: Provide the router
// with the GetTD method provided by this directory. Factory: use a recipe that
// includes the directory service or client. The router factory function will
// look for a either cell (DirectoryServiceCellType or DirectoryClientCellType).
//
// This client is intended for consumers. Devices should use the standalone UpdateTD
// method to publish their TD(s) to the discovery or directory server.
type DirectoryClientImpl struct {
	*cells.HiveCellBase

	// configuration folder potentially containing a TDD file
	configDir string

	// TBD: should the directory cache support the filesystem for out-of-band TDs?
	cache *DirectoryCacheImpl

	// The directory thingID
	dirThingID string

	// the directory TD used to connect to the directory server.
	// not needed if a gateway connection exists and dirThingID is known.
	dirTD *wot.TD
}

// Send a request to the directory server.
//
// This requires that the directory thingID is known.
// If no TDD is set then just send the request without it. In case of a gateway
// connection, it goes straight to the directory service.
//
// Use the TDD ThingID if known. Otherwise fall back to the default directory ThingID.
func (cl *DirectoryClientImpl) _sendServerRequest(
	op string, action string, input any, output any) (err error) {

	if cl.dirThingID == "" {
		// this is only going to work if the chain leads to the directory service
		err = fmt.Errorf("Directory thingID is not known.")
	} else {

		// this assumes that the chain knows how to reach the directory server.
		// This is not a concern of this cell though.
		err = cl.Rpc(op, cl.dirThingID, action, input, output)
	}
	if err != nil {
		slog.Info(fmt.Sprintf("_sendServerRequest to '%s': op '%s/%s' failed: %s",
			cl.dirThingID, op, action, err.Error()))
		// this is not an error as the thingID might simply not exist
	}
	return err
}

// Return the local cache of Things
func (cl *DirectoryClientImpl) Cache() directory.IDirectoryCache {
	return cl.cache
}

// Create a Thing in the directory
func (cl *DirectoryClientImpl) CreateThing(tdJson string) (err error) {
	_, err = cl.cache.ImportTDJson(tdJson)
	if err != nil {
		return err
	}

	// This client doesnt make assumptions on how it is connected.
	// If a sink downstream is connected to a gateway then this will work, otherwise it a TDD is required.
	err = cl._sendServerRequest(
		wot.OpInvokeAction, directory.CreateThingAction, tdJson, nil)
	return err
}

// Send request to delete a TD
// If no TDD is set then this removes the TD from the cache and an error is returned.
func (cl *DirectoryClientImpl) DeleteThing(thingID string) (err error) {
	cl.cache.RemoveTD(thingID)

	// This client doesnt make assumptions on how it is connected.
	// If the cell downstream is connected to a gateway then this will work, otherwise it a TDD is required.
	err = cl._sendServerRequest(
		wot.OpInvokeAction, directory.DeleteThingAction, thingID, nil)
	return err
}

// Get the TD for the given thing ID
func (cl *DirectoryClientImpl) GetTD(thingID string) (*wot.TD, error) {
	// cant get the TDD this way as it needs the TDD
	if thingID == cl.dirThingID {
		if cl.dirTD != nil {
			return cl.dirTD, nil
		} else {
			return nil, fmt.Errorf("GetTD: Can't reach directory. No TDD with ID '%s'", thingID)
		}
	}
	tdoc, err := cl.RetrieveThing(thingID)
	return tdoc, err
}

// Receive notifications from the directory service to update the directory
// TODO:
// 1. update TD from directory events
// 2. handle TDD discovery notification and subscribe to the directory server
func (cl *DirectoryClientImpl) HandleNotification(notif *msg.NotificationMessage) {
	cl.HiveCellBase.HandleNotification(notif)
}

// Receive requests.
//
// This updates the cache if someone publishes a TD.
// Primarily intended for testing if cells publish a TD.
func (cl *DirectoryClientImpl) HandleRequest(req *msg.RequestMessage, replyTo msg.ResponseHandler) error {

	if req.Operation == wot.OpInvokeAction && req.Name == directory.UpdateThingAction {
		var tdocJSON string
		err := req.DecodeInput(&tdocJSON)
		if err == nil {
			tdoc, err := wot.UnmarshalTD(tdocJSON)
			if err == nil {
				cl.cache.ImportTD(tdoc)

				err = cl.HiveCellBase.HandleRequest(req, replyTo)
				_ = err
				if err != nil {
					// ignore undeliverable errors as the goal seems to be to update the local cache
					// most likely a test case
					resp := req.CreateResponse(nil, nil)
					replyTo(resp)
				}
				return nil
			}
		}
	}
	return cl.HiveCellBase.HandleRequest(req, replyTo)
}

// Retrieve a Thing TD from the cache or remote
func (cl *DirectoryClientImpl) RetrieveThing(thingID string) (tdoc *wot.TD, err error) {

	if thingID == "" {
		return nil, fmt.Errorf("RetrieveThing: no thingID provided")
	}
	// first try the cache
	tdoc = cl.cache.GetThing(thingID)
	if tdoc != nil {
		return tdoc, nil
	}

	// This requires a TDD or a gateway connection
	var tdJson string
	if cl.dirTD != nil {
		err = cl._sendServerRequest(
			wot.OpInvokeAction, directory.RetrieveThingAction, thingID, &tdJson)
	} else if thingID == cl.dirThingID {
		// Problem: the router uses getTD to obtain the TD, but if
		// there is no directory and no connection then this will start
		// to loop.
		// option1: don't use directory client with the router
		//          doesnt work
		// option2: router shouldnt call getTD for the directory
		//          dir client can have it cached
		// option3: the router provided getTD blocks request for directory TD
		// option4: router requires a directory TD to be provided instead of
		//          get TD for it.
		// option 5: router must be provided a directory TD unless it has a connection.
		//
		err = fmt.Errorf("RetrieveThing: directory TD '%s' not found", thingID)
	} else {
		// If a gateway connection exists then this should reach the server
		// without it, this fails.
		err = cl._sendServerRequest(
			wot.OpInvokeAction, directory.RetrieveThingAction, thingID, &tdJson)
	}
	if err != nil {
		return nil, err
	}
	tdoc, err = cl.cache.ImportTDJson(tdJson)
	return tdoc, err
}

// Retrieve all things in the directory.
//
// This loads all things from the remote directory. If the directory is
// not reachable, fall back to the local cache.
// This fails if the Directory ThingID is not set.
func (cl *DirectoryClientImpl) RetrieveAllThings(offset int, limit int) (tdList []*wot.TD, cacheOnly bool) {

	// This client doesnt make assumptions on how it is connected.
	// If the cell downstream is connected to a gateway then this will work, otherwise it a TDD is required.

	args := directory.RetrieveAllThingsArgs{
		Offset: offset,
		Limit:  limit,
	}
	var tdJsonList []string
	err := cl._sendServerRequest(
		wot.OpInvokeAction, directory.RetrieveAllThingsAction, args, &tdJsonList) //&tdJsonList)
	if err == nil {
		// import them into the cache
		tdList = make([]*wot.TD, 0, len(tdJsonList))
		for _, tdJson := range tdJsonList {
			tdoc, err := cl.cache.ImportTDJson(tdJson)
			if err == nil {
				tdList = append(tdList, tdoc)
			}
		}
	}
	tdList = cl.cache.GetAllThings(offset, limit)
	cacheOnly = err != nil
	return tdList, cacheOnly
}

// Set the directory TD to use and include it in the local cache
func (cl *DirectoryClientImpl) SetTDD(tdd *wot.TD) {
	cl.dirTD = tdd
	cl.dirThingID = tdd.ID
	cl.cache.ImportTD(tdd)
}

// Start subscribes to update notifications from the server
// This requires the directory server thingID
func (cl *DirectoryClientImpl) Start() {
	if cl.dirThingID != "" {
		err := cl._sendServerRequest(wot.OpSubscribeAllEvents, "", nil, nil)
		_ = err
	}
}

// Update a Thing in the directory and in the local cache.
func (cl *DirectoryClientImpl) UpdateThing(tdJson string) (err error) {
	_, err = cl.cache.ImportTDJson(tdJson)
	if err != nil {
		return err
	}
	err = cl._sendServerRequest(wot.OpInvokeAction, directory.UpdateThingAction, tdJson, nil)
	return err
}

// NewDirectoryClientImpl creates a ready-to-use DirectoryClient instance for consumers which
// uses RRN messages for communicating with the directory server.
//
// Use the sink to link to a transport client for delivering directory requests.
//
// Call Start to subscribe to directory notifications from the server.
//
//	dirTD is the directory TD from external source. Use SetTDD if not yet available.
//	sink handles requests for the directory server and returns notifications. nil to set manually.
func NewDirectoryClientImpl(
	dirTD *wot.TD, sink api.IHiveCell) *DirectoryClientImpl {

	thingID := directory.DirectoryClientCellType + "-" + shortid.MustGenerate()
	cl := &DirectoryClientImpl{
		HiveCellBase: cells.NewHiveCellBase(thingID),
		cache:        NewDirectoryCacheImpl(),
		// use the default thingID or set dirTD if provided.
		dirThingID: directory.DirectoryServiceCellType,
	}
	if dirTD != nil {
		cl.SetTDD(dirTD)
	}
	if sink != nil {
		cl.SetRequestSink(sink)
		// notifications returned are passed to this client (if any subscriptions are made)
		sink.SetNotificationSink(cl)
	}

	// TODO: support for loading TDD from file?
	// if dirTDD == nil {
	// 	dirTDDPath := path.Join(configDir, directory.ConfigTDDFilename)
	// 	dirTDD, err = td.ReadTDFromFile(dirTDDPath)
	// 	// not having a TDD is not fatal
	// 	err = nil
	// }
	var _ directory.IDirectoryClient = cl // interface check
	return cl
}
