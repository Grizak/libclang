package libclang

// #include <stdlib.h>
// #include <stdint.h>
// #include <clang-c/Index.h>
// static void translationUnitCursor(CXTranslationUnit u, int *kind, int *xdata, uintptr_t *d0, uintptr_t *d1, uintptr_t *d2) {
//     CXCursor c = clang_getTranslationUnitCursor(u); *kind = c.kind; *xdata = c.xdata;
//     *d0 = (uintptr_t)c.data[0]; *d1 = (uintptr_t)c.data[1]; *d2 = (uintptr_t)c.data[2];
// }
import "C"

import (
	"fmt"
	"path"
	"unsafe"
)

type Unit struct {
	c C.CXTranslationUnit
}

func ParseUnit(sourceFilepath string) (Unit, error) {
	var unit Unit

	cFilepath := C.CString(sourceFilepath)
	defer C.free(unsafe.Pointer(cFilepath))

	resourceDir, err := clangResourceDir()
	if err != nil {
		return unit, err
	}

	parseArgs := []*C.char{
		C.CString("-I"),
		C.CString(path.Join(resourceDir, "include")),
	}
	defer func() {
		for _, cString := range parseArgs {
			C.free(unsafe.Pointer(cString))
		}
	}()

	index := C.clang_createIndex(0, 1)
	defer C.clang_disposeIndex(index)

	parseRes := C.clang_parseTranslationUnit2(
		index, cFilepath, &parseArgs[0], C.int(len(parseArgs)), nil, 0,
		C.CXTranslationUnit_SkipFunctionBodies, &unit.c,
	)
	if parseRes != C.CXError_Success {
		return unit, fmt.Errorf("non-zero error %d from clang_parseTranslationUnit2 for %s\n",
			parseRes, sourceFilepath)

	}

	return unit, nil
}

func (u Unit) Cursor() Cursor {
	var kind, xdata C.int
	var d0, d1, d2 C.uintptr_t
	C.translationUnitCursor(u.c, &kind, &xdata, &d0, &d1, &d2)
	return makeCursor(kind, xdata, d0, d1, d2)
}

func (u Unit) Destroy() {
	C.clang_disposeTranslationUnit(u.c)
}
