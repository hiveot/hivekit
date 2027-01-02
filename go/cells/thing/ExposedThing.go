package thing

import (
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"math"
	"sync"

	"github.com/cstockton/go-conv"
	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/cells"
	"github.com/hiveot/hivekit/go/cells/directory"
	"github.com/teris-io/shortid"
)

const ExposedThingCellType = "hivekit:exposedthing"

// ExposedThing is a cell representing an Exposed Thing for IoT device operations using the
// standard RRN (request-response-notification) messages. The RRN interface is
// used by all HiveOT cells.
//
// This cell is intended to help building a 'ExposedThing' by:
//   - track ExposedThing status with SetState and GetState
//   - methods for publishing property updates, events, action status and TDs
//     automatic update of property, event and action state when using publish methods
//   - handle read requests for property, event and action status
//   - hook for handling requests directed at the ExposedThing
//
// Usage:
//  1. Set this cell as the request sink of a transport connection so it can receive requests
//  2. Set this cell notification sink to the transport connection so it can publish notifications
//  3. Set this cell request sink to other cells that handle server side requests.
//
// Therefore if no appRequestHandler is set, then do not set the request sink to
// the connection for use to send requests.
type ExposedThing struct {
	*cells.HiveCellBase

	// appRequestHook is the application handler of requests addressed to this cell.
	//
	// HandleRequest will invoke this callback or forward requests not destined for
	// this cell (cellID != request.ThingID) to requestSink.
	appRequestHook msg.RequestHandler

	mux sync.RWMutex

	// The TD describing the properties, events and actions used here
	// tdoc     *wot.TD
	// tdocJSON string

	// Exposed Thing State with last known properties, events and actions of this thing
	state ExposedThingState
}

// exceeds determines if the difference between old and new values exceed a value
// intended for integers and floats only.
func (eThing *ExposedThing) exceeds(value any, oldValue any, minDiff float64) bool {
	if value == nil || oldValue == nil {
		return true
	}
	switch typedVal := value.(type) {
	case float32, float64:
		newFloat, err := conv.Float64(typedVal)
		oldFloat, err2 := conv.Float64(oldValue)
		diffFloat := math.Abs(newFloat - oldFloat)
		hasDiff := err != nil || err2 != nil || diffFloat > minDiff
		return hasDiff
	case int, int32, int64, uint, uint32, uint64:
		oldInt, err := conv.Int64(oldValue)
		newInt, err2 := conv.Int64(typedVal)
		diffInt := newInt - oldInt
		if diffInt < 0 {
			diffInt = -diffInt
		}
		minDiffInt, _ := conv.Int64(minDiff)
		hasDiff := err != nil || err2 != nil || diffInt > minDiffInt
		return hasDiff
	default:
		return true
	}
}

// Return the JSON with the TD of this exposed thing and (optionally) all the things
// that are managed by it.
// Intended for use by consumers/gateway that want to know what is available,
// espially from devices that manage nested Things like zwave, 1-wire, etc.
//
// List of TD's in JSON
// func (eThing *ExposedThing) GetAllThings() []string {
// 	return []string{eThing.tdocJSON}
// }

// Get the latest published event value
func (eThing *ExposedThing) GetEvent(name string) (tv *msg.ThingValue) {
	return eThing.state.GetEvent(name)
}

// Get the latest published property value
func (eThing *ExposedThing) GetProperty(name string) (tv *msg.ThingValue) {
	return eThing.state.GetProperty(name)
}

// HandleReadRequests handles reading of actions, events, and properties for a nested thing.
//
// This returns nil if the request was handled or an error if this is not a valid read request
// or the thingID is unknown.
//
// Additional thingIDs can be supported by publishing their properties/events.
func (eThing *ExposedThing) HandleReadRequests(req *msg.RequestMessage, replyTo msg.ResponseHandler) (err error) {
	var output any

	eThing.mux.RLock()
	defer eThing.mux.RUnlock()

	switch req.Operation {

	case wot.HTOpReadAllEvents:
		// Read HTOpReadAllEvents returns a map of ThingValues
		output = eThing.state.GetAllEvents()

	case wot.OpReadAllProperties:
		// Read OpReadAllProperties returns a map of ThingValues
		output = eThing.state.GetAllProperties()

	case wot.HTOpReadEvent:
		output = eThing.state.GetEvent(req.Name)
		if output == nil {
			err = fmt.Errorf("Unknown event '%s'", req.Name)
		}

	case wot.OpReadProperty:
		// Read property returns its ThingValue
		val := eThing.state.GetProperty(req.Name)
		if val == nil {
			err = fmt.Errorf("Unknown property '%s'", req.Name)
		} else {
			// within hiveot properties are transported using ThingValue objects.
			// WoT transports just transport raw values so the timestamp is lost.
			output = val
		}

	case wot.OpReadMultipleEvents:

		// Read MultipleEvents returns a map of ThingValues
		var names []string
		err = req.DecodeInput(&names)
		if err != nil {
			err = fmt.Errorf("Invalid input: %w", err)
			break
		}
		output = eThing.state.GetMultipleEvents(names)

	case wot.OpReadMultipleProperties:

		// Read MultipleProperties returns a map of ThingValues
		var names []string
		err = req.DecodeInput(&names)
		if err != nil {
			err = fmt.Errorf("Invalid input: %w", err)
			break
		}
		output = eThing.state.GetMultipleProperties(names)

	case wot.OpQueryAction:
		actionStatus := eThing.state.GetActionStatus(req.Name)
		if actionStatus == nil {
			// it is not an error if the action exists without data
			// err = fmt.Errorf("Unknown action: %s", req.Name)
		}
		output = actionStatus
	case wot.OpQueryAllActions:
		output = maps.Clone(eThing.state.actions)

	default:
		// not handled
		err = fmt.Errorf("Unhandled operation '%s'", req.Operation)
		return err
	}
	resp := req.CreateResponse(output, err)
	err = replyTo(resp)
	return err
}

// HandleRequest handles exposed thing requests with thingID set to this cellID.
//
// If a request hook is set then pass the request to the hook. If the hook does not handle the
// request then the hook MUST forward the request using ForwardRequest.
//
// This handles all property and event read operations and serves values that
// were published with PubProperty and PubEvent. Non-observable properties
// can be included by using SetProperty instead of PubProperty.
//
// Applications can also embed this cell and override HandleRequest to handle requests themselves.
//
// Cells that override HandleRequest should first handle the request itself and
// only hand it over to this base method when there is nothing for them to do. This method
// simply forwards the request if no request handler hook is set.
func (eThing *ExposedThing) HandleRequest(req *msg.RequestMessage, replyTo msg.ResponseHandler) (err error) {

	// application can set a hook for handling all requests
	eThing.mux.RLock()
	handler := eThing.appRequestHook
	eThing.mux.RUnlock()

	// invoke registered hook
	if handler != nil {
		err = handler(req, replyTo)
		return err
	}
	err = eThing.HandleReadRequests(req, replyTo)
	if err != nil {
		// anything other than read requests is not handled here
		err = eThing.ForwardRequest(req, replyTo)
	}
	if err != nil {
		slog.Warn("HandleRequest: failed",
			"cellID", eThing.GetID(),
			"thingID", req.ThingID, "op", req.Operation, "name", req.Name,
			"err", err.Error())
	}
	return err
}

// PubActionProgress helper for things to send a 'running' ActionStatus notification
//
// This sends an Notification message with the action status
func (eThing *ExposedThing) PubActionStatus(thingID string, name string, status msg.ActionStatus, value any) {

	notif := msg.NewNotificationMessage(
		eThing.GetID(), msg.AffordanceTypeAction, thingID, name, status)

	eThing.EmitNotification(notif)
}

// PubEvent publishes an event notification to subscribers and store the value in the
// exposed thing state store. It can be read using ReadEvent()
//
// This supports filtering on small changes to prevent unnecesary publications. If exceeding is a
// number > 0 then float and integer values must exceed the given value for changes to count. This
// check only takes place if 'onlyChanges' is true.
//
//	thingID is the thing for which the cell publishes
//	name is the name of the event to publish.
//	value is the value of the event to publish, if any.
//	onlyChanges flag only publish changed values.
//	exceeding optional minimum amount of change before storing and publishing the value
func (eThing *ExposedThing) PubEvent(evName string, evValue any, onlyChanges bool, exceeding ...float64) {

	var old *msg.ThingValue
	thingID := eThing.GetID()

	hasChanged := true
	if onlyChanges {
		// since most values are native types a simple compare should suffice
		old = eThing.state.GetEvent(evName)
		if old != nil && old.Raw == evValue {
			// if old != nil && reflect.DeepEqual(old, propVal) {
			hasChanged = false
		}
	}
	if onlyChanges && hasChanged && old != nil && exceeding != nil {
		// additional filter for the amount of change
		hasChanged = eThing.exceeds(evValue, old.Raw, exceeding[0])
	}
	if hasChanged {

		eThing.state.SetEvent(evName, evValue)

		eThing.PubThingEvent(thingID, evName, evValue)
	}
}

// PubProperty publishes a property change notification to observers and store the value
// in the exposed thing state store. It can be read using ReadProperty()
//
// This supports filtering on small changes to prevent unnecesary publications. If exceeding is a
// number > 0 then float and integer values must exceed the given value for changes to count. This
// check only takes place if 'onlyChanges' is true.
//
// Note: do not publish non-observable properties like date/time and counters, unless intentional.
//
//	propName is the name of the property to publish.
//	propValue is the value of the property to publish.
//	onlyChanges flag only publish changed values.
//	exceeding optional  minimum amount of change before storing and publishing the value
func (eThing *ExposedThing) PubProperty(propName string, propVal any, onlyChanges bool, exceeding ...float64) {

	var old *msg.ThingValue

	thingID := eThing.GetID()
	hasChanged := true
	if onlyChanges {
		// since most values are native types a simple compare should suffice
		old = eThing.state.GetProperty(propName)
		if old != nil && old.Raw == propVal {
			// if old != nil && reflect.DeepEqual(old, propVal) {
			hasChanged = false
		}
	}
	if onlyChanges && hasChanged && old != nil && exceeding != nil {
		// additional filter for the amount of change
		hasChanged = eThing.exceeds(propVal, old.Raw, exceeding[0])
	}
	if hasChanged {

		eThing.state.SetProperty(propName, propVal)

		// This is a response to an observation request.
		// send the property update as a response to the observe request
		notif := msg.NewNotificationMessage(
			eThing.GetID(), msg.AffordanceTypeProperty, thingID, propName, propVal)
		slog.Info("PubProperty",
			"thingID", thingID,
			"name", notif.Name,
			"value", notif.ToString(50),
		)

		eThing.EmitNotification(notif)
	}
}

// PubProperties publishes multiple property changes to observers and store in the
// exposed thing state store.
//
//	thingID is the thing for which the cell publishes the properties, or "" for the cell itself
//	propMap is the map of properties to handle
//	onlyChanges flag only publish changed values
func (eThing *ExposedThing) PubProperties(propMap map[string]any, onlyChanges bool) {
	for propName, propVal := range propMap {
		// cant filter using 'exceeding' for bulk
		eThing.PubProperty(propName, propVal, onlyChanges, 0)
	}
}

// PubThingEvent helper for things to publish an event value to the server.
//
// Intended for devices that manage multiple things. This does not store the last event
// value or track value changes.
//
//	thingID is the thing for which the cell publishes
//	name is the name of the event to publish.
//	value is the value of the event to publish, if any.
func (eThing *ExposedThing) PubThingEvent(thingID string, evName string, evValue any) {

	notif := msg.NewNotificationMessage(
		eThing.GetID(), msg.AffordanceTypeEvent, thingID, evName, evValue)
	slog.Info("PubThingEvent",
		"thingID", thingID,
		"name", evName,
		"value", notif.ToString(50),
	)

	eThing.EmitNotification(notif)
}

// PubThingProperties publishes multiple property changes to observers for the given ThingID.
//
// Intended for devices that manage multiple things. This does not store the last property
// value or track value changes.
//
// To only publish changed properties use PubProperties() instead.
//
//	thingID is the thing for which the cell publishes the properties, or "" for the cell itself
//	propMap is the map of properties to handle
func (eThing *ExposedThing) PubThingProperties(thingID string, propMap map[string]any) {
	for propName, propVal := range propMap {
		eThing.PubThingProperty(thingID, propName, propVal)
	}
}

// PubThingProperty publishes a property change notification to observers.
//
// This does not track the property values. It is intended for devices that
// manage multiple things.
//
// Do not publish non-observable properties like date/time and counters, unless intentional.
//
//	thingID for whom to publish the property
//	propName is the name of the property to publish.
//	propValue is the value of the property to publish.
func (eThing *ExposedThing) PubThingProperty(thingID string, propName string, propVal any) {

	// This is a response to an observation request.
	// send the property update as a response to the observe request
	notif := msg.NewNotificationMessage(
		eThing.GetID(), msg.AffordanceTypeProperty, thingID, propName, propVal)
	slog.Info("PubProperty",
		"thingID", thingID,
		"name", notif.Name,
		"value", notif.ToString(50),
	)

	eThing.EmitNotification(notif)
}

// Set the hook to invoke when requests are received by this cell.
//
// The handler is invoked when requests are received with the ThingID set to
// this Thing's cellID.
//
// This hook is intended to implement Thing behavior without having to implement
// a separate cell.
//
// The hook MUST either call replyTo with the result or return an error.
// Failure to do so results in the request being lost and the caller waiting
// for a response until timeout.
func (eThing *ExposedThing) SetAppRequestHook(hook msg.RequestHandler) {
	eThing.mux.Lock()
	defer eThing.mux.Unlock()
	eThing.appRequestHook = hook
}

// SetProperty updates the store property value so it can be read ReadProperty(ies).
//
// Intended for non-observable properties such as date/time and counters.
// Use PubProperty for observable properties instead.
//
//	propName is the name of the property to set.
//	propValue is the value of the property to set.
//
// This returns a flag whether the property value has changed
func (eThing *ExposedThing) SetProperty(propName string, propVal any) (changed bool) {

	// since most values are native types a simple compare should suffice
	hasChanged := true
	old := eThing.state.GetProperty(propName)
	if old != nil && old.Raw == propVal {
		// if old != nil && reflect.DeepEqual(old, propVal) {
		hasChanged = false
	}
	eThing.state.SetProperty(propName, propVal)
	return hasChanged
}

// Write the exposed thing's TD to the directory.
//
// This panics if no request sink is set.
//
// As per WoT recommendation, this sends an UpdateThing action request to the directory.
//
// This returns an error if the eThing has no request sink set.
func (eThing *ExposedThing) WriteTD(tdoc *wot.TD) error {

	if eThing.GetRequestSink() == nil {
		err := errors.New("WriteTD: No request sink set. Exposed thing " + eThing.GetID() + " is not properly linked")
		//
		// panic(err.Error())
		slog.Warn(err.Error())
		return err
	}
	slog.Info("WriteTD", "thingID", tdoc.ID)

	tdJSON := tdoc.ToJSON()

	// NOTE: if the directory thingID is unknown, use the default directory ThingID.
	// If the connection exists then the update request will be passed down the chain
	// of cells to the directory, which recognizes the default in the request.
	// Only if the router needs to route it, must the directory TD be known.
	directoryThingID := directory.DirectoryServiceCellType
	err := eThing.Rpc(wot.OpInvokeAction, directoryThingID, directory.UpdateThingAction, tdJSON, nil)
	if err != nil {
		slog.Warn("PublishTD: Failed to update the directory", "err", err.Error())
	}
	return err
}

// NewExposedThing creates a ready to use exposed thing (device or service) instance
// for serving requests and sending notifications.
//
// This handles publishing properties and events, tracks property values,
// and handle property read requests.
//
// A request hook allows an application to use the ExposedThing as a Thing
// and simply hook their request handler into it without embedding.
//
//	thingID is the ID of the exposed Thing.
//	appReqHandler is the application handler invoked when receiving requests for this Thing.
func NewExposedThing(thingID string, appReqHandler msg.RequestHandler) *ExposedThing {

	ething := &ExposedThing{
		// Things dont send requests so no wait
		HiveCellBase: cells.NewHiveCellBase(thingID),
		state:        *NewThingState(),
	}

	if appReqHandler != nil {
		ething.SetAppRequestHook(appReqHandler)
	}
	return ething
}

// Factory for creating an exposed Thing using the factory environment.
//
// This uses the Cell Type name as the thingID prefix followed by shortid.
func NewExposedThingFactory(f api.ICellFactory, def *api.CellDefinition) (api.IHiveCell, error) {
	thingID := def.Type + "-" + shortid.MustGenerate()
	c := NewExposedThing(thingID, nil)
	return c, nil
}
