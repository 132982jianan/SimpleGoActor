package clock

import (
	"sync"
	"testing"
	"time"
)

func TestGameClockOffsetAndAdvance(t *testing.T) {
	Reset()
	defer Reset()

	before := time.Now().UnixMilli()
	now := NowMillis()
	if now < before-10 || now > before+1000 {
		t.Fatalf("unexpected base clock: now=%d before=%d", now, before)
	}

	SetOffsetMillis(3600_000)
	if got := OffsetMillis(); got != 3600_000 {
		t.Fatalf("want offset 3600000, got %d", got)
	}

	shifted := NowMillis()
	if shifted < before+3599_000 {
		t.Fatalf("expected shifted clock >= %d, got %d", before+3599_000, shifted)
	}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				AdvanceMillis(1000)
				_ = NowMillis()
			}
		}()
	}
	wg.Wait()

	wantOffset := int64(3600_000 + 16*100*1000)
	if got := OffsetMillis(); got != wantOffset {
		t.Fatalf("concurrent advance mismatch: want %d, got %d", wantOffset, got)
	}
}
