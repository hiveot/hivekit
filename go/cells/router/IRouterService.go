package router

import (
	"crypto/tls"

	"github.com/hiveot/hivekit/go/api"
)

const RouterCellType = "hivekit:router"

// Interface of the stand-alone device router service.
type IRouterService interface {
	api.IHiveCell

	// AddCredentials adds the secret to access a Thing.
	//
	// The credentials will be applied for all other Things that are accessed
	// through the device that hosts the Thing. This is the case for gateways.
	//
	// This stores the credentials using the connect URL, eg all Things that use
	// the same connection endpoint.
	//
	// If no thingID is provided then use these credentials as the fallback for all
	// Things. Intended for testing only as this exposes the token to all servers it
	// tries connecting to.
	//
	// If credentials for the given Thing's device already exists then it is replaced.
	// Used in combination with the Thing TD that describes how the secret is used to
	// authenticate with the device.
	//
	// thingID is the thingID hosted by a device.
	// clientID is the ID the router service uses to identify itself as when connecting to
	//  the device that hosts the Thing.
	// secret is the auth token or cert tls PEM used to authenticate as the clientID.
	// secScheme indicates the type of credentials stored: SecSchemeBearer, ...
	//  See also SecSchemeXyz and https://www.w3.org/TR/wot-thing-description11/#securityscheme
	//  This also supports secSchemeCert although WoT removed it from the draft.
	//
	// When routing a request to a Thing device, this secret is used to authenticate
	// when creating a new connection. This is typically bearer token or client cert.
	AddCredentials(thingID string, clientID string, secret string, secScheme string) error

	// Provide the URL of the first server the router has connected to.
	// GetServerURL() (string, bool)

	// Return a flag indicating whether the credentials are set for a Thing
	// The TD of the thing has to be available.
	HasCredentials(thingID string) (credType string, found bool)

	// Remove the secret to access a Thing.
	// The TD of the thing has to be available.
	RemoveCredentials(thingID string) error

	// Enable/disable auto reconnect for new connections
	SetAutoReconnect(enable bool)

	// Set the default client certificate the router can use to authenticate new
	// client connections.
	// See also AddDeviceCredential() for a per-device authentication.
	SetClientCert(*tls.Certificate)
}
