package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/wwin3286tw/tw_id_util/internal/identity"
)

func TestRun(t *testing.T) {
	var out, stderr bytes.Buffer
	if err := run([]string{"-count", "100", "-letter", "A", "-gender", "2"}, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	ids := strings.Fields(out.String())
	if len(ids) != 100 {
		t.Fatal(len(ids))
	}
	for _, id := range ids {
		if !identity.Valid(id) || id[:2] != "A2" {
			t.Fatal(id)
		}
	}
	for _, args := range [][]string{{"-all", "-count", "1"}, {"-count", "-1"}, {"-letter", "a"}, {"-gender", "3"}, {"extra"}} {
		if run(args, &out, &stderr) == nil {
			t.Fatal(args)
		}
	}
}
