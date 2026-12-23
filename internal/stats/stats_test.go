package stats

import (
	"math"
	"testing"
)

func close(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %.12g, want %.12g", name, got, want)
	}
}

func TestNormRoundTrip(t *testing.T) {
	for _, p := range []float64{0.001, 0.01, 0.1, 0.5, 0.9, 0.975, 0.999} {
		close(t, "round trip", NormCDF(NormInv(p)), p, 1e-12)
	}
	close(t, "NormInv 0.5", NormInv(0.5), 0, 1e-12)
}

func TestTwoProportionsHandWorked(t *testing.T) {
	// 100/1000 vs 120/1000: diff 0.02, pooled 0.11,
	// se pooled sqrt(0.11*0.89*0.002) = 0.01399, z = 1.429.
	r := TwoProportions(100, 1000, 120, 1000, 0.05)
	close(t, "diff", r.Diff, 0.02, 1e-12)
	close(t, "rel lift", r.RelLift, 0.20, 1e-12)
	close(t, "z", r.Z, 1.4293, 1e-3)
	if r.PValue < 0.15 || r.PValue > 0.16 {
		t.Errorf("p = %.4f, want about 0.153", r.PValue)
	}
	if r.DiffLo >= 0 || r.DiffHi <= 0 {
		t.Errorf("interval [%f, %f] should span zero", r.DiffLo, r.DiffHi)
	}
}

func TestWilsonBounds(t *testing.T) {
	lo, hi := Wilson(0, 100, 0.05)
	if lo != 0 || hi <= 0 || hi > 0.05 {
		t.Errorf("Wilson(0,100) = [%f, %f]", lo, hi)
	}
	lo, hi = Wilson(50, 100, 0.05)
	close(t, "wilson center", (lo+hi)/2, 0.5, 1e-9)
}

func TestWelchKnown(t *testing.T) {
	// Equal groups, diff 1, var 4 each, n 100 each: se sqrt(0.08)=0.2828,
	// t = 3.5355, df = 198.
	r := Welch(10, 4, 100, 11, 4, 100, 0.05)
	close(t, "t", r.T, 3.5355339059, 1e-9)
	close(t, "df", r.DF, 198, 1e-9)
	close(t, "cohen d", r.CohensD, 0.5, 1e-12)
	if r.PValue > 0.001 {
		t.Errorf("p = %.5f, want below 0.001", r.PValue)
	}
}

func TestTDistribution(t *testing.T) {
	close(t, "TCDF 0", TCDF(0, 5), 0.5, 1e-12)
	close(t, "symmetry", TCDF(-1.5, 12)+TCDF(1.5, 12), 1, 1e-12)
	// Large df approaches the normal.
	close(t, "large df", TQuantile(0.975, 100000), NormInv(0.975), 1e-3)
}

func TestPowerMonotonic(t *testing.T) {
	prev := 0.0
	for _, n := range []int64{100, 500, 1000, 5000, 20000} {
		p := PowerProportions(0.10, 0.12, n, n, 0.05)
		if p <= prev {
			t.Errorf("power not increasing at n=%d: %.4f after %.4f", n, p, prev)
		}
		prev = p
	}
	// No effect means power equals alpha.
	close(t, "null power", PowerProportions(0.1, 0.1, 1000, 1000, 0.05), 0.05, 1e-12)
}

func TestSampleSizeAndMDE(t *testing.T) {
	if n := SampleSizeProportions(0.10, 0.12, 0.05, 0.80); n != 3841 {
		t.Errorf("sample size = %d, want 3841", n)
	}
	mde := MDEProportions(0.10, 3841, 3841, 0.05, 0.80)
	// 0.12 over 0.10 is a 20 percent relative lift, so the detectable
	// lift at the planned n sits just under 20 percent.
	if mde < 0.19 || mde > 0.205 {
		t.Errorf("mde = %.4f, want about 0.20", mde)
	}
}

func TestSequentialBoundary(t *testing.T) {
	close(t, "boundary at 1", OBFBoundary(0.05, 1), NormInv(0.975), 1e-12)
	if OBFBoundary(0.05, 0.25) <= OBFBoundary(0.05, 0.5) {
		t.Error("earlier looks must face a higher boundary")
	}
	close(t, "spent at 1", OBFSpending(0.05, 1), 0.05, 1e-12)
	if OBFSpending(0.05, 0.5) >= 0.05 {
		t.Error("spent alpha before the end must stay below alpha")
	}
}

func TestSRM(t *testing.T) {
	chi2, p := SRM(5000, 5000, 0.5)
	close(t, "chi2 balanced", chi2, 0, 1e-12)
	close(t, "p balanced", p, 1, 1e-12)
	_, p = SRM(10000, 13000, 0.5)
	if p >= 0.001 {
		t.Errorf("p = %g, want below 0.001", p)
	}
	// A planned 90/10 split read at 90/10 is clean.
	_, p = SRM(9000, 1000, 0.1)
	close(t, "planned split p", p, 1, 1e-12)
}

func TestCorrections(t *testing.T) {
	holm := Holm([]float64{0.01, 0.04, 0.03})
	want := []float64{0.03, 0.06, 0.06}
	for i := range want {
		close(t, "holm", holm[i], want[i], 1e-12)
	}
	bh := BenjaminiHochberg([]float64{0.01, 0.04, 0.03})
	wantBH := []float64{0.03, 0.04, 0.04}
	for i := range wantBH {
		close(t, "bh", bh[i], wantBH[i], 1e-12)
	}
	// Adjusted values never drop below the raw value.
	raw := []float64{0.2, 0.001, 0.9, 0.05}
	for i, adj := range Holm(raw) {
		if adj < raw[i] || adj > 1 {
			t.Errorf("holm[%d] = %f out of range", i, adj)
		}
	}
}

func TestSmallTailProbabilitiesStayPositive(t *testing.T) {
	if p := TwoSidedP(10); !(p > 1.52e-23 && p < 1.53e-23) {
		t.Fatalf("two-sided normal tail: %g", p)
	}
	if p := OBFSpending(0.05, 0.04); !(p > 0 && p < 1e-20) {
		t.Fatalf("early cutoff: %g", p)
	}
	r := Welch(0, 1, 100, 2, 1, 100, 0.05)
	if !(r.PValue > 0 && r.PValue < 1e-20) {
		t.Fatalf("Welch tail: %g", r.PValue)
	}
}
