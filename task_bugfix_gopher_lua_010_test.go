package lua

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGopherLua010SourceContract(t *testing.T) {
    source, err := os.ReadFile("table.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return i + 1") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return i - 1") {
        t.Fatalf("mutated source contract is still present")
    }
}
