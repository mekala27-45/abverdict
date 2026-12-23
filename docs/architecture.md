# Architecture

abverdict is a small pipeline with one direction of flow:

```
readout JSON -> experiment (decode, defaults, validate)
             -> analyze (guards, verdict, plain language)
             -> report (markdown, html, json from one result)
```

## Decisions

**Refuse, do not guess.** Decoding rejects unknown fields so a typo like
`alpah` cannot silently drop the alpha setting. Validation collects every
problem and returns them together. A verdict built on a malformed readout
is worse than no verdict, and a full problem list fixes the file in one
pass instead of five.

**Guard order is the product.** Sample ratio mismatch first, because
broken assignment invalidates the comparison itself. Sequential boundary
second, because a result that has not earned its alpha cannot ship no
matter how good it looks. Significance and practical size third. Segment
and secondary holds last, applied to a ship call that survived the rest.
Each guard appends its reason, so the report shows the whole chain.

**One result object, three renderings.** Markdown, HTML, and JSON all
render from the same `analyze.Result`. The formats cannot drift, and the
HTML renderer escapes every interpolated value and emits no scripts, so
an experiment name is data, never markup.

**Standard library only.** The normal CDF comes from `math.Erfc`, the
inverse normal is a rational approximation with Newton refinement, and
the Student t CDF uses the regularized incomplete beta function by
continued fraction. Each piece is checked against known constants in the
eval gates, which is the price of owning the math: the constants are the
contract.

**Deterministic everywhere.** No randomness, no clock, no map iteration
in output paths. The same readout always produces byte identical reports,
which makes readout diffs in review meaningful.

## Tradeoffs

Normal approximations keep power and sample size closed form and fast,
at some accuracy cost for tiny counts. The sequential boundary uses the
spending function form rather than a fixed look schedule, which fits how
teams actually check dashboards, at the cost of assuming the planned size
was honest. Post hoc power at the observed effect is reported because
readers ask for it, but the design numbers that drive the verdict are
power at the lift worth shipping and the detectable lift at current size.
