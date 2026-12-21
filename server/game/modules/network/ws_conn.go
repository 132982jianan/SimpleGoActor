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

/*
封装单条加密 WebSocket 长连接 握手阶段完成 RSA 密钥交换，业务阶段全帧使用 AES-128/ECB/PKCS5Padding + varint32 分帧； 写操作严格通过单写 goroutine 消费 sendCh，杜绝多协程并发写同一个 websocket.Conn。
*/
type WSConnection struct {
	sessionID    int64               //当前 WebSocket 连接分配的唯一会话 ID
	remoteAddr   string              //客户端对端网络地址字符串
	rawConn      *websocket.Conn     //底层 gorilla WebSocket 连接对象
	aesCodec     *crypto.AESECBCodec //当前 WebSocket 会话协商生效的 AES-128 加解密器
	readTimeout  time.Duration       //连接读取超时时间
	writeTimeout time.Duration       //连接写入超时时间

	sendCh    chan []byte   //单个 WebSocket 连接的有界异步写帧发送通道
	closeOnce sync.Once     //保证连接或服务关闭逻辑仅执行一次的并发原语
	closedCh  chan struct{} //Actor 主循环彻底退出后关闭的完成通知通道
}

/*
功能: NewWSConnection 创建 WebSocket 连接封装
*/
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

/*
功能: SessionID 返回连接对应的会话 ID
*/
func (wsConnection *WSConnection) SessionID() int64 {
	return wsConnection.sessionID
}

/*
功能: RemoteAddr 返回客户端地址
*/
func (wsConnection *WSConnection) RemoteAddr() string {
	return wsConnection.remoteAddr
}

/*
功能: PerformHandshake 执行首帧 RSA/AES 密钥交换握手 1. 接收客户端 X.509 RSA 公钥（varint32 长度分帧） 2. 生成随机 128-bit AES 密钥，用客户端 RSA 公钥加密并加 varint32 长度前缀回传
*/
func (wsConnection *WSConnection) PerformHandshake() error {
	_ = wsConnection.rawConn.SetReadDeadline(time.Now().Add(wsConnection.readTimeout))
	messageType, rawFrame, err := wsConnection.rawConn.ReadMessage()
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
	wsConnection.aesCodec = aesCodec

	replyFrame := netcodec.EncodeVarint32Frame(encryptedAESKey)
	_ = wsConnection.rawConn.SetWriteDeadline(time.Now().Add(wsConnection.writeTimeout))
	if err := wsConnection.rawConn.WriteMessage(websocket.BinaryMessage, replyFrame); err != nil {
		return fmt.Errorf("write handshake reply failed: %w", err)
	}
	return nil
}

/*
功能: StartWriteLoop 启动单写 goroutine 串行写回客户端帧
*/
func (wsConnection *WSConnection) StartWriteLoop() {
	go func() {
		defer wsConnection.Close()
		for {
			select {
			case <-wsConnection.closedCh:
				return
			case frameBytes := <-wsConnection.sendCh:
				_ = wsConnection.rawConn.SetWriteDeadline(time.Now().Add(wsConnection.writeTimeout))
				if err := wsConnection.rawConn.WriteMessage(websocket.BinaryMessage, frameBytes); err != nil {
					slog.Debug("ws write failed, closing connection",
						"sessionId", wsConnection.sessionID,
						"error", err,
					)
					return
				}
			}
		}
	}()
}

/*
功能: ReadLoop 持续读取并解密业务帧，解析为 ClientMsg 后回调 onClientMsg
*/
func (wsConnection *WSConnection) ReadLoop(onClientMsg func(clientMsg *clientpb.ClientMsg)) string {
	defer wsConnection.Close()
	for {
		_ = wsConnection.rawConn.SetReadDeadline(time.Now().Add(wsConnection.readTimeout))
		messageType, rawFrame, err := wsConnection.rawConn.ReadMessage()
		if err != nil {
			return err.Error()
		}
		if messageType != websocket.BinaryMessage {
			continue
		}

		encryptedPayloads, err := netcodec.DecodeVarint32Frame(rawFrame)
		if err != nil {
			slog.Warn("decode varint32 frame failed", "sessionId", wsConnection.sessionID, "error", err)
			return "invalid frame"
		}

		for _, encryptedPayload := range encryptedPayloads {
			plainBytes, err := wsConnection.aesCodec.Decrypt(encryptedPayload)
			if err != nil {
				slog.Warn("decrypt aes frame failed", "sessionId", wsConnection.sessionID, "error", err)
				return "decrypt error"
			}
			var clientMsg clientpb.ClientMsg
			if err := proto.Unmarshal(plainBytes, &clientMsg); err != nil {
				slog.Warn("unmarshal ClientMsg failed", "sessionId", wsConnection.sessionID, "error", err)
				return "invalid protobuf"
			}
			onClientMsg(&clientMsg)
		}
	}
}

/*
功能: SendClientMsg 序列化、AES 加密、varint32 分帧后异步入队写回客户端
*/
func (wsConnection *WSConnection) SendClientMsg(msgID int32, seq int32, body []byte) error {
	if wsConnection.aesCodec == nil {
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
	encryptedBytes := wsConnection.aesCodec.Encrypt(plainBytes)
	frameBytes := netcodec.EncodeVarint32Frame(encryptedBytes)

	select {
	case <-wsConnection.closedCh:
		return fmt.Errorf("connection closed")
	case wsConnection.sendCh <- frameBytes:
		return nil
	default:
		slog.Warn("ws send channel full, dropping connection", "sessionId", wsConnection.sessionID)
		wsConnection.Close()
		return fmt.Errorf("send channel overflow")
	}
}

/*
功能: Close 幂等关闭底层 WebSocket 连接并停止写循环
*/
func (wsConnection *WSConnection) Close() {
	wsConnection.closeOnce.Do(func() {
		close(wsConnection.closedCh)
		_ = wsConnection.rawConn.Close()
	})
}
