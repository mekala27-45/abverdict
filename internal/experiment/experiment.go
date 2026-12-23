// Package experiment defines the input contract for one A/B test readout
// and validates it. Validation collects every problem at once and refuses
// the input rather than guessing, because a verdict built on a malformed
// readout is worse than no verdict.
package experiment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strings"
)

// MetricKind selects the primary metric family.
type MetricKind string

const (
	Proportion MetricKind = "proportion"
	Continuous MetricKind = "continuous"
)

// Group holds one arm of the test. For proportion metrics, Conversions and
// Visitors are used. For continuous metrics, Mean, Variance, and N.
type Group struct {
	Conversions int64   `json:"conversions,omitempty"`
	Visitors    int64   `json:"visitors,omitempty"`
	Mean        float64 `json:"mean,omitempty"`
	Variance    float64 `json:"variance,omitempty"`
	N           int64   `json:"n,omitempty"`
}

// Size returns the group sample size for the metric kind.
func (g Group) Size(kind MetricKind) int64 {
	if kind == Continuous {
		return g.N
	}
	return g.Visitors
}

// Segment is one slice of the primary metric, used for the Simpson check
// and per segment effects.
type Segment struct {
	Name      string `json:"name"`
	Control   Group  `json:"control"`
	Treatment Group  `json:"treatment"`
}

// Secondary is one additional metric read alongside the primary. Secondary
// metrics get multiple comparison correction; the primary does not.
type Secondary struct {
	Name      string     `json:"name"`
	Kind      MetricKind `json:"kind"`
	Control   Group      `json:"control"`
	Treatment Group      `json:"treatment"`
	// HigherIsBetter defaults to true. Set false for metrics like latency
	// or error rate where a significant increase is harm.
	HigherIsBetter *bool `json:"higher_is_better,omitempty"`
}

// Input is one experiment readout.
type Input struct {
	Name      string     `json:"name"`
	Kind      MetricKind `json:"kind"`
	Control   Group      `json:"control"`
	Treatment Group      `json:"treatment"`

	Alpha       float64 `json:"alpha,omitempty"`        // default 0.05
	TargetPower float64 `json:"target_power,omitempty"` // default 0.80
	// MDERelative is the smallest relative lift worth shipping, for
	// example 0.02 for 2 percent. Zero means any real lift counts.
	MDERelative float64 `json:"mde_relative,omitempty"`

	// Sequential monitoring state. Looks is how many times results have
	// been checked including now. PlannedN is the planned per group size;
	// information fraction is current size over planned size.
	Looks    int   `json:"looks,omitempty"`
	PlannedN int64 `json:"planned_n_per_group,omitempty"`

	// ExpectedTreatmentShare is the planned traffic split for the sample
	// ratio mismatch check. Default 0.5.
	ExpectedTreatmentShare float64 `json:"expected_treatment_share,omitempty"`

	Segments  []Segment   `json:"segments,omitempty"`
	Secondary []Secondary `json:"secondary,omitempty"`
}

// ApplyDefaults fills zero valued optional fields.
func (in *Input) ApplyDefaults() {
	if in.Alpha == 0 {
		in.Alpha = 0.05
	}
	if in.TargetPower == 0 {
		in.TargetPower = 0.80
	}
	if in.ExpectedTreatmentShare == 0 {
		in.ExpectedTreatmentShare = 0.5
	}
	if in.Looks == 0 {
		in.Looks = 1
	}
	for i := range in.Secondary {
		if in.Secondary[i].HigherIsBetter == nil {
			t := true
			in.Secondary[i].HigherIsBetter = &t
		}
	}
}

// Validate returns every problem with the input, sorted for stable output.
// An empty slice means the readout is safe to analyze.
func (in *Input) Validate() []string {
	var problems []string
	add := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf(format, args...))
	}
	if strings.TrimSpace(in.Name) == "" {
		add("name is required")
	}
	if in.Kind != Proportion && in.Kind != Continuous {
		add("kind must be proportion or continuous, got %q", string(in.Kind))
	}
	validateGroup := func(label string, kind MetricKind, g Group) {
		switch kind {
		case Proportion:
			if g.Visitors <= 0 {
				add("%s visitors must be positive, got %d", label, g.Visitors)
			}
			if g.Conversions < 0 {
				add("%s conversions must not be negative, got %d", label, g.Conversions)
			}
			if g.Visitors > 0 && g.Conversions > g.Visitors {
				add("%s conversions %d exceed visitors %d", label, g.Conversions, g.Visitors)
			}
		case Continuous:
			if g.N < 2 {
				add("%s n must be at least 2 for a variance estimate, got %d", label, g.N)
			}
			if g.Variance < 0 || math.IsNaN(g.Variance) || math.IsInf(g.Variance, 0) {
				add("%s variance must be a finite non negative number", label)
			}
			if math.IsNaN(g.Mean) || math.IsInf(g.Mean, 0) {
				add("%s mean must be finite", label)
			}
		}
	}
	validateGroup("control", in.Kind, in.Control)
	validateGroup("treatment", in.Kind, in.Treatment)
	if in.Kind == Continuous && in.Control.Variance == 0 && in.Treatment.Variance == 0 {
		add("both group variances are zero, no test is possible")
	}
	if in.Alpha <= 0 || in.Alpha >= 0.5 {
		add("alpha must be between 0 and 0.5, got %g", in.Alpha)
	}
	if in.TargetPower <= 0.5 || in.TargetPower >= 1 {
		add("target_power must be between 0.5 and 1, got %g", in.TargetPower)
	}
	if in.MDERelative < 0 {
		add("mde_relative must not be negative, got %g", in.MDERelative)
	}
	if in.Looks < 1 {
		add("looks must be at least 1, got %d", in.Looks)
	}
	if in.PlannedN < 0 {
		add("planned_n_per_group must not be negative, got %d", in.PlannedN)
	}
	if in.ExpectedTreatmentShare <= 0 || in.ExpectedTreatmentShare >= 1 {
		add("expected_treatment_share must be between 0 and 1, got %g", in.ExpectedTreatmentShare)
	}
	seen := map[string]bool{}
	for _, s := range in.Segments {
		if strings.TrimSpace(s.Name) == "" {
			add("segment name is required")
			continue
		}
		if seen[s.Name] {
			add("duplicate segment name %q", s.Name)
		}
		seen[s.Name] = true
		validateGroup("segment "+s.Name+" control", in.Kind, s.Control)
		validateGroup("segment "+s.Name+" treatment", in.Kind, s.Treatment)
	}
	seenSec := map[string]bool{}
	for _, s := range in.Secondary {
		if strings.TrimSpace(s.Name) == "" {
			add("secondary metric name is required")
			continue
		}
		if seenSec[s.Name] {
			add("duplicate secondary metric name %q", s.Name)
		}
		seenSec[s.Name] = true
		if s.Kind != Proportion && s.Kind != Continuous {
			add("secondary %q kind must be proportion or continuous", s.Name)
			continue
		}
		validateGroup("secondary "+s.Name+" control", s.Kind, s.Control)
		validateGroup("secondary "+s.Name+" treatment", s.Kind, s.Treatment)
	}
	sort.Strings(problems)
	return problems
}

// Load reads and validates one readout JSON file. Unknown fields are
// refused so a typo in a field name cannot silently drop a guard.
func Load(path string) (*Input, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

// Parse decodes readout JSON bytes with strict field checking.
func Parse(data []byte) (*Input, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var in Input
	if err := dec.Decode(&in); err != nil {
		return nil, fmt.Errorf("invalid readout JSON: %w", err)
	}
	// Decode consumes one value. Reject a second readout or trailing junk.
	var extra json.RawMessage
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("invalid readout JSON: expected exactly one document")
	}
	in.ApplyDefaults()
	if problems := in.Validate(); len(problems) > 0 {
		return nil, &Refusal{Problems: problems}
	}
	return &in, nil
}

// Refusal carries the full problem list for an invalid readout.
type Refusal struct {
	Problems []string
}

func (r *Refusal) Error() string {
	return "readout refused:\n- " + strings.Join(r.Problems, "\n- ")
}
