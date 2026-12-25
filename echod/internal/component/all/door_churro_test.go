//go:build dot && churro

package all

func init() {
	deviceSpecific = append(deviceSpecific, "door_answer", "door_end", "door_talk_status")
}
