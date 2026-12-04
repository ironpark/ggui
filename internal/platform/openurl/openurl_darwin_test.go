//go:build darwin && !ios

package openurl

import (
	"slices"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui/internal/platform/cocoa"
)

func TestDarwinExtractAppleEventDescriptors(t *testing.T) {
	var (
		selAppleEventWithClass = objc.RegisterName("appleEventWithEventClass:eventID:targetDescriptor:returnID:transactionID:")
		selDescWithString      = objc.RegisterName("descriptorWithString:")
		selDescWithTypeBytes   = objc.RegisterName("descriptorWithDescriptorType:bytes:length:")
		selListDescriptor      = objc.RegisterName("listDescriptor")
		selInsertDescriptor    = objc.RegisterName("insertDescriptor:atIndex:")
		selSetParamDescriptor  = objc.RegisterName("setParamDescriptor:forKeyword:")
		clsAEDesc              = objc.ID(objc.GetClass("NSAppleEventDescriptor"))
	)

	cocoa.WithAutoreleasePool(func() {
		// 1. Test GURL event extraction.
		gurlEvent := clsAEDesc.Send(selAppleEventWithClass, KInternetEventClass, KAEGetURL, objc.ID(0), int16(0), int32(0))
		if gurlEvent == 0 {
			t.Fatal("failed to construct GURL NSAppleEventDescriptor")
		}
		wantURL := "myapp://oauth/callback?code=xyz&name=한글"
		gurlEvent.Send(selSetParamDescriptor, clsAEDesc.Send(selDescWithString, cocoa.String(wantURL)), KeyDirectObject)
		if got := extractURLFromEvent(gurlEvent); got != wantURL {
			t.Fatalf("extractURLFromEvent = %q, want %q", got, wantURL)
		}

		// 2. Test odoc event extraction with spaces and Unicode in file:// URLs.
		odocEvent := clsAEDesc.Send(selAppleEventWithClass, KCoreEventClass, KAEOpenDocuments, objc.ID(0), int16(0), int32(0))
		if odocEvent == 0 {
			t.Fatal("failed to construct odoc NSAppleEventDescriptor")
		}
		list := clsAEDesc.Send(selListDescriptor)
		rawURIs := []string{
			"file:///tmp/my%20document.txt",
			"file:///tmp/%ED%95%9C%EA%B8%80%20%F0%9F%8E%89.md",
		}
		for i, raw := range rawURIs {
			b := []byte(raw)
			desc := clsAEDesc.Send(selDescWithTypeBytes, TypeFileURL, unsafe.Pointer(&b[0]), uint(len(b)))
			if desc == 0 {
				t.Fatalf("failed to build furl descriptor for %q", raw)
			}
			list.Send(selInsertDescriptor, desc, i+1)
		}
		odocEvent.Send(selSetParamDescriptor, list, KeyDirectObject)

		gotFiles := extractFilesFromEvent(odocEvent)
		wantFiles := []string{"/tmp/my document.txt", "/tmp/한글 🎉.md"}
		if !slices.Equal(gotFiles, wantFiles) {
			t.Fatalf("extractFilesFromEvent = %q, want %q", gotFiles, wantFiles)
		}

		// 3. Non-file URLs in descriptor data must not be treated as file paths.
		nonFile := []byte("https://example.com/not/a/file")
		nonFileDesc := clsAEDesc.Send(selDescWithTypeBytes, TypeFileURL, unsafe.Pointer(&nonFile[0]), uint(len(nonFile)))
		if got := extractFilePathFromDescriptor(nonFileDesc); got != "" {
			t.Fatalf("extractFilePathFromDescriptor(https) = %q, want empty", got)
		}
	})
}

func TestDarwinInstallAndCleanupIdempotent(t *testing.T) {
	_ = isFinishedLaunching()
	cleanup := Install(func(string) {}, func([]string) {})
	// Calling cleanup before NSApplicationWillFinishLaunchingNotification fires
	// (and calling it twice) must be safe and clean up the observer & target.
	cleanup()
	cleanup()
}

func TestDarwinAppleEventHandlerInstallAndRemove(t *testing.T) {
	initAppleEventClass()
	var gotURL string
	var gotFiles []string
	var target objc.ID
	cocoa.WithAutoreleasePool(func() {
		target = objc.ID(aeClass).Send(cocoa.SelAlloc).Send(cocoa.SelInit)
	})
	if target == 0 {
		t.Fatal("failed to alloc GguiAppleEventHandler")
	}
	reg := &appleEventRegistration{
		target:  target,
		onURL:   func(u string) { gotURL = u },
		onFiles: func(fs []string) { gotFiles = fs },
	}
	aeMu.Lock()
	aeHandlers[target] = reg
	aeMu.Unlock()
	defer func() {
		aeMu.Lock()
		delete(aeHandlers, target)
		aeMu.Unlock()
		cocoa.WithAutoreleasePool(func() {
			if mgr := sharedAppleEventManager(); mgr != 0 {
				mgr.Send(selRemoveEventHandler, KInternetEventClass, KAEGetURL)
				mgr.Send(selRemoveEventHandler, KCoreEventClass, KAEOpenDocuments)
			}
			target.Send(cocoa.SelRelease)
		})
	}()

	// Exercise NSAppleEventManager setEventHandler:andSelector:forEventClass:andEventID:.
	reg.installHandlers()

	var (
		selAppleEventWithClass = objc.RegisterName("appleEventWithEventClass:eventID:targetDescriptor:returnID:transactionID:")
		selDescWithString      = objc.RegisterName("descriptorWithString:")
		selDescWithTypeBytes   = objc.RegisterName("descriptorWithDescriptorType:bytes:length:")
		selSetParamDescriptor  = objc.RegisterName("setParamDescriptor:forKeyword:")
		clsAEDesc              = objc.ID(objc.GetClass("NSAppleEventDescriptor"))
	)
	cocoa.WithAutoreleasePool(func() {
		gurl := clsAEDesc.Send(selAppleEventWithClass, KInternetEventClass, KAEGetURL, objc.ID(0), int16(0), int32(0))
		gurl.Send(selSetParamDescriptor, clsAEDesc.Send(selDescWithString, cocoa.String("myapp://hello")), KeyDirectObject)
		target.Send(selHandleGetURL, gurl, objc.ID(0))

		odoc := clsAEDesc.Send(selAppleEventWithClass, KCoreEventClass, KAEOpenDocuments, objc.ID(0), int16(0), int32(0))
		raw := []byte("file:///tmp/single%20file.txt")
		desc := clsAEDesc.Send(selDescWithTypeBytes, TypeFileURL, unsafe.Pointer(&raw[0]), uint(len(raw)))
		odoc.Send(selSetParamDescriptor, desc, KeyDirectObject)
		target.Send(selHandleOpenDocs, odoc, objc.ID(0))
	})

	if gotURL != "myapp://hello" {
		t.Fatalf("gotURL = %q, want %q", gotURL, "myapp://hello")
	}
	if !slices.Equal(gotFiles, []string{"/tmp/single file.txt"}) {
		t.Fatalf("gotFiles = %q, want %q", gotFiles, []string{"/tmp/single file.txt"})
	}
}
