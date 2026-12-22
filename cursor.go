package libclang

// #include <stdint.h>
// #include <clang-c/Index.h>
// static CXCursor makeCursor(int kind, int xdata, uintptr_t d0, uintptr_t d1, uintptr_t d2) {
//     CXCursor c; c.kind = kind; c.xdata = xdata;
//     c.data[0] = (const void*)d0; c.data[1] = (const void*)d1; c.data[2] = (const void*)d2; return c;
// }
// static CXSourceLocation cursorLocation(int kind, int xdata, uintptr_t d0, uintptr_t d1, uintptr_t d2) {
//     return clang_getCursorLocation(makeCursor(kind, xdata, d0, d1, d2));
// }
// static CXString cursorSpelling(int kind, int xdata, uintptr_t d0, uintptr_t d1, uintptr_t d2) {
//     return clang_getCursorSpelling(makeCursor(kind, xdata, d0, d1, d2));
// }
// static enum CXCursorKind cursorKind(int kind, int xdata, uintptr_t d0, uintptr_t d1, uintptr_t d2) {
//     return clang_getCursorKind(makeCursor(kind, xdata, d0, d1, d2));
// }
// static CXType cursorType(int kind, int xdata, uintptr_t d0, uintptr_t d1, uintptr_t d2) {
//     return clang_getCursorType(makeCursor(kind, xdata, d0, d1, d2));
// }
// static enum CX_StorageClass cursorStorageClass(int kind, int xdata, uintptr_t d0, uintptr_t d1, uintptr_t d2) {
//     return clang_Cursor_getStorageClass(makeCursor(kind, xdata, d0, d1, d2));
// }
// static long long cursorEnumValue(int kind, int xdata, uintptr_t d0, uintptr_t d1, uintptr_t d2) {
//     return clang_getEnumConstantDeclValue(makeCursor(kind, xdata, d0, d1, d2));
// }
// static unsigned long long cursorEnumUnsignedValue(int kind, int xdata, uintptr_t d0, uintptr_t d1, uintptr_t d2) {
//     return clang_getEnumConstantDeclUnsignedValue(makeCursor(kind, xdata, d0, d1, d2));
// }
// static enum CXAvailabilityKind cursorAvailability(int kind, int xdata, uintptr_t d0, uintptr_t d1, uintptr_t d2) {
//     return clang_getCursorAvailability(makeCursor(kind, xdata, d0, d1, d2));
// }
import "C"

// Cursor stores CXCursor's pointer fields as uintptr values. libclang uses
// sentinel values in those fields, so keeping a C.CXCursor on the Go stack
// can make the Go GC mistake a sentinel for a Go pointer.
type Cursor struct {
	kind, xdata C.int
	data        [3]C.uintptr_t
}

func makeCursor(kind, xdata C.int, d0, d1, d2 C.uintptr_t) Cursor {
	return Cursor{kind: kind, xdata: xdata, data: [3]C.uintptr_t{d0, d1, d2}}
}

func (c Cursor) location() C.CXSourceLocation {
	return C.cursorLocation(c.kind, c.xdata, c.data[0], c.data[1], c.data[2])
}

func (c Cursor) args() (C.int, C.int, C.uintptr_t, C.uintptr_t, C.uintptr_t) {
	return c.kind, c.xdata, c.data[0], c.data[1], c.data[2]
}

func (c Cursor) Spelling() string {
	k, x, d0, d1, d2 := c.args()
	return cxString(C.cursorSpelling(k, x, d0, d1, d2))
}

func (c Cursor) Kind() CursorKind {
	k, x, d0, d1, d2 := c.args()
	kind := C.cursorKind(k, x, d0, d1, d2)
	return CursorKind(kind)
}

func (c Cursor) Type() Type {
	k, x, d0, d1, d2 := c.args()
	return Type(C.cursorType(k, x, d0, d1, d2))
}

func (c Cursor) IsStatic() bool {
	k, x, d0, d1, d2 := c.args()
	return C.cursorStorageClass(k, x, d0, d1, d2) == C.CX_SC_Static
}

func (c Cursor) Location() (string, int, int) {
	loc := c.location()
	var file C.CXFile
	var line C.unsigned
	var column C.unsigned
	C.clang_getSpellingLocation(loc, &file, &line, &column, nil)
	filename := C.clang_getFileName(file)
	return cxString(filename), int(line), int(column)
}

func (c Cursor) EnumConstantDeclValue() int64 {
	k, x, d0, d1, d2 := c.args()
	return int64(C.cursorEnumValue(k, x, d0, d1, d2))
}

func (c Cursor) EnumConstantDeclUnsignedValue() uint64 {
	k, x, d0, d1, d2 := c.args()
	return uint64(C.cursorEnumUnsignedValue(k, x, d0, d1, d2))
}

func (c Cursor) Availability() AvailabilityKind {
	k, x, d0, d1, d2 := c.args()
	return AvailabilityKind(C.cursorAvailability(k, x, d0, d1, d2))
}

func (c Cursor) IsDeprecated() bool {
	return c.Availability() == Availability_Deprecated
}
