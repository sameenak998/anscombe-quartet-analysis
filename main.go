// The Anscombe Quartet in Go
// demonstration data from
// Anscombe, F. J. 1973, February. Graphs in statistical analysis.
// The American Statistician 27: 17–21.

package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/montanaflynn/stats"
)

// AnscombeDataSet represents a single set in the Anscombe Quartet
type AnscombeDataSet struct {
	Name      string
	X         []float64
	Y         []float64
	Intercept float64
	Slope     float64
	RSquared  float64
}

// LinearRegression calculates linear regression coefficients using least squares
func LinearRegression(x, y []float64) (intercept, slope, rSquared float64) {
	n := float64(len(x))
	if n == 0 {
		return 0, 0, 0
	}

	// Calculate means
	sumX := 0.0
	sumY := 0.0
	for i := range x {
		sumX += x[i]
		sumY += y[i]
	}
	meanX := sumX / n
	meanY := sumY / n

	// Calculate slope and intercept
	numerator := 0.0
	denominator := 0.0
	for i := range x {
		numerator += (x[i] - meanX) * (y[i] - meanY)
		denominator += (x[i] - meanX) * (x[i] - meanX)
	}

	slope = numerator / denominator
	intercept = meanY - slope*meanX

	// Calculate R-squared
	ssRes := 0.0 // Sum of squares of residuals
	ssTot := 0.0 // Total sum of squares
	for i := range y {
		predicted := intercept + slope*x[i]
		ssRes += (y[i] - predicted) * (y[i] - predicted)
		ssTot += (y[i] - meanY) * (y[i] - meanY)
	}
	rSquared = 1 - (ssRes / ssTot)

	return intercept, slope, rSquared
}

// GetAnscombeData returns all four datasets from the Anscombe Quartet
func GetAnscombeData() [4]AnscombeDataSet {
	x1 := []float64{10, 8, 13, 9, 11, 14, 6, 4, 12, 7, 5}
	y1 := []float64{8.04, 6.95, 7.58, 8.81, 8.33, 9.96, 7.24, 4.26, 10.84, 4.82, 5.68}

	x2 := []float64{10, 8, 13, 9, 11, 14, 6, 4, 12, 7, 5}
	y2 := []float64{9.14, 8.14, 8.74, 8.77, 9.26, 8.1, 6.13, 3.1, 9.13, 7.26, 4.74}

	x3 := []float64{10, 8, 13, 9, 11, 14, 6, 4, 12, 7, 5}
	y3 := []float64{7.46, 6.77, 12.74, 7.11, 7.81, 8.84, 6.08, 5.39, 8.15, 6.42, 5.73}

	x4 := []float64{8, 8, 8, 8, 8, 8, 8, 19, 8, 8, 8}
	y4 := []float64{6.58, 5.76, 7.71, 8.84, 8.47, 7.04, 5.25, 12.5, 5.56, 7.91, 6.89}

	datasets := [4]AnscombeDataSet{
		{Name: "Set I", X: x1, Y: y1},
		{Name: "Set II", X: x2, Y: y2},
		{Name: "Set III", X: x3, Y: y3},
		{Name: "Set IV", X: x4, Y: y4},
	}

	// Calculate regression coefficients for each dataset
	for i := range datasets {
		datasets[i].Intercept, datasets[i].Slope, datasets[i].RSquared =
			LinearRegression(datasets[i].X, datasets[i].Y)
	}

	return datasets
}

// CalculateCorrelation calculates Pearson correlation coefficient using the stats package
func CalculateCorrelation(x, y []float64) float64 {
	correlation, err := stats.Pearson(x, y)
	if err != nil {
		// Fallback to manual calculation if stats package fails
		return ManualPearsonCorrelation(x, y)
	}
	return correlation
}

// ManualPearsonCorrelation calculates Pearson correlation coefficient manually
func ManualPearsonCorrelation(x, y []float64) float64 {
	n := float64(len(x))
	if n == 0 {
		return 0
	}

	sumX := 0.0
	sumY := 0.0
	for i := range x {
		sumX += x[i]
		sumY += y[i]
	}
	meanX := sumX / n
	meanY := sumY / n

	numerator := 0.0
	denomX := 0.0
	denomY := 0.0
	for i := range x {
		dx := x[i] - meanX
		dy := y[i] - meanY
		numerator += dx * dy
		denomX += dx * dx
		denomY += dy * dy
	}

	return numerator / math.Sqrt(denomX*denomY)
}

func main() {
	datasets := GetAnscombeData()

	fmt.Println("========================================")
	fmt.Println("The Anscombe Quartet - Go Implementation")
	fmt.Println("========================================")
	fmt.Println()

	for _, ds := range datasets {
		fmt.Printf("%s Analysis:\n", ds.Name)
		fmt.Printf("  Regression Equation: y = %.4f + %.4f * x\n", ds.Intercept, ds.Slope)
		fmt.Printf("  R-squared: %.6f\n", ds.RSquared)

		// Calculate correlation using the stats package
		correlation := CalculateCorrelation(ds.X, ds.Y)
		fmt.Printf("  Correlation: %.6f\n\n", correlation)
	}

	// Summary statistics across all sets
	fmt.Println("Summary Comparison:")
	fmt.Println("All four sets have approximately the same:")
	fmt.Printf("  - Intercept: %.4f\n", datasets[0].Intercept)
	fmt.Printf("  - Slope: %.4f\n", datasets[0].Slope)
	fmt.Printf("  - R-squared: %.6f\n\n", datasets[0].RSquared)

	fmt.Println("This demonstrates why data visualization is important!")
	fmt.Println("All four sets have identical regression lines,")
	fmt.Println("but their scatter plots reveal very different patterns.")

	// Save results to file in the script directory
	scriptDir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting working directory: %v\n", err)
		return
	}

	outputFile := filepath.Join(scriptDir, "anscombe_go_results.txt")
	f, err := os.Create(outputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
		return
	}
	defer f.Close()

	fmt.Fprintf(f, "========================================\n")
	fmt.Fprintf(f, "The Anscombe Quartet - Go Implementation\n")
	fmt.Fprintf(f, "========================================\n\n")

	for _, ds := range datasets {
		fmt.Fprintf(f, "%s Analysis:\n", ds.Name)
		fmt.Fprintf(f, "  Regression Equation: y = %.4f + %.4f * x\n", ds.Intercept, ds.Slope)
		fmt.Fprintf(f, "  R-squared: %.6f\n", ds.RSquared)
		correlation := CalculateCorrelation(ds.X, ds.Y)
		fmt.Fprintf(f, "  Correlation: %.6f\n\n", correlation)
	}

	fmt.Printf("Results saved to: %s\n", outputFile)
}
