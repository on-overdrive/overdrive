package websessions

// browser opens the windows holding the sessions.
type browser interface {
	Supported() bool
	Open(options pageOptions) (page, error)
}

// page is a browser window holding the session of one origin. Its methods
// return at once; the window acts on them in its own thread.
type page interface {
	Show()
	Hide()
	// Evaluate runs a script in the page.
	Evaluate(script string)
	// KeepCookies makes the session cookies last after the window closes.
	KeepCookies()
	Close()
}

// pageOptions describe the window to open.
type pageOptions struct {
	Title  string
	Origin string
	URL    string
	Events pageEvents
}

// pageEvents are what the window tells, from its own thread.
type pageEvents struct {
	// Navigated gives the address of each page loaded.
	Navigated func(address string)
	// Message gives what a script posted with window.chrome.webview.postMessage.
	Message func(message string)
	// Request gives the headers of each request to the origin.
	Request func(address string, headers map[string]string)
	// Closed tells that the user closed the window.
	Closed func()
}
