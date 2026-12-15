package ocpp2_test

import (
	"encoding/json"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lorenzodonini/ocpp-go/ocpp2.0.1/authorization"
	"github.com/lorenzodonini/ocpp-go/ocpp2.0.1/types"
)

// IdTokenInfoType.evseId and the additionalInfo of groupIdToken (an IdTokenType) of the OCA 2.0.1 schemas
// are decoded, validated and encoded again.
func (suite *OcppV2TestSuite) TestIdTokenInfoEvseIdAndGroupAdditionalInfo() {
	t := suite.T()
	in := `{"idTokenInfo":{"status":"Accepted","evseId":[1,2],` +
		`"groupIdToken":{"idToken":"G1","type":"Central","additionalInfo":[{"additionalIdToken":"A1","type":"someType"}]}}}`
	var res authorization.AuthorizeResponse
	require.NoError(t, json.Unmarshal([]byte(in), &res))
	require.NoError(t, types.Validate.Struct(res))
	assert.Equal(t, []int{1, 2}, res.IdTokenInfo.EvseId)
	require.NotNil(t, res.IdTokenInfo.GroupIdToken)
	assert.Equal(t, []types.AdditionalInfo{{AdditionalIdToken: "A1", Type: "someType"}}, res.IdTokenInfo.GroupIdToken.AdditionalInfo)
	out, err := json.Marshal(res)
	require.NoError(t, err)
	assert.JSONEq(t, in, string(out))

	// Unset, both are left out.
	out, err = json.Marshal(authorization.NewAuthorizationResponse(types.IdTokenInfo{Status: types.AuthorizationStatusAccepted,
		GroupIdToken: &types.GroupIdToken{IdToken: "G1", Type: types.IdTokenTypeCentral}}))
	require.NoError(t, err)
	assert.JSONEq(t, `{"idTokenInfo":{"status":"Accepted","groupIdToken":{"idToken":"G1","type":"Central"}}}`, string(out))
}
