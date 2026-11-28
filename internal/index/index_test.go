package index

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	metadb "github.com/agentdrop/agentdrop/internal/db"
)

func TestSplitPassagesMarkdown(t *testing.T) {
	content := "intro\r\n\r\n# **One**\n" + strings.Repeat("one two three four five six seven eight nine ten\n", 105) +
		"\n```sh\n## not a heading\n```\n\nTwo\n---\nbody of two\n"
	passages := SplitPassages("Notes.MD", content)
	if len(passages) != 5 {
		t.Fatalf("got %d passages, want intro, three chunks of One, and Two", len(passages))
	}
	if got := passages[0]; got != (Passage{Text: "intro", StartLine: 1, EndLine: 1}) {
		t.Fatalf("intro = %+v", got)
	}
	for _, p := range passages[1:4] {
		if p.Heading != "One" || p.EndLine >= 114 || strings.Contains(p.Text, "body of two") {
			t.Fatalf("chunk crossed a heading: %+v", p)
		}
	}
	first, second := passages[1], passages[2]
	if first.StartLine != 3 || len(estimateTokens(first.Text)) < 400 || len(estimateTokens(first.Text)) > 600 ||
		first.EndLine-second.StartLine+1 < 7 || first.EndLine-second.StartLine+1 > 9 {
		t.Fatalf("unexpected chunk size or overlap: first %d–%d, second %d–%d", first.StartLine, first.EndLine, second.StartLine, second.EndLine)
	}
	if !strings.Contains(passages[3].Text, "## not a heading") {
		t.Fatal("lost the fenced code")
	}
	if got := passages[4]; got != (Passage{Heading: "Two", Text: "Two\n---\nbody of two", StartLine: 114, EndLine: 116}) {
		t.Fatalf("setext section = %+v", got)
	}
	if got := SplitPassages("empty.md", "# Start\nbody\n#\nafter\n"); len(got) != 2 || got[1].Heading != "" || got[1].StartLine != 3 {
		t.Fatalf("empty ATX heading = %+v", got)
	}
}

func TestSplitPassagesCodeAndText(t *testing.T) {
	goSource := "package app\n\n// First does work.\nfunc First() {\n//line other.go:900\n\tif true {}\n}\n\nfunc Second() {}\n"
	got := SplitPassages("app.go", goSource)
	if len(got) != 3 || got[1].Heading != "First" || got[1].StartLine != 3 || got[1].EndLine != 7 ||
		!strings.Contains(got[1].Text, "\n\tif true {}\n") || got[2].Heading != "Second" || got[2].StartLine != 9 {
		t.Fatalf("Go declarations = %+v", got)
	}
	for _, input := range []string{"\ufeff\r  let x = 1;\r  return x;\n", "\n  let x = 1;\n  return x;\n"} {
		got := SplitPassages("test.js", input)
		if len(got) != 1 || got[0] != (Passage{Text: "  let x = 1;\n  return x;", StartLine: 2, EndLine: 3}) {
			t.Fatalf("source layout = %+v", got)
		}
	}
	got = SplitPassages("single.txt", strings.Repeat("文", 900))
	if len(got) != 2 || !utf8.ValidString(got[0].Text) || !utf8.ValidString(got[1].Text) ||
		got[1].StartLine != 1 || got[1].EndLine != 1 || utf8.RuneCountInString(got[0].Text) != 500 || utf8.RuneCountInString(got[1].Text) != 475 {
		t.Fatalf("unexpected single-line split, got %d passages", len(got))
	}
	for _, content := range []string{"", "\r\n \t\r\n", "foo\x00bar", "\xff"} {
		if got := SplitPassages("text.txt", content); len(got) != 0 {
			t.Errorf("got passages for %q: %+v", content, got)
		}
	}
}

func TestSplitPassagesDelimited(t *testing.T) {
	tests := []struct {
		path, text string
		want       Passage
	}{
		{"records.csv", "\ufeff\nName,Note\r\nAda,\"math, then\r\ncode\"\r\n\r\nGrace,compiler", Passage{
			Heading: "Name, Note", StartLine: 2, EndLine: 6, Text: "Name,Note\nName: Ada, Note: math, then\ncode\n\nName: Grace, Note: compiler",
		}},
		{"records.TSV", "Name\tRole\nAda\tauthor\n", Passage{
			Heading: "Name, Role", StartLine: 1, EndLine: 2, Text: "Name\tRole\nName: Ada, Role: author",
		}},
		{"header.csv", "\"First\nName\",Role", Passage{
			Heading: "First Name, Role", StartLine: 1, EndLine: 2, Text: "\"First\nName\",Role",
		}},
		{"malformed.csv", "Name,Role\n\"broken", Passage{
			StartLine: 1, EndLine: 2, Text: "Name,Role\n\"broken",
		}},
	}
	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			got := SplitPassages(test.path, test.text)
			if len(got) != 1 || got[0] != test.want {
				t.Fatalf("SplitPassages = %+v, want %+v", got, test.want)
			}
		})
	}
	var table strings.Builder
	table.WriteString("Name,Role\n")
	for i := 2; i <= 180; i++ {
		fmt.Fprintf(&table, "row%d,\"author\ncontinued\"\n", i)
	}
	groups := SplitPassages("table.csv", table.String())
	if len(groups) < 2 || groups[len(groups)-1].EndLine != 359 {
		t.Fatalf("expected multiple row groups reaching line 359, got %d", len(groups))
	}
	for _, group := range groups[1:] {
		if group.Heading != "Name, Role" || group.StartLine%2 != 0 || group.EndLine%2 != 1 ||
			!strings.HasPrefix(group.Text, fmt.Sprintf("Name: row%d, Role: author\ncontinued", group.StartLine/2+1)) {
			t.Fatalf("row group lost header or alignment at line %d", group.StartLine)
		}
	}
}

func TestKeywordSearch(t *testing.T) {
	db := openTestMeta(t)
	for _, folder := range []string{"readable", "private", "removed"} {
		addTestFolder(t, db, folder)
	}
	addTestFile(t, db, "guide", "readable", "guide.md", "v1", "# Setup\r\n\r\ninstalling works.\n\n# Other\nno match here", nil)
	addTestFile(t, db, "sheet", "readable", "users.csv", "v1", "Name,Note\nAlice,\"line one\ninstalling\"\n", nil)
	addTestFile(t, db, "hidden", "private", "secret.md", "v1", "# Secret\ninstalling", nil)
	addTestFile(t, db, "deleted-folder", "removed", "deleted.md", "v1", "installing", nil)
	addTestFile(t, db, "deleted-file", "readable", "gone.md", "v1", "installing", nil)
	addTestFile(t, db, "stale", "readable", "stale.md", "v1", "installing", nil)
	execTestSQL(t, db, `UPDATE folders SET deleted_at = 1 WHERE id = 'removed'`)
	execTestSQL(t, db, `UPDATE files SET deleted_at = 1 WHERE id = 'deleted-file'`)
	execTestSQL(t, db, `UPDATE files SET head_version = 'v2' WHERE id = 'stale'`)

	allowed := []string{"readable", "removed", "readable') OR 1=1 --"}
	hits := testKeyword(t, db, `"install?*"`, allowed, 10)
	if len(hits) != 2 || hits[0].Score < hits[1].Score {
		t.Fatalf("expected two ranked keyword hits, got %+v", hits)
	}
	for _, hit := range hits {
		if hit.Line != 3 || hit.Match != "installing" || !strings.Contains(hit.Snippet, hit.Match) || hit.Score <= 0 {
			t.Fatalf("unexpected keyword hit: %+v", hit)
		}
		if hit.FileID == "guide" && (hit.Heading != "Setup" || hit.Path != "guide.md") {
			t.Fatalf("unexpected markdown metadata: %+v", hit)
		}
	}
	if got := testKeyword(t, db, "install", allowed, 1); len(got) != 1 || got[0] != hits[0] {
		t.Fatalf("limit 1 = %+v", got)
	}
	if got := testKeyword(t, db, "install", []string{"readable", "private"}, 0); len(got) != 3 {
		t.Fatalf("both allowed folders = %+v", got)
	}
	for _, query := range []string{"install", ""} {
		if got := testKeyword(t, db, query, nil, 10); len(got) != 0 {
			t.Fatalf("nil allowlist returned %+v", got)
		}
	}
	for _, query := range []string{`" - *`, "install missing"} {
		if got := testKeyword(t, db, query, allowed, 10); len(got) != 0 {
			t.Fatalf("query %q returned %+v", query, got)
		}
	}
	addTestFile(t, db, "empty", "readable", "empty.bin", "v1", "\x00", nil)
	if got := testKeyword(t, db, "empty", allowed, 10); len(got) != 1 || got[0].FileID != "empty" || got[0].Match != "empty" {
		t.Fatalf("filename-only hit = %+v", got)
	}
}

func TestIndexFileReplacementAndRollback(t *testing.T) {
	db := openTestMeta(t)
	addTestFolder(t, db, "folder")
	addTestFile(t, db, "file", "folder", "guide.md", "v1", "# First\nbefore", nil)
	execTestSQL(t, db, `INSERT INTO index_queue(file_id, version_id, folder_id, created_at) VALUES ('file', 'v1', 'folder', 0), ('file', 'v2', 'folder', 0)`)
	ctx := t.Context()
	allow := []string{"folder"}
	content := "# Primary\nafter\n# Other\nsecond passage"
	execTestSQL(t, db, `CREATE TRIGGER block_second BEFORE INSERT ON passages WHEN NEW.ord = 1 BEGIN SELECT RAISE(ABORT, 'test rollback'); END`)
	if err := IndexFile(ctx, db, "file", "v1", "folder", "", "", content, ""); err == nil || !strings.Contains(err.Error(), "test rollback") {
		t.Fatalf("expected SQL failure, got %v", err)
	}
	if got := testKeyword(t, db, "before", allow, 10); len(got) != 1 {
		t.Fatalf("failed transaction removed the existing index: %+v", got)
	}
	if got := testKeyword(t, db, "after", allow, 10); len(got) != 0 {
		t.Fatalf("failed transaction published a partial index: %+v", got)
	}
	assertTestCount(t, db, `SELECT count(*) FROM index_queue`, 2)
	execTestSQL(t, db, `DROP TRIGGER block_second`)
	failed := errors.New("embed failed")
	var calls int
	embed := testEmbedder{func(_ context.Context, _ string) ([]float32, error) {
		calls++
		if calls == 2 {
			return nil, failed
		}
		return []float32{1}, nil
	}}
	if err := IndexFile(ctx, db, "file", "v1", "folder", "", "", content, "", embed); !errors.Is(err, failed) {
		t.Fatalf("expected embedding error, got %v", err)
	}
	assertTestCount(t, db, `SELECT count(*) FROM index_queue`, 2)
	vector := []float32{1.5, -2}
	for range 2 {
		if err := IndexFile(ctx, db, "file", "v1", "folder", "", "", content, "", fixedTestEmbedder(vector)); err != nil {
			t.Fatal(err)
		}
	}
	assertTestCount(t, db, `SELECT count(*) FROM passages`, 2)
	assertTestCount(t, db, `SELECT count(*) FROM fts`, 2)
	assertTestCount(t, db, `SELECT count(*) FROM index_queue WHERE version_id = 'v2'`, 1)
	assertTestCount(t, db, `SELECT count(*) FROM index_queue WHERE version_id = 'v1'`, 0)
	if got := testKeyword(t, db, "before", allow, 10); len(got) != 0 {
		t.Fatalf("reindex retained a replaced keyword: %+v", got)
	}
	var model, typ string
	var blob []byte
	err := db.QueryRow(`SELECT model, typeof(embedding), embedding FROM passages WHERE ord = 0`).Scan(&model, &typ, &blob)
	if err != nil || model != "fake-model" || typ != "blob" || !bytes.Equal(blob, []byte{0, 0, 0xc0, 0x3f, 0, 0, 0, 0xc0}) {
		t.Fatalf("stored embedding = %q, %q, %x, %v", model, typ, blob, err)
	}
	if got := testKeyword(t, db, "primary", allow, 10); len(got) != 1 || got[0].Heading != "Primary" || got[0].Line != 1 {
		t.Fatalf("reindexed Markdown heading = %+v", got)
	}
}

func TestIndexFileConcurrentHeadChange(t *testing.T) {
	db := openTestMeta(t)
	addTestFolder(t, db, "folder")
	addTestFile(t, db, "file", "folder", "guide.txt", "v1", "before", nil)
	ctx := t.Context()
	changeHead := testEmbedder{func(ctx context.Context, _ string) ([]float32, error) {
		execTestSQL(t, db, `UPDATE files SET head_version = 'v2' WHERE id = 'file'`)
		if err := IndexFile(ctx, db, "file", "v2", "folder", "", "", "fresh", ""); err != nil {
			return nil, err
		}
		return []float32{1}, nil
	}}
	if err := IndexFile(ctx, db, "file", "v1", "folder", "", "", "stale", "", changeHead); err != nil {
		t.Fatal(err)
	}
	if got := testKeyword(t, db, "fresh", []string{"folder"}, 10); len(got) != 1 {
		t.Fatalf("stale job replaced the new head: %+v", got)
	}
	assertTestCount(t, db, `SELECT count(*) FROM passages WHERE version_id = 'v1'`, 0)
}

func TestSearchHybridAndSemantic(t *testing.T) {
	db := openTestMeta(t)
	addTestFolder(t, db, "readable")
	addTestFolder(t, db, "private")
	addTestFile(t, db, "both", "readable", "both.md", "v1", "# Context\n\norbit has a match", fixedTestEmbedder([]float32{4, 0}))
	addTestFile(t, db, "vector", "readable", "vector.txt", "v1", "different wording", fixedTestEmbedder([]float32{1, 1}))
	addTestFile(t, db, "opposite", "readable", "opposite.txt", "v1", "away", fixedTestEmbedder([]float32{-1, 0}))
	addTestFile(t, db, "keyword", "readable", "keyword.txt", "v1", "orbit orbit orbit", nil)
	addTestFile(t, db, "hidden", "private", "hidden.txt", "v1", "orbit", fixedTestEmbedder([]float32{1, 0}))
	addTestFile(t, db, "wrong-dim", "readable", "wrong.txt", "v1", "dimension", fixedTestEmbedder([]float32{1, 0, 0}))
	addTestFile(t, db, "invalid", "readable", "invalid.txt", "v1", "invalid", nil)
	for _, blob := range []any{make([]byte, 8), encodeVector([]float32{float32(math.NaN()), 1}), []byte{1, 2, 3}, "12345678"} {
		execTestSQL(t, db, `INSERT INTO passages(file_id, version_id, folder_id, ord, text, embedding) VALUES ('invalid', 'v1', 'readable', 1, 'invalid', ?)`, blob)
	}
	allow := []string{"readable"}
	vector := []float32{10, 0}
	keyword := testKeyword(t, db, "orbit", allow, 10)
	if len(keyword) != 2 || keyword[0].FileID != "keyword" || keyword[1].FileID != "both" {
		t.Fatalf("keyword ordering = %+v", keyword)
	}
	semantic := testSearch(t, db, "ignored", vector, allow, "semantic", 10)
	if len(semantic) != 3 || semantic[0].FileID != "both" || semantic[0].Score != 1 || semantic[0].Line != 1 ||
		semantic[0].Match != "" || semantic[0].Heading != "Context" ||
		semantic[1].FileID != "vector" || math.Abs(semantic[1].Score-1/math.Sqrt2) > 1e-12 ||
		semantic[2].FileID != "opposite" || semantic[2].Score != -1 {
		t.Fatalf("unexpected cosine results: %+v", semantic)
	}
	got := testSearch(t, db, "orbit", vector, allow, "hybrid", 3)
	if len(got) != 3 || got[0].FileID != "both" || got[0].Line != 3 || got[0].Match != "orbit" ||
		math.Abs(got[0].Score-(1.0/62+1.0/61)) > 1e-12 || got[1].FileID != "keyword" || got[2].FileID != "vector" {
		t.Fatalf("unexpected reciprocal rank fusion: %+v", got)
	}
	if limited := testSearch(t, db, "orbit", vector, allow, "hybrid", 1); !slices.Equal(limited, got[:1]) {
		t.Fatalf("hybrid result with limit 1 = %+v", limited)
	}
	if noVector := testSearch(t, db, "orbit", nil, allow, "", 10); !slices.Equal(noVector, keyword) {
		t.Fatalf("hybrid with no embeddings = %+v", noVector)
	}
	if keywordMode := testSearch(t, db, "orbit", vector, allow, "keyword", 10); !slices.Equal(keywordMode, keyword) {
		t.Fatalf("keyword mode = %+v", keywordMode)
	}
	if noVector := testSearch(t, db, "orbit", nil, allow, "semantic", 10); len(noVector) != 0 {
		t.Fatalf("semantic with no embeddings = %+v", noVector)
	}
	for _, mode := range []string{"keyword", "semantic", "hybrid"} {
		if noAccess := testSearch(t, db, "orbit", vector, []string{}, mode, 10); len(noAccess) != 0 {
			t.Fatalf("%s with empty allowlist = %+v", mode, noAccess)
		}
	}
	if _, err := SearchHybrid(t.Context(), db, "orbit", []float32{0, 0}, allow, "semantic", 1); err == nil {
		t.Fatal("zero query vector did not produce an error")
	}
	if _, err := SearchHybrid(t.Context(), db, "orbit", vector, allow, "invalid", 1); err == nil {
		t.Fatal("unknown search mode did not produce an error")
	}
}

func TestHTTPEmbedders(t *testing.T) {
	ctx := t.Context()
	t.Run("Ollama defaults", func(t *testing.T) {
		client := responseClient(t, "http://127.0.0.1:11434/api/embeddings", "",
			map[string]string{"model": "nomic-embed-text", "prompt": "sample"}, 200, `{"embedding":[1.25,-2]}`)
		embedder := OllamaEmbedder{Client: client}
		vector, err := embedder.Embed(ctx, "sample")
		if err != nil || !slices.Equal(vector, []float32{1.25, -2}) {
			t.Fatalf("Ollama embedding = %v, %v", vector, err)
		}
	})
	for _, baseURL := range []string{"http://fixture.local/", "http://fixture.local/v1/", "http://fixture.local/v1/embeddings"} {
		t.Run(baseURL, func(t *testing.T) {
			client := responseClient(t, "http://fixture.local/v1/embeddings", "Bearer test-key",
				map[string]string{"model": "custom", "input": "sample", "encoding_format": "float"}, 200, `{"data":[{"index":0,"embedding":[0.5,0.25]}]}`)
			embedder := APIEmbedder{BaseURL: baseURL, Model: "custom", APIKey: "test-key", Client: client}
			vector, err := embedder.Embed(ctx, "sample")
			if err != nil || embedder.ModelID() != "custom" || !slices.Equal(vector, []float32{0.5, 0.25}) {
				t.Fatalf("API embedding = %v, %v", vector, err)
			}
		})
	}
	for _, test := range []struct {
		status int
		body   string
		want   string
	}{{429, "rate limited", "HTTP 429"}, {200, "{", "decode embedding response"}, {200, `{"data":[]}`, "valid embedding"}} {
		client := responseClient(t, "https://api.openai.com/v1/embeddings", "",
			map[string]string{"model": "text-embedding-3-small", "input": "sample", "encoding_format": "float"}, test.status, test.body)
		if _, err := (APIEmbedder{Client: client}).Embed(ctx, "sample"); err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("API error = %v, want %q", err, test.want)
		}
	}
	t.Run("context cancellation", func(t *testing.T) {
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		client := &http.Client{Transport: testTransport(func(req *http.Request) (*http.Response, error) {
			return nil, req.Context().Err()
		})}
		if _, err := (OllamaEmbedder{Client: client}).Embed(canceled, "sample"); !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled embedding returned %v", err)
		}
	})
}

func openTestMeta(t *testing.T) *sql.DB {
	t.Helper()
	db, err := metadb.OpenMetaDB(filepath.Join(t.TempDir(), "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func execTestSQL(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.ExecContext(t.Context(), query, args...); err != nil {
		t.Fatalf("exec %s: %v", query, err)
	}
}

func assertTestCount(t *testing.T, db *sql.DB, query string, want int) {
	t.Helper()
	var count int
	if err := db.QueryRowContext(t.Context(), query).Scan(&count); err != nil || count != want {
		t.Fatalf("%s = %d, %v, want %d", query, count, err, want)
	}
}

func addTestFolder(t *testing.T, db *sql.DB, id string) {
	t.Helper()
	execTestSQL(t, db, `INSERT INTO folders(id, name, owner_id, hlc) VALUES (?, ?, 'owner', 0)`, id, id)
}

func addTestFile(t *testing.T, db *sql.DB, id, folderID, path, versionID, content string, embedder Embedder) {
	t.Helper()
	execTestSQL(t, db, `INSERT INTO files(id, folder_id, path, kind, owner_id, head_version, hlc) VALUES (?, ?, ?, 'text', 'owner', ?, 0)`, id, folderID, path, versionID)
	if err := IndexFile(t.Context(), db, id, versionID, folderID, path, filepath.Base(path), content, "", embedder); err != nil {
		t.Fatal(err)
	}
}

func testKeyword(t *testing.T, db *sql.DB, query string, allow []string, limit int) []SearchHit {
	t.Helper()
	hits, err := SearchKeyword(t.Context(), db, query, allow, limit)
	if err != nil {
		t.Fatal(err)
	}
	return hits
}

func testSearch(t *testing.T, db *sql.DB, query string, vec []float32, allow []string, mode string, limit int) []SearchHit {
	t.Helper()
	hits, err := SearchHybrid(t.Context(), db, query, vec, allow, mode, limit)
	if err != nil {
		t.Fatal(err)
	}
	return hits
}

type testEmbedder struct {
	embed func(context.Context, string) ([]float32, error)
}

func (e testEmbedder) ModelID() string { return "fake-model" }

func (e testEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	return e.embed(ctx, text)
}

func fixedTestEmbedder(vector []float32) testEmbedder {
	return testEmbedder{func(context.Context, string) ([]float32, error) { return vector, nil }}
}

type testTransport func(*http.Request) (*http.Response, error)

func (f testTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func responseClient(t *testing.T, url, auth string, payload map[string]string, status int, body string) *http.Client {
	t.Helper()
	return &http.Client{Transport: testTransport(func(req *http.Request) (*http.Response, error) {
		defer req.Body.Close()
		var got map[string]string
		if err := json.NewDecoder(req.Body).Decode(&got); err != nil {
			return nil, err
		}
		if req.Method != http.MethodPost || req.URL.String() != url || req.Header.Get("Content-Type") != "application/json" ||
			req.Header.Get("Authorization") != auth || !reflect.DeepEqual(got, payload) {
			t.Errorf("unexpected embedding request: method=%s URL=%s headers=%v payload=%v", req.Method, req.URL, req.Header, got)
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})}
}
