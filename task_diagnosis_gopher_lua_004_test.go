package lua

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGopherLua004SourceContract(t *testing.T) {
    source, err := os.ReadFile("_state.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if reg < ls.reg.Top() {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if reg <= ls.reg.Top() {") {
        t.Fatalf("mutated source contract is still present")
    }
}
