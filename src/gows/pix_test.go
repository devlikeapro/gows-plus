package gows

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"
)

func TestNormalizePixKey(t *testing.T) {
	static, referenceID, err := normalizePixKey(" Loja Teste ", " 12345678909 ", " cpf ", "REF123")
	require.NoError(t, err)
	assert.Equal(t, pixStaticCode{MerchantName: "Loja Teste", Key: "12345678909", KeyType: "CPF"}, static)
	assert.Equal(t, "REF123", referenceID)
}

func TestNormalizePixKey_GeneratesReferenceID(t *testing.T) {
	_, referenceID, err := normalizePixKey("m", "k", "EVP", "  ")
	require.NoError(t, err)
	assert.Regexp(t, regexp.MustCompile(`^[A-Z0-9]{11}$`), referenceID)
}

func TestNormalizePixKey_Validation(t *testing.T) {
	cases := map[string][4]string{
		"no merchant":      {"", "k", "EVP", ""},
		"blank merchant":   {"   ", "k", "EVP", ""},
		"no key":           {"m", "", "EVP", ""},
		"blank key":        {"m", " \t ", "EVP", ""},
		"bad type":         {"m", "k", "IBAN", ""},
		"no type":          {"m", "k", "", ""},
		"ref with symbols": {"m", "k", "EVP", "pedido-123/x"},
		"ref too long":     {"m", "k", "EVP", strings.Repeat("A", 26)},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, _, err := normalizePixKey(c[0], c[1], c[2], c[3])
			assert.ErrorIs(t, err, ErrInvalidPix)
		})
	}
}

func TestNormalizePixKey_PhoneKey(t *testing.T) {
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
			static, _, err := normalizePixKey("m", in, "phone", "R")
			require.NoError(t, err)
			assert.Equal(t, want, static.Key)
		})
	}
}

func TestNormalizePixKey_OtherKeysUntouched(t *testing.T) {
	static, _, err := normalizePixKey("m", "11999990000", "CPF", "R")
	require.NoError(t, err)
	assert.Equal(t, "11999990000", static.Key)
}

func TestIsPixMessage(t *testing.T) {
	built, err := BuildPixKeyMessage(PixKeyMessage{MerchantName: "m", Key: "k", KeyType: "EVP"}, nil)
	require.NoError(t, err)
	assert.True(t, IsPixMessage(built))
	assert.False(t, IsPixMessage(&waE2E.Message{Conversation: proto.String("hi")}))
	assert.False(t, IsPixMessage(nil))
}

func TestPixBizNode(t *testing.T) {
	built, err := BuildPixKeyMessage(PixKeyMessage{MerchantName: "m", Key: "k", KeyType: "EVP"}, nil)
	require.NoError(t, err)
	node := PixBizNode(built)
	assert.Equal(t, "biz", node.Tag)
	assert.Equal(t, "payment_info", node.Attrs["native_flow_name"])
	assert.Nil(t, node.Content)
}
