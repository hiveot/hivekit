package msg

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// CellTimeout is a global variable for use by all cells to use as the
// timeout for waiting for responses. It is updated by AppEnvironment when
// it is initialized.
var CellTimeout = time.Second * 3

// RnRChan is a helper for Request 'n Response message handling using channels.
// Intended to link responses in asynchronous request-response communication.
// This uses the correlationID to match responses to requests.
//
// The uses generics to specify the response message type.
//
// Usage:
//  1. create a correlationID: shortid.MustGenerate()
//  2. register the correlationID: c := Open(correlationID)
//  3. Send the request message in the client, including the correlationID
//  4. Pass all responses to the RnRChan HandlerResponse handler
//     This returns handled==false if the response must be handled manually.
//     This returns handled==true if the response was passed to a waiting handler (step 5)
//  5. Wait for a matching response using:
//     A: WaitForResponse which will block until a response is received
//     B: WaitWithCallback which returns immediately and invokes the callback when a response is received
type RnRChan struct {
	mux sync.RWMutex

	// map of correlationID to delivery status update channel
	correlData map[string]chan *ResponseMessage

	// messaging timeout
	timeout time.Duration
}

// Close removes the request channel
func (rnr *RnRChan) Close(correlationID string) {
	rnr.mux.Lock()
	defer rnr.mux.Unlock()

	slog.Debug("closing RnR channel. ", slog.String("correlationID", correlationID))
	rChan, found := rnr.correlData[correlationID]
	if found {
		delete(rnr.correlData, correlationID)
		close(rChan)
	}
}

// CloseAll force closes all channels, ending all waits for RPC responses.
func (rnr *RnRChan) CloseAll() {
	rnr.mux.Lock()
	defer rnr.mux.Unlock()
	for _, rChan := range rnr.correlData {
		close(rChan)
	}
	rnr.correlData = make(map[string]chan *ResponseMessage)

}

// HandleResponse writes a reply to the request channel.
//
// This returns true on success or false if correlationID is unknown (no-one is waiting)
// It is up to the handler of this response to close the channel when done.
//
// If a timeout occurs while writing the response to the channel, the channel is full.
// This should never happen as the channel has a buffer of 1 and is removed after it is
// read, unless the channel isn't read while duplicate responses are received in which case
// this call fails with a timeout.
//
//	resp is the response message to send
//	timeout is the maximum time to wait for the RNR send channel to accept the message.
func (rnr *RnRChan) HandleResponse(resp *ResponseMessage) bool {

	// Note: avoid a race between closing the channel and writing multiple responses.
	// This would happen if a 'pending' response arrives after a 'completed' response,
	// and 'wait-for-response' closes the channel while the second result is written.
	// This would panic, so lock the lookup and writing of the response channel.
	rnr.mux.Lock()
	rChan, isRPC := rnr.correlData[resp.CorrelationID]
	defer rnr.mux.Unlock()
	if isRPC {
		slog.Debug("HandleResponse: writing response to RnR go channel. ",
			slog.String("correlationID", resp.CorrelationID),
		)
		ctx, cancelFn := context.WithTimeout(context.Background(), rnr.timeout)
		select {
		case rChan <- resp:
		case <-ctx.Done():
			// this should never happen
			slog.Error("Response RnR go channel is full. Is no-one listening?")
			// recover
			isRPC = false
		}
		cancelFn()
	} else {
		// detect a lost response
		slog.Warn("HandleResponse: response without a RnR request.",
			slog.String("correlationID", resp.CorrelationID))
	}
	return isRPC
}

func (rnr *RnRChan) Len() int {
	rnr.mux.Lock()
	defer rnr.mux.Unlock()
	return len(rnr.correlData)
}

// Open a channel for receiving response to a request with the given correlationID.
//
// This MUST be followed with one of these ways to close the channel:
//  1. WaitForResponse(correlationID)
//  2. WaitWithCallback(correlationID)
//  3. Close(correlationID)
//
// This returns a reply channel on which the data is received. Use
// WaitForResponse(rChan)
//
// If the correlationID already exists then this returns an error.
// The request should be denied.
func (rnr *RnRChan) Open(correlationID string) error {
	slog.Debug("opening RnR channel. ", slog.String("correlationID", correlationID))
	// this needs to be able to buffer 1 response in case completed and pending
	// are received out of order.
	rnr.mux.Lock()
	defer rnr.mux.Unlock()
	if rChan, found := rnr.correlData[correlationID]; found {

		// A correlationID should never be used twice at the same time. Request should fail.
		err := fmt.Errorf("RnRChan.Open: message looping or duplicate correlationID '%s'.", correlationID)
		slog.Error(err.Error())

		// try to recover by sending an error response
		errResp := NewResponseMessage("", "", "", nil, err, "", correlationID)
		rChan <- errResp

		// panic(err.Error())
		return err
	}
	rChan := make(chan *ResponseMessage, 1)
	rnr.correlData[correlationID] = rChan
	return nil
}

// WaitForResponse blocks and waits for an answer received on the reply channel.
// This closes the channel on return.
//
// If a timeout occurs or the correlationID does not exist, then this logs and returns
// an error.
func (rnr *RnRChan) WaitForResponse(correlationID string) (resp *ResponseMessage, err error) {
	var ok bool
	rnr.mux.RLock()
	replyChan, found := rnr.correlData[correlationID]
	rnr.mux.RUnlock()
	if !found {
		err = fmt.Errorf("WaitForResponse: correlationID '%s' does not exist", correlationID)
		slog.Info(err.Error())
		return nil, err
	}
	// good, a channel was previously opened
	ctx, cancelFunc := context.WithTimeout(context.Background(), rnr.timeout)
	defer cancelFunc()
	select {
	case resp, ok = <-replyChan:
		if !ok {
			err = errors.New("WaitForResponse: Request was cancelled")
		}
		break
	case <-ctx.Done(): // timeout
		err = fmt.Errorf("WaitForResponse: Timeout after '%s'; correlationID '%s'", rnr.timeout, correlationID)
		slog.Info(err.Error())
	}
	rnr.Close(correlationID)
	return resp, err
}

// WaitWithCallback listens for a response with the given correlationID and calls the
// handler when it is received. This returns immediately.
//
// If a channel with this correlationID already exists then it is used. This is intentional
// to allow creating a channel, sending the request and wait with callback after sending is
// successful.
//
// If a channel with this correlationID does NOT exist then one is created. This is also
// intentional to sending a request after WaitWithCallback.
//
// Note that if send failed the channel must be closed with Close() to end the WaitWithCallback.
//
// The channel is automatically closed on response or timeout.
//
// This immediately returns while waiting in the background.
// If a timeout occurs or the correlationID is not unique then an error is logged.
func (rnr *RnRChan) WaitWithCallback(correlationID string, handler func(msg *ResponseMessage) error) {

	// If a correlationID already exists then use its channel
	rnr.mux.RLock()
	_, found := rnr.correlData[correlationID]
	rnr.mux.RUnlock()
	if !found {
		// open a new channel
		_ = rnr.Open(correlationID)
	}

	go func() {
		resp, err := rnr.WaitForResponse(correlationID)
		if err != nil {
			slog.Error("WaitWithCallback: wait failed", "err", err.Error())
		} else {
			err = handler(resp)
			if err != nil {
				// there is no further handling of the error so log it
				slog.Error("WaitWithCallback: handler failed", "err", err.Error())
			}
		}
	}()
}

// Create a new instance of a Request & Response channel handler.
// This supports multiple concurrent requests. Responses are matched using the correlationID.
// Use WaitWithCallback or WaitForResponse to obtain the response.
func NewRnRChan(timeout time.Duration) *RnRChan {
	r := &RnRChan{
		correlData: make(map[string]chan *ResponseMessage),
		timeout:    timeout,
	}
	return r
}
