//go:build dot && churro

package talkback

import (
	"context"
	"errors"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/feature/mute"
	"github.com/HuskerMinion/techo5/echod/internal/feature/phone"
	"github.com/HuskerMinion/techo5/echod/internal/hardware/led"
	"github.com/HuskerMinion/techo5/echod/internal/hardware/mic"
	"github.com/HuskerMinion/techo5/echod/internal/hardware/speaker"
	"github.com/HuskerMinion/techo5/echod/internal/lib/halfrate"
	"github.com/HuskerMinion/techo5/echod/internal/lib/onvifback"
)

// Only the locally configured door is selectable. No remote address arguments.
const Door = "camera.pop_door"

var ControlReady = func() bool { return false }
var doorLight = led.Get().Claim(led.PriorityAlarm)

func ready() bool {
	m, err := mute.Get().Muted()
	return mute.Get().HasMuteLine() && err == nil && !m && !phone.Get().Busy() && config.Get().Security.TalkBack && ControlReady()
}

func init() {
	popTalk = (*Feature).doorCall
}

func (f *Feature) doorCall(ctx context.Context, entity string) error {
	if entity != Door || !ready() {
		return errors.New("talk unavailable")
	}
	cfg := config.Get().TalkBack
	addr := cfg.Cameras[Door]
	if addr == "" {
		return errors.New("configure the door first")
	}
	hear := cfg.Pictures[Door]
	user, pass := cfg.User, cfg.Pass
	if hear == "" {
		hear = addr
	} else if hear != addr {
		user, pass = "", ""
	} // Never forward the door login to a relay.
	ctx, cancel := context.WithTimeout(ctx, maxTalk)
	defer cancel()
	unwatch := mute.Get().Changed.Listen(func(muted bool) {
		if muted {
			cancel()
		}
	})
	defer unwatch()
	// Watch even during dial, including a brief physical mute.
	watchDone := make(chan struct{})
	go func() {
		defer close(watchDone)
		tick := time.NewTicker(200 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			case <-f.poke:
			}
			now := config.Get().TalkBack
			if !ready() || now.Cameras[Door] != addr || now.Pictures[Door] != cfg.Pictures[Door] || now.User != cfg.User || now.Pass != cfg.Pass {
				cancel()
				return
			}
		}
	}()
	defer func() { cancel(); <-watchDone }()
	doorLight.Play(led.EffectPulse, led.Color{R: 255, G: 140})
	defer doorLight.Clear()
	setup, stop := context.WithTimeout(ctx, openWait)
	defer stop()
	listen, err := onvifback.Listen(setup, hear, user, pass)
	if err != nil {
		return errors.New("visitor stream unavailable or not G.711")
	}
	defer listen.Close()
	select {
	case <-listen.Audio():
	case <-setup.Done():
		return errors.New("no visitor audio")
	case <-listen.Done():
		return errors.New("visitor stream closed")
	}
	send, err := open(setup, addr, cfg.User, cfg.Pass)
	if err != nil {
		return errors.New("doorbell did not accept talkback")
	}
	defer send.Close()
	stop()
	sound := speaker.Sound()
	if sound == nil || ctx.Err() != nil || !ready() {
		return errors.New("speaker or microphone unavailable")
	}
	duckRoom(true)
	defer duckRoom(false)
	// The speaker must be held and an audible cue requested before capture.
	heard := make(chan struct{}, 1)
	claim := sound.ClaimCall("doorbell", func(play context.Context, p *speaker.Player) error {
		defer cancel()
		up := halfrate.NewUp()
		for {
			select {
			case <-ctx.Done():
				return nil
			case <-play.Done():
				return nil
			case <-listen.Done():
				return nil
			case chunk := <-listen.Audio():
				if p.Queued() < speaker.Rate/5 {
					p.PlayVoice(up.Run(chunk))
				}
				select {
				case heard <- struct{}{}:
				default:
				}
			}
		}
	})
	defer func() { cancel(); <-claim.Done() }()
	select {
	case <-ctx.Done():
		return nil
	case <-claim.Done():
		return errors.New("speaker busy")
	case <-time.After(4 * time.Second):
		return errors.New("visitor audio stalled")
	case <-heard:
	}
	doorLight.Play(led.EffectHeartbeat, led.Color{R: 255})
	sound.Chime(speaker.ToneUnmute)
	defer sound.Chime(speaker.ToneMute)
	select {
	case <-ctx.Done():
		return nil
	case <-time.After(350 * time.Millisecond):
	}
	if !ready() {
		return nil
	}
	f.mu.Lock()
	f.state.Phase = Talking
	f.until, _ = ctx.Deadline()
	f.mu.Unlock()
	f.Changed.Emit(struct{}{})
	frames, release := mic.Get().Listen("talk back")
	defer release()
	return pumpDoor(ctx, frames, heard, claim.Done(), listen.Done(), send, ready, 3*time.Second)
}

func pumpDoor(ctx context.Context, frames <-chan []int16, heard, claimDone, listenDone <-chan struct{}, send session, allowed func() bool, timeout time.Duration) error {
	down := halfrate.NewDown()
	stalled := time.NewTimer(timeout)
	defer stalled.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-claimDone:
			return nil
		case <-listenDone:
			return errors.New("visitor disconnected")
		case <-send.Done():
			return errors.New("doorbell disconnected")
		case <-heard:
			stalled.Reset(timeout)
		case <-stalled.C:
			return errors.New("visitor audio stalled")
		case fr, ok := <-frames:
			if !ok || ctx.Err() != nil || !allowed() {
				return nil
			}
			if send.Write(down.Run(quieter(fr))) != nil {
				return errors.New("doorbell write failed")
			}
		}
	}
}

// AnswerDoor is idempotent. Only explicit button presses enter here.
func (f *Feature) AnswerDoor() {
	f.op.Lock()
	defer f.op.Unlock()
	// Reject unavailable requests before start can cancel an active Assist turn.
	if f.Busy() || !ready() || config.Get().TalkBack.Cameras[Door] == "" {
		return
	}
	f.start(Door)
}
