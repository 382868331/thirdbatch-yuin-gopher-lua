package lua

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGopherLua019SourceContract(t *testing.T) {
    source, err := os.ReadFile("table.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "case i == larray-1 || i < 0:") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "case i == larray+ 1 || i < 0:") {
        t.Fatalf("mutated source contract is still present")
    }
}
