package gows

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

// Copied from a real charge card (WhatsApp built it from the key, amount and reference id)
const validCode = "00020126330014br.gov.bcb.pix0111060402621845204000053039865802BR5912Nathan Arend6001*54042.5062140510R06OSTATIC63046217"

func chargeButton(t *testing.T, msg *waE2E.Message) *waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton {
	t.Helper()
	assert.Nil(t, msg.ViewOnceMessage)
	buttons := msg.GetInteractiveMessage().GetNativeFlowMessage().GetButtons()
	require.Len(t, buttons, 1)
	assert.Equal(t, "review_and_pay", buttons[0].GetName())
	return buttons[0]
}

func TestBuildPixCharge_KeyGolden(t *testing.T) {
	msg, err := BuildPixMessage(PixMessage{
		MerchantName: "Loja", Key: "06040262184", KeyType: "CPF", ReferenceID: "PED123", Amount: 250,
	}, nil)
	require.NoError(t, err)

	assert.JSONEq(t, `{
		"reference_id": "PED123",
		"type": "digital-goods",
		"payment_type": "br",
		"payment_settings": [{
			"type": "pix_static_code",
			"pix_static_code": {"merchant_name": "Loja", "key": "06040262184", "key_type": "CPF"}
		}],
		"currency": "BRL",
		"total_amount": {"value": 250, "offset": 100},
		"order": {
			"status": "pending",
			"tax": {"value": 0, "offset": 100},
			"items": [{"retailer_id": "1", "name": "Pagamento", "amount": {"value": 250, "offset": 100}, "quantity": 1}],
			"subtotal": {"value": 250, "offset": 100}
		}
	}`, chargeButton(t, msg).GetButtonParamsJSON())
	assert.Nil(t, msg.GetInteractiveMessage().GetBody())
}

func TestBuildPixCharge_CodeItemsDescription(t *testing.T) {
	info := &waE2E.ContextInfo{StanzaID: proto.String("quoted")}
	msg, err := BuildPixMessage(PixMessage{
		MerchantName: "Loja", Key: "06040262184", KeyType: "CPF", ReferenceID: "PED123",
		Code:        " " + validCode + " ",
		Items:       []PixItem{{Name: "Mensalidade", Amount: 100, Quantity: 2}, {Name: "Taxa", Amount: 50, Quantity: 1}},
		Description: " Pague até sexta ",
	}, info)
	require.NoError(t, err)

	assert.JSONEq(t, `{
		"reference_id": "PED123",
		"type": "digital-goods",
		"payment_type": "br",
		"payment_settings": [{
			"type": "pix_dynamic_code",
			"pix_dynamic_code": {"code": "`+validCode+`", "merchant_name": "Loja", "key": "06040262184", "key_type": "CPF"}
		}],
		"currency": "BRL",
		"total_amount": {"value": 250, "offset": 100},
		"order": {
			"status": "pending",
			"tax": {"value": 0, "offset": 100},
			"items": [
				{"retailer_id": "1", "name": "Mensalidade", "amount": {"value": 100, "offset": 100}, "quantity": 2},
				{"retailer_id": "2", "name": "Taxa", "amount": {"value": 50, "offset": 100}, "quantity": 1}
			],
			"subtotal": {"value": 250, "offset": 100}
		}
	}`, chargeButton(t, msg).GetButtonParamsJSON())
	assert.Equal(t, "Pague até sexta", msg.GetInteractiveMessage().GetBody().GetText())
	assert.Same(t, info, msg.GetInteractiveMessage().GetContextInfo())
}

func TestBuildPixCharge_Validation(t *testing.T) {
	base := PixMessage{MerchantName: "m", Key: "k", KeyType: "EVP"}
	with := func(f func(p *PixMessage)) PixMessage { p := base; f(&p); return p }
	cases := map[string]PixMessage{
		"negative amount":     with(func(p *PixMessage) { p.Amount = -1 }),
		"code without amount": with(func(p *PixMessage) { p.Code = validCode }),
		"description only":    with(func(p *PixMessage) { p.Description = "d" }),
		"bad code":            with(func(p *PixMessage) { p.Amount = 250; p.Code = "not a code" }),
		"bad crc":             with(func(p *PixMessage) { p.Amount = 250; p.Code = validCode[:len(validCode)-4] + "0000" }),
		"items mismatch":      with(func(p *PixMessage) { p.Amount = 300; p.Items = []PixItem{{Name: "a", Amount: 100, Quantity: 2}} }),
		"item without name":   with(func(p *PixMessage) { p.Items = []PixItem{{Name: " ", Amount: 100, Quantity: 1}} }),
		"item zero quantity":  with(func(p *PixMessage) { p.Items = []PixItem{{Name: "a", Amount: 100}} }),
	}
	for name, pix := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := BuildPixMessage(pix, nil)
			assert.ErrorIs(t, err, ErrInvalidPix)
		})
	}
}

func TestBuildPixCharge_AmountFromItems(t *testing.T) {
	msg, err := BuildPixMessage(PixMessage{
		MerchantName: "m", Key: "k", KeyType: "EVP",
		Items: []PixItem{{Name: "a", Amount: 125, Quantity: 2}},
	}, nil)
	require.NoError(t, err)
	assert.Contains(t, chargeButton(t, msg).GetButtonParamsJSON(), `"total_amount":{"value":250,"offset":100}`)
}

func TestPixBizNode_Charge(t *testing.T) {
	msg, err := BuildPixMessage(PixMessage{MerchantName: "m", Key: "k", KeyType: "EVP", Amount: 100}, nil)
	require.NoError(t, err)
	assert.True(t, IsPixMessage(msg))
	assert.Equal(t, "order_details", PixBizNode(msg).Attrs["native_flow_name"])
}

func TestValidPixCode(t *testing.T) {
	assert.True(t, validPixCode(validCode))
	assert.False(t, validPixCode(""))
	assert.False(t, validPixCode("000201"))
	assert.False(t, validPixCode(validCode+"0"))
}
