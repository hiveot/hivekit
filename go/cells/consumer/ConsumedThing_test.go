package consumer_test

import (
	"fmt"
	"testing"

	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/api/vocab"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/cells/consumer"
	"github.com/hiveot/hivekit/go/cells/thing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStartStop(t *testing.T) {

	appID := "appID"
	senderID := "me"
	thing1ID := "thing1"
	evName := "event1"
	evValue := "value1"

	et := thing.NewExposedThing(thing1ID,
		func(req *msg.RequestMessage, replyTo msg.ResponseHandler) error {
			fmt.Println("request: " + req.Operation)
			resp := req.CreateResponse(nil, nil)
			return replyTo(resp)
			// return nil
		})

	tdoc := wot.NewTD(thing1ID, "title", vocab.DeviceTypeService)
	co := consumer.NewConsumer(appID, func(notif *msg.NotificationMessage) {
		fmt.Println("Received notification")
	}, et)

	ct, err := consumer.NewConsumedThing(tdoc, co)
	require.NoError(t, err)

	notif := msg.NewNotificationMessage(senderID, msg.AffordanceTypeEvent,
		"thingID", evName, evValue)
	ct.HandleNotification(notif)

	tv := ct.GetEventValue(evName)
	assert.Equal(t, evValue, tv.Raw)

	ct.Start()
	ct.Stop()
}
