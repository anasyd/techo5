//go:build dot && churro

package talkback

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

type fakeDoor struct {
	dead chan struct{}
	sent chan int
}

func (d fakeDoor) Write(frame []int16) error { d.sent <- len(frame); return nil }
func (d fakeDoor) Done() <-chan struct{}     { return d.dead }
func (d fakeDoor) Close() error              { return nil }
func (d fakeDoor) Codec() string             { return "PCMU" }

func TestPopDoorPrivacy(t *testing.T) {
	for _, why := range []string{"mute", "hangup", "speaker", "camera", "disconnect", "silence"} {
		t.Run(why, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			d := fakeDoor{make(chan struct{}), make(chan int, 3)}
			var allow atomic.Bool
			allow.Store(true)
			frames := make(chan []int16, 2)
			heard, claim, listen := make(chan struct{}), make(chan struct{}), make(chan struct{})
			done := make(chan error, 1)
			go func() { done <- pumpDoor(ctx, frames, heard, claim, listen, d, allow.Load, 150*time.Millisecond) }()
			frames <- make([]int16, 320)
			select {
			case n := <-d.sent:
				if n != 160 {
					t.Fatal(n)
				}
			case <-time.After(time.Second):
				t.Fatal("missing audio")
			}
			switch why {
			case "mute":
				allow.Store(false)
				frames <- make([]int16, 320)
			case "hangup":
				cancel()
				frames <- make([]int16, 320)
			case "speaker":
				close(claim)
			case "camera":
				close(listen)
			case "disconnect":
				close(d.dead)
			case "silence":
			}
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("still sending")
			}
			if len(d.sent) != 0 {
				t.Fatal("extra audio")
			}
		})
	}
}
