package merge

import (
	"slices"
	"strings"
)

// ThreeWayText merges line edits against a common base and marks conflicting edits.
func ThreeWayText(base, ours, theirs string) (merged string, conflict bool) {
	switch {
	case ours == theirs || theirs == base:
		return ours, false
	case ours == base:
		return theirs, false
	}

	baseLines := splitLines(base)
	oursEdits := lineEdits(baseLines, splitLines(ours))
	theirsEdits := lineEdits(baseLines, splitLines(theirs))
	ending := markerLineEnding(base, ours, theirs)
	var output []string
	position := 0
	for len(oursEdits) > 0 && len(theirsEdits) > 0 {
		oursEdit, theirsEdit := oursEdits[0], theirsEdits[0]
		switch {
		case precedes(oursEdit, theirsEdit):
			output = appendLineEdit(output, baseLines, position, oursEdit)
			position, oursEdits = oursEdit.end, oursEdits[1:]
		case precedes(theirsEdit, oursEdit):
			output = appendLineEdit(output, baseLines, position, theirsEdit)
			position, theirsEdits = theirsEdit.end, theirsEdits[1:]
		default:
			start := min(oursEdit.start, theirsEdit.start)
			oursCount, theirsCount, end := overlappingEdits(oursEdits, theirsEdits)
			output = append(output, baseLines[position:start]...)
			oursRegion := applyLineEdits(nil, baseLines, start, end, oursEdits[:oursCount])
			theirsRegion := applyLineEdits(nil, baseLines, start, end, theirsEdits[:theirsCount])
			if slices.Equal(oursRegion, theirsRegion) {
				output = append(output, oursRegion...)
			} else {
				conflict = true
				output = append(output, "<<<<<<< ours"+ending)
				output = append(output, oursRegion...)
				output = append(output, "======="+ending)
				output = append(output, theirsRegion...)
				output = append(output, ">>>>>>> theirs"+ending)
			}
			position, oursEdits, theirsEdits = end, oursEdits[oursCount:], theirsEdits[theirsCount:]
		}
	}
	output = applyLineEdits(output, baseLines, position, len(baseLines), append(oursEdits, theirsEdits...))
	return joinMergedLines(output, ending), conflict
}

// Insertions at an edit's boundaries can be applied independently. Two
// insertions at the same position share a region and must be compared.
func precedes(first, second lineEdit) bool {
	return first.end <= second.start && (first.start != second.start || second.start != second.end)
}

func overlappingEdits(ours, theirs []lineEdit) (oursCount, theirsCount, end int) {
	oursCount, theirsCount, end = 1, 1, max(ours[0].end, theirs[0].end)
	for {
		previousEnd := end
		for oursCount < len(ours) && ours[oursCount].start < end {
			end = max(end, ours[oursCount].end)
			oursCount++
		}
		for theirsCount < len(theirs) && theirs[theirsCount].start < end {
			end = max(end, theirs[theirsCount].end)
			theirsCount++
		}
		if end == previousEnd {
			return oursCount, theirsCount, end
		}
	}
}

func appendLineEdit(output, base []string, position int, edit lineEdit) []string {
	output = append(output, base[position:edit.start]...)
	return append(output, edit.lines...)
}

func applyLineEdits(output, base []string, start, end int, edits []lineEdit) []string {
	for _, edit := range edits {
		output = appendLineEdit(output, base, start, edit)
		start = edit.end
	}
	return append(output, base[start:end]...)
}

func markerLineEnding(texts ...string) string {
	for _, text := range texts {
		if newline := strings.IndexByte(text, '\n'); newline >= 0 {
			if newline > 0 && text[newline-1] == '\r' {
				return "\r\n"
			}
			break
		}
	}
	return "\n"
}

func joinMergedLines(lines []string, ending string) string {
	var output strings.Builder
	for index, line := range lines {
		output.WriteString(line)
		if index < len(lines)-1 && !strings.HasSuffix(line, "\n") {
			output.WriteString(ending)
		}
	}
	return output.String()
}
