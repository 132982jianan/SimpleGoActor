package slgtransfer_test

import (
	"testing"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/clock"
	"simplegoactor/server/common/proto/rpcpb"
	transferactor "simplegoactor/server/game/modules/slgtransfer/actor"
	"simplegoactor/server/game/modules/slgtransfer/manager"
)

// TestTransferTokenOneTimeAndExpiry 验证基于 SlgTransferActor 串行无锁仲裁的 30 秒一次性免密票据核销、只读预检与过期淘汰
func TestTransferTokenOneTimeAndExpiry(t *testing.T) {
	clock.SetOffsetMillis(0)
	defer clock.SetOffsetMillis(0)

	actorManager := actor.NewActorManager()
	actor.SetDefaultActorManager(actorManager)
	defer actor.SetDefaultActorManager(nil)

	slgTransferManager := &manager.SlgTransferManager{}
	transferBuilder := actor.ServeWith[transferactor.SlgTransferActorID, *transferactor.SlgTransferActorState](actorManager)
	actor.ProtoRequestSpawn[*rpcpb.SlgTransferTokenIssueAsk, *rpcpb.SlgTransferTokenIssueAnswer](transferBuilder, slgTransferManager.HandleIssueTransferToken)
	actor.ProtoRequest[*rpcpb.SlgTransferTokenPeekAsk, *rpcpb.SlgTransferTokenPeekAnswer](transferBuilder, slgTransferManager.HandlePeekTransferToken)
	actor.ProtoRequest[*rpcpb.SlgTransferTokenConsumeAsk, *rpcpb.SlgTransferTokenConsumeAnswer](transferBuilder, slgTransferManager.HandleConsumeTransferToken)
	actor.ProtoRequest[*rpcpb.SlgTransferShutdownAsk, *rpcpb.SlgTransferShutdownAnswer](transferBuilder, func(slgTransferActor *transferactor.SlgTransferActor, _ *rpcpb.SlgTransferShutdownAsk) (*rpcpb.SlgTransferShutdownAnswer, error) {
		return slgTransferManager.HandleShutdownTransfer(slgTransferActor)
	})
	defer func() {
		_ = actor.FinalizeProtoWith[transferactor.SlgTransferActorID](actorManager, &rpcpb.SlgTransferShutdownAsk{})
	}()

	// 未签发票据时只读预检不拉起空 Actor
	if _, ok := slgTransferManager.CallSlgTransferActorPeekToken("nonexistent"); ok {
		t.Fatalf("peek nonexistent token should fail")
	}
	if count := actor.ActiveCountWith[transferactor.SlgTransferActorID](actorManager); count != 0 {
		t.Fatalf("peek should not spawn idle SlgTransferActor, got active=%d", count)
	}

	tok := slgTransferManager.CallSlgTransferActorIssueToken("alice", 10001, 2)
	if tok == "" {
		t.Fatalf("expected non-empty transfer token")
	}

	// 只读预检应命中且不核销原票据
	peekEntry, peekOk := slgTransferManager.CallSlgTransferActorPeekToken(tok)
	if !peekOk || peekEntry == nil || peekEntry.Account != "alice" {
		t.Fatalf("peek should succeed without consuming token: %+v", peekEntry)
	}

	// 第一次核销应成功
	entry, ok := slgTransferManager.CallSlgTransferActorConsumeToken(tok)
	if !ok || entry == nil {
		t.Fatalf("first consume should succeed")
	}
	if entry.Account != "alice" || entry.PlayerID != 10001 || entry.HomeSectorID != 2 {
		t.Fatalf("unexpected token entry: %+v", entry)
	}

	// 第二次重放必须失败（一次性票据防重放）
	if _, ok2 := slgTransferManager.CallSlgTransferActorConsumeToken(tok); ok2 {
		t.Fatalf("replaying consumed transfer token must fail")
	}

	// 校验 30 秒 TTL 过期自动作废
	tok2 := slgTransferManager.CallSlgTransferActorIssueToken("bob", 10002, 1)
	clock.AdvanceMillis(35_000)
	if _, okExpired := slgTransferManager.CallSlgTransferActorConsumeToken(tok2); okExpired {
		t.Fatalf("expired transfer token must be rejected")
	}
}
