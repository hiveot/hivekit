package rcdevice_recipe

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/cells/discovery"
	discovery_client "github.com/hiveot/hivekit/go/cells/discovery/client"
	"github.com/hiveot/hivekit/go/cells/reconnect"
	reconnect_service "github.com/hiveot/hivekit/go/cells/reconnect/service"
	"github.com/hiveot/hivekit/go/cells/transport/clients"
	factory_service "github.com/hiveot/hivekit/go/factory/service"
)

// Cell type name of the slot to replace with an 'exposed thing' application cell.
const AppSlotName = "AppSlot"

// RCDeviceChain defines a cell chain for IoT devices that use reverse connection
// to a gateway or hub.
// The cell with the IoT device logic is provided on start, which links it to the
// tail of the chain, where it will receive requests:
//
// Chain: discovery -> reconnect -> transportClient -> eThing
//
// Requests: gateway -> transportClient -> eThing
// Notifications: eThing -> transportClient -> gateway
var RCDeviceChain = []api.CellDefinition{
	{
		// discover the server running the directory
		// this sets the factory directory TD
		// If env.TDDURL is set then the TD it points to is downloaded.
		Type:        discovery.DiscoveryClientCellType,
		Constructor: discovery_client.NewDiscoveryClientFactory,
	},
	{
		// enable auto-reconnect for the client
		Type:        reconnect.ReconnectCellType,
		Constructor: reconnect_service.NewReconnectServiceFactory,
	},
	{
		// connect a client to the gateway/directory server.
		// This client will receive requests and pass it to the linked exposed thing
		//
		// For the exposed thing to publish its TD, it should send it to the
		// directory on the server.
		Type:        clients.TransportClientCellType,
		Constructor: clients.NewTransportClientFactory,
	},
	{
		// Option link-to slot for device/service cell
		Type:        AppSlotName,
		Constructor: nil,
	},
}

type RCDeviceRecipe struct {
	// *cells.HiveCellBase
	api.IHiveCell
	f         api.ICellFactory
	formation api.IHiveCell
	eThing    api.IHiveCell
}

// Get the client connection
func (r *RCDeviceRecipe) GetClient() api.ITransportClient {
	cell := r.f.GetCell(clients.TransportClientCellType)
	if cell == nil {
		return nil
	}
	return cell.(api.ITransportClient)
}

// Start the recipe until a signal is received
func (r *RCDeviceRecipe) Run() {
	r.Start()
	defer r.Stop()

	rcr := r.GetClient()

	fmt.Printf("Device is running. and connected with clientID '%s' to server at %v\n",
		rcr.GetClientID(), rcr.GetConnectURL())
	fmt.Println("Waiting for signal to stop...")
	r.f.WaitForSignal(context.Background())
}

// Start the factory and eThing if provided.
func (r *RCDeviceRecipe) Start() {
	slog.Info("Starting RCDeviceRecipe", "thingID", r.GetID())
	r.f.Start()
	if r.eThing != nil {
		r.eThing.Start()
	}
}

// Stop the recipe and factory.
func (r *RCDeviceRecipe) Stop() {
	slog.Info("Stopping RCDeviceRecipe", "thingID", r.GetID())
	if r.eThing != nil {
		r.eThing.Stop()
	}
	r.f.Stop()
}

// CreateRCDeviceRecipe instantiates a recipe for a reverse-connected device.
// Intended for IoT devices that use reverse connection to a gateway or Hub.
//
// Use Append(eThing) to include an exposed thing at the end of the chain.
// Call r.Start() before use.
//
// If an exposed thing is provided to the recipe it is added to the recipe chain.
// To include the device the the Thing directory of the gateway, it should publish
// its TD on Start.
//
// Invoke Start on the recipe to start the cells in the recipe and Stop to end its use.
// Invoke Run() to start the cells and wait for a signal like ^C.
//
// The recipe Transport Client cell uses env.ClientID, the auth token or clientCert to connect
// to the server. If no clientID is set then it is set to the appID, eg the binary name.
//
// This recipe is also a hive cell, requests passed to it are passed to the provided eThing,
// similar to requests received from the hub. Intended for testing.
//
// * support AppEnvironment commandline options
//   - use appID binary name as the default clientID
//   - if clientID is provided use this instead
//
// * load CA and client certificate, and auth token if found
//   - the client cert and/or token have the clientID in their name.
//
// * auto-discovery gateway/hub server URL if not provided
// * use gateway TD if available, fallback to serverURL scheme for protocol
// * enable auto-reconnect
// * establish client connection
//
//	env is the application environment containing clientID, optional directory URL.
//	 If env.TDDURL is set then the TD it points to is downloaded.
//	eThing is an optional exposed thing which is attached to the end of the
//	 recipe chain. It will receive requests from the gateway and emit notifications.
//	 It is be started when this recipe start is called.
//	 Request to write a TD to the directory are passed to the server (*).
//
// This returns the recipe, which can be used like any other cell.
func CreateRCDeviceRecipe(env *api.AppEnvironment, eThing api.IHiveCell) (
	r *RCDeviceRecipe, f api.ICellFactory, err error) {

	if env.ClientID == "" {
		env.ClientID = env.AppID
	}

	f = factory_service.NewCellFactory(env, nil)
	chain := RCDeviceChain

	formation, err := factory_service.NewChainFormation(f, chain, eThing, false)
	if err != nil {
		return nil, nil, err
	}
	// // Set the transport client of the recipe as the request sink of the eThing,
	// // so that it can publish its TD.
	// // TBD: This feels like a hack as devices dont send requests. It would be better
	// // if a device can publish its TD using a notification.
	if eThing != nil {
		tpClient, _ := f.GetCell(clients.TransportClientCellType).(api.ITransportClient)
		eThing.SetRequestSink(tpClient)
	}

	// FIXME: why does the device recipe need a thingID? the eThing has one...
	// hostname, _ := os.Hostname()
	// thingID := hostname + ":device-recipe"
	r = &RCDeviceRecipe{
		// HiveCellBase: formation, //cells.NewHiveCellBase(thingID),
		IHiveCell: formation,
		f:         f,
		formation: formation,
		eThing:    eThing,
	}

	// (*) for testing purposes, pass requests directly to the eThing.
	// if eThing != nil {
	// r.SetRequestSink(eThing)
	// }

	return r, f, err
}
