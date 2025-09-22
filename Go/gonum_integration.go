// Package rbeast provides Gonum integration for BEAST analysis
package rbeast

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"gonum.org/v1/gonum/floats"
	"gonum.org/v1/gonum/mat"
	"gonum.org/v1/gonum/stat"
	"gonum.org/v1/gonum/stat/distuv"
)

// GonumBeastResult extends BeastResult with Gonum matrix types
type GonumBeastResult struct {
	*BeastResult

	// Gonum matrix representations
	TrendMatrix     *mat.Dense    // Trend values as matrix
	SeasonMatrix    *mat.Dense    // Seasonal values as matrix
	RemainderVector *mat.VecDense // Remainder as vector
	TimeVector      *mat.VecDense // Time points as vector

	// Statistical summaries using Gonum
	TrendStats     *ComponentStats
	SeasonStats    *ComponentStats
	RemainderStats *ComponentStats
}

// ComponentStats provides statistical summaries using Gonum
type ComponentStats struct {
	Mean     float64
	Std      float64
	Min      float64
	Max      float64
	Median   float64
	Q25      float64 // 25th percentile
	Q75      float64 // 75th percentile
	Skewness float64
	Kurtosis float64
}

// BeastWithGonum performs BEAST analysis and returns results with Gonum integration
func BeastWithGonum(data *mat.VecDense, options *BeastOptions) (*GonumBeastResult, error) {
	if data == nil {
		return nil, errors.New("data cannot be nil")
	}

	// Convert Gonum vector to Go slice
	dataSlice := make([]float64, data.Len())
	for i := 0; i < data.Len(); i++ {
		dataSlice[i] = data.AtVec(i)
	}

	// Run standard BEAST analysis
	result, err := Beast(dataSlice, options)
	if err != nil {
		return nil, fmt.Errorf("BEAST analysis failed: %v", err)
	}

	// Create Gonum result wrapper
	gonumResult := &GonumBeastResult{
		BeastResult: result,
	}

	// Convert results to Gonum types
	if err := gonumResult.convertToGonumTypes(); err != nil {
		return nil, fmt.Errorf("failed to convert to Gonum types: %v", err)
	}

	// Calculate statistics
	if err := gonumResult.calculateStatistics(); err != nil {
		return nil, fmt.Errorf("failed to calculate statistics: %v", err)
	}

	return gonumResult, nil
}

// BeastIrregWithGonum performs irregular BEAST analysis with Gonum vectors
func BeastIrregWithGonum(data, time *mat.VecDense, options *BeastOptions) (*GonumBeastResult, error) {
	if data == nil || time == nil {
		return nil, errors.New("data and time cannot be nil")
	}

	if data.Len() != time.Len() {
		return nil, errors.New("data and time vectors must have the same length")
	}

	// Convert Gonum vectors to Go slices
	dataSlice := make([]float64, data.Len())
	timeSlice := make([]float64, time.Len())

	for i := 0; i < data.Len(); i++ {
		dataSlice[i] = data.AtVec(i)
		timeSlice[i] = time.AtVec(i)
	}

	// Run irregular BEAST analysis
	result, err := BeastIrreg(dataSlice, timeSlice, options)
	if err != nil {
		return nil, fmt.Errorf("BEAST irregular analysis failed: %v", err)
	}

	// Create Gonum result wrapper
	gonumResult := &GonumBeastResult{
		BeastResult: result,
	}

	// Convert results to Gonum types
	if err := gonumResult.convertToGonumTypes(); err != nil {
		return nil, fmt.Errorf("failed to convert to Gonum types: %v", err)
	}

	// Calculate statistics
	if err := gonumResult.calculateStatistics(); err != nil {
		return nil, fmt.Errorf("failed to calculate statistics: %v", err)
	}

	return gonumResult, nil
}

// convertToGonumTypes converts slice results to Gonum matrix/vector types
func (gr *GonumBeastResult) convertToGonumTypes() error {
	// Convert time vector
	if len(gr.Time) > 0 {
		gr.TimeVector = mat.NewVecDense(len(gr.Time), gr.Time)
	}

	// Convert remainder vector
	if len(gr.Remainder) > 0 {
		gr.RemainderVector = mat.NewVecDense(len(gr.Remainder), gr.Remainder)
	}

	// Convert trend component
	if gr.Trend != nil && len(gr.Trend.Y) > 0 {
		// Create matrix with trend values and confidence intervals
		rows := len(gr.Trend.Y)
		cols := 1
		if len(gr.Trend.CI) > 0 && len(gr.Trend.CI[0]) == 2 {
			cols = 3 // Y, CI_lower, CI_upper
		}

		gr.TrendMatrix = mat.NewDense(rows, cols, nil)

		// Set trend values
		for i, val := range gr.Trend.Y {
			gr.TrendMatrix.Set(i, 0, val)
		}

		// Set confidence intervals if available
		if cols == 3 {
			for i, ci := range gr.Trend.CI {
				if len(ci) == 2 {
					gr.TrendMatrix.Set(i, 1, ci[0]) // Lower bound
					gr.TrendMatrix.Set(i, 2, ci[1]) // Upper bound
				}
			}
		}
	}

	// Convert seasonal component
	if gr.Season != nil && len(gr.Season.Y) > 0 {
		rows := len(gr.Season.Y)
		cols := 1
		if len(gr.Season.CI) > 0 && len(gr.Season.CI[0]) == 2 {
			cols = 3 // Y, CI_lower, CI_upper
		}

		gr.SeasonMatrix = mat.NewDense(rows, cols, nil)

		// Set seasonal values
		for i, val := range gr.Season.Y {
			gr.SeasonMatrix.Set(i, 0, val)
		}

		// Set confidence intervals if available
		if cols == 3 {
			for i, ci := range gr.Season.CI {
				if len(ci) == 2 {
					gr.SeasonMatrix.Set(i, 1, ci[0]) // Lower bound
					gr.SeasonMatrix.Set(i, 2, ci[1]) // Upper bound
				}
			}
		}
	}

	return nil
}

// calculateStatistics computes statistical summaries using Gonum
func (gr *GonumBeastResult) calculateStatistics() error {
	// Calculate trend statistics
	if gr.Trend != nil && len(gr.Trend.Y) > 0 {
		gr.TrendStats = calculateComponentStats(gr.Trend.Y)
	}

	// Calculate seasonal statistics
	if gr.Season != nil && len(gr.Season.Y) > 0 {
		gr.SeasonStats = calculateComponentStats(gr.Season.Y)
	}

	// Calculate remainder statistics
	if len(gr.Remainder) > 0 {
		gr.RemainderStats = calculateComponentStats(gr.Remainder)
	}

	return nil
}

// calculateComponentStats computes comprehensive statistics for a component
func calculateComponentStats(data []float64) *ComponentStats {
	if len(data) == 0 {
		return &ComponentStats{}
	}

	// Create a copy for sorting (needed for quantiles)
	sortedData := make([]float64, len(data))
	copy(sortedData, data)
	slices.Sort(sortedData)

	stats := &ComponentStats{
		Mean: stat.Mean(data, nil),
		Std:  stat.StdDev(data, nil),
		Min:  floats.Min(data),
		Max:  floats.Max(data),
	}

	// Calculate quantiles
	stats.Median = stat.Quantile(0.5, stat.Empirical, sortedData, nil)
	stats.Q25 = stat.Quantile(0.25, stat.Empirical, sortedData, nil)
	stats.Q75 = stat.Quantile(0.75, stat.Empirical, sortedData, nil)

	// Calculate skewness and kurtosis
	stats.Skewness = calculateSkewness(data, stats.Mean, stats.Std)
	stats.Kurtosis = calculateKurtosis(data, stats.Mean, stats.Std)

	return stats
}

// calculateSkewness computes the skewness of the data
func calculateSkewness(data []float64, mean, std float64) float64 {
	if len(data) < 3 || std == 0 {
		return 0
	}

	sum := 0.0
	n := float64(len(data))

	for _, x := range data {
		sum += math.Pow((x-mean)/std, 3)
	}

	return (n / ((n - 1) * (n - 2))) * sum
}

// calculateKurtosis computes the kurtosis of the data
func calculateKurtosis(data []float64, mean, std float64) float64 {
	if len(data) < 4 || std == 0 {
		return 0
	}

	sum := 0.0
	n := float64(len(data))

	for _, x := range data {
		sum += math.Pow((x-mean)/std, 4)
	}

	// Excess kurtosis (subtract 3 for normal distribution)
	return ((n*(n+1))/((n-1)*(n-2)*(n-3)))*sum - (3*(n-1)*(n-1))/((n-2)*(n-3))
}

// Utility functions for working with Gonum types

// VecFromSlice creates a Gonum vector from a Go slice
func VecFromSlice(data []float64) *mat.VecDense {
	return mat.NewVecDense(len(data), data)
}

// SliceFromVec extracts a Go slice from a Gonum vector
func SliceFromVec(vec *mat.VecDense) []float64 {
	data := make([]float64, vec.Len())
	for i := 0; i < vec.Len(); i++ {
		data[i] = vec.AtVec(i)
	}
	return data
}

// MatrixFromSlices creates a Gonum matrix from multiple Go slices (column-wise)
func MatrixFromSlices(cols ...[]float64) (*mat.Dense, error) {
	if len(cols) == 0 {
		return nil, errors.New("no columns provided")
	}

	rows := len(cols[0])
	for i, col := range cols {
		if len(col) != rows {
			return nil, fmt.Errorf("column %d has different length", i)
		}
	}

	matrix := mat.NewDense(rows, len(cols), nil)
	for j, col := range cols {
		for i, val := range col {
			matrix.Set(i, j, val)
		}
	}

	return matrix, nil
}

// DetectChangepoints uses statistical methods to identify potential changepoints
func (gr *GonumBeastResult) DetectChangepoints(component string, threshold float64) ([]int, error) {
	var data []float64

	switch component {
	case "trend":
		if gr.Trend == nil {
			return nil, errors.New("trend component not available")
		}
		data = gr.Trend.Y
	case "season":
		if gr.Season == nil {
			return nil, errors.New("seasonal component not available")
		}
		data = gr.Season.Y
	case "remainder":
		data = gr.Remainder
	default:
		return nil, fmt.Errorf("unknown component: %s", component)
	}

	if len(data) < 3 {
		return []int{}, nil
	}

	// Simple changepoint detection using moving variance
	changepoints := []int{}
	windowSize := int(math.Max(5, float64(len(data))/20)) // Adaptive window size

	for i := windowSize; i < len(data)-windowSize; i++ {
		// Calculate variance before and after point i
		beforeVar := stat.Variance(data[i-windowSize:i], nil)
		afterVar := stat.Variance(data[i:i+windowSize], nil)

		// Calculate ratio of variances
		ratio := math.Max(beforeVar, afterVar) / (math.Min(beforeVar, afterVar) + 1e-10)

		if ratio > threshold {
			changepoints = append(changepoints, i)
		}
	}

	return changepoints, nil
}

// CalculateAnomalyScores computes anomaly scores using statistical methods
func (gr *GonumBeastResult) CalculateAnomalyScores() ([]float64, error) {
	if len(gr.Remainder) == 0 {
		return nil, errors.New("remainder component not available")
	}

	// Use remainder component for anomaly detection
	data := gr.Remainder
	mean := stat.Mean(data, nil)
	std := stat.StdDev(data, nil)

	if std == 0 {
		// If no variation, no anomalies
		return make([]float64, len(data)), nil
	}

	// Calculate z-scores as anomaly scores
	scores := make([]float64, len(data))
	for i, val := range data {
		scores[i] = math.Abs(val-mean) / std
	}

	return scores, nil
}

// FitDistribution fits a probability distribution to a component using Gonum
func (gr *GonumBeastResult) FitDistribution(component string) (*distuv.Normal, error) {
	var data []float64

	switch component {
	case "trend":
		if gr.Trend == nil {
			return nil, errors.New("trend component not available")
		}
		data = gr.Trend.Y
	case "season":
		if gr.Season == nil {
			return nil, errors.New("seasonal component not available")
		}
		data = gr.Season.Y
	case "remainder":
		data = gr.Remainder
	default:
		return nil, fmt.Errorf("unknown component: %s", component)
	}

	if len(data) == 0 {
		return nil, errors.New("no data available")
	}

	// Fit normal distribution using method of moments
	mean := stat.Mean(data, nil)
	std := stat.StdDev(data, nil)

	return &distuv.Normal{
		Mu:    mean,
		Sigma: std,
	}, nil
}

// CrossCorrelation computes cross-correlation between components
func (gr *GonumBeastResult) CrossCorrelation(component1, component2 string, maxLag int) ([]float64, error) {
	var data1, data2 []float64

	// Get first component data
	switch component1 {
	case "trend":
		if gr.Trend == nil {
			return nil, errors.New("trend component not available")
		}
		data1 = gr.Trend.Y
	case "season":
		if gr.Season == nil {
			return nil, errors.New("seasonal component not available")
		}
		data1 = gr.Season.Y
	case "remainder":
		data1 = gr.Remainder
	default:
		return nil, fmt.Errorf("unknown component1: %s", component1)
	}

	// Get second component data
	switch component2 {
	case "trend":
		if gr.Trend == nil {
			return nil, errors.New("trend component not available")
		}
		data2 = gr.Trend.Y
	case "season":
		if gr.Season == nil {
			return nil, errors.New("seasonal component not available")
		}
		data2 = gr.Season.Y
	case "remainder":
		data2 = gr.Remainder
	default:
		return nil, fmt.Errorf("unknown component2: %s", component2)
	}

	if len(data1) != len(data2) {
		return nil, errors.New("components must have the same length")
	}

	n := len(data1)
	if maxLag >= n {
		maxLag = n - 1
	}

	// Calculate cross-correlation for different lags
	correlations := make([]float64, 2*maxLag+1)

	for lag := -maxLag; lag <= maxLag; lag++ {
		corr := calculateLaggedCorrelation(data1, data2, lag)
		correlations[lag+maxLag] = corr
	}

	return correlations, nil
}

// calculateLaggedCorrelation computes correlation with a specific lag
func calculateLaggedCorrelation(x, y []float64, lag int) float64 {
	n := len(x)
	if n != len(y) {
		return 0
	}

	var x_lagged, y_aligned []float64

	if lag >= 0 {
		// Positive lag: y leads x
		if lag >= n {
			return 0
		}
		x_lagged = x[lag:]
		y_aligned = y[:n-lag]
	} else {
		// Negative lag: x leads y
		lag = -lag
		if lag >= n {
			return 0
		}
		x_lagged = x[:n-lag]
		y_aligned = y[lag:]
	}

	if len(x_lagged) < 2 {
		return 0
	}

	return stat.Correlation(x_lagged, y_aligned, nil)
}

// String provides a summary of the Gonum BEAST results
func (gr *GonumBeastResult) String() string {
	var result string

	result += "BEAST Analysis Results (with Gonum integration)\n"
	result += "===============================================\n\n"

	if gr.TrendStats != nil {
		result += "Trend Component:\n"
		result += fmt.Sprintf("  Mean: %.4f, Std: %.4f\n", gr.TrendStats.Mean, gr.TrendStats.Std)
		result += fmt.Sprintf("  Range: [%.4f, %.4f]\n", gr.TrendStats.Min, gr.TrendStats.Max)
		result += fmt.Sprintf("  Quantiles: Q25=%.4f, Median=%.4f, Q75=%.4f\n",
			gr.TrendStats.Q25, gr.TrendStats.Median, gr.TrendStats.Q75)
		result += fmt.Sprintf("  Skewness: %.4f, Kurtosis: %.4f\n\n",
			gr.TrendStats.Skewness, gr.TrendStats.Kurtosis)
	}

	if gr.SeasonStats != nil {
		result += "Seasonal Component:\n"
		result += fmt.Sprintf("  Mean: %.4f, Std: %.4f\n", gr.SeasonStats.Mean, gr.SeasonStats.Std)
		result += fmt.Sprintf("  Range: [%.4f, %.4f]\n", gr.SeasonStats.Min, gr.SeasonStats.Max)
		result += fmt.Sprintf("  Quantiles: Q25=%.4f, Median=%.4f, Q75=%.4f\n",
			gr.SeasonStats.Q25, gr.SeasonStats.Median, gr.SeasonStats.Q75)
		result += fmt.Sprintf("  Skewness: %.4f, Kurtosis: %.4f\n\n",
			gr.SeasonStats.Skewness, gr.SeasonStats.Kurtosis)
	}

	if gr.RemainderStats != nil {
		result += "Remainder Component:\n"
		result += fmt.Sprintf("  Mean: %.4f, Std: %.4f\n", gr.RemainderStats.Mean, gr.RemainderStats.Std)
		result += fmt.Sprintf("  Range: [%.4f, %.4f]\n", gr.RemainderStats.Min, gr.RemainderStats.Max)
		result += fmt.Sprintf("  Quantiles: Q25=%.4f, Median=%.4f, Q75=%.4f\n",
			gr.RemainderStats.Q25, gr.RemainderStats.Median, gr.RemainderStats.Q75)
		result += fmt.Sprintf("  Skewness: %.4f, Kurtosis: %.4f\n\n",
			gr.RemainderStats.Skewness, gr.RemainderStats.Kurtosis)
	}

	// Matrix dimensions
	if gr.TrendMatrix != nil {
		r, c := gr.TrendMatrix.Dims()
		result += fmt.Sprintf("Trend Matrix: %dx%d\n", r, c)
	}
	if gr.SeasonMatrix != nil {
		r, c := gr.SeasonMatrix.Dims()
		result += fmt.Sprintf("Season Matrix: %dx%d\n", r, c)
	}
	if gr.RemainderVector != nil {
		result += fmt.Sprintf("Remainder Vector: %d elements\n", gr.RemainderVector.Len())
	}

	return result
}
