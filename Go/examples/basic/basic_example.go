package main

import (
	"fmt"
	"log"
	"math"
	"math/rand"

	rbeast "github.com/zhaokg/Rbeast/Go"
)

func main() {
	fmt.Println("BEAST Go Bindings Example")
	fmt.Println("Version:", rbeast.Version())
	fmt.Println()

	// Example 1: Basic BEAST analysis with synthetic data
	fmt.Println("=== Example 1: Synthetic Time Series ===")

	// Create synthetic time series data with trend and seasonality
	data := make([]float64, 100)
	for i := range data {
		t := float64(i)
		// Linear trend + seasonal component + noise
		trend := 0.5 * t
		seasonal := 10 * math.Sin(2*3.14159*t/12) // Annual cycle
		noise := (rand.Float64() - 0.5) * 2       // Random noise
		data[i] = 100 + trend + seasonal + noise
	}

	// Set up BEAST options
	options := &rbeast.BeastOptions{
		Season:     "harmonic",
		Start:      1.0,
		DeltaT:     1.0,
		Period:     12.0, // Monthly data with annual cycle
		MaxKnotNum: 10,
		Quiet:      false,
	}

	// Run BEAST analysis
	fmt.Println("Running BEAST analysis on synthetic data...")
	result, err := rbeast.Beast(data, options)
	if err != nil {
		log.Fatalf("BEAST analysis failed: %v", err)
	}

	// Print results
	fmt.Printf("Analysis completed successfully!\n")
	fmt.Printf("Number of data points: %d\n", len(data))
	if result.Trend != nil {
		fmt.Printf("Trend component extracted\n")
		if len(result.Trend.Y) > 0 {
			fmt.Printf("  First trend value: %.3f\n", result.Trend.Y[0])
			fmt.Printf("  Last trend value: %.3f\n", result.Trend.Y[len(result.Trend.Y)-1])
		}
	}
	if result.Season != nil {
		fmt.Printf("Seasonal component extracted\n")
	}
	fmt.Println()

	// Example 2: Load and analyze Nile river data
	fmt.Println("=== Example 2: Nile River Data ===")

	nileData, nileYears, err := rbeast.LoadExample("nile")
	if err != nil {
		log.Printf("Warning: Could not load Nile data: %v", err)
	} else {
		fmt.Printf("Loaded Nile river data: %d observations\n", len(nileData))
		fmt.Printf("Years: %.0f - %.0f\n", nileYears[0], nileYears[len(nileYears)-1])

		// Analyze Nile data (no seasonality expected for annual data)
		nileOptions := &rbeast.BeastOptions{
			Season: "none",
			Start:  nileYears[0],
			DeltaT: 1.0,
			Quiet:  false,
		}

		fmt.Println("Running BEAST analysis on Nile data...")
		nileResult, err := rbeast.Beast(nileData, nileOptions)
		if err != nil {
			log.Printf("Nile analysis failed: %v", err)
		} else {
			fmt.Printf("Nile analysis completed successfully!\n")
			if nileResult.Trend != nil && len(nileResult.Trend.Knotnum) > 0 {
				fmt.Printf("Detected changepoints in trend\n")
			}
		}
	}
	fmt.Println()

	// Example 3: Irregular time series analysis
	fmt.Println("=== Example 3: Irregular Time Series ===")

	// Create irregular time points
	irregularTimes := []float64{1.0, 1.5, 2.2, 3.1, 4.0, 5.3, 6.1, 7.8, 8.5, 10.0}
	irregularData := make([]float64, len(irregularTimes))

	for i, t := range irregularTimes {
		irregularData[i] = 50 + 2*t + 5*math.Sin(t) + (rand.Float64()-0.5)*3
	}

	fmt.Printf("Irregular time series with %d points\n", len(irregularData))

	irregOptions := &rbeast.BeastOptions{
		Season: "harmonic",
		Quiet:  false,
	}

	fmt.Println("Running BEAST irregular analysis...")
	_, err = rbeast.BeastIrreg(irregularData, irregularTimes, irregOptions)
	if err != nil {
		log.Printf("Irregular analysis failed: %v", err)
	} else {
		fmt.Printf("Irregular analysis completed successfully!\n")
	}

	fmt.Println("\nAll examples completed!")
}
