package ggui

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestAngleConversionsAndHelpers(t *testing.T) {
	t.Parallel()

	const eps = 1e-12

	// Zero value is 0 radians / 0 degrees and IsZero() == true.
	var zero Angle
	if zero.Radians() != 0 || zero.Degrees() != 0 || !zero.IsZero() {
		t.Fatalf("zero Angle: rad=%v deg=%v isZero=%v", zero.Radians(), zero.Degrees(), zero.IsZero())
	}
	if !Deg(0).IsZero() || !Rad(0).IsZero() {
		t.Fatal("Deg(0) and Rad(0) must report IsZero() == true")
	}
	if Deg(90).IsZero() || Rad(1).IsZero() {
		t.Fatal("non-zero angles must report IsZero() == false")
	}

	// Canonical conversions.
	if got := Deg(90).Radians(); math.Abs(got-math.Pi/2) > eps {
		t.Errorf("Deg(90).Radians() = %.17g, want %.17g", got, math.Pi/2)
	}
	if got := Rad(math.Pi).Degrees(); math.Abs(got-180) > eps {
		t.Errorf("Rad(Pi).Degrees() = %.17g, want 180", got)
	}
	if got := Deg(-90).Radians(); math.Abs(got+math.Pi/2) > eps {
		t.Errorf("Deg(-90).Radians() = %.17g, want %.17g", got, -math.Pi/2)
	}
	if got := Rad(2 * math.Pi).Degrees(); math.Abs(got-360) > eps {
		t.Errorf("Rad(2*Pi).Degrees() = %.17g, want 360", got)
	}

	// Arithmetic helpers.
	if got := Deg(90).Add(Deg(45)).Degrees(); math.Abs(got-135) > eps {
		t.Errorf("Deg(90).Add(Deg(45)).Degrees() = %.17g, want 135", got)
	}
	if got := Deg(90).Sub(Deg(120)).Degrees(); math.Abs(got+30) > eps {
		t.Errorf("Deg(90).Sub(Deg(120)).Degrees() = %.17g, want -30", got)
	}
	if got := Deg(45).Scale(4).Degrees(); math.Abs(got-180) > eps {
		t.Errorf("Deg(45).Scale(4).Degrees() = %.17g, want 180", got)
	}
	if !Deg(90).Sub(Rad(math.Pi / 2)).IsZero() {
		t.Errorf("Deg(90).Sub(Rad(Pi/2)) = %v, want zero", Deg(90).Sub(Rad(math.Pi/2)))
	}
	if Deg(180) != Rad(math.Pi) {
		t.Errorf("Deg(180) (%v) != Rad(Pi) (%v)", Deg(180), Rad(math.Pi))
	}
}

func TestAngleRejectsUntypedNumericLiterals(t *testing.T) {
	t.Parallel()

	angleType := reflect.TypeFor[Angle]()
	if angleType.Kind() != reflect.Struct {
		t.Fatalf("Angle kind = %v, want struct so untyped numeric literals cannot compile", angleType.Kind())
	}
	for i := range angleType.NumField() {
		if f := angleType.Field(i); f.IsExported() {
			t.Errorf("Angle exposes exported field %q; Angle must remain opaque", f.Name)
		}
	}
	for _, numType := range []reflect.Type{reflect.TypeFor[int](), reflect.TypeFor[float64]()} {
		if numType.AssignableTo(angleType) {
			t.Errorf("%v is assignable to Angle", numType)
		}
		if numType.ConvertibleTo(angleType) {
			t.Errorf("%v is convertible to Angle", numType)
		}
	}

	// Verify with go/types that passing an untyped literal like StartAngle(90)
	// fails to compile against the real angle.go definition.
	fset := token.NewFileSet()
	angleFile, err := parser.ParseFile(fset, "angle.go", nil, 0)
	if err != nil {
		t.Fatalf("parse angle.go: %v", err)
	}
	badCaller, err := parser.ParseFile(fset, "bad_caller.go", `package ggui
func startAngle(Angle) {}
func bad() { startAngle(90) }
`, 0)
	if err != nil {
		t.Fatalf("parse bad_caller.go: %v", err)
	}
	conf := types.Config{Importer: importer.Default()}
	_, typeErr := conf.Check("ggui", fset, []*ast.File{angleFile, badCaller}, nil)
	if typeErr == nil {
		t.Fatal("startAngle(90) unexpectedly type-checked; Angle must reject untyped numeric literals")
	}
	if !strings.Contains(typeErr.Error(), "cannot use 90") {
		t.Fatalf("unexpected type-check error: %v", typeErr)
	}
}
