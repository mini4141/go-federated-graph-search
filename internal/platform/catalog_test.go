package platform

import "testing"

func TestCatalogIsDeterministic(t *testing.T) {
	a, b := Catalog(500), Catalog(500)
	if len(a) != 500 || a[0] != b[0] || a[499] != b[499] {
		t.Fatalf("catalog not stable: %d items", len(a))
	}
	if a[0].ID != "p0001" || a[0].Name != "Compact Sofa" {
		t.Fatalf("unexpected first product %+v", a[0])
	}
}
