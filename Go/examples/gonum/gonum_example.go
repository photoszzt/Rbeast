package main

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	"time"

	rbeast "github.com/zhaokg/Rbeast/Go"
	"gonum.org/v1/gonum/mat"
	"gonum.org/v1/gonum/stat"
)

func main() {
	fmt.Println("BEAST Go Bindings with Gonum Integration")
	fmt.Println("========================================")
	fmt.Println("Version:", rbeast.Version())
	fmt.Println()

	rand.Seed(time.Now().UnixNano())

	// Example 1: Basic Gonum integration
	fmt.Println("=== Example 1: Basic Gonum Integration ===")

	// Create synthetic time series using Gonum
	n := 120 // 10 years of monthly data
	data := make([]float64, n)
	timePoints := make([]float64, n)

	for i := 0; i < n; i++ {
		t := float64(i)
		timePoints[i] = 2000.0 + t/12.0 // Years from 2000

		// Complex time series with trend, seasonality, and changepoints
		trend := 100.0 + 0.5*t
		if i > 60 { // Changepoint at 5 years
			trend += 2.0 * (t - 60)
		}

		seasonal := 10*math.Sin(2*math.Pi*t/12) + 5*math.Cos(4*math.Pi*t/12)
		noise := 2 * (rand.Float64() - 0.5)

		data[i] = trend + seasonal + noise
	}

	// Convert to Gonum vectors
	dataVec := rbeast.VecFromSlice(data)
	timeVec := rbeast.VecFromSlice(timePoints)

	fmt.Printf("Created synthetic time series: %d observations\n", dataVec.Len())
	fmt.Printf("Time range: %.1f - %.1f\n", timeVec.AtVec(0), timeVec.AtVec(timeVec.Len()-1))

	// Configure BEAST options
	options := &rbeast.BeastOptions{
		Season:     "harmonic",
		Start:      2000.0,
		DeltaT:     1.0 / 12.0, // Monthly data
		Period:     1.0,        // Annual cycle
		MaxKnotNum: 10,
		Quiet:      false,
	}

	// Run BEAST analysis with Gonum integration
	fmt.Println("Running BEAST analysis with Gonum integration...")
	result, err := rbeast.BeastWithGonum(dataVec, options)
	if err != nil {
		log.Printf("Analysis failed: %v", err)
		return
	}

	// Display comprehensive results
	fmt.Println("\n" + result.String())

	// Example 2: Advanced statistical analysis
	fmt.Println("=== Example 2: Advanced Statistical Analysis ===")

	// Detect changepoints using statistical methods
	changepoints, err := result.DetectChangepoints("trend", 3.0)
	if err != nil {
		log.Printf("Changepoint detection failed: %v", err)
	} else {
		fmt.Printf("Detected %d potential changepoints in trend: %v\n", len(changepoints), changepoints)
	}

	// Calculate anomaly scores
	anomalyScores, err := result.CalculateAnomalyScores()
	if err != nil {
		log.Printf("Anomaly detection failed: %v", err)
	} else {
		// Find top anomalies
		topAnomalies := findTopAnomalies(anomalyScores, 5)
		fmt.Printf("Top 5 anomalies (time points): %v\n", topAnomalies)
	}

	// Fit probability distributions to components
	if trendDist, err := result.FitDistribution("trend"); err == nil {
		fmt.Printf("Trend distribution: Normal(μ=%.3f, σ=%.3f)\n", trendDist.Mu, trendDist.Sigma)
	}

	if seasonDist, err := result.FitDistribution("season"); err == nil {
		fmt.Printf("Season distribution: Normal(μ=%.3f, σ=%.3f)\n", seasonDist.Mu, seasonDist.Sigma)
	}

	// Cross-correlation analysis
	correlations, err := result.CrossCorrelation("trend", "season", 12)
	if err != nil {
		log.Printf("Cross-correlation failed: %v", err)
	} else {
		maxCorr, maxLag := findMaxCorrelation(correlations)
		fmt.Printf("Maximum cross-correlation: %.3f at lag %d\n", maxCorr, maxLag-12)
	}

	// Example 3: Matrix operations with Gonum
	fmt.Println("\n=== Example 3: Matrix Operations ===")

	if result.TrendMatrix != nil {
		rows, cols := result.TrendMatrix.Dims()
		fmt.Printf("Trend matrix dimensions: %dx%d\n", rows, cols)

		// Calculate trend statistics using matrix operations
		trendColumn := mat.Col(nil, 0, result.TrendMatrix)
		mean := stat.Mean(trendColumn, nil)
		variance := stat.Variance(trendColumn, nil)

		fmt.Printf("Trend component: mean=%.3f, variance=%.3f\n", mean, variance)

		// Extract confidence intervals if available
		if cols >= 3 {
			ciLower := mat.Col(nil, 1, result.TrendMatrix)
			ciUpper := mat.Col(nil, 2, result.TrendMatrix)

			avgCIWidth := 0.0
			for i := range ciLower {
				avgCIWidth += ciUpper[i] - ciLower[i]
			}
			avgCIWidth /= float64(len(ciLower))

			fmt.Printf("Average confidence interval width: %.3f\n", avgCIWidth)
		}
	}

	// Example 4: Custom analysis using Gonum
	fmt.Println("\n=== Example 4: Custom Analysis ===")

	// Reconstruct the original time series
	reconstructed := make([]float64, len(data))
	for i := range reconstructed {
		trend := 0.0
		season := 0.0
		remainder := 0.0

		if result.Trend != nil && i < len(result.Trend.Y) {
			trend = result.Trend.Y[i]
		}
		if result.Season != nil && i < len(result.Season.Y) {
			season = result.Season.Y[i]
		}
		if i < len(result.Remainder) {
			remainder = result.Remainder[i]
		}

		reconstructed[i] = trend + season + remainder
	}

	// Calculate reconstruction error
	reconstructedVec := rbeast.VecFromSlice(reconstructed)
	originalVec := rbeast.VecFromSlice(data)

	// Calculate RMSE
	rmse := calculateRMSE(originalVec, reconstructedVec)
	fmt.Printf("Reconstruction RMSE: %.4f\n", rmse)

	// Calculate R-squared
	r2 := calculateRSquared(originalVec, reconstructedVec)
	fmt.Printf("Reconstruction R²: %.4f\n", r2)

	// Example 5: Working with irregular time series
	fmt.Println("\n=== Example 5: Irregular Time Series ===")

	// Create irregular time points
	irregularTimes := make([]float64, 50)
	irregularData := make([]float64, 50)

	for i := 0; i < 50; i++ {
		// Irregular spacing with some randomness
		if i == 0 {
			irregularTimes[i] = 0.0
		} else {
			irregularTimes[i] = irregularTimes[i-1] + 0.5 + rand.Float64()*0.5
		}

		t := irregularTimes[i]
		irregularData[i] = 50 + 2*t + 5*math.Sin(t) + (rand.Float64()-0.5)*3
	}

	irregDataVec := rbeast.VecFromSlice(irregularData)
	irregTimeVec := rbeast.VecFromSlice(irregularTimes)

	fmt.Printf("Irregular time series: %d points\n", irregDataVec.Len())
	fmt.Printf("Time span: %.2f to %.2f\n", irregTimeVec.AtVec(0),
		irregTimeVec.AtVec(irregTimeVec.Len()-1))

	irregOptions := &rbeast.BeastOptions{
		Season: "harmonic",
		Quiet:  true,
	}

	irregResult, err := rbeast.BeastIrregWithGonum(irregDataVec, irregTimeVec, irregOptions)
	if err != nil {
		log.Printf("Irregular analysis failed: %v", err)
	} else {
		fmt.Println("Irregular time series analysis completed successfully!")

		if irregResult.TrendStats != nil {
			fmt.Printf("Trend statistics: mean=%.3f, std=%.3f\n",
				irregResult.TrendStats.Mean, irregResult.TrendStats.Std)
		}
	}

	fmt.Println("\nAll Gonum integration examples completed!")
}

// Helper functions

func findTopAnomalies(scores []float64, n int) []int {
	type scoreIndex struct {
		score float64
		index int
	}

	// Create slice of score-index pairs
	scoreIndices := make([]scoreIndex, len(scores))
	for i, score := range scores {
		scoreIndices[i] = scoreIndex{score: score, index: i}
	}

	// Simple bubble sort to find top n (inefficient but simple for small n)
	for i := 0; i < n && i < len(scoreIndices); i++ {
		maxIdx := i
		for j := i + 1; j < len(scoreIndices); j++ {
			if scoreIndices[j].score > scoreIndices[maxIdx].score {
				maxIdx = j
			}
		}
		scoreIndices[i], scoreIndices[maxIdx] = scoreIndices[maxIdx], scoreIndices[i]
	}

	// Extract top n indices
	topIndices := make([]int, n)
	for i := 0; i < n && i < len(scoreIndices); i++ {
		topIndices[i] = scoreIndices[i].index
	}

	return topIndices
}

func findMaxCorrelation(correlations []float64) (float64, int) {
	if len(correlations) == 0 {
		return 0, 0
	}

	maxCorr := math.Abs(correlations[0])
	maxIdx := 0

	for i, corr := range correlations {
		if math.Abs(corr) > maxCorr {
			maxCorr = math.Abs(corr)
			maxIdx = i
		}
	}

	return correlations[maxIdx], maxIdx
}

func calculateRMSE(original, reconstructed *mat.VecDense) float64 {
	if original.Len() != reconstructed.Len() {
		return math.NaN()
	}

	sumSquaredError := 0.0
	n := original.Len()

	for i := 0; i < n; i++ {
		diff := original.AtVec(i) - reconstructed.AtVec(i)
		sumSquaredError += diff * diff
	}

	return math.Sqrt(sumSquaredError / float64(n))
}

func calculateRSquared(original, reconstructed *mat.VecDense) float64 {
	if original.Len() != reconstructed.Len() {
		return math.NaN()
	}

	// Calculate means
	originalSlice := rbeast.SliceFromVec(original)
	originalMean := stat.Mean(originalSlice, nil)

	// Calculate total sum of squares and residual sum of squares
	totalSumSquares := 0.0
	residualSumSquares := 0.0

	for i := 0; i < original.Len(); i++ {
		orig := original.AtVec(i)
		recon := reconstructed.AtVec(i)

		totalSumSquares += (orig - originalMean) * (orig - originalMean)
		residualSumSquares += (orig - recon) * (orig - recon)
	}

	if totalSumSquares == 0 {
		return math.NaN()
	}

	return 1.0 - (residualSumSquares / totalSumSquares)
}
