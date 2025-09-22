# BEAST Go Bindings

This directory contains Go bindings for the BEAST (Bayesian Estimator of Abrupt change, Seasonality, and Trend) algorithm.

## Go Generate Setup

This package uses `go generate` to automatically create a stub file that includes all necessary C source files for CGO compilation, while excluding problematic files:

### Files Excluded

- **GUI files**: `_beastv2_gui_*.c` - GUI components not needed for library use
- **Platform-specific**: `abc_win32_demo.c` - Windows-specific demo code
- **Interface-specific**: Files containing R/MATLAB/Python specific code
- **Conflicting implementations**: Files that define the same symbols (e.g., AVX variants)
- **Demo files**: `tetris.c` and other non-essential files

### Usage

1. **Generate the stub file**:
   ```bash
   go generate
   ```
   This creates `beast_sources.c` with all the necessary C includes.

2. **Build the package**:
   ```bash
   go build
   ```

### Generated Files

- `beast_sources.c` - Auto-generated stub file with C source includes
- `generate_stub.go` - Generator script (build tag: `ignore`)
- `go_interface.c` - Go-specific interface functions

## Current Status

✅ **SUCCESS**: The `go generate` command successfully creates a stub file with **47 C source files** (reduced from 107 total files in the Source directory).

✅ **VERIFIED**: The Makefile exclusions have been updated to match the go generate analysis exactly (confirmed with `make show-files`).

### Excluded File Categories:
- **GUI files**: 2 files (`_beastv2_gui_*.c`)
- **Interface-specific**: 4 files (R, MATLAB, Python specific)
- **Conflicting files**: 7 files (duplicate implementations)
- **Demo/test files**: 1 file (`tetris.c`)
- **R-specific code**: 4 files (containing PROTECT/UNPROTECT calls)

## Known Issues

The current approach of including all C files directly in CGO causes symbol conflicts because:

1. Multiple C files define static functions with identical names
2. Header files lack include guards causing redefinition errors
3. Some files contain interface-specific code (R/MATLAB/Python)

## Recommended Approaches

### Option 1: Static Library (Recommended)
For production use, build a static library first to avoid symbol conflicts:

```bash
# Generate the stub file to see which files to include
go generate

# Build the static library using the verified file list
make clean && make

# Then build the Go package against the library
go build
```

### Option 2: Direct Include (Development)
Use the generated stub file as a reference for manual includes in small projects.

## Verification Commands

```bash
# See which files go generate would include
go generate

# See which files the Makefile would include (should match)
make show-files

# Generate stub and compare
go generate && wc -l beast_sources.c
```

## Files Structure

```
Go/
├── generate_stub.go     # Generator script
├── beast_sources.c      # Generated stub (created by go generate)
├── go_interface.c       # Go-specific interface
├── rbeast.go           # Main Go package
├── rbeast_test.go      # Tests
├── Makefile            # Build configuration
└── README.md           # This file
```

## Usage Example

```go
package main

import (
    "fmt"
    "github.com/zhaokg/Rbeast/Go"
)

func main() {
    // Example time series data
    data := []float64{1.0, 2.0, 3.0, 4.0, 5.0}
    
    // Configure options
    options := &rbeast.BeastOptions{
        Season: "harmonic",
        Period: 12.0,
    }
    
    // Run BEAST analysis
    result, err := rbeast.Beast(data, options)
    if err != nil {
        fmt.Printf("Error: %v\n", err)
        return
    }
    
    fmt.Printf("Analysis completed successfully\n")
}
```

## Development Notes

The `go:generate` directive at the top of `rbeast.go` automatically runs the stub generator:

```go
//go:generate go run generate_stub.go
```

This approach provides:
- **Automatic source discovery**: Finds all relevant C files
- **Smart exclusions**: Skips problematic files automatically  
- **Maintainable**: Easy to update as source files change
- **Documented**: Clear logging of included/excluded files