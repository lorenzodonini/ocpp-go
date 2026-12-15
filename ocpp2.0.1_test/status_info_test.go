package ocpp2_test

import (
	"encoding/json"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lorenzodonini/ocpp-go/ocpp2.0.1/diagnostics"
	"github.com/lorenzodonini/ocpp-go/ocpp2.0.1/display"
	"github.com/lorenzodonini/ocpp-go/ocpp2.0.1/provisioning"
	"github.com/lorenzodonini/ocpp-go/ocpp2.0.1/types"
)

// The OCA 2.0.1 schemas give these responses (and ClearMonitoringResultType) an optional statusInfo.
func (suite *OcppV2TestSuite) TestStatusInfoIsKept() {
	t := suite.T()
	si := `"statusInfo":{"reasonCode":"Busy","additionalInfo":"retry later"}`
	getReport := &provisioning.GetReportResponse{}
	getLog := &diagnostics.GetLogResponse{}
	getMonitoringReport := &diagnostics.GetMonitoringReportResponse{}
	getDisplayMessages := &display.GetDisplayMessagesResponse{}
	clearVariableMonitoring := &diagnostics.ClearVariableMonitoringResponse{}
	for _, c := range []struct {
		v    interface{}
		in   string
		info func() *types.StatusInfo
	}{
		{getReport, `{"status":"Rejected",` + si + `}`, func() *types.StatusInfo { return getReport.StatusInfo }},
		{getLog, `{"status":"Rejected",` + si + `}`, func() *types.StatusInfo { return getLog.StatusInfo }},
		{getMonitoringReport, `{"status":"Rejected",` + si + `}`, func() *types.StatusInfo { return getMonitoringReport.StatusInfo }},
		{getDisplayMessages, `{"status":"Unknown",` + si + `}`, func() *types.StatusInfo { return getDisplayMessages.StatusInfo }},
		{clearVariableMonitoring, `{"clearMonitoringResult":[{"status":"Rejected","id":1,` + si + `}]}`, func() *types.StatusInfo {
			return clearVariableMonitoring.ClearMonitoringResult[0].StatusInfo
		}},
	} {
		require.NoError(t, json.Unmarshal([]byte(c.in), c.v), c.in)
		require.NoError(t, types.Validate.Struct(c.v), c.in)
		info := c.info()
		require.NotNil(t, info, c.in)
		assert.Equal(t, "Busy", info.ReasonCode)
		assert.Equal(t, "retry later", info.AdditionalInfo)
		out, err := json.Marshal(c.v)
		require.NoError(t, err)
		assert.JSONEq(t, c.in, string(out))
	}
}

// An invalid statusInfo is refused, an unset one is left out.
func (suite *OcppV2TestSuite) TestStatusInfoValidation() {
	t := suite.T()
	var testTable = []GenericTestEntry{
		{provisioning.GetReportResponse{Status: types.GenericDeviceModelStatusAccepted, StatusInfo: types.NewStatusInfo("200", "")}, true},
		{provisioning.GetReportResponse{Status: types.GenericDeviceModelStatusAccepted, StatusInfo: types.NewStatusInfo("", "")}, false},
		{diagnostics.GetLogResponse{Status: diagnostics.LogStatusAccepted, StatusInfo: types.NewStatusInfo("200", "")}, true},
		{diagnostics.GetLogResponse{Status: diagnostics.LogStatusAccepted, StatusInfo: types.NewStatusInfo("", "")}, false},
		{diagnostics.GetMonitoringReportResponse{Status: types.GenericDeviceModelStatusAccepted, StatusInfo: types.NewStatusInfo("200", "")}, true},
		{diagnostics.GetMonitoringReportResponse{Status: types.GenericDeviceModelStatusAccepted, StatusInfo: types.NewStatusInfo("", "")}, false},
		{display.GetDisplayMessagesResponse{Status: display.MessageStatusAccepted, StatusInfo: types.NewStatusInfo("200", "")}, true},
		{display.GetDisplayMessagesResponse{Status: display.MessageStatusAccepted, StatusInfo: types.NewStatusInfo("", "")}, false},
		{diagnostics.ClearMonitoringResult{ID: 1, Status: diagnostics.ClearMonitoringStatusAccepted, StatusInfo: types.NewStatusInfo("200", "")}, true},
		{diagnostics.ClearMonitoringResult{ID: 1, Status: diagnostics.ClearMonitoringStatusAccepted, StatusInfo: types.NewStatusInfo("", "")}, false},
	}
	ExecuteGenericTestTable(t, testTable)
	for _, v := range []interface{}{
		provisioning.NewGetReportResponse(types.GenericDeviceModelStatusAccepted),
		diagnostics.NewGetLogResponse(diagnostics.LogStatusAccepted),
		diagnostics.NewGetMonitoringReportResponse(types.GenericDeviceModelStatusAccepted),
		display.NewGetDisplayMessagesResponse(display.MessageStatusAccepted),
		diagnostics.ClearMonitoringResult{ID: 1, Status: diagnostics.ClearMonitoringStatusAccepted},
	} {
		out, err := json.Marshal(v)
		require.NoError(t, err)
		assert.NotContains(t, string(out), "statusInfo")
	}
}
