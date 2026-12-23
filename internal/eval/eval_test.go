package eval

import "testing"

func TestEvalGates(t *testing.T) {
	rep := Run()
	for _, d := range rep.Details {
		t.Log(d)
	}
	if !rep.PassedAll() {
		t.Fatalf("eval %d of %d passed", rep.Passed, rep.Cases)
	}
}
