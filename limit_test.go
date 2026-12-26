package str

import "testing"

// TestLimit guards its covered contract against regressions.
func TestLimit(t *testing.T) {
	t.Parallel()

	val := Of("gophers")
	if got := val.Limit(4, "...").String(); got != "goph..." {
		t.Fatalf("Limit = %q", got)
	}
	if got := val.Limit(0, "...").String(); got != "..." {
		t.Fatalf("Limit zero length")
	}
	if got := val.Limit(10, "...").String(); got != "gophers" {
		t.Fatalf("Limit no truncation")
	}
	if got := val.Limit(-1, "").String(); got != "" {
		t.Fatalf("Limit negative no suffix")
	}
}

// TestLimitEmptyStringNeverTruncates guards that suffix is only appended when
// text was actually removed, including for non-positive lengths.
func TestLimitEmptyStringNeverTruncates(t *testing.T) {
	t.Parallel()

	for _, length := range []int{-1, 0, 1} {
		if got := Of("").Limit(length, "...").String(); got != "" {
			t.Fatalf("Limit(%d) on empty string = %q, want empty", length, got)
		}
	}
}
