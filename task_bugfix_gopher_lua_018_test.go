package lua

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGopherLua018SourceContract(t *testing.T) {
    source, err := os.ReadFile("opcode.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return int(inst >> 26)") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return int(inst << 26)") {
        t.Fatalf("mutated source contract is still present")
    }
}
