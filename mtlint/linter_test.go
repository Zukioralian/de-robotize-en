package main

import (
	"strings"
	"testing"
)

func TestLintReportsCommonPatterns(t *testing.T) {
	got := Lint("Let's dive in. This is a pivotal moment—truly stunning.", map[string]bool{})
	if len(got) != 4 {
		t.Fatalf("got %d findings, want 4: %#v", len(got), got)
	}
	if got[0].Code != "SIGNPOST" || got[1].Code != "AIWORD" {
		t.Fatalf("unexpected finding order: %#v", got)
	}
}

func TestLintDisableRule(t *testing.T) {
	got := Lint("This is a pivotal moment.", map[string]bool{"AIWORD": true})
	if len(got) != 0 {
		t.Fatalf("got findings with AIWORD disabled: %#v", got)
	}
}

func TestLintHandlesLongLines(t *testing.T) {
	text := strings.Repeat("a", 70_000) + " in order to proceed"
	got := Lint(text, map[string]bool{})
	if len(got) != 1 || got[0].Code != "FILLER" || got[0].Column != 70_002 {
		t.Fatalf("unexpected result for long line: %#v", got)
	}
}

func TestLintReportsLineAndColumn(t *testing.T) {
	got := Lint("Clean.\nIn order to proceed, start here.", map[string]bool{})
	if len(got) != 1 || got[0].Line != 2 || got[0].Column != 1 || got[0].Code != "FILLER" {
		t.Fatalf("unexpected result: %#v", got)
	}
}
