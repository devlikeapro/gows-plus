package gows

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"go.mau.fi/util/random"
	waBinary "go.mau.fi/whatsmeow/binary"
	"go.mau.fi/whatsmeow/proto/waE2E"
)

const (
	pixKeyButtonName = "payment_info"
	pixKeyBizName    = "payment_info"

	// The charge card is the Cloud API "order_details" message
	pixChargeButtonName = "review_and_pay"
	pixChargeBizName    = "order_details"

	pixPaymentTypeStatic  = "pix_static_code"
	pixCurrency           = "BRL"
	pixReferenceIDLength  = 11
	pixReferenceIDCharset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

var pixKeyTypes = [...]string{"CPF", "CNPJ", "PHONE", "EMAIL", "EVP"}

// The reference id ends up as the BR Code txid, which only takes letters and digits
var pixReferenceIDPattern = regexp.MustCompile(`^[A-Za-z0-9]{1,25}$`)

var ErrInvalidPix = errors.New("invalid pix message")

type pixStaticCode struct {
	MerchantName string `json:"merchant_name"`
	Key          string `json:"key"`
	KeyType      string `json:"key_type"`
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

// normalizePixKey validates the key fields both cards share and generates the reference id if empty
func normalizePixKey(merchantName, key, keyType, referenceID string) (pixStaticCode, string, error) {
	merchantName = strings.TrimSpace(merchantName)
	if merchantName == "" {
		return pixStaticCode{}, "", fmt.Errorf("%w: merchantName is required", ErrInvalidPix)
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return pixStaticCode{}, "", fmt.Errorf("%w: key is required", ErrInvalidPix)
	}
	normalizedType, ok := normalizePixKeyType(keyType)
	if !ok {
		return pixStaticCode{}, "", fmt.Errorf("%w: keyType must be one of %s, got '%s'", ErrInvalidPix, strings.Join(pixKeyTypes[:], ", "), keyType)
	}
	if normalizedType == "PHONE" {
		key = normalizePixPhone(key)
	}
	referenceID = strings.TrimSpace(referenceID)
	if referenceID == "" {
		referenceID = random.StringCharset(pixReferenceIDLength, pixReferenceIDCharset)
	} else if !pixReferenceIDPattern.MatchString(referenceID) {
		return pixStaticCode{}, "", fmt.Errorf("%w: referenceId must be 1-25 letters and digits, got '%s'", ErrInvalidPix, referenceID)
	}
	static := pixStaticCode{MerchantName: merchantName, Key: key, KeyType: normalizedType}
	return static, referenceID, nil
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
	return name == pixKeyButtonName || name == pixChargeButtonName
}

// PixBizNode is the stanza node required for clients to render a PIX message
func PixBizNode(msg *waE2E.Message) waBinary.Node {
	flow := pixKeyBizName
	if pixButtonOf(msg) == pixChargeButtonName {
		// "review_and_pay" is refused by the server (479), the charge card renders as an order
		flow = pixChargeBizName
	}
	return waBinary.Node{
		Tag:   "biz",
		Attrs: waBinary.Attrs{"native_flow_name": flow},
	}
}
