package internal

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/araddon/dateparse"
	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/cells/history"
)

// HistoryServiceImpl is the messaging request handler for reading the history.
// This support a cursor for long range iteration of the history.
// type HistoryServiceImpl struct {
// 	// routing address of the things to read history of
// 	histStore history.IHistoryService

// 	// cache of remote cursors
// 	cursorCache bucketstore.ICursorCache

// 	isRunning bool
// }

// HandleRequest handles incoming requests for reading the history
func (svc *HistoryServiceImpl) HandleRequest(req *msg.RequestMessage, replyTo msg.ResponseHandler) (err error) {

	if req.ThingID != svc.GetID() && req.ThingID != history.HistoryServiceCellType {
		// if the request is not for this service, store it and forward.
		go func() {
			if svc.config.RequestFilter.AcceptRequest(req) {
				svc.StoreRequest(req)
			}
		}()
		return svc.ForwardRequest(req, replyTo)
	}

	// handle requests for the history service itself
	if req.SenderID == "" {
		return fmt.Errorf("missing senderID")
	}
	slog.Info("HandleRequest",
		slog.String("op", req.Operation),
		slog.String("name", req.Name),
		slog.String("sender", req.SenderID))

	switch req.Operation {
	case wot.OpInvokeAction:
		resp := svc.HandleInvokeAction(req)
		return replyTo(resp)

	case wot.OpWriteProperty:
		resp := svc.HandleWriteProperty(req)
		return replyTo(resp)

	default:
		// handle the read and query requests
		return svc.ExposedThing.HandleRequest(req, replyTo)
	}
}

// HandleInvokeAction handles invoking an action
func (svc *HistoryServiceImpl) HandleInvokeAction(req *msg.RequestMessage) *msg.ResponseMessage {
	var err error
	var output any

	switch req.Name {
	case history.CreateCursorMethod:
		output, err = svc.handleCreateCursor(req)
	case history.CursorFirstMethod:
		output, err = svc.handleFirst(req)
	case history.CursorLastMethod:
		output, err = svc.handleLast(req)
	case history.CursorNextMethod:
		output, err = svc.handleNext(req)
	case history.CursorNextNMethod:
		output, err = svc.handleNextN(req)
	case history.CursorPrevMethod:
		output, err = svc.handlePrev(req)
	case history.CursorPrevNMethod:
		output, err = svc.handlePrevN(req)
	case history.CursorReleaseMethod:
		output, err = svc.handleReleaseCursor(req)
	case history.CursorSeekMethod:
		output, err = svc.handleSeek(req)
	case history.ReadHistoryAction:
		output, err = svc.handleReadHistory(req)
	default:
		err = errors.New("Unknown Action '" + req.Name + "' of service '" + req.ThingID + "'")
	}
	resp := req.CreateResponse(output, err)
	return resp
}

// handleCreateCursor returns an iterator for ThingMessage objects.
func (svc *HistoryServiceImpl) handleCreateCursor(req *msg.RequestMessage) (any, error) {
	var args history.CreateCursorArgs

	err := req.DecodeInput(&args)
	if err != nil || args.ThingID == "" {
		return nil, fmt.Errorf("missing thingID")
	}
	slog.Info("CreateCursor for thing: ", "thingID", args.ThingID)

	cursorKey, err := svc.CreateCursor(req.SenderID, args.ThingID, args.Name)
	return cursorKey, err
}

// handleFirst
func (svc *HistoryServiceImpl) handleFirst(req *msg.RequestMessage) (any, error) {
	var cursorKey string
	var valueResp history.CursorValueResp

	err := req.DecodeInput(&cursorKey)
	if err != nil || cursorKey == "" {
		return nil, fmt.Errorf("missing cursorKey")
	}
	tv, valid, err := svc.First(req.SenderID, cursorKey)
	valueResp.Valid = valid
	valueResp.Value = tv
	return valueResp, err
}

// handleLast
func (svc *HistoryServiceImpl) handleLast(req *msg.RequestMessage) (any, error) {
	var cursorKey string
	var valueResp history.CursorValueResp

	err := req.DecodeInput(&cursorKey)
	if err != nil || cursorKey == "" {
		return nil, fmt.Errorf("missing cursorKey")
	}
	tv, valid, err := svc.Last(req.SenderID, cursorKey)
	valueResp.Valid = valid
	valueResp.Value = tv
	return valueResp, err
}

func (svc *HistoryServiceImpl) handleNext(req *msg.RequestMessage) (any, error) {
	var cursorKey string
	var valueResp history.CursorValueResp

	err := req.DecodeInput(&cursorKey)
	if err != nil || cursorKey == "" {
		return nil, fmt.Errorf("missing cursorKey")
	}
	tv, valid, err := svc.Next(req.SenderID, cursorKey)
	valueResp.Valid = valid
	valueResp.Value = tv
	return valueResp, err
}

func (svc *HistoryServiceImpl) handleNextN(req *msg.RequestMessage) (any, error) {
	var cursorNArgs history.CursorNArgs
	var cursorNResp history.CursorNResp

	err := req.DecodeInput(&cursorNArgs)
	if err != nil || cursorNArgs.CursorKey == "" {
		return nil, fmt.Errorf("missing cursorKey")
	}
	until, err := dateparse.ParseAny(cursorNArgs.Until)
	if err != nil {
		return nil, fmt.Errorf("invalid timestamp '%s': %s", cursorNArgs.Until, err.Error())
	}

	tvList, itemsRemaining, err := svc.NextN(
		req.SenderID, cursorNArgs.CursorKey, until, cursorNArgs.Limit)
	cursorNResp.Values = tvList
	cursorNResp.ItemsRemaining = itemsRemaining
	return cursorNResp, err
}

func (svc *HistoryServiceImpl) handlePrev(req *msg.RequestMessage) (any, error) {
	var cursorKey string
	var valueResp history.CursorValueResp

	err := req.DecodeInput(&cursorKey)
	if err != nil || cursorKey == "" {
		return nil, fmt.Errorf("missing cursorKey")
	}
	tv, valid, err := svc.Prev(req.SenderID, cursorKey)
	valueResp.Valid = valid
	valueResp.Value = tv
	return valueResp, err
}

func (svc *HistoryServiceImpl) handlePrevN(req *msg.RequestMessage) (any, error) {
	var cursorNArgs history.CursorNArgs
	var cursorNResp history.CursorNResp

	err := req.DecodeInput(&cursorNArgs)
	if err != nil || cursorNArgs.CursorKey == "" {
		return nil, fmt.Errorf("missing cursorKey")
	}
	until, err := dateparse.ParseAny(cursorNArgs.Until)
	if err != nil {
		return nil, fmt.Errorf("invalid timestamp '%s': %s", cursorNArgs.Until, err.Error())
	}
	tvList, itemsRemaining, err := svc.PrevN(
		req.SenderID, cursorNArgs.CursorKey, until, cursorNArgs.Limit)
	cursorNResp.Values = tvList
	cursorNResp.ItemsRemaining = itemsRemaining
	return cursorNResp, err
}

// handleReadHistory the history for the given time, duration and limit
// For more extensive result use the cursor
// To go back in time use the negative duration.
func (svc *HistoryServiceImpl) handleReadHistory(req *msg.RequestMessage) (any, error) {
	var args history.ReadHistoryArgs
	var output history.ReadHistoryResp

	err := req.DecodeInput(&args)
	if err != nil || args.Timestamp == "" {
		return nil, fmt.Errorf("ReadHistory: Invalid arguments: %w", err)
	}
	ts, err := dateparse.ParseAny(args.Timestamp)
	if err != nil {
		return nil, fmt.Errorf("invalid timestamp '%s': %s", args.Timestamp, err.Error())
	}
	output.Values, output.ItemsRemaining, err = svc.ReadHistory(
		args.ThingID, args.AffordanceName, ts, args.Duration, args.Limit)
	return output, err
}

func (svc *HistoryServiceImpl) handleReleaseCursor(req *msg.RequestMessage) (any, error) {

	cursorKey := req.ToString(0)
	if cursorKey == "" {
		return nil, fmt.Errorf("missing cursorKey")
	}
	err := svc.ReleaseCursor(req.SenderID, cursorKey)
	return nil, err
}

func (svc *HistoryServiceImpl) handleSeek(req *msg.RequestMessage) (any, error) {
	var seekArgs history.CursorSeekArgs
	var valueResp history.CursorValueResp

	err := req.DecodeInput(&seekArgs)
	if err != nil || seekArgs.CursorKey == "" {
		return nil, fmt.Errorf("missing cursorKey")
	}
	ts, err := dateparse.ParseAny(seekArgs.Timestamp)
	if err != nil {
		return nil, fmt.Errorf("invalid timestamp '%s': %s", seekArgs.Timestamp, err.Error())
	}
	tv, valid, err := svc.Seek(req.SenderID, seekArgs.CursorKey, ts)
	valueResp.Valid = valid
	valueResp.Value = tv
	return valueResp, err
}

// HandleWriteProperty handles request to update a property
func (svc *HistoryServiceImpl) HandleWriteProperty(req *msg.RequestMessage) *msg.ResponseMessage {
	var err error
	var output any

	switch req.Name {
	// TODO: if add configuration for this service
	default:
		err = fmt.Errorf("HandleWriteProperty: Unknown property '%s' or not writable", req.Name)
	}
	resp := req.CreateResponse(output, err)
	return resp
}
