// Package glicko implements the Glicko-2 rating system as described in
// Mark Glickman's 2012 specification, "Example of the Glicko-2 system."
//
// Glicko-2 is a rating algorithm that tracks a player's strength (R), the
// uncertainty about that strength (RD), and a third quantity sigma (the
// rating volatility) that controls how quickly RD reacts to surprising
// results. A "rating period" is one batch of matches; Update consumes the
// player's matches in that period and returns the post-period rating.
package glicko

import "math"

// Tuning constants from the Glickman 2012 specification.
const (
	// Tau constrains how much the volatility may change per period. Smaller
	// values dampen surprise; larger values let sigma swing more freely.
	// Glickman recommends 0.3 - 1.2; 0.5 is a common default.
	Tau = 0.5

	// Epsilon is the convergence tolerance for the volatility iteration.
	Epsilon = 1e-6

	// Scale converts between the user-facing 1500-centered rating scale
	// and Glicko-2's internal mu/phi scale: mu = (R - 1500) / Scale.
	Scale = 173.7178
)

// Rating is one player's Glicko-2 state.
type Rating struct {
	R     float64 // rating, user-facing (centered at 1500)
	RD    float64 // rating deviation, user-facing
	Sigma float64 // volatility, internal-scale value (typical ~0.06)
}

// DefaultRating returns the conventional starting rating for a new player.
func DefaultRating() Rating {
	return Rating{R: 1500, RD: 350, Sigma: 0.06}
}

// Update returns the player's rating after one rating period of matches.
// scores parallels opponents; 1 = win, 0.5 = draw, 0 = loss.
//
// If opponents is empty (the player skipped the period), only RD changes,
// per Glickman §6 Step 6: phi increases by sqrt(phi^2 + sigma^2).
func Update(player Rating, opponents []Rating, scores []float64) Rating {
	if len(opponents) != len(scores) {
		panic("glicko: opponents and scores length mismatch")
	}

	// Step 2: convert to internal scale.
	phi := player.RD / Scale

	if len(opponents) == 0 {
		phiStar := math.Sqrt(phi*phi + player.Sigma*player.Sigma)
		return Rating{R: player.R, RD: phiStar * Scale, Sigma: player.Sigma}
	}

	mu := (player.R - 1500) / Scale

	n := len(opponents)
	gJ := make([]float64, n)
	eJ := make([]float64, n)
	for j, o := range opponents {
		muJ := (o.R - 1500) / Scale
		phiOJ := o.RD / Scale
		gJ[j] = g(phiOJ)
		eJ[j] = expected(mu, muJ, gJ[j])
	}

	// Step 3: variance v.
	var vInv float64
	for j := 0; j < n; j++ {
		vInv += gJ[j] * gJ[j] * eJ[j] * (1 - eJ[j])
	}
	v := 1.0 / vInv

	// Step 4: improvement Δ.
	var sum float64
	for j := 0; j < n; j++ {
		sum += gJ[j] * (scores[j] - eJ[j])
	}
	delta := v * sum

	// Step 5: volatility sigma' via Illinois iteration.
	sigmaPrime := newVolatility(player.Sigma, phi, v, delta)

	// Step 6: phi*.
	phiStar := math.Sqrt(phi*phi + sigmaPrime*sigmaPrime)

	// Step 7: phi' and mu'.
	phiPrime := 1.0 / math.Sqrt(1.0/(phiStar*phiStar)+1.0/v)
	muPrime := mu + phiPrime*phiPrime*sum

	// Step 8: convert back to user-facing scale.
	return Rating{
		R:     muPrime*Scale + 1500,
		RD:    phiPrime * Scale,
		Sigma: sigmaPrime,
	}
}

// g(phi) is the Glicko-2 dampener for an opponent's rating uncertainty.
func g(phi float64) float64 {
	return 1.0 / math.Sqrt(1.0+3.0*phi*phi/(math.Pi*math.Pi))
}

// expected is the modeled probability the player beats an opponent given
// their rating gap and the opponent's pre-computed g(phi).
func expected(mu, muJ, gJ float64) float64 {
	return 1.0 / (1.0 + math.Exp(-gJ*(mu-muJ)))
}

// newVolatility solves for sigma' using the Illinois bracketing method
// described in Glickman §6 Step 5. Converges in <10 iterations in practice.
func newVolatility(sigma, phi, v, delta float64) float64 {
	a := math.Log(sigma * sigma)

	// f is the function whose root is ln(sigma'^2).
	f := func(x float64) float64 {
		ex := math.Exp(x)
		num := ex * (delta*delta - phi*phi - v - ex)
		denom := 2.0 * (phi*phi + v + ex) * (phi*phi + v + ex)
		return num/denom - (x-a)/(Tau*Tau)
	}

	// Bracket the root: A holds the side where f(A) < 0, B where f(B) > 0.
	A := a
	var B float64
	if delta*delta > phi*phi+v {
		B = math.Log(delta*delta - phi*phi - v)
	} else {
		k := 1.0
		for f(a-k*Tau) < 0 {
			k++
		}
		B = a - k*Tau
	}

	fA := f(A)
	fB := f(B)

	// Illinois (modified false-position) iteration.
	for math.Abs(B-A) > Epsilon {
		C := A + (A-B)*fA/(fB-fA)
		fC := f(C)

		if fC*fB <= 0 {
			A = B
			fA = fB
		} else {
			fA = fA / 2.0
		}
		B = C
		fB = fC
	}

	return math.Exp(A / 2.0)
}
