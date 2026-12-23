// Package stats holds the distribution math and test statistics used by
// abverdict. Everything is standard library only and deterministic: the
// normal CDF comes from math.Erf, the inverse normal uses a rational
// approximation refined with Newton steps, and the Student t CDF uses the
// regularized incomplete beta function evaluated by continued fraction.
package stats

import "math"

// NormCDF is the standard normal cumulative distribution function.
func NormCDF(z float64) float64 {
	return 0.5 * math.Erfc(-z/math.Sqrt2)
}

// NormPDF is the standard normal density.
func NormPDF(z float64) float64 {
	return math.Exp(-0.5*z*z) / math.Sqrt(2*math.Pi)
}

// NormInv is the inverse standard normal CDF (probit). It uses the Acklam
// rational approximation followed by two Newton refinements, which brings
// the result to near machine precision over the range used here.
func NormInv(p float64) float64 {
	if p <= 0 {
		return math.Inf(-1)
	}
	if p >= 1 {
		return math.Inf(1)
	}
	a := []float64{-3.969683028665376e+01, 2.209460984245205e+02, -2.759285984469534e+02, 1.383577518672690e+02, -3.066479806614716e+01, 2.506628277459239e+00}
	b := []float64{-5.447609879822406e+01, 1.615858368580409e+02, -1.556989798598866e+02, 6.680131188771972e+01, -1.328068155288572e+01}
	c := []float64{-7.784894002430293e-03, -3.223964580411365e-01, -2.400758277161838e+00, -2.549732539343734e+00, 4.374664141464968e+00, 2.938163982698783e+00}
	d := []float64{7.784695709041462e-03, 3.224671290700398e-01, 2.445134137142996e+00, 3.754408661907416e+00}
	const plow = 0.02425
	const phigh = 1 - plow
	var x float64
	switch {
	case p < plow:
		q := math.Sqrt(-2 * math.Log(p))
		x = (((((c[0]*q+c[1])*q+c[2])*q+c[3])*q+c[4])*q + c[5]) /
			((((d[0]*q+d[1])*q+d[2])*q+d[3])*q + 1)
	case p <= phigh:
		q := p - 0.5
		r := q * q
		x = (((((a[0]*r+a[1])*r+a[2])*r+a[3])*r+a[4])*r + a[5]) * q /
			(((((b[0]*r+b[1])*r+b[2])*r+b[3])*r+b[4])*r + 1)
	default:
		q := math.Sqrt(-2 * math.Log(1-p))
		x = -(((((c[0]*q+c[1])*q+c[2])*q+c[3])*q+c[4])*q + c[5]) /
			((((d[0]*q+d[1])*q+d[2])*q+d[3])*q + 1)
	}
	for i := 0; i < 2; i++ {
		x -= (NormCDF(x) - p) / NormPDF(x)
	}
	return x
}

// TwoSidedP converts a z statistic to a two sided p value.
func TwoSidedP(z float64) float64 {
	return math.Erfc(math.Abs(z) / math.Sqrt2)
}

// Wilson returns the Wilson score interval for a binomial proportion.
func Wilson(successes, n int64, alpha float64) (lo, hi float64) {
	if n <= 0 {
		return 0, 0
	}
	z := NormInv(1 - alpha/2)
	p := float64(successes) / float64(n)
	nf := float64(n)
	denom := 1 + z*z/nf
	center := (p + z*z/(2*nf)) / denom
	half := z * math.Sqrt(p*(1-p)/nf+z*z/(4*nf*nf)) / denom
	return math.Max(0, center-half), math.Min(1, center+half)
}

// PropResult is the outcome of a two proportion comparison. Control is
// group 1 and treatment is group 2 throughout the project, so Diff and
// RelLift read as treatment minus control.
type PropResult struct {
	P1, P2               float64
	Diff                 float64 // absolute difference p2 - p1
	RelLift              float64 // Diff / P1, NaN when P1 is zero
	Z                    float64 // pooled two proportion z statistic
	PValue               float64
	SEDiff               float64 // unpooled standard error of Diff
	DiffLo               float64
	DiffHi               float64
	RelLo                float64 // log risk ratio interval, NaN when a count is zero
	RelHi                float64
	CohensH              float64
	Wilson1Lo, Wilson1Hi float64
	Wilson2Lo, Wilson2Hi float64
}

// TwoProportions runs the pooled z test for significance and the unpooled
// Wald interval for the difference, plus a log risk ratio interval for the
// relative lift. Mixing pooled for the test and unpooled for the interval
// is the standard textbook pairing.
func TwoProportions(x1, n1, x2, n2 int64, alpha float64) PropResult {
	p1 := float64(x1) / float64(n1)
	p2 := float64(x2) / float64(n2)
	diff := p2 - p1
	pooled := float64(x1+x2) / float64(n1+n2)
	sePooled := math.Sqrt(pooled * (1 - pooled) * (1/float64(n1) + 1/float64(n2)))
	z := 0.0
	if sePooled > 0 {
		z = diff / sePooled
	}
	seDiff := math.Sqrt(p1*(1-p1)/float64(n1) + p2*(1-p2)/float64(n2))
	zc := NormInv(1 - alpha/2)
	r := PropResult{
		P1: p1, P2: p2, Diff: diff, Z: z, PValue: TwoSidedP(z),
		SEDiff: seDiff, DiffLo: diff - zc*seDiff, DiffHi: diff + zc*seDiff,
		CohensH: 2*math.Asin(math.Sqrt(p2)) - 2*math.Asin(math.Sqrt(p1)),
	}
	r.Wilson1Lo, r.Wilson1Hi = Wilson(x1, n1, alpha)
	r.Wilson2Lo, r.Wilson2Hi = Wilson(x2, n2, alpha)
	if p1 > 0 {
		r.RelLift = diff / p1
	} else {
		r.RelLift = math.NaN()
	}
	if x1 > 0 && x2 > 0 {
		rr := p2 / p1
		seLog := math.Sqrt((1-p1)/(float64(n1)*p1) + (1-p2)/(float64(n2)*p2))
		r.RelLo = math.Exp(math.Log(rr)-zc*seLog) - 1
		r.RelHi = math.Exp(math.Log(rr)+zc*seLog) - 1
	} else {
		r.RelLo, r.RelHi = math.NaN(), math.NaN()
	}
	return r
}

// MeanResult is the outcome of a Welch two sample comparison.
type MeanResult struct {
	Diff    float64
	RelLift float64 // Diff / mean1, NaN when mean1 is zero
	T       float64
	DF      float64
	PValue  float64
	SEDiff  float64
	DiffLo  float64
	DiffHi  float64
	CohensD float64
	HedgesG float64
}

// Welch compares two means with unequal variances. Variances are sample
// variances of each group.
func Welch(mean1, var1 float64, n1 int64, mean2, var2 float64, n2 int64, alpha float64) MeanResult {
	diff := mean2 - mean1
	a := var1 / float64(n1)
	b := var2 / float64(n2)
	se := math.Sqrt(a + b)
	t := 0.0
	if se > 0 {
		t = diff / se
	}
	df := 0.0
	if a+b > 0 {
		df = (a + b) * (a + b) / (a*a/float64(n1-1) + b*b/float64(n2-1))
	}
	p := 1.0
	if df > 0 {
		// Evaluate the two-sided tail directly. Subtracting a CDF
		// rounded to one can report zero at an early look.
		p = regIncompleteBeta(df/(df+t*t), df/2, 0.5)
	}
	tc := TQuantile(1-alpha/2, df)
	pooledSD := math.Sqrt(((float64(n1)-1)*var1 + (float64(n2)-1)*var2) / float64(n1+n2-2))
	d := 0.0
	if pooledSD > 0 {
		d = diff / pooledSD
	}
	// Hedges small sample correction factor.
	j := 1 - 3/(4*float64(n1+n2)-9)
	r := MeanResult{
		Diff: diff, T: t, DF: df, PValue: p, SEDiff: se,
		DiffLo: diff - tc*se, DiffHi: diff + tc*se,
		CohensD: d, HedgesG: d * j,
	}
	if mean1 != 0 {
		r.RelLift = diff / mean1
	} else {
		r.RelLift = math.NaN()
	}
	return r
}

// TCDF is the Student t cumulative distribution function, evaluated through
// the regularized incomplete beta function.
func TCDF(t, df float64) float64 {
	if df <= 0 {
		return NormCDF(t)
	}
	x := df / (df + t*t)
	ib := regIncompleteBeta(x, df/2, 0.5)
	if t >= 0 {
		return 1 - 0.5*ib
	}
	return 0.5 * ib
}

// TQuantile inverts TCDF by bisection. The bracket is wide and the loop
// count fixed, so the result is deterministic.
func TQuantile(p, df float64) float64 {
	if df <= 0 {
		return NormInv(p)
	}
	lo, hi := -100.0, 100.0
	for i := 0; i < 200; i++ {
		mid := 0.5 * (lo + hi)
		if TCDF(mid, df) < p {
			lo = mid
		} else {
			hi = mid
		}
	}
	return 0.5 * (lo + hi)
}

func regIncompleteBeta(x, a, b float64) float64 {
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}
	lnBeta := lgamma(a) + lgamma(b) - lgamma(a+b)
	front := math.Exp(a*math.Log(x) + b*math.Log(1-x) - lnBeta)
	if x < (a+1)/(a+b+2) {
		return front * betaContinuedFraction(x, a, b) / a
	}
	return 1 - front*betaContinuedFraction(1-x, b, a)/b
}

func betaContinuedFraction(x, a, b float64) float64 {
	const maxIter = 300
	const eps = 3e-14
	const tiny = 1e-300
	qab := a + b
	qap := a + 1
	qam := a - 1
	c := 1.0
	d := 1 - qab*x/qap
	if math.Abs(d) < tiny {
		d = tiny
	}
	d = 1 / d
	h := d
	for m := 1; m <= maxIter; m++ {
		mf := float64(m)
		m2 := 2 * mf
		aa := mf * (b - mf) * x / ((qam + m2) * (a + m2))
		d = 1 + aa*d
		if math.Abs(d) < tiny {
			d = tiny
		}
		c = 1 + aa/c
		if math.Abs(c) < tiny {
			c = tiny
		}
		d = 1 / d
		h *= d * c
		aa = -(a + mf) * (qab + mf) * x / ((a + m2) * (qap + m2))
		d = 1 + aa*d
		if math.Abs(d) < tiny {
			d = tiny
		}
		c = 1 + aa/c
		if math.Abs(c) < tiny {
			c = tiny
		}
		d = 1 / d
		delta := d * c
		h *= delta
		if math.Abs(delta-1) < eps {
			break
		}
	}
	return h
}

func lgamma(x float64) float64 {
	v, _ := math.Lgamma(x)
	return v
}

// PowerProportions returns the power of the two sided two proportion z
// test at the given group sizes and true rates, using the normal
// approximation with the alternative standard error.
func PowerProportions(p1, p2 float64, n1, n2 int64, alpha float64) float64 {
	diff := math.Abs(p2 - p1)
	se := math.Sqrt(p1*(1-p1)/float64(n1) + p2*(1-p2)/float64(n2))
	if se == 0 {
		return alpha
	}
	zc := NormInv(1 - alpha/2)
	return NormCDF(diff/se-zc) + NormCDF(-diff/se-zc)
}

// SampleSizeProportions returns the per group size needed for equal groups
// to detect p1 to p2 with the given alpha and power. This is the standard
// pooled null plus unpooled alternative formula.
func SampleSizeProportions(p1, p2, alpha, power float64) int64 {
	diff := math.Abs(p2 - p1)
	if diff == 0 {
		return 0
	}
	za := NormInv(1 - alpha/2)
	zb := NormInv(power)
	pbar := 0.5 * (p1 + p2)
	num := za*math.Sqrt(2*pbar*(1-pbar)) + zb*math.Sqrt(p1*(1-p1)+p2*(1-p2))
	return int64(math.Ceil(num * num / (diff * diff)))
}

// PowerMeans returns normal approximation power for a mean difference with
// a common standard deviation and the given group sizes.
func PowerMeans(diff, sd float64, n1, n2 int64, alpha float64) float64 {
	se := sd * math.Sqrt(1/float64(n1)+1/float64(n2))
	if se == 0 {
		return alpha
	}
	zc := NormInv(1 - alpha/2)
	d := math.Abs(diff) / se
	return NormCDF(d-zc) + NormCDF(-d-zc)
}

// SampleSizeMeans returns the per group size for equal groups to detect a
// mean difference with a common standard deviation.
func SampleSizeMeans(diff, sd, alpha, power float64) int64 {
	if diff == 0 || sd <= 0 {
		return 0
	}
	za := NormInv(1 - alpha/2)
	zb := NormInv(power)
	n := 2 * math.Pow((za+zb)*sd/math.Abs(diff), 2)
	return int64(math.Ceil(n))
}

// MDEProportions solves for the smallest relative lift over p1 that the
// current group sizes can detect at the target power, by bisection on the
// power function. It returns the relative lift, so 0.05 means 5 percent.
func MDEProportions(p1 float64, n1, n2 int64, alpha, power float64) float64 {
	if p1 <= 0 || p1 >= 1 {
		return math.NaN()
	}
	lo, hi := 0.0, (1-p1)/p1
	if PowerProportions(p1, 1, n1, n2, alpha) < power {
		return math.NaN()
	}
	for i := 0; i < 100; i++ {
		mid := 0.5 * (lo + hi)
		if PowerProportions(p1, p1*(1+mid), n1, n2, alpha) < power {
			lo = mid
		} else {
			hi = mid
		}
	}
	return 0.5 * (lo + hi)
}

// MDEMeans returns the smallest absolute mean difference detectable at the
// current group sizes under the normal approximation.
func MDEMeans(sd float64, n1, n2 int64, alpha, power float64) float64 {
	za := NormInv(1 - alpha/2)
	zb := NormInv(power)
	return (za + zb) * sd * math.Sqrt(1/float64(n1)+1/float64(n2))
}

// OBFSpending is the Lan and DeMets O'Brien-Fleming type alpha spending
// function: the total alpha spent by information fraction t.
func OBFSpending(alpha, t float64) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return alpha
	}
	z := NormInv(1-alpha/2) / math.Sqrt(t)
	return TwoSidedP(z)
}

// OBFBoundary is the z boundary at information fraction t under the same
// spending function. At t below 1 the boundary sits well above the fixed
// horizon critical value, which is the peeking guard.
func OBFBoundary(alpha, t float64) float64 {
	if t >= 1 {
		return NormInv(1 - alpha/2)
	}
	if t <= 0 {
		return math.Inf(1)
	}
	return NormInv(1-alpha/2) / math.Sqrt(t)
}

// SRM runs the sample ratio mismatch chi square check with one degree of
// freedom. expectedShare is the planned treatment share of total traffic.
func SRM(nControl, nTreatment int64, expectedShare float64) (chi2, p float64) {
	total := float64(nControl + nTreatment)
	expT := total * expectedShare
	expC := total * (1 - expectedShare)
	chi2 = math.Pow(float64(nTreatment)-expT, 2)/expT +
		math.Pow(float64(nControl)-expC, 2)/expC
	// One degree of freedom: p = erfc(sqrt(chi2/2)).
	p = math.Erfc(math.Sqrt(chi2 / 2))
	return chi2, p
}
