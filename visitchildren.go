package libclang

/*
#include <stdint.h>
#include <clang-c/Index.h>

// Implemented in Go (see //export below).
enum CXChildVisitResult goVisitChildrenCallback(
	int kind, int xdata, uintptr_t data0, uintptr_t data1, uintptr_t data2,
	int parent_kind, int parent_xdata, uintptr_t parent_data0, uintptr_t parent_data1, uintptr_t parent_data2,
	uintptr_t id);

// clang passes CXClientData (void*). Convert it to uintptr_t immediately so
// Go never sees the callback ID typed as a pointer.
static enum CXChildVisitResult visitChildrenTrampoline(CXCursor cursor, CXCursor parent, CXClientData data) {
	return goVisitChildrenCallback(cursor.kind, cursor.xdata,
		(uintptr_t)cursor.data[0], (uintptr_t)cursor.data[1], (uintptr_t)cursor.data[2],
		parent.kind, parent.xdata,
		(uintptr_t)parent.data[0], (uintptr_t)parent.data[1], (uintptr_t)parent.data[2],
		(uintptr_t)data);
}

// The ID crosses into C as uintptr_t and is cast to CXClientData only here.
static void visitChildrenC(int kind, int xdata, uintptr_t d0, uintptr_t d1, uintptr_t d2, uintptr_t id) {
	CXCursor parent = {kind, xdata, {(const void*)d0, (const void*)d1, (const void*)d2}};
	clang_visitChildren(parent, visitChildrenTrampoline, (CXClientData)id);
}
*/
import "C"

import (
	"sync"
)

type ChildVisitResult C.enum_CXChildVisitResult

const ChildVisit_Break = ChildVisitResult(C.CXChildVisit_Break)
const ChildVisit_Continue = ChildVisitResult(C.CXChildVisit_Continue)
const ChildVisit_Recurse = ChildVisitResult(C.CXChildVisit_Recurse)

type ChildVisitCallback func(cursor Cursor, parent Cursor) ChildVisitResult

var (
	childVisitCallbackLock   sync.Mutex
	childVisitCallbackNextId uintptr
	childVisitCallbackMap    = make(map[uintptr]ChildVisitCallback)
)

// registerChildVisitCallback stores cb and returns an ID that is safe to pass
// through C as a plain integer.
func registerChildVisitCallback(cb ChildVisitCallback) uintptr {
	childVisitCallbackLock.Lock()
	defer childVisitCallbackLock.Unlock()

	childVisitCallbackNextId++
	childVisitCallbackMap[childVisitCallbackNextId] = cb
	return childVisitCallbackNextId
}

func unregisterChildVisitCallback(id uintptr) {
	childVisitCallbackLock.Lock()
	defer childVisitCallbackLock.Unlock()

	delete(childVisitCallbackMap, id)
}

func lookupChildVisitCallback(id uintptr) ChildVisitCallback {
	childVisitCallbackLock.Lock()
	defer childVisitCallbackLock.Unlock()

	return childVisitCallbackMap[id]
}

//export goVisitChildrenCallback
func goVisitChildrenCallback(kind C.int, xdata C.int, data0, data1, data2 C.uintptr_t,
	parentKind C.int, parentXdata C.int, parentData0, parentData1, parentData2 C.uintptr_t,
	id C.uintptr_t) C.enum_CXChildVisitResult {
	cb := lookupChildVisitCallback(uintptr(id))
	cursor := makeCursor(kind, xdata, data0, data1, data2)
	parent := makeCursor(parentKind, parentXdata, parentData0, parentData1, parentData2)
	return C.enum_CXChildVisitResult(cb(cursor, parent))
}

func visitChildren(cursor Cursor, cb ChildVisitCallback) {
	id := registerChildVisitCallback(cb)
	defer unregisterChildVisitCallback(id)

	C.visitChildrenC(cursor.kind, cursor.xdata, cursor.data[0], cursor.data[1], cursor.data[2], C.uintptr_t(id))
}

func VisitChildren(cursor Cursor, cb ChildVisitCallback) {
	visitChildren(cursor, func(cursor, parent Cursor) ChildVisitResult {
		// Ignore children that are in system headers.
		// May want to make this configurable in the future.
		loc := cursor.location()
		inSystemHeader := C.clang_Location_isInSystemHeader(loc) != 0
		if inSystemHeader {
			return ChildVisit_Continue
		}

		return cb(cursor, parent)
	})
}
