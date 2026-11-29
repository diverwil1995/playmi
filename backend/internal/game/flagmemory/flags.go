package flagmemory

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
)

// Flag is one drawable flag. Code names its image, Name is shown in the reveal.
type Flag struct {
	Code string
	Name string
}

// Pool is every drawable flag, sorted by code so that a seed always draws the same flags, and the groups of
// nearly identical flags: two flags from one group never appear in the same round. A flag may be in several
// groups, because looking alike is not transitive.
type Pool struct {
	Flags   []Flag
	Similar [][]string
}

// rules is the language-neutral part of the content: flags never drawn, with the reason, and similar groups.
type rules struct {
	Excluded map[string]string `json:"excluded"`
	Similar  [][]string        `json:"similar"`
}

// The code becomes part of an image path, so it is kept to what flag-icons uses.
var validCode = regexp.MustCompile(`^[a-z]+(-[a-z]+)?$`)

// LoadFlags parses and checks the names file (code to name, one language) and the rules file.
func LoadFlags(namesData, rulesData []byte) (Pool, error) {
	var names map[string]string
	if err := json.Unmarshal(namesData, &names); err != nil {
		return Pool{}, fmt.Errorf("parse names: %w", err)
	}
	var r rules
	if err := json.Unmarshal(rulesData, &r); err != nil {
		return Pool{}, fmt.Errorf("parse rules: %w", err)
	}

	pool := Pool{Flags: make([]Flag, 0, len(names))}
	seen := map[string]string{}
	for code, name := range names {
		switch {
		case !validCode.MatchString(code):
			return Pool{}, fmt.Errorf("code %q is not lowercase letters with at most one hyphen", code)
		case name == "":
			return Pool{}, fmt.Errorf("%s has no name", code)
		case seen[name] != "":
			// Sorted, so the message does not depend on map order.
			pair := []string{code, seen[name]}
			slices.Sort(pair)
			return Pool{}, fmt.Errorf("%s and %s are both named %q", pair[0], pair[1], name)
		case r.Excluded[code] != "":
			return Pool{}, fmt.Errorf("%s is named and also excluded", code)
		}
		seen[name] = code
		pool.Flags = append(pool.Flags, Flag{Code: code, Name: name})
	}
	slices.SortFunc(pool.Flags, func(a, b Flag) int { return cmp.Compare(a.Code, b.Code) })

	// Removing all but one flag of every group leaves flags of which no two are similar. Drawing at random and
	// skipping similar flags also reaches at least that many, because each skipped flag shares a group with a
	// drawn one and each group holds at most one drawn flag.
	apart := len(names)
	for i, group := range r.Similar {
		if err := checkGroup(group, names); err != nil {
			return Pool{}, fmt.Errorf("similar group %d: %w", i+1, err)
		}
		apart -= len(group) - 1
	}
	if apart < mostPerRound {
		return Pool{}, fmt.Errorf("only %d flags are certainly unlike each other, a round needs %d", apart, mostPerRound)
	}
	pool.Similar = r.Similar
	return pool, nil
}

func checkGroup(group []string, names map[string]string) error {
	if len(group) < 2 {
		return errors.New("needs at least two flags")
	}
	for i, code := range group {
		if names[code] == "" {
			return fmt.Errorf("%q is not a drawable flag", code)
		}
		if slices.Contains(group[:i], code) {
			return fmt.Errorf("%s is listed twice", code)
		}
	}
	return nil
}
