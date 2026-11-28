package merge

import (
	"slices"
	"strings"
	"testing"
)

func TestThreeWayText(t *testing.T) {
	tests := []struct {
		name               string
		base, ours, theirs string
		want               string
		conflict           bool
	}{
		{
			name: "only theirs changes",
			base: "old\n", ours: "old\n", theirs: "new",
			want: "new",
		},
		{
			name: "only ours changes",
			base: "old", ours: "new\n", theirs: "old",
			want: "new\n",
		},
		{
			name: "identical complete deletion",
			base: "old\n",
		},
		{
			name: "adjacent replacements",
			base: "one\ntwo\nthree\n", ours: "ONE\ntwo\nthree\n", theirs: "one\nTWO\nthree\n",
			want: "ONE\nTWO\nthree\n",
		},
		{
			name: "deletion and independent addition",
			base: "a\nb\nc\n", ours: "b\nc\n", theirs: "a\nb\nc\nd",
			want: "b\nc\nd",
		},
		{
			name: "shared edit with independent edit",
			base: "a\nb\nc\nd\ne\n", ours: "A\nb\nC\nd\ne\n", theirs: "A\nb\nc\nd\nE\n",
			want: "A\nb\nC\nd\nE\n",
		},
		{
			name: "insertions at replacement boundaries",
			base: "a\nb\nc\n", ours: "a\nB\nc\n", theirs: "a\nfirst\nb\nlast\nc\n",
			want: "a\nfirst\nB\nlast\nc\n",
		},
		{
			name: "identical insertions at same position",
			base: "a\nb\nc\n", ours: "a\nx\nb\nC\n", theirs: "a\nx\nb\nc\n",
			want: "a\nx\nb\nC\n",
		},
		{
			name: "overlapping edits with clean changes outside",
			base: "a\nb\nc\nd\ne\n", ours: "A\nb\nours\nd\ne\n", theirs: "a\nb\ntheirs\nd\nE\n",
			want:     "A\nb\n<<<<<<< ours\nours\n=======\ntheirs\n>>>>>>> theirs\nd\nE\n",
			conflict: true,
		},
		{
			name: "transitive overlap",
			base: "a\nb\nc\nd\ne\nf\ng\n", ours: "a\nBC\nd\nEF\ng\n", theirs: "a\nb\nCDE\nf\ng\n",
			want:     "a\n<<<<<<< ours\nBC\nd\nEF\n=======\nb\nCDE\nf\n>>>>>>> theirs\ng\n",
			conflict: true,
		},
		{
			name: "independent conflict regions",
			base: "a\nb\nc\n", ours: "W\nb\nX\n", theirs: "Y\nb\nZ\n",
			want:     "<<<<<<< ours\nW\n=======\nY\n>>>>>>> theirs\nb\n<<<<<<< ours\nX\n=======\nZ\n>>>>>>> theirs\n",
			conflict: true,
		},
		{
			name: "insertion inside deletion",
			base: "a\nb\nc\nd\n", ours: "a\nd\n", theirs: "a\nb\nx\nc\nd\n",
			want:     "a\n<<<<<<< ours\n=======\nb\nx\nc\n>>>>>>> theirs\nd\n",
			conflict: true,
		},
		{
			name: "different additions to empty base",
			ours: "first", theirs: "second",
			want:     "<<<<<<< ours\nfirst\n=======\nsecond\n>>>>>>> theirs\n",
			conflict: true,
		},
		{
			name: "keeps end of file and blank lines",
			base: "a\r\n\r\nb", ours: "A\r\n\r\nb", theirs: "a\r\n\r\nB",
			want: "A\r\n\r\nB",
		},
		{
			name: "conflict markers preserve CRLF",
			base: "a\r\nb", ours: "a\r\nB", theirs: "a\r\nC",
			want:     "a\r\n<<<<<<< ours\r\nB\r\n=======\r\nC\r\n>>>>>>> theirs\r\n",
			conflict: true,
		},
		{
			name: "append after final newline removal",
			base: "a\n", ours: "a", theirs: "a\nb",
			want: "a\nb",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, conflict := ThreeWayText(test.base, test.ours, test.theirs)
			if got != test.want || conflict != test.conflict {
				t.Errorf("ThreeWayText() = (%q, %t), want (%q, %t)", got, conflict, test.want, test.conflict)
			}
		})
	}
}

func TestComputeDiff(t *testing.T) {
	tests := []struct {
		name          string
		before, after string
		want          []DiffLine
	}{
		{name: "empty"},
		{
			name:   "unchanged lines include blank and CRLF context",
			before: "one\r\n\r\nlast", after: "one\r\n\r\nlast",
			want: []DiffLine{{DiffContext, "one"}, {DiffContext, ""}, {DiffContext, "last"}},
		},
		{
			name: "add only", after: "\nlast\n",
			want: []DiffLine{{DiffAdd, ""}, {DiffAdd, "last"}},
		},
		{
			name: "remove only", before: "first\nlast",
			want: []DiffLine{{DiffRemove, "first"}, {DiffRemove, "last"}},
		},
		{
			name:   "replacement and suffix insertion",
			before: "same\nold1\nold2\nkeep\n", after: "same\nnew1\nnew2\nkeep\nextra",
			want: []DiffLine{
				{DiffContext, "same"}, {DiffRemove, "old1"}, {DiffRemove, "old2"},
				{DiffAdd, "new1"}, {DiffAdd, "new2"}, {DiffContext, "keep"}, {DiffAdd, "extra"},
			},
		},
		{
			name: "final newline change", before: "a", after: "a\n",
			want: []DiffLine{{DiffRemove, "a"}, {DiffAdd, "a"}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := ComputeDiff(test.before, test.after); !slices.Equal(got, test.want) {
				t.Errorf("ComputeDiff() = %#v, want %#v", got, test.want)
			}
		})
	}
}

func TestComputeDiffShortestEditScript(t *testing.T) {
	// Exhaustively cover short inputs where repeated lines permit several alignments.
	inputs := []string{""}
	for _, prefix := range []string{"a\n", "b\n"} {
		inputs = append(inputs, prefix)
	}
	for length := 2; length <= 5; length++ {
		for _, shorter := range inputs[len(inputs)-(1<<(length-1)):] {
			inputs = append(inputs, shorter+"a\n", shorter+"b\n")
		}
	}

	for _, before := range inputs {
		for _, after := range inputs {
			var oldText, newText strings.Builder
			matches := 0
			for _, line := range ComputeDiff(before, after) {
				if line.Type != DiffAdd {
					oldText.WriteString(line.Text + "\n")
				}
				if line.Type != DiffRemove {
					newText.WriteString(line.Text + "\n")
				}
				if line.Type == DiffContext {
					matches++
				}
			}
			if oldText.String() != before || newText.String() != after {
				t.Fatalf("diff for (%q, %q) reconstructed (%q, %q)", before, after, oldText.String(), newText.String())
			}
			if want := longestCommonSubsequence(splitLines(before), splitLines(after)); matches != want {
				t.Fatalf("diff for (%q, %q) retained %d context lines, want %d", before, after, matches, want)
			}
		}
	}
}

func longestCommonSubsequence(oldLines, newLines []string) int {
	lengths := make([]int, len(newLines)+1)
	for _, oldLine := range oldLines {
		diagonal := 0
		for j, newLine := range newLines {
			above := lengths[j+1]
			if oldLine == newLine {
				lengths[j+1] = diagonal + 1
			} else {
				lengths[j+1] = max(lengths[j], above)
			}
			diagonal = above
		}
	}
	return lengths[len(newLines)]
}

func TestMergeTabular(t *testing.T) {
	tests := []struct {
		name, format, key  string
		base, ours, theirs string
		want               string
		conflict           bool
	}{
		{
			name: "independent updates deletes and additions", format: "csv",
			base:   "value,ID\none,1\ntwo,2\nthree,3\nfour,4\n",
			ours:   "value,ID\nthree,3\nTWO,2\none,1\nfive,5\n",
			theirs: "value,ID\nONE,1\ntwo,2\nfour,4\nsix,6\n",
			want:   "value,ID\nONE,1\nTWO,2\nfive,5\nsix,6\n",
		},
		{
			name: "CSV quoted delimiters and multiline fields", format: ".CSV",
			base:   "id,value\n1,\"one,value\"\n2,\"two\nlines\"\n",
			ours:   "id,value\n1,\"one,\"\"quoted\"\"\"\n2,\"two\nlines\"\n",
			theirs: "id,value\n1,\"one,value\"\n2,\"two\nupdated\"\n",
			want:   "id,value\n1,\"one,\"\"quoted\"\"\"\n2,\"two\nupdated\"\n",
		},
		{
			name: "explicit TSV key overrides name detection", format: "tsv", key: "external",
			base:   "name\texternal\tnote\nsame\tx\tone\nsame\ty\ttwo\n",
			ours:   "name\texternal\tnote\nsame\tx\tONE\nsame\ty\ttwo\n",
			theirs: "name\texternal\tnote\nsame\tx\tone\nsame\ty\t\"two\twith tab\"\n",
			want:   "name\texternal\tnote\nsame\tx\tONE\nsame\ty\t\"two\twith tab\"\n",
		},
		{
			name: "fallback to first column", format: "tsv",
			base:   "code\tvalue\nx\tone\ny\ttwo\n",
			ours:   "code\tvalue\nx\tONE\ny\ttwo\n",
			theirs: "code\tvalue\nx\tone\ny\tTWO\n",
			want:   "code\tvalue\nx\tONE\ny\tTWO\n",
		},
		{
			name: "qualified ID takes priority over name", format: "csv",
			base:   "name,product_id,value\nsame,1,one\nsame,2,two\n",
			ours:   "name,product_id,value\nsame,1,ONE\nsame,2,two\n",
			theirs: "name,product_id,value\nsame,1,one\nsame,2,TWO\n",
			want:   "name,product_id,value\nsame,1,ONE\nsame,2,TWO\n",
		},
		{
			name: "same additions updates and deletes", format: "csv",
			base:   "id,v\n1,a\n2,b\n3,c\n",
			ours:   "id,v\n1,A\n3,c\n4,d\n",
			theirs: "id,v\n1,A\n3,C\n4,d\n",
			want:   "id,v\n1,A\n3,C\n4,d\n",
		},
		{
			name: "empty base with independent additions", format: "csv",
			ours: "sku,count\nA,1\n", theirs: "sku,count\nB,2\n",
			want: "sku,count\nA,1\nB,2\n",
		},
		{
			name: "both update same row with different values", format: "csv",
			base:   "name,a,b\nrow,1,2\n",
			ours:   "name,a,b\nrow,3,2\n",
			theirs: "name,a,b\nrow,1,4\nnew,5,6\n",
			want:   "name,a,b\nrow,3,2\nnew,5,6\n", conflict: true,
		},
		{
			name: "update versus delete and conflicting addition", format: "csv",
			base:   "id,v\n1,a\n2,b\n",
			ours:   "id,v\n2,B\n3,ours\n",
			theirs: "id,v\n1,A\n3,theirs\n4,new\n",
			want:   "id,v\n2,B\n3,ours\n4,new\n", conflict: true,
		},
		{
			name: "unchanged side preserves selected bytes", format: "csv",
			base: "id,v\r\n1,old\r\n", ours: "id,v\r\n1,old\r\n",
			theirs: "id,v\r\n1,\"new\"", want: "id,v\r\n1,\"new\"",
		},
		{
			name: "JSONL with typed large numeric and string keys", format: "jsonl",
			base:   jsonRows(`{"v":"a","id":9007199254740992}`, `{"id":9007199254740993,"v":"b"}`, `{"id":"9007199254740992","v":"c"}`),
			ours:   jsonRows(`{"id":9007199254740992,"v":"A"}`, `{"id":9007199254740993,"v":"b"}`),
			theirs: jsonRows(`{"id":9007199254740992,"v":"a"}`, `{"id":9007199254740993,"v":"B"}`, `{"id":"9007199254740992","v":"c"}`, `{"id":true,"v":"d"}`),
			want:   jsonRows(`{"id":9007199254740992,"v":"A"}`, `{"id":9007199254740993,"v":"B"}`, `{"id":true,"v":"d"}`),
		},
		{
			name: "JSONL structural equality across property order and whitespace", format: "jsonl",
			base:   jsonRows(`{"code":"first","data":{"n":1,"x":[true,null]}}`, `{"code":"second","data":2}`),
			ours:   jsonRows(`{"data":{"x":[true, null], "n":1},"code":"first"}`, `{"code":"second","data":3}`),
			theirs: jsonRows(`{"code":"first","data":{"n":2,"x":[true,null]}}`, `{ "data":3, "code":"second" }`),
			want:   jsonRows(`{"code":"first","data":{"n":2,"x":[true,null]}}`, `{"code":"second","data":3}`),
		},
		{
			name: "JSONL explicit key and conflict", format: "jsonl", key: "ref",
			base:   jsonRows(`{"id":1,"ref":"a","v":1}`, `{"id":1,"ref":"b","v":2}`),
			ours:   jsonRows(`{"id":1,"ref":"a","v":3}`, `{"id":1,"ref":"b","v":2}`),
			theirs: jsonRows(`{"id":1,"ref":"b","v":4}`, `{"id":1,"ref":"a","v":5}`),
			want:   jsonRows(`{"id":1,"ref":"a","v":3}`, `{"id":1,"ref":"b","v":4}`), conflict: true,
		},
		{name: "empty inputs", format: "jsonl"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, conflict := MergeTabular(test.format, test.base, test.ours, test.theirs, test.key)
			if got != test.want || conflict != test.conflict {
				t.Errorf("MergeTabular() = (%q, %t), want (%q, %t)", got, conflict, test.want, test.conflict)
			}
		})
	}
}

func TestMergeTabularRejectsInvalidInputs(t *testing.T) {
	tests := []struct {
		name, format, key  string
		base, ours, theirs string
	}{
		{name: "unsupported format", format: "xml"},
		{name: "missing explicit key", format: "csv", key: "missing", base: "id\n1\n"},
		{name: "duplicate row key", format: "csv", base: "id\n1\n", theirs: "id\n1\n1\n"},
		{name: "duplicate header", format: "csv", ours: "id,id\n1,2\n"},
		{name: "empty row key", format: "csv", ours: "id,value\n,1\n"},
		{name: "mismatched headers", format: "csv", base: "id,value\n1,a\n", theirs: "id,count\n1,2\n"},
		{name: "inconsistent field count", format: "tsv", base: "id\tvalue\n1\n"},
		{name: "malformed quoting", format: "csv", base: "id,value\n1,\"unterminated\n"},
		{name: "JSONL missing key", format: "jsonl", base: jsonRows(`{"id":1}`), theirs: jsonRows(`{"name":"missing"}`)},
		{name: "JSONL duplicate row key", format: "jsonl", ours: jsonRows(`{"id":1}`, `{"id":1}`)},
		{name: "JSONL invalid scalar key", format: "jsonl", ours: jsonRows(`{"id":null}`)},
		{name: "JSONL object key", format: "jsonl", ours: jsonRows(`{"id":{"value":1}}`)},
		{name: "JSONL empty object", format: "jsonl", ours: jsonRows(`{}`)},
		{name: "JSONL non-object row", format: "jsonl", ours: jsonRows(`[1]`)},
		{name: "JSONL duplicate property", format: "jsonl", ours: jsonRows(`{"id":1,"id":2}`)},
		{name: "JSONL truncated object", format: "jsonl", ours: jsonRows(`{"id":1`)},
		{name: "JSONL multiple objects on one line", format: "jsonl", ours: jsonRows(`{"id":1} {"id":2}`)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, conflict := MergeTabular(test.format, test.base, test.ours, test.theirs, test.key)
			if got != test.ours || !conflict {
				t.Errorf("MergeTabular() = (%q, %t), want (%q, true)", got, conflict, test.ours)
			}
		})
	}
}

func TestMergeTabularLongJSONLRow(t *testing.T) {
	longRow := `{"id":1,"value":"` + strings.Repeat("a", 128*1024) + `"}`
	base := jsonRows(longRow, `{"id":2,"value":0}`)
	ours := jsonRows(longRow, `{"id":2,"value":1}`)
	theirs := jsonRows(longRow, `{"id":2,"value":0}`, `{"id":3}`)
	want := jsonRows(longRow, `{"id":2,"value":1}`, `{"id":3}`)

	if got, conflict := MergeTabular("jsonl", base, ours, theirs, ""); got != want || conflict {
		t.Fatalf("MergeTabular() returned %d bytes and conflict=%t, want %d bytes and no conflict", len(got), conflict, len(want))
	}
}

func jsonRows(rows ...string) string {
	return strings.Join(rows, "\n") + "\n"
}
