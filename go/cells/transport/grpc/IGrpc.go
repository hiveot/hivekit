package grpc

import (
	"github.com/hiveot/hivekit/go/api"
)

// constants

const (
	// Hiveot gRPC cell types
	HiveotGrpcClientCellType = "hivekit:grpcclient"
	HiveotGrpcServerCellType = "hivekit:grpcserver"

	// there is no WoT gRPC specification

	// The default gRPC server listening URL
	DefaultGrpcUnixURL = "unix:///tmp/hiveot/grpc-server.sock"
	// DefaultGrpcTcpURL  = "tcp://:50051"
	// DefaultGrpcDnsURL  = "dns:///:50051"

	// The grpc service that identifies the streams
	GrpcTransportServiceName = "grpcTransport"

	// the stream names used in client and server
	StreamNameNotification    = "notification"
	StreamNameRequestResponse = "requestresponse"
)

// The default socket path for the grpc UDS server
// var HiveotGrpcSocketPath = filepath.Join(os.TempDir(), "/hiveot/grpc.sock")
// var HiveotGrpcSocketPath = "/tmp/hiveot/grpc.sock"

// optional configuration to include factory CellDefinition.Config
type GrpcConfig struct {
	// gRPC server listening URL: DefaultGrpcUnixURL or DefaultGrpcTcpURL
	URL string
}

// Interface of the Hiveot gRPC transport server
type IGrpcTransportServer interface {
	api.ITransportServer

	// todo: future API  for servicing the server
}
