package gows

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

func pixButton(t *testing.T, msg *waE2E.Message) *waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton {
	t.Helper()
	assert.Nil(t, msg.ViewOnceMessage, "payment_info must not be wrapped in view-once")
	interactive := msg.GetInteractiveMessage()
	require.NotNil(t, interactive)
	flow := interactive.GetNativeFlowMessage()
	require.NotNil(t, flow)
	require.Len(t, flow.GetButtons(), 1)
	return flow.GetButtons()[0]
}

func TestBuildPixKeyMessage_ButtonParamsGolden(t *testing.T) {
	msg, err := BuildPixKeyMessage(PixKeyMessage{
		MerchantName: " Loja Teste ",
		Key:          " 12345678901 ",
		KeyType:      " cpf ",
		ReferenceID:  "REF123",
	}, nil)
	require.NoError(t, err)

	button := pixButton(t, msg)
	assert.Equal(t, "payment_info", button.GetName())
	assert.JSONEq(t, `{
		"currency": "BRL",
		"total_amount": {"value": 0, "offset": 100},
		"reference_id": "REF123",
		"type": "physical-goods",
		"order": {
			"status": "pending",
			"subtotal": {"value": 0, "offset": 100},
			"order_type": "ORDER",
			"items": [{
				"name": "",
				"amount": {"value": 0, "offset": 100},
				"quantity": 0,
				"sale_amount": {"value": 0, "offset": 100}
			}]
		},
		"payment_settings": [{
			"type": "pix_static_code",
			"pix_static_code": {
				"merchant_name": "Loja Teste",
				"key": "12345678901",
				"key_type": "CPF"
			}
		}],
		"share_payment_status": false
	}`, button.GetButtonParamsJSON())
}

func TestBuildPixKeyMessage_MessageParamsAndContext(t *testing.T) {
	info := &waE2E.ContextInfo{StanzaID: proto.String("quoted")}
	msg, err := BuildPixKeyMessage(PixKeyMessage{MerchantName: "m", Key: "k", KeyType: "EVP"}, info)
	require.NoError(t, err)

	var messageParams map[string]any
	flow := msg.GetInteractiveMessage().GetNativeFlowMessage()
	require.NoError(t, json.Unmarshal([]byte(flow.GetMessageParamsJSON()), &messageParams))
	assert.Equal(t, "api", messageParams["from"])
	assert.NotEmpty(t, messageParams["templateId"])

	assert.Same(t, info, msg.GetInteractiveMessage().GetContextInfo())
}
