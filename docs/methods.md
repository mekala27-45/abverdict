# Methods

## Proportions

Significance uses the pooled two proportion z test. The absolute
difference interval uses the unpooled standard error, and the relative
lift interval uses the log risk ratio method. Pooling for the test and
not for the interval is the standard pairing: the test assumes the null,
the interval does not. Per group rates carry Wilson score intervals,
which behave at boundary rates where the Wald interval collapses. Effect
size is Cohen h.

## Continuous metrics

Welch t test with Welch-Satterthwaite degrees of freedom, so unequal
variances and unequal group sizes are the normal case rather than an
exception. The t CDF is evaluated through the regularized incomplete
beta function. Effect size is Hedges g with the small sample correction.

## Power, sample size, detectable lift

Sample size for proportions uses the pooled null plus unpooled
alternative formula. For means, the common standard deviation formula.
Power uses the alternative standard error with both tails. The minimum
detectable relative lift at the current sample size is solved by
bisection on the power function, so it is exactly the lift whose power
equals the target, not an approximation of it.

Worked check: baseline 10 percent to 12 percent at alpha 0.05 and power
0.80 needs 3841 per group, and power at that size is 0.8003. A mean
difference of 0.5 with standard deviation 2 needs 252 per group.

## Sequential monitoring

Information fraction is current average group size over planned group
size. The Lan and DeMets O'Brien-Fleming type spending function spends
alpha slowly early: at information fraction 0.25 only about 0.000089 of
a 0.05 alpha is spent, and the boundary is z 3.92. At fraction 0.5 the
boundary is z 2.77, at 0.75 it is z 2.26, and at the planned end it is
the familiar 1.96. These are normal equivalents. Compare the two-sided
p-value for the primary test with the current cutoff. With four degrees
of freedom, a Welch t statistic of 2 gives p around 0.116, so it does
not clear a 0.05 final cutoff.

The interim rule uses the cumulative spending function at the reported
fraction. It does not calibrate joint crossing probabilities for an
entire schedule of repeated looks.

## Segments and Simpson check

Each segment gets its own effect and a Holm corrected p value across
segments. The Simpson check compares the overall sign with the traffic
weighted segment sign, and with the traffic share moving opposite to the
total. A sign disagreement means the mix of who showed up changed
between arms, and the total is measuring the mix as much as the
treatment. The ship call is held, not reversed, because the right next
step is explaining the shift.

## Multiple metrics

The primary metric is tested at full alpha. Secondary metrics get Holm
adjusted p values, which control the family wise error rate and dominate
plain Bonferroni, plus Benjamini-Hochberg q values for readers who
prefer false discovery rate control. Harm is directional: a significant
increase in a lower is better metric such as error rate counts, and a
significant improvement does not block shipping.

## Sample ratio mismatch

Chi square with one degree of freedom against the planned treatment
share. The thresholds follow common experimentation practice: below
p 0.001 the readout is held, between 0.001 and 0.01 it warns. At large
sample sizes tiny absolute imbalances cross these lines, which is the
point: at that scale a real assignment bug is the likely cause, not luck.
