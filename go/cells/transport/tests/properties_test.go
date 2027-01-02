// test property messages between the protocol client and server
package transporttests

import (
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hiveot/hivekit/go/api"
	"github.com/hiveot/hivekit/go/api/msg"
	"github.com/hiveot/hivekit/go/api/wot"
	"github.com/hiveot/hivekit/go/cells/consumer"
	"github.com/hiveot/hivekit/go/cells/thing"
	"github.com/hiveot/hivekit/go/testenv"
	"github.com/hiveot/hivekit/go/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAllPropsProtocols(t *testing.T) {
	for _, testProtocol = range testProtocols {
		t.Run(testProtocol, TestAllProps)
	}
}
func TestAllProps(t *testing.T) {
	t.Run("TestObservePropertyByConsumer_"+testProtocol, TestObservePropertyByConsumer)
	t.Run("TestPublishPropertyByThing_"+testProtocol, TestPublishPropertyByThing)
	t.Run("TestReadProperty_"+testProtocol, TestReadProperty)
	t.Run("TestReadAllProperties_"+testProtocol, TestReadAllProperties)
}

// test property messages between device, server and client
// this uses the client and server helpers defined in connect_test.go

// Test observing and receiving all properties by consumer
func TestObservePropertyByConsumer(t *testing.T) {

	// this test doesnt apply to http-basic
	if testProtocol == api.WotHttpBasicProtocolType {
		return
	}
	slog.Warn(fmt.Sprintf("---Test: %s %s---\n", t.Name(), testProtocol))
	var rxVal1 atomic.Value
	var rxVal2 atomic.Value
	var thingID = "thing1"
	var propertyKey1 = "property1"
	var propertyKey2 = "property2"
	var propValue1 = "value1"
	var propValue2 = "value2"
	var wg sync.WaitGroup

	// 1. start the server
	wg.Add(2)
	testEnv, cancelFn := testenv.StartTestEnv(testProtocol, true)
	defer cancelFn()

	// 2. connect with two consumers
	co1, cc1, _ := testEnv.NewConnectedConsumer(testClientID1, api.ClientRoleViewer)
	defer cc1.Close()

	co2, cc2, _ := testEnv.NewConnectedConsumer(testClientID1, api.ClientRoleViewer)
	defer cc2.Close()

	// set the handler for property updates and subscribe
	co1.SetNotificationHook(func(ev *msg.NotificationMessage) {
		// server->client does not retain the sender in WoT
		// assert.NotEmpty(t, ev.SenderID)
		if ev.ThingID == thingID {
			rxVal1.Store(ev.Data)
			defer wg.Done()
		}
	})
	// co2 receive all events
	co2.SetNotificationHook(func(ev *msg.NotificationMessage) {
		if ev.ThingID == thingID {
			rxVal2.Store(ev.Data)
			defer wg.Done()
		}
	})

	// Client1 subscribes to one, client 2 to all property updates
	err := co1.ObserveProperty(thingID, propertyKey1)
	require.NoError(t, err)
	err = co2.ObserveProperty("", "")
	require.NoError(t, err)
	time.Sleep(time.Millisecond) // time to take effect

	// 3. Server sends a property update to consumers
	notif1 := msg.NewNotificationMessage(
		thingID, msg.AffordanceTypeProperty, thingID, propertyKey1, propValue1)
	testEnv.Server.SendNotification(notif1)

	// 4. both observers should have received it
	wg.Wait()

	assert.Equal(t, propValue1, rxVal1.Load())
	assert.Equal(t, propValue1, rxVal2.Load())

	// 5. client 1 unobserves
	err = co1.UnobserveProperty(thingID, propertyKey1)
	require.NoError(t, err)
	time.Sleep(time.Millisecond * 10) // time to take effect

	// 6. Server sends a property update to consumers
	notif2 := msg.NewNotificationMessage(
		thingID, msg.AffordanceTypeProperty, thingID, propertyKey1, propValue2)
	wg.Add(1)
	testEnv.Server.SendNotification(notif2)
	notif3 := msg.NewNotificationMessage(
		thingID, msg.AffordanceTypeProperty, thingID, propertyKey2, propValue2)
	wg.Add(1)
	testEnv.Server.SendNotification(notif3)

	// 7. property should have been received
	wg.Wait()
	assert.Equal(t, propValue1, rxVal1.Load())
	assert.Equal(t, propValue2, rxVal2.Load())

	// 8. client 2 unobserves
	err = co2.UnobserveProperty("", "")
	time.Sleep(time.Millisecond * 10)

	notif4 := msg.NewNotificationMessage(
		thingID, msg.AffordanceTypeProperty, thingID, propertyKey2, propValue1)
	wg.Add(1)
	testEnv.Server.SendNotification(notif4)

	// no change is expected
	assert.Equal(t, propValue2, rxVal2.Load())

}

// Thing publishes property updates to subscribers
func TestPublishPropertyByThing(t *testing.T) {
	slog.Warn(fmt.Sprintf("---Test: %s %s---\n", t.Name(), testProtocol))
	var propVal atomic.Value
	var thingID = "thing1"
	var propKey1 = "property1"
	var propValue1 = "value1"

	// handler of property updates on the server
	co := consumer.NewConsumer("properties-test", func(msg *msg.NotificationMessage) {
		// the server receives all notifications, we only want matching thingID
		if msg.ThingID == thingID {
			propVal.Store(msg.Data.(string))
		}
	}, nil)

	// 1. start the transport
	testEnv, cancelFn := testenv.StartTestEnv(testProtocol, true)
	testEnv.Server.SetNotificationSink(co)
	defer cancelFn()

	// 2. connect as an device
	device1, agConn1, _ := testEnv.NewRCThing(testDeviceID1, nil)
	defer agConn1.Close()

	// 3. device publishes a property update to subscribers
	device1.PubThingProperty(thingID, propKey1, propValue1)
	// todo: wait until received or timeout instead of 10msec
	time.Sleep(time.Millisecond * 10) // time to take effect

	// property received by server
	rxMsg2 := propVal.Load()
	require.NotNil(t, rxMsg2)
	assert.Equal(t, propValue1, rxMsg2)
}

// Consumer reads property from device
func TestReadProperty(t *testing.T) {
	slog.Warn(fmt.Sprintf("---Test: %s %s---\n", t.Name(), testProtocol))
	var thingID = "thing1"
	var propKey = "propKey1"
	var propValue = "value11"
	var timestamp = "mytime"

	// 1. start the device transport with the request handler
	// in this case the consumer connects to the device (unlike when using a hub)
	ag := thing.NewExposedThing("", func(req *msg.RequestMessage, replyTo msg.ResponseHandler) error {
		var resp *msg.ResponseMessage
		if req.Operation == wot.OpReadProperty && req.ThingID == thingID && req.Name == propKey {
			tv := msg.ThingValue{Raw: propValue, Timestamp: utils.FormatNowUTCMilli()}
			resp = req.CreateResponse(tv, nil)
			resp.Timestamp = timestamp
		} else {
			resp = req.CreateResponse(nil, errors.New("unexpected request"))
		}
		return replyTo(resp)
	})
	testEnv, cancelFn := testenv.StartTestEnv(testProtocol, true)
	testEnv.Server.SetRequestSink(ag)
	defer cancelFn()

	// 2. connect as a consumer
	co1, cc1, _ := testEnv.NewConnectedConsumer(testClientID1, api.ClientRoleViewer)
	defer cc1.Close()

	tv, err := co1.ReadProperty(thingID, propKey)
	require.NoError(t, err)
	assert.Equal(t, propValue, tv.Raw)
}

// Consumer reads events from device
func TestReadAllProperties(t *testing.T) {
	slog.Warn(fmt.Sprintf("---Test: %s %s---\n", t.Name(), testProtocol))
	var thingID = "thing1"
	var name1 = "prop1"
	var name2 = "prop2"
	var value1 = "value1"
	var value2 = "value2"

	// 1. start the device transport with the request handler
	// in this case the consumer connects to the device (unlike when using a hub)
	ag := thing.NewExposedThing("", func(req *msg.RequestMessage, replyTo msg.ResponseHandler) error {
		var resp *msg.ResponseMessage
		if req.Operation == wot.OpReadAllProperties {
			output := make(map[string]msg.ThingValue)
			output[name1] = msg.ThingValue{Raw: value1, Timestamp: utils.FormatNowUTCMilli()}
			output[name2] = msg.ThingValue{Raw: value2, Timestamp: utils.FormatNowUTCMilli()}
			resp = req.CreateResponse(output, nil)
		} else {
			resp = req.CreateResponse(nil, errors.New("unexpected request"))
		}
		return replyTo(resp)
	})
	testEnv, cancelFn := testenv.StartTestEnv(testProtocol, true)
	testEnv.Server.SetRequestSink(ag)
	defer cancelFn()

	// 2. connect as a consumer
	co1, cc1, _ := testEnv.NewConnectedConsumer(testClientID1, api.ClientRoleViewer)
	defer cc1.Close()

	propMap, err := co1.ReadAllProperties(thingID)
	require.NoError(t, err)
	require.Equal(t, 2, len(propMap))
	require.Equal(t, value1, propMap[name1].Raw)
	require.Equal(t, value2, propMap[name2].Raw)
}
