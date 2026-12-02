package gows

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"go.mau.fi/util/random"
	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

const (
	pixButtonName         = "payment_info"
	pixPaymentTypeStatic  = "pix_static_code"
	pixCurrency           = "BRL"
	pixReferenceIDLength  = 11
	pixReferenceIDCharset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

var pixKeyTypes = [...]string{"CPF", "CNPJ", "PHONE", "EMAIL", "EVP"}

// The reference id ends up as the BR Code txid, which only takes letters and digits
var pixReferenceIDPattern = regexp.MustCompile(`^[A-Za-z0-9]{1,25}$`)

var ErrInvalidPix = errors.New("invalid pix message")

// PixMessage is a static PIX key the recipient can copy from a native button
type PixMessage struct {
	MerchantName string
	Key          string
	KeyType      string
	ReferenceID  string

	// Charge (optional): Amount > 0 sends a "review and pay" card instead
	Amount      int64 // cents
	Code        string
	Items       []PixItem
	Description string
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

type pixStaticCode struct {
	MerchantName string `json:"merchant_name"`
	Key          string `json:"key"`
	KeyType      string `json:"key_type"`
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

type pixMessageParams struct {
	From       string `json:"from"`
	TemplateID string `json:"templateId"`
}

// normalizePixPhone adds the +55 country code to national phone keys (DDD + number),
// so the card shows a formatted number
func normalizePixPhone(key string) string {
	if strings.HasPrefix(key, "+") {
		return key
	}
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, key)
	switch {
	case len(digits) == 10 || len(digits) == 11:
		return "+55" + digits
	case (len(digits) == 12 || len(digits) == 13) && strings.HasPrefix(digits, "55"):
		return "+" + digits
	}
	return key
}

func normalizePixKeyType(keyType string) (string, bool) {
	normalized := strings.ToUpper(strings.TrimSpace(keyType))
	for _, t := range pixKeyTypes {
		if t == normalized {
			return normalized, true
		}
	}
	return "", false
}

// BuildPixMessage builds a native flow "payment_info" message with a static PIX key
func BuildPixMessage(pix PixMessage, contextInfo *waE2E.ContextInfo) (*waE2E.Message, error) {
	merchantName := strings.TrimSpace(pix.MerchantName)
	if merchantName == "" {
		return nil, fmt.Errorf("%w: merchantName is required", ErrInvalidPix)
	}
	key := strings.TrimSpace(pix.Key)
	if key == "" {
		return nil, fmt.Errorf("%w: key is required", ErrInvalidPix)
	}
	keyType, ok := normalizePixKeyType(pix.KeyType)
	if !ok {
		return nil, fmt.Errorf("%w: keyType must be one of %s, got '%s'", ErrInvalidPix, strings.Join(pixKeyTypes[:], ", "), pix.KeyType)
	}
	if keyType == "PHONE" {
		key = normalizePixPhone(key)
	}
	referenceID := strings.TrimSpace(pix.ReferenceID)
	if referenceID == "" {
		referenceID = random.StringCharset(pixReferenceIDLength, pixReferenceIDCharset)
	} else if !pixReferenceIDPattern.MatchString(referenceID) {
		return nil, fmt.Errorf("%w: referenceId must be 1-25 letters and digits, got '%s'", ErrInvalidPix, referenceID)
	}

	if pix.isCharge() {
		static := pixStaticCode{MerchantName: merchantName, Key: key, KeyType: keyType}
		return buildPixCharge(pix, static, referenceID, contextInfo)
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
			Type: pixPaymentTypeStatic,
			PixStaticCode: &pixStaticCode{
				MerchantName: merchantName,
				Key:          key,
				KeyType:      keyType,
			},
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
					Name:             proto.String(pixButtonName),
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

func pixButtonOf(msg *waE2E.Message) string {
	buttons := msg.GetInteractiveMessage().GetNativeFlowMessage().GetButtons()
	if len(buttons) == 0 {
		return ""
	}
	return buttons[0].GetName()
}

// IsPixMessage reports whether msg is a PIX key ("payment_info") or charge ("review_and_pay") message
func IsPixMessage(msg *waE2E.Message) bool {
	name := pixButtonOf(msg)
	return name == pixButtonName || name == pixChargeButtonName
}

// PixBizNode is the stanza node required for clients to render a PIX message
func PixBizNode(msg *waE2E.Message) waBinary.Node {
	flow := pixButtonName
	if pixButtonOf(msg) == pixChargeButtonName {
		// "review_and_pay" is refused by the server (479), the charge card renders as an order
		flow = pixChargeBizName
	}
	return waBinary.Node{
		Tag:   "biz",
		Attrs: waBinary.Attrs{"native_flow_name": flow},
	}
}
