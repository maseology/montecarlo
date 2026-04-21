package jointdist

import "math"

// Nested transforms n variables such that 0.0 <= u1 <= ... <= un <= 1.0
func Nested(u ...float64) []float64 {
	f, d := 1., len(u)
	o := make([]float64, d)
	for i, v := range u {
		x := f * math.Pow(v, 1./float64(d-i))
		o[i] = x
		f *= x
	}
	return o
}

// NestedMai transforms n variables such that sum(u1,...,un) = 1.0 and are evenly distributed
// after: Mai, J., Craig, J. R., & Tolson, B. A. (2022). The pie sharing problem: Unbiased sampling of N+ 1 summative weights. Environmental Modelling & Software, 148, 105282.
// Note, N random numbers are supplied, but only N-1 are used, the Nth is the residual [0,1]
func NestedMai(u ...float64) []float64 {
	snr := func(N int, r float64) float64 {
		return 1. - math.Pow(1-r, 1/float64(N))
	}
	N := len(u)
	w, swj := make([]float64, N), 0.
	for j := range N - 1 {
		sw := 0.
		for i := range j {
			sw += w[i]
		}
		w[j] = (1. - sw) * snr(N-j-1, u[j])
		swj += w[j]
	}
	w[N-1] = (1. - swj)
	return w
}

// Nested2 transforms variables such that 0.0 <= u1 <= u2 <= 1.0
// page 53 in Lemieux, C., Monte Carlo and Quasi-Monte Carlo Sampling. Springer Science. 2009. 373pp.
func Nested2(u1, u2 float64) (float64, float64) {
	u2 = math.Sqrt(u2)
	u1 *= u2
	return u1, u2
}

// SumToOne creates n variable such that sum(u) = 1
func SumToOne(u ...float64) []float64 {
	s, o := 0., make([]float64, len(u))
	for _, v := range u {
		s += v
	}
	for i := range u {
		// if i == 0 {
		o[i] = u[i] / s
		// } else {
		// 	o[i] = o[i-1] + u[i]/s
		// }
	}
	return o
}
