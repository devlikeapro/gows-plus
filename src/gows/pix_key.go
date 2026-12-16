package gows

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

// PixKeyMessage is a static PIX key the recipient can copy from a native button
type PixKeyMessage struct {
	MerchantName string
	Key          string
	KeyType      string
	ReferenceID  string
}

type pixAmount struct {
	Value  int `json:"value"`
	Offset int `json:"offset"`
}

type pixOrderItem struct {
	Name       string    `json:"name"`
	Amount     pixAmount `json:"amount"`
	Quantity   int       `json:"quantity"`
	SaleAmount pixAmount `json:"sale_amount"`
}

type pixOrder struct {
	Status    string         `json:"status"`
	Subtotal  pixAmount      `json:"subtotal"`
	OrderType string         `json:"order_type"`
	Items     []pixOrderItem `json:"items"`
}

type pixPaymentSetting struct {
	Type          string         `json:"type"`
	PixStaticCode *pixStaticCode `json:"pix_static_code"`
}

type pixButtonParams struct {
	Currency           string              `json:"currency"`
	TotalAmount        pixAmount           `json:"total_amount"`
	ReferenceID        string              `json:"reference_id"`
	Type               string              `json:"type"`
	Order              pixOrder            `json:"order"`
	PaymentSettings    []pixPaymentSetting `json:"payment_settings"`
	SharePaymentStatus bool                `json:"share_payment_status"`
}

// BuildPixKeyMessage builds a native flow "payment_info" message with a static PIX key
func BuildPixKeyMessage(pix PixKeyMessage, contextInfo *waE2E.ContextInfo) (*waE2E.Message, error) {
	static, referenceID, err := normalizePixKey(pix.MerchantName, pix.Key, pix.KeyType, pix.ReferenceID)
	if err != nil {
		return nil, err
	}

	zero := pixAmount{Value: 0, Offset: 100}
	params := pixButtonParams{
		Currency:    pixCurrency,
		TotalAmount: zero,
		ReferenceID: referenceID,
		Type:        "physical-goods",
		Order: pixOrder{
			Status:    "pending",
			Subtotal:  zero,
			OrderType: "ORDER",
			Items: []pixOrderItem{{
				Name:       "",
				Amount:     zero,
				Quantity:   0,
				SaleAmount: zero,
			}},
		},
		PaymentSettings: []pixPaymentSetting{{
			Type:          pixPaymentTypeStatic,
			PixStaticCode: &static,
		}},
		SharePaymentStatus: false,
	}
	buttonParams, err := json.Marshal(params)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal pix button params: %w", err)
	}
	messageParams, err := json.Marshal(pixMessageParams{From: "api", TemplateID: uuid.NewString()})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal pix message params: %w", err)
	}

	interactive := &waE2E.InteractiveMessage{
		InteractiveMessage: &waE2E.InteractiveMessage_NativeFlowMessage_{
			NativeFlowMessage: &waE2E.InteractiveMessage_NativeFlowMessage{
				Buttons: []*waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton{{
					Name:             proto.String(pixKeyButtonName),
					ButtonParamsJSON: proto.String(string(buttonParams)),
				}},
				MessageParamsJSON: proto.String(string(messageParams)),
			},
		},
		ContextInfo: contextInfo,
	}
	// No view-once wrapper - clients drop wrapped payment_info messages
	return &waE2E.Message{InteractiveMessage: interactive}, nil
}
