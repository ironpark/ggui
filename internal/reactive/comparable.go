package reactive

import "reflect"

// ComparableKey reports whether v can be compared with == without panicking,
// including structs/arrays that contain non-comparable interface payloads.
func ComparableKey(v any) bool {
	if v == nil {
		return true
	}
	t := reflect.TypeOf(v)
	switch t.Kind() {
	case reflect.Pointer, reflect.Chan, reflect.UnsafePointer,
		reflect.Bool, reflect.String,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128:
		return true
	case reflect.Slice, reflect.Map, reflect.Func:
		return false
	}
	if !t.Comparable() {
		return false
	}
	return comparableValue(reflect.ValueOf(v))
}

func comparableValue(v reflect.Value) bool {
	if !v.IsValid() {
		return true
	}
	if !v.Type().Comparable() {
		return false
	}
	switch v.Kind() {
	case reflect.Interface:
		return v.IsNil() || comparableValue(v.Elem())
	case reflect.Array:
		for i := range v.Len() {
			if !comparableValue(v.Index(i)) {
				return false
			}
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if !comparableValue(v.Field(i)) {
				return false
			}
		}
	}
	return true
}
