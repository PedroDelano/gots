package polyfit_test

import (
	"fmt"
	"math"

	"example.com/polyfit"
)

func ExamplePolyfit() {
	p, _ := polyfit.Polyfit([]float64{0, 1, 2, 3}, []float64{1, 3, 5, 7}, 1)
	fmt.Printf("%.6f\n", p)
	_, err := polyfit.Polyfit([]float64{1, 1, 1}, []float64{1, 2, 3}, 1)
	fmt.Println(err)
	// Output:
	// [2.000000 1.000000]
	// polyfit: the x values cannot determine 2 coefficients
}

func ExamplePolynomialFit() {
	p, _ := polyfit.PolynomialFit([]float64{2, 4, 6, 8}, 1)
	for i := range p {
		p[i] = math.Round(p[i]*1e6)/1e6 + 0 // + 0 turns -0 into 0
	}
	fmt.Println(p)
	// Output: [2 0]
}

func ExamplePolyval() {
	fmt.Println(polyfit.Polyval([]float64{1, 0, -1}, []float64{0, 1, 2, 3}))
	// Output: [-1 0 3 8]
}
