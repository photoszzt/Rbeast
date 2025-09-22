package rbeast

import (
	"math"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gonum.org/v1/gonum/mat"
	"gonum.org/v1/gonum/stat"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

func TestVecFromSlice(t *testing.T) {
	data := []float64{1.0, 2.0, 3.0, 4.0, 5.0}
	vec := VecFromSlice(data)

	require.NotNil(t, vec)
	assert.Equal(t, len(data), vec.Len())

	for i, expected := range data {
		assert.Equal(t, expected, vec.AtVec(i))
	}
}

func TestSliceFromVec(t *testing.T) {
	data := []float64{1.0, 2.0, 3.0, 4.0, 5.0}
	vec := mat.NewVecDense(len(data), data)

	result := SliceFromVec(vec)
	assert.Equal(t, data, result)
}

func TestMatrixFromSlices(t *testing.T) {
	col1 := []float64{1.0, 2.0, 3.0}
	col2 := []float64{4.0, 5.0, 6.0}
	col3 := []float64{7.0, 8.0, 9.0}

	matrix, err := MatrixFromSlices(col1, col2, col3)
	require.NoError(t, err)
	require.NotNil(t, matrix)

	rows, cols := matrix.Dims()
	assert.Equal(t, 3, rows)
	assert.Equal(t, 3, cols)

	// Check values
	assert.Equal(t, 1.0, matrix.At(0, 0))
	assert.Equal(t, 4.0, matrix.At(0, 1))
	assert.Equal(t, 7.0, matrix.At(0, 2))
	assert.Equal(t, 9.0, matrix.At(2, 2))
}

func TestMatrixFromSlicesError(t *testing.T) {
	// Test empty input
	_, err := MatrixFromSlices()
	assert.Error(t, err)

	// Test mismatched lengths
	col1 := []float64{1.0, 2.0, 3.0}
	col2 := []float64{4.0, 5.0} // Different length
	_, err = MatrixFromSlices(col1, col2)
	assert.Error(t, err)
}

func TestCalculateComponentStats(t *testing.T) {
	// Test with known data
	data := []float64{1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0, 8.0, 9.0, 10.0}

	stats := calculateComponentStats(data)
	require.NotNil(t, stats)

	// Check basic statistics
	assert.Equal(t, 5.5, stats.Mean)
	assert.InDelta(t, 3.02765, stats.Std, 0.001)
	assert.Equal(t, 1.0, stats.Min)
	assert.Equal(t, 10.0, stats.Max)
	assert.Equal(t, 5.5, stats.Median)
	assert.Equal(t, 3.25, stats.Q25)
	assert.Equal(t, 7.75, stats.Q75)
}

func TestCalculateComponentStatsEmpty(t *testing.T) {
	stats := calculateComponentStats([]float64{})
	require.NotNil(t, stats)

	// All values should be zero for empty data
	assert.Equal(t, 0.0, stats.Mean)
	assert.Equal(t, 0.0, stats.Std)
	assert.Equal(t, 0.0, stats.Min)
	assert.Equal(t, 0.0, stats.Max)
}

func TestCalculateSkewness(t *testing.T) {
	// Test with symmetric data (should have low skewness)
	data := []float64{1.0, 2.0, 3.0, 4.0, 5.0}
	mean := stat.Mean(data, nil)
	std := stat.StdDev(data, nil)

	skewness := calculateSkewness(data, mean, std)
	assert.InDelta(t, 0.0, skewness, 0.1) // Should be close to 0 for symmetric data
}

func TestCalculateKurtosis(t *testing.T) {
	// Test with normal-like data
	data := []float64{1.0, 2.0, 3.0, 4.0, 5.0, 6.0, 7.0, 8.0, 9.0, 10.0}
	mean := stat.Mean(data, nil)
	std := stat.StdDev(data, nil)

	kurtosis := calculateKurtosis(data, mean, std)
	// Uniform distribution should have negative excess kurtosis
	assert.True(t, kurtosis < 0)
}

func TestBeastWithGonumBasic(t *testing.T) {
	// Skip if C library not available
	t.Skip("Skipping integration test - requires compiled C library")

	// Create synthetic time series
	n := 100
	data := make([]float64, n)
	for i := 0; i < n; i++ {
		t := float64(i)
		data[i] = 10 + 0.1*t + 2*math.Sin(2*math.Pi*t/12) + 0.5*(rand.Float64()-0.5)
	}

	vec := VecFromSlice(data)
	options := &BeastOptions{
		Season: "harmonic",
		Period: 12.0,
		Quiet:  true,
	}

	result, err := BeastWithGonum(vec, options)
	require.NoError(t, err)
	require.NotNil(t, result)

	// Check that Gonum types were created
	assert.NotNil(t, result.TimeVector)
	assert.NotNil(t, result.RemainderVector)

	// Check statistics were calculated
	if result.TrendStats != nil {
		assert.True(t, result.TrendStats.Std > 0)
	}
	if result.RemainderStats != nil {
		assert.True(t, result.RemainderStats.Std >= 0)
	}
}

func TestBeastIrregWithGonum(t *testing.T) {
	// Skip if C library not available
	t.Skip("Skipping integration test - requires compiled C library")

	// Create irregular time series
	times := []float64{1.0, 2.5, 4.0, 5.2, 7.1, 9.0, 10.8, 12.3, 14.1, 16.0}
	data := make([]float64, len(times))

	for i, t := range times {
		data[i] = 10 + 0.5*t + math.Sin(t) + 0.2*(rand.Float64()-0.5)
	}

	dataVec := VecFromSlice(data)
	timeVec := VecFromSlice(times)

	options := &BeastOptions{
		Season: "none",
		Quiet:  true,
	}

	result, err := BeastIrregWithGonum(dataVec, timeVec, options)
	require.NoError(t, err)
	require.NotNil(t, result)

	// Check basic properties
	assert.NotNil(t, result.TimeVector)
	assert.Equal(t, len(times), result.TimeVector.Len())
}

func TestGonumResultConversion(t *testing.T) {
	// Create a mock result for testing conversion
	result := &BeastResult{
		Time:      []float64{1, 2, 3, 4, 5},
		Remainder: []float64{0.1, -0.2, 0.3, -0.1, 0.0},
		Trend: &TrendComponent{
			Y:  []float64{10.0, 10.5, 11.0, 11.5, 12.0},
			CI: [][]float64{{9.5, 10.5}, {10.0, 11.0}, {10.5, 11.5}, {11.0, 12.0}, {11.5, 12.5}},
		},
		Season: &SeasonComponent{
			Y:  []float64{1.0, 0.5, 0.0, -0.5, -1.0},
			CI: [][]float64{{0.5, 1.5}, {0.0, 1.0}, {-0.5, 0.5}, {-1.0, 0.0}, {-1.5, -0.5}},
		},
	}

	gonumResult := &GonumBeastResult{BeastResult: result}
	err := gonumResult.convertToGonumTypes()
	require.NoError(t, err)

	// Check conversions
	assert.NotNil(t, gonumResult.TimeVector)
	assert.NotNil(t, gonumResult.RemainderVector)
	assert.NotNil(t, gonumResult.TrendMatrix)
	assert.NotNil(t, gonumResult.SeasonMatrix)

	// Check dimensions
	assert.Equal(t, 5, gonumResult.TimeVector.Len())
	assert.Equal(t, 5, gonumResult.RemainderVector.Len())

	trendRows, trendCols := gonumResult.TrendMatrix.Dims()
	assert.Equal(t, 5, trendRows)
	assert.Equal(t, 3, trendCols) // Y, CI_lower, CI_upper

	seasonRows, seasonCols := gonumResult.SeasonMatrix.Dims()
	assert.Equal(t, 5, seasonRows)
	assert.Equal(t, 3, seasonCols) // Y, CI_lower, CI_upper
}

func TestCalculateStatistics(t *testing.T) {
	// Create a mock result with known data
	result := &BeastResult{
		Remainder: []float64{0.1, -0.2, 0.3, -0.1, 0.0},
		Trend: &TrendComponent{
			Y: []float64{10.0, 10.5, 11.0, 11.5, 12.0},
		},
		Season: &SeasonComponent{
			Y: []float64{1.0, 0.5, 0.0, -0.5, -1.0},
		},
	}

	gonumResult := &GonumBeastResult{BeastResult: result}
	err := gonumResult.calculateStatistics()
	require.NoError(t, err)

	// Check that statistics were calculated
	require.NotNil(t, gonumResult.TrendStats)
	require.NotNil(t, gonumResult.SeasonStats)
	require.NotNil(t, gonumResult.RemainderStats)

	// Check trend statistics
	assert.Equal(t, 11.0, gonumResult.TrendStats.Mean)
	assert.Equal(t, 10.0, gonumResult.TrendStats.Min)
	assert.Equal(t, 12.0, gonumResult.TrendStats.Max)

	// Check seasonal statistics
	assert.Equal(t, 0.0, gonumResult.SeasonStats.Mean)
	assert.Equal(t, -1.0, gonumResult.SeasonStats.Min)
	assert.Equal(t, 1.0, gonumResult.SeasonStats.Max)
}

func TestDetectChangepoints(t *testing.T) {
	// Create mock result with clear changepoint
	trendData := make([]float64, 100)
	for i := 0; i < 50; i++ {
		trendData[i] = 10.0 + 0.1*float64(i) // Linear trend
	}
	for i := 50; i < 100; i++ {
		trendData[i] = 15.0 + 0.05*float64(i-50) // Different slope after changepoint
	}

	result := &BeastResult{
		Trend: &TrendComponent{Y: trendData},
	}

	gonumResult := &GonumBeastResult{BeastResult: result}

	// Detect changepoints with a reasonable threshold
	changepoints, err := gonumResult.DetectChangepoints("trend", 2.0)
	require.NoError(t, err)

	// Should detect at least one changepoint
	assert.True(t, len(changepoints) > 0)

	// Test error cases
	_, err = gonumResult.DetectChangepoints("unknown", 2.0)
	assert.Error(t, err)
}

func TestCalculateAnomalyScores(t *testing.T) {
	// Create remainder data with some outliers
	remainder := []float64{0.1, -0.1, 0.2, -0.2, 5.0, -0.1, 0.1, -0.3, 0.0, -4.0}

	result := &BeastResult{Remainder: remainder}
	gonumResult := &GonumBeastResult{BeastResult: result}

	scores, err := gonumResult.CalculateAnomalyScores()
	require.NoError(t, err)
	require.Len(t, scores, len(remainder))

	// Outliers (5.0 and -4.0) should have higher scores
	assert.True(t, scores[4] > scores[0]) // 5.0 vs 0.1
	assert.True(t, scores[9] > scores[1]) // -4.0 vs -0.1
}

func TestFitDistribution(t *testing.T) {
	// Create normally distributed data
	data := []float64{1.0, 2.0, 3.0, 4.0, 5.0}

	result := &BeastResult{
		Trend: &TrendComponent{Y: data},
	}

	gonumResult := &GonumBeastResult{BeastResult: result}

	dist, err := gonumResult.FitDistribution("trend")
	require.NoError(t, err)
	require.NotNil(t, dist)

	// Check fitted parameters
	assert.Equal(t, 3.0, dist.Mu)  // Mean should be 3.0
	assert.True(t, dist.Sigma > 0) // Standard deviation should be positive

	// Test error case
	_, err = gonumResult.FitDistribution("unknown")
	assert.Error(t, err)
}

func TestCrossCorrelation(t *testing.T) {
	// Create correlated data
	n := 20
	trend := make([]float64, n)
	season := make([]float64, n)

	for i := 0; i < n; i++ {
		t := float64(i)
		trend[i] = t
		season[i] = math.Sin(2 * math.Pi * t / 5) // Some correlation with trend
	}

	result := &BeastResult{
		Trend:  &TrendComponent{Y: trend},
		Season: &SeasonComponent{Y: season},
	}

	gonumResult := &GonumBeastResult{BeastResult: result}

	maxLag := 5
	correlations, err := gonumResult.CrossCorrelation("trend", "season", maxLag)
	require.NoError(t, err)
	require.Len(t, correlations, 2*maxLag+1)

	// All correlations should be between -1 and 1
	for _, corr := range correlations {
		assert.True(t, corr >= -1.0 && corr <= 1.0)
	}
}

func TestCalculateLaggedCorrelation(t *testing.T) {
	x := []float64{1, 2, 3, 4, 5}
	y := []float64{2, 3, 4, 5, 6} // y = x + 1, should be highly correlated

	// Zero lag correlation should be high
	corr := calculateLaggedCorrelation(x, y, 0)
	assert.InDelta(t, 1.0, corr, 0.01)

	// Test with lag
	corr = calculateLaggedCorrelation(x, y, 1)
	assert.True(t, math.Abs(corr) < 1.0)
}

func TestGonumResultString(t *testing.T) {
	// Create a result with statistics
	result := &BeastResult{
		Trend: &TrendComponent{Y: []float64{10.0, 11.0, 12.0}},
	}

	gonumResult := &GonumBeastResult{BeastResult: result}
	gonumResult.calculateStatistics()
	gonumResult.convertToGonumTypes()

	str := gonumResult.String()

	// Should contain key information
	assert.Contains(t, str, "BEAST Analysis Results")
	assert.Contains(t, str, "Trend Component")
	assert.Contains(t, str, "Mean:")
	assert.Contains(t, str, "Std:")
}

func BenchmarkBeastWithGonum(b *testing.B) {
	b.Skip("Skipping benchmark - requires compiled C library")

	// Create test data
	n := 100
	data := make([]float64, n)
	for i := 0; i < n; i++ {
		t := float64(i)
		data[i] = 10 + 0.1*t + 2*math.Sin(2*math.Pi*t/12) + 0.1*(rand.Float64()-0.5)
	}

	vec := VecFromSlice(data)
	options := &BeastOptions{
		Season: "harmonic",
		Period: 12.0,
		Quiet:  true,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := BeastWithGonum(vec, options)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkStatisticsCalculation(b *testing.B) {
	// Create large dataset
	n := 10000
	data := make([]float64, n)
	for i := 0; i < n; i++ {
		data[i] = rand.NormFloat64()
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = calculateComponentStats(data)
	}
}
