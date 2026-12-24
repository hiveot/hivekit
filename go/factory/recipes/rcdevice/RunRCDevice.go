package rcdevice_recipe

import (
	"log/slog"

	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/factory/recipes"
	factory_service "github.com/hiveot/hivekit/go/factory/service"
	"github.com/hiveot/hivekit/go/utils"
)

// Run a reverse-connected device
//
// This provides the boilerplate for instantiating and running an exposed thing of a
// reverse connected device or service.
//
// Intended for creating plugins that connect to a gateway and run a service or device(s).
//
// This uses the given environment to:
// 1. configure logging
// 2. load the configuration from config/{clientiD}.yaml, if cfg is provided
// 3. instantiate the device/service cell using the provided factory constructor
// 4. instantiate the device recipe linked to the given device/service
// 5. add a request sink link from the cell to the communication client to enable WriteTD
// 6. run until a SIGTERM signal is received
//
//	env is the application environment
//	cfg is a pointer to the device/service cell configuration instance with default values, or nil to ignore
//		if provided its content will be populated with the loaded configuration from config/{clientID}.yaml
//	constructor is the device/service cell constructor as used in the factory and recipe
//
// This does not return until a SIGTERM signal (ctrl-c) is received or an error occurs
func RunRCDeviceRecipe(env *api.AppEnvironment, cfg interface{},
	constructor func(f api.ICellFactory, cellDef *api.CellDefinition) (api.IHiveCell, error)) error {

	// prepare the application environment and application configuration, if given
	if env.ClientID == "" {
		env.ClientID = env.AppID
	}
	env.Print(1)
	utils.SetLogging(env.LogLevel, "")

	err := env.LoadConfig(env.ClientID, cfg)
	if err != nil {
		slog.Error("Failed loading configuration", "err", err.Error())
	}

	// define the linkto cell and set it in the app slot of the rc-device chain
	cellDef := api.CellDefinition{
		Type:        AppSlotName,
		Constructor: constructor,
		Config:      cfg,
		NoLink:      false,
	}
	chain, _ := recipes.ReplaceSlot(RCDeviceChain, AppSlotName, cellDef)

	// instantiate  the chain formation with the  rc device in the application slot
	f := factory_service.NewCellFactory(env, nil)
	formation, err := factory_service.NewChainFormation(f, chain, nil, false)
	if err != nil {
		return err
	}

	// hostname, _ := os.Hostname()
	// thingID := hostname + ":device-recipe"
	r := &RCDeviceRecipe{
		// HiveCellBase: cells.NewHiveCellBase(thingID),
		IHiveCell: formation,
		f:         f,
		formation: formation,
		// eThing:    eThing,
	}

	// link the request sink from the cell to the communication client so it can write its TD
	eThing := f.GetCell(AppSlotName)
	client := r.GetClient()
	eThing.SetRequestSink(client)
	r.eThing = eThing

	// start the recipe and wait for a signal to end
	r.Run()
	return nil
}
