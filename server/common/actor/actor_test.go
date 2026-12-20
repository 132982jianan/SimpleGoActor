package actor_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"simplegoactor/server/common/actor"
	"simplegoactor/server/common/proto/rpcpb"
)

type testActorID struct {
	id int64
}

func (actorID testActorID) String() string {
	return fmt.Sprintf("TestActor(%d)", actorID.id)
}

type testActorState struct {
	counter    int64
	inFlight   atomic.Int32
	overlapHit atomic.Bool
}

func TestUnboundedMailboxConcurrentMPSC(t *testing.T) {
	mailbox := actor.NewUnboundedMailbox[int64]()
	const producerCount = 16
	const itemsPerProducer = 5000
	const totalExpected = producerCount * itemsPerProducer

	var consumedCount atomic.Int64
	var sumConsumed atomic.Int64
	consumerDoneCh := make(chan struct{})

	go func() {
		defer close(consumerDoneCh)
		for consumedCount.Load() < totalExpected {
			value, ok := mailbox.Pop()
			if ok {
				sumConsumed.Add(value)
				consumedCount.Add(1)
				continue
			}
			<-mailbox.Notify()
		}
	}()

	var waitGroup sync.WaitGroup
	var sumProduced atomic.Int64
	for producerIndex := 0; producerIndex < producerCount; producerIndex++ {
		waitGroup.Add(1)
		go func(currentProducer int) {
			defer waitGroup.Done()
			for i := 1; i <= itemsPerProducer; i++ {
				value := int64(currentProducer*itemsPerProducer + i)
				sumProduced.Add(value)
				if !mailbox.Push(value) {
					t.Errorf("unexpected push failure on open mailbox")
				}
			}
		}(producerIndex)
	}

	waitGroup.Wait()
	select {
	case <-consumerDoneCh:
	case <-time.After(10 * time.Second):
		t.Fatalf("consumer timed out: consumed=%d expected=%d", consumedCount.Load(), totalExpected)
	}

	if sumConsumed.Load() != sumProduced.Load() {
		t.Fatalf("sum mismatch: consumed=%d produced=%d", sumConsumed.Load(), sumProduced.Load())
	}

	mailbox.Close()
	if mailbox.Push(999) {
		t.Fatalf("expected push to fail after close")
	}
}

func TestActorSerialExecutionAndNoLockMutation(t *testing.T) {
	actorManager := actor.NewActorManager()

	actor.ProtoRequestSpawn(actorManager, func(ctx context.Context, targetActor *actor.Actor[testActorID, *testActorState], ask *rpcpb.PlayerSaveTickAsk, spawning bool) (*rpcpb.ActorAnswer, error) {
		if targetActor.State.inFlight.Add(1) != 1 {
			targetActor.State.overlapHit.Store(true)
		}
		targetActor.State.counter++
		targetActor.State.inFlight.Add(-1)
		return &rpcpb.ActorAnswer{}, nil
	})

	actor.ProtoRequest(actorManager, func(ctx context.Context, targetActor *actor.Actor[testActorID, *testActorState], ask *rpcpb.PlayerLogoutAsk) (*rpcpb.PlayerLoginAnswer, error) {
		return &rpcpb.PlayerLoginAnswer{PlayerId: targetActor.State.counter}, nil
	})

	const workerCount = 20
	const iterations = 200
	targetID := testActorID{id: 1}

	var waitGroup sync.WaitGroup
	for workerIndex := 0; workerIndex < workerCount; workerIndex++ {
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			for i := 0; i < iterations; i++ {
				if _, err := actor.CallProto[*rpcpb.ActorAnswer](context.Background(), actorManager, targetID, &rpcpb.PlayerSaveTickAsk{}); err != nil {
					t.Errorf("CallProto failed: %v", err)
				}
			}
		}()
	}
	waitGroup.Wait()

	queryAnswer, err := actor.CallProto[*rpcpb.PlayerLoginAnswer](context.Background(), actorManager, targetID, &rpcpb.PlayerLogoutAsk{})
	if err != nil {
		t.Fatalf("query failed: %v", err)
	}
	if queryAnswer.PlayerId != workerCount*iterations {
		t.Fatalf("counter mismatch: got %d want %d", queryAnswer.PlayerId, workerCount*iterations)
	}
}

func TestActorCloseWindowRespawnRace(t *testing.T) {
	actorManager := actor.NewActorManager()

	var oldHookDone atomic.Bool
	var newSpawnSawOldDone atomic.Bool
	oldClosingStartedCh := make(chan struct{})

	actor.ProtoSpawn(actorManager, func(ctx context.Context, targetActor *actor.Actor[testActorID, *testActorState], ask *rpcpb.PlayerLoginAsk) (*rpcpb.PlayerLoginAnswer, error) {
		if ask.PlayerId == 1 {
			targetActor.OnClose(func(closeCtx context.Context) {
				close(oldClosingStartedCh)
				time.Sleep(80 * time.Millisecond)
				oldHookDone.Store(true)
			})
			return &rpcpb.PlayerLoginAnswer{PlayerId: 1}, nil
		}
		newSpawnSawOldDone.Store(oldHookDone.Load())
		return &rpcpb.PlayerLoginAnswer{PlayerId: 2}, nil
	})

	actor.ProtoRequest(actorManager, func(ctx context.Context, targetActor *actor.Actor[testActorID, *testActorState], ask *rpcpb.PlayerShutdownAsk) (*rpcpb.ActorAnswer, error) {
		targetActor.Close()
		return &rpcpb.ActorAnswer{}, nil
	})

	targetID := testActorID{id: 100}
	if _, err := actor.CallProto[*rpcpb.PlayerLoginAnswer](context.Background(), actorManager, targetID, &rpcpb.PlayerLoginAsk{PlayerId: 1}); err != nil {
		t.Fatalf("first spawn failed: %v", err)
	}

	if err := actorManager.PostProto(targetID, &rpcpb.PlayerShutdownAsk{}); err != nil {
		t.Fatalf("post shutdown failed: %v", err)
	}

	<-oldClosingStartedCh

	respawnAnswer, err := actor.CallProto[*rpcpb.PlayerLoginAnswer](context.Background(), actorManager, targetID, &rpcpb.PlayerLoginAsk{PlayerId: 2})
	if err != nil {
		t.Fatalf("respawn failed: %v", err)
	}
	if respawnAnswer.PlayerId != 2 {
		t.Fatalf("unexpected respawn answer: %d", respawnAnswer.PlayerId)
	}
	if !newSpawnSawOldDone.Load() {
		t.Fatalf("new actor spawned before old actor OnClose completed")
	}
}

func TestActorPanicRecoveryAndGracefulFinalize(t *testing.T) {
	actorManager := actor.NewActorManager()
	var savedCount atomic.Int32

	actor.ProtoSpawn(actorManager, func(ctx context.Context, targetActor *actor.Actor[testActorID, *testActorState], ask *rpcpb.PlayerLoginAsk) (*rpcpb.ActorAnswer, error) {
		targetActor.OnClose(func(closeCtx context.Context) {
			savedCount.Add(1)
		})
		return &rpcpb.ActorAnswer{}, nil
	})

	actor.ProtoRequest(actorManager, func(ctx context.Context, targetActor *actor.Actor[testActorID, *testActorState], ask *rpcpb.PlayerSaveTickAsk) (*rpcpb.ActorAnswer, error) {
		panic("simulated handler panic")
	})

	actor.ProtoRequest(actorManager, func(ctx context.Context, targetActor *actor.Actor[testActorID, *testActorState], ask *rpcpb.PlayerShutdownAsk) (*rpcpb.ActorAnswer, error) {
		targetActor.Close()
		return &rpcpb.ActorAnswer{}, nil
	})

	firstActorID := testActorID{id: 1}
	secondActorID := testActorID{id: 2}
	_, _ = actor.CallProto[*rpcpb.ActorAnswer](context.Background(), actorManager, firstActorID, &rpcpb.PlayerLoginAsk{})
	_, _ = actor.CallProto[*rpcpb.ActorAnswer](context.Background(), actorManager, secondActorID, &rpcpb.PlayerLoginAsk{})

	if _, err := actor.CallProto[*rpcpb.ActorAnswer](context.Background(), actorManager, firstActorID, &rpcpb.PlayerSaveTickAsk{}); err == nil {
		t.Fatalf("expected error from panicking handler")
	}

	if err := actorManager.PostProto(firstActorID, &rpcpb.PlayerSaveTickAsk{}); err != nil {
		t.Fatalf("post failed: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := actor.FinalizeProto[testActorID](ctx, actorManager, &rpcpb.PlayerShutdownAsk{}); err != nil {
		t.Fatalf("finalize failed: %v", err)
	}

	if savedCount.Load() != 2 {
		t.Fatalf("expected 2 OnClose hooks executed, got %d", savedCount.Load())
	}
	if actor.ActiveCount[testActorID](actorManager) != 0 {
		t.Fatalf("expected 0 active actors after finalize")
	}

	_, err := actor.CallProto[*rpcpb.ActorAnswer](context.Background(), actorManager, testActorID{id: 3}, &rpcpb.PlayerLoginAsk{})
	if !errors.Is(err, actor.ErrActorGroupShuttingDown) {
		t.Fatalf("expected ErrActorGroupShuttingDown, got %v", err)
	}
}
