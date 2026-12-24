package cli

import (
	"bytes"
	"testing"
)

func TestHiddenShortFlagCompletion(t *testing.T) {
	var out bytes.Buffer
	short := &BoolFlag{Name: "c", Hidden: true}
	flags := []Flag{short, &StringFlag{Name: "config"}}
	printFlagSuggestions("-c", flags, &out)
	if got := out.String(); got != "--config\n" {
		t.Fatalf("got %q, want visible long flag", got)
	}
	short.Hidden = false
	out.Reset()
	printFlagSuggestions("-c", flags, &out)
	if out.Len() != 0 {
		t.Errorf("completed a visible exact flag with %q", out.String())
	}
}
