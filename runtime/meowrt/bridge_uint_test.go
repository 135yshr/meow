package meowrt_test

import (
	"fmt"
	"testing"

	"github.com/135yshr/meow/runtime/meowrt"
)

func TestAUIntGoesIntoAParameterTakingAnything(t *testing.T) {
	show := func(v any) string { return fmt.Sprintf("%T:%v", v, v) }
	if got := meowrt.CallGo("show", show, meowrt.NewUInt(7)); got.String() != "uint64:7" {
		t.Errorf("plain: got %q", got.String())
	}
	nested := meowrt.NewList(meowrt.NewUInt(1), meowrt.NewUInt(2))
	if got := meowrt.CallGo("show", show, nested); got.String() != "[]interface {}:[1 2]" {
		t.Errorf("list: got %q", got.String())
	}
	m := meowrt.NewMap(map[string]meowrt.Value{"k": meowrt.NewUInt(3)})
	if got := meowrt.CallGo("show", show, m); got.String() != "map[string]interface {}:map[k:3]" {
		t.Errorf("map: got %q", got.String())
	}
}
