package testenv

import (
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/api/vocab"
	"github.com/hiveot/hivekit/go/api/wot"
	certstest "github.com/hiveot/hivekit/go/cells/certs/test"
	"github.com/hiveot/hivekit/go/cells/consumer"
	"github.com/hiveot/hivekit/go/cells/reconnect"
	reconnect_service "github.com/hiveot/hivekit/go/cells/reconnect/service"
	"github.com/hiveot/hivekit/go/cells/thing"
	"github.com/hiveot/hivekit/go/cells/transport/clients"
	grpc_server "github.com/hiveot/hivekit/go/cells/transport/grpc/server"
	httpbasic_server "github.com/hiveot/hivekit/go/cells/transport/httpbasic/server"
	ssesc_server "github.com/hiveot/hivekit/go/cells/transport/ssesc/server"
	"github.com/hiveot/hivekit/go/cells/transport/tlsserver"
	wss_server "github.com/hiveot/hivekit/go/cells/transport/wss/server"
	"github.com/hiveot/hivekit/go/utils"
)

const (
	TestServerHttpPort = 9444  // where 8444 is the common hiveot port
	TestGrpcDnsPort    = 59051 // where 50051 is the common port
	TestTimeout        = time.Minute * 3
)

var TestHome = filepath.Join(os.TempDir(), "hivekit-test")
var TestUDSPath = "/tmp/hivekit/testenv.socket"

var TestGrpcUnixURL = "unix://" + TestUDSPath

var TestGrpcTcpURL = fmt.Sprintf("tcp://:%d", TestGrpcDnsPort)
var TestGrpcDnsURL = fmt.Sprintf("dns:///:%d", TestGrpcDnsPort)

// alt UDS using TCP socket
// var TestUDSPath = ":8899"
// var TestUDSURL = "tcp://" + TestUDSPath

// var DefaultProtocol = api.HiveotWebsocketProtocolType

// var DefaultProtocol = api.HiveotGrpcUnixProtocolType

var DefaultProtocol = api.HiveotGrpcDnsProtocolType

// var DefaultProtocol = api.HiveotSseScProtocolType

// var DefaultProtocol = api.WotWebsocketProtocolType

// var DefaultProtocol = api.HttpBasicProtocolType

// testTDs are a bunch of TD's for generating test data. The first 5 are predefined and always the same.
// A higher number generates at random.
// See CreateTestTD for details.
var testTDs = []struct {
	ID         string
	Title      string
	DeviceType string
	NrEvents   int
	NrProps    int
	NrActions  int
}{
	{ID: "thing-1", Title: "Environmental Sensor",
		DeviceType: vocab.DeviceSensorEnvironment, NrEvents: 1, NrProps: 1, NrActions: 3},
	{ID: "thing-2", Title: "Light Switch",
		DeviceType: vocab.DeviceActuatorLight, NrEvents: 2, NrProps: 2, NrActions: 0},
	{ID: "thing-3", Title: "Power meter",
		DeviceType: vocab.DeviceMeterElectric, NrEvents: 3, NrProps: 3, NrActions: 1},
	{ID: "thing-4", Title: "Multisensor",
		DeviceType: vocab.DeviceSensorMulti, NrEvents: 4, NrProps: 4, NrActions: 2},
	{ID: "thing-5", Title: "Alarm",
		DeviceType: vocab.DeviceActuatorAlarm, NrEvents: 2, NrProps: 2, NrActions: 2},
}

var PropTypes = []string{vocab.PropDeviceMake, vocab.PropDeviceModel,
	vocab.PropDeviceDescription, vocab.PropDeviceFirmwareVersion, vocab.PropLocationCity}
var EventTypes = []string{vocab.PropElectricCurrent, vocab.PropElectricVoltage,
	vocab.PropElectricPower, vocab.PropEnvTemperature, vocab.PropEnvPressure}
var ActionTypes = []string{vocab.ActionDimmer, vocab.ActionSwitchSet,
	vocab.ActionSwitchToggle, vocab.ActionValveOpen, vocab.ActionValveClose}

// Test environment for testing cells
type TestEnv struct {
	// App test environment with directories
	Env *api.AppEnvironment
	// certificate bundle to use for this test environment
	CertBundle certstest.TestCertBundle
	// base http server
	HttpServer api.IHttpServer
	// The transport server connection URL
	ServerURL string
	// the transport to use for this test environment
	Server         api.ITransportServer
	ServerProtocol string
	// Authenticator to use for managing clients
	TestAuthn *TestAuthenticator
}

// Update the TD base with top level forms and security info
func (testEnv *TestEnv) AddForms(tdoc *wot.TD) {
	tpServers := testEnv.GetTpServers()
	for _, srv := range tpServers {
		srv.AddTDSecForms(tdoc)
	}
}

// CreateTestTD returns a test TD with ID "thing-{i}", and a variable
// number of properties, events and actions.
// Use withForms to include forms to connect to the testenv server, if set.
//
//	properties are named "prop-{j}
//	events are named "event-{j}
//	actions are named "action-{j}
//
// The first 10 are predefined and always the same. A higher number generates at random.
// i is the index.
func (testEnv *TestEnv) CreateTestTD(i int, withForms bool) (tdi *wot.TD) {
	ttd := testTDs[0]
	if i < len(testTDs) {
		ttd = testTDs[i]
	} else {
		ttd.ID = fmt.Sprintf("thing-%d", rand.Intn(99823))
	}

	tdi = wot.NewTD(ttd.ID, ttd.Title, ttd.DeviceType)
	// add forms
	if withForms && testEnv.Server != nil {
		testEnv.Server.AddTDSecForms(tdi)
	}

	// add random properties
	for n := 0; n < ttd.NrProps; n++ {
		propName := fmt.Sprintf("prop-%d", n)
		tdi.AddProperty(propName, "title-"+PropTypes[n], "", wot.DataTypeString).
			SetAtType(PropTypes[n])
	}
	// add random events
	for n := 0; n < ttd.NrEvents; n++ {
		evName := fmt.Sprintf("event-%d", n)
		tdi.AddEvent(evName, "title-"+EventTypes[n], "",
			&wot.DataSchema{Type: wot.DataTypeString}).
			SetAtType(EventTypes[n])
	}
	// add random actions
	for n := 0; n < ttd.NrActions; n++ {
		actionName := fmt.Sprintf("action-%d", n)
		tdi.AddAction(actionName, "title-"+ActionTypes[n], "",
			&wot.DataSchema{Type: wot.DataTypeString},
		).SetAtType(ActionTypes[n])
	}

	return tdi
}

// create a new authentication token
func (testEnv *TestEnv) CreateToken(clientID string, validity time.Duration) (token string, validUntil time.Time, err error) {
	token, validUntil, err = testEnv.TestAuthn.CreateToken(clientID, validity)
	return token, validUntil, err
}

// Return the transport servers in the test environment
// Intended for use in routers
func (testEnv *TestEnv) GetTpServers() []api.ITransportServer {
	var tpServers = []api.ITransportServer{}
	if testEnv.Server != nil {
		tpServers = append(tpServers, testEnv.Server)
	}
	return tpServers
}

// NewConnectedConsumer creates a new consumer linked to a connected transport client.
// Users must call cl.Close() when done.
//
// This uses the clientID as password
// This panics if a client cannot connect
//
//	clientID to use
//	role of the client
func (testEnv *TestEnv) NewConnectedConsumer(clientID string, role string) (
	co *consumer.Consumer, cl api.ITransportClient, token string) {

	cl, token = testEnv.NewTestClient(clientID, role)
	co = consumer.NewConsumer(clientID, nil, cl)

	err := cl.Connect()
	if err != nil {
		panic("Connection failed unexpectedly: " + err.Error())
	}
	// some protocols need time to startup background processes
	time.Sleep(time.Millisecond * 10)
	return co, cl, token
}

// NewServerThing creates an exposed thing that is a direct sink for the test server.
// Additional cells can be chained by setting them as the sink of the previous cells.
//
// An account for the thing is created and the thing is set as the request sink for the
// server.
//
// This panics if the thing cannot be created.
func (testEnv *TestEnv) NewServerThing(thingID string) *thing.ExposedThing {

	// Simple server side Thing. No account needed
	eThing := thing.NewExposedThing(thingID, nil)

	// the device is the request sink for the transport server
	testEnv.Server.SetRequestSink(eThing)
	eThing.SetNotificationSink(testEnv.Server)
	return eThing
}

// NewRCConnection is a simple helper to link an exposed Thing to a reverse
// server connection.
// This creates a test client with the given ID.
//
//	clientID is that of the client to connect as
//	eThing is the exposed thing that receives server requests and sends notifications
//
// This panics if a client cannot be created
func (testEnv *TestEnv) NewRCConnection(
	clientID string, eThing api.IHiveCell) (cc api.IConnection, authToken string) {

	// cl is the client connection for the Thing that receives requests from the
	// server and sends notifications to the server.
	cl, authToken := testEnv.NewTestClient(clientID, api.ClientRoleDevice)

	// the client delivers requests to the thing and receives notifications from it
	cl.SetRequestSink(eThing)
	eThing.SetNotificationSink(cl)

	// Finally, connect
	err := cl.Connect()
	if err != nil {
		panic("NewRCThing: test client fails to connect")
	}

	return cl, authToken
}

// NewRCThing creates a new reverse-connection exposed thing with the given ID.
// This uses connection reversal where the thing connects as a client to the server.
//
// The Thing is set as the client connection request sink. Requests received via the
// client are passed to the thing.
// The client connection is set as the thing notification sink so notifications sent
// to the server.
//
// To allow Things to act as a consumer, its request sink is set to the client connection
// and the Thing is set as the notification sink for the connection.
// Note that the Thing should have an appRequest handler set to avoid request looping.
//
// This returns the exposed Thing, its connected client connection and the auth token.
// This panics if a client cannot be created
func (testEnv *TestEnv) NewRCThing(clientID string, appReqHandler msg.RequestHandler) (
	ag *thing.ExposedThing, cc api.IConnection, authToken string) {

	// cl is the client connection for the Thing that receives requests from the
	// server and sends notifications to the server.
	cl, authToken := testEnv.NewTestClient(clientID, api.ClientRoleDevice)

	// simple exposed thing, no application request handler yet
	expThing := thing.NewExposedThing(clientID+"-thing", appReqHandler)

	// the client delivers requests to the thing and receives notifications from it
	cl.SetRequestSink(expThing)
	expThing.SetNotificationSink(cl)

	// When acting in a dual role as thing and consumer, the thing uses the client as the
	// sink for requests and receives notifications passed to the client from the server.
	// forwarding must be disabled to prevent received notifications to be sent back to the
	// client.
	expThing.SetRequestSink(cl)
	cl.SetNotificationSink(expThing)
	// disable forwarding to prevent received notifications to be forwarded back
	// to the client.
	expThing.SetForwarding(false, false)

	// Finally, connect
	err := cl.Connect()
	if err != nil {
		panic("NewRCThing: test client fails to connect")
	}

	return expThing, cl, authToken
}

// NewReconnectedConsumer creates a new consumer with the reconnect capability
// and a client with authentication credentials already set.
//
// Call rc.Run() to start the reconnect process and establish a connection.
//
// This uses the clientID as password
// This panics if a client cannot be created
//
//	clientID to use
//	role of the client
//	notifHook is the hook that receives notification passing through the consumer
func (testEnv *TestEnv) NewReconnectedConsumer(
	clientID string, role string, notifHook msg.NotificationHandler) (
	co *consumer.Consumer, rc reconnect.IReconnect, token string) {

	cc, token := testEnv.NewTestClient(clientID, role)

	// Include the reconnect service between consumer and client connection
	// the service will invoke Connect() whenStart() is invoked.
	rc, _ = reconnect_service.NewReconnectService(cc)

	co = consumer.NewConsumer("reconnected-test", notifHook, rc)

	return co, rc, token
}

// NewClient creates a new client with the given client ID and created token,
// using server TD forms.
// The test env must have a server started.
//
// Call Connect() for it to connect.
//
// This creates an account and access token for the client if needed.
//
// This panics if a client cannot be created.
func (testEnv *TestEnv) NewTestClient(
	clientID string, role string) (cl api.ITransportClient, token string) {

	// ensure the test client account exists
	err := testEnv.TestAuthn.AddClient(clientID, clientID, role)
	token, _, err = testEnv.CreateToken(clientID, time.Minute*10)
	if err != nil {
		panic("NewTestClient: createToken failed: " + err.Error())
	} else if testEnv.Server == nil {
		panic("NewTestClient: Needs a server but none is started in test env")
	}
	// create a connection to the test server
	serverTD := testEnv.Server.GetTD()
	form, _ := serverTD.GetForm("", "", "", "")
	cl, err = clients.NewTransportClientFromForm(serverTD, form, testEnv.CertBundle.RootCAs)

	// disable forwarding. This should not make a difference unless Forward... is used instead of Emit...
	// cl.SetForwarding(false, false)

	if err == nil {
		err = cl.SetAuthToken(clientID, token, wot.SecSchemeBearer)
	}
	// if err == nil {
	// 	err = cl.Connect()
	// }
	if err != nil {
		runtime.Breakpoint()
		panic("NewTestClient failed to connect:" + err.Error())
	}
	return cl, token
}

// Start a new test transport server .
//
// This can be called multiple times to support multiple servers. However, only the
// first server will be stored in the 'TestEnv.Server' property.
//
// protocols is one of a list of the server protocols to support. "" for default.
// protocols:
// * api.ProtocolTypeWotHTTPBasic
// * ProtocolTypeWotWSS
// * ProtocolTypeHiveotSSE
// * and more
func (testEnv *TestEnv) StartTestServer(protocol string) (srv api.ITransportServer) {
	var err error
	if protocol == "" {
		protocol = DefaultProtocol
	}
	switch protocol {
	case api.HiveotGrpcTcpProtocolType, api.HiveotGrpcDnsProtocolType:
		serverCert := testEnv.CertBundle.ServerCert
		caCert := testEnv.CertBundle.CaCert
		srv, err = grpc_server.NewHiveotGrpcServer(
			TestGrpcTcpURL, serverCert, caCert, testEnv.TestAuthn)

	case api.HiveotGrpcUnixProtocolType:
		serverCert := testEnv.CertBundle.ServerCert
		caCert := testEnv.CertBundle.CaCert
		srv, err = grpc_server.NewHiveotGrpcServer(
			TestGrpcUnixURL, serverCert, caCert, testEnv.TestAuthn)

	case api.HiveotSseScProtocolType:
		testEnv.StartHttpServer(false)
		srv, err = ssesc_server.StartSseScServer(testEnv.HttpServer)

	case api.HiveotWebsocketProtocolType:
		testEnv.StartHttpServer(false)
		srv, err = wss_server.StartHiveotWssServer(testEnv.HttpServer)

	case api.WotHttpBasicProtocolType:
		testEnv.StartHttpServer(false)
		srv, err = httpbasic_server.NewHttpBasicServer(testEnv.HttpServer)
		// http only, no subprotocol bindings

	case api.WotWebsocketProtocolType:
		testEnv.StartHttpServer(false)
		srv, err = wss_server.StartWotWssServer(testEnv.HttpServer)

	default:
		err = errors.New("StartTestServer: unknown protocol name: " + protocol)
	}
	// avoid unnecesary notification warnings as notifications created by the server can be ignored.
	// srv.SetNotificationSink(func(*msg.NotificationMessage) { /*dummy*/ })

	if err != nil {
		slog.Error("StartTestServer: Unable to create transport server service: ", "err", err.Error())

		runtime.Breakpoint()
		panic("StartTestServer failed")

		// return nil, err
	}
	// dont override the first transport server in case multiple transports are used
	if testEnv.Server == nil {
		testEnv.Server = srv
		testEnv.ServerProtocol = protocol
		testEnv.ServerURL = srv.GetConnectURL()
	}
	return srv
}

// StartHttpServer starts a http transport server with default port, test certs and dummy authenticator
//
// This server is needed for http-basic, websocket, hiveot-sse-sc subprotocols
// Also used to serve http endpoints for the directory and authn users.
//
// If the http server is already running then do nothing.
// This returns the http server and its URL
// This panic if the server cannot be started.
func (testEnv *TestEnv) StartHttpServer(logging bool) (api.IHttpServer, string) {
	var err error
	if testEnv.HttpServer != nil {
		return testEnv.HttpServer, testEnv.ServerURL
	}

	// cert uses localhost
	cfg := tlsserver.NewTLSServerConfig(
		testEnv.CertBundle.ServerAddr, testEnv.Env.HttpsPort,
		testEnv.CertBundle.ServerCert,
		testEnv.CertBundle.RootCAs,
		logging)

	// cfg.Address = fmt.Sprintf("%s:%d", certBundle.ServerAddr, testServerHttpPort)

	testEnv.HttpServer, err = tlsserver.NewTLSServer(cfg, testEnv.TestAuthn)
	if err != nil {
		panic("unable to start TLS server: " + err.Error())
	}
	testEnv.ServerURL = testEnv.HttpServer.GetConnectURL()
	return testEnv.HttpServer, testEnv.ServerURL
}

// stop running servers
func (testEnv *TestEnv) Stop() {
	if testEnv.Server != nil {
		testEnv.Server.Stop()
		testEnv.Server = nil
	}
	if testEnv.HttpServer != nil {
		testEnv.HttpServer.Stop()
		testEnv.HttpServer = nil
	}
}

// NewTestEnv creates a new test environment with certificates and a dummy authenticator.
//
// This:
//   - sets the home directory to {os.TempDir}/{TestHome}
//   - sets the global cell timeout to 180 seconds
//   - does not start any servers.
//
// Use StartHttpServer,StartTestServer to initialize startup the servers.
// This creates a HTTP server, protocol server, certificates and a dummy authenticator
//
// if clean is set then delete the content of the home folder for a clean start.
func NewTestEnv(clean bool) *TestEnv {
	if clean {
		os.RemoveAll(TestHome)
		os.MkdirAll(TestHome, 0750)
	}
	appEnv := api.NewAppEnvironment(TestHome, false)

	// this is the global messaging timeout. Normally set to 3 seconds but when testing
	// using breakpoints this must be higher.
	msg.CellTimeout = TestTimeout
	appEnv.SetRpcTimeout(TestTimeout)

	utils.SetLogging("info", "")
	appEnv.HttpsPort = TestServerHttpPort
	appEnv.GrpcPort = TestGrpcDnsPort
	// ensure the directories exist
	os.MkdirAll(appEnv.BinDir, 0750)
	os.MkdirAll(appEnv.CertsDir, 0700)
	os.MkdirAll(appEnv.ConfigDir, 0750)
	os.MkdirAll(appEnv.LogsDir, 0750)
	// os.MkdirAll(appEnv.PluginsDir, 0750)
	os.MkdirAll(appEnv.StoresDir, 0750)
	certBundle := certstest.CreateTestCertBundle(utils.KeyTypeED25519)
	appEnv.SetCACert(certBundle.CaCert, certBundle.CaPrivKey)
	testEnv := &TestEnv{
		Env:        appEnv,
		CertBundle: certBundle,
		TestAuthn:  NewTestAuthenticator(),
	}
	return testEnv
}

// StartTestEnv start a new test environment for the given transport protocol type.
// If no protocol type is provided this uses the default protocol (top of this file.)
// This starts a HTTP server, protocol server, certificates and a test authenticator
// if clean is set then delete the content of the home folder for a clean start.
func StartTestEnv(protocol string, clean bool) (testEnv *TestEnv, cancelFunc func()) {
	testEnv = NewTestEnv(clean)
	testEnv.StartHttpServer(true)
	testEnv.Server = testEnv.StartTestServer(protocol)
	testEnv.Server.Start()

	return testEnv, func() {
		// give connections time to close client side before forcing them to close server side
		time.Sleep(time.Millisecond)
		testEnv.Server.Stop()
		testEnv.HttpServer.Stop()
	}
}
