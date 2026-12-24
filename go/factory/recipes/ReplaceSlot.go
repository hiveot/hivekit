package recipes

import (
	"fmt"

	"github.com/hiveot/hivekit/go/api"
)

// Return a new recipe with the cell definition whose type is {slotName} replaced with
// the given cell definition.
//
// This can be used to replace empty slots or an existing cell definition.
//
//	recipe whose slot to replace
//	slotName of the slot Type field
//	cellDef is the definition to replace in the slot
//
// This returns a copy of the given recipe with the slot set to the given slot
func ReplaceSlot(recipe []api.CellDefinition, slotName string, slot api.CellDefinition) ([]api.CellDefinition, error) {

	newRecipe := make([]api.CellDefinition, len(recipe))

	found := false
	for i, def := range recipe {
		if def.Type == slotName {
			found = true
			newRecipe[i] = slot
		} else {
			newRecipe[i] = def
		}
	}
	if !found {
		return nil, fmt.Errorf("SetSlot. Slot '%s' not found in recipe", slotName)
	}
	return newRecipe, nil
}
