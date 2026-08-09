// Copyright 2026 Actx0. All rights reserved.
// License can be found in the LICENSE file.

package cli

import (
	"testing"
)

func TestParseLabels(t *testing.T) {
	got, err := ParseLabels([]string{"env=prod", "team=platform"})
	if err != nil {
		t.Fatal(err)
	}
	if got["env"] != "prod" || got["team"] != "platform" {
		t.Fatalf("unexpected labels: %#v", got)
	}

	if _, err := ParseLabels([]string{"bad"}); err == nil {
		t.Fatal("expected error for invalid label")
	}
}
