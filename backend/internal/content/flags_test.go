package content

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/diverwil1995/playmi/internal/game/flagmemory"
)

// The flag images live in the frontend, so this test reads them from the repository.
const flagImages = "../../../frontend/public/flags"

func TestFlagsLoad(t *testing.T) {
	pool, err := flagmemory.LoadFlags(FlagNames, FlagRules)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d drawable flags, %d similar groups", len(pool.Flags), len(pool.Similar))
}

// Every image is either drawable, so it has a name, or excluded with a reason; every drawable flag has an image.
func TestEveryFlagImageIsNamedOrExcluded(t *testing.T) {
	pool, err := flagmemory.LoadFlags(FlagNames, FlagRules)
	if err != nil {
		t.Fatal(err)
	}
	var rules struct {
		Excluded map[string]string `json:"excluded"`
	}
	if err := json.Unmarshal(FlagRules, &rules); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(flagImages, "*.svg"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatalf("no images in %s", flagImages)
	}
	images := map[string]bool{}
	for _, f := range files {
		images[strings.TrimSuffix(filepath.Base(f), ".svg")] = true
	}

	for code := range images {
		named := slices.ContainsFunc(pool.Flags, func(f flagmemory.Flag) bool { return f.Code == code })
		if !named && rules.Excluded[code] == "" {
			t.Errorf("%s.svg has no name in the flags.*.json names files and no reason in flags.json's excluded", code)
		}
	}
	for _, f := range pool.Flags {
		if !images[f.Code] {
			t.Errorf("%s is named but %s has no %s.svg", f.Code, flagImages, f.Code)
		}
	}
	for code := range rules.Excluded {
		if !images[code] {
			t.Errorf("%s is excluded but has no image; remove it from flags.json", code)
		}
	}
}

// flag-icons is MIT licensed, which requires its licence to travel with the images.
func TestFlagImagesShipWithTheirLicence(t *testing.T) {
	if _, err := os.Stat(filepath.Join(flagImages, "LICENSE")); err != nil {
		t.Fatalf("copy flag-icons' LICENSE next to the images: %v", err)
	}
}
