package ocpp2_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ocpp16 "github.com/lorenzodonini/ocpp-go/ocpp1.6"
	"github.com/lorenzodonini/ocpp-go/ocpp1.6/core"
	"github.com/lorenzodonini/ocpp-go/ocpp2.0.1"
	"github.com/lorenzodonini/ocpp-go/ocpp2.0.1/provisioning"
	"github.com/lorenzodonini/ocpp-go/ws"
)

// OCPP 1.6 and OCPP 2.0.1 sharing a websocket server, each only seeing its own clients.
func TestMultiplex(t *testing.T) {
	const (
		v16  = "1.6"
		v201 = "2.0.1"
		port = 8890
	)
	eventC := make(chan string, 1)
	expect := func(expected string) {
		t.Helper()
		select {
		case actual := <-eventC:
			assert.Equal(t, expected, actual)
		case <-time.After(time.Second):
			t.Fatalf("timeout waiting for %q", expected)
		}
	}

	server := ws.NewServer()
	cs := ocpp16.NewCentralSystem(nil, server)
	csms := ocpp2.NewCSMS(nil, server)

	cs.SetNewChargePointHandler(func(cp ocpp16.ChargePointConnection) {
		eventC <- v16 + " connected " + cp.ID()
	})
	cs.SetChargePointDisconnectedHandler(func(cp ocpp16.ChargePointConnection) {
		eventC <- v16 + " disconnected " + cp.ID()
	})
	csms.SetNewChargingStationHandler(func(station ocpp2.ChargingStationConnection) {
		eventC <- v201 + " connected " + station.ID()
	})
	csms.SetChargingStationDisconnectedHandler(func(station ocpp2.ChargingStationConnection) {
		eventC <- v201 + " disconnected " + station.ID()
	})

	go cs.Start(port, "/{ws}")
	go csms.Start(port, "/{ws}")
	defer cs.Stop()
	defer csms.Stop()
	url := fmt.Sprintf("ws://localhost:%d", port)

	chargePoint := ocpp16.NewChargePoint("cp", nil, nil)
	require.Eventually(t, func() bool { return chargePoint.Start(url) == nil }, time.Second, 10*time.Millisecond)
	expect(v16 + " connected cp")

	station := ocpp2.NewChargingStation("station", nil, nil)
	require.NoError(t, station.Start(url))
	expect(v201 + " connected station")

	// Clients have no handlers and reject the request, which completes the round trip
	require.NoError(t, cs.Reset("cp", func(_ *core.ResetConfirmation, err error) {
		eventC <- fmt.Sprintf("%s reset %v", v16, err != nil)
	}, core.ResetTypeSoft))
	expect(v16 + " reset true")

	require.NoError(t, csms.Reset("station", func(_ *provisioning.ResetResponse, err error) {
		eventC <- fmt.Sprintf("%s reset %v", v201, err != nil)
	}, provisioning.ResetTypeOnIdle))
	expect(v201 + " reset true")

	// Clients are only known to the endpoint of their protocol
	assert.Error(t, cs.Reset("station", func(*core.ResetConfirmation, error) {}, core.ResetTypeSoft))
	assert.Error(t, csms.Reset("cp", func(*provisioning.ResetResponse, error) {}, provisioning.ResetTypeOnIdle))

	chargePoint.Stop()
	expect(v16 + " disconnected cp")
	station.Stop()
	expect(v201 + " disconnected station")
}
