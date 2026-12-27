package types

// Drawing keeps the last result of each part of the main page, so that a part whose input did not
// change is not drawn again. Only the goroutine that draws may use it.
type Drawing struct {
	parts map[string]drawnPart
}

type drawnPart struct {
	drawingInput DrawingInput
	text         string
}

// DrawingInput is everything that decides how a part looks.
type DrawingInput struct {
	IsSelected    bool
	Width, Height int
	Contents      [5]string
}

// ------------------------------------
//
//	Return the last result for the part called name when drawingInput is still the same. Otherwise
//	draw it. draw must use nothing that can change besides drawingInput.
//
// ------------------------------------
func (drawing *Drawing) Part(name string, drawingInput DrawingInput, draw func() string) string {
	if part, ok := drawing.parts[name]; ok && part.drawingInput == drawingInput {
		return part.text
	}
	if drawing.parts == nil {
		drawing.parts = map[string]drawnPart{}
	}
	drawnText := draw()
	drawing.parts[name] = drawnPart{drawingInput, drawnText}
	return drawnText
}
