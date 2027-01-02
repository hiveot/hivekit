package msgconverter

import (
	"fmt"
	"log/slog"
	"slices"

	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/utils"
	jsoniter "github.com/json-iterator/go"
)

// operations related to event affordances
var EventAffOps = []string{
	wot.OpSubscribeEvent, wot.OpSubscribeAllEvents,
}

// operations related to action affordances
var ActionAffOps = []string{
	wot.OpCancelAction, wot.OpInvokeAction, wot.OpQueryAction, wot.OpQueryAllActions,
}

// operations related to action affordances
var PropAffOps = []string{
	wot.OpObserveAllProperties, wot.OpObserveMultipleProperties, wot.OpObserveProperty,
	wot.OpReadProperty, wot.OpReadAllProperties, wot.OpReadMultipleProperties,
	wot.OpWriteProperty,
}

// Messaging converter between WoT websocket and the HiveOT standard RRN message envelopes.
// This includes 'senderID' to support the hiveot extra info but is compatible with WoT.
type WotWssCommon struct {
	CorrelationID string `json:"correlationID,omitempty"`

	MessageID string `json:"messageID"`

	// one of "request", "response", "notification"
	MessageType string `json:"messageType"`

	// Name of the action or property affordance this is a response from.
	// Op: readproperty, writeproperty, observeproperty, unobserveproperty
	// Op: invokeaction
	// Op: subscribeevent, unsubscribeevent
	Name string `json:"name"`

	// the operation this is a request for or response to.
	Operation string `json:"operation"`

	// SenderID is an optional non-WoT field intended for tracking the request sender
	// for logging or other use-cases.
	SenderID string `json:"senderID,omitempty"`

	// ThingID of the thing this is a response from.
	ThingID string `json:"thingID,omitempty"`

	// Time in date-time format [RFC3339] the message was created or notification occurred.
	Timestamp string `json:"timestamp"`
}

// Websocket notification message with all possible fields for all operations
type WotWssNotificationMessage struct {
	WotWssCommon

	// Data with the event payload
	// op: subscribeevent, subscribeallevents
	Data any `json:"data,omitempty"` // native

	// op: observeproperty, observeallproperties
	Value any `json:"value,omitempty"` // native
}

// Websocket requests message with all possible fields for all operations
type WotWssRequestMessage struct {
	WotWssCommon

	// op: queryaction, cancelaction
	// ActionID string `json:"actionID,omitempty"` // input for operation

	// op: invokeaction
	Input any `json:"input,omitempty"` // native

	//LastNotificationID string `json:"lastNotificationID"`

	// op; readmultipleproperties (array of property names)y
	Names []string `json:"names,omitempty"`

	// op: writeproperty
	Value any `json:"value,omitempty"`

	// op: writeallproperties, writemultipleproperties input
	// map of {key:value} pairs
	Values any `json:"values,omitempty"`
}

type WotWssActionStatus struct {
	ActionID      string          `json:"actionID"`
	Error         *wot.ErrorValue `json:"error,omitempty"`
	Output        any             `json:"output,omitempty"` // when completed
	State         string          `json:"state"`            // completed, failed, ...
	TimeRequested string          `json:"timeRequested"`
	TimeEnded     string          `json:"timeEnded,omitempty"` // when completed
}

// Websocket response message with all possible fields for all operations
type WotWssResponseMessage struct {
	WotWssCommon

	// Op: cancelaction
	// ActionID string `json:"actionID,omitempty"`

	// Error contains the short error description when status is failed.
	// Matches RFC9457 https://www.rfc-editor.org/rfc/rfc9457
	Error *wot.ErrorValue `json:"error"`

	// Op: invokeaction (synchronous action)
	// for hiveot clients: readallproperties, readmultipleproperties ThingValue map
	Output any `json:"output,omitempty"`

	// Op: invokeaction (async action), queryaction
	Status *WotWssActionStatus `json:"status,omitempty"`

	// Op: queryallactions response:
	Statuses map[string]WotWssActionStatus `json:"statuses,omitempty"`

	// Op: readproperty, writeproperty
	Value any `json:"value,omitempty"`

	// Op: readallproperties,readmultipleproperties,
	// Op: writeallproperties, writemultipleproperties:
	//
	// object with property name-value pairs
	Values any `json:"values,omitempty"`
}

// Websocket message converter converts requests, responses and notifications
// between hiveot standardized RRN envelope and the WoT websocket protocol (draft) messages.
// Websocket messages vary based on the operation.
// This implements the IMessageConverter interface
type WotWssMsgEncoder struct {
}

// DecodeNotification converts a websocket notification to a hiveot notification message.
// Raw is the json serialized encoded message
func (svc *WotWssMsgEncoder) DecodeNotification(senderID string, raw []byte) (*msg.NotificationMessage, error) {

	var wssNotif WotWssNotificationMessage

	err := jsoniter.Unmarshal(raw, &wssNotif)
	if err != nil {
		return nil, fmt.Errorf("DecodeNotification: Not a WoT WSS notification message: %w", err)
	}

	affType := msg.AffordanceTypeProperty
	if slices.Contains(EventAffOps, wssNotif.Operation) {
		affType = msg.AffordanceTypeEvent
	} else if slices.Contains(ActionAffOps, wssNotif.Operation) {
		affType = msg.AffordanceTypeAction
	}
	// WoT uses 'data' for events and 'value' for properties. HiveOT just calls it 'data'.
	data := wssNotif.Data
	if data == nil && wssNotif.Value != nil {
		data = wssNotif.Value
	}
	// keep the senderID if none is provided
	if senderID == "" {
		senderID = wssNotif.SenderID
	}

	notif := &msg.NotificationMessage{
		AffordanceType: affType,
		CorrelationID:  wssNotif.CorrelationID,
		Data:           data,
		MessageID:      wssNotif.MessageID,
		MessageType:    wssNotif.MessageType,
		Name:           wssNotif.Name,
		// Operation:      wssnotif.Operation,
		SenderID:  senderID,
		ThingID:   wssNotif.ThingID,
		Timestamp: wssNotif.Timestamp,
	}
	return notif, nil
}

// DecodeRequest converts a websocket request message to a hiveot request message.
// Raw is the json serialized encoded message.
// Websocket request messages are nearly identical to hiveot, so use passthrough.
// Conversion by operation:
// - cancelaction: copy wss actionID field to input
// - invokeaction: none
// - queryaction: copy wss actionID field to input
// - queryallactions: none
// - writeproperty:
func (svc *WotWssMsgEncoder) DecodeRequest(senderID string, raw []byte) (*msg.RequestMessage, error) {

	var wssReq WotWssRequestMessage
	err := jsoniter.Unmarshal(raw, &wssReq)

	if err != nil {
		return nil, fmt.Errorf("DecodeRequest: Not a WoT WSS request message: %w", err)
	}
	// keep the senderID if none is provided
	if senderID == "" {
		senderID = wssReq.SenderID
	}

	// query/cancel action messages carry an actionID in the request
	// (tentative: https://github.com/w3c/web-thing-protocol/issues/43)
	req := &msg.RequestMessage{
		CorrelationID: wssReq.CorrelationID,
		Input:         wssReq.Input,
		MessageID:     wssReq.MessageID,
		MessageType:   wssReq.MessageType,
		Name:          wssReq.Name,
		Operation:     wssReq.Operation,
		SenderID:      senderID,
		ThingID:       wssReq.ThingID,
		Timestamp:     wssReq.Timestamp,
	}
	switch wssReq.Operation {

	case wot.OpQueryAction, wot.OpCancelAction:
		// correlationID identifies the action to query/cancel
		// input is actionID
		// reqMsg.Input = wssreq.ActionID
	}
	return req, nil
}

// DecodeResponse converts a websocket response message to a hiveot response message.
//
//	senderID is the authenticated sender's ID or "" if not known
//	raw is the json serialized encoded message
func (svc *WotWssMsgEncoder) DecodeResponse(senderID string, raw []byte) (*msg.ResponseMessage, error) {

	var wssResp WotWssResponseMessage
	err := jsoniter.Unmarshal(raw, &wssResp)
	if err != nil {
		return nil, fmt.Errorf("DecodeResponse:Not a WoT WSS response message: %w", err)
	}
	// keep the senderID if none is provided
	if senderID == "" {
		senderID = wssResp.SenderID
	}

	resp := &msg.ResponseMessage{
		CorrelationID: wssResp.CorrelationID,
		Error:         wssResp.Error,
		// Input:         wssResp.Input,
		MessageID:   wssResp.MessageID,
		MessageType: wssResp.MessageType,
		Name:        wssResp.Name,
		Operation:   wssResp.Operation,
		Output:      wssResp.Output,
		SenderID:    senderID,
		Status:      msg.StatusCompleted,
		ThingID:     wssResp.ThingID,
		Timestamp:   wssResp.Timestamp,
	}

	switch wssResp.Operation {

	case wot.OpCancelAction:
		// hiveot response API doesnt contain the actionID. This is okay as the sender knows it.
	case wot.OpInvokeAction:
		// if wss contains a status object, use it
		if wssResp.Status != nil {
			resp.Status = wssResp.Status.State
			// respMsg.Timestamp = wssResp.Status.TimeRequested
			resp.Timestamp = wssResp.Status.TimeEnded
		}

	case wot.OpQueryAction:
		// ResponseMessage contains a WSS ActionStatus object.
		// which is converted to a HiveOT ResponseMessage as the value.
		var wssStatus WotWssActionStatus
		err = utils.Decode(wssResp.Status, &wssStatus)
		if err != nil {
			return nil, err
		}
		// reconstruct the action response
		// Note that hiveOT uses correlationID instead of actionID
		// hiveot also doesn't return timerequested
		output := msg.ActionStatus{
			// Operation:     wot.OpInvokeAction,
			// ThingID:       wssResp.ThingID,
			// Name:          wssResp.Name,
			Output:        wssStatus.Output,
			Status:        wssStatus.State,
			CorrelationID: wssResp.CorrelationID,
			TimeRequested: wssStatus.TimeRequested,
			TimeUpdated:   wssStatus.TimeEnded,
			Error:         wssResp.Error,
		}
		resp.Output = output

	case wot.OpQueryAllActions:
		// WSS ResponseMessage contains ActionStatus map
		var wssStatusMap map[string]WotWssActionStatus
		output := make(map[string]msg.ActionStatus)
		err = utils.Decode(wssResp.Statuses, &wssStatusMap)
		if err != nil {
			return nil, err
		}
		// reconstruct the latest responses for the actions
		for name, wssStatus := range wssStatusMap {
			output[name] = msg.ActionStatus{
				// Operation:     wot.OpInvokeAction,
				// ThingID:       wssResp.ThingID,
				// Name:          name,
				Output:        wssStatus.Output,
				Status:        wssStatus.State,
				CorrelationID: wssResp.CorrelationID,
				TimeRequested: wssStatus.TimeRequested,
				TimeUpdated:   wssStatus.TimeEnded,
				Error:         wssResp.Error,
			}
		}
		resp.Output = output

	case wot.OpReadAllProperties, wot.OpReadMultipleProperties:
		// the WoT 'Values' property is a plain map with raw values.
		// HiveOT uses ThingValue format that supports timestamps.
		var wssPropMap map[string]any
		err = utils.Decode(wssResp.Values, &wssPropMap)
		if err != nil {
			return nil, err
		}
		output := make(map[string]msg.ThingValue)

		for name, val := range wssPropMap {
			output[name] = msg.ThingValue{
				Raw:       val,
				Timestamp: "", // n/a
			}
		}
		resp.Output = output

	case wot.OpReadProperty:
		// the 'Value' property contains the actual value
		resp.Output = msg.ThingValue{
			Raw:       wssResp.Value,
			Timestamp: "", // n/a
		}
	}
	return resp, err
}

// determine the type of WSS message
func (svc *WotWssMsgEncoder) DetermineMessageType(raw []byte) string {
	var rxType struct {
		// WoT WSS messageType field contains the info
		MessageType string `json:"messageType"`
	}
	_ = jsoniter.Unmarshal(raw, &rxType)
	return rxType.MessageType
}

// EncodeNotification converts a hiveot RequestMessage to a websocket equivalent message
func (svc *WotWssMsgEncoder) EncodeNotification(notif *msg.NotificationMessage) ([]byte, error) {

	op := wot.OpSubscribeEvent
	if notif.AffordanceType == msg.AffordanceTypeProperty {
		op = wot.OpObserveProperty
	}
	wssNotif := WotWssNotificationMessage{
		WotWssCommon: WotWssCommon{
			CorrelationID: notif.CorrelationID,
			MessageType:   msg.MessageTypeNotification,
			Name:          notif.Name,
			Operation:     op,
			SenderID:      notif.SenderID,
			ThingID:       notif.ThingID,
			Timestamp:     notif.Timestamp,
		},
		Data:  notif.Data, // in case of events
		Value: notif.Data, // in case of properties
	}

	return jsoniter.Marshal(wssNotif)
}

// EncodeRequest converts a hiveot RequestMessage to websocket equivalent message
func (svc *WotWssMsgEncoder) EncodeRequest(req *msg.RequestMessage) ([]byte, error) {
	wssReq := WotWssRequestMessage{
		WotWssCommon: WotWssCommon{
			CorrelationID: req.CorrelationID,
			MessageType:   msg.MessageTypeRequest,
			Name:          req.Name,
			Operation:     req.Operation,
			SenderID:      req.SenderID,
			ThingID:       req.ThingID,
			Timestamp:     req.Timestamp,
		},
		// ActionID: req.CorrelationID, // correlationID is used as actionID // TBD: bother with this?
		Input: req.Input, // in case of invokeaction
		// Names:     req.Input,  // in case of readmultiple/allproperties
		Value:  req.Input, // in case of writeproperty
		Values: req.Input, // in case of writeallproperties, writemultipleproperties
	}
	if req.Operation == wot.OpReadMultipleProperties {
		names, ok := req.Input.([]string)
		if !ok {
			slog.Error("EncodeRequest: Input expected an array of names for op", "op", req.Operation)
		}
		wssReq.Names = names
	}
	return jsoniter.Marshal(wssReq)
}

// EncodeResponse converts a hiveot ResponseMessage to websocket equivalent message
// This always returns a response
func (svc *WotWssMsgEncoder) EncodeResponse(resp *msg.ResponseMessage) ([]byte, error) {
	var err error

	// the hiveot response message partially identical to the websocket message
	// only convert where they differ
	wssResp := WotWssResponseMessage{
		WotWssCommon: WotWssCommon{
			CorrelationID: resp.CorrelationID,
			MessageType:   msg.MessageTypeResponse,
			Name:          resp.Name,
			Operation:     resp.Operation,
			SenderID:      resp.SenderID,
			ThingID:       resp.ThingID,
			Timestamp:     resp.Timestamp,
		},
		// ActionID: resp.CorrelationID, // correlationID is used as actionID // TBD: bother with this?
		// the hiveot error response is identical to the websocket error response
		Error: resp.Error,
		// MessageID:   resp.MessageID,
		Output: resp.Output,
		// Status:   resp.Status,  needs to be an action status
		Statuses: nil,
		Values:   nil,
	}
	// last, set status(es) and values, depending on the operation
	switch resp.Operation {
	case wot.OpCancelAction:
		// actionID of cancelled action ?
		// wssResp.ActionID = resp.CorrelationID
	case wot.OpInvokeAction:
		wssResp.Status = &WotWssActionStatus{
			// websocket asynchronous response returns ActionID
			ActionID:  resp.CorrelationID,
			Error:     resp.Error, // error fields are identical
			State:     resp.Status,
			Output:    resp.Output,
			TimeEnded: resp.Timestamp,
		}
	case wot.OpQueryAction:
		// the output is the last response: convert it to an ActionStatus object
		qResp := msg.ActionStatus{}
		utils.Decode(resp.Output, &qResp)
		wssResp.Status = &WotWssActionStatus{
			ActionID:      qResp.CorrelationID,
			Error:         qResp.Error, // error fields are identical
			Output:        qResp.Output,
			State:         qResp.Status,
			TimeEnded:     qResp.TimeUpdated,
			TimeRequested: qResp.TimeRequested,
		}
	case wot.OpQueryAllActions:
		// convert action responses in output to a  WotWssActionStatuses map
		var hiveotActionStatusMap map[string]msg.ActionStatus
		err = utils.Decode(resp.Output, &hiveotActionStatusMap)
		if err != nil {
			err = fmt.Errorf("EncodeResponse: Can't convert ResponseMessage map response to websocket actionstatus type. "+
				"Response does not contain ResponseMessage map. "+
				"thingID='%s'; name='%s'; operation='%s'; Received '%s'; Error='%s'",
				resp.ThingID, resp.Name, resp.Operation,
				utils.DecodeAsString(resp.Output, 200), err.Error())
			wssResp.Error = wot.ErrorValueFromError(err)
		}
		wssStatusMap := make(map[string]WotWssActionStatus)
		for name, respMsg := range hiveotActionStatusMap {
			wssStatusMap[name] = WotWssActionStatus{
				ActionID:      respMsg.CorrelationID,
				Error:         respMsg.Error, // error fields are identical
				State:         respMsg.Status,
				TimeEnded:     respMsg.TimeUpdated,
				TimeRequested: respMsg.TimeRequested,
				Output:        respMsg.Output,
			}
		}
		wssResp.Statuses = wssStatusMap
	case wot.OpReadAllProperties, wot.OpReadMultipleProperties:
		// WoT doesnt support timestamp. Convert ThingValue map to plain value map
		var hiveotThingValueMap map[string]msg.ThingValue
		err = utils.Decode(resp.Output, &hiveotThingValueMap)
		if err != nil {
			err = fmt.Errorf("EncodeResponse: Can't convert ReadProperties response. "+
				"Response does not contain ThingValue map. "+
				"thingID='%s'; name='%s'; operation='%s'; Received '%s'; Error='%s'",
				resp.ThingID, resp.Name, resp.Operation,
				utils.DecodeAsString(resp.Output, 200), err.Error())
			wssResp.Error = wot.ErrorValueFromError(err)
		}
		wssPropMap := make(map[string]any)
		for name, tv := range hiveotThingValueMap {
			wssPropMap[name] = tv.Raw
			// timestamp is lost
		}
		wssResp.Values = wssPropMap

	case wot.OpReadProperty:
		// WoT doesnt support property timestamp
		tv, hasTV := resp.Output.(msg.ThingValue)
		if hasTV {
			wssResp.Value = tv.Raw
		} else {
			// not sure what this is
			slog.Warn("EncodeResponse. Expected ThingValue to encode. Got something else",
				"op", resp.Operation,
				"name", resp.Name)
			wssResp.Value = resp.Output
		}
	}

	return jsoniter.Marshal(wssResp)
}

// Create a new instance of the WoT websocket to hiveot message converter
func NewWotWssMsgEncoder() *WotWssMsgEncoder {
	return &WotWssMsgEncoder{}
}
