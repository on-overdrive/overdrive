//go:build windows

package websessions

import (
	"log/slog"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/edge"
)

// keptCookieLifetime is how long a session cookie outlives the window: the
// cookies of an application and of its sign-on page often end with the
// browser, which would sign the user out at each start of the application.
// The servers still end the sessions they no longer accept.
const keptCookieLifetime = 12 * time.Hour

// getCookiesSlot is the place of GetCookies in the table of
// ICoreWebView2CookieManager, after the three methods of IUnknown,
// CreateCookie and CopyCookie. The wrapper of go-webview2 passes a result
// where the API takes a completion handler, so it is called here directly.
const getCookiesSlot = 5

type comObject struct {
	table *[getCookiesSlot + 1]uintptr
}

// cookiesHandler is an ICoreWebView2GetCookiesCompletedHandler.
type cookiesHandler struct {
	table   *cookiesHandlerTable
	manager *edge.ICoreWebView2CookieManager
}

type cookiesHandlerTable struct {
	queryInterface uintptr
	addReference   uintptr
	release        uintptr
	invoke         uintptr
}

var handlerTable = &cookiesHandlerTable{
	queryInterface: syscall.NewCallback(func(handler *cookiesHandler, _ uintptr, result **cookiesHandler) uintptr {
		*result = handler
		return 0
	}),
	// The page keeps the handler for as long as it lives.
	addReference: syscall.NewCallback(func(*cookiesHandler) uintptr { return 1 }),
	release:      syscall.NewCallback(func(*cookiesHandler) uintptr { return 1 }),
	invoke: syscall.NewCallback(func(handler *cookiesHandler, result uintptr, cookies *edge.ICoreWebView2CookieList) uintptr {
		if result == 0 && cookies != nil {
			handler.keep(cookies)
		}
		return 0
	}),
}

// keep gives the session cookies of the list an expiry, which WebView2
// saves with the profile.
func (handler *cookiesHandler) keep(cookies *edge.ICoreWebView2CookieList) {
	count, err := cookies.GetCount()
	if err != nil {
		return
	}
	expires := float64(time.Now().Add(keptCookieLifetime).Unix())
	for index := uint32(0); index < count; index++ {
		cookie, err := cookies.GetItem(index)
		if err != nil || cookie == nil {
			continue
		}
		// A session cookie has no expiry, which WebView2 gives as -1.
		if current, err := cookie.GetExpires(); err == nil && current <= 0 {
			if err := cookie.PutExpires(expires); err == nil {
				if err := handler.manager.AddOrUpdateCookie(cookie); err != nil {
					slog.Warn("keeping a cookie of a web session", "error", err)
				}
			}
		}
		cookie.Release()
	}
}

// keepCookies asks WebView2 for every cookie of the profile, on the thread
// of the window, and keeps the session ones.
func (opened *windowsPage) keepCookies() {
	if opened.cookies == nil {
		manager, err := opened.chromium.GetCookieManager()
		if err != nil {
			slog.Warn("reading the cookies of a web session", "error", err)
			return
		}
		opened.cookies = &cookiesHandler{table: handlerTable, manager: manager}
	}
	manager := (*comObject)(unsafe.Pointer(opened.cookies.manager))
	result, _, _ := syscall.SyscallN(manager.table[getCookiesSlot],
		uintptr(unsafe.Pointer(opened.cookies.manager)), 0, uintptr(unsafe.Pointer(opened.cookies)))
	if result != 0 {
		slog.Warn("reading the cookies of a web session", "error", syscall.Errno(result))
	}
}
