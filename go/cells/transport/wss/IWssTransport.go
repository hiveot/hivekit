package wss

import "github.com/hiveot/hivekit/go/api"

const (
	// Hiveot websocket sub-protocol
	HiveotWebsocketClientCellType = "hivekit:wssclient"
	HiveotWebsocketServerCellType = "hivekit:wssserver"
	HiveotWebsocketServerThingID  = HiveotWebsocketServerCellType
	HiveotWebsocketPath           = "/hiveot/wss"

	// WoT websocket sub-protocol
	WotWebsocketClientCellType = "hivekit:wotwssclient"
	WotWebsocketServerCellType = "hivekit:wotwssserver"
	WotWebsocketServerThingID  = WotWebsocketServerCellType
	WotWebsocketPath           = "/wot/wss"
)

// Interface of the Hiveot websocket server
type IWssTransportServer interface {
	api.ITransportServer
}
