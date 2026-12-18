//go:build !windows

package websessions

import "github.com/overdrive-app/overdrive/src/shared/failures"

// unsupportedBrowser stands where no window holds sessions yet.
type unsupportedBrowser struct{}

func newPlatformBrowser(string) browser { return unsupportedBrowser{} }

func (unsupportedBrowser) Supported() bool { return false }

func (unsupportedBrowser) Open(pageOptions) (page, error) {
	return nil, failures.New(failures.KindInvalidInput, "signing in to a web application is not available on this system yet")
}
