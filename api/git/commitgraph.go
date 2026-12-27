package git

// GraphColorCount is the number of colours that the lines of the commit graph share.
const GraphColorCount = 12

const (
	graphCommit      = '●'
	graphMergeCommit = '◎'
	graphRootCommit  = '◆' // a commit without parents

	noColor = -1 // the colour of an empty cell
)

// Cell is one character of the commit graph.
type Cell struct {
	Char    rune
	ColorID int
}

// IsCommit tells whether the cell is the symbol of a commit, and not a piece of a line.
func (cell Cell) IsCommit() bool {
	return cell.Char == graphCommit || cell.Char == graphMergeCommit || cell.Char == graphRootCommit
}

// graphLane is one column of the graph. An open lane holds a line that runs down to the commit it
// waits for.
type graphLane struct {
	isOpen   bool
	waitsFor string // commit hash
	colorID  int
}

// graphColumn is what one column of a row shows, besides the commit itself.
type graphColumn struct {
	isEnding    bool // the line from above ends in the commit of this row
	isStarting  bool // a line to another parent of the commit starts here
	isMovedLeft bool // the line goes on one column to the left
}

// GraphRenderer draws the commit graph from top to bottom, one row for each commit. Two cells make
// one column, and each open line has a column of its own:
//
//   - A line keeps its colour, and moves at most one column to the left in each row, so that ↙
//     always points at the place where the line goes on.
//   - The first parent goes on below the commit. Each further parent gets a new line on the right.
//   - A new line takes a free column. A merge commit only takes the column of a line that ends in
//     it when that is the rightmost one, and shows both with ┤.
type GraphRenderer struct {
	lanes   []graphLane // the lines that come from the row above
	next    []graphLane // the lines that go on to the row below
	columns []graphColumn
}

// ------------------------------------
//
//	Create a new GraphRenderer for rendering commit lane visualization
//
// ------------------------------------
func NewGraphRenderer() *GraphRenderer {
	return &GraphRenderer{}
}

// ------------------------------------
//
//	Draw the row of the next commit. Returns its cells and the colour of its line.
//
// ------------------------------------
func (g *GraphRenderer) RenderCommit(cL CommitLog) ([]Cell, int) {
	commit := g.laneOf(cL.Hash)
	colorID := g.lanes[commit].colorID

	rightmostEnd := g.endLines(commit, cL)
	rightmost := max(commit, rightmostEnd, g.startLines(commit, rightmostEnd, cL.Parents))
	commitGoesTo := g.closeGaps(commit)

	cells := g.draw(commit, commitGoesTo, rightmost, len(cL.Parents))

	for len(g.next) > 0 && !g.next[len(g.next)-1].isOpen {
		g.next = g.next[:len(g.next)-1]
	}
	g.lanes, g.next = g.next, g.lanes
	return cells, colorID
}

// ------------------------------------
//
//	Return the column of the commit: the first line that waits for it, or a new column on the
//	right when no line does
//
// ------------------------------------
func (g *GraphRenderer) laneOf(hash string) int {
	for column, lane := range g.lanes {
		if lane.isOpen && lane.waitsFor == hash {
			return column
		}
	}
	g.next = g.next[:0]
	g.lanes = append(g.lanes, graphLane{true, hash, g.leastUsedColor()})
	return len(g.lanes) - 1
}

// ------------------------------------
//
//	Fill the next row: the line of the commit goes on to its first parent, the other lines that
//	wait for the commit end, and the rest stays. Returns the rightmost column with an end, or -1.
//
// ------------------------------------
func (g *GraphRenderer) endLines(commit int, cL CommitLog) int {
	g.next = append(g.next[:0], g.lanes...)
	g.columns = append(g.columns[:0], make([]graphColumn, len(g.lanes))...)

	if len(cL.Parents) > 0 {
		g.next[commit].waitsFor = cL.Parents[0]
	} else {
		g.next[commit] = graphLane{}
	}

	rightmost := -1
	for column := commit + 1; column < len(g.lanes); column++ {
		if g.lanes[column].isOpen && g.lanes[column].waitsFor == cL.Hash {
			g.next[column] = graphLane{}
			g.columns[column].isEnding = true
			rightmost = column
		}
	}
	return rightmost
}

// ------------------------------------
//
//	Start a line for each parent after the first. Returns the rightmost column with a start, or -1.
//
// ------------------------------------
func (g *GraphRenderer) startLines(commit int, rightmostEnd int, parents []string) int {
	if len(parents) < 2 {
		return -1
	}
	// with a single new line there is a choice, and a column that is free in both rows is clearer
	isSingle := len(parents) == 2
	column := commit + 1
	for _, parent := range parents[1:] {
		for column < len(g.next) && (g.next[column].isOpen || isSingle && g.lanes[column].isOpen) {
			column++
		}
		if isSingle && rightmostEnd >= 0 && column >= len(g.lanes) {
			column = rightmostEnd
		}
		lane := graphLane{true, parent, g.leastUsedColor()}
		if column == len(g.next) {
			g.next = append(g.next, lane)
			g.columns = append(g.columns, graphColumn{})
		}
		g.next[column] = lane
		g.columns[column].isStarting = true
	}
	return column
}

// ------------------------------------
//
//	Move the lines next to a free column one to the left. The line of the commit can go further,
//	because the row shows its way. Returns the column where it goes on.
//
// ------------------------------------
func (g *GraphRenderer) closeGaps(commit int) int {
	commitGoesTo := commit
	for column := 1; column < len(g.lanes); column++ {
		if !g.next[column].isOpen || g.columns[column].isStarting {
			continue
		}
		target := column - 1
		if column == commit {
			for target >= 0 && !g.next[target].isOpen && !g.lanes[target].isOpen {
				target--
			}
			target++
			commitGoesTo = target
			if target == column {
				continue
			}
		} else if g.next[target].isOpen || target == commit && commitGoesTo != commit {
			continue
		} else {
			g.columns[column].isMovedLeft = true
		}
		g.next[target], g.next[column] = g.next[column], graphLane{}
	}
	return commitGoesTo
}

// ------------------------------------
//
//	Draw the row. A horizontal line joins the commit with the lines that end or start in it, up to
//	the rightmost one.
//
// ------------------------------------
func (g *GraphRenderer) draw(commit int, commitGoesTo int, rightmost int, parentCount int) []Cell {
	cells := make([]Cell, 2*max(len(g.lanes), rightmost+1)+1)
	for i := range cells {
		cells[i] = Cell{Char: ' ', ColorID: noColor}
	}

	commitColorID := g.lanes[commit].colorID
	symbol := graphCommit
	if parentCount > 1 {
		symbol = graphMergeCommit
	} else if parentCount == 0 {
		symbol = graphRootCommit
	}
	cells[2*commit] = Cell{symbol, commitColorID}
	if commitGoesTo < commit {
		cells[2*commitGoesTo] = Cell{'┌', commitColorID}
		for i := 2*commitGoesTo + 1; i < 2*commit; i++ {
			cells[i] = Cell{'─', commitColorID}
		}
	}

	// from right to left: a horizontal line has the colour of the line that it leads to
	horizontalColorID := noColor
	for column := len(cells)/2 - 1; column >= 0; column-- {
		if column == commit {
			continue
		}
		cell := &cells[2*column]
		show := g.columns[column]
		switch {
		case show.isEnding || show.isStarting:
			*cell = Cell{cornerOf(show, column < rightmost), noColor}
			if show.isStarting {
				cell.ColorID = g.next[column].colorID
			} else {
				cell.ColorID = g.lanes[column].colorID
			}
			horizontalColorID = cell.ColorID
			if show.isEnding {
				horizontalColorID = g.lanes[column].colorID
			}
		case show.isMovedLeft:
			*cell = Cell{'↙', g.lanes[column].colorID}
		case column < len(g.lanes) && g.lanes[column].isOpen:
			*cell = Cell{'│', g.lanes[column].colorID}
		case column > commit && column < rightmost:
			*cell = Cell{'─', horizontalColorID}
		}
		if column > commit && column <= rightmost {
			cells[2*column-1] = Cell{'─', horizontalColorID}
		}
	}
	return cells
}

// ------------------------------------
//
//	Return the character that joins a line with the commit on its left, and with the horizontal
//	line on its right when that goes on
//
// ------------------------------------
func cornerOf(show graphColumn, goesOn bool) rune {
	switch {
	case show.isEnding && show.isStarting && goesOn:
		return '┼'
	case show.isEnding && show.isStarting:
		return '┤'
	case show.isEnding && goesOn:
		return '┴'
	case show.isEnding:
		return '┘'
	case goesOn:
		return '┬'
	default:
		return '┐'
	}
}

// ------------------------------------
//
//	Return the colour that the fewest lines of this row have. Lines that end in this row count too,
//	so that a new line never looks like the one that ended.
//
// ------------------------------------
func (g *GraphRenderer) leastUsedColor() int {
	var uses [GraphColorCount]int
	for _, lane := range g.lanes {
		if lane.isOpen {
			uses[lane.colorID]++
		}
	}
	for column, lane := range g.next {
		isCounted := column < len(g.lanes) && g.lanes[column].isOpen && g.lanes[column].colorID == lane.colorID
		if lane.isOpen && !isCounted {
			uses[lane.colorID]++
		}
	}
	least := 0
	for colorID, count := range uses {
		if count < uses[least] {
			least = colorID
		}
	}
	return least
}
