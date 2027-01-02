package internal

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/cells/launcher"
	"github.com/hiveot/hivekit/go/utils"
)

// HandleRequest handles service requests
// TODO: add sender role check
func (svc *LauncherServiceImpl) HandleRequest(req *msg.RequestMessage, replyTo msg.ResponseHandler) (err error) {

	if req.ThingID != svc.GetID() && req.ThingID != launcher.LauncherServiceCellType {
		return svc.ForwardRequest(req, replyTo)
	}

	slog.Info("HandleRequest: ",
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
func (svc *LauncherServiceImpl) HandleInvokeAction(req *msg.RequestMessage) *msg.ResponseMessage {
	var err error
	var output any

	switch req.Name {
	case launcher.StartPluginAction:
		var args string
		err = utils.DecodeAsObject(req.Input, &args)
		if err == nil {
			output, err = svc.StartPlugin(args)
		} else {
			err = errors.New("bad function argument: " + err.Error())
		}
	case launcher.StopAllPluginsAction:
		var args bool
		err = utils.DecodeAsObject(req.Input, &args)
		if err == nil {
			err = svc.StopAllPlugins(args)
		} else {
			err = errors.New("bad function argument: " + err.Error())
		}
	case launcher.StopPluginAction:
		var args string
		err = utils.DecodeAsObject(req.Input, &args)
		if err == nil {
			output, err = svc.StopPlugin(args)
		} else {
			err = errors.New("bad function argument: " + err.Error())
		}
	case launcher.ListPluginsAction:
		var args bool
		err = utils.DecodeAsObject(req.Input, &args)
		if err == nil {
			output, err = svc.ListPlugins(args)
		} else {
			err = errors.New("bad function argument: " + err.Error())
		}
	case launcher.StartAllPluginsAction:
		err = svc.StartAllPlugins()
	default:
		err = errors.New("Unknown Action '" + req.Name + "' of service '" + req.ThingID + "'")
	}
	resp := req.CreateResponse(output, err)
	return resp
}

// HandleWriteProperty handles request to update a property
func (svc *LauncherServiceImpl) HandleWriteProperty(req *msg.RequestMessage) *msg.ResponseMessage {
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
