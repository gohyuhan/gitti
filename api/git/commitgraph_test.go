package git

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// The tests read the drawn graph the way a person does, from top to bottom and with nothing but the
// characters, and compare what they read with the real parents.

const notLoaded = -1 // the row of a parent below the last loaded commit

type cellSides struct{ up, down, left, right bool }

var sidesOf = map[rune]cellSides{
	' ': {}, '│': {up: true, down: true}, '↙': {up: true}, '─': {left: true, right: true},
	'┘': {up: true, left: true}, '┴': {up: true, left: true, right: true},
	'┐': {down: true, left: true}, '┬': {down: true, left: true, right: true},
	'┤': {up: true, down: true, left: true}, '┼': {up: true, down: true, left: true, right: true},
	'┌': {down: true, right: true},
}

type drawnLine struct {
	child         int
	isFirstParent bool
	colorID       int
}

// readGraph returns the rows of the parents of each commit, the first parent first and the others
// sorted. It fails for a drawing that can be read in more than one way.
func readGraph(rows [][]Cell) ([][]int, error) {
	first, others := make([][]int, len(rows)), make([][]int, len(rows))
	reach := func(line *drawnLine, parent int) {
		if line.isFirstParent {
			first[line.child] = append(first[line.child], parent)
		} else {
			others[line.child] = append(others[line.child], parent)
		}
	}
	lines := map[int]*drawnLine{} // by column
	wasCrowded := false
	for row, cells := range rows {
		symbol := -1
		for i, cell := range cells {
			if _, isLine := sidesOf[cell.Char]; !isLine {
				if symbol >= 0 || i%2 != 0 {
					return nil, fmt.Errorf("row %d: a second symbol or one between the columns", row)
				}
				symbol = i
			}
		}
		if symbol < 0 {
			return nil, fmt.Errorf("row %d has no commit", row)
		}
		// the horizontal line runs from the symbol to both sides without a gap
		left, right := symbol, symbol
		for left > 0 && sidesOf[cells[left-1].Char].right {
			left--
		}
		for right+1 < len(cells) && (cells[right+1].Char == '─' || sidesOf[cells[right+1].Char].left || (right+1)%2 == 0 && right+2 < len(cells) && cells[right+2].Char == '─') {
			right++
		}

		next := map[int]*drawnLine{}
		goOn := func(column int, line *drawnLine) error {
			if column < 0 || next[column] != nil {
				return fmt.Errorf("row %d: two lines go on in column %d", row, column)
			}
			next[column] = line
			return nil
		}
		colors := map[int]int{}
		var err error
		for column := range max(len(cells)/2+1, len(rows)) {
			i := 2 * column
			line := lines[column]
			cell := Cell{Char: ' '}
			if i < len(cells) {
				cell = cells[i]
			}
			sides := sidesOf[cell.Char]
			isJoined := i >= left && i <= right
			switch {
			case i > len(cells) && line == nil:
				continue
			case i == symbol:
				if line != nil {
					if line.colorID != cell.ColorID {
						return nil, fmt.Errorf("row %d: the commit has another colour than its line", row)
					}
					reach(line, row)
				}
				if cell.Char != graphRootCommit && left == symbol {
					err = goOn(column, &drawnLine{row, true, cell.ColorID})
					colors[cell.ColorID]++
				}
			case (line != nil) != sides.up:
				return nil, fmt.Errorf("row %d: a line breaks in column %d", row, column)
			case (sides.left || sides.right) != (isJoined && cell.Char != '│' && cell.Char != '↙'):
				return nil, fmt.Errorf("row %d: column %d is not joined with the commit", row, column)
			case isJoined && cell.Char != '│' && cell.Char != '↙' && (i > symbol && !sides.left || i < symbol && !sides.right || i < symbol && i == left && sides.left):
				return nil, fmt.Errorf("row %d: column %d turns away from the commit", row, column)
			case sides.right != (isJoined && i < right) && sides.left:
				return nil, fmt.Errorf("row %d: the horizontal line has a gap at column %d", row, column)
			default:
				isCorner := sides.up && sides.left
				if line != nil && line.colorID != cell.ColorID && !(isCorner && sides.down) {
					return nil, fmt.Errorf("row %d: the line in column %d changes its colour", row, column)
				}
				if isCorner {
					reach(line, row)
				} else if cell.Char == '│' {
					err = goOn(column, line)
					colors[cell.ColorID]++
				} else if cell.Char == '↙' {
					err = goOn(column-1, line)
					colors[cell.ColorID]++
				}
				if sides.down && (sides.left || sides.right) {
					err = goOn(column, &drawnLine{row, cell.Char == '┌', cell.ColorID})
					colors[cell.ColorID]++
				}
			}
			if err != nil {
				return nil, err
			}
			if i+1 < len(cells) && (cells[i+1].Char == '─') != (i+1 > left && i+1 < right) {
				return nil, fmt.Errorf("row %d: a loose piece after column %d", row, column)
			}
			if i+1 < len(cells) && cells[i+1].Char != '─' && cells[i+1].Char != ' ' {
				return nil, fmt.Errorf("row %d: %c between two columns", row, cells[i+1].Char)
			}
		}
		// once there were more lines than colours, some lines share one until they end
		inThisRow := len(lines)
		for _, line := range next {
			if line.child == row && !(line.isFirstParent && lines[symbol/2] != nil) {
				inThisRow++
			}
		}
		wasCrowded = wasCrowded || inThisRow > GraphColorCount
		if !wasCrowded && len(colors) < len(next) {
			return nil, fmt.Errorf("row %d: two of %d lines have the same colour", row, len(next))
		}
		lines = next
	}
	for _, line := range lines {
		reach(line, notLoaded)
	}
	for row := range first {
		slices.Sort(others[row])
		first[row] = append(first[row], others[row]...)
	}
	return first, nil
}

func drawGraph(parents [][]int) [][]Cell {
	renderer := NewGraphRenderer()
	rows := make([][]Cell, len(parents))
	for row := range parents {
		commit := CommitLog{Hash: fmt.Sprint(row)}
		for i, parent := range parents[row] {
			if parent == notLoaded {
				commit.Parents = append(commit.Parents, fmt.Sprint("missing", row, i))
			} else {
				commit.Parents = append(commit.Parents, fmt.Sprint(parent))
			}
		}
		rows[row], _ = renderer.RenderCommit(commit)
	}
	return rows
}

func graphText(rows [][]Cell, parents [][]int) string {
	var text strings.Builder
	for row, cells := range rows {
		for _, cell := range cells {
			text.WriteRune(cell.Char)
		}
		fmt.Fprintf(&text, "  %d: %v\n", row, parents[row])
	}
	return text.String()
}

func checkGraph(rows [][]Cell, parents [][]int) error {
	read, err := readGraph(rows)
	if err != nil {
		return fmt.Errorf("%w\n%s", err, graphText(rows, parents))
	}
	for row, want := range parents {
		if len(want) > 1 {
			want = append([]int{want[0]}, slices.Sorted(slices.Values(want[1:]))...)
		}
		if !slices.Equal(read[row], want) {
			return fmt.Errorf("commit %d reads as a child of %v, not of %v\n%s", row, read[row], want, graphText(rows, parents))
		}
	}
	return nil
}

// everyHistory calls try with each history of count commits: each commit has any ordered choice of
// up to maxParents later commits as its parents.
func everyHistory(count int, maxParents int, try func(parents [][]int)) {
	var choices func(from int, chosen []int, use func([]int))
	choices = func(from int, chosen []int, use func([]int)) {
		use(chosen)
		if len(chosen) == maxParents {
			return
		}
		for parent := from; parent < count; parent++ {
			if !slices.Contains(chosen, parent) {
				choices(from, append(chosen, parent), use)
			}
		}
	}
	parents := make([][]int, count)
	var fill func(row int)
	fill = func(row int) {
		if row == count {
			try(parents)
			return
		}
		choices(row+1, make([]int, 0, maxParents), func(chosen []int) {
			parents[row] = chosen
			fill(row + 1)
		})
	}
	fill(0)
}

func TestTheGraphShowsTheParentsOfEverySmallHistory(t *testing.T) {
	for _, size := range []struct{ commits, maxParents, want int }{{1, 5, 1}, {2, 5, 2}, {3, 5, 10}, {4, 5, 160}, {5, 4, 10400}, {6, 2, 44200}} {
		histories := 0
		everyHistory(size.commits, size.maxParents, func(parents [][]int) {
			histories++
			if err := checkGraph(drawGraph(parents), parents); err != nil {
				t.Fatal(err)
			}
		})
		if histories != size.want {
			t.Errorf("%d commits have %d histories, want %d", size.commits, histories, size.want)
		}
	}
}

// randomHistory makes a history that is wide, with merges of up to maxParents parents, first
// commits, and parents that are not loaded.
func randomHistory(random *rand.Rand, count int, maxParents int, reach int) [][]int {
	parents := make([][]int, count)
	for row := range parents {
		if random.IntN(40) == 0 {
			continue
		}
		wanted := 1
		if random.IntN(3) == 0 {
			wanted = 1 + random.IntN(maxParents)
		}
		for range wanted {
			parent := row + 1 + random.IntN(reach)
			if parent >= count {
				parent = notLoaded
			}
			parents[row] = append(parents[row], parent) // git accepts the same parent twice
		}
	}
	return parents
}

func TestTheGraphShowsTheParentsOfRandomHistories(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4))
	for range 400 {
		parents := randomHistory(random, 1+random.IntN(150), 1+random.IntN(8), 1+random.IntN(40))
		if err := checkGraph(drawGraph(parents), parents); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAWrongGraphIsNoticed(t *testing.T) {
	random := rand.New(rand.NewPCG(5, 6))
	characters := []rune(" │↙─┘┴┐┬┤┼●◎◆┌")
	for range 60 {
		parents := randomHistory(random, 12, 3, 6)
		rows := drawGraph(parents)
		for row := range rows {
			for i := range rows[row] {
				original := rows[row][i]
				for _, character := range characters {
					isBetweenSymbols := strings.ContainsRune("●◎", character) && strings.ContainsRune("●◎", original.Char)
					if character == original.Char || isBetweenSymbols {
						continue
					}
					rows[row][i].Char = character
					if checkGraph(rows, parents) == nil && !(row == len(rows)-1 || strings.ContainsRune("◆", character)) {
						t.Fatalf("%c instead of %c in row %d is not noticed\n%s", character, original.Char, row, graphText(rows, parents))
					}
				}
				rows[row][i] = original
			}
		}
	}
}

func TestTheGraphMarksMergesAndFirstCommits(t *testing.T) {
	rows := drawGraph([][]int{{1, 2}, {3}, {3}, {}})
	if got, want := graphText(rows, make([][]int, 4)), "◎─┐    0: []\n● │    1: []\n│ ●    2: []\n◆─┘    3: []\n"; got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
