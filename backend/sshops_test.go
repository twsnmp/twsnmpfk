package backend

import (
	"strings"
	"testing"
)

func TestHashContentAndComputeLineDiff(t *testing.T) {
	h1 := HashContent("hostname router1\ninterface eth0\n")
	h2 := HashContent("hostname router1\ninterface eth0\n")
	h3 := HashContent("hostname router2\ninterface eth0\n")

	if h1 == "" || h1 != h2 {
		t.Fatalf("expected identical hashes, got %q vs %q", h1, h2)
	}
	if h1 == h3 {
		t.Fatalf("expected different hashes for different contents")
	}

	diff := ComputeLineDiff("line1\nline2\nline3", "line1\nline2-mod\nline3\nline4")
	if !strings.Contains(diff, "- line2") || !strings.Contains(diff, "+ line2-mod") || !strings.Contains(diff, "+ line4") {
		t.Fatalf("unexpected diff output:\n%s", diff)
	}

	emptyDiff := ComputeLineDiff("same\nlines", "same\nlines")
	if emptyDiff != "" {
		t.Fatalf("expected empty diff for identical texts, got %q", emptyDiff)
	}
}
