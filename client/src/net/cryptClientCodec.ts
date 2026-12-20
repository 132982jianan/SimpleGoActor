import forge from 'node-forge';

function bytesStringToUint8Array(str: string): Uint8Array {
  const out = new Uint8Array(str.length);
  for (let i = 0; i < str.length; i++) {
    out[i] = str.charCodeAt(i) & 0xff;
  }
  return out;
}

function uint8ArrayToBytesString(arr: Uint8Array): string {
  let out = '';
  for (let i = 0; i < arr.length; i++) {
    out += String.fromCharCode(arr[i]);
  }
  return out;
}

/**
 * Protobuf 兼容的无符号 varint32 长度前缀编码
 */
export function encodeVarint32Frame(payload: Uint8Array): Uint8Array {
  const header: number[] = [];
  let len = payload.length >>> 0;
  while (len >= 0x80) {
    header.push((len & 0x7f) | 0x80);
    len >>>= 7;
  }
  header.push(len & 0x7f);

  const frame = new Uint8Array(header.length + payload.length);
  frame.set(header, 0);
  frame.set(payload, header.length);
  return frame;
}

/**
 * 从单个 Binary WebSocket Frame 中解出全部 varint32 长度前缀负载
 */
export function decodeVarint32Frames(frame: Uint8Array): Uint8Array[] {
  const payloads: Uint8Array[] = [];
  let offset = 0;

  while (offset < frame.length) {
    let length = 0;
    let shift = 0;
    let bytesRead = 0;

    while (offset < frame.length) {
      const b = frame[offset++];
      bytesRead++;
      length |= (b & 0x7f) << shift;
      if ((b & 0x80) === 0) {
        break;
      }
      shift += 7;
      if (bytesRead > 5) {
        throw new Error('非法 varint32 分帧头');
      }
    }

    const end = offset + length;
    if (end > frame.length) {
      throw new Error('varint32 分帧长度不完整');
    }
    payloads.push(frame.slice(offset, end));
    offset = end;
  }
  return payloads;
}

/**
 * 完整对齐 SimpleKtActor / SimpleGoActor 服务端的加密编解码器：
 * - 首帧：生成 RSA 密钥对并将 X.509 SPKI DER 公钥发给服务端
 * - 握手回包：使用 RSA 私钥（RSAES-PKCS1-V1_5）解密 128-bit AES 会话密钥
 * - 业务帧：全帧采用 AES-128/ECB/PKCS5Padding + varint32 分帧
 */
export class CryptClientCodec {
  private rsaKeypair: forge.pki.rsa.KeyPair | null = null;
  private aesKeyBytes: string | null = null;

  public isReady(): boolean {
    return this.aesKeyBytes !== null;
  }

  public createHandshakeFrame(): Uint8Array {
    this.rsaKeypair = forge.pki.rsa.generateKeyPair({ bits: 1024, e: 0x10001 });
    const spkiAsn1 = forge.pki.publicKeyToAsn1(this.rsaKeypair.publicKey);
    const derStr = forge.asn1.toDer(spkiAsn1).getBytes();
    return encodeVarint32Frame(bytesStringToUint8Array(derStr));
  }

  public completeHandshake(serverFrame: Uint8Array): void {
    if (!this.rsaKeypair) {
      throw new Error('RSA 密钥对未初始化');
    }
    const payloads = decodeVarint32Frames(serverFrame);
    if (payloads.length === 0) {
      throw new Error('握手响应帧为空');
    }
    const cipherStr = uint8ArrayToBytesString(payloads[0]);
    const decryptedAesKey = this.rsaKeypair.privateKey.decrypt(cipherStr, 'RSAES-PKCS1-V1_5');
    if (decryptedAesKey.length !== 16) {
      throw new Error(`协商的 AES 密钥长度异常: ${decryptedAesKey.length}`);
    }
    this.aesKeyBytes = decryptedAesKey;
    this.rsaKeypair = null;
  }

  public encodePacket(plainProtoBytes: Uint8Array): Uint8Array {
    if (!this.aesKeyBytes) {
      throw new Error('加密通道尚未握手完成');
    }
    const cipher = forge.cipher.createCipher('AES-ECB', this.aesKeyBytes);
    cipher.start();
    cipher.update(forge.util.createBuffer(uint8ArrayToBytesString(plainProtoBytes), 'raw'));
    cipher.finish();
    const encrypted = bytesStringToUint8Array(cipher.output.getBytes());
    return encodeVarint32Frame(encrypted);
  }

  public decodePackets(serverFrame: Uint8Array): Uint8Array[] {
    if (!this.aesKeyBytes) {
      throw new Error('加密通道尚未握手完成');
    }
    const encryptedList = decodeVarint32Frames(serverFrame);
    return encryptedList.map((encrypted) => {
      const decipher = forge.cipher.createDecipher('AES-ECB', this.aesKeyBytes!);
      decipher.start();
      decipher.update(forge.util.createBuffer(uint8ArrayToBytesString(encrypted), 'raw'));
      const ok = decipher.finish();
      if (!ok) {
        throw new Error('AES-128-ECB 解密失败');
      }
      return bytesStringToUint8Array(decipher.output.getBytes());
    });
  }
}
