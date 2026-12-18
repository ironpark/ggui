//go:build darwin && !ios

package webview

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/ironpark/ggui/internal/platform/cocoa"
)

// storeLease is the use views make of one identified (StoreID) data store.
// WebKit hands every caller of dataStoreForIdentifier: the same store, and a
// proxy is a property of the store, so the views open on a StoreID share one
// proxy setting: the first sets it, others must agree, and the last to close
// clears it. Leases live on the main thread only.
type storeLease struct {
	id       [16]byte
	store    objc.ID // retained
	proxyKey string
	refs     int
}

// storeLeases holds the live leases by store UUID. Main thread only.
var storeLeases = map[[16]byte]*storeLease{}

// viewStore is the data store a view uses: store is retained by the view,
// and lease is set for an identified store.
type viewStore struct {
	store objc.ID
	lease *storeLease
}

// acquireStoreOnMain gets the data store plan names, with its proxy set.
func acquireStoreOnMain(r *darwinRuntime, plan storePlan) (viewStore, error) {
	switch plan.kind {
	case storeEphemeral:
		store := r.clsWKWebsiteDataStore.Send(selNonPersistentDataStore)
		if store == 0 {
			return viewStore{}, errors.New("webview: failed to create a non-persistent WKWebsiteDataStore")
		}
		if plan.proxy != nil {
			if err := setStoreProxyOnMain(r, store, plan.proxy); err != nil {
				return viewStore{}, err
			}
		}
		return viewStore{store: store.Send(cocoa.SelRetain)}, nil

	case storeIdentified:
		if l := storeLeases[plan.id]; l != nil {
			if l.proxyKey != plan.proxyKey {
				return viewStore{}, errors.New("webview: the StoreID is already open in another view with a different proxy; a data store has one proxy setting")
			}
			l.refs++
			return viewStore{store: l.store.Send(cocoa.SelRetain), lease: l}, nil
		}
		if !objc.Send[bool](r.clsWKWebsiteDataStore, selRespondsToSelector, selDataStoreForIdentifier) {
			return viewStore{}, errors.New("webview: a persistent StoreID requires WKWebsiteDataStore dataStoreForIdentifier: (macOS 14 or newer)")
		}
		id := plan.id
		nsUUID := r.clsNSUUID.Send(cocoa.SelAlloc).Send(selInitWithUUIDBytes, unsafe.Pointer(&id[0]))
		store := r.clsWKWebsiteDataStore.Send(selDataStoreForIdentifier, nsUUID)
		runtime.KeepAlive(&id)
		nsUUID.Send(cocoa.SelRelease)
		if store == 0 {
			return viewStore{}, errors.New("webview: WKWebsiteDataStore dataStoreForIdentifier: returned nil")
		}
		// Always set the proxy, to none when there is none: a store keeps
		// what it was given while any view held it.
		if r.supportsPerViewProxy {
			if err := setStoreProxyOnMain(r, store, plan.proxy); err != nil {
				return viewStore{}, err
			}
		} else if plan.proxy != nil {
			return viewStore{}, errors.New("webview: a per-view proxy requires macOS 14 or newer")
		}
		l := &storeLease{id: plan.id, store: store.Send(cocoa.SelRetain), proxyKey: plan.proxyKey, refs: 1}
		storeLeases[plan.id] = l
		return viewStore{store: l.store.Send(cocoa.SelRetain), lease: l}, nil

	default:
		if plan.proxy != nil {
			// resolveStorePlan refuses this; never touch the shared store.
			return viewStore{}, errors.New("webview: refusing to set a proxy on the shared default data store")
		}
		store := r.clsWKWebsiteDataStore.Send(selDefaultDataStore)
		if store == 0 {
			return viewStore{}, errors.New("webview: failed to obtain WKWebsiteDataStore.defaultDataStore")
		}
		return viewStore{store: store.Send(cocoa.SelRetain)}, nil
	}
}

// retain adds a view (a popup) to s's users.
func (s viewStore) retainOnMain() viewStore {
	if s.store != 0 {
		s.store.Send(cocoa.SelRetain)
	}
	if s.lease != nil {
		s.lease.refs++
	}
	return s
}

// releaseOnMain drops a view from s's users; the last user of an identified
// store clears its proxy.
func (s viewStore) releaseOnMain(r *darwinRuntime) {
	if l := s.lease; l != nil {
		l.refs--
		if l.refs <= 0 {
			if storeLeases[l.id] == l {
				delete(storeLeases, l.id)
			}
			if r.supportsPerViewProxy {
				l.store.Send(selSetProxyConfigurations, cocoa.Array(nil))
			}
			l.store.Send(cocoa.SelRelease)
			l.store = 0
		}
	}
	if s.store != 0 {
		s.store.Send(cocoa.SelRelease)
	}
}

// setStoreProxyOnMain sets store's proxyConfigurations to spec, or to none.
func setStoreProxyOnMain(r *darwinRuntime, store objc.ID, spec *proxySpec) error {
	if spec == nil {
		store.Send(selSetProxyConfigurations, cocoa.Array(nil))
		return nil
	}
	if r.nwEndpointCreateHost == nil || r.nwProxyConfigCreateHTTP == nil {
		return errors.New("webview: Network.framework proxy configuration is unavailable")
	}
	hBytes := cstr(spec.host)
	pBytes := cstr(proxyPortString(spec.port))
	ep := r.nwEndpointCreateHost(&hBytes[0], &pBytes[0])
	runtime.KeepAlive(hBytes)
	runtime.KeepAlive(pBytes)
	if ep == 0 {
		return fmt.Errorf("webview: nw_endpoint_create_host(%q) failed", spec.host)
	}
	defer r.nwRelease(ep)

	var tlsOpts uintptr
	if spec.tls {
		if r.nwTLSCreateOptions == nil {
			return errors.New("webview: an https:// proxy needs nw_tls_create_options")
		}
		tlsOpts = r.nwTLSCreateOptions()
		if tlsOpts == 0 {
			return errors.New("webview: nw_tls_create_options failed")
		}
		defer r.nwRelease(tlsOpts)
	}
	pc := r.nwProxyConfigCreateHTTP(ep, tlsOpts)
	if pc == 0 {
		return errors.New("webview: nw_proxy_config_create_http_connect failed")
	}
	defer r.nwRelease(pc)

	if spec.user != "" || spec.pass != "" {
		uBytes := cstr(spec.user)
		pwBytes := cstr(spec.pass)
		r.nwProxyConfigSetUserPass(pc, &uBytes[0], &pwBytes[0])
		runtime.KeepAlive(uBytes)
		runtime.KeepAlive(pwBytes)
	}
	r.nwProxyConfigSetFailover(pc, false)
	r.nwProxyConfigClearExcluded(pc)

	store.Send(selSetProxyConfigurations, cocoa.Array([]objc.ID{objc.ID(pc)}))
	return nil
}
