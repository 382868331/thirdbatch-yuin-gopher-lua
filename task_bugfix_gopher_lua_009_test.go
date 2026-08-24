package lua

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGopherLua009SourceContract(t *testing.T) {
    source, err := os.ReadFile("auxlib.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if v == LNil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if v != LNil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
