package directory

import (
	_ "embed"

	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/api/wot"
)

// Embed the directory TM
//
//go:embed "directory-td.json"
var DirectoryTDJson []byte

// var TDNotFoundError = errors.New("TD Not Found")

// property, event and action names
const (
	// Property names
	PropDataSize = "dataSize"
	PropNrThings = "nrThings"
)

// two cells, the service and optional http server
const (
	// DirectoryServiceCellType identifies the directory service type
	// for cells and @type in its TD.
	// Note that the TD also includes the "ThingDirectory" in @type as per specification.
	DirectoryServiceCellType = "hivekit:directory"

	// DirectoryHttpCellType identifies the http API for the directory service
	// Place this service before any middleware so that requests are logged and authorized.
	DirectoryHttpCellType = "hivekit:directory:http"
)

// Default limit in retrieving things
const DefaultLimit = 300

// events, properties and actions
// these names must match the TD
const (
	ThingsProp        = "things"
	ThingUpdatedEvent = "thingUpdated"
	ThingDeletedEvent = "thingDeleted"
	CreateThingAction = "createThing"
	DeleteThingAction = "deleteThing"
	// another service in the chain can retrieve the directory TDD using this action
	RetrieveTDDAction       = "retrieveTDD"
	RetrieveThingAction     = "retrieveThing"
	RetrieveAllThingsAction = "retrieveAllThings"
	UpdateThingAction       = "updateThing"
)

// The handler of TD write requests
// This returns the original or a modified TD
// This returns an error if writing the TD is not allowed.
//
// clientID is the account ID of the client writing the TD, eg the device.
type WriteTDHook func(clientID string, tdoc *wot.TD) (*wot.TD, error)

// The handler of deleting TD requests
// This returns an error if deleting the TD is not allowed.
//
// clientID is the account ID of the client writing the TD, eg the device.
type DeleteTDHook func(clientID string, thingID string) error

// Information of the thing registrations for a client account.
type RegistrationInfo struct {
	// The clientID of the device managing the Things.
	ClientID string
	// ThingIDs of the devices it has registered
	ThingIDs []string
}

// RetrieveAllThingsArgs defines the arguments of the retrieveAllThings action
// Read all TDs - Read a batch of TD documents
type RetrieveAllThingsArgs struct {

	// Limit with Limit
	//
	// Maximum number of documents to return
	Limit int `json:"limit,omitempty"`

	// Offset with Offset
	//
	// Start index in the list of TD documents
	Offset int `json:"offset,omitempty"`
}

// RetrieveAllThingsOutput output of the retrieveAllThings action
type RetrieveAllThingsOutput []string

// Directory http server as per https://w3c.github.io/wot-discovery/#exploration-directory-api
// This acts as a simple http transport server and should be placed ahead of
// the DirectoryService cell chain as it converts http requests to RRN messages.
type IDirectoryHttpServer interface {
	api.ITransportServer
}

// IDirectoryService defines the interface of the directory service
type IDirectoryService interface {
	api.IHiveCell

	// CreateThing creates or updates the TD in the directory.
	// If the thing doesn't exist in the directory it is added.
	//
	// Only devices can create the TD of things that use reverse connections.
	//
	// Administrators can upload TDs using their own account but only for
	// stand-alone devices. Reverse connected devices upload their own TD.
	//
	//	senderID is the client ID of the device or user that uploads the TD
	//	tdJSON is the TD document to upload
	//
	CreateThing(senderID string, tdJSON string) error

	// DeleteThing removes a Thing TD document from the directory
	DeleteThing(senderID string, thingID string) error

	// Return an instance of a TD from the store.
	// These TD's are cached so successive requests do not parse the json each time.
	GetTD(thingID string) (*wot.TD, error)

	// Return the Directory TD
	GetTDD() *wot.TD

	// RetrieveThing returns a JSON encoded TD document
	RetrieveThing(thingID string) (tdJSON string, err error)

	// RetrieveAllThings returns a batch of TD documents
	// This returns a list of JSON encoded digital twin TD documents
	RetrieveAllThings(offset int, limit int) (tdList []string, err error)

	// Install a hook that is called when a Thing is writing its TD to the directory.
	// This hook returns the TD that is actually written.
	// Intended for updating forms and for supporting the digital twin concept.
	//
	//  thingID is the ID whose thing is written.
	//  tdi is the TD instance, or nil if the thing TD is deleted.
	SetTDHooks(writeTDHandler WriteTDHook, deleteTDHandler DeleteTDHook)

	// UpdateThing replaces the TD in the store.
	// If the thing doesn't exist in the store it is added.
	//
	//	senderID is the clientID of the device or user uploading the TD
	//	tdJSON is the TD document
	UpdateThing(senderID string, tdJSON string) error
}
