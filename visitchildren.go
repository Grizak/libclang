package libclang

/*
#include <stdint.h>
#include <clang-c/Index.h>

// Implemented in Go (see //export below).
enum CXChildVisitResult goVisitChildrenCallback(CXCursor cursor, CXCursor parent, uintptr_t id);

// clang passes CXClientData (void*). Convert it to uintptr_t immediately so
// Go never sees the callback ID typed as a pointer.
static enum CXChildVisitResult visitChildrenTrampoline(CXCursor cursor, CXCursor parent, CXClientData data) {
	return goVisitChildrenCallback(cursor, parent, (uintptr_t)data);
}

// The ID crosses into C as uintptr_t and is cast to CXClientData only here.
static void visitChildrenC(CXCursor parent, uintptr_t id) {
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

type childVisitCallback func(cursor C.CXCursor, parent C.CXCursor) C.enum_CXChildVisitResult
type ChildVisitCallback func(cursor Cursor, parent Cursor) ChildVisitResult

var (
	childVisitCallbackLock   sync.Mutex
	childVisitCallbackNextId uintptr
	childVisitCallbackMap    = make(map[uintptr]childVisitCallback)
)

// registerChildVisitCallback stores cb and returns an ID that is safe to pass
// through C as a plain integer.
func registerChildVisitCallback(cb childVisitCallback) uintptr {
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

func lookupChildVisitCallback(id uintptr) childVisitCallback {
	childVisitCallbackLock.Lock()
	defer childVisitCallbackLock.Unlock()

	return childVisitCallbackMap[id]
}

//export goVisitChildrenCallback
func goVisitChildrenCallback(cursor C.CXCursor, parent C.CXCursor, id C.uintptr_t) C.enum_CXChildVisitResult {
	cb := lookupChildVisitCallback(uintptr(id))
	return cb(cursor, parent)
}

func visitChildren(cursor C.CXCursor, cb childVisitCallback) {
	id := registerChildVisitCallback(cb)
	defer unregisterChildVisitCallback(id)

	C.visitChildrenC(cursor, C.uintptr_t(id))
}

func VisitChildren(cursor Cursor, cb ChildVisitCallback) {
	visitChildren(cursor.c(), func(cursor, parent C.CXCursor) C.enum_CXChildVisitResult {
		// Ignore children that are in system headers.
		// May want to make this configurable in the future.
		loc := C.clang_getCursorLocation(cursor)
		inSystemHeader := C.clang_Location_isInSystemHeader(loc) != 0
		if inSystemHeader {
			return C.CXChildVisit_Continue
		}

		res := cb(Cursor(cursor), Cursor(parent))
		return C.enum_CXChildVisitResult(res)
	})
}
