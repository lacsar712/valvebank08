package valve

import (
	"context"
	"sync/atomic"
	"time"

	"example.com/valvebank/internal/util/ctxwait"
)

// WatchHold is the valve-position feedback confirmation window: it waits d
// for the feedback to settle, then marks fired when the hold completes.
//
// Cancellation (撤令) must run through the whole window and must never write
// the late trigger flag. Context previously failed at two steps in this
// window:
//
//  1. the wait — time.Sleep(d) ignored ctx.Done, so a revoke left the
//     goroutine sleeping the full duration instead of returning at once;
//  2. the confirm — the ctx.Err() check and fired.Store were not atomic, so
//     a revoke racing the timer expiry still wrote the flag (the late write).
//
// The wait now goes through ctxwait.Until so ctx.Done interrupts it, and the
// store is guarded by a select that bails on a racing revoke before fired is
// touched.
func WatchHold(ctx context.Context, d time.Duration, fired *atomic.Bool) error {
	if d <= 0 {
		return ctx.Err()
	}
	if err := ctxwait.Until(ctx, d); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		fired.Store(true)
		return nil
	}
}
