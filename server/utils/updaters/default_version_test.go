package updaters

import (
	"testing"

	"github.com/gin-gonic/gin"
)

// The manual updater (and any unrecognized updater) takes the default branch.
// Clients need the resolved version in the response to render the update prompt
// and to know which version the returned artifacts belong to.
func TestBuildResponseDefaultAddsVersion(t *testing.T) {
	response := gin.H{
		"update_available": true,
		"update_url_apk":   "https://cdn.example/app.apk",
	}

	got, status := BuildResponse(response, true, false, "3.0.199", "manual")
	if status != 200 {
		t.Fatalf("status = %d, want 200", status)
	}
	if v := got["version"]; v != "3.0.199" {
		t.Errorf("version = %v, want %q (manual/default branch)", v, "3.0.199")
	}
	if v := got["update_url_apk"]; v != "https://cdn.example/app.apk" {
		t.Errorf("update_url_apk = %v, want original value to be preserved", v)
	}
	if v := got["update_available"]; v != true {
		t.Errorf("update_available = %v, want true", v)
	}
}

// An empty updater type also falls through to default and must carry version.
func TestBuildResponseEmptyUpdaterAddsVersion(t *testing.T) {
	got, _ := BuildResponse(gin.H{"update_available": false}, false, false, "1.2.3", "")
	if v := got["version"]; v != "1.2.3" {
		t.Errorf("version = %v, want %q (empty updater)", v, "1.2.3")
	}
}
