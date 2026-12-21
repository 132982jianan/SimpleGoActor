package netcodec

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	// MaxFramePayloadBytes 单帧最大负载大小（4MB），防止畸形包内存膨胀
	MaxFramePayloadBytes = 4 * 1024 * 1024
)

var (
	// ErrInvalidVarintFrame 非法 varint32 分帧头
	ErrInvalidVarintFrame = errors.New("invalid varint32 frame header")
	// ErrFrameLengthMismatch 帧声明长度与实际字节长度不一致
	ErrFrameLengthMismatch = errors.New("frame payload length mismatch")
	// ErrFrameTooLarge 帧负载超过最大允许大小
	ErrFrameTooLarge = errors.New("frame payload exceeds max limit")
)

/*
功能: EncodeVarint32Frame 在负载前附加 Protobuf 兼容的无符号 varint32 长度前缀
*/
func EncodeVarint32Frame(payload []byte) []byte {
	var lenBuf [binary.MaxVarintLen32]byte
	headerSize := binary.PutUvarint(lenBuf[:], uint64(len(payload)))
	frame := make([]byte, headerSize+len(payload))
	copy(frame[:headerSize], lenBuf[:headerSize])
	copy(frame[headerSize:], payload)
	return frame
}

/*
功能: DecodeVarint32Frame 从完整的单个 Binary WebSocket Frame 中解析出一条或多条 varint32 分帧负载
*/
func DecodeVarint32Frame(frame []byte) ([][]byte, error) {
	if len(frame) == 0 {
		return nil, ErrInvalidVarintFrame
	}

	var payloads [][]byte
	offset := 0
	for offset < len(frame) {
		rawLen, bytesRead := binary.Uvarint(frame[offset:])
		if bytesRead <= 0 || bytesRead > binary.MaxVarintLen32 {
			return nil, ErrInvalidVarintFrame
		}
		if rawLen > MaxFramePayloadBytes {
			return nil, fmt.Errorf("%w: %d", ErrFrameTooLarge, rawLen)
		}
		offset += bytesRead
		endOffset := offset + int(rawLen)
		if endOffset > len(frame) {
			return nil, ErrFrameLengthMismatch
		}
		payload := make([]byte, int(rawLen))
		copy(payload, frame[offset:endOffset])
		payloads = append(payloads, payload)
		offset = endOffset
	}
	return payloads, nil
}
