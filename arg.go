package tagflag

import (
	"fmt"
	"reflect"
)

type arg struct {
	arity arity
	name  string
	help  string
	value reflect.Value
}

func (me arg) hasZeroValue() bool {
	return reflect.DeepEqual(
		reflect.Zero(me.value.Type()).Interface(),
		me.value.Interface())
}

// showDefault reports whether the usage text should include the option's default value. Non-zero
// values are always shown. Zero values are shown for kinds where the zero value is meaningful, like
// false for bools, but not where it would print as nothing, like empty strings, slices and nil
// pointers.
func (me arg) showDefault() bool {
	if !me.hasZeroValue() {
		return true
	}
	switch me.value.Kind() {
	case reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}

func (me arg) marshal(s string, explicitValue bool) error {
	m := valueMarshaler(me.value.Type())
	if m.RequiresExplicitValue() && !explicitValue {
		return userError{fmt.Sprintf("explicit value required (%s%s=VALUE)", flagPrefix, me.name)}
	}
	return m.Marshal(me.value, s)
}
