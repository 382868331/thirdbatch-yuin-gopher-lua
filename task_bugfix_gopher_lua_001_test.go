package lua

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGopherLua001SourceContract(t *testing.T) {
    source, err := os.ReadFile("compile.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "cd.pc--") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "cd.pc++") {
        t.Fatalf("mutated source contract is still present")
    }
}
