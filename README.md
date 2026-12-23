# abverdict

A/B test results explainer in Go. It reads one experiment readout and
returns a plain language ship, do not ship, or inconclusive verdict with
the guards a real ship decision needs: significance under a sequential
peeking boundary, practical effect size against the lift worth shipping,
power and sample size, segment and Simpson checks, multiple metric
correction, and a sample ratio mismatch check.

Live demo: https://mekala27-45.github.io/abverdict/

## Why

Most experiment readouts fail in the same few ways. Someone peeks early,
sees p below 0.05, and stops, even though repeated checking inflates the
false positive rate far past alpha. A win is statistically real but
smaller than anything worth shipping. The traffic split quietly broke, so
the groups were never comparable. The total moves one way while every
segment moves the other because the mix shifted. One of twenty secondary
metrics looks significant by chance and drives the decision.

abverdict checks each of those in a fixed order and explains the verdict
in sentences a product manager can act on, with every number available
underneath.

## Quick start

```sh
go run ./cmd/abverdict demo
go run ./cmd/abverdict eval
go run ./cmd/abverdict analyze --in examples/checkout.json
go run ./cmd/abverdict analyze --in examples/early-peek.json --out reports
go run ./cmd/abverdict plan --baseline 0.10 --lift 0.05
go run ./cmd/abverdict plan --mean 2.40 --sd 1.20 --lift 0.02
```

Exit codes: 0 verdict reached, 1 eval gate failure, 2 refused input,
3 inconclusive verdict on analyze. The inconclusive code lets a pipeline
treat "not settled yet" differently from "do not ship".

## Readout format

```json
{
  "name": "checkout button color",
  "kind": "proportion",
  "control": {"conversions": 1240, "visitors": 20000},
  "treatment": {"conversions": 1428, "visitors": 20100},
  "alpha": 0.05,
  "target_power": 0.8,
  "mde_relative": 0.03,
  "looks": 1,
  "planned_n_per_group": 20000,
  "expected_treatment_share": 0.5,
  "segments": [
    {"name": "mobile",
     "control": {"conversions": 620, "visitors": 12000},
     "treatment": {"conversions": 735, "visitors": 12100}}
  ],
  "secondary": [
    {"name": "refund rate", "kind": "proportion", "higher_is_better": false,
     "control": {"conversions": 310, "visitors": 20000},
     "treatment": {"conversions": 322, "visitors": 20100}}
  ]
}
```

Continuous metrics use `mean`, `variance`, and `n` per group instead of
conversions and visitors. Unknown fields are refused, and validation
lists every problem at once rather than stopping at the first one.

## What the verdict checks, in order

1. Sample ratio mismatch. A chi square check of the observed split
   against the planned split. Below p 0.001 the readout is held as
   inconclusive, because broken assignment invalidates everything after
   it. Between 0.001 and 0.01 it warns.
2. Sequential peeking guard. With a planned size, information fraction is
   current size over planned size. The Lan and DeMets O'Brien-Fleming
   spending function sets the boundary: at one quarter of the planned
   size the bar is z 3.92, not 1.96. A naive p below alpha that has not
   crossed the boundary is inconclusive, with the spent alpha reported.
3. Significance and practical size. A significant win whose whole
   interval sits below the lift worth shipping is do not ship. A
   significant win that has not cleared the bar yet is inconclusive. A
   significant loss is do not ship. A flat result whose interval rules
   out the lift worth shipping, with enough power to have seen it, is do
   not ship by futility. Everything else is inconclusive with the
   additional sample estimate attached.
4. Segment check. Per segment effects with Holm correction, plus a
   Simpson check: if the overall sign disagrees with the traffic weighted
   segment sign, a ship call is held until the mix shift is explained.
5. Secondary metrics. Holm adjusted p values for family wise error and
   Benjamini-Hochberg q values for false discovery rate. Significant
   harm on a secondary metric, in the harmful direction for that metric,
   holds a ship call.

## Statistics

Standard library only, deterministic, no external packages.

- Proportions: pooled z test for significance, unpooled Wald interval for
  the absolute difference, log risk ratio interval for relative lift,
  Wilson score intervals per group, Cohen h effect size.
- Continuous: Welch t test with Welch-Satterthwaite degrees of freedom,
  Student t CDF through the regularized incomplete beta function,
  Hedges g effect size.
- Power and sample size: normal approximation formulas for both metric
  kinds, minimum detectable relative lift at the current sample size by
  bisection on the power function.
- Sequential: O'Brien-Fleming type alpha spending with boundary and
  spent alpha at any information fraction.
- Corrections: Holm step down and Benjamini-Hochberg, returned in the
  original metric order.

## Evaluation

`go run ./cmd/abverdict eval` runs 21 gates: 10 labeled readouts with
exact expected verdicts (clear ship, peeking blocked, significant harm,
underpowered, futility, sample ratio mismatch, Simpson hold, secondary
harm hold, continuous ship, tiny real effect), known distribution
constants checked to near machine precision, hand worked sample size and
correction examples, and invalid readout refusal. All 21 pass, alongside
22 unit tests, `go vet`, and the race detector.

Sample demo output: the checkout test ships at +14.59 percent relative
lift, interval +6.47 to +23.33 percent, p 0.000279. The pricing headline
readout at one quarter of planned size is inconclusive: naive p 0.0155
against a sequential boundary of z 3.92 with the observed statistic at
2.42.

## Architecture

- `internal/stats`: distribution math, test statistics, power, sample
  size, sequential spending, corrections.
- `internal/experiment`: readout contract, strict JSON decoding,
  validation with full problem lists.
- `internal/analyze`: guard order, verdict logic, segment and secondary
  analysis, plain language generation, sample readouts.
- `internal/report`: Markdown, escaped HTML with no scripts, and JSON
  rendered from one result object.
- `internal/eval`: labeled cases and constant gates.
- `cmd/abverdict`: demo, eval, analyze, and plan commands.

Design notes live in [docs/architecture.md](docs/architecture.md) and the
method choices in [docs/methods.md](docs/methods.md). The interactive
demo page is [docs/index.html](docs/index.html), self contained with no
external assets.

## Limits

- Two arms only. Multi arm tests need a different correction story.
- Normal approximations for power and proportion intervals. Very small
  counts or extreme rates want exact methods.
- The sequential boundary assumes the planned size was set before the
  first look. A plan invented after peeking does not restore alpha.
- Segment checks use the primary metric only and flag mix shifts; they
  do not estimate a mix adjusted effect.
- No Bayesian readout. The verdict is frequentist by design, since the
  guards above are statements about error rates under repeated checking.

## Roadmap

- Mix adjusted segment effect estimate alongside the Simpson flag.
- Exact binomial option for small counts.
- Group sequential designs with a fixed look schedule and futility
  boundaries.
- CUPED style variance reduction when pre period data is supplied.
