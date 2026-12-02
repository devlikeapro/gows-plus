package gows

import (
	"encoding/json"
	"regexp"
	"strings"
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

func TestBuildPixMessage_ButtonParamsGolden(t *testing.T) {
	msg, err := BuildPixMessage(PixMessage{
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

func TestBuildPixMessage_MessageParamsAndContext(t *testing.T) {
	info := &waE2E.ContextInfo{StanzaID: proto.String("quoted")}
	msg, err := BuildPixMessage(PixMessage{MerchantName: "m", Key: "k", KeyType: "EVP"}, info)
	require.NoError(t, err)

	var messageParams map[string]any
	flow := msg.GetInteractiveMessage().GetNativeFlowMessage()
	require.NoError(t, json.Unmarshal([]byte(flow.GetMessageParamsJSON()), &messageParams))
	assert.Equal(t, "api", messageParams["from"])
	assert.NotEmpty(t, messageParams["templateId"])

	assert.Same(t, info, msg.GetInteractiveMessage().GetContextInfo())
}

func TestBuildPixMessage_GeneratesReferenceID(t *testing.T) {
	msg, err := BuildPixMessage(PixMessage{MerchantName: "m", Key: "k", KeyType: "EVP", ReferenceID: "  "}, nil)
	require.NoError(t, err)

	var params pixButtonParams
	require.NoError(t, json.Unmarshal([]byte(pixButton(t, msg).GetButtonParamsJSON()), &params))
	assert.Regexp(t, regexp.MustCompile(`^[A-Z0-9]{11}$`), params.ReferenceID)
}

func TestBuildPixMessage_Validation(t *testing.T) {
	cases := map[string]PixMessage{
		"no merchant":      {Key: "k", KeyType: "EVP"},
		"blank merchant":   {MerchantName: "   ", Key: "k", KeyType: "EVP"},
		"no key":           {MerchantName: "m", KeyType: "EVP"},
		"blank key":        {MerchantName: "m", Key: " \t ", KeyType: "EVP"},
		"bad type":         {MerchantName: "m", Key: "k", KeyType: "IBAN"},
		"no type":          {MerchantName: "m", Key: "k"},
		"ref with symbols": {MerchantName: "m", Key: "k", KeyType: "EVP", ReferenceID: "pedido-123/x"},
		"ref too long":     {MerchantName: "m", Key: "k", KeyType: "EVP", ReferenceID: strings.Repeat("A", 26)},
	}
	for name, pix := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := BuildPixMessage(pix, nil)
			assert.ErrorIs(t, err, ErrInvalidPix)
		})
	}
}

func TestIsPixMessage(t *testing.T) {
	built, err := BuildPixMessage(PixMessage{MerchantName: "m", Key: "k", KeyType: "EVP"}, nil)
	require.NoError(t, err)
	assert.True(t, IsPixMessage(built))
	assert.False(t, IsPixMessage(&waE2E.Message{Conversation: proto.String("hi")}))
	assert.False(t, IsPixMessage(nil))
}

func TestPixBizNode(t *testing.T) {
	built, err := BuildPixMessage(PixMessage{MerchantName: "m", Key: "k", KeyType: "EVP"}, nil)
	require.NoError(t, err)
	node := PixBizNode(built)
	assert.Equal(t, "biz", node.Tag)
	assert.Equal(t, "payment_info", node.Attrs["native_flow_name"])
	assert.Nil(t, node.Content)
}

func TestBuildPixMessage_PhoneKey(t *testing.T) {
	cases := map[string]string{
		"11999990000":     "+5511999990000",
		"(11) 99999-0000": "+5511999990000",
		"1133330000":      "+551133330000",
		"5511999990000":   "+5511999990000",
		"+5511999990000":  "+5511999990000",
		"+14155550000":    "+14155550000",
		"999990000":       "999990000",
	}
	for in, want := range cases {
		t.Run(in, func(t *testing.T) {
			msg, err := BuildPixMessage(PixMessage{MerchantName: "m", Key: in, KeyType: "phone", ReferenceID: "R"}, nil)
			require.NoError(t, err)
			var params pixButtonParams
			require.NoError(t, json.Unmarshal([]byte(pixButton(t, msg).GetButtonParamsJSON()), &params))
			assert.Equal(t, want, params.PaymentSettings[0].PixStaticCode.Key)
		})
	}
}

func TestBuildPixMessage_OtherKeysUntouched(t *testing.T) {
	msg, err := BuildPixMessage(PixMessage{MerchantName: "m", Key: "11999990000", KeyType: "CPF", ReferenceID: "R"}, nil)
	require.NoError(t, err)
	var params pixButtonParams
	require.NoError(t, json.Unmarshal([]byte(pixButton(t, msg).GetButtonParamsJSON()), &params))
	assert.Equal(t, "11999990000", params.PaymentSettings[0].PixStaticCode.Key)
}
