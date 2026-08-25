package content

import "testing"

func TestBuildBrief(t *testing.T) {
	got := BuildBrief("Ateliê de 3 peças atemporais", "caimento e tecido na live", "Vestido Midi")
	if got.Hook == "" || got.Body == "" || got.CTA == "" {
		t.Fatalf("empty brief %+v", got)
	}
	if !contains(got.Hook, "Vestido Midi") {
		t.Fatalf("hook missing sku: %s", got.Hook)
	}
	if !contains(got.Body, "Ateliê de 3 peças atemporais") {
		t.Fatalf("body missing shop: %s", got.Body)
	}
	if !contains(got.Body, "caimento e tecido na live") {
		t.Fatalf("body missing demonstrate: %s", got.Body)
	}
}

func TestBuildBrief_beginnerDefaults(t *testing.T) {
	got := BuildBrief("  ", "", "")
	if got.Hook == "" || got.Body == "" || got.CTA == "" {
		t.Fatalf("beginner brief empty %+v", got)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || (indexOf(s, sub) >= 0))
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
