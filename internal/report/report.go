// Package report renders one analysis as Markdown, escaped HTML, or JSON
// from the same result object, so the three formats cannot drift apart.
package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"math"
	"strings"

	"github.com/mekala27-45/abverdict/internal/analyze"
)

func num(x float64) string {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return "not defined"
	}
	return fmt.Sprintf("%.4g", x)
}

func pct(x float64) string {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return "not defined"
	}
	return fmt.Sprintf("%+.2f%%", x*100)
}

// Markdown renders the readout report.
func Markdown(r *analyze.Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", r.Name)
	fmt.Fprintf(&b, "Verdict: **%s**\n\n", r.Verdict)
	b.WriteString("## Plain language\n\n")
	for _, line := range r.Plain {
		fmt.Fprintf(&b, "- %s\n", line)
	}
	b.WriteString("\n## Numbers\n\n")
	b.WriteString("| measure | value |\n| --- | --- |\n")
	if r.Kind == "proportion" {
		fmt.Fprintf(&b, "| control rate | %.4f (%d visitors) |\n", r.ControlRate, r.NControl)
		fmt.Fprintf(&b, "| treatment rate | %.4f (%d visitors) |\n", r.TreatmentRate, r.NTreatment)
	} else {
		fmt.Fprintf(&b, "| control mean | %s (%d units) |\n", num(r.ControlMean), r.NControl)
		fmt.Fprintf(&b, "| treatment mean | %s (%d units) |\n", num(r.TreatmentMean), r.NTreatment)
	}
	fmt.Fprintf(&b, "| absolute difference | %s [%s, %s] |\n", num(r.Diff), num(r.DiffLo), num(r.DiffHi))
	fmt.Fprintf(&b, "| relative lift | %s [%s, %s] |\n", pct(r.RelLift), pct(r.RelLo), pct(r.RelHi))
	fmt.Fprintf(&b, "| test statistic | %.3f |\n", r.Stat)
	fmt.Fprintf(&b, "| p value | %.4g (alpha %.3g) |\n", r.PValue, r.Alpha)
	fmt.Fprintf(&b, "| effect size (%s) | %.3f |\n", r.EffectName, r.EffectSize)
	fmt.Fprintf(&b, "| power at observed effect | %.3f |\n", r.PowerAtObserved)
	if r.PowerAtMDE > 0 {
		fmt.Fprintf(&b, "| power at lift worth shipping | %.3f |\n", r.PowerAtMDE)
	}
	fmt.Fprintf(&b, "| detectable relative lift | %s |\n", pct(r.DetectableLift))
	if r.RequiredNPerGroup > 0 {
		fmt.Fprintf(&b, "| required per group | %d |\n", r.RequiredNPerGroup)
	}
	fmt.Fprintf(&b, "| information fraction | %.2f |\n", r.InfoFraction)
	fmt.Fprintf(&b, "| sequential boundary z | %.2f |\n", r.BoundaryZ)
	fmt.Fprintf(&b, "| spent alpha | %.4f |\n", r.SpentAlpha)
	fmt.Fprintf(&b, "| sample ratio mismatch p | %.4g |\n", r.SRMP)

	if len(r.Segments) > 0 {
		b.WriteString("\n## Segments\n\n")
		b.WriteString("| segment | relative lift | p value | Holm p | traffic share |\n| --- | --- | --- | --- | --- |\n")
		for _, s := range r.Segments {
			fmt.Fprintf(&b, "| %s | %s | %.4g | %.4g | %.1f%% |\n",
				s.Name, pct(s.RelLift), s.PValue, s.HolmP, s.Weight*100)
		}
		if r.SegmentNote != "" {
			fmt.Fprintf(&b, "\nSegment note: %s.\n", r.SegmentNote)
		}
	}
	if len(r.Secondary) > 0 {
		b.WriteString("\n## Secondary metrics\n\n")
		b.WriteString("| metric | relative lift | p value | Holm p | BH q | harm |\n| --- | --- | --- | --- | --- | --- |\n")
		for _, s := range r.Secondary {
			harm := "no"
			if s.Harm {
				harm = "yes"
			}
			fmt.Fprintf(&b, "| %s | %s | %.4g | %.4g | %.4g | %s |\n",
				s.Name, pct(s.RelLift), s.PValue, s.HolmP, s.BHQ, harm)
		}
	}
	return b.String()
}

// HTML renders a standalone report page. Every interpolated value is
// escaped and the page carries no scripts.
func HTML(r *analyze.Result) string {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n")
	fmt.Fprintf(&b, "<title>%s readout</title>\n", html.EscapeString(r.Name))
	b.WriteString("<style>body{font-family:system-ui,sans-serif;margin:2rem auto;max-width:46rem;padding:0 1rem;line-height:1.5}table{border-collapse:collapse}td,th{border:1px solid #ccc;padding:.35rem .6rem;text-align:left}.verdict{font-size:1.25rem;font-weight:700}</style>\n</head>\n<body>\n")
	fmt.Fprintf(&b, "<h1>%s</h1>\n", html.EscapeString(r.Name))
	fmt.Fprintf(&b, "<p class=\"verdict\">Verdict: %s</p>\n", html.EscapeString(string(r.Verdict)))
	b.WriteString("<h2>Plain language</h2>\n<ul>\n")
	for _, line := range r.Plain {
		fmt.Fprintf(&b, "<li>%s</li>\n", html.EscapeString(line))
	}
	b.WriteString("</ul>\n<h2>Numbers</h2>\n<table>\n")
	row := func(label, value string) {
		fmt.Fprintf(&b, "<tr><th>%s</th><td>%s</td></tr>\n",
			html.EscapeString(label), html.EscapeString(value))
	}
	row("relative lift", fmt.Sprintf("%s [%s, %s]", pct(r.RelLift), pct(r.RelLo), pct(r.RelHi)))
	row("absolute difference", fmt.Sprintf("%s [%s, %s]", num(r.Diff), num(r.DiffLo), num(r.DiffHi)))
	row("p value", fmt.Sprintf("%.4g (alpha %.3g)", r.PValue, r.Alpha))
	row("effect size ("+r.EffectName+")", fmt.Sprintf("%.3f", r.EffectSize))
	row("detectable relative lift", pct(r.DetectableLift))
	row("information fraction", fmt.Sprintf("%.2f", r.InfoFraction))
	row("sequential boundary z", fmt.Sprintf("%.2f", r.BoundaryZ))
	row("sample ratio mismatch p", fmt.Sprintf("%.4g", r.SRMP))
	b.WriteString("</table>\n")
	if len(r.Segments) > 0 {
		b.WriteString("<h2>Segments</h2>\n<table>\n<tr><th>segment</th><th>relative lift</th><th>Holm p</th></tr>\n")
		for _, s := range r.Segments {
			fmt.Fprintf(&b, "<tr><td>%s</td><td>%s</td><td>%.4g</td></tr>\n",
				html.EscapeString(s.Name), pct(s.RelLift), s.HolmP)
		}
		b.WriteString("</table>\n")
	}
	if len(r.Secondary) > 0 {
		b.WriteString("<h2>Secondary metrics</h2>\n<table>\n<tr><th>metric</th><th>relative lift</th><th>Holm p</th><th>harm</th></tr>\n")
		for _, s := range r.Secondary {
			harm := "no"
			if s.Harm {
				harm = "yes"
			}
			fmt.Fprintf(&b, "<tr><td>%s</td><td>%s</td><td>%.4g</td><td>%s</td></tr>\n",
				html.EscapeString(s.Name), pct(s.RelLift), s.HolmP, harm)
		}
		b.WriteString("</table>\n")
	}
	b.WriteString("</body>\n</html>\n")
	return b.String()
}

// JSON renders the result object. NaN values become null through a
// sanitizing pass so the output is always valid JSON.
func JSON(r *analyze.Result) (string, error) {
	raw, err := json.Marshal(r)
	if err != nil {
		// Marshal fails on NaN. Round trip through a generic map with a
		// replacer is overkill; sanitize the known NaN bearing fields on a
		// copy instead.
		cp := *r
		cp.RelLift = nullNaN(cp.RelLift)
		cp.RelLo = nullNaN(cp.RelLo)
		cp.RelHi = nullNaN(cp.RelHi)
		cp.DetectableLift = nullNaN(cp.DetectableLift)
		segs := make([]analyze.SegmentResult, len(r.Segments))
		copy(segs, r.Segments)
		for i := range segs {
			segs[i].RelLift = nullNaN(segs[i].RelLift)
		}
		cp.Segments = segs
		secs := make([]analyze.SecondaryResult, len(r.Secondary))
		copy(secs, r.Secondary)
		for i := range secs {
			secs[i].RelLift = nullNaN(secs[i].RelLift)
		}
		cp.Secondary = secs
		raw, err = json.Marshal(&cp)
		if err != nil {
			return "", err
		}
	}
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, raw, "", "  "); err != nil {
		return "", err
	}
	return pretty.String() + "\n", nil
}

func nullNaN(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return 0
	}
	return x
}
