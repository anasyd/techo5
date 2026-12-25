//go:build dot && churro

package setup

import (
	"fmt"
	"html"
	"net/http"
	"strings"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/feature/talkback"
)

func init() { popSection = doorSection; saveDoor = saveDoorSettings }

func doorSection(w http.ResponseWriter, token string) {
	c := config.Get()
	sectionOpen(w, "talkback", "Doorbell talk", talkBackSummary(c)...)
	fmt.Fprint(w, `<form method="post" action="/setup/save">`)
	hidden(w, token, "talkback")
	checked := ""
	if c.Security.TalkBack {
		checked = "checked"
	}
	fmt.Fprintf(w, `<p>Allow paired Home Assistant clients to start two-way audio. The Pop signals with a tone and a red light. Mute or End doorbell talk disconnects. Maximum two minutes.</p>
 <label><input type="checkbox" name="allow" value="yes" %s> Allow doorbell talk</label>
 <label for="door">Doorbell RTSP address</label><input id="door" name="door" value="%s" placeholder="rtsp://camera/Preview_01_sub">
 <label for="visitor">Optional visitor audio relay (PCMA or PCMU, 8 kHz)</label><input id="visitor" name="visitor" value="%s" placeholder="Leave blank to listen directly">
 <label for="tbuser">Doorbell username</label><input id="tbuser" name="user" autocomplete="off" value="%s">%s
 <p>Use a trusted local network. A separate relay gets no doorbell credentials.</p>
 <button type="submit">Save</button></form>`, checked, html.EscapeString(c.TalkBack.Cameras[talkback.Door]), html.EscapeString(c.TalkBack.Pictures[talkback.Door]), html.EscapeString(c.TalkBack.User), secretField("tbpass", "Doorbell password", "pass", c.TalkBack.Pass != "", "nopass"))
	sectionClose(w)
}
func saveDoorSettings(r *http.Request) string {
	addr := strings.TrimSpace(r.PostFormValue("door"))
	visitor := strings.TrimSpace(r.PostFormValue("visitor"))
	user := strings.TrimSpace(r.PostFormValue("user"))
	pass := r.PostFormValue("pass")
	enable := r.PostFormValue("allow") == "yes"
	if enable && addr == "" {
		return "Enter the doorbell RTSP address."
	}
	for _, a := range []string{addr, visitor} {
		if why := rtspAddress(a); why != "" {
			return why
		}
	}
	if len(user) > 128 || len(pass) > 128 || strings.ContainsAny(user, "\"\\") || strings.ContainsFunc(user+pass, func(c rune) bool { return c < 32 || c == 127 }) {
		return "Invalid doorbell login."
	}
	old := config.Get().TalkBack
	var password *string
	if r.PostFormValue("nopass") == "yes" {
		pass = ""
		password = &pass
	} else if pass != "" {
		password = &pass
	} else if old.Pass != "" && (addr != old.Cameras[talkback.Door] || user != old.User) {
		return "Enter or clear the password for a changed doorbell."
	}
	talkback.Get().Stop()
	if config.Set().Security().TalkBack(false) != nil {
		return "Cannot disable doorbell talk."
	}
	if config.Set().TalkBack().SaveWithPictures(user, password, map[string]string{talkback.Door: addr}, map[string]string{talkback.Door: visitor}) != nil {
		return "Cannot save doorbell."
	}
	if enable && config.Set().Security().TalkBack(true) != nil {
		return "Cannot enable doorbell talk."
	}
	return ""
}
