package lua

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGopherLua005SourceContract(t *testing.T) {
    source, err := os.ReadFile("table.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(tb.array) == 0 || tb.array[len(tb.array)-1] != LNil {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(tb.array) == 0 && tb.array[len(tb.array)-1] != LNil {") {
        t.Fatalf("mutated source contract is still present")
    }
}
