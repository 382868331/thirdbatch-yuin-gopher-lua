package lua

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGopherLua014SourceContract(t *testing.T) {
    source, err := os.ReadFile("_state.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if idx > 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if idx >= 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
