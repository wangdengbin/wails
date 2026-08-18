//go:build windows && 386

package w32

import (
	"github.com/wailsapp/wails/v3/internal/webview2/pkg/combridge"
)

func init() {
	combridge.RegisterVTable[combridge.IUnknown, iDropTarget](
		"{00000122-0000-0000-C000-000000000046}",
		_iDropTargetDragEnter,
		_iDropTargetDragOver,
		_iDropTargetDragLeave,
		_iDropTargetDrop,
	)
}

func _iDropTargetDragEnter(
	this uintptr,
	dataObject *IDataObject,
	grfKeyState DWORD,
	ptX, ptY int32,
	pdfEffect *DWORD,
) uintptr {
	return combridge.Resolve[iDropTarget](this).DragEnter(dataObject, grfKeyState, POINT{X: ptX, Y: ptY}, pdfEffect)
}

func _iDropTargetDragOver(this uintptr, grfKeyState DWORD, ptX, ptY int32, pdfEffect *DWORD) uintptr {
	return combridge.Resolve[iDropTarget](this).DragOver(grfKeyState, POINT{X: ptX, Y: ptY}, pdfEffect)
}

func _iDropTargetDrop(this uintptr, dataObject *IDataObject, grfKeyState DWORD, ptX, ptY int32, pdfEffect *DWORD) uintptr {
	return combridge.Resolve[iDropTarget](this).Drop(dataObject, grfKeyState, POINT{X: ptX, Y: ptY}, pdfEffect)
}
