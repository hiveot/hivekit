package consumer

import (
	"log/slog"
	"sync"

	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/cells"
)

// A ConsumedThing represents a client interface to operate on a remote Thing.
//
// Modelled after ConsumedThing of the WoT scripting API:
//
//	https://w3c.github.io/wot-scripting-api/#dom-consumedthing
//
// This is work in progress. The intent is to track events and observe properties for local use.
// It is created by a 'consumer' that links the transport.
type ConsumedThing struct {
	cells.HiveCellBase

	// The TD of the thing represented here
	tdoc *wot.TD

	// property value
	propValues map[string]*msg.ThingValue

	// Thing event values
	// TBD: should this be an interaction output?
	// Updated when an event is published.
	eventValues map[string]*msg.ThingValue

	// Most recent action statuses
	actionStatuses map[string]*msg.ActionStatus

	// Consumers for sending requests. Optional
	co api.IConsumer

	// protect operations on values
	mux sync.RWMutex
}

// Return the cached action status of a thing.
// This returns nil if no action status is available.
func (ct *ConsumedThing) GetActionStatus(name string) *msg.ActionStatus {
	value, _ := ct.actionStatuses[name]
	return value
}

// GetDataSchema returns the property, event or action dataschema
func (ct *ConsumedThing) GetDataSchema(
	affType msg.AffordanceType, name string) (schema *wot.DataSchema, found bool) {

	switch affType {
	case msg.AffordanceTypeAction:
		aff, found := ct.tdoc.Actions[name]
		if !found {
			return nil, false
		}
		schema = aff.Output

	case msg.AffordanceTypeEvent:
		aff, found := ct.tdoc.Events[name]
		if !found {
			return nil, false
		}
		schema = aff.Data

	case msg.AffordanceTypeProperty:
		aff, found := ct.tdoc.Properties[name]
		if !found {
			return nil, false
		}
		schema = &aff.DataSchema

	default:
		return nil, false
	}
	return schema, true
}

// Return the cached event value of a thing.
// This returns nil if no value is available.
func (ct *ConsumedThing) GetEventValue(name string) *msg.ThingValue {
	value, _ := ct.eventValues[name]
	return value
}

// Return an interaction output for the given affordance type and name.
//
// The interaction output contains the affordance type, schema and value.
// The value is obtained from the cached values of received notifications and will
// be empty if no data has been received.
//
// This always returns an interaction output.
// This returns an empty schema if the affordance doesn't exist, or if the affordance
// doesn't have an output schema, eg some events or actions.
func (ct *ConsumedThing) GetIOutput(
	affType msg.AffordanceType, name string) *InteractionOutput {

	var rawData any
	var timestamp string
	tv := ct.GetValue(affType, name)
	if tv != nil {
		rawData = tv.Raw
		timestamp = tv.Timestamp
	} else {
		slog.Warn("GetIOutput: value not found", "thingID", ct.tdoc.ID, "name", name)
	}
	iout := NewInteractionOutput(ct.tdoc, affType, name, rawData, timestamp)
	return iout
}

// Return the cached property value of a thing
func (ct *ConsumedThing) GetPropValue(name string) *msg.ThingValue {
	value, _ := ct.propValues[name]
	return value
}

// Return the property, event or action status value of the consumed thing
//
// This returns nil if the affordance value isn't found. This doesn't mean
// the affordance is not valid, just that there is no value.
func (ct *ConsumedThing) GetValue(
	affType msg.AffordanceType, name string) (tv *msg.ThingValue) {

	switch affType {
	case msg.AffordanceTypeAction:
		// return the output value of actions
		as := ct.GetActionStatus(name)
		if as == nil {
			return nil
		}
		tv = &msg.ThingValue{Raw: as.Output, Timestamp: as.TimeUpdated}
	case msg.AffordanceTypeEvent:
		tv = ct.GetEventValue(name)
	case msg.AffordanceTypeProperty:
		tv = ct.GetPropValue(name)
	}
	schema, _ := ct.GetDataSchema(affType, name)
	if schema != nil && tv != nil {
		tv.Unit = schema.Unit
	}
	return tv
}

// Return the TD of this consumed thing
func (ct *ConsumedThing) GetTD() *wot.TD {
	return ct.tdoc
}

// HandleNotification captures the values
func (ct *ConsumedThing) HandleNotification(notif *msg.NotificationMessage) {
	ct.mux.Lock()
	defer ct.mux.Unlock()

	tv := &msg.ThingValue{
		Raw:       notif.Data,
		Timestamp: notif.Timestamp,
	}
	schema, _ := ct.GetDataSchema(notif.AffordanceType, notif.Name)
	if schema != nil {
		tv.Unit = schema.Unit
	}

	switch notif.AffordanceType {
	case msg.AffordanceTypeAction:
		as := msg.ActionStatus{}
		notif.Decode(&as)
		ct.actionStatuses[notif.Name] = &as
	case msg.AffordanceTypeEvent:
		ct.eventValues[notif.Name] = tv
	case msg.AffordanceTypeProperty:
		ct.propValues[notif.Name] = tv
	}
}

// QueryAction attempts to update the action status from the exposed thing.
//
// This returns the action status if retrieved and updates the cached value.
func (ct *ConsumedThing) QueryAction(name string) (value *msg.ActionStatus, err error) {

	err = ct.Rpc(wot.OpQueryAction, ct.tdoc.ID, name, nil, &value)
	if err == nil {
		ct.actionStatuses[name] = value
	}
	// if value is empty then this action has not run before
	return value, err
}

// Reload the properties and update the cached values
func (ct *ConsumedThing) ReadAllActions() error {
	as, err := ct.co.QueryAllActions(ct.tdoc.ID)
	if err != nil {
		return err
	}
	ct.mux.Lock()
	defer ct.mux.Unlock()
	for k, v := range as {
		ct.actionStatuses[k] = &v
	}
	return nil
}

// Reload the events and update the cached values
func (ct *ConsumedThing) ReadAllEvents() error {
	events, err := ct.co.ReadAllEvents(ct.tdoc.ID)
	if err != nil {
		return err
	}
	ct.mux.Lock()
	defer ct.mux.Unlock()
	for k, v := range events {
		ct.eventValues[k] = &v
	}
	return nil
}

// Reload the property values and update the cached values
func (ct *ConsumedThing) ReadAllProperties() error {
	props, err := ct.co.ReadAllProperties(ct.tdoc.ID)
	if err != nil {
		return err
	}
	ct.mux.Lock()
	defer ct.mux.Unlock()
	for k, v := range props {
		ct.propValues[k] = &v
	}
	return nil
}

// Reload the properties, events and action status for the thing
func (ct *ConsumedThing) Reload() error {
	err := ct.ReadAllProperties()
	if err == nil {
		err = ct.ReadAllEvents()
	}
	if err == nil {
		err = ct.ReadAllActions()
	}
	return err
}

// Stop the consumed thing and unsubscribe events and properties
func (ct *ConsumedThing) Stop() {
	if ct.co != nil {
		ct.co.Unsubscribe(ct.tdoc.ID, "")
		ct.co.UnobserveProperty(ct.tdoc.ID, "")
	}
}

// Return a new consumed thing.
//
// This is similar to the consume() method in the WoT scripting api.
//
// The consumer handles the subscriptions and forwards requests related to actions,
// properties and events. Call Stop() to remove all subscriptions.
//
// If co is nil then this is just a storage container for Thing values.
//
// The co is used for sending requests and receiving events. nil to ignore.
// This subscribes to notification for the Thing.
func NewConsumedThing(tdoc *wot.TD, co api.IConsumer) (*ConsumedThing, error) {
	ct := &ConsumedThing{
		HiveCellBase:   *cells.NewHiveCellBase(tdoc.ID),
		actionStatuses: make(map[string]*msg.ActionStatus),
		co:             co,
		eventValues:    make(map[string]*msg.ThingValue),
		propValues:     make(map[string]*msg.ThingValue),
		tdoc:           tdoc,
	}
	if co != nil {
		co.Subscribe(tdoc.ID, "")
		co.ObserveProperty(tdoc.ID, "")

		ct.SetRequestSink(co)
		co.SetNotificationSink(ct, tdoc.ID)

		ct.Reload()
	}

	// return ct
	return ct, nil
}
