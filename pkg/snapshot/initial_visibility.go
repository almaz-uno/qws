package snapshot

import (
	"image"

	"github.com/jezek/xgb/xproto"
)

// VisibilityNotify reports transitions, not the state at subscription. For a
// first direct read, conservatively treat overlapping bounding boxes as opaque.
func (s *Snapshotter) initiallyClear(id xproto.Window) bool {
	g, err := xproto.GetGeometry(s.conn, xproto.Drawable(id)).Reply()
	if err != nil {
		return false
	}
	rect := image.Rect(0, 0, int(g.Width), int(g.Height))
	for cur := id; cur != s.root; {
		tree, err := xproto.QueryTree(s.conn, cur).Reply()
		if err != nil || tree.Parent == 0 {
			return false
		}
		parent := tree.Parent
		xy, err := xproto.TranslateCoordinates(s.conn, cur, parent, 0, 0).Reply()
		if err != nil {
			return false
		}
		rect = rect.Add(image.Pt(int(xy.DstX), int(xy.DstY)))
		pg, err := xproto.GetGeometry(s.conn, xproto.Drawable(parent)).Reply()
		if err != nil || !rect.In(image.Rect(0, 0, int(pg.Width), int(pg.Height))) {
			return false
		}
		stack, err := xproto.QueryTree(s.conn, parent).Reply()
		if err != nil {
			return false
		}
		found := false
		for _, other := range stack.Children {
			if other == cur {
				found = true
				continue
			}
			if !found {
				continue
			}
			attr, err := xproto.GetWindowAttributes(s.conn, other).Reply()
			if err != nil {
				return false
			}
			if attr.Class == xproto.WindowClassInputOnly || attr.MapState != xproto.MapStateViewable {
				continue
			}
			b, err := xproto.GetGeometry(s.conn, xproto.Drawable(other)).Reply()
			if err != nil {
				return false
			}
			x, y := int(b.X), int(b.Y)
			border := int(b.BorderWidth)
			if rect.Overlaps(image.Rect(x, y, x+int(b.Width)+2*border, y+int(b.Height)+2*border)) {
				return false
			}
		}
		if !found {
			return false
		}
		cur = parent
	}
	return true
}
