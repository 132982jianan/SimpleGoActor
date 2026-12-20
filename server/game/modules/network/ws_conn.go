package network

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/proto"

	"simplegoactor/server/common/crypto"
	"simplegoactor/server/common/netcodec"
	"simplegoactor/server/common/proto/clientpb"
)

const sendChannelCapacity = 256

// WSConnection 封装单条加密 WebSocket 长连接
// 握手阶段完成 RSA 密钥交换，业务阶段全帧使用 AES-128/ECB/PKCS5Padding + varint32 分帧；
// 写操作严格通过单写 goroutine 消费 sendCh，杜绝多协程并发写同一个 websocket.Conn。
type WSConnection struct {
	sessionID    int64
	remoteAddr   string
	rawConn      *websocket.Conn
	aesCodec     *crypto.AESECBCodec
	readTimeout  time.Duration
	writeTimeout time.Duration

	sendCh    chan []byte
	closeOnce sync.Once
	closedCh  chan struct{}
}

// NewWSConnection 创建 WebSocket 连接封装
func NewWSConnection(
	sessionID int64,
	rawConn *websocket.Conn,
	readTimeout time.Duration,
	writeTimeout time.Duration,
) *WSConnection {
	return &WSConnection{
		sessionID:    sessionID,
		remoteAddr:   rawConn.RemoteAddr().String(),
		rawConn:      rawConn,
		readTimeout:  readTimeout,
		writeTimeout: writeTimeout,
		sendCh:       make(chan []byte, sendChannelCapacity),
		closedCh:     make(chan struct{}),
	}
}

// SessionID 返回连接对应的会话 ID
func (wsConn *WSConnection) SessionID() int64 {
	return wsConn.sessionID
}

// RemoteAddr 返回客户端地址
func (wsConn *WSConnection) RemoteAddr() string {
	return wsConn.remoteAddr
}

// PerformHandshake 执行首帧 RSA/AES 密钥交换握手
// 1. 接收客户端 X.509 RSA 公钥（varint32 长度分帧）
// 2. 生成随机 128-bit AES 密钥，用客户端 RSA 公钥加密并加 varint32 长度前缀回传
func (wsConn *WSConnection) PerformHandshake() error {
	_ = wsConn.rawConn.SetReadDeadline(time.Now().Add(wsConn.readTimeout))
	messageType, rawFrame, err := wsConn.rawConn.ReadMessage()
	if err != nil {
		return fmt.Errorf("read handshake frame failed: %w", err)
	}
	if messageType != websocket.BinaryMessage {
		return fmt.Errorf("handshake expects binary frame, got type=%d", messageType)
	}

	payloads, err := netcodec.DecodeVarint32Frame(rawFrame)
	if err != nil || len(payloads) == 0 {
		return fmt.Errorf("decode handshake varint32 frame failed: %w", err)
	}

	aesKey, err := crypto.GenerateAES128Key()
	if err != nil {
		return err
	}
	encryptedAESKey, err := crypto.EncryptWithClientRSAPublicKey(payloads[0], aesKey)
	if err != nil {
		return err
	}

	aesCodec, err := crypto.NewAESECBCodec(aesKey)
	if err != nil {
		return err
	}
	wsConn.aesCodec = aesCodec

	replyFrame := netcodec.EncodeVarint32Frame(encryptedAESKey)
	_ = wsConn.rawConn.SetWriteDeadline(time.Now().Add(wsConn.writeTimeout))
	if err := wsConn.rawConn.WriteMessage(websocket.BinaryMessage, replyFrame); err != nil {
		return fmt.Errorf("write handshake reply failed: %w", err)
	}
	return nil
}

// StartWriteLoop 启动单写 goroutine 串行写回客户端帧
func (wsConn *WSConnection) StartWriteLoop() {
	go func() {
		defer wsConn.Close()
		for {
			select {
			case <-wsConn.closedCh:
				return
			case frameBytes := <-wsConn.sendCh:
				_ = wsConn.rawConn.SetWriteDeadline(time.Now().Add(wsConn.writeTimeout))
				if err := wsConn.rawConn.WriteMessage(websocket.BinaryMessage, frameBytes); err != nil {
					slog.Debug("ws write failed, closing connection",
						"sessionId", wsConn.sessionID,
						"error", err,
					)
					return
				}
			}
		}
	}()
}

// ReadLoop 持续读取并解密业务帧，解析为 ClientMsg 后回调 onClientMsg
func (wsConn *WSConnection) ReadLoop(onClientMsg func(clientMsg *clientpb.ClientMsg)) string {
	defer wsConn.Close()
	for {
		_ = wsConn.rawConn.SetReadDeadline(time.Now().Add(wsConn.readTimeout))
		messageType, rawFrame, err := wsConn.rawConn.ReadMessage()
		if err != nil {
			return err.Error()
		}
		if messageType != websocket.BinaryMessage {
			continue
		}

		encryptedPayloads, err := netcodec.DecodeVarint32Frame(rawFrame)
		if err != nil {
			slog.Warn("decode varint32 frame failed", "sessionId", wsConn.sessionID, "error", err)
			return "invalid frame"
		}

		for _, encryptedPayload := range encryptedPayloads {
			plainBytes, err := wsConn.aesCodec.Decrypt(encryptedPayload)
			if err != nil {
				slog.Warn("decrypt aes frame failed", "sessionId", wsConn.sessionID, "error", err)
				return "decrypt error"
			}
			var clientMsg clientpb.ClientMsg
			if err := proto.Unmarshal(plainBytes, &clientMsg); err != nil {
				slog.Warn("unmarshal ClientMsg failed", "sessionId", wsConn.sessionID, "error", err)
				return "invalid protobuf"
			}
			onClientMsg(&clientMsg)
		}
	}
}

// SendClientMsg 序列化、AES 加密、varint32 分帧后异步入队写回客户端
func (wsConn *WSConnection) SendClientMsg(msgID int32, seq int32, body []byte) error {
	if wsConn.aesCodec == nil {
		return fmt.Errorf("aes codec not ready")
	}
	plainBytes, err := proto.Marshal(&clientpb.ClientMsg{
		MsgId: msgID,
		Seq:   seq,
		Body:  body,
	})
	if err != nil {
		return err
	}
	encryptedBytes := wsConn.aesCodec.Encrypt(plainBytes)
	frameBytes := netcodec.EncodeVarint32Frame(encryptedBytes)

	select {
	case <-wsConn.closedCh:
		return fmt.Errorf("connection closed")
	case wsConn.sendCh <- frameBytes:
		return nil
	default:
		slog.Warn("ws send channel full, dropping connection", "sessionId", wsConn.sessionID)
		wsConn.Close()
		return fmt.Errorf("send channel overflow")
	}
}

// Close 幂等关闭底层 WebSocket 连接并停止写循环
func (wsConn *WSConnection) Close() {
	wsConn.closeOnce.Do(func() {
		close(wsConn.closedCh)
		_ = wsConn.rawConn.Close()
	})
}
