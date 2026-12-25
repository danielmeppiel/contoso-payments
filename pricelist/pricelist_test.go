package pricelist

import "testing"

func TestFind(t *testing.T) {
	list := Standard()
	for _, code := range []string{"ROPE12", "rope12"} {
		if e, ok := list.Find(code, 120); !ok || e.Name != "Rope, 12 mm" || e.Tax != "S" {
			t.Errorf("%s: %v", code, e)
		}
	}
	if _, ok := list.Find("ANVIL", 1); ok {
		t.Error("we don't sell anvils")
	}
}
