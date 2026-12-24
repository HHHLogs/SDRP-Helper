package main

// Win64 INPUT has an 8-byte header and a 32-byte union. These fields
// map to MOUSEINPUT; for keyboard events DX holds wVk and Data holds dwFlags.
type winInput struct {
	Kind, Pad                   uint32
	DX, DY                      int32
	Data, Flags, Time, Reserved uint32
	Extra                       uint64
}

const (
	move        = 0x0001
	leftDown    = 0x0002
	leftUp      = 0x0004
	virtualDesk = 0x4000
	absolute    = 0x8000
)

// Use the centre of a physical pixel on the full virtual desktop, including
// monitors located to the left or above the primary display.
func absolutePixel(p, origin, size int32) (int32, bool) {
	if size <= 0 || size > 65536 || p < origin || p >= origin+size {
		return 0, false
	}
	return int32((int64(p-origin)*65536 + 32768) / int64(size)), true
}
func mouseSequence(x, y int32) [3]winInput {
	m := winInput{DX: x, DY: y, Flags: move | absolute | virtualDesk}
	down := m
	down.Flags |= leftDown
	return [3]winInput{m, down, {Flags: leftUp}}
}
