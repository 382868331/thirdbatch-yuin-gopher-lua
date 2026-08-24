package lua

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGopherLua011SourceContract(t *testing.T) {
    source, err := os.ReadFile("_state.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "v := rg.array[rg.top-1]") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "v := rg.array[rg.top+ 1]") {
        t.Fatalf("mutated source contract is still present")
    }
}
