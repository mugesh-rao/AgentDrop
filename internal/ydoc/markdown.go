package ydoc

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"html"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/agentdrop/agentdrop/internal/merge"
	"github.com/agentdrop/agentdrop/internal/ydoc/ygo/crdt"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	gfm "github.com/yuin/goldmark/extension/ast"
	goldhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
)

var markdownParser = goldmark.New(goldmark.WithExtensions(extension.GFM)).Parser()

// BlockEdit replaces the half-open range [Start, End) of the original
// top-level Markdown blocks with Blocks. Each block uses canonical Markdown.
// Apply a list of edits from the end of the document toward the beginning.
type BlockEdit struct {
	Start, End int
	Blocks     []string
}

// DiffBlocks compares the parsed top-level blocks of two Markdown documents.
// Formatting choices with the same projection, such as the bullet marker,
// are treated as equivalent.
func DiffBlocks(before, after string) []BlockEdit {
	a, b := renderBlocks(parseMarkdown(before)), renderBlocks(parseMarkdown(after))
	var result []BlockEdit
	for _, e := range compareBlocks(a, b) {
		result = append(result, BlockEdit{e.start, e.end, b[e.from:e.to]})
	}
	return result
}

type blockRange struct {
	start, end int
	from, to   int
}

func compareBlocks(before, after []string) []blockRange {
	// Each top-level block is one token, even when it spans many lines.
	tokens := make(map[string]int)
	encode := func(blocks []string) string {
		var b strings.Builder
		for _, block := range blocks {
			id, ok := tokens[block]
			if !ok {
				id = len(tokens)
				tokens[block] = id
			}
			b.WriteString(strconv.Itoa(id))
			b.WriteByte('\n')
		}
		return b.String()
	}
	var edits []blockRange
	var i, j int
	var active bool
	for _, line := range merge.ComputeDiff(encode(before), encode(after)) {
		if line.Type == merge.DiffContext {
			i, j = i+1, j+1
			active = false
			continue
		}
		if !active {
			edits = append(edits, blockRange{i, i, j, j})
			active = true
		}
		if line.Type == merge.DiffAdd {
			j++
		} else {
			i++
		}
		edits[len(edits)-1].end, edits[len(edits)-1].to = i, j
	}
	return edits
}

// ExportMarkdown projects the live Tiptap XML fragment to Markdown.
func (m *Manager) ExportMarkdown(db *sql.DB, docID string) (string, error) {
	ctx := context.Background()
	r, release := m.acquire(db, docID)
	defer release()
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := checkDoc(ctx, db, docID); err != nil {
		return "", err
	}
	if err := r.load(ctx); err != nil {
		return "", err
	}
	nodes, err := readEditor(r.doc.GetXmlFragment(editorField), 0)
	if err != nil {
		return "", err
	}
	return strings.Join(renderBlocks(nodes), "\n\n"), nil
}

// ImportMarkdown applies Markdown to an existing document. "append" adds
// blocks. "new", "replace" and the empty mode set the target's content using
// block edits so unchanged Yjs nodes (and their anchors) survive.
func (m *Manager) ImportMarkdown(db *sql.DB, docID, md, mode string) error {
	switch mode {
	case "", "new", "replace", "append":
	default:
		return fmt.Errorf("unknown Markdown import mode %q", mode)
	}
	if !utf8.ValidString(md) {
		return errors.New("Markdown must be valid UTF-8")
	}
	next := parseMarkdown(md)
	ctx := context.Background()
	r, release := m.acquire(db, docID)
	defer release()
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := checkDoc(ctx, db, docID); err != nil {
		return err
	}
	if err := r.load(ctx); err != nil {
		return err
	}
	fragment := r.doc.GetXmlFragment(editorField)
	var edits []blockRange
	if mode == "append" {
		if len(next) != 0 {
			edits = append(edits, blockRange{fragment.Len(), fragment.Len(), 0, len(next)})
		}
	} else {
		prev, err := readEditor(fragment, 0)
		if err != nil {
			return err
		}
		edits = compareBlocks(renderBlocks(prev), renderBlocks(next))
	}
	if len(edits) == 0 {
		return nil
	}

	var updates [][]byte
	unsubscribe := r.doc.OnUpdate(func(update []byte, _ any) {
		updates = append(updates, update)
	})
	r.doc.Transact(func(txn *crdt.Transaction) {
		for i := len(edits) - 1; i >= 0; i-- {
			e := edits[i]
			if e.start < e.end {
				fragment.Delete(txn, e.start, e.end-e.start)
			}
			for j, node := range next[e.from:e.to] {
				fragment.InsertElement(txn, e.start+j, editorElement(node))
			}
		}
	}, markdownOrigin)
	unsubscribe()
	if len(updates) == 0 {
		return nil
	}
	update := updates[0]
	if len(updates) > 1 {
		var err error
		update, err = crdt.MergeUpdatesV1(updates...)
		if err != nil {
			r.doc = nil
			return err
		}
	}
	if err := r.persist(ctx, markdownOrigin, markdownOrigin, update, true); err != nil {
		return err
	}
	r.broadcast(nil, syncMessage(syncUpdate, update))
	return nil
}

// mdNode uses Tiptap's ProseMirror names and attribute types. Consecutive text
// runs are stored in a single Y.XmlText with marks in its formatting delta.
type mdNode struct {
	name     string
	text     string
	attrs    map[string]any
	marks    crdt.Attributes
	children []mdNode
}

func editorElement(node mdNode) *crdt.YXmlElement {
	elem := crdt.NewYXmlElement(node.name)
	for key, val := range node.attrs {
		elem.SetAttributeValue(nil, key, val)
	}
	index := 0
	for i := 0; i < len(node.children); index++ {
		child := node.children[i]
		if child.name != "text" {
			elem.InsertElement(nil, index, editorElement(child))
			i++
			continue
		}
		txt := crdt.NewYXmlText()
		var delta []crdt.Delta
		for ; i < len(node.children) && node.children[i].name == "text"; i++ {
			run := node.children[i]
			if run.text != "" {
				delta = append(delta, crdt.Delta{Op: crdt.DeltaOpInsert, Insert: run.text, Attributes: run.marks})
			}
		}
		txt.ApplyDelta(nil, delta)
		elem.InsertText(nil, index, txt)
	}
	return elem
}

func readEditor(fragment *crdt.YXmlFragment, depth int) ([]mdNode, error) {
	if depth > 256 {
		return nil, errors.New("document XML is nested too deeply to export")
	}
	var nodes []mdNode
	for _, child := range fragment.Children() {
		switch child := child.(type) {
		case *crdt.YXmlElement:
			children, err := readEditor(&child.YXmlFragment, depth+1)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, mdNode{name: child.NodeName, attrs: child.GetAttributeValues(), children: children})
		case *crdt.YXmlFragment:
			children, err := readEditor(child, depth+1)
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, mdNode{children: children})
		case *crdt.YXmlText:
			var runs []mdNode
			for _, delta := range child.ToDelta() {
				if value, ok := delta.Insert.(string); ok {
					runs = append(runs, mdNode{name: "text", text: value, marks: delta.Attributes})
				}
			}
			if depth == 0 {
				// Keep one projected block per top-level XML child, even for
				// a client that inserted raw text into the fragment.
				nodes = append(nodes, mdNode{name: "paragraph", children: runs})
			} else {
				nodes = append(nodes, runs...)
			}
		}
	}
	return nodes, nil
}

const rawMarkdownLanguage = "agentdrop-raw-markdown"

func parseMarkdown(md string) []mdNode {
	source := []byte(strings.ReplaceAll(strings.ReplaceAll(md, "\r\n", "\n"), "\r", "\n"))
	return parseBlocks(markdownParser.Parse(text.NewReader(source)), source)
}

func parseBlocks(parent ast.Node, source []byte) []mdNode {
	var nodes []mdNode
	for child := parent.FirstChild(); child != nil; child = child.NextSibling() {
		if node, ok := parseBlock(child, source); ok {
			nodes = append(nodes, node)
		}
	}
	return nodes
}

func parseBlock(block ast.Node, source []byte) (mdNode, bool) {
	switch b := block.(type) {
	case *ast.Paragraph, *ast.TextBlock:
		inlines := parseInline(block, source, nil)
		if len(inlines) == 1 && inlines[0].name == "image" {
			return inlines[0], true
		}
		return mdNode{name: "paragraph", children: inlines}, true
	case *ast.Heading:
		return mdNode{name: "heading", attrs: map[string]any{"level": b.Level}, children: parseInline(b, source, nil)}, true
	case *ast.Blockquote:
		return mdNode{name: "blockquote", children: parseBlocks(b, source)}, true
	case *ast.List:
		return parseList(b, source), true
	case *ast.ThematicBreak:
		return mdNode{name: "horizontalRule"}, true
	case *ast.CodeBlock:
		return codeBlock(sourceLines(b, source), ""), true
	case *ast.FencedCodeBlock:
		return codeBlock(sourceLines(b, source), string(b.Language(source))), true
	case *ast.HTMLBlock:
		raw := sourceLines(b, source)
		if b.HasClosure() {
			raw += string(b.ClosureLine.Value(source))
		}
		return codeBlock(raw, rawMarkdownLanguage), true
	case *gfm.Table:
		return parseTable(b, source), true
	default:
		// Link reference definitions are resolved by Goldmark in inline links.
		return mdNode{}, false
	}
}

func sourceLines(block ast.Node, source []byte) string {
	var out strings.Builder
	lines := block.Lines()
	for i := 0; i < lines.Len(); i++ {
		line := lines.At(i)
		out.Write(line.Value(source))
	}
	return out.String()
}

func codeBlock(body, language string) mdNode {
	node := mdNode{name: "codeBlock", children: []mdNode{{name: "text", text: strings.TrimSuffix(body, "\n")}}}
	if language != "" {
		node.attrs = map[string]any{"language": language}
	}
	return node
}

func parseList(list *ast.List, source []byte) mdNode {
	node := mdNode{name: "bulletList"}
	if list.IsOrdered() {
		node.name = "orderedList"
		node.attrs = map[string]any{"start": list.Start}
	}
	for item := list.FirstChild(); item != nil; item = item.NextSibling() {
		entry := mdNode{name: "listItem", children: parseBlocks(item, source)}
		if para := item.FirstChild(); para != nil {
			if check, ok := para.FirstChild().(*gfm.TaskCheckBox); ok && !list.IsOrdered() {
				entry.name = "taskItem"
				entry.attrs = map[string]any{"checked": check.IsChecked}
			}
		}
		if len(entry.children) == 0 || entry.children[0].name != "paragraph" {
			entry.children = append([]mdNode{{name: "paragraph"}}, entry.children...)
		}
		node.children = append(node.children, entry)
	}
	return splitTaskList(node)
}

func splitTaskList(node mdNode) mdNode {
	// A ProseMirror taskList can only contain taskItems. Mixed Markdown lists
	// remain one block, with checkbox text in the otherwise ordinary items.
	if node.name != "bulletList" || len(node.children) == 0 {
		return node
	}
	allTasks := true
	for _, item := range node.children {
		allTasks = allTasks && item.name == "taskItem"
	}
	if allTasks {
		node.name = "taskList"
		return node
	}
	for i, item := range node.children {
		if item.name == "taskItem" {
			label := "[ ] "
			if item.attrs["checked"] == true {
				label = "[x] "
			}
			item.name, item.attrs = "listItem", nil
			item.children[0].children = append([]mdNode{{name: "text", text: label}}, item.children[0].children...)
			node.children[i] = item
		}
	}
	return node
}

func parseTable(table *gfm.Table, source []byte) mdNode {
	node := mdNode{name: "table"}
	for r := table.FirstChild(); r != nil; r = r.NextSibling() {
		row := mdNode{name: "tableRow"}
		for c := r.FirstChild(); c != nil; c = c.NextSibling() {
			cell := mdNode{name: "tableCell", children: []mdNode{{name: "paragraph", children: parseInline(c, source, nil)}}}
			if r.Kind() == gfm.KindTableHeader {
				cell.name = "tableHeader"
			}
			switch alignment := c.(*gfm.TableCell).Alignment; alignment {
			case gfm.AlignLeft, gfm.AlignCenter, gfm.AlignRight:
				cell.attrs = map[string]any{"align": alignment.String()}
			}
			row.children = append(row.children, cell)
		}
		node.children = append(node.children, row)
	}
	return node
}

func parseInline(parent ast.Node, source []byte, marks crdt.Attributes) []mdNode {
	var nodes []mdNode
	for child := parent.FirstChild(); child != nil; child = child.NextSibling() {
		switch n := child.(type) {
		case *ast.Text:
			b := n.Segment.Value(source)
			value := string(b)
			if !n.IsRaw() {
				value = decodeMarkdownText(b)
			}
			if n.SoftLineBreak() {
				value += "\n"
			}
			nodes = append(nodes, mdNode{name: "text", text: value, marks: marks})
			if n.HardLineBreak() {
				nodes = append(nodes, mdNode{name: "hardBreak"})
			}
		case *ast.String:
			nodes = append(nodes, mdNode{name: "text", text: string(n.Value), marks: marks})
		case *ast.Emphasis:
			mark := "italic"
			if n.Level == 2 {
				mark = "bold"
			}
			nodes = append(nodes, parseInline(n, source, withMark(marks, mark, map[string]any{}))...)
		case *gfm.Strikethrough:
			nodes = append(nodes, parseInline(n, source, withMark(marks, "strike", map[string]any{}))...)
		case *ast.CodeSpan:
			var code strings.Builder
			for t := n.FirstChild(); t != nil; t = t.NextSibling() {
				code.WriteString(strings.ReplaceAll(string(t.(*ast.Text).Segment.Value(source)), "\n", " "))
			}
			nodes = append(nodes, mdNode{name: "text", text: code.String(), marks: withMark(marks, "code", map[string]any{})})
		case *ast.Link:
			attrs := linkAttributes("href", n.Destination, n.Title)
			nodes = append(nodes, parseInline(n, source, withMark(marks, "link", attrs))...)
		case *ast.AutoLink:
			href := string(n.URL(source))
			if n.AutoLinkType == ast.AutoLinkEmail {
				href = "mailto:" + href
			}
			nodes = append(nodes, mdNode{name: "text", text: string(n.Label(source)), marks: withMark(marks, "link", map[string]any{"href": href})})
		case *ast.Image:
			attrs := linkAttributes("src", n.Destination, n.Title)
			attrs["alt"] = plainText(parseInline(n, source, nil))
			nodes = append(nodes, mdNode{name: "image", attrs: attrs})
		case *ast.RawHTML:
			var raw strings.Builder
			for i := 0; i < n.Segments.Len(); i++ {
				segment := n.Segments.At(i)
				raw.Write(segment.Value(source))
			}
			nodes = append(nodes, mdNode{name: "text", text: raw.String(), marks: marks})
		case *gfm.TaskCheckBox:
			// The containing list item owns the checkbox attribute.
		default:
			nodes = append(nodes, parseInline(n, source, marks)...)
		}
	}
	return nodes
}

func withMark(marks crdt.Attributes, key string, value any) crdt.Attributes {
	next := make(crdt.Attributes, len(marks)+1)
	for k, v := range marks {
		next[k] = v
	}
	next[key] = value
	return next
}

func linkAttributes(key string, destination, title []byte) map[string]any {
	attrs := map[string]any{key: decodeMarkdownText(destination)}
	if len(title) != 0 {
		attrs["title"] = decodeMarkdownText(title)
	}
	return attrs
}

func decodeMarkdownText(b []byte) string {
	if !bytes.ContainsAny(b, "\\&\x00") {
		return string(b)
	}
	// Goldmark distinguishes an escaped ampersand from an entity reference.
	// Decode its HTML escaping once to recover the editor's literal text.
	var out strings.Builder
	writer := bufio.NewWriterSize(&out, min(1024, len(b)))
	goldhtml.DefaultWriter.Write(writer, b)
	_ = writer.Flush()
	return html.UnescapeString(out.String())
}
