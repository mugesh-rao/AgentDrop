package index

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

// SearchHit identifies a passage and its relevance. Higher scores rank first.
type SearchHit struct {
	FileID  string  `json:"file_id"`
	Path    string  `json:"path"`
	Line    int     `json:"line"`
	Snippet string  `json:"snippet"`
	Match   string  `json:"match"`
	Heading string  `json:"heading"`
	Score   float64 `json:"score"`
}

type hitKey struct {
	id      int64
	passage bool
}

type rankedHit struct {
	SearchHit
	key hitKey
}

const defaultLimit = 20

// SearchKeyword ranks literal query terms with FTS5 BM25. All terms must match.
// An empty allowlist returns no hits, and a nonpositive limit uses the default.
func SearchKeyword(ctx context.Context, db *sql.DB, query string, allowedFolderIDs []string, limit int) ([]SearchHit, error) {
	return SearchHybrid(ctx, db, query, nil, allowedFolderIDs, "keyword", limit)
}

// SearchHybrid supports keyword, semantic, and hybrid (the default) modes.
// Without a query vector, semantic mode returns no hits and hybrid uses BM25.
// Both searches restrict candidates to the explicitly allowed, active folders.
// Use the same embedding model for queryVec and the indexed passages.
func SearchHybrid(ctx context.Context, db *sql.DB, query string, queryVec []float32, allowedFolderIDs []string, mode string, limit int) ([]SearchHit, error) {
	switch mode {
	case "":
		mode = "hybrid"
	case "keyword", "semantic", "hybrid":
	default:
		return nil, fmt.Errorf("unknown search mode %q", mode)
	}
	if len(allowedFolderIDs) == 0 {
		return nil, nil
	}
	if limit <= 0 {
		limit = defaultLimit
	}
	folders, err := json.Marshal(allowedFolderIDs)
	if err != nil {
		return nil, fmt.Errorf("encode allowed folders: %w", err)
	}
	allowed := string(folders)
	if mode == "keyword" || (mode == "hybrid" && len(queryVec) == 0) {
		hits, err := searchKeyword(ctx, db, query, allowed, limit)
		return publicHits(hits), err
	}
	if len(queryVec) == 0 {
		return nil, nil
	}
	norm := vectorNorm(queryVec)
	if norm == 0 {
		return nil, fmt.Errorf("invalid query embedding vector")
	}
	if mode == "semantic" {
		hits, err := searchSemantic(ctx, db, queryVec, norm, allowed, limit)
		return publicHits(hits), err
	}

	// Both rankings must see the same passage IDs and file metadata.
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, fmt.Errorf("begin hybrid search: %w", err)
	}
	defer tx.Rollback()
	window := max(50, limit)
	keyword, err := searchKeyword(ctx, tx, query, allowed, window)
	if err != nil {
		return nil, err
	}
	semantic, err := searchSemantic(ctx, tx, queryVec, norm, allowed, window)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("finish hybrid search: %w", err)
	}
	return publicHits(fuseRanks(keyword, semantic, limit)), nil
}

var keywordTerm = regexp.MustCompile(`[\pL\pN\pM\p{Co}]+`)

func searchKeyword(ctx context.Context, db queryDB, query, allowed string, limit int) ([]rankedHit, error) {
	terms := keywordTerm.FindAllString(query, -1)
	if len(terms) == 0 {
		return nil, nil
	}
	for i, term := range terms {
		terms[i] = `"` + term + `"`
	}
	// Unique delimiters let us recover the exact matched text and its line
	// without confusing user content with SQLite's highlight markers.
	marker := rand.Text()
	open, close := marker+"[", marker+"]"
	rows, err := db.QueryContext(ctx, `
		SELECT fts.rowid, p.id IS NOT NULL, f.id, f.path,
		       coalesce(p.start_line, 1), coalesce(p.heading, fts.title, ''),
		       coalesce(highlight(fts, 2, ?1, ?2), ''), coalesce(highlight(fts, 1, ?1, ?2), ''),
		       coalesce(highlight(fts, 0, ?1, ?2), ''), -bm25(fts) AS score
		FROM fts
		JOIN files f ON f.id = fts.file_id AND f.folder_id = fts.folder_id
		JOIN folders d ON d.id = f.folder_id
		LEFT JOIN passages p ON p.id = fts.rowid AND p.file_id = fts.file_id
		                    AND p.version_id = fts.version_id AND p.folder_id = fts.folder_id AND p.text = fts.body
		WHERE fts MATCH ?3 AND f.folder_id IN (SELECT value FROM json_each(?4))
		  AND f.deleted_at IS NULL AND d.deleted_at IS NULL
		  AND (f.head_version IS NULL OR f.head_version = fts.version_id)
		ORDER BY score DESC, fts.rowid LIMIT ?5`, open, close, strings.Join(terms, " "), allowed, limit)
	if err != nil {
		return nil, fmt.Errorf("query keyword index: %w", err)
	}
	defer rows.Close()
	var hits []rankedHit
	for rows.Next() {
		var hit rankedHit
		var body, title, path string
		if err := rows.Scan(&hit.key.id, &hit.key.passage, &hit.FileID, &hit.Path, &hit.Line,
			&hit.Heading, &body, &title, &path, &hit.Score); err != nil {
			return nil, fmt.Errorf("read keyword hit: %w", err)
		}
		if text, match, offset := firstHighlight(body, open, close); match != "" {
			hit.Match = match
			hit.Line += strings.Count(text[:offset], "\n")
			hit.Snippet = preview(text, offset, offset+len(match))
		} else {
			for _, value := range []string{title, path} {
				if text, match, offset := firstHighlight(value, open, close); match != "" {
					hit.Match = match
					hit.Snippet = preview(text, offset, offset+len(match))
					break
				}
			}
			if hit.Match == "" {
				hit.Snippet = preview(body, 0, 0)
			}
		}
		hits = append(hits, hit)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read keyword hits: %w", err)
	}
	return hits, nil
}

func firstHighlight(highlighted, open, close string) (text, match string, offset int) {
	before, rest, found := strings.Cut(highlighted, open)
	match, after, closed := strings.Cut(rest, close)
	if !found || !closed {
		return highlighted, "", 0
	}
	after = strings.ReplaceAll(strings.ReplaceAll(after, open, ""), close, "")
	return before + match + after, match, len(before)
}

func searchSemantic(ctx context.Context, db queryDB, query []float32, norm float64, allowed string, limit int) ([]rankedHit, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT p.id, f.id, f.path, coalesce(p.start_line, 1), coalesce(p.heading, ''), p.text, p.embedding
		FROM passages p
		JOIN files f ON f.id = p.file_id AND f.folder_id = p.folder_id
		JOIN folders d ON d.id = f.folder_id
		WHERE f.folder_id IN (SELECT value FROM json_each(?))
		  AND typeof(p.embedding) = 'blob' AND length(p.embedding) = ?
		  AND f.deleted_at IS NULL AND d.deleted_at IS NULL
		  AND (f.head_version IS NULL OR f.head_version = p.version_id)`, allowed, len(query)*4)
	if err != nil {
		return nil, fmt.Errorf("query passage embeddings: %w", err)
	}
	defer rows.Close()
	var hits []rankedHit
	for rows.Next() {
		var hit rankedHit
		var text string
		var embedding []byte
		if err := rows.Scan(&hit.key.id, &hit.FileID, &hit.Path, &hit.Line, &hit.Heading, &text, &embedding); err != nil {
			return nil, fmt.Errorf("read passage embedding: %w", err)
		}
		score, valid := cosineSimilarity(query, norm, embedding)
		if !valid {
			continue
		}
		hit.key.passage = true
		hit.Score = score
		position := sort.Search(len(hits), func(i int) bool { return ranksBefore(hit, hits[i]) })
		if position == limit {
			continue
		}
		hit.Snippet = preview(text, 0, 0)
		if len(hits) == limit {
			hits = hits[:limit-1]
		}
		hits = slices.Insert(hits, position, hit)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read passage embeddings: %w", err)
	}
	return hits, nil
}

func cosineSimilarity(query []float32, queryNorm float64, blob []byte) (float64, bool) {
	if len(blob) != len(query)*4 {
		return 0, false
	}
	var dot, squares float64
	for i, q := range query {
		value := float64(math.Float32frombits(binary.LittleEndian.Uint32(blob[i*4:])))
		dot += float64(q) * value
		squares += value * value
	}
	if squares == 0 || math.IsNaN(squares) || math.IsInf(squares, 0) {
		return 0, false
	}
	score := dot / (queryNorm * math.Sqrt(squares))
	return max(-1, min(score, 1)), true
}

func preview(text string, matchStart, matchEnd int) string {
	start := matchStart
	for n := 0; start > 0 && n < 72; n++ {
		_, size := utf8.DecodeLastRuneInString(text[:start])
		start -= size
	}
	end := start
	for n := 0; end < len(text) && n < 200; n++ {
		_, size := utf8.DecodeRuneInString(text[end:])
		end += size
	}
	end = max(end, matchEnd)
	snippet := strings.TrimSpace(text[start:end])
	if start > 0 {
		snippet = "…" + snippet
	}
	if end < len(text) {
		snippet += "…"
	}
	return snippet
}

func ranksBefore(a, b rankedHit) bool {
	if a.Score != b.Score {
		return a.Score > b.Score
	}
	if a.key.id != b.key.id {
		return a.key.id < b.key.id
	}
	return a.key.passage && !b.key.passage
}

func fuseRanks(keyword, semantic []rankedHit, limit int) []rankedHit {
	const rrfConstant = 60
	fused := make(map[hitKey]rankedHit, len(keyword)+len(semantic))
	for _, ranking := range [][]rankedHit{keyword, semantic} {
		for i, hit := range ranking {
			entry, exists := fused[hit.key]
			if !exists {
				entry = hit
				entry.Score = 0
			}
			entry.Score += 1 / float64(rrfConstant+i+1)
			fused[hit.key] = entry
		}
	}
	hits := make([]rankedHit, 0, len(fused))
	for _, hit := range fused {
		hits = append(hits, hit)
	}
	sort.Slice(hits, func(i, j int) bool { return ranksBefore(hits[i], hits[j]) })
	return hits[:min(limit, len(hits))]
}

func publicHits(ranked []rankedHit) []SearchHit {
	if len(ranked) == 0 {
		return nil
	}
	hits := make([]SearchHit, len(ranked))
	for i, hit := range ranked {
		hits[i] = hit.SearchHit
	}
	return hits
}
