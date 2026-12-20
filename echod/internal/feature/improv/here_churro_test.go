//go:build linux && dot && cannoli && churro

package improv

import "testing"

func TestChurroOffersImprovForOfflineWiFi(t *testing.T) {
	if !Here {
		t.Fatal("Echo Pop build must include Improv Wi-Fi setup")
	}
}
