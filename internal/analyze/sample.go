package analyze

import "github.com/mekala27-45/abverdict/internal/experiment"

func boolPtr(b bool) *bool { return &b }

// SampleShip is the demo readout: a checkout button test with a clear win,
// healthy split, consistent segments, and one quiet secondary metric.
func SampleShip() *experiment.Input {
	in := &experiment.Input{
		Name:        "checkout button color",
		Kind:        experiment.Proportion,
		Control:     experiment.Group{Conversions: 1240, Visitors: 20000},
		Treatment:   experiment.Group{Conversions: 1428, Visitors: 20100},
		MDERelative: 0.03,
		Looks:       1,
		Segments: []experiment.Segment{
			{Name: "mobile", Control: experiment.Group{Conversions: 620, Visitors: 12000},
				Treatment: experiment.Group{Conversions: 735, Visitors: 12100}},
			{Name: "desktop", Control: experiment.Group{Conversions: 620, Visitors: 8000},
				Treatment: experiment.Group{Conversions: 693, Visitors: 8000}},
		},
		Secondary: []experiment.Secondary{
			{Name: "refund rate", Kind: experiment.Proportion,
				Control:        experiment.Group{Conversions: 310, Visitors: 20000},
				Treatment:      experiment.Group{Conversions: 322, Visitors: 20100},
				HigherIsBetter: boolPtr(false)},
			{Name: "revenue per visitor", Kind: experiment.Continuous,
				Control:   experiment.Group{Mean: 4.12, Variance: 38.5, N: 20000},
				Treatment: experiment.Group{Mean: 4.31, Variance: 40.1, N: 20100}},
		},
	}
	in.ApplyDefaults()
	return in
}

// SamplePeek is a readout checked early: naive p crosses alpha at one
// quarter of the planned size, so the sequential guard holds the call.
func SamplePeek() *experiment.Input {
	in := &experiment.Input{
		Name:        "pricing page headline",
		Kind:        experiment.Proportion,
		Control:     experiment.Group{Conversions: 500, Visitors: 5000},
		Treatment:   experiment.Group{Conversions: 575, Visitors: 5000},
		MDERelative: 0.05,
		Looks:       4,
		PlannedN:    20000,
	}
	in.ApplyDefaults()
	return in
}

// SampleContinuous is a latency style continuous readout where lower is
// better on the secondary and the primary mean moves the wrong way.
func SampleContinuous() *experiment.Input {
	in := &experiment.Input{
		Name:        "search ranking tweak",
		Kind:        experiment.Continuous,
		Control:     experiment.Group{Mean: 2.40, Variance: 1.44, N: 8000},
		Treatment:   experiment.Group{Mean: 2.47, Variance: 1.50, N: 8100},
		MDERelative: 0.02,
	}
	in.ApplyDefaults()
	return in
}
