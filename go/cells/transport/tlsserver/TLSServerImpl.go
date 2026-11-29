package tlsserver

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/cells"
	"github.com/hiveot/hivekit/go/utils"
	"github.com/lmittmann/tint"
	"github.com/teris-io/shortid"
)

// TLSServerImpl is a hiveot cell providing a TLS HTTPS server.
// Intended for use by HTTP based application protocols.
// This implements IHttpServer and IHiveCell interfaces.
//
// Note that this does not implement the ITransportServer interface as this service
// just provides the http server for use by transport servers.
type TLSServerImpl struct {
	*cells.HiveCellBase

	// authenticator to validate incoming conncetions
	authenticator api.IAuthenticator

	// HTTP authentication handler.
	authRequestHandler func(req *http.Request) (clientID string, err error)

	config *TLSServerConfig

	// Full URL needed to connect to this server
	connectURL string

	// the actual golang HTTP/TLS server
	httpServer *http.Server

	rootRouter *chi.Mux
	pubRoute   chi.Router
	protRoute  chi.Router

	logger *log.Logger

	// certificate handler for running the server
	// caCert     *x509.Certificate
	serverCert *tls.Certificate

	// The router available for this TLS server
	// Intended for Http cells to add their routes
	router *chi.Mux

	// the RRN messaging API
	// msgAPI *api.HttpMsgHandler
}

// The default authentication handler extracts the bearer token from the authorization header
// and passes it to the configured token validator.
func (m *TLSServerImpl) DefaultAuthRequest(req *http.Request) (clientID string, err error) {
	var issuedAt time.Time
	var validUntil time.Time

	// first check client certificate
	if len(req.TLS.PeerCertificates) > 0 {
		// the TLS server verifies the certificate so at this point only the clientID is needed
		cert := req.TLS.PeerCertificates[0]
		clientID = cert.Subject.CommonName
		if clientID != "" {
			return clientID, nil
		}
	}
	if m.authenticator == nil {
		err := fmt.Errorf("DefaultAuthRequest: No authenticator set. Request denied")
		return "", err
	}
	// Expect the header to include the clientID. Only used if the authenticator requires it.
	claimedClientID := req.Header.Get(api.ClientIDHeader)
	bearerToken, _ := utils.GetBearerToken(req)
	clientID, issuedAt, validUntil, err = m.authenticator.ValidateClient(claimedClientID, bearerToken)
	if err != nil {
		return "", err
	}
	_ = issuedAt
	_ = validUntil
	return clientID, err
}

// GetAuthenticator returns the authenticator used to authenticate incoming connections
func (m *TLSServerImpl) GetAuthenticator() api.IAuthenticator {
	return m.authenticator
}

// Provide the HTTP base URL to connect to the server. Eg "https://addr:port/""
func (m *TLSServerImpl) GetConnectURL() string {
	return m.connectURL
}

// Set the handler that validates tokens.
// This will enable the protected routes.
func (m *TLSServerImpl) SetAuthenticator(authenticator api.IAuthenticator) {
	m.authenticator = authenticator
}

// startTLS configures and runs starts the TLS server,
// including a public and protected route.
//
// Starts a HTTPS TLS service
func (m *TLSServerImpl) startTLS() (err error) {
	var tlsConf *tls.Config
	cfg := m.config

	// Without a provided address the server will listen on all interfaces.
	// However connectURL is for use by consumers that need a reachable address. Therefore
	// use the external facing address if the provided one is empty.
	connectAddr := cfg.Address
	if connectAddr == "" {
		connectAddr = utils.GetOutboundIP("").String()
	}
	m.connectURL = fmt.Sprintf("https://%s:%d", connectAddr, cfg.Port)

	slog.Info("Start: Starting 'httpserver' transport server",
		"address", cfg.Address, "port", cfg.Port)

	if cfg.RootCAs == nil || cfg.ServerCert == nil {
		//no TLS possible
		if cfg.NoTLS == false {
			err := fmt.Errorf("Start aborted. Missing CA or server certificate.")
			slog.Error(err.Error())

			return err
		}
	} else {
		// setup TLS
		tlsConf = &tls.Config{
			Certificates:       []tls.Certificate{*cfg.ServerCert},
			ClientAuth:         tls.VerifyClientCertIfGiven,
			ClientCAs:          cfg.RootCAs,
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: false,
		}
	}

	logHandler := tint.NewHandler(os.Stdout, &tint.Options{
		AddSource: true, Level: slog.LevelInfo, TimeFormat: "Jan _2 15:04:05.0000"})
	m.logger = slog.NewLogLogger(logHandler, slog.LevelDebug)

	m.rootRouter = chi.NewRouter()
	m.addMiddleware(cfg)

	// setup listener
	m.httpServer = &http.Server{
		Addr: fmt.Sprintf("%s:%d", cfg.Address, cfg.Port),
		// ReadTimeout:  5 * time.Minute, // 5 min to allow for delays when 'curl' on OSx prompts for username/password
		// WriteTimeout: 10 * time.Second,
		Handler:   m.rootRouter,
		TLSConfig: tlsConf,
		//ErrorLog:  log.Default(),
	}
	lisn, err := net.Listen("tcp", m.httpServer.Addr)
	if err != nil {
		slog.Error("Start - Listen return an error", "err", err.Error())
		return err
	}

	// finally run the server in the background
	go func() {
		// serverTLSConf contains certificate and key
		err2 := m.httpServer.ServeTLS(lisn, "", "")
		//err2 := srv.httpServer.ListenAndServeTLS("", "")
		if err2 != nil && !errors.Is(err2, http.ErrServerClosed) {
			err = fmt.Errorf("TLS Server start error: %s", err2.Error())
			slog.Error(err.Error())
		} else {
			slog.Info("TLSServer stopped")
		}
	}()

	return err
}

// Stop the TLS server and close all connections.
// this waits until for up to 3 seconds for connections are closed. After that
// continue.
func (m *TLSServerImpl) Stop() {

	slog.Info("Stop: Stopping TLSServer")

	if m.httpServer != nil {
		// note that this does not (cannot?) close existing client connections
		ctx, cancelFn := context.WithTimeout(context.Background(), time.Second*3)
		err := m.httpServer.Shutdown(ctx)
		if err != nil {
			slog.Error("Stop: HTTP server graceful shutdown failed. Forcing Remove", "err", err.Error())
			_ = m.httpServer.Close()
		}
		cancelFn()
		// slog.Info("Stopped TLSServer")
	} else {
		slog.Info("Stop TLSServer - not running")
	}
	// give some time to complete the shutdown
	time.Sleep(time.Millisecond)
}

// NewTLSServerImpl creates a ready to use TLS server instance.
//
// The listening address is optional. If no address is provided this will listen on
// all available endpoints. If no address is provided then GetConnectURL() will return
// the outbound address.
//
//	config MUST have been configured with a CA and server certificate unless NoTLS is set.
//	authenticator for http requests. nil for refusing all protected routes
func NewTLSServerImpl(
	config *TLSServerConfig, authenticator api.IAuthenticator) (*TLSServerImpl, error) {

	thingID := api.HttpServerCellType + "-" + shortid.MustGenerate()
	srv := &TLSServerImpl{
		HiveCellBase:  cells.NewHiveCellBase(thingID),
		config:        config,
		authenticator: authenticator,
	}

	if srv.authRequestHandler == nil {
		srv.authRequestHandler = srv.DefaultAuthRequest
	}
	err := srv.startTLS()

	var _ api.IHttpServer = srv // interface check
	var _ api.IHiveCell = srv
	return srv, err
}
