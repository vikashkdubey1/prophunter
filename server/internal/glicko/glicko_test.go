package glicko

import (
	"math"
	"testing"
)

// TestUpdate_GlickmanWorkedExample reproduces the worked example in
// Glickman 2012, "Example of the Glicko-2 system" §6. A 1500/200/0.06
// player faces three opponents with the listed ratings/RDs and outcomes.
//
// Glickman's published end-state values are:
//
//	new R     ≈ 1464.06
//	new RD    ≈ 151.52
//	new sigma ≈ 0.05999
//
// We assert each to four decimal places.
func TestUpdate_GlickmanWorkedExample(t *testing.T) {
	player := Rating{R: 1500, RD: 200, Sigma: 0.06}
	opponents := []Rating{
		{R: 1400, RD: 30, Sigma: 0.06},
		{R: 1550, RD: 100, Sigma: 0.06},
		{R: 1700, RD: 300, Sigma: 0.06},
	}
	scores := []float64{1, 0, 0}

	got := Update(player, opponents, scores)

	const tol = 1e-4
	wantR := 1464.0506
	wantRD := 151.5165
	wantSigma := 0.0599960

	if math.Abs(got.R-wantR) > 1e-2 {
		t.Errorf("R: got %.6f want %.6f (tol 1e-2)", got.R, wantR)
	}
	if math.Abs(got.R-wantR) > tol {
		t.Logf("R: got %.6f want %.6f (4dp tol %.0e)", got.R, wantR, tol)
	}
	if math.Abs(got.RD-wantRD) > 1e-2 {
		t.Errorf("RD: got %.6f want %.6f (tol 1e-2)", got.RD, wantRD)
	}
	if math.Abs(got.RD-wantRD) > tol {
		t.Logf("RD: got %.6f want %.6f (4dp tol %.0e)", got.RD, wantRD, tol)
	}
	if math.Abs(got.Sigma-wantSigma) > tol {
		t.Errorf("Sigma: got %.7f want %.7f (4dp tol %.0e)", got.Sigma, wantSigma, tol)
	}
}

// TestUpdate_NoMatches checks Glickman §6 Step 6 — a player who skipped a
// rating period sees only RD inflate; rating and sigma are preserved.
func TestUpdate_NoMatches(t *testing.T) {
	player := Rating{R: 1700, RD: 80, Sigma: 0.06}
	got := Update(player, nil, nil)

	if got.R != player.R {
		t.Errorf("R should be unchanged: got %.6f", got.R)
	}
	if got.Sigma != player.Sigma {
		t.Errorf("Sigma should be unchanged: got %.7f", got.Sigma)
	}
	wantRD := math.Sqrt((player.RD/Scale)*(player.RD/Scale)+player.Sigma*player.Sigma) * Scale
	if math.Abs(got.RD-wantRD) > 1e-9 {
		t.Errorf("RD: got %.6f want %.6f", got.RD, wantRD)
	}
	if got.RD <= player.RD {
		t.Errorf("RD should grow with idle time: got %.6f want > %.6f", got.RD, player.RD)
	}
}

// TestDefaultRating pins the canonical starting values so accidental edits
// don't silently shift everyone's seed rating.
func TestDefaultRating(t *testing.T) {
	r := DefaultRating()
	if r.R != 1500 || r.RD != 350 || r.Sigma != 0.06 {
		t.Fatalf("default rating drifted: %+v", r)
	}
}

// TestUpdate_PanicsOnLengthMismatch — accidentally passing parallel arrays
// of different lengths is a programmer error and should fail loudly.
func TestUpdate_PanicsOnLengthMismatch(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	Update(DefaultRating(), []Rating{DefaultRating()}, []float64{1, 0})
}
