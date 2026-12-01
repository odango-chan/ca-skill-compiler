package golden

// Provenance gate for the 24 declarative golden cases.
//
// The cases are a byte-exact copy of the official CA-SL 1.6.0 release asset.
// When the release asset itself is provided (CI downloads it), this test proves
// the vendored copy is byte-identical to what the CA-SL Publisher published and
// that its digest matches the fixed release digest. The expectation file is
// never adjusted to match the implementation.

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"testing"
)

const (
	// Official release: odango-chan/ca-skills `ca-sl-1.6.0`.
	releaseAssetSHA256 = "282c08848a2a71f5bddb84745902069229f427c8b1d6ec735f428f8c681a41c0"
	releaseAssetEntry  = "tests/golden/ca-sl-1.6.0/golden-cases.json"
	releaseGoldenCount = 24
	releaseGoldenVer   = "1.6.0"
)

func TestVendoredGoldenMatchesOfficialReleaseAsset(t *testing.T) {
	asset := os.Getenv("CA_SL_RELEASE_ASSET")
	if asset == "" {
		t.Skip("CA_SL_RELEASE_ASSET is not set: release provenance is NOT_RUN in this environment")
	}

	archive, err := os.ReadFile(asset)
	if err != nil {
		t.Fatalf("read release asset: %v", err)
	}
	sum := sha256.Sum256(archive)
	if digest := hex.EncodeToString(sum[:]); digest != releaseAssetSHA256 {
		t.Fatalf("release asset digest %s != fixed %s", digest, releaseAssetSHA256)
	}

	reader, err := zip.OpenReader(asset)
	if err != nil {
		t.Fatalf("open release asset: %v", err)
	}
	defer reader.Close()

	var entry *zip.File
	for _, file := range reader.File {
		if file.Name == releaseAssetEntry {
			entry = file
			break
		}
	}
	if entry == nil {
		t.Fatalf("release asset does not contain %s", releaseAssetEntry)
	}
	handle, err := entry.Open()
	if err != nil {
		t.Fatalf("open %s: %v", releaseAssetEntry, err)
	}
	published, err := io.ReadAll(handle)
	handle.Close()
	if err != nil {
		t.Fatalf("read %s: %v", releaseAssetEntry, err)
	}

	vendored, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read vendored golden file: %v", err)
	}
	if !bytes.Equal(published, vendored) {
		t.Fatalf("vendored %s is not byte-identical to the official release asset", goldenPath)
	}

	var doc goldenFile
	if err := json.Unmarshal(published, &doc); err != nil {
		t.Fatalf("decode published golden file: %v", err)
	}
	if doc.GoldenVersion != releaseGoldenVer {
		t.Fatalf("published goldenVersion %q != %q", doc.GoldenVersion, releaseGoldenVer)
	}
	if len(doc.Cases) != releaseGoldenCount {
		t.Fatalf("published case count %d != %d", len(doc.Cases), releaseGoldenCount)
	}
	seen := make(map[string]bool, len(doc.Cases))
	for _, item := range doc.Cases {
		if item.ID == "" {
			t.Fatalf("published golden case without id")
		}
		if seen[item.ID] {
			t.Fatalf("duplicate published golden case id %q", item.ID)
		}
		seen[item.ID] = true
	}
}
