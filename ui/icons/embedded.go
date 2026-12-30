package icons

import (
	"fmt"
	"io/fs"
	"sync"
	"sync/atomic"
)

const numBuiltinRoles = 23

func builtinRoleIndex(role Role) int {
	switch role {
	case Check:
		return 0
	case Close:
		return 1
	case ChevronDown:
		return 2
	case ChevronUp:
		return 3
	case ChevronLeft:
		return 4
	case ChevronRight:
		return 5
	case Search:
		return 6
	case Alert:
		return 7
	case Info:
		return 8
	case Plus:
		return 9
	case Minus:
		return 10
	case Download:
		return 11
	case File:
		return 12
	case Sun:
		return 13
	case Moon:
		return 14
	case Grip:
		return 15
	case Loader:
		return 16
	case Undo:
		return 17
	case Redo:
		return 18
	case MoreHorizontal:
		return 19
	case Copy:
		return 20
	case ArrowDown:
		return 21
	case PanelLeft:
		return 22
	default:
		return -1
	}
}

// EmbeddedSet is a lazy-loaded, concurrency-safe icon library backed by an
// fs.FS of SVG files under "svg/<name>.svg" and a mapping from semantic Roles
// to SVG base names. It implements Set.
type EmbeddedSet struct {
	name       string
	files      fs.FS
	assets     sync.Map
	loadMu     sync.Mutex
	roleNames  [numBuiltinRoles]string
	roleCache  [numBuiltinRoles]atomic.Pointer[SVG]
	extraRoles map[Role]string
}

// NewEmbeddedSet returns an EmbeddedSet that loads SVG files from
// "svg/<name>.svg" in files and resolves semantic roles via roles.
// name identifies the set in errors returned by Asset.
func NewEmbeddedSet(name string, files fs.FS, roles map[Role]string) *EmbeddedSet {
	s := &EmbeddedSet{
		name:  name,
		files: files,
	}
	for role, fileName := range roles {
		if idx := builtinRoleIndex(role); idx >= 0 {
			s.roleNames[idx] = fileName
		} else {
			if s.extraRoles == nil {
				s.extraRoles = make(map[Role]string)
			}
			s.extraRoles[role] = fileName
		}
	}
	return s
}

// Asset loads a named SVG once. Names omit the .svg suffix (for example "x").
func (s *EmbeddedSet) Asset(name string) (*SVG, error) {
	if a, ok := s.assets.Load(name); ok {
		return a.(*SVG), nil
	}
	s.loadMu.Lock()
	defer s.loadMu.Unlock()
	if a, ok := s.assets.Load(name); ok {
		return a.(*SVG), nil
	}
	a, err := Load(s.files, "svg/"+name+".svg")
	if err != nil {
		return nil, fmt.Errorf("%s %q: %w", s.name, name, err)
	}
	s.assets.Store(name, a)
	return a, nil
}

// Icon creates a widget for a named bundled icon. Unknown names panic; use
// Asset when the name comes from external input and an error is preferable.
func (s *EmbeddedSet) Icon(name string) *Widget {
	a, err := s.Asset(name)
	if err != nil {
		panic(err)
	}
	return New(a)
}

// Resolve implements Set for semantic roles mapped in s. Unknown roles return nil.
func (s *EmbeddedSet) Resolve(role Role) *SVG {
	if idx := builtinRoleIndex(role); idx >= 0 {
		if a := s.roleCache[idx].Load(); a != nil {
			return a
		}
		name := s.roleNames[idx]
		if name == "" {
			return nil
		}
		a, err := s.Asset(name)
		if err != nil {
			panic(err)
		}
		s.roleCache[idx].Store(a)
		return a
	}
	if name, ok := s.extraRoles[role]; ok && name != "" {
		a, err := s.Asset(name)
		if err != nil {
			panic(err)
		}
		return a
	}
	return nil
}
