package gows

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

const (
	pixPaymentTypeCode = "pix_dynamic_code"
	pixDefaultItemName = "Pagamento"
	pixAmountOffset    = 100
	pixCodeMaxLength   = 512
)

// PixChargeMessage is an amount to pay with a "Copy PIX code" button
type PixChargeMessage struct {
	MerchantName string
	Key          string
	KeyType      string
	ReferenceID  string

	Amount      int64 // cents, defaults to the items total
	Code        string
	Description string
	Items       []PixChargeItem
}

// PixChargeItem is a line of a PIX charge
type PixChargeItem struct {
	Name     string
	Amount   int64 // unit amount in cents
	Quantity int64
}

type pixChargeAmount struct {
	Value  int64 `json:"value"`
	Offset int   `json:"offset"`
}

func chargeAmount(cents int64) pixChargeAmount {
	return pixChargeAmount{Value: cents, Offset: pixAmountOffset}
}

type pixChargeOrderItem struct {
	RetailerID string          `json:"retailer_id"`
	Name       string          `json:"name"`
	Amount     pixChargeAmount `json:"amount"`
	Quantity   int64           `json:"quantity"`
}

type pixChargeOrder struct {
	Status   string               `json:"status"`
	Tax      pixChargeAmount      `json:"tax"`
	Items    []pixChargeOrderItem `json:"items"`
	Subtotal pixChargeAmount      `json:"subtotal"`
}

type pixDynamicCode struct {
	Code         string `json:"code"`
	MerchantName string `json:"merchant_name"`
	Key          string `json:"key"`
	KeyType      string `json:"key_type"`
}

type pixChargeSetting struct {
	Type           string          `json:"type"`
	PixStaticCode  *pixStaticCode  `json:"pix_static_code,omitempty"`
	PixDynamicCode *pixDynamicCode `json:"pix_dynamic_code,omitempty"`
}

type pixChargeParams struct {
	ReferenceID     string             `json:"reference_id"`
	Type            string             `json:"type"`
	PaymentType     string             `json:"payment_type"`
	PaymentSettings []pixChargeSetting `json:"payment_settings"`
	Currency        string             `json:"currency"`
	TotalAmount     pixChargeAmount    `json:"total_amount"`
	// Without the order WhatsApp Web shows the card with no button
	Order pixChargeOrder `json:"order"`
}

// validPixCode checks the BR Code ("copia e cola") layout start and its CRC16 (tag 63)
func validPixCode(code string) bool {
	if len(code) > pixCodeMaxLength || !strings.HasPrefix(code, "000201") || len(code) < 10 {
		return false
	}
	payload, crc := code[:len(code)-4], code[len(code)-4:]
	if !strings.HasSuffix(payload, "6304") {
		return false
	}
	want, err := strconv.ParseUint(crc, 16, 16)
	return err == nil && uint64(crc16CCITT(payload)) == want
}

func crc16CCITT(s string) uint16 {
	crc := uint16(0xFFFF)
	for i := 0; i < len(s); i++ {
		crc ^= uint16(s[i]) << 8
		for b := 0; b < 8; b++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

func pixChargeItems(charge PixChargeMessage) ([]pixChargeOrderItem, int64, error) {
	if len(charge.Items) == 0 {
		return []pixChargeOrderItem{{
			RetailerID: "1",
			Name:       pixDefaultItemName,
			Amount:     chargeAmount(charge.Amount),
			Quantity:   1,
		}}, charge.Amount, nil
	}
	items := make([]pixChargeOrderItem, 0, len(charge.Items))
	var total int64
	for i, item := range charge.Items {
		name := strings.TrimSpace(item.Name)
		if name == "" {
			return nil, 0, fmt.Errorf("%w: items[%d].name is required", ErrInvalidPix, i)
		}
		if item.Amount <= 0 || item.Quantity <= 0 {
			return nil, 0, fmt.Errorf("%w: items[%d] needs a positive amount and quantity", ErrInvalidPix, i)
		}
		total += item.Amount * item.Quantity
		items = append(items, pixChargeOrderItem{
			RetailerID: strconv.Itoa(i + 1),
			Name:       name,
			Amount:     chargeAmount(item.Amount),
			Quantity:   item.Quantity,
		})
	}
	return items, total, nil
}

// BuildPixChargeMessage builds the "review and pay" card: an amount to pay with a "Copy PIX code" button.
// With a code it is sent as given (pix_dynamic_code), without one WhatsApp builds it from the key,
// the amount and the reference id (the txid).
func BuildPixChargeMessage(charge PixChargeMessage, contextInfo *waE2E.ContextInfo) (*waE2E.Message, error) {
	static, referenceID, err := normalizePixKey(charge.MerchantName, charge.Key, charge.KeyType, charge.ReferenceID)
	if err != nil {
		return nil, err
	}
	items, itemsTotal, err := pixChargeItems(charge)
	if err != nil {
		return nil, err
	}
	amount := charge.Amount
	if amount == 0 {
		amount = itemsTotal
	}
	if amount == 0 {
		return nil, fmt.Errorf("%w: amount (or items) is required for a charge", ErrInvalidPix)
	}
	if amount < 0 {
		return nil, fmt.Errorf("%w: amount must be positive", ErrInvalidPix)
	}
	if amount != itemsTotal {
		return nil, fmt.Errorf("%w: items add up to %d, amount is %d", ErrInvalidPix, itemsTotal, amount)
	}

	setting := pixChargeSetting{Type: pixPaymentTypeStatic, PixStaticCode: &static}
	if code := strings.TrimSpace(charge.Code); code != "" {
		if !validPixCode(code) {
			return nil, fmt.Errorf("%w: code is not a valid PIX copy and paste code", ErrInvalidPix)
		}
		setting = pixChargeSetting{
			Type: pixPaymentTypeCode,
			PixDynamicCode: &pixDynamicCode{
				Code:         code,
				MerchantName: static.MerchantName,
				Key:          static.Key,
				KeyType:      static.KeyType,
			},
		}
	}

	params := pixChargeParams{
		ReferenceID:     referenceID,
		Type:            "digital-goods",
		PaymentType:     "br",
		PaymentSettings: []pixChargeSetting{setting},
		Currency:        pixCurrency,
		TotalAmount:     chargeAmount(amount),
		Order: pixChargeOrder{
			Status:   "pending",
			Tax:      chargeAmount(0),
			Items:    items,
			Subtotal: chargeAmount(amount),
		},
	}
	buttonParams, err := json.Marshal(params)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal pix charge params: %w", err)
	}
	messageParams, err := json.Marshal(pixMessageParams{From: "api", TemplateID: uuid.NewString()})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal pix message params: %w", err)
	}

	interactive := &waE2E.InteractiveMessage{
		InteractiveMessage: &waE2E.InteractiveMessage_NativeFlowMessage_{
			NativeFlowMessage: &waE2E.InteractiveMessage_NativeFlowMessage{
				Buttons: []*waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton{{
					Name:             proto.String(pixChargeButtonName),
					ButtonParamsJSON: proto.String(string(buttonParams)),
				}},
				MessageParamsJSON: proto.String(string(messageParams)),
			},
		},
		ContextInfo: contextInfo,
	}
	if description := strings.TrimSpace(charge.Description); description != "" {
		interactive.Body = &waE2E.InteractiveMessage_Body{Text: proto.String(description)}
	}
	return &waE2E.Message{InteractiveMessage: interactive}, nil
}
