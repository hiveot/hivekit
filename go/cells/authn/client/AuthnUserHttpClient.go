package authn_client

import (
	"crypto/x509"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/cells/authn"
	"github.com/hiveot/hivekit/go/cells/transport/tlsclient"
	jsoniter "github.com/json-iterator/go"
)

// AuthnUserHttpClient is a http client for authentication operations such as login using http requests.
// This is a simple API for clients to be able to obtain an auth token and refresh it.
type AuthnUserHttpClient struct {
	tlsClient tlsclient.ITLSClient
}

// Close the underlying TLS client used by the authentication client
func (cl *AuthnUserHttpClient) Close() {
	cl.tlsClient.Close()
}

// Return the client's profile.
// The client must be authenticated first.
func (cl *AuthnUserHttpClient) GetProfile() (profile authn.ClientProfile, err error) {
	getProfilePath := authn.HttpGetProfilePath
	outputRaw, status, err := cl.tlsClient.Get(getProfilePath)

	if err == nil && status == http.StatusOK {
		err = jsoniter.Unmarshal(outputRaw, &profile)
	}
	return profile, err
}

// Return the TLS client used to connect to the authn server.
// This can be used anywhere an http client is needed for the same server.
func (cl *AuthnUserHttpClient) GetTlsClient() tlsclient.ITLSClient {
	return cl.tlsClient
}

func (cl *AuthnUserHttpClient) LoginWithPassword(clientID string, password string) (newToken string, err error) {

	// LoginWithPassword posts a login request to the TLS server using a login ID and
	// password and obtain an auth token for use with SetAuthToken.
	// This uses the http-basic login endpoint.
	//
	// TBD: is there a WoT standardized auth method?
	//
	slog.Info("LoginWithPassword", "clientID", clientID)

	args := authn.UserLoginArgs{
		UserName: clientID,
		Password: password,
	}

	argsJSON, _ := jsoniter.Marshal(args)
	loginPath := authn.HttpPostLoginPath
	outputRaw, status, err := cl.tlsClient.Post(loginPath, []byte(argsJSON))

	if err == nil && status == http.StatusOK {
		err = jsoniter.Unmarshal(outputRaw, &newToken)
		// apply the new token in this client
		cl.tlsClient.SetAuthToken(clientID, newToken)
	}
	if err != nil {
		slog.Warn("LoginWithPassword failed: " + err.Error())
	}
	return newToken, err

}

func (cl *AuthnUserHttpClient) Logout(token string) (err error) {

	logoutPath := authn.HttpPostLogoutPath
	_, _, err = cl.tlsClient.Post(logoutPath, nil)
	cl.tlsClient.Close()
	return err
}

// Use the http address to request a token refresh
func (cl *AuthnUserHttpClient) RefreshToken(oldToken string) (newToken string, err error) {

	clientID := cl.tlsClient.GetClientID()
	refreshPath := authn.HttpPostRefreshPath
	dataJSON, _ := jsoniter.Marshal(oldToken)
	// first initialize the client with the old token
	cl.tlsClient.SetAuthToken(clientID, oldToken)
	// post a request and expect an instance response
	outputRaw, status, err := cl.tlsClient.Post(refreshPath, dataJSON)

	if err == nil && status == http.StatusOK {
		err = jsoniter.Unmarshal(outputRaw, &newToken)
	}

	if err != nil {
		slog.Warn("RefreshToken failed: " + err.Error())
	} else {
		// apply the token to the connection
		err = cl.tlsClient.SetAuthToken(clientID, oldToken)
	}
	return newToken, err
}

// Save the token to the tokensDir directory under the name {clientID}.token
//
// Intended for storing tokens for core services and admin user.
func (cl *AuthnUserHttpClient) SaveToken(tokensDir string, clientID string, token string) error {
	tokenFile := filepath.Join(tokensDir, clientID+api.DefaultTokenFileSuffix)

	err := os.MkdirAll(tokensDir, 0700)
	if err != nil {
		err = fmt.Errorf("SaveToken can't ensure directory '%s' exist: %w", tokensDir, err)
		slog.Info(err.Error())
		return err
	}
	// the old token can't be overwritten
	_ = os.Remove(tokenFile)
	err = os.WriteFile(tokenFile, []byte(token), 0400)
	if err != nil {
		err = fmt.Errorf("SaveToken failed: %w", err)
		slog.Info(err.Error())
	}

	return err
}

// set the clientID and authn token this client uses
func (cl *AuthnUserHttpClient) SetAuthToken(clientID string, token string) (err error) {

	cl.tlsClient.SetAuthToken(clientID, token)
	return nil
}

// NewUserAuthnHttpClient creates an instance of the authentication client to login and obtain
// auth tokens.
//
//	serverURL is the host:port of the http server
//	rootCAs are available CA certificates for validating the server cert
func NewUserAuthnHttpClient(serverURL string, rootCAs *x509.CertPool) *AuthnUserHttpClient {
	tlsClient := tlsclient.NewTLSClient(serverURL, rootCAs)
	return &AuthnUserHttpClient{
		tlsClient: tlsClient,
	}
}

// LoginWithForm invokes login using a form - temporary helper
// intended for testing a connection to a web server.
//
// This sets the bearer token for further requests. It requires the server
// to set a session cookie in response to the login.
//func (cl *HiveotSseClient) LoginWithForm(
//	password string) (newToken string, err error) {
//
//	// TBD: does this client need a cookie jar???
//	formMock := url.Values{}
//	formMock.Add("loginID", cl.GetClientID())
//	formMock.Add("password", password)
//
//	var loginHRef string
//	f := cl.getForm(td.HTOpLoginWithForm, "", "")
//	if f != nil {
//		loginHRef, _ = f.GetHRef()
//	}
//	loginURL, err := url.Parse(loginHRef)
//	if err != nil {
//		return "", err
//	}
//	if loginURL.Host == "" {
//		loginHRef = cl.fullURL + loginHRef
//	}
//
//	//PostForm should return a cookie that should be used in the http connection
//	if loginHRef == "" {
//		return "", errors.New("Login path not found in getForm")
//	}
//	resp, err := cl.httpClient.PostForm(loginHRef, formMock)
//	if err != nil {
//		return "", err
//	}
//
//	// get the session token from the cookie
//	//cookie := resp.Request.Header.Get("cookie")
//	cookie := resp.Header.Get("cookie")
//	kvList := strings.Split(cookie, ",")
//
//	for _, kv := range kvList {
//		kvParts := strings.SplitN(kv, "=", 2)
//		if kvParts[0] == "session" {
//			cl.bearerToken = kvParts[1]
//			break
//		}
//	}
//	if cl.bearerToken == "" {
//		slog.Error("No session cookie was received on login")
//	}
//	return cl.bearerToken, err
//}
