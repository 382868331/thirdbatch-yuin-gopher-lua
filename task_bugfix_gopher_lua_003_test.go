package lua

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGopherLua003SourceContract(t *testing.T) {
    source, err := os.ReadFile("table.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if tb.array != nil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if tb.array == nil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
