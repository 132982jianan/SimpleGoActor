export interface GameGatewayEndpoint {
  ip: string;
  port: number;
}

/**
 * 请求 Portal 入口服 GET /game，获取健康 Game 节点的对外 WS 地址与端口
 */
export async function fetchGameEndpoint(): Promise<GameGatewayEndpoint> {
  const resp = await fetch('/game', {
    method: 'GET',
    headers: { Accept: 'application/json' },
  });
  const data = await resp.json().catch(() => ({}));
  if (!resp.ok) {
    throw new Error(data.message || `获取游戏网关失败（HTTP ${resp.status}）`);
  }
  if (!data.ip || !data.port) {
    throw new Error('入口服返回的 Game 节点地址无效');
  }
  return {
    ip: String(data.ip),
    port: Number(data.port),
  };
}
