package lua

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGopherLua012SourceContract(t *testing.T) {
    source, err := os.ReadFile("auxlib.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return 0") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return 1") {
        t.Fatalf("mutated source contract is still present")
    }
}
