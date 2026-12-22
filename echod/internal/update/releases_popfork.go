//go:build dot && cannoli && churro && popfork

package update

const releases = "https://github.com/anasyd/techo5-dot/releases"

// Use the dedicated custom signing domain. Keep the original key for the add-on catalog.
func init() {
	customKey = "VJDlbsZQj2HoxeXeJggdiyaUL0EJLfXyMauDor8RVAo="
	customURL = releases + "/latest/download/manifest.json"
}
