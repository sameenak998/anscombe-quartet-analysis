package main

import (
	"fmt"
	"math"
	"testing"
	"time"
)

// TestRegressionCoefficients verifies that Go regression results match Python/R values
func TestRegressionCoefficients(t *testing.T) {
	type testCase struct {
		name              string
		x                 []float64
		y                 []float64
		expectedIntercept float64
		expectedSlope     float64
		expectedRSquared  float64
	}

	testCases := []testCase{
		{
			name:              "Set I",
			x:                 []float64{10, 8, 13, 9, 11, 14, 6, 4, 12, 7, 5},
			y:                 []float64{8.04, 6.95, 7.58, 8.81, 8.33, 9.96, 7.24, 4.26, 10.84, 4.82, 5.68},
			expectedIntercept: 3.0001,
			expectedSlope:     0.5001,
			expectedRSquared:  0.6665,
		},
		{
			name:              "Set II",
			x:                 []float64{10, 8, 13, 9, 11, 14, 6, 4, 12, 7, 5},
			y:                 []float64{9.14, 8.14, 8.74, 8.77, 9.26, 8.1, 6.13, 3.1, 9.13, 7.26, 4.74},
			expectedIntercept: 3.0010,
			expectedSlope:     0.5000,
			expectedRSquared:  0.6662,
		},
		{
			name:              "Set III",
			x:                 []float64{10, 8, 13, 9, 11, 14, 6, 4, 12, 7, 5},
			y:                 []float64{7.46, 6.77, 12.74, 7.11, 7.81, 8.84, 6.08, 5.39, 8.15, 6.42, 5.73},
			expectedIntercept: 3.0025,
			expectedSlope:     0.4997,
			expectedRSquared:  0.6663,
		},
		{
			name:              "Set IV",
			x:                 []float64{8, 8, 8, 8, 8, 8, 8, 19, 8, 8, 8},
			y:                 []float64{6.58, 5.76, 7.71, 8.84, 8.47, 7.04, 5.25, 12.5, 5.56, 7.91, 6.89},
			expectedIntercept: 3.0017,
			expectedSlope:     0.4999,
			expectedRSquared:  0.6667,
		},
	}

	fmt.Println("========================================")
	fmt.Println("Linear Regression Coefficients Test")
	fmt.Println("Comparing Go vs Python/R Results")
	fmt.Println("========================================")
	fmt.Println()

	tolerance := 0.001
	allPassed := true

	for _, tc := range testCases {
		intercept, slope, rSquared := LinearRegression(tc.x, tc.y)

		interceptMatch := math.Abs(intercept-tc.expectedIntercept) <= tolerance
		slopeMatch := math.Abs(slope-tc.expectedSlope) <= tolerance
		rSquaredMatch := math.Abs(rSquared-tc.expectedRSquared) <= tolerance

		testPassed := interceptMatch && slopeMatch && rSquaredMatch

		status := "✓ PASS"
		if !testPassed {
			status = "✗ FAIL"
			allPassed = false
			t.Errorf("%s failed", tc.name)
		}

		fmt.Printf("%s: %s\n", tc.name, status)
		fmt.Printf("  Intercept: %.4f (expected %.4f) %s\n",
			intercept, tc.expectedIntercept,
			ternary(interceptMatch, "✓", "✗"))
		fmt.Printf("  Slope:     %.4f (expected %.4f) %s\n",
			slope, tc.expectedSlope,
			ternary(slopeMatch, "✓", "✗"))
		fmt.Printf("  R²:        %.6f (expected %.6f) %s\n\n",
			rSquared, tc.expectedRSquared,
			ternary(rSquaredMatch, "✓", "✗"))
	}

	if !allPassed {
		t.Fatal("Some regression coefficient tests failed")
	}
}

// ternary helper for conditional string selection
func ternary(condition bool, trueVal, falseVal string) string {
	if condition {
		return trueVal
	}
	return falseVal
}

// BenchmarkCompleteAnalysis measures execution time for the entire Anscombe Quartet analysis
func BenchmarkCompleteAnalysis(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		datasets := GetAnscombeData()
		for j := range datasets {
			CalculateCorrelation(datasets[j].X, datasets[j].Y)
		}
	}
}

// TestExecutionTime measures and reports Go program execution time for the entire script
func TestExecutionTime(t *testing.T) {
	fmt.Println("========================================")
	fmt.Println("Execution Time Measurement (Go)")
	fmt.Println("========================================")
	fmt.Println()

	// Measure complete analysis execution time
	start := time.Now()
	datasets := GetAnscombeData()
	for i := range datasets {
		CalculateCorrelation(datasets[i].X, datasets[i].Y)
	}
	elapsed := time.Since(start)

	fmt.Printf("Go Complete Script Execution Time: %v\n", elapsed)
	fmt.Printf("Go Complete Script Execution Time: %.6f seconds\n\n", elapsed.Seconds())

}
