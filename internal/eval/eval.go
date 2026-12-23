// Package eval holds labeled readout cases with exact expected verdicts
// and known statistical constants. The gates must pass before any change
// ships; a verdict engine that drifts on planted cases cannot be trusted
// on real readouts.
package eval

import (
	"fmt"
	"math"

	"github.com/mekala27-45/abverdict/internal/analyze"
	"github.com/mekala27-45/abverdict/internal/experiment"
	"github.com/mekala27-45/abverdict/internal/stats"
)

// Case is one labeled readout.
type Case struct {
	Name    string
	Input   *experiment.Input
	Verdict analyze.Verdict
	Check   func(r *analyze.Result) string // returns problem or empty
}

func prop(name string, x1, n1, x2, n2 int64, mde float64) *experiment.Input {
	in := &experiment.Input{
		Name: name, Kind: experiment.Proportion,
		Control:     experiment.Group{Conversions: x1, Visitors: n1},
		Treatment:   experiment.Group{Conversions: x2, Visitors: n2},
		MDERelative: mde,
	}
	in.ApplyDefaults()
	return in
}

// Cases returns the labeled set.
func Cases() []Case {
	ship := analyze.SampleShip()
	peek := analyze.SamplePeek()

	srm := prop("broken assignment", 1000, 10000, 1300, 13000, 0.03)

	simpson := prop("mix shift", 900, 10000, 950, 10000, 0.01)
	// Both segments favor control, but treatment traffic shifted into the
	// high converting segment, so the total favors treatment.
	simpson.Segments = []experiment.Segment{
		{Name: "high intent", Control: experiment.Group{Conversions: 800, Visitors: 2000},
			Treatment: experiment.Group{Conversions: 1500, Visitors: 4000}},
		{Name: "low intent", Control: experiment.Group{Conversions: 100, Visitors: 8000},
			Treatment: experiment.Group{Conversions: 60, Visitors: 6000}},
	}
	// Totals above are illustrative segment rows; keep primary consistent
	// with the segment sums so the readout is internally coherent.
	simpson.Control = experiment.Group{Conversions: 900, Visitors: 10000}
	simpson.Treatment = experiment.Group{Conversions: 1560, Visitors: 10000}

	harm := analyze.SampleShip()
	f := false
	harm.Secondary = []experiment.Secondary{
		{Name: "error rate", Kind: experiment.Proportion,
			Control:        experiment.Group{Conversions: 200, Visitors: 20000},
			Treatment:      experiment.Group{Conversions: 320, Visitors: 20100},
			HigherIsBetter: &f},
	}

	cont := analyze.SampleContinuous()

	return []Case{
		{Name: "clear ship", Input: ship, Verdict: analyze.Ship},
		{Name: "peeking blocked", Input: peek, Verdict: analyze.Inconclusive,
			Check: func(r *analyze.Result) string {
				if !r.PeekingBlocked {
					return "expected peeking guard to block"
				}
				if r.PValue >= 0.05 {
					return fmt.Sprintf("expected naive p below alpha, got %.4g", r.PValue)
				}
				return ""
			}},
		{Name: "significant harm", Input: prop("harm", 1400, 20000, 1200, 20000, 0.03),
			Verdict: analyze.NoShip},
		{Name: "underpowered", Input: prop("small", 50, 1000, 58, 1000, 0.10),
			Verdict: analyze.Inconclusive,
			Check: func(r *analyze.Result) string {
				if r.AdditionalPerGroup <= 0 {
					return "expected additional sample estimate"
				}
				return ""
			}},
		{Name: "futility", Input: prop("flat", 8000, 80000, 8016, 80000, 0.05),
			Verdict: analyze.NoShip},
		{Name: "srm blocked", Input: srm, Verdict: analyze.Inconclusive,
			Check: func(r *analyze.Result) string {
				if !r.SRMFail {
					return "expected sample ratio mismatch failure"
				}
				return ""
			}},
		{Name: "simpson held", Input: simpson, Verdict: analyze.Inconclusive,
			Check: func(r *analyze.Result) string {
				if !r.SimpsonFlag {
					return "expected Simpson flag"
				}
				return ""
			}},
		{Name: "secondary harm held", Input: harm, Verdict: analyze.Inconclusive,
			Check: func(r *analyze.Result) string {
				if !r.SecondaryHarm {
					return "expected secondary harm flag"
				}
				return ""
			}},
		{Name: "continuous ship", Input: cont, Verdict: analyze.Ship},
		{Name: "tiny real effect", Input: prop("tiny", 10000, 200000, 10300, 200000, 0.08),
			Verdict: analyze.NoShip},
	}
}

// Report summarizes one eval run.
type Report struct {
	Cases   int
	Passed  int
	Details []string
}

// Run executes every labeled case plus constant checks.
func Run() Report {
	rep := Report{}
	for _, c := range Cases() {
		rep.Cases++
		r := analyze.Analyze(c.Input)
		problem := ""
		if r.Verdict != c.Verdict {
			problem = fmt.Sprintf("verdict %s, want %s", r.Verdict, c.Verdict)
		} else if c.Check != nil {
			problem = c.Check(r)
		}
		if problem == "" {
			rep.Passed++
			rep.Details = append(rep.Details, fmt.Sprintf("pass %s -> %s (p %.3g, lift %+.2f%%)",
				c.Name, r.Verdict, r.PValue, r.RelLift*100))
		} else {
			rep.Details = append(rep.Details, fmt.Sprintf("FAIL %s: %s", c.Name, problem))
		}
	}
	constants := []struct {
		name string
		got  float64
		want float64
		tol  float64
	}{
		{"NormInv 0.975", stats.NormInv(0.975), 1.959963984540054, 1e-9},
		{"NormCDF 1.96", stats.NormCDF(1.96), 0.9750021048517795, 1e-12},
		{"t quantile df10", stats.TQuantile(0.975, 10), 2.2281388519649385, 1e-9},
		{"t cdf df10 at 2.228", stats.TCDF(2.2281388519649385, 10), 0.975, 1e-9},
		{"OBF spent alpha t=0.25", stats.OBFSpending(0.05, 0.25), 8.857543832130332e-05, 1e-12},
		{"OBF boundary t=0.25", stats.OBFBoundary(0.05, 0.25), 3.919927969080108, 1e-9},
		{"power at planned n", stats.PowerProportions(0.10, 0.12, 3841, 3841, 0.05), 0.800296859583042, 1e-9},
	}
	for _, c := range constants {
		rep.Cases++
		if math.Abs(c.got-c.want) <= c.tol {
			rep.Passed++
			rep.Details = append(rep.Details, fmt.Sprintf("pass constant %s = %.10g", c.name, c.got))
		} else {
			rep.Details = append(rep.Details, fmt.Sprintf("FAIL constant %s = %.10g, want %.10g", c.name, c.got, c.want))
		}
	}
	rep.Cases++
	if n := stats.SampleSizeProportions(0.10, 0.12, 0.05, 0.80); n == 3841 {
		rep.Passed++
		rep.Details = append(rep.Details, "pass sample size proportions = 3841 per group")
	} else {
		rep.Details = append(rep.Details, fmt.Sprintf("FAIL sample size proportions = %d, want 3841", n))
	}
	rep.Cases++
	if n := stats.SampleSizeMeans(0.5, 2, 0.05, 0.80); n == 252 {
		rep.Passed++
		rep.Details = append(rep.Details, "pass sample size means = 252 per group")
	} else {
		rep.Details = append(rep.Details, fmt.Sprintf("FAIL sample size means = %d, want 252", n))
	}
	// Holm and BH on a hand worked set: p = 0.01, 0.04, 0.03.
	// Holm sorted: 0.01*3=0.03, 0.03*2=0.06, 0.04*1=0.04 -> running max
	// gives 0.03, 0.06, 0.06 in sorted order, back to 0.03, 0.06, 0.06.
	// BH: 0.01*3=0.03, 0.03*3/2=0.045, 0.04*3/3=0.04 -> running min from
	// the top gives 0.03, 0.04, 0.04 in original order.
	rep.Cases++
	holm := stats.Holm([]float64{0.01, 0.04, 0.03})
	bh := stats.BenjaminiHochberg([]float64{0.01, 0.04, 0.03})
	wantHolm := []float64{0.03, 0.06, 0.06}
	wantBH := []float64{0.03, 0.04, 0.04}
	ok := true
	for i := range wantHolm {
		if math.Abs(holm[i]-wantHolm[i]) > 1e-12 || math.Abs(bh[i]-wantBH[i]) > 1e-12 {
			ok = false
		}
	}
	if ok {
		rep.Passed++
		rep.Details = append(rep.Details, "pass Holm and BH hand worked set")
	} else {
		rep.Details = append(rep.Details, fmt.Sprintf("FAIL corrections holm %v bh %v", holm, bh))
	}
	// Invalid readouts are refused with every problem listed.
	rep.Cases++
	_, err := experiment.Parse([]byte(`{"name":"","kind":"proportion","control":{"conversions":50,"visitors":40},"treatment":{"conversions":-1,"visitors":0},"alpha":0.9}`))
	if ref, isRef := err.(*experiment.Refusal); isRef && len(ref.Problems) >= 5 {
		rep.Passed++
		rep.Details = append(rep.Details, fmt.Sprintf("pass invalid readout refused with %d problems", len(ref.Problems)))
	} else {
		rep.Details = append(rep.Details, fmt.Sprintf("FAIL invalid readout handling: %v", err))
	}
	return rep
}

// PassedAll reports whether every gate passed.
func (r Report) PassedAll() bool { return r.Passed == r.Cases }
