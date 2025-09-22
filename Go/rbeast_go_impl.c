/*
 * Go interface implementation functions for BEAST
 * 
 * This file provides the actual function implementations needed for linking
 * without the macro conflicts from the main headers.
 */

#include <stdlib.h>
#include <string.h>
#include <stdio.h>
#include <stdarg.h>

// Define G_INTERFACE before any includes
#define G_INTERFACE 1

// Include only essential headers without the macro definitions
#include "../Source/abc_datatype.h"

// Function implementations that are needed as actual symbols
void r_error(const char* format, ...) {
    va_list args;
    va_start(args, format);
    vfprintf(stderr, format, args);
    va_end(args);
}

void r_printf(const char* format, ...) {
    va_list args;
    va_start(args, format);
    vprintf(format, args);
    va_end(args);
}

void r_warning(const char* format, ...) {
    va_list args;
    va_start(args, format);
    fprintf(stderr, "Warning: ");
    vfprintf(stderr, format, args);
    va_end(args);
}
