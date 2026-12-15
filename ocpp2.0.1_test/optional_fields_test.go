package ocpp2_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lorenzodonini/ocpp-go/ocpp2.0.1/iso15118"
	"github.com/lorenzodonini/ocpp-go/ocpp2.0.1/provisioning"
	"github.com/lorenzodonini/ocpp-go/ocpp2.0.1/types"
)

// Optional fields that are not set must be left out of the payload. The OCPP 2.0.1 JSON schemas
// declare them as objects or arrays, so an explicit null does not validate.
func TestUnsetOptionalFieldsAreOmitted(t *testing.T) {
	tests := []struct {
		name    string
		payload interface{}
		field   string
	}{
		{"ResetResponse", provisioning.NewResetResponse(provisioning.ResetStatusAccepted), "statusInfo"},
		{"SetNetworkProfileResponse", provisioning.NewSetNetworkProfileResponse(provisioning.SetNetworkProfileStatusAccepted), "statusInfo"},
		{"GetInstalledCertificateIdsRequest", iso15118.NewGetInstalledCertificateIdsRequest(), "certificateType"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.payload)
			require.NoError(t, err)
			var fields map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(data, &fields))
			assert.NotContains(t, fields, tc.field, "payload: %s", data)
		})
	}
}

// Optional fields that are set are still written.
func TestSetOptionalFieldsAreWritten(t *testing.T) {
	reset := provisioning.NewResetResponse(provisioning.ResetStatusAccepted)
	reset.StatusInfo = types.NewStatusInfo("200", "")
	network := provisioning.NewSetNetworkProfileResponse(provisioning.SetNetworkProfileStatusAccepted)
	network.StatusInfo = types.NewStatusInfo("200", "")
	certs := iso15118.NewGetInstalledCertificateIdsRequest()
	certs.CertificateTypes = []types.CertificateUse{types.V2GRootCertificate}
	tests := []struct {
		name     string
		payload  interface{}
		expected string
	}{
		{"ResetResponse", reset, `{"status":"Accepted","statusInfo":{"reasonCode":"200"}}`},
		{"SetNetworkProfileResponse", network, `{"status":"Accepted","statusInfo":{"reasonCode":"200"}}`},
		{"GetInstalledCertificateIdsRequest", certs, `{"certificateType":["V2GRootCertificate"]}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.payload)
			require.NoError(t, err)
			assert.JSONEq(t, tc.expected, string(data))
		})
	}
}
