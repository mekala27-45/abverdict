// Package analyze turns one validated readout into a verdict. The order
// of the guards matters: data quality first, then the sequential peeking
// boundary, then significance, then practical size. A result that fails an
// earlier guard never reaches a ship call on a later one.
package analyze

import (
	"fmt"
	"math"

	"github.com/mekala27-45/abverdict/internal/experiment"
	"github.com/mekala27-45/abverdict/internal/stats"
)

// Verdict is the ship decision.
type Verdict string

const (
	Ship         Verdict = "ship"
	NoShip       Verdict = "no-ship"
	Inconclusive Verdict = "inconclusive"
)

// SegmentResult is one segment effect with corrected significance.
type SegmentResult struct {
	Name       string  `json:"name"`
	Diff       float64 `json:"diff"`
	RelLift    float64 `json:"relative_lift"`
	PValue     float64 `json:"p_value"`
	HolmP      float64 `json:"holm_p_value"`
	NControl   int64   `json:"n_control"`
	NTreatment int64   `json:"n_treatment"`
	Weight     float64 `json:"weight"` // share of total segment traffic
}

// SecondaryResult is one secondary metric with corrected significance.
type SecondaryResult struct {
	Name           string  `json:"name"`
	Kind           string  `json:"kind"`
	Diff           float64 `json:"diff"`
	RelLift        float64 `json:"relative_lift"`
	PValue         float64 `json:"p_value"`
	HolmP          float64 `json:"holm_p_value"`
	BHQ            float64 `json:"bh_q_value"`
	HigherIsBetter bool    `json:"higher_is_better"`
	Harm           bool    `json:"significant_harm"`
}

// Result is the full readout analysis. Fields that do not apply to the
// metric kind stay zero and are omitted from JSON where practical.
type Result struct {
	Name    string   `json:"name"`
	Kind    string   `json:"kind"`
	Verdict Verdict  `json:"verdict"`
	Reasons []string `json:"reasons"`

	ControlRate   float64 `json:"control_rate,omitempty"`
	TreatmentRate float64 `json:"treatment_rate,omitempty"`
	ControlMean   float64 `json:"control_mean,omitempty"`
	TreatmentMean float64 `json:"treatment_mean,omitempty"`
	NControl      int64   `json:"n_control"`
	NTreatment    int64   `json:"n_treatment"`

	Diff       float64 `json:"diff"`
	DiffLo     float64 `json:"diff_ci_low"`
	DiffHi     float64 `json:"diff_ci_high"`
	RelLift    float64 `json:"relative_lift"`
	RelLo      float64 `json:"relative_lift_ci_low"`
	RelHi      float64 `json:"relative_lift_ci_high"`
	Stat       float64 `json:"test_statistic"` // z for proportions, t for means
	PValue     float64 `json:"p_value"`
	Alpha      float64 `json:"alpha"`
	EffectSize float64 `json:"effect_size"` // Cohen h or Hedges g
	EffectName string  `json:"effect_size_name"`

	// Power block. PowerAtMDE is the design question: could this sample
	// have detected the smallest lift worth shipping. DetectableLift is
	// the relative lift this sample can detect at target power.
	PowerAtObserved    float64 `json:"power_at_observed_effect"`
	PowerAtMDE         float64 `json:"power_at_mde,omitempty"`
	DetectableLift     float64 `json:"detectable_relative_lift"`
	RequiredNPerGroup  int64   `json:"required_n_per_group_for_mde,omitempty"`
	AdditionalPerGroup int64   `json:"additional_n_per_group,omitempty"`

	// Sequential block.
	Looks          int     `json:"looks"`
	InfoFraction   float64 `json:"information_fraction"`
	SpentAlpha     float64 `json:"spent_alpha"`
	BoundaryZ      float64 `json:"sequential_boundary_z"`
	PeekingBlocked bool    `json:"peeking_blocked"`

	// Sample ratio mismatch block.
	SRMChi2 float64 `json:"srm_chi_square"`
	SRMP    float64 `json:"srm_p_value"`
	SRMFail bool    `json:"srm_fail"`
	SRMWarn bool    `json:"srm_warn"`

	Segments      []SegmentResult   `json:"segments,omitempty"`
	SimpsonFlag   bool              `json:"simpson_flag"`
	SegmentNote   string            `json:"segment_note,omitempty"`
	Secondary     []SecondaryResult `json:"secondary,omitempty"`
	SecondaryHarm bool              `json:"secondary_harm"`

	Plain []string `json:"plain_language"`
}

// Analyze runs the full readout. The input must already be validated.
func Analyze(in *experiment.Input) *Result {
	r := &Result{
		Name: in.Name, Kind: string(in.Kind), Alpha: in.Alpha,
		NControl: in.Control.Size(in.Kind), NTreatment: in.Treatment.Size(in.Kind),
		Looks: in.Looks,
	}
	if in.Kind == experiment.Proportion {
		pr := stats.TwoProportions(in.Control.Conversions, in.Control.Visitors,
			in.Treatment.Conversions, in.Treatment.Visitors, in.Alpha)
		r.ControlRate, r.TreatmentRate = pr.P1, pr.P2
		r.Diff, r.DiffLo, r.DiffHi = pr.Diff, pr.DiffLo, pr.DiffHi
		r.RelLift, r.RelLo, r.RelHi = pr.RelLift, pr.RelLo, pr.RelHi
		r.Stat, r.PValue = pr.Z, pr.PValue
		r.EffectSize, r.EffectName = pr.CohensH, "Cohen h"
		r.PowerAtObserved = stats.PowerProportions(pr.P1, pr.P2, r.NControl, r.NTreatment, in.Alpha)
		r.DetectableLift = stats.MDEProportions(pr.P1, r.NControl, r.NTreatment, in.Alpha, in.TargetPower)
		if in.MDERelative > 0 && pr.P1 > 0 {
			target := pr.P1 * (1 + in.MDERelative)
			if target < 1 {
				r.PowerAtMDE = stats.PowerProportions(pr.P1, target, r.NControl, r.NTreatment, in.Alpha)
				r.RequiredNPerGroup = stats.SampleSizeProportions(pr.P1, target, in.Alpha, in.TargetPower)
			}
		}
	} else {
		mr := stats.Welch(in.Control.Mean, in.Control.Variance, in.Control.N,
			in.Treatment.Mean, in.Treatment.Variance, in.Treatment.N, in.Alpha)
		r.ControlMean, r.TreatmentMean = in.Control.Mean, in.Treatment.Mean
		r.Diff, r.DiffLo, r.DiffHi = mr.Diff, mr.DiffLo, mr.DiffHi
		r.RelLift = mr.RelLift
		if in.Control.Mean != 0 {
			r.RelLo = mr.DiffLo / in.Control.Mean
			r.RelHi = mr.DiffHi / in.Control.Mean
			if in.Control.Mean < 0 {
				r.RelLo, r.RelHi = r.RelHi, r.RelLo
			}
		} else {
			r.RelLo, r.RelHi = math.NaN(), math.NaN()
		}
		r.Stat, r.PValue = mr.T, mr.PValue
		r.EffectSize, r.EffectName = mr.HedgesG, "Hedges g"
		sd := math.Sqrt(((float64(r.NControl)-1)*in.Control.Variance +
			(float64(r.NTreatment)-1)*in.Treatment.Variance) / float64(r.NControl+r.NTreatment-2))
		r.PowerAtObserved = stats.PowerMeans(mr.Diff, sd, r.NControl, r.NTreatment, in.Alpha)
		mdeAbs := stats.MDEMeans(sd, r.NControl, r.NTreatment, in.Alpha, in.TargetPower)
		if in.Control.Mean != 0 {
			r.DetectableLift = mdeAbs / math.Abs(in.Control.Mean)
		} else {
			r.DetectableLift = math.NaN()
		}
		if in.MDERelative > 0 && in.Control.Mean != 0 {
			targetDiff := math.Abs(in.Control.Mean) * in.MDERelative
			r.PowerAtMDE = stats.PowerMeans(targetDiff, sd, r.NControl, r.NTreatment, in.Alpha)
			r.RequiredNPerGroup = stats.SampleSizeMeans(targetDiff, sd, in.Alpha, in.TargetPower)
		}
	}
	if r.RequiredNPerGroup > 0 {
		current := r.NControl
		if r.NTreatment < current {
			current = r.NTreatment
		}
		if r.RequiredNPerGroup > current {
			r.AdditionalPerGroup = r.RequiredNPerGroup - current
		}
	}

	// Sequential state. Without a planned size there is no information
	// fraction, so the readout is treated as final (fraction 1) and the
	// boundary is the fixed horizon value. Repeated looks without a plan
	// still get flagged in the plain language.
	r.InfoFraction = 1
	if in.PlannedN > 0 {
		current := float64(r.NControl+r.NTreatment) / 2
		r.InfoFraction = math.Min(1, current/float64(in.PlannedN))
	}
	r.SpentAlpha = stats.OBFSpending(in.Alpha, r.InfoFraction)
	r.BoundaryZ = stats.OBFBoundary(in.Alpha, r.InfoFraction)
	naiveSignificant := r.PValue < in.Alpha
	// A Welch t statistic is not a normal z score. Compare two-sided
	// probabilities so both metric families use their own sampling law.
	sequentialSignificant := naiveSignificant && r.PValue < r.SpentAlpha
	r.PeekingBlocked = naiveSignificant && !sequentialSignificant && r.InfoFraction < 1

	// Sample ratio mismatch.
	r.SRMChi2, r.SRMP = stats.SRM(r.NControl, r.NTreatment, in.ExpectedTreatmentShare)
	r.SRMFail = r.SRMP < 0.001
	r.SRMWarn = !r.SRMFail && r.SRMP < 0.01

	r.analyzeSegments(in)
	r.analyzeSecondary(in)
	r.decide(in, sequentialSignificant)
	r.plainLanguage(in)
	return r
}

func (r *Result) analyzeSegments(in *experiment.Input) {
	if len(in.Segments) == 0 {
		return
	}
	var total int64
	for _, s := range in.Segments {
		total += s.Control.Size(in.Kind) + s.Treatment.Size(in.Kind)
	}
	pvals := make([]float64, len(in.Segments))
	for i, s := range in.Segments {
		sr := SegmentResult{Name: s.Name,
			NControl: s.Control.Size(in.Kind), NTreatment: s.Treatment.Size(in.Kind)}
		if total > 0 {
			sr.Weight = float64(sr.NControl+sr.NTreatment) / float64(total)
		}
		if in.Kind == experiment.Proportion {
			pr := stats.TwoProportions(s.Control.Conversions, s.Control.Visitors,
				s.Treatment.Conversions, s.Treatment.Visitors, in.Alpha)
			sr.Diff, sr.RelLift, sr.PValue = pr.Diff, pr.RelLift, pr.PValue
		} else {
			mr := stats.Welch(s.Control.Mean, s.Control.Variance, s.Control.N,
				s.Treatment.Mean, s.Treatment.Variance, s.Treatment.N, in.Alpha)
			sr.Diff, sr.RelLift, sr.PValue = mr.Diff, mr.RelLift, mr.PValue
		}
		pvals[i] = sr.PValue
		r.Segments = append(r.Segments, sr)
	}
	holm := stats.Holm(pvals)
	for i := range r.Segments {
		r.Segments[i].HolmP = holm[i]
	}
	// Simpson check: the overall sign disagrees with the traffic weighted
	// segment sign, or with every segment that carries real weight. Either
	// pattern means the mix shift, not the treatment, may drive the total.
	if r.Diff != 0 {
		weighted := 0.0
		oppositeWeight := 0.0
		for _, s := range r.Segments {
			weighted += s.Weight * s.Diff
			if s.Diff != 0 && math.Signbit(s.Diff) != math.Signbit(r.Diff) {
				oppositeWeight += s.Weight
			}
		}
		if weighted != 0 && math.Signbit(weighted) != math.Signbit(r.Diff) {
			r.SimpsonFlag = true
			r.SegmentNote = "overall effect sign disagrees with the traffic weighted segment effect, check for a mix shift before trusting the total"
		} else if oppositeWeight >= 0.8 {
			r.SimpsonFlag = true
			r.SegmentNote = "segments carrying most of the traffic move opposite to the overall effect, check for a mix shift before trusting the total"
		} else if oppositeWeight > 0 {
			r.SegmentNote = fmt.Sprintf("segments carrying %.0f percent of traffic move opposite to the overall effect", oppositeWeight*100)
		}
	}
}

func (r *Result) analyzeSecondary(in *experiment.Input) {
	if len(in.Secondary) == 0 {
		return
	}
	pvals := make([]float64, len(in.Secondary))
	for i, s := range in.Secondary {
		sr := SecondaryResult{Name: s.Name, Kind: string(s.Kind),
			HigherIsBetter: *s.HigherIsBetter}
		if s.Kind == experiment.Proportion {
			pr := stats.TwoProportions(s.Control.Conversions, s.Control.Visitors,
				s.Treatment.Conversions, s.Treatment.Visitors, in.Alpha)
			sr.Diff, sr.RelLift, sr.PValue = pr.Diff, pr.RelLift, pr.PValue
		} else {
			mr := stats.Welch(s.Control.Mean, s.Control.Variance, s.Control.N,
				s.Treatment.Mean, s.Treatment.Variance, s.Treatment.N, in.Alpha)
			sr.Diff, sr.RelLift, sr.PValue = mr.Diff, mr.RelLift, mr.PValue
		}
		pvals[i] = sr.PValue
		r.Secondary = append(r.Secondary, sr)
	}
	holm := stats.Holm(pvals)
	bh := stats.BenjaminiHochberg(pvals)
	for i := range r.Secondary {
		r.Secondary[i].HolmP = holm[i]
		r.Secondary[i].BHQ = bh[i]
		harmful := (r.Secondary[i].HigherIsBetter && r.Secondary[i].Diff < 0) ||
			(!r.Secondary[i].HigherIsBetter && r.Secondary[i].Diff > 0)
		r.Secondary[i].Harm = harmful && holm[i] < in.Alpha
		if r.Secondary[i].Harm {
			r.SecondaryHarm = true
		}
	}
}

func (r *Result) decide(in *experiment.Input, sequentialSignificant bool) {
	mde := in.MDERelative
	switch {
	case r.SRMFail:
		r.Verdict = Inconclusive
		r.Reasons = append(r.Reasons, fmt.Sprintf(
			"sample ratio mismatch check failed (chi square %.1f, p %.2g): the traffic split does not match the plan, so the readout cannot be trusted until assignment is fixed",
			r.SRMChi2, r.SRMP))
	case r.PeekingBlocked:
		r.Verdict = Inconclusive
		r.Reasons = append(r.Reasons, fmt.Sprintf(
			"two-sided p %.3g is below nominal alpha %.3g but does not clear the interim cutoff %.3g at information fraction %.2f",
			r.PValue, in.Alpha, r.SpentAlpha, r.InfoFraction))
	case sequentialSignificant && r.Diff > 0 && mde > 0 && (math.IsNaN(r.RelLift) || math.IsInf(r.RelLift, 0)):
		r.Verdict = Inconclusive
		r.Reasons = append(r.Reasons, "relative lift is undefined, so the requested relative threshold cannot be checked")
	case sequentialSignificant && r.Diff > 0:
		// Significant win. Practical size decides ship versus too small.
		if mde > 0 && !math.IsNaN(r.RelHi) && r.RelHi < mde {
			r.Verdict = NoShip
			r.Reasons = append(r.Reasons, fmt.Sprintf(
				"effect is real but the whole confidence interval sits below the %.2f percent lift worth shipping",
				mde*100))
		} else if mde > 0 && !math.IsNaN(r.RelLo) && r.RelLo < mde && r.RelLift < mde {
			r.Verdict = Inconclusive
			r.Reasons = append(r.Reasons, fmt.Sprintf(
				"effect is significant but the point estimate %.2f percent is below the %.2f percent bar and the interval still spans it",
				r.RelLift*100, mde*100))
		} else {
			r.Verdict = Ship
			r.Reasons = append(r.Reasons, "effect is significant under the sequential boundary and clears the practical bar")
		}
	case sequentialSignificant && r.Diff < 0:
		r.Verdict = NoShip
		r.Reasons = append(r.Reasons, "treatment is significantly worse than control")
	default:
		// Not significant. Futility when the interval already rules out a
		// lift worth shipping and the design could have seen it.
		if mde > 0 && !math.IsNaN(r.RelHi) && r.RelHi < mde && r.PowerAtMDE >= in.TargetPower {
			r.Verdict = NoShip
			r.Reasons = append(r.Reasons, fmt.Sprintf(
				"no significant effect and the interval rules out the %.2f percent lift worth shipping, with %.0f percent power to have seen it",
				mde*100, r.PowerAtMDE*100))
		} else {
			r.Verdict = Inconclusive
			r.Reasons = append(r.Reasons, "effect is not significant and the interval still includes lifts worth shipping")
		}
	}
	if r.SRMWarn {
		r.Reasons = append(r.Reasons, fmt.Sprintf(
			"sample ratio mismatch warning (p %.3g): split is unusual but not damning, watch assignment", r.SRMP))
	}
	if r.SimpsonFlag {
		r.Reasons = append(r.Reasons, "segment check: "+r.SegmentNote)
		if r.Verdict == Ship {
			r.Verdict = Inconclusive
			r.Reasons = append(r.Reasons, "ship call held until the segment mix shift is explained")
		}
	}
	if r.SecondaryHarm {
		for _, s := range r.Secondary {
			if s.Harm {
				r.Reasons = append(r.Reasons, fmt.Sprintf(
					"secondary metric %s shows significant harm after Holm correction (adjusted p %.3g)",
					s.Name, s.HolmP))
			}
		}
		if r.Verdict == Ship {
			r.Verdict = Inconclusive
			r.Reasons = append(r.Reasons, "ship call held until the secondary harm is weighed against the primary win")
		}
	}
}

func pct(x float64) string {
	if math.IsNaN(x) {
		return "not defined"
	}
	return fmt.Sprintf("%+.2f percent", x*100)
}

func (r *Result) plainLanguage(in *experiment.Input) {
	if in.Kind == experiment.Proportion {
		r.Plain = append(r.Plain, fmt.Sprintf(
			"Control converted at %.2f percent (%d visitors), treatment at %.2f percent (%d visitors).",
			r.ControlRate*100, r.NControl, r.TreatmentRate*100, r.NTreatment))
	} else {
		r.Plain = append(r.Plain, fmt.Sprintf(
			"Control mean %.4g over %d units, treatment mean %.4g over %d units.",
			r.ControlMean, r.NControl, r.TreatmentMean, r.NTreatment))
	}
	r.Plain = append(r.Plain, fmt.Sprintf(
		"Relative lift is %s, with a %.0f percent confidence interval from %s to %s.",
		pct(r.RelLift), (1-in.Alpha)*100, pct(r.RelLo), pct(r.RelHi)))
	r.Plain = append(r.Plain, fmt.Sprintf(
		"Two sided p value is %.3g against alpha %.3g. Effect size %s is %.3f.",
		r.PValue, in.Alpha, r.EffectName, r.EffectSize))
	if !math.IsNaN(r.DetectableLift) {
		r.Plain = append(r.Plain, fmt.Sprintf(
			"At this sample size the test can detect a relative lift of about %.2f percent with %.0f percent power.",
			r.DetectableLift*100, in.TargetPower*100))
	}
	if in.MDERelative > 0 && r.RequiredNPerGroup > 0 {
		line := fmt.Sprintf(
			"Detecting the %.2f percent lift worth shipping needs about %d per group.",
			in.MDERelative*100, r.RequiredNPerGroup)
		if r.AdditionalPerGroup > 0 && r.Verdict == Inconclusive {
			line += fmt.Sprintf(" That is about %d more per group than collected so far.", r.AdditionalPerGroup)
		}
		r.Plain = append(r.Plain, line)
	}
	if r.InfoFraction < 1 {
		r.Plain = append(r.Plain, fmt.Sprintf(
			"This readout is at information fraction %.2f after %d look(s). The two-sided cutoff is %.3g (equivalent normal z %.2f).",
			r.InfoFraction, r.Looks, r.SpentAlpha, r.BoundaryZ))
	} else if r.Looks > 1 && in.PlannedN == 0 {
		r.Plain = append(r.Plain, fmt.Sprintf(
			"Results were checked %d times with no planned size recorded, so no sequential correction could be applied. Treat a borderline p value with suspicion.",
			r.Looks))
	}
	switch r.Verdict {
	case Ship:
		r.Plain = append(r.Plain, "Verdict: ship. The win is statistically solid and large enough to matter.")
	case NoShip:
		r.Plain = append(r.Plain, "Verdict: do not ship on this evidence.")
	default:
		r.Plain = append(r.Plain, "Verdict: inconclusive. The data does not settle the question yet.")
	}
	for _, reason := range r.Reasons {
		r.Plain = append(r.Plain, "Reason: "+reason+".")
	}
}
