//go:build darwin && purego

package windowchrome

import (
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

func TestIgnoredViewLeavesTheMouseToTheViewUnderIt(t *testing.T) {
	const appKit = "/System/Library/Frameworks/AppKit.framework/AppKit"
	if _, err := purego.Dlopen(appKit, purego.RTLD_GLOBAL|purego.RTLD_LAZY); err != nil {
		t.Fatal(err)
	}
	viewClass := objc.GetClass("NSView")
	coverClass, err := objc.RegisterClass("OverdriveTestCover", viewClass, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	newView := func(class objc.Class) objc.ID {
		frame := rectangle{Size: size{Width: 100, Height: 100}}
		return objc.ID(class).Send(objc.RegisterName("alloc")).Send(objc.RegisterName("initWithFrame:"), frame)
	}
	content, page, cover := newView(viewClass), newView(viewClass), newView(coverClass)
	content.Send(objc.RegisterName("addSubview:"), page)
	content.Send(objc.RegisterName("addSubview:"), cover)
	viewUnderMouse := func() objc.ID {
		return objc.Send[objc.ID](content, objc.RegisterName("hitTest:"), point{X: 50, Y: 50})
	}

	if viewUnderMouse() != cover {
		t.Fatal("the cover should take the mouse at first")
	}
	// A page that loads again asks for it again.
	ignoreMouse(coverClass)
	ignoreMouse(coverClass)
	if viewUnderMouse() != page {
		t.Error("the mouse should reach the page under the cover")
	}
}
