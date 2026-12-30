package gen

import (
	"bytes"
	"fmt"
	"go/format"
	"slices"
	"strings"
	"unicode"
)

const (
	defaultGGUIImport     = "github.com/ironpark/ggui"
	defaultPropertyImport = "github.com/ironpark/ggui/property"
)

func emitPackage(pkg *packageSpec) ([]byte, error) {
	if len(pkg.Types) == 0 {
		return nil, nil
	}

	// Deterministic ordering by source filename, then declaration position, then name.
	types := slices.Clone(pkg.Types)
	slices.SortFunc(types, func(a, b typeSpec) int {
		if a.SourceFile != b.SourceFile {
			return strings.Compare(a.SourceFile, b.SourceFile)
		}
		if a.DeclPos != b.DeclPos {
			return int(a.DeclPos - b.DeclPos)
		}
		return strings.Compare(a.Name, b.Name)
	})

	var body bytes.Buffer
	neededPkgs := make(map[string]bool)
	needsNilSourceHelper := false

	emitted := 0
	for _, ts := range types {
		before := body.Len()
		if emitted > 0 {
			body.WriteString("\n")
		}
		if ts.FieldsGen != nil {
			emitFields(&body, pkg.PkgName, ts, neededPkgs, &needsNilSourceHelper)
		} else {
			emitType(&body, ts, neededPkgs, &needsNilSourceHelper)
		}
		if body.Len() > before+(func() int {
			if emitted > 0 {
				return 1
			}
			return 0
		}()) {
			emitted++
		} else if emitted > 0 {
			body.Truncate(before)
		}
	}
	if emitted == 0 {
		return nil, nil
	}

	// Resolve imports needed by generated code.
	imports, reflectIdent := resolveImports(pkg, neededPkgs, needsNilSourceHelper)
	if needsNilSourceHelper {
		emitNilSourceHelper(&body, reflectIdent)
	}

	var out bytes.Buffer
	out.WriteString(generatedHeader)
	out.WriteString("\n\n")
	fmt.Fprintf(&out, "package %s\n", pkg.PkgName)

	if len(imports) > 0 {
		out.WriteString("\nimport (\n")
		var stdlib, external []importInfo
		for _, imp := range imports {
			if isStdlibImport(imp.Path) {
				stdlib = append(stdlib, imp)
			} else {
				external = append(external, imp)
			}
		}
		writeImportGroup := func(group []importInfo) {
			for _, imp := range group {
				if imp.Alias != "" {
					fmt.Fprintf(&out, "\t%s %q\n", imp.Alias, imp.Path)
				} else {
					fmt.Fprintf(&out, "\t%q\n", imp.Path)
				}
			}
		}
		writeImportGroup(stdlib)
		if len(stdlib) > 0 && len(external) > 0 {
			out.WriteString("\n")
		}
		writeImportGroup(external)
		out.WriteString(")\n")
	}

	out.WriteString("\n")
	out.Write(body.Bytes())

	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format generated code for package %s: %w\n%s", pkg.PkgName, err, out.String())
	}
	return formatted, nil
}

func emitType(buf *bytes.Buffer, ts typeSpec, neededPkgs map[string]bool, needsNilSourceHelper *bool) {
	for _, decl := range ts.ParamDecls {
		collectPkgRefs(decl, neededPkgs)
	}

	recvType := ts.Name + ts.TypeArgs
	recvExpr := recvType
	if ts.Receiver == receiverPointer {
		recvType = "*" + recvType
		recvExpr = "(" + recvType + ")"
	}
	r := ts.RecvName

	type methodSig struct {
		name   string
		params []string
	}
	var allMethods []methodSig

	for _, p := range ts.Props {
		collectPkgRefs(p.TypeExpr, neededPkgs)

		// Generate literal setter X(v T) W.
		fmt.Fprintf(buf, "// %s sets the %s property on %s.\n", p.Name, p.Name, ts.Name)
		fmt.Fprintf(buf, "func (%s %s) %s(v %s) %s {\n", r, recvType, p.Name, p.TypeExpr, recvType)
		switch p.Storage {
		case storageValue:
			fmt.Fprintf(buf, "\t%s.%s = v\n", r, p.Field)
		case storageDual:
			fmt.Fprintf(buf, "\t%s.%s = v\n", r, p.Field)
			fmt.Fprintf(buf, "\t%s.%s = nil\n", r, p.SrcField)
		case storageSource:
			collectPkgRefs(ts.ConstFunc, neededPkgs)
			fmt.Fprintf(buf, "\t%s.%s = %s(v)\n", r, p.Field, ts.ConstFunc)
		case storageProp:
			if ts.OwnerField != "" {
				neededPkgs["property"] = true
				fmt.Fprintf(buf, "\tproperty.Set(&%s.%s, &%s.%s, v)\n", r, ts.OwnerField, r, p.Field)
			} else {
				fmt.Fprintf(buf, "\t%s.%s.Set(v)\n", r, p.Field)
			}
		}
		fmt.Fprintf(buf, "\treturn %s\n", r)
		buf.WriteString("}\n\n")
		allMethods = append(allMethods, methodSig{name: p.Name, params: []string{p.TypeExpr}})

		// Generate symmetric reactive setter BindX(src ggui.Source[T]) W.
		if p.Bind {
			srcType := fmt.Sprintf("%s[%s]", ts.SourceType, p.TypeExpr)
			collectPkgRefs(srcType, neededPkgs)

			bindName := "Bind" + p.Name
			fmt.Fprintf(buf, "// %s binds the %s property on %s to src.\n", bindName, p.Name, ts.Name)
			fmt.Fprintf(buf, "func (%s %s) %s(src %s) %s {\n", r, recvType, bindName, srcType, recvType)
			switch p.Storage {
			case storageDual:
				*needsNilSourceHelper = true
				fmt.Fprintf(buf, "\tif _gguigenNilSource(src) {\n")
				fmt.Fprintf(buf, "\t\tpanic(\"ggui: %s.%s: nil source\")\n", ts.Name, bindName)
				fmt.Fprintf(buf, "\t}\n")
				fmt.Fprintf(buf, "\t%s.%s = src\n", r, p.SrcField)
			case storageSource:
				*needsNilSourceHelper = true
				fmt.Fprintf(buf, "\tif _gguigenNilSource(src) {\n")
				fmt.Fprintf(buf, "\t\tpanic(\"ggui: %s.%s: nil source\")\n", ts.Name, bindName)
				fmt.Fprintf(buf, "\t}\n")
				fmt.Fprintf(buf, "\t%s.%s = src\n", r, p.Field)
			case storageProp:
				if ts.OwnerField != "" {
					neededPkgs["property"] = true
					fmt.Fprintf(buf, "\tproperty.Bind(&%s.%s, &%s.%s, src, %q)\n", r, ts.OwnerField, r, p.Field, ts.Name+"."+bindName)
				} else {
					fmt.Fprintf(buf, "\t%s.%s.Bind(src, %q)\n", r, p.Field, ts.Name+"."+bindName)
				}
			default:
				*needsNilSourceHelper = true
				fmt.Fprintf(buf, "\tif _gguigenNilSource(src) {\n")
				fmt.Fprintf(buf, "\t\tpanic(\"ggui: %s.%s: nil source\")\n", ts.Name, bindName)
				fmt.Fprintf(buf, "\t}\n")
				fmt.Fprintf(buf, "\t%s.%s = src\n", r, p.Field)
			}
			fmt.Fprintf(buf, "\treturn %s\n", r)
			buf.WriteString("}\n\n")
			allMethods = append(allMethods, methodSig{name: bindName, params: []string{srcType}})
		}
	}

	// Include hand-written fluent methods registered with //gguigen:assert.
	for _, a := range ts.Asserts {
		for _, pt := range a.ParamTypes {
			collectPkgRefs(pt, neededPkgs)
		}
		allMethods = append(allMethods, methodSig{name: a.Method, params: a.ParamTypes})
	}

	if len(allMethods) == 0 {
		return
	}

	// Emit compile-time fluent[W] interface and exact method-expression assertions.
	ifaceName := "fluent" + ts.Name
	selfParam := "W"
	for slices.Contains(ts.ParamNames, selfParam) {
		selfParam = "_" + selfParam
	}
	ifaceParamDecls := []string{selfParam + " any"}
	ifaceTypeArgs := []string{recvType}
	ifaceParamDecls = append(ifaceParamDecls, ts.ParamDecls...)
	ifaceTypeArgs = append(ifaceTypeArgs, ts.ParamNames...)

	fmt.Fprintf(buf, "// %s enforces at compile time that every fluent setter on %s\n", ifaceName, ts.Name)
	fmt.Fprintf(buf, "// returns its exact concrete receiver type (preventing U-4 return-type degradation).\n")
	fmt.Fprintf(buf, "type %s[%s] interface {\n", ifaceName, strings.Join(ifaceParamDecls, ", "))
	for _, m := range allMethods {
		fmt.Fprintf(buf, "\t%s(%s) %s\n", m.name, strings.Join(m.params, ", "), selfParam)
	}
	buf.WriteString("}\n\n")

	zeroVal := recvType + "{}"
	if ts.Receiver == receiverPointer {
		zeroVal = "(" + recvType + ")(nil)"
	}

	if ts.TypeParams == "" {
		fmt.Fprintf(buf, "var _ %s[%s] = %s\n\n", ifaceName, strings.Join(ifaceTypeArgs, ", "), zeroVal)
		buf.WriteString("var (\n")
		for _, m := range allMethods {
			sigParams := append([]string{recvType}, m.params...)
			fmt.Fprintf(buf, "\t_ func(%s) %s = %s.%s\n", strings.Join(sigParams, ", "), recvType, recvExpr, m.name)
		}
		buf.WriteString(")\n")
	} else {
		// Generic types cannot use package-level vars with type parameters;
		// emit a generic assertion function that the compiler type-checks.
		fmt.Fprintf(buf, "func _fluentAssert%s%s() {\n", ts.Name, ts.TypeParams)
		fmt.Fprintf(buf, "\tvar _ %s[%s] = %s\n", ifaceName, strings.Join(ifaceTypeArgs, ", "), zeroVal)
		for _, m := range allMethods {
			sigParams := append([]string{recvType}, m.params...)
			fmt.Fprintf(buf, "\tvar _ func(%s) %s = %s.%s\n", strings.Join(sigParams, ", "), recvType, recvExpr, m.name)
		}
		buf.WriteString("}\n")
	}
}

func emitFields(buf *bytes.Buffer, pkgName string, ts typeSpec, neededPkgs map[string]bool, needsNilSourceHelper *bool) {
	fg := ts.FieldsGen
	if fg == nil || len(fg.Fields) == 0 {
		return
	}
	for _, decl := range ts.ParamDecls {
		collectPkgRefs(decl, neededPkgs)
	}
	for _, f := range fg.Fields {
		collectPkgRefs(f.TypeExpr, neededPkgs)
	}

	gguiPrefix := "ggui."
	if pkgName == "ggui" {
		gguiPrefix = ""
	}
	markGGUI := func() {
		if gguiPrefix != "" {
			neededPkgs["ggui"] = true
		}
	}

	fullType := ts.Name + ts.TypeArgs
	exported := isExportedIdent(ts.Name)
	ctorName := func(suffix string) string {
		if exported {
			return "New" + ts.Name + suffix
		}
		return "new" + upperFirst(ts.Name) + suffix
	}

	sParam := safeParamName("s", neededPkgs)
	vParam := safeParamName("v", neededPkgs)
	pParam := safeParamName("p", neededPkgs)

	blocks := 0
	sep := func() {
		if blocks > 0 {
			buf.WriteString("\n")
		}
		blocks++
	}

	// 1. Get: zero-boilerplate field accessors for Map, Table, and EachKeyed.
	getName := ts.Name + "Get"
	if fg.Modes.Get {
		sep()
		if ts.TypeParams == "" {
			fmt.Fprintf(buf, "// %s provides field accessors for %s.\n", getName, ts.Name)
			fmt.Fprintf(buf, "var %s = struct {\n", getName)
			for _, f := range fg.Fields {
				fmt.Fprintf(buf, "\t%s func(%s) %s\n", f.Name, fullType, f.TypeExpr)
			}
			buf.WriteString("}{\n")
			for _, f := range fg.Fields {
				fmt.Fprintf(buf, "\t%s: func(%s %s) %s { return %s.%s },\n", f.Name, vParam, fullType, f.TypeExpr, vParam, f.Name)
			}
			buf.WriteString("}\n")
		} else {
			fmt.Fprintf(buf, "// %s returns field accessors for %s.\n", getName, ts.Name)
			fmt.Fprintf(buf, "func %s%s() struct {\n", getName, ts.TypeParams)
			for _, f := range fg.Fields {
				fmt.Fprintf(buf, "\t%s func(%s) %s\n", f.Name, fullType, f.TypeExpr)
			}
			buf.WriteString("} {\n")
			buf.WriteString("\treturn struct {\n")
			for _, f := range fg.Fields {
				fmt.Fprintf(buf, "\t\t%s func(%s) %s\n", f.Name, fullType, f.TypeExpr)
			}
			buf.WriteString("\t}{\n")
			for _, f := range fg.Fields {
				fmt.Fprintf(buf, "\t\t%s: func(%s %s) %s { return %s.%s },\n", f.Name, vParam, fullType, f.TypeExpr, vParam, f.Name)
			}
			buf.WriteString("\t}\n")
			buf.WriteString("}\n")
		}
	}

	// Eligible fields for two-way bindings (exclude readonly and shallow/reference types unless explicitly opted in).
	var mutableFields []structFieldSpec
	for _, f := range fg.Fields {
		if f.ReadOnly {
			continue
		}
		if f.IsRefType && !f.Shallow {
			continue
		}
		mutableFields = append(mutableFields, f)
	}

	// 2. Lens: reusable StateValue[T] field lenses with shared BindingKey identity.
	if fg.Modes.Lens && len(mutableFields) > 0 {
		markGGUI()
		sep()
		fieldsType := ts.Name + "Fields"
		fieldsCtor := ctorName("Fields")
		fmt.Fprintf(buf, "// %s holds reusable two-way field lenses bound to a %sStateValue[%s].\n", fieldsType, gguiPrefix, fullType)
		fmt.Fprintf(buf, "type %s%s struct {\n", fieldsType, ts.TypeParams)
		for _, f := range mutableFields {
			fmt.Fprintf(buf, "\t%s *%sLens[%s]\n", f.Name, gguiPrefix, f.TypeExpr)
		}
		buf.WriteString("}\n\n")
		fmt.Fprintf(buf, "// %s binds reusable field lenses to %s.\n", fieldsCtor, sParam)
		fmt.Fprintf(buf, "func %s%s(%s *%sStateValue[%s]) %s%s {\n", fieldsCtor, ts.TypeParams, sParam, gguiPrefix, fullType, fieldsType, ts.TypeArgs)
		fmt.Fprintf(buf, "\tif %s == nil {\n", sParam)
		fmt.Fprintf(buf, "\t\tpanic(\"ggui: %s requires a non-nil StateValue\")\n", fieldsCtor)
		fmt.Fprintf(buf, "\t}\n")
		fmt.Fprintf(buf, "\treturn %s%s{\n", fieldsType, ts.TypeArgs)
		for _, f := range mutableFields {
			fmt.Fprintf(buf, "\t\t%s: %s.Field(func(%s *%s) *%s { return &%s.%s }),\n", f.Name, sParam, pParam, fullType, f.TypeExpr, pParam, f.Name)
		}
		buf.WriteString("\t}\n")
		buf.WriteString("}\n")
	}

	// 3. Read: read-only derived field sources from any Readable[T].
	if fg.Modes.Read {
		markGGUI()
		*needsNilSourceHelper = true
		sep()
		readType := ts.Name + "Read"
		readCtor := ctorName("Read")
		fmt.Fprintf(buf, "// %s holds read-only field sources derived from a %sReadable[%s].\n", readType, gguiPrefix, fullType)
		fmt.Fprintf(buf, "type %s%s struct {\n", readType, ts.TypeParams)
		for _, f := range fg.Fields {
			fmt.Fprintf(buf, "\t%s *%sDerivedValue[%s]\n", f.Name, gguiPrefix, f.TypeExpr)
		}
		buf.WriteString("}\n\n")
		fmt.Fprintf(buf, "// %s derives read-only field sources from %s.\n", readCtor, sParam)
		fmt.Fprintf(buf, "func %s%s(%s %sReadable[%s]) %s%s {\n", readCtor, ts.TypeParams, sParam, gguiPrefix, fullType, readType, ts.TypeArgs)
		fmt.Fprintf(buf, "\tif _gguigenNilSource(%s) {\n", sParam)
		fmt.Fprintf(buf, "\t\tpanic(\"ggui: %s requires a non-nil Readable\")\n", readCtor)
		fmt.Fprintf(buf, "\t}\n")
		fmt.Fprintf(buf, "\treturn %s%s{\n", readType, ts.TypeArgs)
		for _, f := range fg.Fields {
			if fg.Modes.Get && ts.TypeParams == "" {
				fmt.Fprintf(buf, "\t\t%s: %sMap(%s, %s.%s),\n", f.Name, gguiPrefix, sParam, getName, f.Name)
			} else {
				fmt.Fprintf(buf, "\t\t%s: %sMap(%s, func(%s %s) %s { return %s.%s }),\n", f.Name, gguiPrefix, sParam, vParam, fullType, f.TypeExpr, vParam, f.Name)
			}
		}
		buf.WriteString("\t}\n")
		buf.WriteString("}\n")
	}

	// 4. Store: two-way SelectBind bindings onto fields of a Store[T].
	if fg.Modes.Store && len(mutableFields) > 0 {
		markGGUI()
		sep()
		storeType := ts.Name + "StoreFields"
		storeCtor := ctorName("StoreFields")
		fmt.Fprintf(buf, "// %s holds two-way field bindings onto a %sStore[%s].\n", storeType, gguiPrefix, fullType)
		fmt.Fprintf(buf, "type %s%s struct {\n", storeType, ts.TypeParams)
		for _, f := range mutableFields {
			fmt.Fprintf(buf, "\t%s %sBinding[%s]\n", f.Name, gguiPrefix, f.TypeExpr)
		}
		buf.WriteString("}\n\n")
		fmt.Fprintf(buf, "// %s binds fields of %s for two-way controls.\n", storeCtor, sParam)
		fmt.Fprintf(buf, "func %s%s(%s *%sStore[%s]) %s%s {\n", storeCtor, ts.TypeParams, sParam, gguiPrefix, fullType, storeType, ts.TypeArgs)
		fmt.Fprintf(buf, "\tif %s == nil {\n", sParam)
		fmt.Fprintf(buf, "\t\tpanic(\"ggui: %s requires a non-nil Store\")\n", storeCtor)
		fmt.Fprintf(buf, "\t}\n")
		fmt.Fprintf(buf, "\treturn %s%s{\n", storeType, ts.TypeArgs)
		for _, f := range mutableFields {
			fmt.Fprintf(buf, "\t\t%s: %sSelectBind(%s, func(%s *%s) %s { return %s.%s }, func(%s *%s, %s %s) { %s.%s = %s }),\n",
				f.Name, gguiPrefix, sParam,
				pParam, fullType, f.TypeExpr, pParam, f.Name,
				pParam, fullType, vParam, f.TypeExpr, pParam, f.Name, vParam)
		}
		buf.WriteString("\t}\n")
		buf.WriteString("}\n")
	}
}

func safeParamName(base string, used map[string]bool) string {
	name := base
	for used[name] {
		name = "_" + name
	}
	return name
}

func emitNilSourceHelper(buf *bytes.Buffer, reflectIdent string) {
	fmt.Fprintf(buf, "\nfunc _gguigenNilSource(v any) bool {\n")
	fmt.Fprintf(buf, "\tif v == nil {\n")
	fmt.Fprintf(buf, "\t\treturn true\n")
	fmt.Fprintf(buf, "\t}\n")
	fmt.Fprintf(buf, "\trv := %s.ValueOf(v)\n", reflectIdent)
	fmt.Fprintf(buf, "\tswitch rv.Kind() {\n")
	fmt.Fprintf(buf, "\tcase %s.Chan, %s.Func, %s.Interface, %s.Map, %s.Pointer, %s.Slice:\n",
		reflectIdent, reflectIdent, reflectIdent, reflectIdent, reflectIdent, reflectIdent)
	fmt.Fprintf(buf, "\t\treturn rv.IsNil()\n")
	fmt.Fprintf(buf, "\t}\n")
	fmt.Fprintf(buf, "\treturn false\n")
	fmt.Fprintf(buf, "}\n")
}

func resolveImports(pkg *packageSpec, neededPkgs map[string]bool, needsReflectHelper bool) ([]importInfo, string) {
	var result []importInfo
	seen := make(map[string]bool)
	var unresolved []string

	addImport := func(info importInfo) {
		key := info.Alias + "\x00" + info.Path
		if seen[key] {
			return
		}
		seen[key] = true
		result = append(result, info)
	}

	neededNames := make([]string, 0, len(neededPkgs))
	for name := range neededPkgs {
		neededNames = append(neededNames, name)
	}
	slices.Sort(neededNames)

	for _, name := range neededNames {
		if info, ok := pkg.Imports[name]; ok {
			addImport(info)
			continue
		}
		if info, ok := pkg.FallbackImports[name]; ok {
			addImport(info)
			continue
		}
		switch name {
		case "ggui":
			if pkg.PkgName != "ggui" {
				addImport(importInfo{Path: defaultGGUIImport, Name: "ggui"})
			}
		case "property":
			if pkg.PkgName != "property" {
				addImport(importInfo{Path: defaultPropertyImport, Name: "property"})
			}
		default:
			unresolved = append(unresolved, name)
		}
	}

	if len(unresolved) == 1 && len(pkg.UnmatchedImports) == 1 {
		info := pkg.UnmatchedImports[0]
		info.Name = unresolved[0]
		addImport(info)
	}

	reflectIdent := "reflect"
	if needsReflectHelper {
		reflectShadowed := false
		for _, imp := range result {
			if imp.Name == "reflect" && imp.Path != "reflect" {
				reflectShadowed = true
				break
			}
		}
		if reflectShadowed {
			reflectIdent = "_gguigenReflect"
			addImport(importInfo{Alias: reflectIdent, Path: "reflect", Name: reflectIdent})
		} else {
			foundReflect := false
			for _, imp := range result {
				if imp.Path == "reflect" {
					reflectIdent = imp.Name
					foundReflect = true
					break
				}
			}
			if !foundReflect {
				addImport(importInfo{Path: "reflect", Name: "reflect"})
			}
		}
	}

	slices.SortFunc(result, func(a, b importInfo) int {
		if a.Path != b.Path {
			return strings.Compare(a.Path, b.Path)
		}
		return strings.Compare(a.Alias, b.Alias)
	})
	return result, reflectIdent
}

func isStdlibImport(importPath string) bool {
	first, _, _ := strings.Cut(importPath, "/")
	return !strings.Contains(first, ".")
}

// collectPkgRefs scans a Go type/value expression for `pkg.Ident` references
// and records `pkg` in needed.
func collectPkgRefs(expr string, needed map[string]bool) {
	i := 0
	n := len(expr)
	for i < n {
		r := rune(expr[i])
		if r == '_' || unicode.IsLetter(r) {
			start := i
			i++
			for i < n && (expr[i] == '_' || unicode.IsLetter(rune(expr[i])) || unicode.IsDigit(rune(expr[i]))) {
				i++
			}
			ident := expr[start:i]
			if i < n && expr[i] == '.' {
				// Exclude "..." variadic ellipsis.
				if i+2 >= n || expr[i:i+3] != "..." {
					needed[ident] = true
				}
			}
		} else {
			i++
		}
	}
}
