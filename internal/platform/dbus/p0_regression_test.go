package dbus

import (
	"context"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

// TestSignalBurstDuringSubscriberCallDoesNotDeadlock verifies that emitting
// far more than 128 signals while a subscriber makes a synchronous Call on the
// same Conn never deadlocks the reader goroutine.
func TestSignalBurstDuringSubscriberCallDoesNotDeadlock(t *testing.T) {
	t.Parallel()
	const burst = 300
	var serial atomic.Uint32
	serial.Store(100)

	conn := startFakeBus(t, func(srv net.Conn, m *Message) {
		switch m.Member {
		case "StartBurst":
			// First reply to StartBurst, then flood >128 signals before replying to FollowUp.
			rep := &Message{Type: MsgReturn, ReplySerial: m.Serial}
			rb, _ := rep.Marshal(serial.Add(1))
			_, _ = srv.Write(rb)
			for i := range burst {
				sig := &Message{
					Type:      MsgSignal,
					Path:      "/p",
					Interface: "org.test",
					Member:    "Burst",
					Sig:       "u",
					Body:      []any{uint32(i)},
				}
				sb, _ := sig.Marshal(serial.Add(1))
				_, _ = srv.Write(sb)
			}
		case "FollowUp":
			rep := &Message{Type: MsgReturn, ReplySerial: m.Serial, Sig: "u", Body: []any{uint32(42)}}
			rb, _ := rep.Marshal(serial.Add(1))
			_, _ = srv.Write(rb)
		}
	})

	done := make(chan error, 1)
	var called atomic.Bool
	var seen atomic.Int32
	conn.Subscribe(func(m *Message) {
		if m.Member != "Burst" {
			return
		}
		if called.CompareAndSwap(false, true) {
			// Pause briefly so all 300 signals arrive at the reader before FollowUp runs.
			time.Sleep(25 * time.Millisecond)
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_, err := conn.Call(ctx, "org.test", "/p", "org.test", "FollowUp", "")
			done <- err
		}
		seen.Add(1)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := conn.Call(ctx, "org.test", "/p", "org.test", "StartBurst", ""); err != nil {
		t.Fatalf("StartBurst call failed: %v", err)
	}

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("FollowUp inside subscriber during signal burst failed: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("deadlock: subscriber Call did not complete during signal burst")
	}

	deadline := time.Now().Add(3 * time.Second)
	for seen.Load() < burst && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := seen.Load(); got != burst {
		t.Fatalf("received %d/%d burst signals", got, burst)
	}
}
