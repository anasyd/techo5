//go:build dot && churro

package setup

import (
	"github.com/HuskerMinion/techo5/echod/internal/config"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func TestPopDoorSetup(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	if config.Get().Security.TalkBack {
		t.Fatal("expected opt-in")
	}
	data := url.Values{"door": {"rtsp://192.0.2.3/sub"}, "allow": {"yes"}, "pass": {"test-pass-example"}, "user": {"viewer"}}
	if problem := saveTalkBack(form(data)); problem != "" || !config.Get().Security.TalkBack {
		t.Fatal(problem)
	}
	out := httptest.NewRecorder()
	talkBackSection(out, "fixture")
	if strings.Contains(out.Body.String(), "test-pass-example") || !strings.Contains(out.Body.String(), "Doorbell talk") {
		t.Fatal("wrong page")
	}
	data.Del("pass")
	data.Set("door", "rtsp://192.0.2.4/sub")
	if saveTalkBack(form(data)) == "" {
		t.Fatal("login reused after changing camera")
	}
	data.Set("door", "rtsp://192.0.2.3/sub")
	data.Del("allow")
	if saveTalkBack(form(data)) != "" || config.Get().Security.TalkBack {
		t.Fatal("could not disable")
	}
}
