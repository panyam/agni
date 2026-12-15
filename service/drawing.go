package service

import (
	"context"
	"fmt"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/query"
	"github.com/panyam/agni/readers/formats"
)

// sheetDrawing is a check.Drawing over a sheet index, so component.sheet, net.sheet and pin.sheet
// answer what LocateSubjects and a finding's badges answer (agni issue 2591). It reads the
// schematic's sheets alone. The board is no sheet of these relations, and board.* relations place a
// part on the board.
type sheetDrawing struct{ ix sheetIndex }

func (d sheetDrawing) SheetsOf(e check.Entity) []string {
	return d.ix.schematicSheetsFor(subjectProto(e))
}

// noDrawing draws nothing, for a design with no drawn schematic.
type noDrawing struct{}

func (noDrawing) SheetsOf(check.Entity) []string { return nil }

// attachDrawing gives the read's model the drawing tier, from the sheet index the read's cells locate
// with, and builds the read a base of its own over it. The kept model and its base stay without a
// drawing, since the drawing is this request's. A design with no drawn schematic, such as a netlist
// or a board alone, gets an empty drawing and reads nothing. A schematic that fails to read fails the
// query, since its empty answer would read as a part drawn nowhere.
func (d *designRead) attachDrawing(ctx context.Context) error {
	var drawing check.Drawing = noDrawing{}
	if !d.snap.BoardOnly() && formats.HasFaithful(d.snap.Geometry.Path) {
		ix, _, _ := d.geometry(ctx, d.loader)
		if ix.unreadable {
			return fmt.Errorf("%w: the schematic of %s could not be read for its sheets", ErrUnavailable, d.source)
		}
		drawing = sheetDrawing{ix: ix}
	}
	d.model = check.WithDrawing(d.model, drawing)
	d.base = query.NewBaseFrom(d.reg, d.model)
	return nil
}
