import { simplegoactor } from '../proto/clientProto';
import { CryptClientCodec } from './cryptClientCodec';

const ClientMsg = simplegoactor.client.ClientMsg;
const MsgId = simplegoactor.client.MsgId;
const HeartReq = simplegoactor.client.HeartReq;
const HeartResp = simplegoactor.client.HeartResp;

interface PendingRequest {
  resolve: (body: Uint8Array) => void;
  reject: (err: Error) => void;
  timer: number;
}

export type PushListener = (msgId: number, body: Uint8Array) => void;
export type DisconnectListener = (reason: string) => void;
export type ServerTimeListener = (serverTimeMs: number) => void;

/**
 * 封装加密 WebSocket 连接、RSA/AES 首帧握手、按 Resp MsgId 匹配响应、推送分发、直连/切服重连与 10 秒心跳保活
 */
export class GameSocket {
  private ws: WebSocket | null = null;
  private codec = new CryptClientCodec();
  private pendingByRespMsgId = new Map<number, PendingRequest[]>();
  private pushListeners = new Set<PushListener>();
  private disconnectListeners = new Set<DisconnectListener>();
  private serverTimeListeners = new Set<ServerTimeListener>();
  private heartbeatTimer: number | null = null;
  private connectedUrl = '';
  private seqCounter = 1;

  public onPush(listener: PushListener): () => void {
    this.pushListeners.add(listener);
    return () => this.pushListeners.delete(listener);
  }

  public onDisconnect(listener: DisconnectListener): () => void {
    this.disconnectListeners.add(listener);
    return () => this.disconnectListeners.delete(listener);
  }

  public onServerTime(listener: ServerTimeListener): () => void {
    this.serverTimeListeners.add(listener);
    return () => this.serverTimeListeners.delete(listener);
  }

  public isConnected(): boolean {
    return this.ws !== null && this.ws.readyState === WebSocket.OPEN && this.codec.isReady();
  }

  public getConnectedUrl(): string {
    return this.connectedUrl;
  }

  public connect(host: string, port: number): Promise<void> {
    const protocol = window.location.protocol === 'https:' ? 'wss' : 'ws';
    return this.connectUrl(`${protocol}://${host}:${port}/ws`);
  }

  /**
   * 按完整 WS URL 连接（支持 Portal 直连及 SlgServerRedirectPush 同构切服无缝重连）
   */
  public connectUrl(url: string): Promise<void> {
    this.disconnect('reconnect');

    this.connectedUrl = url;
    this.codec = new CryptClientCodec();

    return new Promise<void>((resolve, reject) => {
      let handshakeSettled = false;
      const ws = new WebSocket(url);
      ws.binaryType = 'arraybuffer';
      this.ws = ws;

      const handshakeTimeout = window.setTimeout(() => {
        if (!handshakeSettled) {
          handshakeSettled = true;
          ws.close();
          reject(new Error(`连接游戏服 ${url} 加密握手超时`));
        }
      }, 10_000);

      ws.onopen = () => {
        try {
          const handshakeFrame = this.codec.createHandshakeFrame();
          ws.send(handshakeFrame);
        } catch (err) {
          window.clearTimeout(handshakeTimeout);
          handshakeSettled = true;
          ws.close();
          reject(err instanceof Error ? err : new Error(String(err)));
        }
      };

      ws.onmessage = (event: MessageEvent) => {
        const rawBytes = new Uint8Array(event.data as ArrayBuffer);
        if (!this.codec.isReady()) {
          try {
            this.codec.completeHandshake(rawBytes);
            window.clearTimeout(handshakeTimeout);
            handshakeSettled = true;
            this.startHeartbeat();
            resolve();
          } catch (err) {
            window.clearTimeout(handshakeTimeout);
            handshakeSettled = true;
            ws.close();
            reject(err instanceof Error ? err : new Error(String(err)));
          }
          return;
        }

        try {
          const packets = this.codec.decodePackets(rawBytes);
          for (const packet of packets) {
            const clientMsg = ClientMsg.decode(packet);
            this.handleClientMsg(clientMsg.msg_id, clientMsg.body);
          }
        } catch (err) {
          console.error('[GameSocket] 解包失败:', err);
        }
      };

      ws.onerror = () => {
        if (!handshakeSettled) {
          window.clearTimeout(handshakeTimeout);
          handshakeSettled = true;
          reject(new Error(`无法连接到游戏网关 ${url}`));
        }
      };

      ws.onclose = (closeEvent: CloseEvent) => {
        window.clearTimeout(handshakeTimeout);
        this.stopHeartbeat();
        const wasCurrent = this.ws === ws;
        if (wasCurrent) {
          this.ws = null;
        }
        this.rejectAllPending('网络连接已断开');
        if (!handshakeSettled) {
          handshakeSettled = true;
          reject(new Error(`连接已关闭（code=${closeEvent.code}）`));
          return;
        }
        if (wasCurrent) {
          const reason = closeEvent.reason || `连接断开（code=${closeEvent.code}）`;
          for (const listener of this.disconnectListeners) {
            listener(reason);
          }
        }
      };
    });
  }

  public disconnect(reason = 'manual'): void {
    this.stopHeartbeat();
    const current = this.ws;
    this.ws = null;
    if (current) {
      current.onclose = null;
      current.onmessage = null;
      current.onerror = null;
      try {
        current.close(1000, reason);
      } catch {
        // ignore
      }
    }
    this.rejectAllPending('主动断开连接');
  }

  public request(reqMsgId: number, respMsgId: number, body: Uint8Array, timeoutMs = 12_000): Promise<Uint8Array> {
    if (!this.isConnected() || !this.ws) {
      return Promise.reject(new Error('尚未连接到游戏服务器'));
    }
    const seq = this.seqCounter++;
    const payload = ClientMsg.encode(
      ClientMsg.create({
        msg_id: reqMsgId,
        seq,
        body,
      }),
    ).finish();

    const encryptedFrame = this.codec.encodePacket(payload);

    return new Promise<Uint8Array>((resolve, reject) => {
      const pending: PendingRequest = {
        resolve,
        reject,
        timer: 0,
      };
      pending.timer = window.setTimeout(() => {
        const queue = this.pendingByRespMsgId.get(respMsgId);
        if (queue) {
          const idx = queue.indexOf(pending);
          if (idx >= 0) queue.splice(idx, 1);
          if (queue.length === 0) this.pendingByRespMsgId.delete(respMsgId);
        }
        reject(new Error(`请求超时（msgId=${reqMsgId}）`));
      }, timeoutMs);

      const queue = this.pendingByRespMsgId.get(respMsgId) ?? [];
      queue.push(pending);
      this.pendingByRespMsgId.set(respMsgId, queue);

      try {
        this.ws!.send(encryptedFrame);
      } catch (err) {
        window.clearTimeout(pending.timer);
        const idx = queue.indexOf(pending);
        if (idx >= 0) queue.splice(idx, 1);
        if (queue.length === 0) this.pendingByRespMsgId.delete(respMsgId);
        reject(err instanceof Error ? err : new Error(String(err)));
      }
    });
  }

  private handleClientMsg(msgId: number, body: Uint8Array): void {
    const queue = this.pendingByRespMsgId.get(msgId);
    if (queue && queue.length > 0) {
      const pending = queue.shift()!;
      if (queue.length === 0) {
        this.pendingByRespMsgId.delete(msgId);
      }
      window.clearTimeout(pending.timer);
      pending.resolve(body);
      return;
    }
    for (const listener of this.pushListeners) {
      listener(msgId, body);
    }
  }

  private startHeartbeat(): void {
    this.stopHeartbeat();
    this.heartbeatTimer = window.setInterval(() => {
      if (!this.isConnected()) {
        return;
      }
      const reqBytes = HeartReq.encode(
        HeartReq.create({ client_time: Date.now() }),
      ).finish();
      this.request(MsgId.HEART_REQ, MsgId.HEART_RESP, reqBytes, 8_000)
        .then((respBytes) => {
          const resp = HeartResp.decode(respBytes);
          const serverTime = Number(resp.server_time || 0);
          if (serverTime > 0) {
            for (const listener of this.serverTimeListeners) {
              listener(serverTime);
            }
          }
        })
        .catch(() => {
          // 心跳超时由底层断连回调统一处理
        });
    }, 10_000);
  }

  private stopHeartbeat(): void {
    if (this.heartbeatTimer !== null) {
      window.clearInterval(this.heartbeatTimer);
      this.heartbeatTimer = null;
    }
  }

  private rejectAllPending(message: string): void {
    for (const [, queue] of this.pendingByRespMsgId) {
      for (const pending of queue) {
        window.clearTimeout(pending.timer);
        pending.reject(new Error(message));
      }
    }
    this.pendingByRespMsgId.clear();
  }
}
