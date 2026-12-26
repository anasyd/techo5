//go:build linux

package btaudio

import (
	"errors"
	"testing"

	"github.com/HuskerMinion/techo5/echod/internal/lib/bluez"
)

func TestBootPhoneOnlyPairedAudio(t *testing.T) {
	d := bluez.Device{Paired: true, Icon: "phone", Address: "phone"}
	if bootPhone(d) {
		t.Fatal("BLE only")
	}
	d.UUIDs = []string{bluez.AudioSource}
	if !bootPhone(d) {
		t.Fatal("paired audio source")
	}
	d.HID = true
	if bootPhone(d) {
		t.Fatal("HID")
	}
	d.HID = false
	d.Paired = false
	if bootPhone(d) {
		t.Fatal("unpaired")
	}
}

type refusedPhoneWindow struct{ *fakeModeAdapter }

func (a refusedPhoneWindow) Pairing(on bool) error {
	if on {
		return errors.New("radio busy")
	}
	return a.fakeModeAdapter.Pairing(false)
}

func TestRefusedPhoneWindowReleasesRadio(t *testing.T) {
	f, _, timers, held := pairingHarness(t)
	f.mode = refusedPhoneWindow{f.mode.(*fakeModeAdapter)}
	f.SetPhonePairing(true)
	if f.PhonePairing() || f.State().Phone || *held != 0 || f.phoneOff != nil {
		t.Fatal("failed request left a live pairing window")
	}
	(*timers)[0]()
	if *held != 0 {
		t.Fatal("stale timeout changed the proxy hold")
	}
}
