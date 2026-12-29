package list

import "testing"

func TestContextListRejectsEmptyContexts(t *testing.T) {
	got, err := ContextList(nil, "")

	if err == nil {
		t.Fatal("expected an error for empty contexts")
	}

	if err.Error() != "no contexts found" {
		t.Fatalf("expected error %q, got %q", "no contexts found", err.Error())
	}

	if got != "" {
		t.Fatalf("expected empty result, got %q", got)
	}
}
