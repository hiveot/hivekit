package launcher_service

import (
	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/cells/launcher"
	"github.com/hiveot/hivekit/go/cells/launcher/service/internal"
)

// Create a new launcher service instance
//
// The sink forwards requests to create service accounts to authn service.
// env is the application environment with bin, certs, log and plugin directories
// cfg is the launcher configuration
func NewLauncherService(thingID string,
	env *api.AppEnvironment, cfg *launcher.LauncherConfig) (launcher.ILauncherService, error) {

	svc, err := internal.NewLauncherServiceImpl(thingID, env, cfg)
	return svc, err
}
