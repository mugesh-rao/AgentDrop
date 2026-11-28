package merge

import "strings"

const (
	DiffContext = "context"
	DiffAdd     = "add"
	DiffRemove  = "remove"
)

// DiffLine is a single line in a text comparison. Text omits the line ending.
type DiffLine struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// ComputeDiff compares two texts line by line, retaining unchanged lines as context.
func ComputeDiff(oldText, newText string) []DiffLine {
	oldLines, newLines := splitLines(oldText), splitLines(newText)
	var diff []DiffLine
	appendLines := func(lines []string, kind string) {
		for _, line := range lines {
			if text, ended := strings.CutSuffix(line, "\n"); ended {
				line = strings.TrimSuffix(text, "\r")
			}
			diff = append(diff, DiffLine{Type: kind, Text: line})
		}
	}

	position := 0
	for _, edit := range lineEdits(oldLines, newLines) {
		appendLines(oldLines[position:edit.start], DiffContext)
		appendLines(oldLines[edit.start:edit.end], DiffRemove)
		appendLines(edit.lines, DiffAdd)
		position = edit.end
	}
	appendLines(oldLines[position:], DiffContext)
	return diff
}

// Keep line endings so a merge can preserve both blank lines and a missing final newline.
func splitLines(text string) []string {
	if text == "" {
		return nil
	}
	lines := strings.SplitAfter(text, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

type lineEdit struct {
	start, end int // Half-open range in the original text. Insertions have start == end.
	lines      []string
}

func lineEdits(oldLines, newLines []string) []lineEdit {
	var edits []lineEdit
	oldPosition, newPosition := 0, 0
	recordGap := func(oldIndex, newIndex int) {
		if oldIndex > oldPosition || newIndex > newPosition {
			edits = append(edits, lineEdit{oldPosition, oldIndex, newLines[newPosition:newIndex]})
		}
		oldPosition, newPosition = oldIndex+1, newIndex+1
	}
	matchLines(oldLines, newLines, 0, 0, recordGap)
	recordGap(len(oldLines), len(newLines))
	return edits
}

func matchLines(oldLines, newLines []string, oldStart, newStart int, match func(int, int)) {
	prefix := 0
	for prefix < min(len(oldLines), len(newLines)) && oldLines[prefix] == newLines[prefix] {
		match(oldStart+prefix, newStart+prefix)
		prefix++
	}
	oldLines, newLines = oldLines[prefix:], newLines[prefix:]
	oldStart, newStart = oldStart+prefix, newStart+prefix
	oldEnd, newEnd := len(oldLines), len(newLines)
	for oldEnd > 0 && newEnd > 0 && oldLines[oldEnd-1] == newLines[newEnd-1] {
		oldEnd--
		newEnd--
	}
	if oldEnd > 0 && newEnd > 0 {
		oldSplit, newSplit := bisectLines(oldLines[:oldEnd], newLines[:newEnd])
		if (oldSplit != 0 || newSplit != 0) && (oldSplit != oldEnd || newSplit != newEnd) {
			matchLines(oldLines[:oldSplit], newLines[:newSplit], oldStart, newStart, match)
			matchLines(oldLines[oldSplit:oldEnd], newLines[newSplit:newEnd], oldStart+oldSplit, newStart+newSplit, match)
		}
	}
	for oldEnd < len(oldLines) {
		match(oldStart+oldEnd, newStart+newEnd)
		oldEnd++
		newEnd++
	}
}

// bisectLines finds a point on a shortest edit path using Myers' algorithm.
// Each search stores only the furthest position on each diagonal.
func bisectLines(oldLines, newLines []string) (int, int) {
	maxDistance := (len(oldLines) + len(newLines) + 1) / 2
	offset := maxDistance + 1
	forward, backward := make([]int, 2*offset+1), make([]int, 2*offset+1)
	delta := len(oldLines) - len(newLines)
	for distance := 0; distance <= maxDistance; distance++ {
		for diagonal := -distance; diagonal <= distance; diagonal += 2 {
			x := advanceLineFrontier(oldLines, newLines, forward, offset, distance, diagonal, false)
			other := delta - diagonal
			// An odd total edit length meets the reverse search from the prior round.
			if delta%2 != 0 && other > -distance && other < distance && x >= 0 {
				if reverseX := backward[offset+other]; reverseX >= 0 && x+reverseX >= len(oldLines) {
					return x, x - diagonal
				}
			}
		}
		for diagonal := -distance; diagonal <= distance; diagonal += 2 {
			x := advanceLineFrontier(oldLines, newLines, backward, offset, distance, diagonal, true)
			other := delta - diagonal
			if delta%2 == 0 && other >= -distance && other <= distance && x >= 0 {
				if forwardX := forward[offset+other]; forwardX >= 0 && forwardX+x >= len(oldLines) {
					return forwardX, forwardX - other
				}
			}
		}
	}
	return 0, 0
}

func advanceLineFrontier(oldLines, newLines []string, frontier []int, offset, distance, diagonal int, reverse bool) int {
	index := offset + diagonal
	x := -1
	if distance == 0 {
		x = 0
	}
	if diagonal > -distance {
		if previous := frontier[index-1]; previous >= 0 && previous < len(oldLines) {
			x = previous + 1
		}
	}
	if diagonal < distance {
		if previous := frontier[index+1]; previous >= 0 && previous-(diagonal+1) < len(newLines) {
			x = max(x, previous)
		}
	}
	if x >= 0 {
		y := x - diagonal
		for x < len(oldLines) && y < len(newLines) {
			oldIndex, newIndex := x, y
			if reverse {
				oldIndex, newIndex = len(oldLines)-1-x, len(newLines)-1-y
			}
			if oldLines[oldIndex] != newLines[newIndex] {
				break
			}
			x++
			y++
		}
	}
	frontier[index] = x
	return x
}
