package ydoc

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

func renderBlocks(nodes []mdNode) []string {
	out := make([]string, len(nodes))
	for i, node := range nodes {
		out[i] = renderBlock(node)
	}
	return out
}

func renderBlock(node mdNode) string {
	switch node.name {
	case "paragraph":
		return protectParagraph(renderInline(node.children, 0))
	case "heading":
		level := max(1, min(6, intAttr(node, "level", 1)))
		return strings.Repeat("#", level) + " " + oneLine(renderInline(node.children, 0))
	case "blockquote":
		lines := strings.Split(strings.Join(renderBlocks(node.children), "\n\n"), "\n")
		for i, line := range lines {
			lines[i] = ">"
			if line != "" {
				lines[i] += " " + line
			}
		}
		return strings.Join(lines, "\n")
	case "codeBlock":
		body, language := plainText(node.children), strAttr(node.attrs, "language")
		if language == rawMarkdownLanguage {
			return body
		}
		fence := strings.Repeat("`", max(3, longestRun(body, '`')+1))
		if strings.ContainsRune(language, '`') {
			fence = strings.Repeat("~", max(3, longestRun(body, '~')+1))
		}
		if body != "" {
			body += "\n"
		}
		return fence + oneLine(language) + "\n" + body + fence
	case "horizontalRule":
		return "---"
	case "orderedList", "bulletList", "taskList":
		return renderList(node)
	case "image":
		return renderImage(node)
	case "table":
		return renderTable(node)
	default:
		return strings.Join(renderBlocks(node.children), "\n\n")
	}
}

func renderList(node mdNode) string {
	start := intAttr(node, "start", 1)
	var items []string
	for i, item := range node.children {
		marker := "- "
		if node.name == "orderedList" {
			marker = strconv.Itoa(start+i) + ". "
		}
		content := renderBlocks(item.children)
		var body strings.Builder
		for j, block := range content {
			if j > 0 {
				body.WriteByte('\n')
				switch item.children[j].name {
				case "bulletList", "orderedList", "taskList":
				default:
					body.WriteByte('\n')
				}
			}
			body.WriteString(block)
		}
		lines := strings.Split(body.String(), "\n")
		if item.name == "taskItem" {
			check := "[ ] "
			if item.attrs["checked"] == true {
				check = "[x] "
			}
			lines[0] = check + lines[0]
		}
		indent := strings.Repeat(" ", len(marker))
		lines[0] = strings.TrimRight(marker+lines[0], " ")
		for j := 1; j < len(lines); j++ {
			if lines[j] != "" {
				lines[j] = indent + lines[j]
			}
		}
		items = append(items, strings.Join(lines, "\n"))
	}
	return strings.Join(items, "\n")
}

func renderTable(node mdNode) string {
	var rows []string
	width := 0
	for _, row := range node.children {
		width = max(width, len(row.children))
	}
	if width == 0 {
		return ""
	}
	for i, row := range node.children {
		cells := make([]string, width)
		for j, cell := range row.children {
			value := strings.Join(renderBlocks(cell.children), " ")
			cells[j] = strings.ReplaceAll(oneLine(value), "|", "\\|")
		}
		rows = append(rows, "| "+strings.Join(cells, " | ")+" |")
		if i == 0 {
			for j := range cells {
				align := ""
				if j < len(row.children) {
					align = strAttr(row.children[j].attrs, "align")
				}
				switch align {
				case "left":
					cells[j] = ":---"
				case "center":
					cells[j] = ":---:"
				case "right":
					cells[j] = "---:"
				default:
					cells[j] = "---"
				}
			}
			rows = append(rows, "| "+strings.Join(cells, " | ")+" |")
		}
	}
	return strings.Join(rows, "\n")
}

var markdownMarks = [...]string{"link", "bold", "italic", "strike", "code"}
var literalText = strings.NewReplacer(
	"\\", "\\\\", "*", "\\*", "_", "\\_", "[", "\\[", "]", "\\]",
	"<", "\\<", ">", "\\>", "~", "\\~", "`", "\\`",
)
var markdownEntity = regexp.MustCompile("&(?:#[xX][0-9A-Fa-f]{1,6}|#[0-9]{1,7}|[A-Za-z][A-Za-z0-9]*);")

func escapeEntities(s string) string {
	if !strings.ContainsRune(s, '&') {
		return s
	}
	return markdownEntity.ReplaceAllString(s, "\\$0")
}

// Group adjoining runs with the same outer mark so nested formatting
// does not open and close the outer delimiters between each run.
func renderInline(nodes []mdNode, mark int) string {
	var out strings.Builder
	for i := 0; i < len(nodes); {
		n := nodes[i]
		if n.name != "text" {
			switch n.name {
			case "hardBreak":
				out.WriteString("\\\n")
			case "image":
				out.WriteString(renderImage(n))
			default:
				out.WriteString(renderInline(n.children, mark))
			}
			i++
			continue
		}
		if mark == len(markdownMarks) {
			out.WriteString(escapeEntities(literalText.Replace(n.text)))
			i++
			continue
		}
		key := markdownMarks[mark]
		value := markValue(n, key)
		j := i + 1
		for j < len(nodes) && nodes[j].name == "text" && reflect.DeepEqual(value, markValue(nodes[j], key)) {
			j++
		}
		group := nodes[i:j]
		if value == nil {
			out.WriteString(renderInline(group, mark+1))
		} else if key == "code" {
			out.WriteString(renderCodeSpan(plainText(group)))
		} else {
			inner := renderInline(group, mark+1)
			switch key {
			case "link":
				attrs, _ := value.(map[string]any)
				out.WriteString("[" + inner + "](" + renderTarget(attrs, "href") + ")")
			case "bold":
				out.WriteString(wrapMark(inner, "**"))
			case "italic":
				out.WriteString(wrapMark(inner, "*"))
			case "strike":
				out.WriteString(wrapMark(inner, "~~"))
			}
		}
		i = j
	}
	return out.String()
}

func markValue(node mdNode, key string) any {
	if value := node.marks[key]; value != nil {
		return value
	}
	// y-tiptap may append a hash to marks that can overlap their own type.
	for name, value := range node.marks {
		if strings.HasPrefix(name, key+"--") {
			return value
		}
	}
	return nil
}

func wrapMark(inner, delimiter string) string {
	body := strings.Trim(inner, " \t\n")
	if body == "" {
		return inner
	}
	start := len(inner) - len(strings.TrimLeft(inner, " \t\n"))
	return inner[:start] + delimiter + body + delimiter + inner[start+len(body):]
}

func renderCodeSpan(body string) string {
	if body == "" {
		return ""
	}
	fence := strings.Repeat("`", longestRun(body, '`')+1)
	body = oneLine(body)
	if strings.HasPrefix(body, "`") || strings.HasSuffix(body, "`") ||
		(strings.HasPrefix(body, " ") && strings.HasSuffix(body, " ") && strings.TrimSpace(body) != "") {
		body = " " + body + " "
	}
	return fence + body + fence
}

func renderImage(node mdNode) string {
	return "![" + escapeEntities(literalText.Replace(strAttr(node.attrs, "alt"))) + "](" + renderTarget(node.attrs, "src") + ")"
}

func renderTarget(attrs map[string]any, key string) string {
	destination := oneLine(strAttr(attrs, key))
	if strings.ContainsAny(destination, " \t<>") {
		destination = "<" + strings.NewReplacer("\\", "\\\\", "<", "\\<", ">", "\\>").Replace(destination) + ">"
	} else {
		destination = strings.NewReplacer("\\", "\\\\", "(", "\\(", ")", "\\)").Replace(destination)
	}
	destination = escapeEntities(destination)
	if title := oneLine(strAttr(attrs, "title")); title != "" {
		title = strings.NewReplacer("\\", "\\\\", "\"", "\\\"").Replace(title)
		destination += " \"" + escapeEntities(title) + "\""
	}
	return destination
}

func strAttr(attrs map[string]any, key string) string {
	value, _ := attrs[key].(string)
	return value
}

func intAttr(node mdNode, key string, fallback int) int {
	switch n := node.attrs[key].(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		if n >= 0 && n <= 999999999 && n == float64(int(n)) {
			return int(n)
		}
	case json.Number:
		if value, err := strconv.Atoi(string(n)); err == nil {
			return value
		}
	}
	return fallback
}

func plainText(nodes []mdNode) string {
	var out strings.Builder
	for _, node := range nodes {
		switch node.name {
		case "text":
			out.WriteString(node.text)
		case "hardBreak":
			out.WriteByte('\n')
		case "image":
			out.WriteString(strAttr(node.attrs, "alt"))
		default:
			out.WriteString(plainText(node.children))
		}
	}
	return out.String()
}

func oneLine(s string) string {
	return strings.ReplaceAll(s, "\n", " ")
}

func longestRun(s string, target byte) int {
	longest, current := 0, 0
	for i := 0; i < len(s); i++ {
		if s[i] == target {
			current++
			longest = max(longest, current)
		} else {
			current = 0
		}
	}
	return longest
}

func protectParagraph(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		trim := strings.TrimLeft(line, " \t")
		if trim == "" {
			continue
		}
		start := len(line) - len(trim)
		switch trim[0] {
		case '#':
			level := len(trim) - len(strings.TrimLeft(trim, "#"))
			if level <= 6 && (level == len(trim) || trim[level] == ' ' || trim[level] == '\t') {
				lines[i] = line[:start] + "\\" + trim
			}
		case '-', '+', '=':
			if len(trim) == 1 || trim[1] == ' ' || trim[1] == '\t' || strings.Trim(trim, string(trim[0])) == "" {
				lines[i] = line[:start] + "\\" + trim
			}
		default:
			digits := 0
			for digits < len(trim) && digits < 10 && trim[digits] >= '0' && trim[digits] <= '9' {
				digits++
			}
			if digits > 0 && digits <= 9 && digits < len(trim) &&
				(trim[digits] == '.' || trim[digits] == ')') &&
				(digits+1 == len(trim) || trim[digits+1] == ' ' || trim[digits+1] == '\t') {
				at := start + digits
				lines[i] = line[:at] + "\\" + line[at:]
			}
		}
	}
	return strings.Join(lines, "\n")
}
