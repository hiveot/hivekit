package consumer

import (
	"log/slog"

	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/utils"
)

// InteractionInput contains the last value and data schema of an input
// Use NewInteractionInput to initialize
type InteractionInput struct {
	// The property, event or action name
	Name string
	// Title with the human name provided by the interaction affordance
	Title string
	// Schema describing the data from property, event or action affordance
	Schema *wot.DataSchema
	// decoded data in its native format as described by the schema
	// eg string, int, array, object
	Raw any
	// ISO timestamp of the input value when last updated
	Timestamp string
}

// ToBool returns the value as boolean.
func (iin *InteractionInput) ToBool() bool {
	value := utils.DecodeAsBool(iin.Raw)
	return value
}

// ToInt returns the value as integer.
func (iin *InteractionInput) ToInt() int {
	value := utils.DecodeAsInt(iin.Raw)
	return value
}

// ToPrint returns the value and unit as text for presentation purposes
// This includes the unit symbol if schema has it defined.
func (iin *InteractionInput) ToPrint() string {
	text := utils.DecodeAsString(iin.Raw, 0)
	if iin.Schema != nil && iin.Schema.Unit != "" {
		text = text + " " + iin.Schema.Unit
	}
	return text
}

// ToString returns the value as a string for presentation purposes
func (iin *InteractionInput) ToString() string {
	text := utils.DecodeAsString(iin.Raw, 0)
	return text
}

// NewInteractionInput creates a new interaction input for property or action
//
//	tdi Thing Description instance with schemas for the value. Use nil if schema is unknown.
//	name of the input property or action
func NewInteractionInput(tdoc *wot.TD, name string, defaultValue any) *InteractionInput {
	if tdoc == nil {
		return nil
	}

	ii := &InteractionInput{
		Name: name,
		Raw:  defaultValue,
	}
	actionAff, found := tdoc.Actions[name]
	if found {
		if actionAff.Input != nil {
			ii.Schema = actionAff.Input
		}
		ii.Title = actionAff.Title
		// ii.Value.Unit = ii.Schema.Unit
		return ii
	}
	propAff, found := tdoc.Properties[name]
	if found {
		ii.Schema = &propAff.DataSchema
		ii.Title = propAff.Title
		// ii.Value.Unit = ii.Schema.Unit
		return ii
	}

	slog.Warn("NewInteractionInput: name not a property or action input in TD",
		"thingID", tdoc.ID, "name", name)
	return ii
}
