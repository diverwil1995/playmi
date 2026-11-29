package flagmemory

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
)

// Flag is one drawable flag. Code names its image; Names holds the name shown in the reveal, by language tag
// such as "zh-TW", so each phone shows its own language.
type Flag struct {
	Code  string
	Names map[string]string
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

// LoadFlags parses and checks one names file per language (code to name) and the rules file. Every language
// must name the same flags.
func LoadFlags(namesData map[string][]byte, rulesData []byte) (Pool, error) {
	if len(namesData) == 0 {
		return Pool{}, errors.New("no names in any language")
	}
	var r rules
	if err := json.Unmarshal(rulesData, &r); err != nil {
		return Pool{}, fmt.Errorf("parse rules: %w", err)
	}
	languages := slices.Sorted(maps.Keys(namesData))
	byLanguage := map[string]map[string]string{}
	for _, lang := range languages {
		var names map[string]string
		if err := json.Unmarshal(namesData[lang], &names); err != nil {
			return Pool{}, fmt.Errorf("parse %s names: %w", lang, err)
		}
		if err := checkNames(names, r.Excluded); err != nil {
			return Pool{}, fmt.Errorf("%s names: %w", lang, err)
		}
		byLanguage[lang] = names
	}
	names := byLanguage[languages[0]]
	for _, lang := range languages[1:] {
		for _, code := range slices.Sorted(maps.Keys(names)) {
			if _, ok := byLanguage[lang][code]; !ok {
				return Pool{}, fmt.Errorf("%s has a %s name but no %s name", code, languages[0], lang)
			}
		}
		if len(byLanguage[lang]) != len(names) {
			return Pool{}, fmt.Errorf("%s names flags that %s does not", lang, languages[0])
		}
	}

	pool := Pool{Flags: make([]Flag, 0, len(names))}
	for _, code := range slices.Sorted(maps.Keys(names)) {
		flag := Flag{Code: code, Names: make(map[string]string, len(languages))}
		for _, lang := range languages {
			flag.Names[lang] = byLanguage[lang][code]
		}
		pool.Flags = append(pool.Flags, flag)
	}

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

// checkNames checks one language's names: codes that are safe in a path, and names that are present and unique,
// so the reveal never shows two flags under one name.
func checkNames(names map[string]string, excluded map[string]string) error {
	seen := map[string]string{}
	for _, code := range slices.Sorted(maps.Keys(names)) {
		name := names[code]
		switch {
		case !validCode.MatchString(code):
			return fmt.Errorf("code %q is not lowercase letters with at most one hyphen", code)
		case name == "":
			return fmt.Errorf("%s has no name", code)
		case seen[name] != "":
			return fmt.Errorf("%s and %s are both named %q", seen[name], code, name)
		case excluded[code] != "":
			return fmt.Errorf("%s is named and also excluded", code)
		}
		seen[name] = code
	}
	return nil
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
