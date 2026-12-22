//go:build !linux

package app

type linuxShapeState struct {
	w, h    int32
	rounded bool
}

func (d *desktop) syncLinuxRoundedCorners(state *linuxShapeState) {}
