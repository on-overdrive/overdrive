//go:build darwin && purego

package windowchrome

import "github.com/ebitengine/purego/objc"

// fileDropClass is the view Wails lays over the page to receive files.
const fileDropClass = "WailsWebviewDrag"

// letMouseThroughFileDrop has the file drop view answer that no point is on
// it. Otherwise WebKit sees that the page is covered and drops the moves of
// the mouse: nothing shows its hover style or its cursor. Files still drop, as
// AppKit finds their target from the types a view registered. Wails does this
// itself in its cgo variant only (wailsapp/wails#5771); once it does here too,
// adding the method changes nothing. Release builds use this one.
func letMouseThroughFileDrop() {
	if class := objc.GetClass(fileDropClass); class != 0 {
		ignoreMouse(class)
	}
}

// ignoreMouse gives a view class a hitTest: that finds nothing, unless the
// class has its own. The function leaves out the point, which is passed in
// floating point registers it does not read.
func ignoreMouse(class objc.Class) {
	class.AddMethod(
		objc.RegisterName("hitTest:"),
		objc.NewIMP(func(objc.ID, objc.SEL) objc.ID { return 0 }),
		"@@:{CGPoint=dd}",
	)
}
