package analyze

import (
	"strings"
	"testing"

	"github.com/mekala27-45/abverdict/internal/experiment"
)

func TestSampleShipVerdict(t *testing.T) {
	r := Analyze(SampleShip())
	if r.Verdict != Ship {
		t.Fatalf("verdict = %s, reasons %v", r.Verdict, r.Reasons)
	}
	if r.SimpsonFlag || r.SecondaryHarm || r.SRMFail {
		t.Errorf("unexpected guard flags: simpson %v harm %v srm %v",
			r.SimpsonFlag, r.SecondaryHarm, r.SRMFail)
	}
	if len(r.Segments) != 2 || len(r.Secondary) != 2 {
		t.Errorf("segments %d secondary %d", len(r.Segments), len(r.Secondary))
	}
}

func TestPeekingGuard(t *testing.T) {
	r := Analyze(SamplePeek())
	if !r.PeekingBlocked || r.Verdict != Inconclusive {
		t.Fatalf("peek verdict %s blocked %v", r.Verdict, r.PeekingBlocked)
	}
	if r.InfoFraction != 0.25 {
		t.Errorf("info fraction = %f, want 0.25", r.InfoFraction)
	}
	// Same numbers at the planned size would clear the boundary.
	in := SamplePeek()
	in.Control = experiment.Group{Conversions: 2000, Visitors: 20000}
	in.Treatment = experiment.Group{Conversions: 2300, Visitors: 20000}
	r = Analyze(in)
	if r.PeekingBlocked {
		t.Error("final readout must not be peeking blocked")
	}
}

func TestDeterministic(t *testing.T) {
	a := Analyze(SampleShip())
	b := Analyze(SampleShip())
	if a.PValue != b.PValue || a.Verdict != b.Verdict || a.RelLift != b.RelLift {
		t.Error("same input must give the same result")
	}
}

func TestPlainLanguageMentionsVerdict(t *testing.T) {
	r := Analyze(SampleShip())
	joined := strings.Join(r.Plain, "\n")
	if !strings.Contains(joined, "Verdict: ship") {
		t.Errorf("plain language missing verdict:\n%s", joined)
	}
	if strings.Contains(joined, "\u2014") {
		t.Error("plain language must not contain em dashes")
	}
}
