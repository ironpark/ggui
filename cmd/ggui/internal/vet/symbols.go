package vet

import "slices"

// FallbackSymbols returns every hardcoded exported package-level symbol
// referenced by untyped AST fallback allowlists across all vet analyzers,
// keyed by full Go import path (e.g. "github.com/ironpark/ggui/ui") with
// deduplicated, sorted symbol names.
//
// Intended for contract tests verifying that fallback lists stay in sync with
// the root ggui packages.
func FallbackSymbols() map[string][]string {
	sets := map[string]map[string]bool{
		pkgPathGGUI:     {},
		pkgPathWidget:   {},
		pkgPathUI:       {},
		pkgPathTheme:    {},
		pkgPathI18n:     {},
		pkgPathLayout:   {},
		pkgPathReactive: {},
	}
	addKeys := func(pkg string, names ...string) {
		for _, n := range names {
			sets[pkg][n] = true
		}
	}
	addBoolMap := func(pkg string, m map[string]bool) {
		for k := range m {
			sets[pkg][k] = true
		}
	}
	addSpecMap := func(pkg string, m map[string]childArgSpec) {
		for k := range m {
			sets[pkg][k] = true
		}
	}
	addFluentMap := func(pkg string, m map[string]fluentKind) {
		for k := range m {
			sets[pkg][k] = true
		}
	}

	// github.com/ironpark/ggui
	addBoolMap(pkgPathGGUI, ctxEscapeCaps)
	addBoolMap(pkgPathGGUI, sourceFmtCaps)
	addBoolMap(pkgPathGGUI, reactiveWrappers)
	addBoolMap(pkgPathGGUI, gguiPostReceiverTypes)
	addBoolMap(pkgPathGGUI, gguiWritableTypes)
	addBoolMap(pkgPathGGUI, untrackedGGUIBuilders)
	addBoolMap(pkgPathGGUI, mountedGGUIBuilders)
	addBoolMap(pkgPathGGUI, gguiWidgetConstructors)
	addBoolMap(pkgPathGGUI, constraintsConstructors)
	addSpecMap(pkgPathGGUI, transparentGGUIProxies)
	addKeys(pkgPathGGUI,
		"Canvas", "Widget", "Env", "Constraints", "Overlay",
		"IfWidget", "AwaitWidget", "ProxyWidget", "EnvProxyWidget",
		"Sprintf",
		// Reactive combinators inferred in sourcefmt.go:
		"State", "Const", "Debounced", "Draft", "Distinct",
		"Tween", "TweenOf", "TweenWith", "TweenOfWith",
		"Spring", "SpringOf", "SpringWith", "SpringOfWith",
		"Derived", "NewLift", "Bind", "Map", "Combine", "Combine3", "Combine4", "Select",
		"And", "Or", "Not", "Equal", "NotEqual", "HasKey", "IsEmpty", "NonEmpty", "Len",
	)

	// github.com/ironpark/ggui/internal/reactive
	addKeys(pkgPathReactive, "Untrack")

	// github.com/ironpark/ggui/widget
	addBoolMap(pkgPathWidget, widgetConstructors)
	addBoolMap(pkgPathWidget, flowRoleConstructors)
	addBoolMap(pkgPathWidget, untrackedWidgetBuilders)
	addBoolMap(pkgPathWidget, mountedWidgetBuilders)
	addSpecMap(pkgPathWidget, nonFlowWidgetContainers)
	addSpecMap(pkgPathWidget, transparentWidgetProxies)
	addKeys(pkgPathWidget, "FlexItem", "StackWidget", "RowWidget", "ColumnWidget", "Textf")

	// github.com/ironpark/ggui/ui
	addBoolMap(pkgPathUI, uiConstructors)
	addBoolMap(pkgPathUI, uiFmtFuncs)
	addBoolMap(pkgPathUI, untrackedUIBuilders)
	addBoolMap(pkgPathUI, mountedUIBuilders)
	addFluentMap(pkgPathUI, uiEntryTypes)
	addFluentMap(pkgPathUI, uiEntryConstructors)
	addSpecMap(pkgPathUI, nonFlowUIContainers)
	addSpecMap(pkgPathUI, transparentUIProxies)
	for ctor, concrete := range unnamedUIConstructors {
		addKeys(pkgPathUI, ctor, concrete)
	}
	addKeys(pkgPathUI, "Field", "FieldCard", "FormLabel", "FormLabelWidget")

	// github.com/ironpark/ggui/ui/theme
	addBoolMap(pkgPathTheme, themeConstructors)
	addSpecMap(pkgPathTheme, transparentThemeProxies)
	addKeys(pkgPathTheme, "Theme", "Tokens", "Preset", "Config")

	// github.com/ironpark/ggui/i18n
	addBoolMap(pkgPathI18n, i18nMessageConstructors)
	addSpecMap(pkgPathI18n, transparentI18nProxies)
	addKeys(pkgPathI18n, "Message")

	// github.com/ironpark/ggui/layout
	addBoolMap(pkgPathLayout, constraintsConstructors)
	addKeys(pkgPathLayout, "Constraints")

	out := make(map[string][]string, len(sets))
	for pkg, set := range sets {
		names := make([]string, 0, len(set))
		for n := range set {
			names = append(names, n)
		}
		slices.Sort(names)
		out[pkg] = names
	}
	return out
}

// FallbackMethods returns hardcoded receiver-specific method names referenced
// by vet fallback allowlists, keyed by Go import path -> receiver type name ->
// sorted method names.
func FallbackMethods() map[string]map[string][]string {
	sortedBoolKeys := func(m map[string]bool) []string {
		out := make([]string, 0, len(m))
		for k := range m {
			out = append(out, k)
		}
		slices.Sort(out)
		return out
	}
	sortedSpecKeys := func(m map[string]childArgSpec) []string {
		out := make([]string, 0, len(m))
		for k := range m {
			out = append(out, k)
		}
		slices.Sort(out)
		return out
	}

	return map[string]map[string][]string{
		pkgPathGGUI: {
			"App":         {"OpenWindow", "Post"},
			"AwaitWidget": {"Catch", "Pending", "Then"},
			"Env":         sortedBoolKeys(envFluentMethods),
			"IfWidget":    {"Else", "ElseIf"},
			"NativeLease": {"Post"},
			"Port":        {"Post"},
			"Probe":       {"Post"},
			"UI":          {"Peek", "Post"},
			"Window":      {"Post"},
		},
		pkgPathWidget: {
			"StackWidget": sortedSpecKeys(nonFlowStackMethods),
		},
		pkgPathUI: {
			"FormLabelWidget": {"For"},
			"ToastEntry":      {"Overlay", "Show"},
		},
		pkgPathTheme: {
			"Config": {"Dark", "For", "Light"},
			"Preset": {"Dark", "For", "Light"},
			"Theme":  sortedBoolKeys(themeFluentMethods),
		},
		pkgPathI18n: {
			"Message": {"Context"},
		},
		pkgPathLayout: {
			"Constraints": sortedBoolKeys(constraintsFluentMethods),
		},
	}
}
