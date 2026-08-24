package lua

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGopherLua015SourceContract(t *testing.T) {
    source, err := os.ReadFile("table.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "for i := len(tb.array) - 1; i >= 0; i-- {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "for i := len(tb.array) - 1; i > 0; i-- {") {
        t.Fatalf("mutated source contract is still present")
    }
}
