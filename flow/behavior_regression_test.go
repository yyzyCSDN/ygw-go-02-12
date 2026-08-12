package flow

import (
	"testing"
)

func TestRegressionBehavior(t *testing.T) {
	if err := Transition("draft", "published"); err == nil {
		t.Fatal("draft skipped review")
	}
}
