# Makefile for BEAST Go bindings

# Compiler and flags
CC = gcc
CFLAGS = -O3 -fPIC -Wall -Wextra -std=gnu11
CFLAGS += -DCOMPILER_GCC=1 -DG_INTERFACE=1 -DR_INTERFACE=0 -DM_INTERFACE=0 -DP_INTERFACE=0
CFLAGS += -I../Source

# Architecture-specific flags
UNAME_M := $(shell uname -m)
ifeq ($(UNAME_M),arm64)
    CFLAGS += -DARM64_ARCH=1
else ifeq ($(UNAME_M),aarch64)
    CFLAGS += -DARM64_ARCH=1
else ifeq ($(UNAME_M),x86_64)
    CFLAGS += -DX86_64_ARCH=1
endif

# Source directories
SOURCE_DIR = ../Source
GO_DIR = .

# Source files
BEAST_SOURCES = $(wildcard $(SOURCE_DIR)/*.c)
GO_INTERFACE_SOURCES = rbeast_go_interface.c rbeast_go_impl.c

# Filter out main files and GUI components we don't need
BEAST_SOURCES := $(filter-out $(SOURCE_DIR)/_beastv2_gui_%.c, $(BEAST_SOURCES))
BEAST_SOURCES := $(filter-out $(SOURCE_DIR)/abc_win32_demo.c, $(BEAST_SOURCES))

# Object files
BEAST_OBJECTS = $(BEAST_SOURCES:.c=.o)
GO_INTERFACE_OBJECTS = $(GO_INTERFACE_SOURCES:.c=.o)

# Library name
LIBRARY = librbeast.a

# Default target
all: $(LIBRARY)

# Build static library
$(LIBRARY): $(BEAST_OBJECTS) $(GO_INTERFACE_OBJECTS)
	ar rcs $@ $^
	ranlib $@

# Compile BEAST source files
$(SOURCE_DIR)/%.o: $(SOURCE_DIR)/%.c
	$(CC) $(CFLAGS) -c $< -o $@

# Compile Go interface files  
%.o: %.c
	$(CC) $(CFLAGS) -c $< -o $@

# Build Go module
build: $(LIBRARY)
	go build -v ./...

# Run tests
test: build
	go test -v ./...

# Run examples
examples: build
	go run examples/basic_example.go

# Clean build artifacts
clean:
	rm -f $(BEAST_OBJECTS) $(GO_INTERFACE_OBJECTS) $(LIBRARY)
	go clean

# Install Go module dependencies
deps:
	go mod tidy
	go mod download

# Format Go code
fmt:
	go fmt ./...

# Run Go vet
vet:
	go vet ./...

# Run linter (requires golangci-lint)
lint:
	golangci-lint run

# Generate documentation
docs:
	go doc -all .

# Create release build
release: clean
	$(MAKE) CFLAGS="$(CFLAGS) -DNDEBUG" all

# Debug build
debug: clean
	$(MAKE) CFLAGS="$(CFLAGS) -g -DDEBUG" all

# Help target
help:
	@echo "Available targets:"
	@echo "  all      - Build library and run tests"
	@echo "  build    - Build Go module"
	@echo "  test     - Run Go tests"
	@echo "  examples - Run example programs"
	@echo "  clean    - Clean build artifacts"
	@echo "  deps     - Install Go dependencies"
	@echo "  fmt      - Format Go code"
	@echo "  vet      - Run go vet"
	@echo "  lint     - Run golangci-lint"
	@echo "  docs     - Generate documentation"
	@echo "  release  - Create optimized release build"
	@echo "  debug    - Create debug build"
	@echo "  help     - Show this help"

.PHONY: all build test examples clean deps fmt vet lint docs release debug help
