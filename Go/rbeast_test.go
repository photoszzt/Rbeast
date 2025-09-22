package rbeast

import (
	"math"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVersion(t *testing.T) {
	version := Version()
	assert.NotEmpty(t, version)
	assert.Contains(t, version, "go")
}

func TestLoadExample(t *testing.T) {
	// Test loading Nile data
	nileData, nileYears, err := LoadExample("nile")
	require.NoError(t, err)
	assert.NotEmpty(t, nileData)
	assert.NotEmpty(t, nileYears)
	assert.Equal(t, len(nileData), len(nileYears))

	// Test loading CO2 data
	co2Data, co2Years, err := LoadExample("co2")
	require.NoError(t, err)
	assert.NotEmpty(t, co2Data)
	assert.NotEmpty(t, co2Years)
	assert.Equal(t, len(co2Data), len(co2Years))

	// Test loading non-existent data
	_, _, err = LoadExample("nonexistent")
	assert.Error(t, err)
}

func TestBeastOptions(t *testing.T) {
	// Test default options
	options := &BeastOptions{}
	assert.Equal(t, "", options.Season)
	assert.Equal(t, 0.0, options.Start)

	// Test custom options
	options = &BeastOptions{
		Season:     "harmonic",
		Start:      1.0,
		DeltaT:     0.5,
		Period:     12.0,
		MaxKnotNum: 5,
		Quiet:      true,
	}
	assert.Equal(t, "harmonic", options.Season)
	assert.Equal(t, 1.0, options.Start)
	assert.Equal(t, 0.5, options.DeltaT)
	assert.Equal(t, 12.0, options.Period)
	assert.Equal(t, 5, options.MaxKnotNum)
	assert.True(t, options.Quiet)
}

func TestCreateStringObject(t *testing.T) {
	obj, err := createStringObject("test")
	require.NoError(t, err)
	require.NotNil(t, obj)
	defer obj.Close()

	// Test empty string
	obj2, err := createStringObject("")
	require.NoError(t, err)
	require.NotNil(t, obj2)
	defer obj2.Close()
}

func TestCreateFloatVectorObject(t *testing.T) {
	data := []float64{1.0, 2.0, 3.0, 4.0, 5.0}
	obj, err := createFloatVectorObject(data)
	require.NoError(t, err)
	require.NotNil(t, obj)
	defer obj.Close()

	// Test empty data
	_, err = createFloatVectorObject([]float64{})
	assert.Error(t, err)
}

func TestGoDataObjectCreation(t *testing.T) {
	// Test float vector
	dims := []int{5}
	obj, err := NewGoDataObject(DataFloat, 1, dims)
	require.NoError(t, err)
	require.NotNil(t, obj)
	defer obj.Close()

	// Test too many dimensions
	bigDims := []int{1, 2, 3, 4, 5, 6}
	_, err = NewGoDataObject(DataFloat, 6, bigDims)
	assert.Error(t, err)
}

func TestBeastBasicFunctionality(t *testing.T) {
	// Create simple synthetic data
	data := make([]float64, 50)
	for i := range data {
		t := float64(i)
		data[i] = 10 + 0.1*t + 2*math.Sin(2*math.Pi*t/12) + 0.5*(rand.Float64()-0.5)
	}

	options := &BeastOptions{
		Season: "harmonic",
		Start:  1.0,
		DeltaT: 1.0,
		Period: 12.0,
		Quiet:  true,
	}

	result, err := Beast(data, options)
	require.NoError(t, err)
	require.NotNil(t, result)

	// Basic validation of result structure
	assert.NotNil(t, result.Metadata)
}

func TestBeastIrregBasicFunctionality(t *testing.T) {
	// Skip this test if we can't build the C library
	t.Skip("Skipping integration test - requires compiled C library")

	// Create irregular time series
	times := []float64{1.0, 2.5, 4.0, 5.2, 7.1, 9.0, 10.8}
	data := make([]float64, len(times))

	for i, t := range times {
		data[i] = 10 + 0.5*t + math.Sin(t) + 0.2*(rand.Float64()-0.5)
	}

	options := &BeastOptions{
		Season: "none",
		Quiet:  true,
	}

	result, err := BeastIrreg(data, times, options)
	require.NoError(t, err)
	require.NotNil(t, result)
}

func TestBeastErrorHandling(t *testing.T) {
	// Test empty data
	_, err := Beast([]float64{}, nil)
	assert.Error(t, err)

	// Test mismatched data and time lengths for irregular analysis
	data := []float64{1, 2, 3}
	times := []float64{1, 2} // Different length
	_, err = BeastIrreg(data, times, nil)
	assert.Error(t, err)

	// Test empty irregular data
	_, err = BeastIrreg([]float64{}, []float64{}, nil)
	assert.Error(t, err)
}

func TestDataTypeConstants(t *testing.T) {
	assert.Equal(t, DataType(0), DataFloat)
	assert.Equal(t, DataType(1), DataDouble)
	assert.Equal(t, DataType(2), DataInt32)
	assert.Equal(t, DataType(3), DataInt16)
	assert.Equal(t, DataType(4), DataInt64)
	assert.Equal(t, DataType(5), DataChar)
	assert.Equal(t, DataType(6), DataStruct)
	assert.Equal(t, DataType(7), DataUnknown)
}

func BenchmarkBeastSmallData(b *testing.B) {
	// Small dataset benchmark
	data := make([]float64, 100)
	for i := range data {
		data[i] = float64(i) + math.Sin(float64(i)*0.1)
	}

	options := &BeastOptions{
		Season: "harmonic",
		Period: 12.0,
		Quiet:  true,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := Beast(data, options)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBeastLargeData(b *testing.B) {
	// Large dataset benchmark
	data := make([]float64, 1000)
	for i := range data {
		data[i] = float64(i)*0.1 + 5*math.Sin(float64(i)*0.05) + math.Sin(float64(i)*0.5)
	}

	options := &BeastOptions{
		Season: "harmonic",
		Period: 50.0,
		Quiet:  true,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := Beast(data, options)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func init() {
	rand.Seed(time.Now().UnixNano())
}
