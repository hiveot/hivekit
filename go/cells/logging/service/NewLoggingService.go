package logging_service

import (
	"path"

	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/cells/logging"
	"github.com/hiveot/hivekit/go/cells/logging/service/internal"
)

// NewLoggingService creates a ready-to-use instance of the logging service.
// This logs requests and notifications to a log destination.
//
// config is the default service configuration.
func NewLoggingService(thingID string, config logging.LoggingConfig) (logging.ILoggingService, error) {
	return internal.NewLoggingServiceImpl(thingID, config)
}

// NewLoggingServiceFactory creates a logging service using the factory environment.
func NewLoggingServiceFactory(f api.ICellFactory, md *api.CellDefinition) (api.IHiveCell, error) {

	// use the application binary as the logfile name
	env := f.GetEnvironment()
	var logfilename = path.Join(env.LogsDir, f.GetEnvironment().AppID+".log")
	config := logging.NewLoggingConfig(logfilename, "")
	thingID := logging.LoggingServiceCellType
	svc, err := NewLoggingService(thingID, config)
	return svc, err
}
