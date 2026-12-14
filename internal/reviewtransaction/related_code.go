package reviewtransaction

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
)

// MaxRelatedCodeBytes caps the related-code section of a reviewer context.
const MaxRelatedCodeBytes = 8 * 1024

const (
	relatedCodeTypeBudget      = 3 * 1024
	relatedCodeMaxSymbols      = 10
	relatedCodeMaxTypes        = 3
	relatedCodeTypeCandidates  = 24
	relatedCodeRefsPerSymbol   = 5
	relatedCodeRefsPerFile     = 2
	relatedCodeTypeLines       = 40
	relatedCodeLineBytes       = 160
	relatedCodeGitOutputBudget = 1 << 20
)

var (
	// A declaration line names what it defines. The Go forms come first because
	// a method receiver would otherwise hide the method name.
	relatedGoMethodDecl = regexp.MustCompile(`^\s*func\s+\([^)]*\)\s*([A-Za-z_]\w*)`)
	relatedKeywordDecl  = regexp.MustCompile(`^\s*(?:(?:export|default|pub(?:\([^)]*\))?|public|private|protected|internal|static|async|abstract|final|open|unsafe|extern)\s+)*(?:function|def|class|struct|interface|enum|trait|fn|func|type|record)\s+([A-Za-z_]\w*)`)
	relatedTypeToken    = regexp.MustCompile(`\b[A-Z][A-Za-z0-9_]*\b`)
	relatedHunkHeader   = regexp.MustCompile(`^@@ [^@]*@@ ?(.*)$`)

	// Names too generic to identify a caller by a word match.
	relatedSymbolStoplist = map[string]struct{}{
		"main": {}, "init": {}, "String": {}, "Error": {}, "Len": {}, "Less": {}, "Swap": {},
		"Get": {}, "Set": {}, "New": {}, "Run": {}, "Close": {}, "Open": {}, "Read": {}, "Write": {},
	}
)

// RelatedCode renders the bounded "related code" a reviewer cannot see in the
// patches: reference lines, in files the candidate did not change, to the
// declarations its hunks change, and the definition of every struct-like type
// its added lines use but whose definition the candidate did not touch.
//
// It reads only the immutable base tree through the inspector's isolated Git
// view, never the working tree, so it is a pure function of the frozen target:
// the same snapshot always yields the same bytes, in a fixed order, never more
// than MaxRelatedCodeBytes. It returns nil when nothing relates.
func (inspector *PreparedCandidateInspector) RelatedCode(ctx context.Context) ([]byte, error) {
	if inspector == nil || inspector.closed {
		return nil, errors.New("prepared candidate inspector is closed") // refusal:by-design operator-knowledge: provider code must retain and use its invocation-owned inspector before closing it
	}
	const cacheKey = "related\x00-1\x00"
	inspector.inspectionMu.Lock()
	cached, hit := inspector.inspectionCache[cacheKey]
	inspector.inspectionMu.Unlock()
	if hit {
		return bytes.Clone(cached), nil
	}

	frozen := inspector.frozen
	inDiff := make(map[string]struct{}, len(frozen.ChangedPathManifest))
	for _, entry := range frozen.ChangedPathManifest {
		inDiff[entry.Path] = struct{}{}
	}
	var scan relatedScan
	for index, entry := range frozen.ChangedPathManifest {
		if entry.Generated || entry.ModeOnly || isRelatedExcludedPath(entry.Path) || isRelatedTestPath(entry.Path) || !isRelatedCodePath(entry.Path) {
			continue
		}
		patch, err := inspector.Inspect(ctx, "patch", index, "")
		if errors.Is(err, ErrGitOutputLimit) {
			// An oversized patch is the budget refusal's business, never this
			// optional section's: no section, no error.
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		scan.addPatch(string(patch), entry.Status == CandidatePathAdded)
	}

	types, err := inspector.relatedTypeDefinitions(ctx, scan.typeCandidates(), inDiff)
	if err != nil {
		return nil, err
	}
	refs, err := inspector.relatedReferences(ctx, scan.symbols(), inDiff, MaxRelatedCodeBytes-len(types))
	if err != nil {
		return nil, err
	}
	section := append(append([]byte{}, refs...), types...)

	inspector.inspectionMu.Lock()
	if inspector.inspectionCache == nil {
		inspector.inspectionCache = make(map[string][]byte)
	}
	inspector.inspectionCache[cacheKey] = bytes.Clone(section)
	inspector.inspectionMu.Unlock()
	if len(section) == 0 {
		return nil, nil
	}
	return section, nil
}

// relatedScan collects, in first-seen order, the declarations a patch changes
// and the type-like names its added lines mention.
type relatedScan struct {
	changed     []string
	changedSeen map[string]struct{}
	addedOnly   map[string]bool
	tokens      []string
	tokenCount  map[string]int
}

func (scan *relatedScan) addChanged(symbol string, addedFile, removed bool) {
	if scan.changedSeen == nil {
		scan.changedSeen = map[string]struct{}{}
		scan.addedOnly = map[string]bool{}
	}
	if _, ok := scan.changedSeen[symbol]; !ok {
		scan.changedSeen[symbol] = struct{}{}
		scan.changed = append(scan.changed, symbol)
		scan.addedOnly[symbol] = addedFile
	}
	if !addedFile || removed {
		scan.addedOnly[symbol] = false
	}
}

// addPatch walks one unified diff. The enclosing declaration of a changed line
// is the nearest declaration above it: a declaration line seen in the hunk, or
// the one Git printed in the hunk header.
func (scan *relatedScan) addPatch(patch string, addedFile bool) {
	current := ""
	inHunk := false
	for _, line := range strings.Split(patch, "\n") {
		if header := relatedHunkHeader.FindStringSubmatch(line); header != nil {
			inHunk = true
			current = relatedDeclaredName(header[1])
			continue
		}
		if !inHunk || line == "" {
			continue
		}
		marker, content := line[0], line[1:]
		if marker != ' ' && marker != '+' && marker != '-' {
			continue
		}
		name := relatedDeclaredName(content)
		if name != "" {
			current = name
		}
		if marker == ' ' {
			continue
		}
		if name != "" {
			scan.addChanged(name, addedFile, marker == '-')
		} else if current != "" && strings.TrimSpace(content) != "" {
			scan.addChanged(current, addedFile, marker == '-')
		}
		if marker == '+' {
			for _, token := range relatedTypeToken.FindAllString(content, -1) {
				if scan.tokenCount == nil {
					scan.tokenCount = map[string]int{}
				}
				if scan.tokenCount[token] == 0 {
					scan.tokens = append(scan.tokens, token)
				}
				scan.tokenCount[token]++
			}
		}
	}
}

func relatedDeclaredName(text string) string {
	if match := relatedGoMethodDecl.FindStringSubmatch(text); match != nil {
		return match[1]
	}
	if match := relatedKeywordDecl.FindStringSubmatch(text); match != nil {
		return match[1]
	}
	return ""
}

func (scan *relatedScan) symbols() []string {
	var out []string
	for _, symbol := range scan.changed {
		if len(symbol) < 3 || scan.addedOnly[symbol] {
			continue
		}
		if _, skip := relatedSymbolStoplist[symbol]; skip {
			continue
		}
		out = append(out, symbol)
		if len(out) == relatedCodeMaxSymbols {
			break
		}
	}
	return out
}

// typeCandidates orders the type-like tokens by how often the added lines use
// them, ties broken by first appearance, so the order is a function of the
// patches alone.
func (scan *relatedScan) typeCandidates() []string {
	order := make(map[string]int, len(scan.tokens))
	for i, token := range scan.tokens {
		order[token] = i
	}
	candidates := append([]string(nil), scan.tokens...)
	sort.SliceStable(candidates, func(i, j int) bool {
		if scan.tokenCount[candidates[i]] != scan.tokenCount[candidates[j]] {
			return scan.tokenCount[candidates[i]] > scan.tokenCount[candidates[j]]
		}
		return order[candidates[i]] < order[candidates[j]]
	})
	if len(candidates) > relatedCodeTypeCandidates {
		candidates = candidates[:relatedCodeTypeCandidates]
	}
	return candidates
}

func (inspector *PreparedCandidateInspector) relatedGit(ctx context.Context, args ...string) ([]byte, error) {
	common := []string{"--no-pager", "-c", "color.ui=false", "-c", "core.attributesFile=" + inspector.attributesFile}
	output, err := runGitLimited(ctx, inspector.frozen.repositoryRoot, inspector.isolation, nil, relatedCodeGitOutputBudget, append(common, args...)...)
	var commandErr *GitCommandError
	switch {
	case err == nil:
		return output, nil
	case errors.Is(err, ErrGitOutputLimit):
		// Too much to attribute deterministically within budget: no section from this read.
		return nil, nil
	case errors.As(err, &commandErr) && commandErr.ExitCode == 1:
		return nil, nil // git grep: no match
	default:
		return nil, err
	}
}

type relatedHit struct {
	path string
	line string
	text string
}

// grepTree runs git grep over the immutable base tree and returns each hit.
func (inspector *PreparedCandidateInspector) grepTree(ctx context.Context, flags []string, patterns []string) ([]relatedHit, error) {
	args := []string{"grep", "-z", "-n", "-I", "--no-color", "--no-recurse-submodules"}
	args = append(args, flags...)
	for _, pattern := range patterns {
		args = append(args, "-e", pattern)
	}
	args = append(args, inspector.frozen.BaseTree, "--", ".")
	output, err := inspector.relatedGit(ctx, args...)
	if err != nil || len(output) == 0 {
		return nil, err
	}
	prefix := inspector.frozen.BaseTree + ":"
	var hits []relatedHit
	for _, record := range strings.Split(string(output), "\n") {
		fields := strings.SplitN(record, "\x00", 3)
		if len(fields) != 3 || !strings.HasPrefix(fields[0], prefix) {
			continue
		}
		hits = append(hits, relatedHit{path: strings.TrimPrefix(fields[0], prefix), line: fields[1], text: fields[2]})
	}
	return hits, nil
}

func (inspector *PreparedCandidateInspector) relatedReferences(ctx context.Context, symbols []string, inDiff map[string]struct{}, budget int) ([]byte, error) {
	if len(symbols) == 0 || budget <= 0 {
		return nil, nil
	}
	var out bytes.Buffer
	for _, symbol := range symbols {
		hits, err := inspector.grepTree(ctx, []string{"-w", "-F", fmt.Sprintf("--max-count=%d", relatedCodeRefsPerFile)}, []string{symbol})
		if err != nil {
			return nil, err
		}
		kept := hits[:0]
		for _, hit := range hits {
			if _, changed := inDiff[hit.path]; changed || isRelatedExcludedPath(hit.path) {
				continue
			}
			kept = append(kept, hit)
		}
		sort.SliceStable(kept, func(i, j int) bool {
			ti, tj := isRelatedTestPath(kept[i].path), isRelatedTestPath(kept[j].path)
			if ti != tj {
				return !ti
			}
			if kept[i].path != kept[j].path {
				return kept[i].path < kept[j].path
			}
			return relatedLineNumber(kept[i].line) < relatedLineNumber(kept[j].line)
		})
		if len(kept) > relatedCodeRefsPerSymbol {
			kept = kept[:relatedCodeRefsPerSymbol]
		}
		if len(kept) == 0 {
			continue
		}
		var group bytes.Buffer
		group.WriteString(relatedSymbolHeader(symbol))
		for _, hit := range kept {
			group.WriteString(fmt.Sprintf("  %s:%s: %s\n", hit.path, hit.line, clipRelatedLine(hit.text)))
		}
		// Whole groups only, so no symbol is shown with a silently cut list.
		if out.Len()+group.Len() > budget {
			break
		}
		out.Write(group.Bytes())
	}
	return out.Bytes(), nil
}

func relatedSymbolHeader(symbol string) string {
	return "References to " + symbol + " in files this candidate did not change:\n"
}

func relatedLineNumber(line string) int {
	number := 0
	for _, r := range line {
		if r < '0' || r > '9' {
			break
		}
		number = number*10 + int(r-'0')
	}
	return number
}

func clipRelatedLine(text string) string {
	text = strings.TrimSpace(text)
	if len(text) > relatedCodeLineBytes {
		cut := relatedCodeLineBytes
		for cut > 0 && !isRuneStart(text[cut]) {
			cut--
		}
		text = text[:cut] + "..."
	}
	return text
}

func isRuneStart(b byte) bool { return b&0xC0 != 0x80 }

// relatedTypeDefinitions returns the definition block of up to
// relatedCodeMaxTypes struct-like types that the added lines use and that are
// defined in a file the candidate did not change.
func (inspector *PreparedCandidateInspector) relatedTypeDefinitions(ctx context.Context, candidates []string, inDiff map[string]struct{}) ([]byte, error) {
	if len(candidates) == 0 {
		return nil, nil
	}
	names := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		names = append(names, regexp.QuoteMeta(candidate))
	}
	alternation := "(" + strings.Join(names, "|") + ")"
	patterns := []string{
		`^[[:space:]]*type[[:space:]]+` + alternation + `[[:space:]]+struct`,
		`^[[:space:]]*((pub|public|export|abstract|final|data|sealed)[[:space:]]+)*(struct|class|interface|enum|trait|record)[[:space:]]+` + alternation + `([^[:alnum:]_]|$)`,
	}
	hits, err := inspector.grepTree(ctx, []string{"-E"}, patterns)
	if err != nil {
		return nil, err
	}
	rank := make(map[string]int, len(candidates))
	for i, candidate := range candidates {
		rank[candidate] = i
	}
	type definition struct {
		hit  relatedHit
		name string
	}
	var found []definition
	for _, hit := range hits {
		if _, changed := inDiff[hit.path]; changed || isRelatedExcludedPath(hit.path) || isRelatedTestPath(hit.path) {
			continue
		}
		name := relatedDeclaredName(hit.text)
		if _, wanted := rank[name]; !wanted {
			continue
		}
		found = append(found, definition{hit: hit, name: name})
	}
	sort.SliceStable(found, func(i, j int) bool {
		if rank[found[i].name] != rank[found[j].name] {
			return rank[found[i].name] < rank[found[j].name]
		}
		if found[i].hit.path != found[j].hit.path {
			return found[i].hit.path < found[j].hit.path
		}
		return relatedLineNumber(found[i].hit.line) < relatedLineNumber(found[j].hit.line)
	})

	var out bytes.Buffer
	seen := map[string]struct{}{}
	for _, def := range found {
		if len(seen) == relatedCodeMaxTypes {
			break
		}
		if _, dup := seen[def.name]; dup {
			continue
		}
		blob, err := inspector.relatedGit(ctx, "cat-file", "blob", inspector.frozen.BaseTree+":"+def.hit.path)
		if err != nil {
			return nil, err
		}
		block := relatedDefinitionBlock(string(blob), relatedLineNumber(def.hit.line))
		if block == "" {
			continue
		}
		entry := fmt.Sprintf("Definition of %s, used by this candidate, in %s:%s (a file this candidate did not change):\n%s\n", def.name, def.hit.path, def.hit.line, block)
		if out.Len()+len(entry) > relatedCodeTypeBudget {
			continue
		}
		seen[def.name] = struct{}{}
		out.WriteString(entry)
	}
	return out.Bytes(), nil
}

// relatedDefinitionBlock cuts the definition that starts at the 1-based line.
// A brace language ends at the closing brace at the declaration's indentation;
// an indentation language ends at the first line that does not indent past it.
func relatedDefinitionBlock(source string, line int) string {
	lines := strings.Split(source, "\n")
	if line < 1 || line > len(lines) {
		return ""
	}
	start := lines[line-1]
	indent := relatedIndent(start)
	block := []string{strings.TrimRight(start, " \t\r")}
	brace := strings.Contains(start, "{")
	if brace && strings.Contains(start, "}") {
		return block[0]
	}
	for _, next := range lines[line:] {
		next = strings.TrimRight(next, " \t\r")
		if len(block) >= relatedCodeTypeLines {
			block = append(block, "...")
			break
		}
		if brace {
			block = append(block, next)
			if next == indent+"}" || next == indent+"};" || next == indent+")" {
				break
			}
			continue
		}
		if next != "" && relatedIndent(next) <= indent {
			break
		}
		block = append(block, next)
	}
	return strings.TrimRight(strings.Join(block, "\n"), "\n")
}

func relatedIndent(line string) string {
	return line[:len(line)-len(strings.TrimLeft(line, " \t"))]
}

// isRelatedCodePath reports whether declarations may be read from the path:
// documentation, prose and data files never define symbols.
func isRelatedCodePath(logicalPath string) bool {
	switch strings.ToLower(path.Ext(logicalPath)) {
	case "", ".md", ".markdown", ".txt", ".rst", ".adoc", ".json", ".yaml", ".yml", ".toml", ".csv", ".ini", ".cfg", ".lock", ".svg", ".xml", ".html", ".golden":
		return false
	}
	return true
}

func isRelatedTestPath(logicalPath string) bool {
	base := path.Base(logicalPath)
	normalized := "/" + logicalPath
	return strings.Contains(base, "_test.") || strings.Contains(base, ".test.") || strings.Contains(base, ".spec.") ||
		strings.HasPrefix(base, "test_") || strings.Contains(normalized, "/tests/") || strings.Contains(normalized, "/__tests__/")
}

// isRelatedExcludedPath skips vendored and generated code, which is neither
// authored by the candidate's owners nor useful context for a reviewer.
func isRelatedExcludedPath(logicalPath string) bool {
	normalized := "/" + logicalPath
	for _, segment := range []string{"/vendor/", "/node_modules/", "/third_party/", "/dist/", "/.git/"} {
		if strings.Contains(normalized, segment) {
			return true
		}
	}
	base := path.Base(logicalPath)
	for _, marker := range []string{".pb.go", "_generated.", ".generated.", ".gen.", ".min.js", ".min.css", "_pb2.py"} {
		if strings.Contains(base, marker) {
			return true
		}
	}
	return isGeneratedCandidatePath(logicalPath)
}
