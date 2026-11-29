package certs_service

import (
	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/cells/certs"
	"github.com/hiveot/hivekit/go/cells/certs/service/internal"
)

// Start a new instance of the default certs service.
// This uses the self-signed cert service implementation
func NewCertsService(
	thingID string, env *api.AppEnvironment, config *certs.CertsConfig,
	getRole func(clientID string) string) (
	certs.ICertsService, error) {
	svc, err := internal.NewCertsServiceImpl(thingID, env, config, getRole)
	return svc, err
}

// Create a ready-to-use instance of the certs service using the cell factory environment.
// Call Start to publish the service TD.
//
// Configuration is optional and defaults to the self-signed cert provider.
func NewCertsServiceFactory(
	f api.ICellFactory, md *api.CellDefinition) (svc api.IHiveCell, err error) {

	env := f.GetEnvironment()

	config, ok := md.Config.(*certs.CertsConfig)
	if !ok {
		config, _ = md.Config.(*certs.CertsConfig)
		if config == nil {
			config = &certs.CertsConfig{}
		}
	}
	// getAuthenticator is injected by the authn service and might not be
	// available until later.
	thingID := certs.CertsServiceCellType

	svc, err = NewCertsService(thingID, env, config,
		func(clientID string) string {
			role := f.GetAuthenticator().GetRole(clientID)
			return role
		})

	// if config.Provider == certs.LetsEncryptProvider {
	// 	m = NewLetsEncryptCertService(config)
	// } else {
	// 	m = NewSelfSignedCertService(config)
	// }
	return svc, err
}
