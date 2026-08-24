package lua

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGopherLua006SourceContract(t *testing.T) {
    source, err := os.ReadFile("_state.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if errfunc != nil {") {
        t.Fatalf("expected source contract is missing")
    }
}
