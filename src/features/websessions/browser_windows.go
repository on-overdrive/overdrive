//go:build windows

package websessions

import (
	"fmt"
	"log/slog"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/wailsapp/go-webview2/pkg/edge"
	"golang.org/x/sys/windows"
)

var (
	user32                  = windows.NewLazySystemDLL("user32.dll")
	procRegisterClassExW    = user32.NewProc("RegisterClassExW")
	procCreateWindowExW     = user32.NewProc("CreateWindowExW")
	procDefWindowProcW      = user32.NewProc("DefWindowProcW")
	procGetMessageW         = user32.NewProc("GetMessageW")
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessageW    = user32.NewProc("DispatchMessageW")
	procPostMessageW        = user32.NewProc("PostMessageW")
	procShowWindow          = user32.NewProc("ShowWindow")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procDestroyWindow       = user32.NewProc("DestroyWindow")
	procPostQuitMessage     = user32.NewProc("PostQuitMessage")
	procLoadCursorW         = user32.NewProc("LoadCursorW")
)

const (
	messageDestroy = 0x0002
	messageSize    = 0x0005
	messageClose   = 0x0010
	// messageRun asks the thread of a window to run what was queued for it.
	messageRun = 0x8000 + 1

	showHide          = 0
	showNormal        = 1
	overlappedWindow  = 0x00CF0000
	useDefaultPlace   = 0x80000000
	arrowCursor       = 32512
	windowWidth       = 1000
	windowHeight      = 760
	windowClassName   = "OverdriveWebSession"
	comAlreadyStarted = windows.Errno(1) // S_FALSE
)

type windowClass struct {
	Size       uint32
	Style      uint32
	Procedure  uintptr
	ClassExtra int32
	Extra      int32
	Instance   windows.Handle
	Icon       windows.Handle
	Cursor     windows.Handle
	Background windows.Handle
	MenuName   *uint16
	ClassName  *uint16
	SmallIcon  windows.Handle
}

type windowMessage struct {
	Window    uintptr
	Message   uint32
	Parameter uintptr
	Extra     uintptr
	Time      uint32
	PointX    int32
	PointY    int32
	Private   uint32
}

var (
	registration      sync.Once
	registrationError error
	// windowPages finds the page of a window in the window procedure.
	windowPages sync.Map
)

// windowsBrowser holds sessions in WebView2 windows, each on its own thread
// with its own message loop, beside the windows of the application.
type windowsBrowser struct {
	dataDirectory string
}

func newPlatformBrowser(dataDirectory string) browser {
	return windowsBrowser{dataDirectory: dataDirectory}
}

func (windowsBrowser) Supported() bool { return true }

func (browser windowsBrowser) Open(options pageOptions) (page, error) {
	opened := &windowsPage{events: options.Events}
	started := make(chan error, 1)
	go opened.run(browser.dataDirectory, options, started)
	if err := <-started; err != nil {
		return nil, err
	}
	return opened, nil
}

// windowsPage is a window and the WebView2 it holds. Only its thread touches
// them: the other goroutines queue functions for it.
type windowsPage struct {
	window   uintptr
	chromium *edge.Chromium
	events   pageEvents
	ready    atomic.Bool
	ended    atomic.Bool
	mutex    sync.Mutex
	queue    []func()
	// cookies is created on the thread of the window, at the first use.
	cookies *cookiesHandler
}

func (opened *windowsPage) KeepCookies() {
	opened.post(opened.keepCookies)
}

func (opened *windowsPage) Show() {
	opened.post(func() {
		procShowWindow.Call(opened.window, showNormal)
		// Created in a hidden window, the WebView2 paints only once told it shows.
		_ = opened.chromium.Show()
		opened.chromium.Resize()
		_ = opened.chromium.NotifyParentWindowPositionChanged()
		procSetForegroundWindow.Call(opened.window)
		opened.chromium.Focus()
	})
}

func (opened *windowsPage) Hide() {
	opened.post(func() {
		_ = opened.chromium.Hide()
		procShowWindow.Call(opened.window, showHide)
	})
}

func (opened *windowsPage) Evaluate(script string) {
	opened.post(func() { opened.chromium.Eval(script) })
}

func (opened *windowsPage) Close() {
	opened.post(func() {
		opened.chromium.ShuttingDown()
		procDestroyWindow.Call(opened.window)
	})
}

// post queues a function for the thread of the window and wakes it up.
func (opened *windowsPage) post(function func()) {
	if opened.ended.Load() {
		return
	}
	opened.mutex.Lock()
	opened.queue = append(opened.queue, function)
	opened.mutex.Unlock()
	procPostMessageW.Call(opened.window, messageRun, 0, 0)
}

// drain runs what was queued, once the WebView2 is ready.
func (opened *windowsPage) drain() {
	if !opened.ready.Load() {
		return
	}
	opened.mutex.Lock()
	queued := opened.queue
	opened.queue = nil
	opened.mutex.Unlock()
	for _, function := range queued {
		function()
	}
}

func (opened *windowsPage) run(dataDirectory string, options pageOptions, started chan<- error) {
	// WebView2 answers only on the thread that created it.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer opened.ended.Store(true)
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil && err != comAlreadyStarted {
		started <- fmt.Errorf("starting COM: %w", err)
		return
	}
	defer windows.CoUninitialize()

	window, err := createWindow(options.Title)
	if err != nil {
		started <- err
		return
	}
	opened.window = window
	windowPages.Store(window, opened)
	defer windowPages.Delete(window)

	chromium := edge.NewChromium()
	chromium.DataPath = dataDirectory
	chromium.SetErrorCallback(func(err error) { slog.Warn("web session window", "error", err) })
	chromium.MessageCallback = func(message string, _ *edge.ICoreWebView2, _ *edge.ICoreWebView2WebMessageReceivedEventArgs) {
		opened.events.Message(message)
	}
	chromium.NavigationCompletedCallback = func(sender *edge.ICoreWebView2, _ *edge.ICoreWebView2NavigationCompletedEventArgs) {
		if address, err := sender.GetSource(); err == nil {
			opened.events.Navigated(address)
		}
	}
	chromium.WebResourceRequestedCallback = func(request *edge.ICoreWebView2WebResourceRequest, _ *edge.ICoreWebView2WebResourceRequestedEventArgs) {
		address, err := request.GetUri()
		if err != nil {
			return
		}
		opened.events.Request(address, requestHeaders(request))
	}
	opened.chromium = chromium
	// Embed pumps the messages of this thread until the WebView2 is ready.
	chromium.Embed(window)
	chromium.Resize()
	chromium.AddWebResourceRequestedFilter(options.Origin+"/*", edge.COREWEBVIEW2_WEB_RESOURCE_CONTEXT_ALL)
	chromium.Navigate(options.URL)
	opened.ready.Store(true)
	started <- nil
	opened.drain()

	defer func() {
		if opened.cookies != nil {
			opened.cookies.manager.Release()
		}
		// Its last reference gone, the WebView2 closes its browser process.
		if controller := chromium.GetController(); controller != nil {
			controller.Release()
		}
	}()
	var message windowMessage
	for {
		result, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0)
		if int32(result) <= 0 {
			return
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&message)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&message)))
	}
}

func requestHeaders(request *edge.ICoreWebView2WebResourceRequest) map[string]string {
	headers := map[string]string{}
	collection, err := request.GetHeaders()
	if err != nil {
		return headers
	}
	defer collection.Release()
	iterator, err := collection.GetIterator()
	if err != nil {
		return headers
	}
	defer iterator.Release()
	for {
		has, err := iterator.HasCurrentHeader()
		if err != nil || !has {
			return headers
		}
		if name, value, err := iterator.GetCurrentHeader(); err == nil {
			headers[name] = value
		}
		if more, err := iterator.MoveNext(); err != nil || !more {
			return headers
		}
	}
}

func createWindow(title string) (uintptr, error) {
	instance, err := moduleHandle()
	if err != nil {
		return 0, err
	}
	registration.Do(func() { registrationError = registerClass(instance) })
	if registrationError != nil {
		return 0, registrationError
	}
	className, _ := windows.UTF16PtrFromString(windowClassName)
	windowTitle, _ := windows.UTF16PtrFromString(title)
	window, _, err := procCreateWindowExW.Call(
		0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(windowTitle)), overlappedWindow,
		useDefaultPlace, useDefaultPlace, windowWidth, windowHeight, 0, 0, uintptr(instance), 0,
	)
	if window == 0 {
		return 0, fmt.Errorf("creating the sign-in window: %w", err)
	}
	return window, nil
}

func moduleHandle() (windows.Handle, error) {
	var instance windows.Handle
	if err := windows.GetModuleHandleEx(0, nil, &instance); err != nil {
		return 0, fmt.Errorf("reading the module handle: %w", err)
	}
	return instance, nil
}

func registerClass(instance windows.Handle) error {
	className, _ := windows.UTF16PtrFromString(windowClassName)
	cursor, _, _ := procLoadCursorW.Call(0, arrowCursor)
	class := windowClass{
		Procedure: windows.NewCallback(windowProcedure),
		Instance:  instance,
		Cursor:    windows.Handle(cursor),
		ClassName: className,
	}
	class.Size = uint32(unsafe.Sizeof(class))
	if atom, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&class))); atom == 0 {
		return fmt.Errorf("registering the sign-in window: %w", err)
	}
	return nil
}

func windowProcedure(window uintptr, message uint32, parameter uintptr, extra uintptr) uintptr {
	found, _ := windowPages.Load(window)
	opened, _ := found.(*windowsPage)
	switch message {
	case messageRun:
		if opened != nil {
			opened.drain()
		}
		return 0
	case messageSize:
		if opened != nil && opened.ready.Load() {
			opened.chromium.Resize()
		}
	case messageClose:
		// The user closed the window: the session goes with it.
		if opened != nil {
			opened.events.Closed()
			opened.chromium.ShuttingDown()
		}
		procDestroyWindow.Call(window)
		return 0
	case messageDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	result, _, _ := procDefWindowProcW.Call(window, uintptr(message), parameter, extra)
	return result
}
