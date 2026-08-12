package flow

import (
	"fmt"
)

func Transition(from, to string) error {
	allowed := map[string]bool{"draft:review": true, "review:published": true, "draft:published": true, "published:archived": true}
	if !allowed[from+":"+to] {
		return fmt.Errorf("transition not allowed")
	}
	return nil
}
