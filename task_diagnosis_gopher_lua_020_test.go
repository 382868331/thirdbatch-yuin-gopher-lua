package lua

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGopherLua020SourceContract(t *testing.T) {
    source, err := os.ReadFile("table.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "case index > alen:") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "case index >= alen:") {
        t.Fatalf("mutated source contract is still present")
    }
}
