package lua

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGopherLua002SourceContract(t *testing.T) {
    source, err := os.ReadFile("_state.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "cs.sp++") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "cs.sp--") {
        t.Fatalf("mutated source contract is still present")
    }
}
