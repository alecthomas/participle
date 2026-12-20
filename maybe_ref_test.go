package participle

import (
	"reflect"
	"testing"
)

func TestMaybeRefNonAddressablePointerTarget(t *testing.T) {
	type value struct{ N int }
	got := maybeRef(reflect.TypeFor[*value](), reflect.ValueOf(value{N: 7}))
	if got.Type() != reflect.TypeFor[*value]() {
		t.Fatalf("got %s, want *value", got.Type())
	}
	if got.Elem().Interface().(value).N != 7 {
		t.Fatalf("got %#v", got.Interface())
	}
}
