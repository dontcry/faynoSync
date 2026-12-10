package info

import (
	"testing"

	db "faynoSync/mongod"
)

// A .patch artifact must be exposed as patch_url/patch_sha256 rather than
// update_url_patch, and an artifact without a sha256 hash never emits a
// patch_sha256 key. This is the contract the incremental-update client reads.
func TestBuildArtifactUrlsPatch(t *testing.T) {
	artifacts := []db.Artifact{
		{
			Link:    "https://cdn.example.com/GOSensor-dontcry/stable/android/arm64/GOSensor-3.0.207.apk",
			Package: ".apk",
			Hashes:  map[string]string{"sha256": "apkhash"},
		},
		{
			Link:    "https://cdn.example.com/GOSensor-dontcry/stable/android/arm64/GOSensor-3.0.207-arm64.patch",
			Package: ".patch",
			Hashes:  map[string]string{"sha256": "patchhash"},
		},
	}

	got := BuildArtifactUrls(artifacts, "android", "arm64")

	if v := got["update_url_apk"]; v != artifacts[0].Link {
		t.Errorf("update_url_apk = %q, want %q", v, artifacts[0].Link)
	}
	if v := got["patch_url"]; v != artifacts[1].Link {
		t.Errorf("patch_url = %q, want %q", v, artifacts[1].Link)
	}
	if v := got["patch_sha256"]; v != "patchhash" {
		t.Errorf("patch_sha256 = %q, want %q", v, "patchhash")
	}
	if _, exists := got["update_url_patch"]; exists {
		t.Error("update_url_patch must not be emitted for a patch artifact")
	}
}

func TestBuildArtifactUrlsPatchWithoutHash(t *testing.T) {
	artifacts := []db.Artifact{
		{
			Link:    "https://cdn.example.com/GOSensor-dontcry/stable/android/arm64/GOSensor-3.0.207-arm64.patch",
			Package: ".patch",
		},
	}

	got := BuildArtifactUrls(artifacts, "android", "arm64")

	if v := got["patch_url"]; v != artifacts[0].Link {
		t.Errorf("patch_url = %q, want %q", v, artifacts[0].Link)
	}
	if _, exists := got["patch_sha256"]; exists {
		t.Error("patch_sha256 must be absent when the patch artifact has no sha256 hash")
	}
}
