package experiment

import (
	"strings"
	"testing"
)

func TestParseValid(t *testing.T) {
	in, err := Parse([]byte(`{"name":"t","kind":"proportion",
		"control":{"conversions":10,"visitors":100},
		"treatment":{"conversions":12,"visitors":100}}`))
	if err != nil {
		t.Fatal(err)
	}
	if in.Alpha != 0.05 || in.TargetPower != 0.80 || in.Looks != 1 {
		t.Errorf("defaults not applied: %+v", in)
	}
}

func TestParseRefusesUnknownField(t *testing.T) {
	_, err := Parse([]byte(`{"name":"t","kind":"proportion","alpah":0.01,
		"control":{"conversions":10,"visitors":100},
		"treatment":{"conversions":12,"visitors":100}}`))
	if err == nil {
		t.Fatal("unknown field must be refused")
	}
}

func TestRefusalListsEveryProblem(t *testing.T) {
	_, err := Parse([]byte(`{"name":"","kind":"proportion",
		"control":{"conversions":50,"visitors":40},
		"treatment":{"conversions":-1,"visitors":0},"alpha":0.9,
		"segments":[{"name":"a","control":{"conversions":1,"visitors":10},"treatment":{"conversions":1,"visitors":10}},
		            {"name":"a","control":{"conversions":1,"visitors":10},"treatment":{"conversions":1,"visitors":10}}]}`))
	ref, ok := err.(*Refusal)
	if !ok {
		t.Fatalf("want Refusal, got %v", err)
	}
	joined := strings.Join(ref.Problems, "\n")
	for _, want := range []string{"name is required", "exceed visitors", "alpha", "duplicate segment"} {
		if !strings.Contains(joined, want) {
			t.Errorf("problems missing %q:\n%s", want, joined)
		}
	}
}

func TestContinuousValidation(t *testing.T) {
	_, err := Parse([]byte(`{"name":"t","kind":"continuous",
		"control":{"mean":1,"variance":0,"n":100},
		"treatment":{"mean":1,"variance":0,"n":100}}`))
	if err == nil {
		t.Fatal("zero variance in both groups must be refused")
	}
}

func TestParseRequiresOneReadout(t *testing.T) {
	const data = `{"name":"t","kind":"proportion",
		"control":{"conversions":10,"visitors":100},
		"treatment":{"conversions":12,"visitors":100}}`
	if _, err := Parse([]byte(data + " \n\t")); err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{"\n" + data, " null", " garbage", " {"} {
		if _, err := Parse([]byte(data + suffix)); err == nil {
			t.Errorf("accepted trailing input %q", suffix)
		}
	}
}
