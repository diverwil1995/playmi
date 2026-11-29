package flagmemory

import (
	"fmt"
	"strings"
	"testing"
)

// code is the i-th of aa, ab, ..., az, ba, ...
func code(i int) string { return fmt.Sprintf("%c%c", 'a'+i/26, 'a'+i%26) }

// names returns a names file with n flags, code(i) named "name i".
func names(n int) string {
	entries := make([]string, n)
	for i := range entries {
		entries[i] = fmt.Sprintf(`"%s": "name %d"`, code(i), i)
	}
	return "{" + strings.Join(entries, ",") + "}"
}

// english is a names file in one language.
func english(names string) map[string][]byte { return map[string][]byte{"en": []byte(names)} }

func TestLoadFlagsSortsByCode(t *testing.T) {
	pool, err := LoadFlags(english(names(mostPerRound+1)), []byte(`{"similar": [["aa", "ab"]], "excluded": {"xx": "blank"}}`))
	if err != nil {
		t.Fatal(err)
	}
	for i, f := range pool.Flags {
		if want := code(i); f.Code != want || f.Names["en"] != fmt.Sprintf("name %d", i) {
			t.Fatalf("flag %d is %+v, want code %s", i, f, want)
		}
	}
	if len(pool.Similar) != 1 || len(pool.Similar[0]) != 2 {
		t.Fatalf("similar %v, want the one pair", pool.Similar)
	}
}

func TestLoadFlagsRejects(t *testing.T) {
	// Every case has flags to spare, so only the check it is named after can reject it.
	many := names(mostPerRound + 2)
	enough := strings.TrimSuffix(many, "}")
	tests := []struct {
		name  string
		names string
		rules string
	}{
		{"names that are not JSON", "{", `{}`},
		{"rules that are not JSON", names(mostPerRound), `{`},
		{"too few flags", names(mostPerRound - 1), `{}`},
		{"too few flags unlike each other", names(mostPerRound), `{"similar": [["aa", "ab"]]}`},
		{"an empty name", enough + `, "zz": ""}`, `{}`},
		{"two flags with one name", enough + `, "zz": "name 0"}`, `{}`},
		{"a code that is not a file name", enough + `, "../x": "up"}`, `{}`},
		{"a code in capitals", enough + `, "ZZ": "caps"}`, `{}`},
		{"a flag both named and excluded", many, `{"excluded": {"aa": "blank"}}`},
		{"a group of one", many, `{"similar": [["aa"]]}`},
		{"a group with an unknown flag", many, `{"similar": [["aa", "zz"]]}`},
		{"a group naming a flag twice", many, `{"similar": [["aa", "aa"]]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := LoadFlags(english(tt.names), []byte(tt.rules)); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}

func TestLoadFlagsInTwoLanguages(t *testing.T) {
	many := names(mostPerRound + 2)
	other := strings.ReplaceAll(many, "name", "nom")
	pool, err := LoadFlags(map[string][]byte{"en": []byte(many), "fr": []byte(other)}, []byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := pool.Flags[1].Names; got["en"] != "name 1" || got["fr"] != "nom 1" || len(got) != 2 {
		t.Fatalf("names %v, want both languages", got)
	}

	enough := strings.TrimSuffix(many, "}")
	refused := map[string]map[string][]byte{
		"no language":                 {},
		"a flag missing in one":       {"en": []byte(enough + `, "zz": "z"}`), "fr": []byte(other)},
		"a flag only one names":       {"en": []byte(many), "fr": []byte(strings.TrimSuffix(other, "}") + `, "zz": "z"}`)},
		"two flags with one name":     {"en": []byte(many), "fr": []byte(strings.Replace(other, "nom 1", "nom 0", 1))},
		"names that are not JSON":     {"en": []byte(many), "fr": []byte(`{`)},
		"a name the other leaves out": {"en": []byte(many), "fr": []byte(strings.Replace(other, `"nom 1"`, `""`, 1))},
	}
	for name, files := range refused {
		if _, err := LoadFlags(files, []byte(`{}`)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
