package flow

import (
	"testing"
)

func TestTransitionReview(t *testing.T) {
	if err := Transition("draft", "review"); err != nil {
		t.Fatal(err)
	}
}
