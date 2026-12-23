package report

import (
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
