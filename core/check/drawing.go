package check

import "sync"

// Drawing answers which sheets of a design's drawing draw an entity (agni issue 2591). A sheet is
// named by the id a viewer opens it with, such as "/Power", or "board" on a board-only design. A
// host fills it from the same index that badges a finding's sheets, so a query and a finding place
// an entity on the same sheets.
//
// SheetsOf answers in sheet order, and nil for an entity the drawing does not draw. A component
// answers every sheet that draws one of its units, a net every sheet that draws one of its wires
// or labels, and a pin the sheets that draw its own unit.
type Drawing interface {
	SheetsOf(e Entity) []string
}

// drawingModel is a Model with a drawing attached. It keeps a memo of its own, since a value
// derived from a model with a drawing must not answer for the model without one.
type drawingModel struct {
	Model
	drawing Drawing
	memo    sync.Map
}

// WithDrawing returns m with d attached, so the drawing relations answer from d. A nil d returns m.
// The model m keeps no drawing, so a host can attach one for one request to a model it shares.
func WithDrawing(m Model, d Drawing) Model {
	if d == nil {
		return m
	}
	return &drawingModel{Model: m, drawing: d}
}

// Drawing returns the attached drawing.
func (m *drawingModel) Drawing() Drawing { return m.drawing }

// Memo implements Memoizer over the model's own memo.
func (m *drawingModel) Memo(key any, build func() any) any {
	e, _ := m.memo.LoadOrStore(key, &memoEntry{})
	entry := e.(*memoEntry)
	entry.once.Do(func() { entry.v = build() })
	return entry.v
}

// DrawingOf returns the drawing attached to m, and nil when none is. A model gets one only through
// WithDrawing, so a model built by NewModel alone has none, and the drawing relations answer no rows.
func DrawingOf(m Model) Drawing {
	if d, ok := m.(interface{ Drawing() Drawing }); ok {
		return d.Drawing()
	}
	return nil
}

// NoDrawingReason is the reason Available gives when a rule reads the drawing tier and the run
// attached no drawing.
const NoDrawingReason = "the run attaches no schematic drawing to read sheets from"
