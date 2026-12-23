package report

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/mekala27-45/abverdict/internal/analyze"
	"github.com/mekala27-45/abverdict/internal/experiment"
)

func TestFormatsAgree(t *testing.T) {
	r := analyze.Analyze(analyze.SampleShip())
	md := Markdown(r)
	htmlOut := HTML(r)
	js, err := JSON(r)
	if err != nil {
		t.Fatal(err)
	}
	for name, out := range map[string]string{"md": md, "html": htmlOut, "json": js} {
		if !strings.Contains(out, "ship") {
			t.Errorf("%s output missing verdict", name)
		}
	}
	if strings.Contains(htmlOut, "<script") {
		t.Error("html report must carry no scripts")
	}
}

func TestHTMLEscapesName(t *testing.T) {
	in := analyze.SampleShip()
	in.Name = `<script>alert(1)</script>`
	r := analyze.Analyze(in)
	out := HTML(r)
	if strings.Contains(out, "<script>alert") {
		t.Error("experiment name must be escaped in html")
	}
	if !strings.Contains(out, "&lt;script&gt;") {
		t.Error("escaped name missing")
	}
}

func TestJSONWithZeroControlRate(t *testing.T) {
	in := &experiment.Input{
		Name: "zero base", Kind: experiment.Proportion,
		Control:   experiment.Group{Conversions: 0, Visitors: 1000},
		Treatment: experiment.Group{Conversions: 5, Visitors: 1000},
	}
	in.ApplyDefaults()
	r := analyze.Analyze(in)
	if _, err := JSON(r); err != nil {
		t.Fatalf("json with undefined lift must still render: %v", err)
	}
}

func TestUndefinedLiftCannotClearRelativeTarget(t *testing.T) {
	in := &experiment.Input{
		Name: "zero base", Kind: experiment.Proportion, MDERelative: 0.1,
		Control:   experiment.Group{Visitors: 1000},
		Treatment: experiment.Group{Conversions: 100, Visitors: 1000},
	}
	in.Segments = []experiment.Segment{{Name: "all", Control: in.Control, Treatment: in.Treatment}}
	in.Secondary = []experiment.Secondary{{
		Name: "next step", Kind: in.Kind, Control: in.Control, Treatment: in.Treatment,
	}}
	in.ApplyDefaults()
	r := analyze.Analyze(in)
	if r.Verdict != analyze.Inconclusive || r.PValue >= in.Alpha {
		t.Fatalf("undefined relative lift, got %s with p=%g", r.Verdict, r.PValue)
	}
	out, err := JSON(r)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"relative_lift", "relative_lift_ci_low", "relative_lift_ci_high", "detectable_relative_lift"} {
		if string(doc[key]) != "null" {
			t.Errorf("%s = %s, want null", key, doc[key])
		}
	}
	for _, key := range []string{"segments", "secondary"} {
		var rows []map[string]json.RawMessage
		if err := json.Unmarshal(doc[key], &rows); err != nil || len(rows) != 1 || string(rows[0]["relative_lift"]) != "null" {
			t.Errorf("missing null lift in %s: %s", key, doc[key])
		}
	}
	if !math.IsNaN(r.RelLift) || !math.IsNaN(r.Segments[0].RelLift) || !math.IsNaN(r.Secondary[0].RelLift) {
		t.Fatal("rendering mutated the source")
	}
}

func TestMeasuredZeroIsNotNull(t *testing.T) {
	out, err := JSON(&analyze.Result{RelLift: 0})
	if err != nil || !strings.Contains(out, `"relative_lift": 0`) {
		t.Fatalf("zero lift lost: %s, %v", out, err)
	}
}
