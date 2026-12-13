package grpc_server

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"

	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/cells/transport/grpc"
	"github.com/hiveot/hivekit/go/cells/transport/grpc/server/internal"
)

// NewHiveotGrpcServer returns a ready-to-use hiveot gRPC transport server.
//
// This uses the HiveOT RRN messages as the payload.
//
//	connectURL is the URL to listen on, e.g. "" for default
//	 for example  unix:///tmp/hivekit.sock or tcp://localhost:50051
//	tlsCert is the TLS certificate to use for secure connections, or nil for insecure
//	caCert for validating client certificate auth, nil to not support client certs
//	authn is the authenticator to validate incoming connections
//
// Use SetRequestSink to set the handler for requests send by consumers
// Use SetNotificationSink to set the handler for notifications send by exposed things.
func NewHiveotGrpcServer(
	connectURL string, tlsCert *tls.Certificate, caCert *x509.Certificate,
	authn api.IAuthenticator) (grpc.IGrpcTransportServer, error) {

	return internal.StartGrpcServerImpl(connectURL, tlsCert, caCert, authn)
}

// Returns a ready-to-use hiveot gRPC server using the factory environment
func NewHiveotGrpcServerFactory(f api.ICellFactory, md *api.CellDefinition) (api.IHiveCell, error) {
	env := f.GetEnvironment()
	serverCert, err := env.GetServerCert("")
	caCert, _, err := env.GetCACert()
	_ = err

	// grpcURL := grpc.DefaultGrpcDnsURL
	grpcURL := fmt.Sprintf("dns:///:%d", env.GrpcPort)
	if md.Config != nil {
		grpcConfig, ok := md.Config.(grpc.GrpcConfig)
		if ok {
			grpcURL = grpcConfig.URL
		}
	}

	return NewHiveotGrpcServer(grpcURL, serverCert, caCert, f.GetAuthenticator())
}
