/*
 * Go interface for BEAST (Bayesian Estimator of Abrupt change, Seasonality, and Trend)
 * 
 * This file provides C functions that can be called from Go using CGO.
 * It follows the same pattern as the existing R, Python, and MATLAB interfaces.
 */

#include <stdlib.h>
#include <string.h>
#include <stdio.h>
#include <stdarg.h>

// Define macros to avoid assembly issues in CGO context
#ifndef __GNUC__
#define __asm__ asm
#endif

// Define G_INTERFACE to indicate Go interface BEFORE including headers
#ifndef G_INTERFACE
#define G_INTERFACE 1
#endif

// Include BEAST headers
#include "../Source/abc_000_macro.h"
#include "../Source/abc_datatype.h"
#include "../Source/abc_ide_util.h"

// Forward declaration of mainFunction from glue_code.c
extern void* mainFunction(void *prhs[], int nrhs);

// Go-specific data structure to hold objects
typedef struct {
    void*     data;        // Pointer to actual data
    DATA_TYPE type;        // Data type
    int       ndims;       // Number of dimensions  
    int       dims[5];     // Dimension sizes
    int       nelem;       // Total number of elements
    char*     name;        // Field name for struct fields
    int       is_string;   // Flag for string data
    char*     string_data; // String content
} GoDataObject;

// Memory management for Go objects
GoDataObject* createGoDataObject(int type, int ndims, int* dims) {
    GoDataObject* obj = (GoDataObject*)malloc(sizeof(GoDataObject));
    if (!obj) return NULL;
    
    obj->type = (DATA_TYPE)type;
    obj->ndims = ndims;
    obj->nelem = 1;
    obj->name = NULL;
    obj->is_string = 0;
    obj->string_data = NULL;
    
    // Copy dimensions and calculate total elements
    for (int i = 0; i < ndims && i < 5; i++) {
        obj->dims[i] = dims[i];
        obj->nelem *= dims[i];
    }
    for (int i = ndims; i < 5; i++) {
        obj->dims[i] = 1;
    }
    
    // Allocate data based on type
    size_t elem_size;
    switch (obj->type) {
        case DATA_FLOAT:   elem_size = sizeof(float); break;
        case DATA_DOUBLE:  elem_size = sizeof(double); break;
        case DATA_INT32:   elem_size = sizeof(int32_t); break;
        case DATA_INT16:   elem_size = sizeof(int16_t); break;
        case DATA_INT64:   elem_size = sizeof(int64_t); break;
        case DATA_CHAR:    elem_size = sizeof(char); obj->is_string = 1; break;
        default:           elem_size = sizeof(void*); break;
    }
    
    obj->data = calloc(obj->nelem, elem_size);
    if (!obj->data && obj->nelem > 0) {
        free(obj);
        return NULL;
    }
    
    return obj;
}

void destroyGoDataObject(GoDataObject* obj) {
    if (!obj) return;
    
    if (obj->data) {
        free(obj->data);
    }
    if (obj->name) {
        free(obj->name);
    }
    if (obj->string_data) {
        free(obj->string_data);
    }
    free(obj);
}

// Create specific data types
GoDataObject* createFloatVector(double* data, int length) {
    int dims[1] = {length};
    GoDataObject* obj = createGoDataObject(DATA_DOUBLE, 1, dims);
    if (!obj) return NULL;
    
    if (data && length > 0) {
        memcpy(obj->data, data, length * sizeof(double));
    }
    return obj;
}

GoDataObject* createIntVector(int* data, int length) {
    int dims[1] = {length};
    GoDataObject* obj = createGoDataObject(DATA_INT32, 1, dims);
    if (!obj) return NULL;
    
    if (data && length > 0) {
        memcpy(obj->data, data, length * sizeof(int));
    }
    return obj;
}

GoDataObject* createStringObject(const char* str) {
    if (!str) return NULL;
    
    int len = strlen(str);
    int dims[1] = {len + 1};
    GoDataObject* obj = createGoDataObject(DATA_CHAR, 1, dims);
    if (!obj) return NULL;
    
    obj->string_data = (char*)malloc(len + 1);
    if (!obj->string_data) {
        destroyGoDataObject(obj);
        return NULL;
    }
    
    strcpy(obj->string_data, str);
    return obj;
}

GoDataObject* createStructObject(int nfields) {
    int dims[1] = {nfields};
    GoDataObject* obj = createGoDataObject(DATA_STRUCT, 1, dims);
    if (!obj) return NULL;
    
    // Allocate array of pointers for struct fields
    obj->data = calloc(nfields, sizeof(GoDataObject*));
    return obj;
}

void setStructField(GoDataObject* obj, const char* name, GoDataObject* value) {
    if (!obj || !name || !value || obj->type != DATA_STRUCT) return;
    
    // Simple implementation - in practice you'd want a hash table or similar
    // For now, just store the value (this is a simplified version)
    GoDataObject** fields = (GoDataObject**)obj->data;
    
    // Find first empty slot or matching name
    for (int i = 0; i < obj->nelem; i++) {
        if (!fields[i]) {
            fields[i] = value;
            if (value->name) free(value->name);
            value->name = strdup(name);
            break;
        }
    }
}

// Data extraction functions
double* getFloatArray(GoDataObject* obj, int* length) {
    if (!obj || !length) return NULL;
    
    *length = obj->nelem;
    if (obj->type == DATA_DOUBLE) {
        return (double*)obj->data;
    } else if (obj->type == DATA_FLOAT) {
        // Convert float to double
        float* fdata = (float*)obj->data;
        double* ddata = (double*)malloc(obj->nelem * sizeof(double));
        if (!ddata) return NULL;
        
        for (int i = 0; i < obj->nelem; i++) {
            ddata[i] = (double)fdata[i];
        }
        return ddata;
    }
    return NULL;
}

int* getIntArray(GoDataObject* obj, int* length) {
    if (!obj || !length) return NULL;
    
    *length = obj->nelem;
    if (obj->type == DATA_INT32) {
        return (int*)obj->data;
    }
    return NULL;
}

char* getString(GoDataObject* obj) {
    if (!obj) return NULL;
    
    if (obj->is_string && obj->string_data) {
        return strdup(obj->string_data);
    }
    return NULL;
}

GoDataObject* getStructField(GoDataObject* obj, const char* name) {
    if (!obj || !name || obj->type != DATA_STRUCT) return NULL;
    
    GoDataObject** fields = (GoDataObject**)obj->data;
    for (int i = 0; i < obj->nelem; i++) {
        if (fields[i] && fields[i]->name && strcmp(fields[i]->name, name) == 0) {
            return fields[i];
        }
    }
    return NULL;
}

// Main interface function for Go
void* gexFunction(void** args, int nargs) {
    if (nargs == 0) return NULL;
    
    // Convert Go objects to format expected by mainFunction
    void* prhs[10];
    int nrhs = nargs < 10 ? nargs : 10;
    
    for (int i = 0; i < nrhs; i++) {
        prhs[i] = args[i];
    }
    
    // Call the main BEAST function
    void* result = mainFunction(prhs, nrhs);
    
    return result;
}

// Go interface implementations of required functions from abc_ide_util.h
// These are simplified implementations for the Go interface

#if G_INTERFACE == 1

// Define interface-specific macros and functions
#define r_printf(...)   printf(__VA_ARGS__)
#define r_error(...)    fprintf(stderr, __VA_ARGS__)
#define r_warning(...)  fprintf(stderr, "Warning: " __VA_ARGS__)
#define r_malloc(x)     malloc(x)
#define r_free(x)       free(x)
#define IDE_NULL        NULL

// Implement required interface functions for Go
VOID_PTR GetFieldByIdx(VOID_PTR strucVar, I32 ind) {
    GoDataObject* obj = (GoDataObject*)strucVar;
    if (!obj || obj->type != DATA_STRUCT || ind >= obj->nelem) return NULL;
    
    GoDataObject** fields = (GoDataObject**)obj->data;
    return fields[ind];
}

void GetFieldNameByIdx(VOID_PTR strucVar, I32 ind0, char* str, int buflen) {
    GoDataObject* obj = (GoDataObject*)strucVar;
    if (!obj || !str || obj->type != DATA_STRUCT || ind0 >= obj->nelem) {
        if (str && buflen > 0) str[0] = '\0';
        return;
    }
    
    GoDataObject** fields = (GoDataObject**)obj->data;
    if (fields[ind0] && fields[ind0]->name) {
        strncpy(str, fields[ind0]->name, buflen - 1);
        str[buflen - 1] = '\0';
    } else {
        str[0] = '\0';
    }
}

void* CreateNumVector(DATA_TYPE dtype, int length, VOIDPTR* data_ptr) {
    int dims[1] = {length};
    GoDataObject* obj = createGoDataObject(dtype, 1, dims);
    if (obj && data_ptr) {
        *data_ptr = obj->data;
    }
    return obj;
}

F64 GetScalar(const void* ptr) {
    GoDataObject* obj = (GoDataObject*)ptr;
    if (!obj || !obj->data) return 0.0;
    
    switch (obj->type) {
        case DATA_DOUBLE: return *((double*)obj->data);
        case DATA_FLOAT:  return (double)*((float*)obj->data);
        case DATA_INT32:  return (double)*((int32_t*)obj->data);
        case DATA_INT64:  return (double)*((int64_t*)obj->data);
        case DATA_INT16:  return (double)*((int16_t*)obj->data);
        default: return 0.0;
    }
}

void* GetData(const void* ptr) {
    GoDataObject* obj = (GoDataObject*)ptr;
    return obj ? obj->data : NULL;
}

int GetDataType(VOID_PTR Y) {
    GoDataObject* obj = (GoDataObject*)Y;
    return obj ? obj->type : DATA_UNKNOWN;
}

int GetDim1(const void* ptr) {
    GoDataObject* obj = (GoDataObject*)ptr;
    return obj ? obj->dims[0] : 0;
}

int GetDim2(const void* ptr) {
    GoDataObject* obj = (GoDataObject*)ptr;
    return (obj && obj->ndims > 1) ? obj->dims[1] : 1;
}

int GetNumOfDim(const void* ptr) {
    GoDataObject* obj = (GoDataObject*)ptr;
    return obj ? obj->ndims : 0;
}

void GetDimensions(const void* ptr, int dims[], int ndims) {
    GoDataObject* obj = (GoDataObject*)ptr;
    if (!obj || !dims) return;
    
    int copy_dims = ndims < obj->ndims ? ndims : obj->ndims;
    for (int i = 0; i < copy_dims; i++) {
        dims[i] = obj->dims[i];
    }
    for (int i = copy_dims; i < ndims; i++) {
        dims[i] = 1;
    }
}

int GetNumberOfElements(const void* ptr) {
    GoDataObject* obj = (GoDataObject*)ptr;
    return obj ? obj->nelem : 0;
}

int IsChar(void* ptr) {
    GoDataObject* obj = (GoDataObject*)ptr;
    return obj ? (obj->type == DATA_CHAR || obj->is_string) : 0;
}

int IsNumeric(void* ptr) {
    GoDataObject* obj = (GoDataObject*)ptr;
    if (!obj) return 0;
    return (obj->type == DATA_FLOAT || obj->type == DATA_DOUBLE || 
            obj->type == DATA_INT32 || obj->type == DATA_INT16 || 
            obj->type == DATA_INT64);
}

int IsDouble(void* ptr) {
    GoDataObject* obj = (GoDataObject*)ptr;
    return obj ? (obj->type == DATA_DOUBLE) : 0;
}

int IsSingle(void* ptr) {
    GoDataObject* obj = (GoDataObject*)ptr;
    return obj ? (obj->type == DATA_FLOAT) : 0;
}

int IsInt32(void* ptr) {
    GoDataObject* obj = (GoDataObject*)ptr;
    return obj ? (obj->type == DATA_INT32) : 0;
}

int IsStruct(void* ptr) {
    GoDataObject* obj = (GoDataObject*)ptr;
    return obj ? (obj->type == DATA_STRUCT) : 0;
}

int IsEmpty(void* ptr) {
    GoDataObject* obj = (GoDataObject*)ptr;
    return obj ? (obj->nelem == 0) : 1;
}

I32 GetCharArray(void* ptr, char* dst, int n) {
    GoDataObject* obj = (GoDataObject*)ptr;
    if (!obj || !dst || !obj->string_data) return 0;
    
    strncpy(dst, obj->string_data, n - 1);
    dst[n - 1] = '\0';
    return strlen(dst);
}

// Additional required functions (simplified implementations)
int IsInt16(void* ptr) { 
    GoDataObject* obj = (GoDataObject*)ptr;
    return obj ? (obj->type == DATA_INT16) : 0; 
}

int IsInt64(void* ptr) { 
    GoDataObject* obj = (GoDataObject*)ptr;
    return obj ? (obj->type == DATA_INT64) : 0; 
}

int IsLogical(void* ptr) { 
    return IsInt32(ptr); // Treat as int32 for now
}

int IsCell(void* ptr) { 
    return 0; // Not implemented for Go interface
}

int IsClass(void* ptr, char* classstr) { 
    return 0; // Not implemented for Go interface
}

// Additional required functions for Go interface
void AddStringAttribute(void* listVar, const char* field, const char* value) {
    // Simplified implementation for Go interface
    (void)listVar; (void)field; (void)value;
}

I32 CheckInterrupt(void) {
    // No interrupt checking for Go interface
    return 0;
}

void ConsumeInterruptSignal(void) {
    // No interrupt handling for Go interface
}

void* CreateNumVar(DATA_TYPE dtype, int* dims, int ndims, VOIDPTR* data_ptr) {
    GoDataObject* obj = createGoDataObject(dtype, ndims, dims);
    if (obj && data_ptr) {
        *data_ptr = obj->data;
    }
    return obj;
}

void* CreateStructVar(FIELD_ITEM* fieldList, int nfields) {
    (void)fieldList; // Not used in simplified implementation
    return createStructObject(nfields);
}

I32 GetCharVecElem(void* ptr, int idx, char* dst, int n) {
    // Simplified implementation
    (void)ptr; (void)idx;
    if (dst && n > 0) dst[0] = '\0';
    return 0;
}

I32 GetConsoleWidth(void) {
    return 80; // Default console width
}

void* GetField(const void* structVar, char* fname) {
    return getStructField((GoDataObject*)structVar, fname);
}

void* GetField123(const void* structVar, char* fname, int nPartial) {
    (void)nPartial;
    return GetField(structVar, fname);
}

F64 GetNumericElement(const void* Y, I32 idx) {
    GoDataObject* obj = (GoDataObject*)Y;
    if (!obj || !obj->data || idx >= obj->nelem) return 0.0;
    
    switch (obj->type) {
        case DATA_DOUBLE: return ((double*)obj->data)[idx];
        case DATA_FLOAT:  return (double)((float*)obj->data)[idx];
        case DATA_INT32:  return (double)((int32_t*)obj->data)[idx];
        case DATA_INT64:  return (double)((int64_t*)obj->data)[idx];
        case DATA_INT16:  return (double)((int16_t*)obj->data)[idx];
        default: return 0.0;
    }
}

I32 GetNumberOfFields(const void* structVar) {
    GoDataObject* obj = (GoDataObject*)structVar;
    return (obj && obj->type == DATA_STRUCT) ? obj->nelem : 0;
}

I32 JDN_to_DateNum(int jdn) {
    // Simplified date conversion
    return jdn;
}

void* PROTECT(void* ptr) {
    // No memory protection needed for Go interface
    return ptr;
}

void UNPROTECT(int n) {
    // No memory unprotection needed for Go interface
    (void)n;
}

#endif // G_INTERFACE
