package configcenter

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

/*
配置中心底层 KV 单次读取结果
*/
type KVGetResult struct {
	Found       bool   //目标键是否存在
	Value       string //配置正文明文
	ModRevision int64  //etcd ModRevision 版本号
}

/*
配置中心底层 KV 存储与监听抽象（生产由 etcd v3 实现，单元测试可注入纯内存 Mock）
*/
type IConfigKVStore interface {
	Get(ctx context.Context, key string) (KVGetResult, error)
	PutIfAbsent(ctx context.Context, key string, value string) (bool, error)
	WatchKey(ctx context.Context, key string, onEvent func())
}

/*
基于官方 etcd v3 客户端实现的配置中心 KV 存储适配器
*/
type EtcdConfigKVStore struct {
	etcdClient *clientv3.Client //底层已连接的 etcd v3 客户端
}

/*
功能: NewEtcdConfigKVStore 创建基于 etcd v3 客户端的配置存储适配器
*/
func NewEtcdConfigKVStore(etcdClient *clientv3.Client) *EtcdConfigKVStore {
	return &EtcdConfigKVStore{etcdClient: etcdClient}
}

/*
功能: Get 从 etcd 读取指定配置键的内容与 ModRevision
*/
func (etcdStore *EtcdConfigKVStore) Get(ctx context.Context, key string) (KVGetResult, error) {
	if etcdStore.etcdClient == nil {
		return KVGetResult{}, fmt.Errorf("etcd client is nil")
	}
	getResp, err := etcdStore.etcdClient.Get(ctx, key)
	if err != nil {
		return KVGetResult{}, err
	}
	if len(getResp.Kvs) == 0 {
		return KVGetResult{Found: false}, nil
	}
	return KVGetResult{
		Found:       true,
		Value:       string(getResp.Kvs[0].Value),
		ModRevision: getResp.Kvs[0].ModRevision,
	}, nil
}

/*
功能: PutIfAbsent 通过 etcd CAS 事务（CreateRevision == 0）原子写入默认模板，避免多节点并发重复写
*/
func (etcdStore *EtcdConfigKVStore) PutIfAbsent(ctx context.Context, key string, value string) (bool, error) {
	if etcdStore.etcdClient == nil {
		return false, fmt.Errorf("etcd client is nil")
	}
	txnResp, err := etcdStore.etcdClient.Txn(ctx).
		If(clientv3.Compare(clientv3.CreateRevision(key), "=", 0)).
		Then(clientv3.OpPut(key, value)).
		Commit()
	if err != nil {
		return false, err
	}
	return txnResp.Succeeded, nil
}

/*
功能: WatchKey 监听指定 etcd 键的 PUT/DELETE 变更事件并在断流时自动重连
*/
func (etcdStore *EtcdConfigKVStore) WatchKey(ctx context.Context, key string, onEvent func()) {
	if etcdStore.etcdClient == nil {
		return
	}
	go etcdStore.runWatchLoop(ctx, key, onEvent)
}

/*
功能: runWatchLoop 执行单个配置键的 etcd Watch 循环与断流重连
*/
func (etcdStore *EtcdConfigKVStore) runWatchLoop(ctx context.Context, key string, onEvent func()) {
	watchCh := etcdStore.etcdClient.Watch(ctx, key)
	for {
		select {
		case <-ctx.Done():
			return
		case watchResp, ok := <-watchCh:
			if !ok {
				if ctx.Err() != nil {
					return
				}
				select {
				case <-ctx.Done():
					return
				case <-time.After(1 * time.Second):
				}
				watchCh = etcdStore.etcdClient.Watch(ctx, key)
				continue
			}
			if watchResp.Err() != nil {
				slog.Warn("config center watch key error", "key", key, "error", watchResp.Err())
				continue
			}
			if len(watchResp.Events) == 0 {
				continue
			}
			onEvent()
		}
	}
}
