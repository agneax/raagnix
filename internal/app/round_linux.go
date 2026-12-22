//go:build linux

package app

import (
	"math"
	"sync"

	"github.com/ebitengine/purego"
)

type cairoRect struct {
	X, Y, Width, Height int32
}

var (
	linuxRoundOnce sync.Once
	linuxRoundOK   bool

	fnGtkWidgetGetWindow   func(uintptr) uintptr
	fnGtkWidgetGetWidth    func(uintptr) int32
	fnGtkWidgetGetHeight   func(uintptr) int32
	fnGdkWindowShapeRegion func(uintptr, uintptr, int32, int32)
	fnCairoRegionCreate    func() uintptr
	fnCairoRegionUnionRect func(uintptr, *cairoRect) int32
	fnCairoRegionDestroy   func(uintptr)
)

func initLinuxRound() bool {
	linuxRoundOnce.Do(func() {
		gtk, err1 := purego.Dlopen("libgtk-3.so.0", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		gdk, err2 := purego.Dlopen("libgdk-3.so.0", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		cairo, err3 := purego.Dlopen("libcairo.so.2", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err1 != nil || err2 != nil || err3 != nil {
			return
		}
		purego.RegisterLibFunc(&fnGtkWidgetGetWindow, gtk, "gtk_widget_get_window")
		purego.RegisterLibFunc(&fnGtkWidgetGetWidth, gtk, "gtk_widget_get_allocated_width")
		purego.RegisterLibFunc(&fnGtkWidgetGetHeight, gtk, "gtk_widget_get_allocated_height")
		purego.RegisterLibFunc(&fnGdkWindowShapeRegion, gdk, "gdk_window_shape_combine_region")
		purego.RegisterLibFunc(&fnCairoRegionCreate, cairo, "cairo_region_create")
		purego.RegisterLibFunc(&fnCairoRegionUnionRect, cairo, "cairo_region_union_rectangle")
		purego.RegisterLibFunc(&fnCairoRegionDestroy, cairo, "cairo_region_destroy")
		linuxRoundOK = true
	})
	return linuxRoundOK
}

type linuxShapeState struct {
	w, h    int32
	rounded bool
}

func (d *desktop) syncLinuxRoundedCorners(state *linuxShapeState) {
	if d == nil || d.win == nil || !initLinuxRound() {
		return
	}
	hwnd := d.win.NativeHandle()
	if hwnd == 0 {
		return
	}
	gdkWin := fnGtkWidgetGetWindow(hwnd)
	if gdkWin == 0 {
		return
	}
	w := fnGtkWidgetGetWidth(hwnd)
	h := fnGtkWidgetGetHeight(hwnd)
	if w <= 0 || h <= 0 {
		return
	}
	wantRounded := !d.win.IsMaximized() && !d.win.IsFullScreen()
	if state.w == w && state.h == h && state.rounded == wantRounded {
		return
	}
	state.w, state.h, state.rounded = w, h, wantRounded

	if !wantRounded {
		fnGdkWindowShapeRegion(gdkWin, 0, 0, 0)
		return
	}

	const r = 20
	if w <= 2*r || h <= 2*r {
		return
	}
	reg := fnCairoRegionCreate()
	if reg == 0 {
		return
	}
	// Middle body (full width between top and bottom corner bands)
	mid := cairoRect{X: 0, Y: r, Width: w, Height: h - 2*r}
	fnCairoRegionUnionRect(reg, &mid)

	// Scanline bands for top and bottom rounded corners
	for dy := int32(0); dy < r; dy++ {
		dist := float64(r) - float64(dy) - 0.5
		dx := int32(math.Ceil(float64(r) - math.Sqrt(math.Max(0, float64(r*r)-dist*dist))))
		rowW := w - 2*dx
		if rowW <= 0 {
			continue
		}
		top := cairoRect{X: dx, Y: dy, Width: rowW, Height: 1}
		bot := cairoRect{X: dx, Y: h - 1 - dy, Width: rowW, Height: 1}
		fnCairoRegionUnionRect(reg, &top)
		fnCairoRegionUnionRect(reg, &bot)
	}
	fnGdkWindowShapeRegion(gdkWin, reg, 0, 0)
	fnCairoRegionDestroy(reg)
}
