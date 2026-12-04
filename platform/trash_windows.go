//go:build windows

package platform

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/ironpark/ggui/internal/platform/win32"
	"golang.org/x/sys/windows"
)

// Windows IFileOperation constants and GUIDs (ShObjIdl_core.h).
const (
	trashCLSCTXAll = 0x00000017

	trashFOFNoUI             = 0x00000614
	trashFOFXRecycleOnDelete = 0x00080000
	trashFOFXAddUndoRecord   = 0x20000000
	trashOperationFlags      = trashFOFNoUI | trashFOFXRecycleOnDelete | trashFOFXAddUndoRecord

	// TSF_DELETE_RECYCLE_IF_POSSIBLE: passed in PreDeleteItem dwFlags when
	// Windows will actually recycle the item rather than permanently delete it.
	trashTSFDeleteRecycleIfPossible = 0x00000004

	trashEPointer       = 0x80004003
	trashHRFileNotFound = 0x80070002
	trashHRPathNotFound = 0x80070003
)

// IFileOperation vtable slots (0..2 IUnknown).
const (
	iFileOpSetOperationFlags       = 5
	iFileOpDeleteItem              = 18
	iFileOpPerformOperations       = 21
	iFileOpGetAnyOperationsAborted = 22
)

var (
	trashCLSIDFileOperation              = win32.MustGUID("{3AD05575-8857-4850-9277-11B85BDB8E09}")
	trashIIDIFileOperation               = win32.MustGUID("{947AAB5F-0A5C-4C13-B4D6-4BF7836FC9F8}")
	trashIIDIShellItem                   = win32.MustGUID("{43826D1E-E718-42EE-BC55-A1E261C37BFE}")
	trashIIDIFileOperationProgressSink   = win32.MustGUID("{04B0F1A7-9490-44BC-96E1-4296A31252E2}")
	trashProcSHCreateItemFromParsingName = win32.Shell32.NewProc("SHCreateItemFromParsingName")
)

func moveToTrash(path string) error {
	abs, _, err := resolveTrashPath(path)
	if err != nil {
		return err
	}

	// Run on a dedicated STA thread so we never disturb the caller's COM
	// apartment (which may be MTA or a UI thread).
	errCh := make(chan error, 1)
	go func() {
		errCh <- moveToTrashSTA(abs)
	}()
	return <-errCh
}

func moveToTrashSTA(abs string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hr, _, _ := win32.ProcCoInitializeEx.Call(0, win32.CoInitApartmentThreaded)
	if win32.HResultFailed(hr) {
		return fmt.Errorf("platform: move to trash: CoInitializeEx failed: 0x%08x", uint32(hr))
	}
	defer win32.ProcCoUninitialize.Call()

	u16Path, err := windows.UTF16PtrFromString(abs)
	if err != nil {
		return fmt.Errorf("platform: move to trash: %w", err)
	}

	var shellItem uintptr
	hr, _, _ = trashProcSHCreateItemFromParsingName.Call(
		uintptr(unsafe.Pointer(u16Path)),
		0,
		uintptr(unsafe.Pointer(&trashIIDIShellItem)),
		uintptr(unsafe.Pointer(&shellItem)),
	)
	runtime.KeepAlive(u16Path)
	if win32.HResultFailed(hr) || shellItem == 0 {
		return mapWinTrashHRESULT("SHCreateItemFromParsingName", hr)
	}
	defer win32.ComRelease(shellItem)

	sinkPtr, err := newTrashSink()
	if err != nil {
		return err
	}
	defer win32.ComRelease(sinkPtr)

	var fileOp uintptr
	hr, _, _ = win32.ProcCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&trashCLSIDFileOperation)),
		0,
		trashCLSCTXAll,
		uintptr(unsafe.Pointer(&trashIIDIFileOperation)),
		uintptr(unsafe.Pointer(&fileOp)),
	)
	if win32.HResultFailed(hr) || fileOp == 0 {
		return mapWinTrashHRESULT("CoCreateInstance(IFileOperation)", hr)
	}
	defer win32.ComRelease(fileOp)

	if hr = win32.ComCall(fileOp, iFileOpSetOperationFlags, trashOperationFlags); win32.HResultFailed(hr) {
		return mapWinTrashHRESULT("SetOperationFlags", hr)
	}

	if hr = win32.ComCall(fileOp, iFileOpDeleteItem, shellItem, sinkPtr); win32.HResultFailed(hr) {
		return mapWinTrashHRESULT("DeleteItem", hr)
	}

	performHR := win32.ComCall(fileOp, iFileOpPerformOperations)

	var anyAborted int32
	abortedHR := win32.ComCall(fileOp, iFileOpGetAnyOperationsAborted, uintptr(unsafe.Pointer(&anyAborted)))

	sink := win32.Deref[trashSink](sinkPtr)
	if atomic.LoadUint32(&sink.preDeleteAborted) != 0 {
		return errors.New("platform: move to trash aborted: item cannot be recycled")
	}
	if win32.HResultFailed(performHR) {
		return mapWinTrashHRESULT("PerformOperations", performHR)
	}
	if win32.HResultFailed(abortedHR) {
		return mapWinTrashHRESULT("GetAnyOperationsAborted", abortedHR)
	}
	if anyAborted != 0 {
		return errors.New("platform: move to trash aborted")
	}
	if atomic.LoadUint32(&sink.postDeleteCalled) == 0 {
		return errors.New("platform: move to trash did not complete")
	}
	postHR := uintptr(atomic.LoadUint32(&sink.postDeleteHR))
	if win32.HResultFailed(postHR) {
		return mapWinTrashHRESULT("PostDeleteItem", postHR)
	}
	if atomic.LoadUint32(&sink.recycledItem) == 0 {
		return errors.New("platform: move to trash: item was not moved to Recycle Bin")
	}
	return nil
}

func mapWinTrashHRESULT(op string, hr uintptr) error {
	code := uint32(hr)
	if code == trashHRFileNotFound || code == trashHRPathNotFound {
		return fmt.Errorf("platform: move to trash: %s (0x%08x): %w", op, code, os.ErrNotExist)
	}
	return fmt.Errorf("platform: move to trash: %s failed: 0x%08x", op, code)
}

// trashSink is a hand-laid COM object implementing IFileOperationProgressSink
// in non-Go fixed memory (GlobalAlloc) so Go's GC never moves it while COM
// holds a pointer. Its vtable callbacks are allocated once for the process.
type trashSink struct {
	vtbl             uintptr
	refCount         int32
	preDeleteAborted uint32
	postDeleteCalled uint32
	postDeleteHR     uint32
	recycledItem     uint32
}

var (
	trashSinkVtblOnce sync.Once
	trashSinkVtbl     uintptr
)

func initTrashSinkVtbl() {
	noop1 := syscall.NewCallback(trashSinkNoop1)
	noop2 := syscall.NewCallback(trashSinkNoop2)
	noop3 := syscall.NewCallback(trashSinkNoop3)
	noop4 := syscall.NewCallback(trashSinkNoop4)
	noop5 := syscall.NewCallback(trashSinkNoop5)
	noop6 := syscall.NewCallback(trashSinkNoop6)
	noop7 := syscall.NewCallback(trashSinkNoop7)
	noop8 := syscall.NewCallback(trashSinkNoop8)

	// IFileOperationProgressSink vtable (19 entries, exact stdcall arities):
	//  0: QueryInterface(this, riid, ppv) [3]
	//  1: AddRef(this) [1]
	//  2: Release(this) [1]
	//  3: StartOperations(this) [1]
	//  4: FinishOperations(this, hrResult) [2]
	//  5: PreRenameItem(this, dwFlags, psiItem, pszNewName) [4]
	//  6: PostRenameItem(this, dwFlags, psiItem, pszNewName, hrRename, psiNewlyCreated) [6]
	//  7: PreMoveItem(this, dwFlags, psiItem, psiDest, pszNewName) [5]
	//  8: PostMoveItem(this, dwFlags, psiItem, psiDest, pszNewName, hrMove, psiNewlyCreated) [7]
	//  9: PreCopyItem(this, dwFlags, psiItem, psiDest, pszNewName) [5]
	// 10: PostCopyItem(this, dwFlags, psiItem, psiDest, pszNewName, hrCopy, psiNewlyCreated) [7]
	// 11: PreDeleteItem(this, dwFlags, psiItem) [3]
	// 12: PostDeleteItem(this, dwFlags, psiItem, hrDelete, psiNewlyCreated) [5]
	// 13: PreNewItem(this, dwFlags, psiDest, pszNewName) [4]
	// 14: PostNewItem(this, dwFlags, psiDest, pszNewName, pszTemplate, dwAttrs, hrNew, psiNewlyCreated) [8]
	// 15: UpdateProgress(this, iWorkTotal, iWorkSoFar) [3]
	// 16: ResetTimer(this) [1]
	// 17: PauseTimer(this) [1]
	// 18: ResumeTimer(this) [1]
	methods := [19]uintptr{
		syscall.NewCallback(trashSinkQueryInterface),
		syscall.NewCallback(trashSinkAddRef),
		syscall.NewCallback(trashSinkRelease),
		noop1,
		noop2,
		noop4,
		noop6,
		noop5,
		noop7,
		noop5,
		noop7,
		syscall.NewCallback(trashSinkPreDeleteItem),
		syscall.NewCallback(trashSinkPostDeleteItem),
		noop4,
		noop8,
		noop3,
		noop1,
		noop1,
		noop1,
	}

	table, _, _ := win32.GlobalAlloc.Call(0x0040, unsafe.Sizeof(methods))
	if table == 0 {
		panic("platform: GlobalAlloc failed for IFileOperationProgressSink vtable")
	}
	copy(unsafe.Slice(win32.Deref[uintptr](table), len(methods)), methods[:])
	trashSinkVtbl = table
}

func newTrashSink() (uintptr, error) {
	trashSinkVtblOnce.Do(initTrashSinkVtbl)
	p, _, _ := win32.GlobalAlloc.Call(0x0040, unsafe.Sizeof(trashSink{}))
	if p == 0 {
		return 0, errors.New("platform: move to trash: GlobalAlloc failed")
	}
	s := win32.Deref[trashSink](p)
	s.vtbl = trashSinkVtbl
	s.refCount = 1
	return p, nil
}

func trashSinkQueryInterface(this, riid, ppv uintptr) uintptr {
	if ppv == 0 {
		return trashEPointer
	}
	if riid == 0 {
		*win32.Deref[uintptr](ppv) = 0
		return win32.ENoInterface
	}
	iid := *win32.Deref[windows.GUID](riid)
	if iid != win32.IIDUnknown && iid != trashIIDIFileOperationProgressSink {
		*win32.Deref[uintptr](ppv) = 0
		return win32.ENoInterface
	}
	*win32.Deref[uintptr](ppv) = this
	trashSinkAddRef(this)
	return win32.SOK
}

func trashSinkAddRef(this uintptr) uintptr {
	s := win32.Deref[trashSink](this)
	return uintptr(atomic.AddInt32(&s.refCount, 1))
}

func trashSinkRelease(this uintptr) uintptr {
	s := win32.Deref[trashSink](this)
	n := atomic.AddInt32(&s.refCount, -1)
	if n == 0 {
		win32.GlobalFree.Call(this)
	}
	return uintptr(n)
}

func trashSinkPreDeleteItem(this, dwFlags, _ uintptr) uintptr {
	if dwFlags&trashTSFDeleteRecycleIfPossible == 0 {
		s := win32.Deref[trashSink](this)
		atomic.StoreUint32(&s.preDeleteAborted, 1)
		return win32.EAbort
	}
	return win32.SOK
}

func trashSinkPostDeleteItem(this, _, _, hrDelete, psiNewlyCreated uintptr) uintptr {
	s := win32.Deref[trashSink](this)
	atomic.StoreUint32(&s.postDeleteHR, uint32(hrDelete))
	if psiNewlyCreated != 0 {
		atomic.StoreUint32(&s.recycledItem, 1)
	}
	atomic.StoreUint32(&s.postDeleteCalled, 1)
	return win32.SOK
}

func trashSinkNoop1(uintptr) uintptr                                              { return win32.SOK }
func trashSinkNoop2(uintptr, uintptr) uintptr                                     { return win32.SOK }
func trashSinkNoop3(uintptr, uintptr, uintptr) uintptr                            { return win32.SOK }
func trashSinkNoop4(uintptr, uintptr, uintptr, uintptr) uintptr                   { return win32.SOK }
func trashSinkNoop5(uintptr, uintptr, uintptr, uintptr, uintptr) uintptr          { return win32.SOK }
func trashSinkNoop6(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr { return win32.SOK }
func trashSinkNoop7(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr {
	return win32.SOK
}
func trashSinkNoop8(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr {
	return win32.SOK
}
