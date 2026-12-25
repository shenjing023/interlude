package main

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// TestGuardNSGoYAMLNoImageDecodeTag ensures image decoding is never stripped,
// since album covers and LogoMark.png depend on it.
func TestGuardNSGoYAMLNoImageDecodeTag(t *testing.T) {
	data, err := os.ReadFile("nsgo.yaml")
	if err != nil {
		t.Fatalf("read nsgo.yaml: %v", err)
	}
	for i, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "#") {
			continue
		}
		if idx := strings.Index(line, "#"); idx >= 0 {
			line = line[:idx]
		}
		if strings.Contains(line, "nsgo_noimagedecode") {
			t.Fatalf("nsgo.yaml:%d must not enable nsgo_noimagedecode (cover art and LogoMark.png require image decoding)", i+1)
		}
	}
}

// TestGuardUISourceEmbedCoverage verifies dev builds embed every nativeui TS/TSX file
// while bundled builds stay empty to avoid duplicating raw sources in libnsgo.so.
func TestGuardUISourceEmbedCoverage(t *testing.T) {
	devData, err := os.ReadFile("ui_source_dev.go")
	if err != nil {
		t.Fatalf("read ui_source_dev.go: %v", err)
	}
	var patterns []string
	for _, raw := range strings.Split(string(devData), "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "//go:embed ") {
			patterns = append(patterns, strings.Fields(strings.TrimPrefix(line, "//go:embed "))...)
		}
	}
	if len(patterns) == 0 {
		t.Fatal("ui_source_dev.go has no //go:embed directive")
	}

	var missing []string
	err = filepath.WalkDir("nativeui", func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(p))
		if ext != ".ts" && ext != ".tsx" {
			return nil
		}
		rel := filepath.ToSlash(p)
		for _, pat := range patterns {
			if ok, _ := path.Match(pat, rel); ok {
				return nil
			}
		}
		missing = append(missing, rel)
		return nil
	})
	if err != nil {
		t.Fatalf("walk nativeui: %v", err)
	}
	if len(missing) > 0 {
		t.Fatalf("nativeui files not covered by ui_source_dev.go //go:embed: %s", strings.Join(missing, ", "))
	}

	bundledData, err := os.ReadFile("ui_source_bundled.go")
	if err != nil {
		t.Fatalf("read ui_source_bundled.go: %v", err)
	}
	bundled := string(bundledData)
	if !strings.Contains(bundled, "//go:build nsgo_bundled") {
		t.Fatal("ui_source_bundled.go must keep //go:build nsgo_bundled")
	}
	if strings.Contains(bundled, "//go:embed") {
		t.Fatal("ui_source_bundled.go must not contain //go:embed (avoids duplicate assets in APK)")
	}
}

// TestGuardNativeUICompatibleAPIs blocks React Native APIs that are absent in nsgo.
func TestGuardNativeUICompatibleAPIs(t *testing.T) {
	forbidden := []string{
		"onMoveShouldSetResponder",
	}
	err := filepath.WalkDir("nativeui", func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}
		ext := strings.ToLower(filepath.Ext(p))
		if ext != ".ts" && ext != ".tsx" {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		content := string(data)
		for _, api := range forbidden {
			if strings.Contains(content, api) {
				t.Errorf("%s uses unsupported nsgo API %q (use onStartShouldSetResponder instead)", filepath.ToSlash(p), api)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk nativeui: %v", err)
	}
}

// TestGuardNoEmbeddedFonts enforces system-font-only policy across nativeui and assets.
func TestGuardNoEmbeddedFonts(t *testing.T) {
	fontExts := map[string]bool{
		".ttf":   true,
		".otf":   true,
		".woff":  true,
		".woff2": true,
	}
	for _, dir := range []string{"nativeui", "assets"} {
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil || d.IsDir() {
				return walkErr
			}
			if fontExts[strings.ToLower(filepath.Ext(p))] {
				t.Errorf("unexpected font file %s (Interlude uses system fonts only)", filepath.ToSlash(p))
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", dir, err)
		}
	}
}
