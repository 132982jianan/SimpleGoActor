package netcodec

import (
	"bytes"
	"testing"
)

func TestEncodeAndDecodeVarint32Frame(t *testing.T) {
	payload := []byte("hello simple go actor gomoku")
	encoded := EncodeVarint32Frame(payload)

	decodedList, err := DecodeVarint32Frame(encoded)
	if err != nil {
		t.Fatalf("DecodeVarint32Frame failed: %v", err)
	}
	if len(decodedList) != 1 || !bytes.Equal(decodedList[0], payload) {
		t.Fatalf("decoded payload mismatch: got %q want %q", decodedList, payload)
	}

	// 测试粘包（多条帧拼接在同一个 Binary Frame 中）
	second := []byte("second packet")
	combined := append(EncodeVarint32Frame(payload), EncodeVarint32Frame(second)...)
	decodedMulti, err := DecodeVarint32Frame(combined)
	if err != nil {
		t.Fatalf("DecodeVarint32Frame multi failed: %v", err)
	}
	if len(decodedMulti) != 2 || !bytes.Equal(decodedMulti[0], payload) || !bytes.Equal(decodedMulti[1], second) {
		t.Fatalf("multi decode mismatch")
	}
}
