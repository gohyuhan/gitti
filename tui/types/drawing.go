package types

// Drawing keeps the last result of each part of the main page, so that a part whose input did not
// change is not drawn again. Only the goroutine that draws may use it.
type Drawing struct {
	parts map[string]drawnPart
}

type drawnPart struct {
	input  DrawingInput
	output string
}

// DrawingInput is everything that decides how a part looks.
type DrawingInput struct {
	IsSelected    bool
	Width, Height int
	Contents      [5]string
}

// ------------------------------------
//
//	Return the last result for the part called name when input is still the same. Otherwise draw
//	it. draw must use nothing that can change besides input.
//
// ------------------------------------
func (d *Drawing) Part(name string, input DrawingInput, draw func() string) string {
	if part, ok := d.parts[name]; ok && part.input == input {
		return part.output
	}
	if d.parts == nil {
		d.parts = map[string]drawnPart{}
	}
	output := draw()
	d.parts[name] = drawnPart{input, output}
	return output
}
