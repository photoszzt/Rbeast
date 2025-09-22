// Package rbeast provides Go bindings for the BEAST (Bayesian Estimator of Abrupt change, Seasonality, and Trend) algorithm.
//
// BEAST is a fast, generic Bayesian model averaging algorithm to decompose time series or 1D sequential data
// into individual components, such as abrupt changes, trends, and periodic/seasonal variations.
//
// This package provides a Go interface to the underlying C implementation, following the same patterns
// used by the R, Python, and MATLAB bindings.
package rbeast

//go:generate make librbeast.a

/*
#cgo CFLAGS: -I../Source -DCOMPILER_GCC=1 -DG_INTERFACE=1 -DR_INTERFACE=0 -DM_INTERFACE=0 -DP_INTERFACE=0 -std=gnu11 -O2
#cgo LDFLAGS: -lm -L . -lrbeast

#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include "abc_000_macro.h"
#include "abc_datatype.h"
#include "abc_ide_util.h"

// Forward declaration of the main function
void* mainFunction(void *prhs[], int nrhs);

// Go-specific interface functions
void* gexFunction(void** args, int nargs);

// Data conversion helpers
typedef struct {
    void* data;
    int   type;
    int   ndims;
    int   dims[5];
    int   nelem;
} GoDataObject;

// Create Go data object
GoDataObject* createGoDataObject(int type, int ndims, int* dims);
void destroyGoDataObject(GoDataObject* obj);

// Type conversion functions
GoDataObject* createFloatVector(double* data, int length);
GoDataObject* createIntVector(int* data, int length);
GoDataObject* createStringObject(const char* str);
GoDataObject* createStructObject(int nfields);
void setStructField(GoDataObject* obj, const char* name, GoDataObject* value);

// Result extraction functions
double* getFloatArray(GoDataObject* obj, int* length);
int* getIntArray(GoDataObject* obj, int* length);
char* getString(GoDataObject* obj);
GoDataObject* getStructField(GoDataObject* obj, const char* name);

*/
import "C"
import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"
)

// DataType represents the supported data types in BEAST
type DataType int

const (
	DataFloat   DataType = 0
	DataDouble  DataType = 1
	DataInt32   DataType = 2
	DataInt16   DataType = 3
	DataInt64   DataType = 4
	DataChar    DataType = 5
	DataStruct  DataType = 6
	DataUnknown DataType = 7
)

// BeastOptions represents the configuration options for BEAST analysis
type BeastOptions struct {
	Season     string  `json:"season"`     // 'harmonic', 'dummy', 'svd', 'none'
	Start      float64 `json:"start"`      // Starting time point
	DeltaT     float64 `json:"deltat"`     // Time interval
	Period     float64 `json:"period"`     // Period for seasonal component
	MaxKnotNum int     `json:"maxKnotNum"` // Maximum number of changepoints
	MinSepDist int     `json:"minSepDist"` // Minimum separation distance
	Quiet      bool    `json:"quiet"`      // Suppress output
}

// BeastResult represents the output from BEAST analysis
type BeastResult struct {
	Trend     *TrendComponent        `json:"trend"`
	Season    *SeasonComponent       `json:"season"`
	Remainder []float64              `json:"remainder"`
	Time      []float64              `json:"time"`
	Metadata  map[string]interface{} `json:"metadata"`
}

// TrendComponent represents the trend analysis results
type TrendComponent struct {
	Y        []float64   `json:"y"`        // Trend values
	SD       []float64   `json:"sd"`       // Standard deviations
	CI       [][]float64 `json:"ci"`       // Confidence intervals
	Order    []int       `json:"order"`    // Polynomial orders
	Knotnum  []int       `json:"knotnum"`  // Number of knots
	Knotlist [][]int     `json:"knotlist"` // Knot locations
	Knotprob [][]float64 `json:"knotprob"` // Knot probabilities
}

// SeasonComponent represents the seasonal analysis results
type SeasonComponent struct {
	Y        []float64   `json:"y"`        // Seasonal values
	SD       []float64   `json:"sd"`       // Standard deviations
	CI       [][]float64 `json:"ci"`       // Confidence intervals
	Order    []int       `json:"order"`    // Seasonal orders
	Knotnum  []int       `json:"knotnum"`  // Number of knots
	Knotlist [][]int     `json:"knotlist"` // Knot locations
	Knotprob [][]float64 `json:"knotprob"` // Knot probabilities
}

// GoDataObject wraps the C data structure for Go
type GoDataObject struct {
	cobj *C.GoDataObject
}

// NewGoDataObject creates a new Go data object
func NewGoDataObject(dataType DataType, ndims int, dims []int) (*GoDataObject, error) {
	if ndims > 5 {
		return nil, errors.New("maximum 5 dimensions supported")
	}

	var cDims [5]C.int
	for i := 0; i < ndims && i < 5; i++ {
		cDims[i] = C.int(dims[i])
	}

	cobj := C.createGoDataObject(C.int(dataType), C.int(ndims), &cDims[0])
	if cobj == nil {
		return nil, errors.New("failed to create data object")
	}

	obj := &GoDataObject{cobj: cobj}
	runtime.SetFinalizer(obj, (*GoDataObject).finalize)
	return obj, nil
}

// finalize cleans up the C object
func (obj *GoDataObject) finalize() {
	if obj.cobj != nil {
		C.destroyGoDataObject(obj.cobj)
		obj.cobj = nil
	}
}

// Close explicitly releases resources
func (obj *GoDataObject) Close() {
	obj.finalize()
	runtime.SetFinalizer(obj, nil)
}

// Beast performs BEAST analysis on time series data
func Beast(data []float64, options *BeastOptions) (*BeastResult, error) {
	if len(data) == 0 {
		return nil, errors.New("data cannot be empty")
	}

	// Set default options if none provided
	if options == nil {
		options = &BeastOptions{
			Season: "harmonic",
			Start:  1.0,
			DeltaT: 1.0,
			Period: 1.0,
		}
	}

	// Create argument array for C function
	args := make([]*GoDataObject, 0, 10)
	defer func() {
		for _, arg := range args {
			if arg != nil {
				arg.Close()
			}
		}
	}()

	// Algorithm name (first argument)
	algoObj, err := createStringObject("beast")
	if err != nil {
		return nil, fmt.Errorf("failed to create algorithm string: %v", err)
	}
	args = append(args, algoObj)

	// Time series data (second argument)
	dataObj, err := createFloatVectorObject(data)
	if err != nil {
		return nil, fmt.Errorf("failed to create data object: %v", err)
	}
	args = append(args, dataObj)

	// Options structure (third argument)
	optObj, err := createOptionsObject(options)
	if err != nil {
		return nil, fmt.Errorf("failed to create options object: %v", err)
	}
	args = append(args, optObj)

	// Convert Go objects to C pointers
	cArgs := make([]*C.void, len(args))
	for i, arg := range args {
		cArgs[i] = (*C.void)(unsafe.Pointer(arg.cobj))
	}

	// Call the main C function
	result := C.gexFunction((*unsafe.Pointer)(unsafe.Pointer(&cArgs[0])), C.int(len(args)))
	if result == nil {
		return nil, errors.New("BEAST analysis failed")
	}

	// Convert C result to Go structure
	goResult, err := convertCResultToGo(result)
	if err != nil {
		return nil, fmt.Errorf("failed to convert result: %v", err)
	}

	return goResult, nil
}

// BeastIrreg performs BEAST analysis on irregularly spaced time series
func BeastIrreg(data []float64, time []float64, options *BeastOptions) (*BeastResult, error) {
	if len(data) == 0 {
		return nil, errors.New("data cannot be empty")
	}
	if len(time) != len(data) {
		return nil, errors.New("time and data arrays must have the same length")
	}

	// Set default options
	if options == nil {
		options = &BeastOptions{
			Season: "harmonic",
		}
	}

	// Create argument array
	args := make([]*GoDataObject, 0, 10)
	defer func() {
		for _, arg := range args {
			if arg != nil {
				arg.Close()
			}
		}
	}()

	// Algorithm name
	algoObj, err := createStringObject("beast.irreg")
	if err != nil {
		return nil, fmt.Errorf("failed to create algorithm string: %v", err)
	}
	args = append(args, algoObj)

	// Time series data
	dataObj, err := createFloatVectorObject(data)
	if err != nil {
		return nil, fmt.Errorf("failed to create data object: %v", err)
	}
	args = append(args, dataObj)

	// Time vector
	timeObj, err := createFloatVectorObject(time)
	if err != nil {
		return nil, fmt.Errorf("failed to create time object: %v", err)
	}
	args = append(args, timeObj)

	// Options
	optObj, err := createOptionsObject(options)
	if err != nil {
		return nil, fmt.Errorf("failed to create options object: %v", err)
	}
	args = append(args, optObj)

	// Convert and call C function
	cArgs := make([]*C.void, len(args))
	for i, arg := range args {
		cArgs[i] = (*C.void)(unsafe.Pointer(arg.cobj))
	}

	result := C.gexFunction((*unsafe.Pointer)(unsafe.Pointer(&cArgs[0])), C.int(len(args)))
	if result == nil {
		return nil, errors.New("BEAST irregular analysis failed")
	}

	// Convert result
	goResult, err := convertCResultToGo(result)
	if err != nil {
		return nil, fmt.Errorf("failed to convert result: %v", err)
	}

	return goResult, nil
}

// Helper functions for creating C objects from Go data

func createStringObject(str string) (*GoDataObject, error) {
	cStr := C.CString(str)
	defer C.free(unsafe.Pointer(cStr))

	cobj := C.createStringObject(cStr)
	if cobj == nil {
		return nil, errors.New("failed to create string object")
	}

	obj := &GoDataObject{cobj: cobj}
	runtime.SetFinalizer(obj, (*GoDataObject).finalize)
	return obj, nil
}

func createFloatVectorObject(data []float64) (*GoDataObject, error) {
	if len(data) == 0 {
		return nil, errors.New("data cannot be empty")
	}

	// Convert Go float64 slice to C double array
	cData := (*C.double)(C.malloc(C.size_t(len(data)) * C.sizeof_double))
	if cData == nil {
		return nil, errors.New("failed to allocate memory")
	}
	defer C.free(unsafe.Pointer(cData))

	// Copy data
	cSlice := (*[1 << 30]C.double)(unsafe.Pointer(cData))[:len(data):len(data)]
	for i, v := range data {
		cSlice[i] = C.double(v)
	}

	cobj := C.createFloatVector(cData, C.int(len(data)))
	if cobj == nil {
		return nil, errors.New("failed to create float vector object")
	}

	obj := &GoDataObject{cobj: cobj}
	runtime.SetFinalizer(obj, (*GoDataObject).finalize)
	return obj, nil
}

func createOptionsObject(options *BeastOptions) (*GoDataObject, error) {
	// Create struct object
	cobj := C.createStructObject(C.int(6)) // Number of fields
	if cobj == nil {
		return nil, errors.New("failed to create struct object")
	}

	obj := &GoDataObject{cobj: cobj}
	runtime.SetFinalizer(obj, (*GoDataObject).finalize)

	// Set fields
	if err := obj.setStringField("season", options.Season); err != nil {
		return nil, err
	}
	if err := obj.setFloatField("start", options.Start); err != nil {
		return nil, err
	}
	if err := obj.setFloatField("deltat", options.DeltaT); err != nil {
		return nil, err
	}
	if err := obj.setFloatField("period", options.Period); err != nil {
		return nil, err
	}
	if err := obj.setIntField("maxKnotNum", options.MaxKnotNum); err != nil {
		return nil, err
	}
	if err := obj.setBoolField("quiet", options.Quiet); err != nil {
		return nil, err
	}

	return obj, nil
}

func (obj *GoDataObject) setStringField(name, value string) error {
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))

	valueObj, err := createStringObject(value)
	if err != nil {
		return err
	}
	defer valueObj.Close()

	C.setStructField(obj.cobj, cName, valueObj.cobj)
	return nil
}

func (obj *GoDataObject) setFloatField(name string, value float64) error {
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))

	cValue := C.double(value)
	valueObj := C.createFloatVector(&cValue, 1)
	if valueObj == nil {
		return errors.New("failed to create float value")
	}

	C.setStructField(obj.cobj, cName, valueObj)
	return nil
}

func (obj *GoDataObject) setIntField(name string, value int) error {
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))

	cValue := C.int(value)
	valueObj := C.createIntVector(&cValue, 1)
	if valueObj == nil {
		return errors.New("failed to create int value")
	}

	C.setStructField(obj.cobj, cName, valueObj)
	return nil
}

func (obj *GoDataObject) setBoolField(name string, value bool) error {
	intValue := 0
	if value {
		intValue = 1
	}
	return obj.setIntField(name, intValue)
}

// Convert C result back to Go structures
func convertCResultToGo(cResult unsafe.Pointer) (*BeastResult, error) {
	// This is a simplified conversion - in practice, you'd need to implement
	// proper field extraction based on the C structure layout

	result := &BeastResult{
		Metadata: make(map[string]interface{}),
	}

	// Extract fields from C structure
	// Implementation would depend on the actual C structure layout
	// This is a placeholder for the actual conversion logic

	return result, nil
}

// Utility functions

// LoadExample loads example datasets (similar to R/Python versions)
func LoadExample(name string) ([]float64, []float64, error) {
	switch name {
	case "nile":
		// Nile river flow data (1871-1970)
		return getNileData(), getNileYears(), nil
	case "co2":
		// CO2 data
		return getCO2Data(), getCO2Years(), nil
	default:
		return nil, nil, fmt.Errorf("unknown example dataset: %s", name)
	}
}

// Example datasets (placeholder implementations)
func getNileData() []float64 {
	// This would contain the actual Nile river flow data
	// For now, return a simple example
	return []float64{1120, 1160, 963, 1210, 1160, 1160, 813, 1230, 1370, 1140}
}

func getNileYears() []float64 {
	// Years corresponding to Nile data
	years := make([]float64, 10)
	for i := range years {
		years[i] = 1871 + float64(i)
	}
	return years
}

func getCO2Data() []float64 {
	// Placeholder CO2 data
	return []float64{315.7, 316.9, 317.6, 319.0, 320.0, 321.4, 322.2, 323.5}
}

func getCO2Years() []float64 {
	// Years for CO2 data
	years := make([]float64, 8)
	for i := range years {
		years[i] = 1958 + float64(i)
	}
	return years
}

// Version returns the version of the BEAST library
func Version() string {
	return "3.0.0-go"
}

// SetQuietMode controls output verbosity
func SetQuietMode(quiet bool) {
	// Implementation would set global quiet mode in C
}
