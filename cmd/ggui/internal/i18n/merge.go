package i18n

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// ParseTranslations reads translations to merge into catalogs, as JSON:
// a catalog, {"lang": "ko", "messages": {...}, "plurals": {...}}; an
// array of them; or an object of them by language, each without its
// lang, {"ko": {"messages": {...}}, "ja": {...}}. The catalogs come back
// in the order of the array, or sorted by language, one for a language:
// those an array gives for the same language are laid over each other in
// its order, a later translation over an earlier one.
func ParseTranslations(data []byte) ([]*Catalog, error) {
	out, err := parseTranslations(data)
	if err != nil {
		return nil, err
	}
	return combine(out), nil
}

// combine lays the catalogs of one language over each other, in order: a
// later translation replaces an earlier one, an empty one replaces none,
// and a plural message's forms are laid over form by form.
func combine(list []*Catalog) []*Catalog {
	var out []*Catalog
	for _, c := range list {
		i := slices.IndexFunc(out, func(o *Catalog) bool { return sameLang(o.Lang, c.Lang) })
		if i < 0 {
			out = append(out, c)
			continue
		}
		into := out[i]
		if into.Messages == nil {
			into.Messages = map[string]string{}
		}
		if into.Plurals == nil {
			into.Plurals = map[string]Forms{}
		}
		for k, v := range c.Messages {
			if v != "" {
				into.Messages[k] = v
			}
		}
		for k, forms := range c.Plurals {
			if into.Plurals[k] == nil {
				into.Plurals[k] = Forms{}
			}
			for name, v := range forms {
				if v != "" {
					into.Plurals[k][name] = v
				}
			}
		}
	}
	return out
}

func parseTranslations(data []byte) ([]*Catalog, error) {
	data = bytes.TrimSpace(data)
	var list []json.RawMessage
	if len(data) > 0 && data[0] == '[' {
		if err := json.Unmarshal(data, &list); err != nil {
			return nil, fmt.Errorf("not JSON: %w", err)
		}
		var out []*Catalog
		for i, raw := range list {
			c, err := parseTranslation(raw, "")
			if err != nil {
				return nil, fmt.Errorf("catalog %d: %w", i+1, err)
			}
			out = append(out, c)
		}
		return out, nil
	}
	var members map[string]json.RawMessage
	if err := json.Unmarshal(data, &members); err != nil {
		return nil, fmt.Errorf("not JSON: %w", err)
	}
	if _, single := members["lang"]; single {
		c, err := parseTranslation(data, "")
		if err != nil {
			return nil, err
		}
		return []*Catalog{c}, nil
	}
	var out []*Catalog
	for _, lang := range sortedKeys(members) {
		c, err := parseTranslation(members[lang], lang)
		if err != nil {
			return nil, fmt.Errorf("%q: %w", lang, err)
		}
		out = append(out, c)
	}
	return out, nil
}

// parseTranslation reads one catalog of translations; lang is the
// language it is given under, when it does not name its own.
func parseTranslation(raw json.RawMessage, lang string) (*Catalog, error) {
	var jc jsonCatalog
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&jc); err != nil {
		return nil, fmt.Errorf(`not a catalog, which is {"messages": {"Key": "translation"}, "plurals": {"Key": {"other": "translation"}}}: %w`, err)
	}
	switch {
	case jc.Lang == "":
		jc.Lang = lang
	case lang != "" && !sameLang(lang, jc.Lang):
		return nil, fmt.Errorf("its lang is %q", jc.Lang)
	}
	if jc.Lang == "" {
		return nil, errors.New(`it has no "lang"`)
	}
	for _, k := range sortedKeys(jc.Plurals) {
		for _, name := range sortedKeys(jc.Plurals[k]) {
			if !slices.Contains(FormNames, name) {
				return nil, fmt.Errorf("plural %q has a form %q; the forms are %s", k, name, strings.Join(FormNames, ", "))
			}
		}
	}
	return &Catalog{Lang: jc.Lang, Messages: jc.Messages, Plurals: jc.Plurals}, nil
}

// sameLang compares two language tags as the i18n package does, without
// regard to case or to _ and -.
func sameLang(a, b string) bool {
	norm := func(s string) string { return strings.ReplaceAll(strings.ToLower(s), "_", "-") }
	return norm(a) == norm(b)
}

// Merged is what merging translations into the catalogs of their
// language comes to.
type Merged struct {
	// Found is whether the sources have a catalog of the language.
	Found bool
	// Changes are what to write, a Change for each catalog that gets a
	// translation.
	Changes []*Change
	// Unknown are the keys left out, being no message of the sources
	// nor in a catalog already, a plural one prefixed "plural ".
	Unknown []string
	// Same counts the translations the catalogs have as given.
	Same int
}

// Merge sorts the translations of tr into the catalogs of s that are of
// its language, for Write: a translation goes to the catalog that has
// its key, and one no catalog has, to the first. A translation that is
// empty is no translation, and a plural message's forms are laid over
// the ones its catalog has. A key the sources pass as no message, of
// the kind it is given as, is left out, unless a catalog has it.
func Merge(s *Sources, tr *Catalog) Merged {
	var m Merged
	var cats []*Catalog
	for _, c := range s.Catalogs {
		if c.Err == nil && sameLang(c.Lang, tr.Lang) {
			cats = append(cats, c)
		}
	}
	if m.Found = len(cats) > 0; !m.Found {
		return m
	}
	changes := map[*Catalog]*Change{}
	change := func(c *Catalog) *Change {
		ch := changes[c]
		if ch == nil {
			ch = &Change{Catalog: c, Messages: map[string]string{}, Plurals: map[string]Forms{}}
			changes[c] = ch
			m.Changes = append(m.Changes, ch)
		}
		return ch
	}
	// target is the catalog a key's translation goes to.
	target := func(has func(*Catalog) bool, message bool) *Catalog {
		for _, c := range cats {
			if has(c) {
				return c
			}
		}
		if message {
			return cats[0]
		}
		return nil
	}
	for _, k := range sortedKeys(tr.Messages) {
		v := tr.Messages[k]
		if v == "" {
			continue
		}
		c := target(func(c *Catalog) bool { _, ok := c.Messages[k]; return ok }, s.Messages[k] != nil)
		switch {
		case c == nil:
			m.Unknown = append(m.Unknown, k)
		case c.Messages[k] == v && !c.dynamic[k]:
			m.Same++
		default:
			change(c).Messages[k] = v
		}
	}
	for _, k := range sortedKeys(tr.Plurals) {
		given := Forms{}
		for name, v := range tr.Plurals[k] {
			if v != "" {
				given[name] = v
			}
		}
		if len(given) == 0 {
			continue
		}
		c := target(func(c *Catalog) bool { _, ok := c.Plurals[k]; return ok }, s.Plurals[k] != nil)
		if c == nil {
			m.Unknown = append(m.Unknown, "plural "+k)
			continue
		}
		forms := Forms{}
		for name, v := range c.Plurals[k] {
			if v != "" {
				forms[name] = v
			}
		}
		before := maps.Clone(forms)
		maps.Copy(forms, given)
		if maps.Equal(before, forms) && !c.dynamicPlural[k] {
			m.Same++
			continue
		}
		change(c).Plurals[k] = forms
	}
	return m
}
