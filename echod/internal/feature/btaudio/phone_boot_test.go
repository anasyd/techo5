//go:build linux

package btaudio

import (
	"github.com/HuskerMinion/techo5/echod/internal/lib/bluez"
	"testing"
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
