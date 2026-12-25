//go:build dot && churro

package api

import (
	"github.com/HuskerMinion/techo5/echod/internal/component"
	"github.com/HuskerMinion/techo5/echod/internal/feature/talkback"
	esphome "github.com/ygelfand/go-esphome-device"
)

type doorControls struct{ entities []esphome.Entity }

func (*doorControls) Name() string                 { return "door_talk" }
func (d *doorControls) Entities() []esphome.Entity { return d.entities }

func init() {
	talkback.ControlReady = func() bool { return Get().keyed.Load() == keyReal && Get().Connected() }
	f := talkback.Get()
	status := &esphome.TextSensor{Base: esphome.Base{ObjectID: "door_talk_status", Name: "Door talk status", Icon: "mdi:doorbell-video"}}
	status.Set("Idle")
	answer := &esphome.Button{Base: esphome.Base{ObjectID: "door_answer", Name: "Answer doorbell", Icon: "mdi:phone-in-talk"}}
	end := &esphome.Button{Base: esphome.Base{ObjectID: "door_end", Name: "End doorbell talk", Icon: "mdi:phone-hangup"}}
	answer.OnPress = func() { f.AnswerDoor() }
	end.OnPress = f.Stop
	f.Changed.Listen(func(struct{}) {
		state := f.State()
		switch state.Phase {
		case talkback.Talking:
			status.Set("Talking")
		case talkback.Opening:
			status.Set("Connecting")
		default:
			if state.Error != "" {
				status.Set("Failed")
			} else {
				status.Set("Idle")
			}
		}
	})
	component.Register(component.Device, &doorControls{[]esphome.Entity{answer, end, status}})
}
