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

func TestLoadFlagsSortsByCode(t *testing.T) {
	pool, err := LoadFlags([]byte(names(mostPerRound+1)), []byte(`{"similar": [["aa", "ab"]], "excluded": {"xx": "blank"}}`))
	if err != nil {
		t.Fatal(err)
	}
	for i, f := range pool.Flags {
		if want := code(i); f.Code != want || f.Name != fmt.Sprintf("name %d", i) {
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
			if _, err := LoadFlags([]byte(tt.names), []byte(tt.rules)); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}
