package index

import (
	"encoding/csv"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"path"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	mdast "github.com/yuin/goldmark/ast"
	mdtext "github.com/yuin/goldmark/text"
)

// Passage is a chunk of extracted text with an inclusive, 1-based line range.
type Passage struct {
	Heading   string
	StartLine int
	EndLine   int
	Text      string
}

const (
	targetTokens  = 500
	maxTokens     = 600
	overlapTokens = targetTokens * 15 / 100
)

var markdownParser = goldmark.DefaultParser()

// SplitPassages detects the text format from filePath. Malformed delimited
// files are indexed as plain text, and non-UTF-8 and NUL-containing data is skipped.
func SplitPassages(filePath, content string) []Passage {
	return splitPassages(filePath, content, "")
}

func splitPassages(filePath, content, kind string) []Passage {
	if !utf8.ValidString(content) || strings.ContainsRune(content, 0) {
		return nil
	}
	content = strings.TrimPrefix(content, "\ufeff")
	content = strings.ReplaceAll(strings.ReplaceAll(content, "\r\n", "\n"), "\r", "\n")
	lines := strings.Split(content, "\n")
	extension := strings.ToLower(path.Ext(strings.ReplaceAll(filePath, `\`, "/")))
	if kind == "markdown" {
		extension = ".md"
	} else if kind == "csv" && extension != ".tsv" {
		extension = ".csv"
	}
	switch extension {
	case ".md", ".markdown", ".mdown", ".mkd", ".mdx":
		return splitMarkdown(content, lines)
	case ".go":
		return splitGo(filePath, content, lines)
	case ".csv", ".tsv":
		delimiter := ','
		if extension == ".tsv" {
			delimiter = '\t'
		}
		if rendered, header, rowStarts := renderDelimited(content, lines, delimiter); rendered != nil {
			return appendChunks(nil, rendered, 1, header, rowStarts)
		}
	}
	return appendChunks(nil, lines, 1, "", nil)
}

func splitMarkdown(content string, lines []string) []Passage {
	source := []byte(content)
	doc := markdownParser.Parse(mdtext.NewReader(source))
	offsets := make([]int, len(lines))
	for i := 1; i < len(lines); i++ {
		offsets[i] = offsets[i-1] + len(lines[i-1]) + 1
	}

	var passages []Passage
	start := 0
	heading := ""
	_ = mdast.Walk(doc, func(node mdast.Node, entering bool) (mdast.WalkStatus, error) {
		if entering && node.Kind() == mdast.KindHeading {
			line := sort.SearchInts(offsets, node.Pos()+1) - 1
			if line >= start {
				passages = appendChunks(passages, lines[start:line], start+1, heading, nil)
				start = line
				heading = strings.Join(strings.Fields(string(node.Text(source))), " ")
			}
		}
		return mdast.WalkContinue, nil
	})
	return appendChunks(passages, lines[start:], start+1, heading, nil)
}

func splitGo(filePath, content string, lines []string) []Passage {
	positions := token.NewFileSet()
	file, err := parser.ParseFile(positions, filePath, content, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return appendChunks(nil, lines, 1, "", nil)
	}
	var passages []Passage
	start := 0
	heading := ""
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		pos := fn.Pos()
		if fn.Doc != nil {
			pos = fn.Doc.Pos()
		}
		line := positions.PositionFor(pos, false).Line - 1
		if line == start && heading != "" {
			continue
		}
		passages = appendChunks(passages, lines[start:line], start+1, heading, nil)
		start, heading = line, fn.Name.Name
	}
	return appendChunks(passages, lines[start:], start+1, heading, nil)
}

// renderDelimited preserves physical line offsets, including line breaks
// inside quoted values and blank lines between records.
func renderDelimited(content string, lines []string, delimiter rune) ([]string, string, []bool) {
	reader := csv.NewReader(strings.NewReader(content))
	reader.Comma = delimiter
	columns, err := reader.Read()
	if err != nil {
		return nil, "", nil
	}
	headerLine, _ := reader.FieldPos(0)
	headerEnd := headerLine
	for i, column := range columns {
		headerEnd += strings.Count(column, "\n")
		columns[i] = strings.Join(strings.Fields(column), " ")
		if columns[i] == "" {
			columns[i] = "column " + strconv.Itoa(i+1)
		}
	}
	rendered := make([]string, len(lines))
	rowStarts := make([]bool, len(lines))
	rowStarts[headerLine-1] = true
	copy(rendered[headerLine-1:], lines[headerLine-1:headerEnd])
	for {
		row, err := reader.Read()
		if err == io.EOF {
			return rendered, strings.Join(columns, ", "), rowStarts
		}
		if err != nil {
			return nil, "", nil
		}
		line, _ := reader.FieldPos(0)
		rowStarts[line-1] = true
		for i, value := range row {
			row[i] = columns[i] + ": " + value
		}
		copy(rendered[line-1:], strings.Split(strings.Join(row, ", "), "\n"))
	}
}

type textToken struct {
	start, end int
	line       int
}

func appendChunks(passages []Passage, lines []string, firstLine int, heading string, rowStarts []bool) []Passage {
	content := strings.Join(lines, "\n")
	tokens := estimateTokens(content)
	for start := 0; start < len(tokens); {
		end := len(tokens)
		if end-start > maxTokens {
			end = start + targetTokens
			// Prefer a nearby line or record boundary within the token budget.
			for distance := 0; distance <= maxTokens-targetTokens; distance++ {
				if chunkBoundary(tokens, end-distance, rowStarts) {
					end -= distance
					break
				}
				if chunkBoundary(tokens, end+distance, rowStarts) {
					end += distance
					break
				}
			}
		}
		first, last := tokens[start], tokens[end-1]
		from, to := first.start, last.end
		if start == 0 || tokens[start-1].line != first.line {
			from = strings.LastIndexByte(content[:from], '\n') + 1
		}
		if end == len(tokens) || tokens[end].line != last.line {
			if newline := strings.IndexByte(content[to:], '\n'); newline >= 0 {
				to += newline
			}
		}
		passages = append(passages, Passage{
			Heading: heading, StartLine: firstLine + first.line, EndLine: firstLine + last.line,
			Text: content[from:to],
		})
		if end == len(tokens) {
			break
		}
		start = end - overlapTokens
		// Keep a nearby boundary while retaining roughly the target overlap.
		for distance := 0; distance <= 15; distance++ {
			if chunkBoundary(tokens, start-distance, rowStarts) {
				start -= distance
				break
			}
			if chunkBoundary(tokens, start+distance, rowStarts) {
				start += distance
				break
			}
		}
	}
	return passages
}

func chunkBoundary(tokens []textToken, at int, rowStarts []bool) bool {
	line := tokens[at].line
	return tokens[at-1].line != line && (rowStarts == nil || rowStarts[line])
}

// estimateTokens counts short words as one token and splits long words and
// punctuation-heavy lines without cutting a UTF-8 encoding.
func estimateTokens(content string) []textToken {
	var tokens []textToken
	line, wordRunes := 0, 0
	for offset, r := range content {
		if unicode.IsSpace(r) {
			wordRunes = 0
			if r == '\n' {
				line++
			}
			continue
		}
		end := offset + utf8.RuneLen(r)
		word := unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) || r == '_'
		if !word || unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) {
			tokens = append(tokens, textToken{offset, end, line})
			wordRunes = 0
			continue
		}
		if wordRunes == 0 {
			tokens = append(tokens, textToken{offset, end, line})
		} else {
			tokens[len(tokens)-1].end = end
		}
		wordRunes = (wordRunes + 1) % 8
	}
	return tokens
}
