package consumer

import (
	"fmt"
	"log/slog"

	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/utils"
)

type InteractionOutputMap map[string]*InteractionOutput

// NoValue contains the empty interaction output
// Intended to use when an instance is needed but not known.
// This should be treated as immutable and can be compared using pointers.
var noValue = &InteractionOutput{Schema: *wot.NoSchema()}

func NoValue() *InteractionOutput { return noValue }

// InteractionOutput contains the definition and instance value from WoT Interactions.
// Use NewInteractionOutput to initialize.
type InteractionOutput struct {
	// ID of the interaction output in a format that is internally used to identify
	// properties, events and actions: {affordanceType}/{ThingID}/{Name}
	// (Also used by the hiveoview server to notify of updates using SSE)
	ID string

	// ID of the Thing whose output is exposed
	ThingID string
	// Name of the property, event or action affordance name
	Name string
	// Title with the human name provided by the interaction affordance
	Title string

	// Schema describing the data from property, event or action affordance
	// This is an empty schema without type, if none is known
	Schema wot.DataSchema

	// Raw value in its native format as described by the schema
	Raw any

	// RFC822 timestamp this was last updated.
	// Use utils.FormatDateTime(Timestamp,format) to format.
	Timestamp string

	// Type of affordance: "property", "action", "event"
	AffordanceType msg.AffordanceType

	// Error value in case reading the value failed
	Err error

	// senderID of last update (action, write property)
	SenderID string
}

//// FormatTime is a helper function to return the formatted time of the given ISO timestamp
//// The default format is RFC822 ("02 Jan 06 15:04 MST")
//func (iout *InteractionOutput) FormatTime(stamp string) (formattedTime string) {
//	formattedTime = utils.FormatAuto(stamp)
//	return formattedTime
//}

// Substr is a simple helper that returns a substring of the given input
func (iout *InteractionOutput) Substr(data any, maxLen int) string {
	text := utils.DecodeAsString(data, maxLen)
	return text
}

// ToBool returns the value as boolean.
func (iout *InteractionOutput) ToBool() bool {
	value := utils.DecodeAsBool(iout.Raw)
	return value
}

// ToInt returns the value as integer.
func (iout *InteractionOutput) ToInt() int {
	value := utils.DecodeAsInt(iout.Raw)
	return value
}

// ToNumber returns the value as float32.
func (iout *InteractionOutput) ToNumber() float32 {
	value := utils.DecodeAsNumber(iout.Raw)
	return value
}

// ToPrint returns the value as printable string with a unit if applicable.
// This includes the unit symbol if schema has it defined.
func (iout *InteractionOutput) ToPrint() string {
	text := utils.DecodeAsString(iout.Raw, 0)
	if iout.Schema.Unit != "" {
		text = text + " " + iout.Unit()
	}
	return text
}

// ToString returns the value as a string for presentation purposes
func (iout *InteractionOutput) ToString() string {
	text := utils.DecodeAsString(iout.Raw, 0)
	return text
}

// Unit returns the symbol of the unit of this schema using the vocabulary unit map
func (iout *InteractionOutput) Unit() string {
	return iout.Schema.Unit
}

// NewInteractionOutput creates a new immutable interaction output from the
// affordance type and raw value.
//
// Note that some actions and events do not have output data. In that case
// this returns nil. The caller must handle this appropriately.
//
//	tdoc is the TD of the Thing whose output is requested.
//	affType is one of AffordanceTypeAction, event or property
//	name is the affordance name whose output to return
//	raw is the raw data
//	updated is the timestamp the data is last updated
//
// If the affordance doesn't exist in the TD the schema will be empty
func NewInteractionOutput(
	tdoc *wot.TD, affType msg.AffordanceType, name string, raw any, updated string) (
	iout *InteractionOutput) {

	var schema *wot.DataSchema
	var title string

	switch affType {
	case msg.AffordanceTypeAction:
		aff, found := tdoc.Actions[name]
		if !found {
			// action without output
			break
		}
		title = aff.Title
		schema = aff.Output
	case msg.AffordanceTypeEvent:
		aff, found := tdoc.Events[name]
		if !found {
			break
		}
		title = aff.Title
		schema = aff.Data
	case msg.AffordanceTypeProperty:
		aff, found := tdoc.Properties[name]
		if !found {
			break
		}
		title = aff.Title
		schema = &aff.DataSchema
	}
	if schema == nil {
		// the affordance has no output data
		// this can happen with actions
		err := fmt.Errorf(
			"affordance '%s' with name '%s' not found in thing '%s'",
			affType, name, tdoc.ID)
		slog.Warn(err.Error())

		schema = &wot.DataSchema{
			Title:       string(affType),
			Description: "TD has no " + string(affType) + " output schema: " + name,
			ReadOnly:    true,
		}
	}
	if title == "" {
		title = schema.Title
	}
	iout = &InteractionOutput{
		ID:             fmt.Sprintf("%s/%s/%s", affType, tdoc.ID, name),
		AffordanceType: affType,
		ThingID:        tdoc.ID,
		Name:           name,
		Title:          title,
		Timestamp:      updated,
		Schema:         *schema,
		Raw:            raw,
	}

	return iout
}

// func NewInteractionOutputFromValueList(
// 	ct *ConsumedThing, affType msg.AffordanceType, values []msg.ThingValue) InteractionOutputMap {
// 	ioMap := make(map[string]*InteractionOutput)
// 	for _, tv := range values {
// 		iout := NewInteractionOutput(
// 			ct, affType, tv.Name, tv.Data, tv.Timestamp)
// 		ioMap[tv.Name] = iout
// 	}
// 	return ioMap
// }

// func NewInteractionOutputFromValue(ct *ConsumedThing, affType msg.AffordanceType, tv digitwin.ThingValue) *InteractionOutput {
// 	iout := NewInteractionOutput(ct, affType, tv.Name, tv.Data, tv.Timestamp)
// 	return iout
// }

// NewInteractionOutputFromNotification creates a new immutable interaction output from
// a NotificationMessage (event,property) and optionally its associated TD.
//
// It is safe to use when the value has no matching affordance in the TD.
//
// Intended for use when a property, event or action status update is received via
// a notification.
//
//	tdoc is the TD of the thing containing the action schema
//	name is the action name
//	as is the action status. nil if no action data is available
func NewInteractionOutputFromNotification(
	tdoc *wot.TD, notif *msg.NotificationMessage) *InteractionOutput {

	iout := NewInteractionOutput(tdoc, notif.AffordanceType, notif.Name, notif.Data, notif.Timestamp)
	iout.SenderID = notif.SenderID
	return iout
}

// NewInteractionOutputFromActionStatus creates a new immutable interaction output from
// an action status and optionally its associated TD.
//
// If no td is available, this value conversion will still be usable but it won't
// contain any schema information.
//
//	tdoc is the TD of the thing containing the action schema
//	name is the action name
//	as is the action status. nil if no action data is available
func NewInteractionOutputFromActionStatus(
	tdoc *wot.TD, name string, as *msg.ActionStatus) *InteractionOutput {
	var output any
	var updated string
	var senderID string
	if as != nil {
		output = as.Output
		updated = as.TimeUpdated
		senderID = as.SenderID
	}
	iout := NewInteractionOutput(
		tdoc, msg.AffordanceTypeAction, name, output, updated)
	iout.SenderID = senderID
	return iout
}
