package consumer

import (
	"sync"
	"sync/atomic"

	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/cells"
)

const ConsumerCellType = "consumer"

// Consumer represents a WoT consumer.
//
// This provides functions to read, write and observe properties, read and subscribe to
// events, and invoke and query actions.
//
// Usage:
//
//	This cell can be used as a base for service clients that like to use the
//	ready-to-use API for sending requests and querying properties and events.
//
//	To use this consumer it needs to be linked to a transport client in order to deliver requests
//	and receive notifications using the router or one of the available transport protocols.
//
//	Linking can be done manually using SetRequestSink and SetNotificationSink, or
//	by including it as the first cell in a recipe of the factory.
//
// See also GetConsumedThing which is intended for interacting with a Thing including observing
// properties and receiving events.
type Consumer struct {
	// This consumer is a sink for the connection
	*cells.HiveCellBase

	// notificationHandler is the application handler of notifications
	// notifications will also be forwarded upstream to the upstream handler.
	appNotificationHook atomic.Pointer[msg.NotificationHandler]

	// collection of consumed things
	// created on the first 'consume request'
	consumedThings map[string]*ConsumedThing

	// mutex to access consumed things
	mux sync.RWMutex
}

// Return a consumed thing for a Thing with the given Thing ID.
//
// This is similar to the consume() method in the WoT scripting api.
//
// The consumed handles the subscriptions and forwards requests related to actions,
// properties and events.
//
// The consumed thing subscribes to events and observes properties. Call Stop() on the
// consumed things to cancel all subscriptions.
//
// note that the consumed things remain in effect for the duration of this consumer.
func (co *Consumer) Consume(tdoc *wot.TD) (ct *ConsumedThing, err error) {
	co.mux.Lock()
	defer co.mux.Unlock()
	if co.consumedThings == nil {
		co.consumedThings = make(map[string]*ConsumedThing)
	}
	ct, found := co.consumedThings[tdoc.ID]
	if !found {
		ct, err = NewConsumedThing(tdoc, co)
		co.consumedThings[tdoc.ID] = ct
	}
	return ct, err
}

// HandleNotification receives an notifications from a downstream cell.
//
// If a appNotification handler is set then pass this to the handler and forward
// the notification to the upstream linked notification handler.
//
// See also SetNotificationHook to allow applications to register a handler that receives
// notifications passing through the chain.
func (co *Consumer) HandleNotification(notif *msg.NotificationMessage) {
	handler := co.appNotificationHook.Load()

	if *handler != nil {
		(*handler)(notif)
	}
	// the reason for the extra indirection is to ensure we're receiving the notification
	// independently from when someone sets a custome notification handler.
	// ForwardNotification will invoke the hook.
	co.ForwardNotification(notif)
}

// // Return the directory client if present in the chain.
// // This is experimental. The other method is to use the cell factory.
// func (co *Consumer) GetDirClient() directory.IDirectoryClient {
// 	for sink := co.GetRequestSink(); sink != nil; sink = sink.GetRequestSink() {
// 		if svc, found := sink.(directory.IDirectoryClient); found {
// 			return svc
// 		}
// 	}
// 	return nil
// }

// InvokeAction invokes an action on a thing and wait for the response
// If the response type is known then provide it with output, otherwise use interface{}
func (co *Consumer) InvokeAction(
	thingID string, name string, input any, output any) error {

	err := co.Rpc(wot.OpInvokeAction, thingID, name, input, output)
	return err
}

// ObserveProperty sends a request to observe one or all properties
//
//	thingID is empty for all things
//	name is empty for all properties of the selected things
func (co *Consumer) ObserveProperty(thingID string, name string) error {
	op := wot.OpObserveProperty
	if name == "" {
		op = wot.OpObserveAllProperties
	}

	err := co.Rpc(op, thingID, name, nil, "")
	return err
}

// Ping the server and wait for a response.
// Intended to ensure the server is reachable.
func (co *Consumer) Ping() (err error) {
	err = co.Rpc(wot.HTOpPing, "", "", nil, nil)
	if err != nil {
		return err
	}
	return nil
}

// QueryAction obtains the status of an action
//
// Q: http-basic protocol returns an array per action in QueryAllActions but only
//
//	a single action in QueryAction. This is inconsistent.
//
// The underlying protocol binding constructs the ActionStatus from the
// protocol specific messages.
// The hiveot protocol passes this as-is as the output.
func (co *Consumer) QueryAction(thingID, name string) (
	value msg.ActionStatus, err error) {

	err = co.Rpc(wot.OpQueryAction, thingID, name, nil, &value)
	// if value is empty then this action has not run before
	return value, err
}

// QueryAllActions returns a map of action status for all actions of a thing.
//
// This returns a map of actionName and the last known action status.
//
// Q: http-basic protocol returns an array for each action. What is the use-case?
//
//	that can have multiple concurrent actions? An actuator can only move in
//	one direction at the same time.
//	Maybe the array only applies to stateless actions?
//
// This depends on the underlying protocol binding to construct appropriate
// ActionStatus message. All hiveot protocols include full information.
// WoT bindings might not include update timestamp and such.
func (co *Consumer) QueryAllActions(thingID string) (
	values map[string]msg.ActionStatus, err error) {

	err = co.Rpc(wot.OpQueryAllActions, thingID, "", nil, &values)
	return values, err
}

// ReadAllEvents sends a request to read all Thing event values from the hub.
//
// This returns a map of eventName and the last sent notification message.
func (co *Consumer) ReadAllEvents(thingID string) (
	values map[string]msg.ThingValue, err error) {

	err = co.Rpc(wot.HTOpReadAllEvents, thingID, "", nil, &values)
	return values, err
}

// ReadAllProperties sends a request to read all Thing property values.
//
// This returns a map of property name-ThingValue pairs.
func (co *Consumer) ReadAllProperties(thingID string) (
	values map[string]msg.ThingValue, err error) {

	err = co.Rpc(wot.OpReadAllProperties, thingID, "", nil, &values)
	return values, err
}

// ReadEvent sends a request to read the last event message sent by a Thing.
//
// This returns the NotificationMessage that was last sent, containing the timestamp
// and value as described in the event affordance.
func (co *Consumer) ReadEvent(thingID, name string) (value msg.ThingValue, err error) {

	err = co.Rpc(wot.HTOpReadEvent, thingID, name, nil, &value)
	return value, err
}

// ReadProperty sends a request to read the current value of a
// Thing property.
//
// HiveOT protocols support the ThingValue type which carries a timestamp, other transport
// protocols like WoT WSS might not support it, in which ase the timestamp is empty.
//
// This returns the ThingValue which includes the timestamp the property was last updated.
// value is nil if the property is unknown.
func (co *Consumer) ReadProperty(thingID, name string) (value msg.ThingValue, err error) {

	err = co.Rpc(wot.OpReadProperty, thingID, name, nil, &value)
	return value, err
}

// Set the hook to invoke with received notifications
//
// This lets applications receive notifications while leaving the notification chain intact.
func (co *Consumer) SetNotificationHook(hook msg.NotificationHandler) {
	co.appNotificationHook.Store(&hook)
}

// Stop the consumed
// This removes all consumed things
func (co *Consumer) Stop() {
	co.mux.Lock()
	defer co.mux.Unlock()
	if co.consumedThings == nil {
		return
	}
	for _, ct := range co.consumedThings {
		ct.Stop()
	}
	co.consumedThings = nil
}

// Subscribe to one or all events of a thing.
// name is the event to subscribe to or "" for all events
func (co *Consumer) Subscribe(thingID string, name string) error {
	op := wot.OpSubscribeEvent
	if name == "" {
		op = wot.OpSubscribeAllEvents
	}
	err := co.Rpc(op, thingID, name, nil, "")
	return err
}

// UnobserveProperty a previous observed property or all properties
func (co *Consumer) UnobserveProperty(thingID string, name string) error {
	op := wot.OpUnobserveProperty
	if name == "" {
		op = wot.OpUnobserveAllProperties
	}
	err := co.Rpc(op, thingID, name, nil, "")
	return err
}

// Unsubscribe is a helper for sending an unsubscribe request
func (co *Consumer) Unsubscribe(thingID string, name string) error {
	op := wot.OpUnsubscribeEvent
	if name == "" {
		op = wot.OpUnsubscribeAllEvents
	}
	err := co.Rpc(op, thingID, name, nil, "")
	return err
}

// WriteProperty is a helper to send a write property request
// Since writing properties can take some time on slow devices, the wait is optional.
func (co *Consumer) WriteProperty(thingID string, name string, input any, wait bool) (err error) {
	if wait {
		err = co.Rpc(wot.OpWriteProperty, thingID, name, input, nil)
	} else {
		req := msg.NewRequestMessage(wot.OpWriteProperty, thingID, name, input)
		err = co.EmitRequest(req, func(resp *msg.ResponseMessage) error {
			// just ignore the result
			return nil
		})
	}
	return err
}

// NewConsumer creates and links a ready-to-use instance of the WoT consumer.
//
// This provides the API for common WoT operations such as invoking actions and
// supports RPC calls by waiting for a response.
//
// Provide a 'linkTo' for forwarding requests and receiving notifications. Use nil to do this manually.
// A notification hook can be provided or set with SetNotificationHook
//
//	appID is the application name this is a consumer for
//	linkTo is the chain that forwards requests and returns notifications.
//	notificationHook is the optional application callback for incoming notifications
func NewConsumer(appID string, notificationHook msg.NotificationHandler, linkTo api.IHiveCell) *Consumer {
	thingID := appID + "-" + "consumer"
	consumer := &Consumer{
		HiveCellBase: cells.NewHiveCellBase(thingID),
	}
	consumer.appNotificationHook.Store(&notificationHook)
	if linkTo != nil {
		consumer.SetRequestSink(linkTo)
		linkTo.SetNotificationSink(consumer)
	}

	return consumer
}

// NewConsumerFactory is the method for creating a consumer using the factory environment
func NewConsumerFactory(f api.ICellFactory, md *api.CellDefinition) (api.IHiveCell, error) {
	c := NewConsumer(f.GetEnvironment().AppID, nil, nil)
	return c, nil
}
