package router

import (
	"fmt"
	"maps"
	"regexp"
	"strings"
	"testing"

	"github.com/ironpark/homun"
	"github.com/ironpark/homun/gen"
)

// matchCase is a set of compiled patterns, the order the router holds them
// in, and a decoded path to resolve.
type matchCase struct {
	patterns [][]seg
	order    []int // registration order, a permutation of patterns' indices
	path     []string
	prefix   bool // match sections, which never end in a catch-all
}

func (c matchCase) String() string {
	ps := make([]string, len(c.patterns))
	for i, p := range c.patterns {
		ps[i] = patternString(p)
	}
	return fmt.Sprintf("patterns=%v order=%v path=%q prefix=%v", ps, c.order, c.path, c.prefix)
}

type matchResult struct {
	index  int // into patterns; -1 for no match
	params map[string]string
}

// The statics and path segments share a small alphabet, so patterns compete
// for most paths. A decoded segment may hold a slash, from an escaped %2F,
// which no parameter or catch-all matches.
var matchWords = []string{"a", "b", "a/b"}

func genMatchCase() homun.Gen[matchCase] {
	return homun.Custom(func(s *homun.Source) matchCase {
		c := matchCase{prefix: s.Draw(gen.Bool())}
		c.path = s.Draw(gen.SliceOf(gen.OneOf(matchWords...), 0, 4))
		// Patterns mostly follow the path, so that several of them match it
		// and the choice between them is what is tested.
		pattern := homun.Custom(func(s *homun.Source) []seg {
			n := s.Draw(gen.IntRange(0, len(c.path)+1))
			p := make([]seg, n)
			for i := range p {
				kind := segKind(s.Draw(gen.IntRange(0, 2)))
				if kind == segCatchAll && (c.prefix || i != n-1) {
					kind = segParam
				}
				switch {
				case kind != segStatic:
					p[i] = seg{kind, fmt.Sprintf("p%d", i)}
				case i < len(c.path) && !strings.Contains(c.path[i], "/") && s.Draw(gen.Bool()):
					p[i] = seg{segStatic, c.path[i]}
				default:
					p[i] = seg{segStatic, s.Draw(gen.OneOf(matchWords[:2]...))}
				}
			}
			return p
		})
		// The compiler rejects two leaves, or two sections, with one signature.
		c.patterns = s.Draw(gen.UniqueSliceBy(pattern, 1, 8, signature))
		identity := make([]int, len(c.patterns))
		for i := range identity {
			identity[i] = i
		}
		c.order = s.Draw(gen.Permutation(identity))
		return c
	})
}

// referenceMatch resolves c without matchSegs or moreSpecific: each pattern
// becomes a regular expression over the path, and the winner is the
// matching pattern whose kinds, read left to right with the end of the
// pattern ranked last, sort first.
func referenceMatch(c matchCase) (matchResult, error) {
	// A slash inside a decoded segment is spelled as NUL, so "/" in the
	// joined path always separates segments.
	path := ""
	for _, v := range c.path {
		path += "/" + strings.ReplaceAll(v, "/", "\x00")
	}
	best := matchResult{index: -1}
	bestKey := ""
	for i, p := range c.patterns {
		var expr, key strings.Builder
		var names []string
		expr.WriteString(`\A`)
		for _, sg := range p {
			key.WriteByte('0' + byte(sg.kind))
			switch sg.kind {
			case segStatic:
				expr.WriteString("/" + regexp.QuoteMeta(sg.text))
			case segParam:
				expr.WriteString(`/([^/\x00]+)`)
				names = append(names, sg.text)
			case segCatchAll:
				expr.WriteString(`/([^/\x00]+(?:/[^/\x00]+)*)`)
				names = append(names, sg.text)
			}
		}
		key.WriteByte('9')
		if c.prefix {
			expr.WriteString(`(?:/|\z)`)
		} else {
			expr.WriteString(`\z`)
		}
		m := regexp.MustCompile(expr.String()).FindStringSubmatch(path)
		if m == nil {
			continue
		}
		if best.index >= 0 && key.String() == bestKey {
			return matchResult{}, fmt.Errorf("%s and %s tie", patternString(c.patterns[best.index]), patternString(p))
		}
		if best.index < 0 || key.String() < bestKey {
			params := map[string]string{}
			for j, name := range names {
				params[name] = m[j+1]
			}
			best, bestKey = matchResult{i, params}, key.String()
		}
	}
	return best, nil
}

func routerMatch(c matchCase) (matchResult, error) {
	routes := make([]*route, len(c.order))
	index := map[*route]int{}
	for i, j := range c.order {
		routes[i] = &route{pattern: c.patterns[j]}
		index[routes[i]] = j
	}
	rt, params := bestMatch(routes, c.path, c.prefix)
	if rt == nil {
		return matchResult{index: -1}, nil
	}
	return matchResult{index[rt], params}, nil
}

var bestMatchDiff = homun.DiffSpec[matchCase, matchResult]{
	Gen:       genMatchCase(),
	Reference: referenceMatch,
	Candidate: routerMatch,
	Equal: func(ref, cand matchResult) bool {
		return ref.index == cand.index && maps.Equal(ref.params, cand.params)
	},
}

// The most specific route wins whatever order the routes were registered
// in, and its parameters are the path's own segments.
func TestBestMatchDifferential(t *testing.T) {
	homun.CheckDiff(t, bestMatchDiff, homun.WithChecks(1000))
}

func FuzzBestMatchDifferential(f *testing.F) {
	homun.Fuzz(f, homun.DiffProperty(bestMatchDiff))
}
