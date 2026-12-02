package archtest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// The changelog and the privacy policy are written twice, once per language (decision 11). The typecheck holds
// the translation keys together, but not these lists, so a version or a section added to one file only would
// show players a different page depending on their language.

type release struct {
	Version string   `json:"version"`
	Date    string   `json:"date"`
	Items   []string `json:"items"`
}

type privacy struct {
	Updated  string `json:"updated"`
	Sections []struct {
		Items []string `json:"items"`
	} `json:"sections"`
}

func TestChangelogsMatch(t *testing.T) {
	var zh, en []release
	readMessages(t, "changelog.zh-TW.json", &zh)
	readMessages(t, "changelog.en.json", &en)
	if len(zh) != len(en) {
		t.Fatalf("changelog.zh-TW.json has %d versions and changelog.en.json %d; add each version to both", len(zh), len(en))
	}
	for i := range zh {
		z, e := zh[i], en[i]
		if z.Version != e.Version || z.Date != e.Date {
			t.Errorf("changelog entry %d is %s %s in Chinese but %s %s in English; both files list the same versions "+
				"in the same order, newest first", i, z.Version, z.Date, e.Version, e.Date)
		}
		if len(z.Items) != len(e.Items) {
			t.Errorf("changelog %s has %d items in Chinese and %d in English; translate every item into both files",
				z.Version, len(z.Items), len(e.Items))
		}
	}
}

func TestPrivacyPoliciesMatch(t *testing.T) {
	var zh, en privacy
	readMessages(t, "privacy.zh-TW.json", &zh)
	readMessages(t, "privacy.en.json", &en)
	if zh.Updated != en.Updated {
		t.Errorf("privacy policy updated %s in Chinese but %s in English; change both files together", zh.Updated, en.Updated)
	}
	if len(zh.Sections) != len(en.Sections) {
		t.Fatalf("privacy policy has %d sections in Chinese and %d in English; change both files together",
			len(zh.Sections), len(en.Sections))
	}
	for i := range zh.Sections {
		if len(zh.Sections[i].Items) != len(en.Sections[i].Items) {
			t.Errorf("privacy section %d has %d items in Chinese and %d in English; change both files together",
				i, len(zh.Sections[i].Items), len(en.Sections[i].Items))
		}
	}
}

func readMessages(t *testing.T, name string, v any) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), "frontend", "messages", name))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}
