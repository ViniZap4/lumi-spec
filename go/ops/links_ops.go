package ops

// links.convert and note.move (SPEC-OPS §7.8; the links contract of
// 2026-12-02). Both are multi-note planners over the book: MultiIn.Notes
// holds the texts they may rewrite (every markdown note and canvas the
// executor hands over), MultiIn.Paths every file of the book (notes and
// attachments) for resolution. Every rewrite is one minimal hunk per link.

import (
	"encoding/json"
	"path"
	"regexp"
	"sort"
	"strings"
)

// linkFiles is every file of the book: Paths plus the notes handed over,
// in a stable order.
func linkFiles(in *MultiIn) []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range in.Paths {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	var extra []string
	for p := range in.Notes {
		if !seen[p] {
			seen[p] = true
			extra = append(extra, p)
		}
	}
	sort.Strings(extra)
	return append(out, extra...)
}

// bodyStart is where links start in a note's text: after the frontmatter
// in inline mode, 0 in external mode (the text is the body).
func bodyStart(text string, ctx *Ctx) int {
	if !ctx.inline() {
		return 0
	}
	if b := findFrontmatter(text); b.ok {
		return b.end
	}
	return 0
}

// noteTitle is a note's title for a link label: frontmatter `title`, else
// the file stem.
func noteTitle(in *MultiIn, p string, ctx *Ctx) string {
	if n, ok := in.Notes[p]; ok {
		meta := n.Meta
		if ctx.inline() {
			meta = ReadFrontmatter(n.Text)
		}
		if t, ok := meta["title"].(string); ok && strings.TrimSpace(t) != "" {
			return oneLine(t)
		}
	}
	return linkStem(p)
}

func isMarkdownNote(p string) bool { return strings.HasSuffix(strings.ToLower(p), ".md") }

// diffEdit is the trimmed single hunk turning text[from:to] into repl.
func diffEdit(text string, from, to int, repl string) (Edit, bool) {
	return DiffRange(text[from:to], repl, from)
}

// ---- links.convert ---------------------------------------------------------------

type linkTarget struct {
	Line *int    `json:"line"`
	Col  *int    `json:"col"`
	Text *string `json:"text"`
}

type skippedLink struct {
	Note   string `json:"note"`
	Line   int    `json:"line"`
	Text   string `json:"text"`
	Reason string `json:"reason"`
}

func planLinksConvert(in *MultiIn, raw json.RawMessage, ctx *Ctx) ([]rawStep, any, *OpError) {
	var a struct {
		To            string       `json:"to"`
		Scope         string       `json:"scope"`
		Note          string       `json:"note"`
		Targets       []linkTarget `json:"targets"`
		IncludeEmbeds bool         `json:"include_embeds"`
		Part          string       `json:"part"`
		DryRun        bool         `json:"dry_run"`
	}
	if err := decodeArgs(raw, &a); err != nil {
		return nil, nil, err
	}
	switch a.Part {
	case "", "body":
	case "frontmatter":
		if a.To != "" && a.To != LinkStyleMarkdown {
			return nil, nil, errf(ErrInvalidArgs, "part frontmatter converts to markdown only: lumi never writes a wikilink into frontmatter")
		}
		if a.Targets != nil || a.IncludeEmbeds {
			return nil, nil, errf(ErrInvalidArgs, "part frontmatter takes no targets or include_embeds")
		}
		return planRefConvert(in, a.Scope, a.Note, a.DryRun, ctx)
	default:
		return nil, nil, errf(ErrInvalidArgs, "part must be body or frontmatter")
	}
	if a.To == "" {
		a.To = LinkStyleMarkdown
	}
	if a.To != LinkStyleMarkdown && a.To != LinkStyleWiki {
		return nil, nil, errf(ErrInvalidArgs, "to must be markdown or wiki")
	}
	var notes []string
	switch a.Scope {
	case "note":
		if a.Note == "" {
			return nil, nil, errf(ErrInvalidArgs, "scope note needs note")
		}
		if _, ok := in.Notes[a.Note]; !ok {
			return nil, nil, errf(ErrNotFound, "note %q not found", a.Note)
		}
		notes = []string{a.Note}
	case "book":
		if a.Note != "" {
			return nil, nil, errf(ErrInvalidArgs, "scope book takes no note")
		}
		for p := range in.Notes {
			if isMarkdownNote(p) {
				notes = append(notes, p)
			}
		}
		sort.Strings(notes)
	default:
		return nil, nil, errf(ErrInvalidArgs, "scope must be note or book")
	}
	for _, tg := range a.Targets {
		if tg.Text == nil && (tg.Line == nil || tg.Col == nil) {
			return nil, nil, errf(ErrInvalidArgs, "a target is {line, col} or {text}")
		}
		if tg.pinned() && a.Scope != "note" {
			return nil, nil, errf(ErrInvalidArgs, "a target {line, col, text} needs scope note")
		}
	}
	ix := NewLinkIndex(linkFiles(in))
	var steps []rawStep
	converted, changed := 0, 0
	skipped := []skippedLink{}
	for _, np := range notes {
		n := in.Notes[np]
		if !isMarkdownNote(np) {
			return nil, nil, errf(ErrWrongKind, "%s is not a markdown note", np)
		}
		text := n.Text
		links := ScanLinks(text, bodyStart(text, ctx))
		if err := checkPinned(np, text, links, a.Targets); err != nil {
			return nil, nil, err
		}
		var es []Edit
		for _, l := range links {
			if len(a.Targets) > 0 && !targetMatches(text, l, a.Targets) {
				continue
			}
			src := text[l.Start:l.End]
			skip := func(reason string) {
				line, _ := lineCol(text, l.Start)
				skipped = append(skipped, skippedLink{Note: np, Line: line, Text: src, Reason: reason})
			}
			if a.To == LinkStyleMarkdown {
				if !l.Wiki || l.Target == "" {
					continue // markdown already, or a link to the note itself
				}
				if l.Embed && !a.IncludeEmbeds {
					continue
				}
				tp, amb, ok := ix.Resolve(np, l.Target, nil)
				if !ok {
					skip("missing")
					continue
				}
				if amb {
					skip("ambiguous")
					continue
				}
				if l.Embed {
					full, ok := ix.FullWikiTarget(np, tp)
					if !ok {
						skip("unsupported")
						continue
					}
					if e, ok := diffEdit(text, l.TargetStart, l.TargetEnd, full); ok {
						es = append(es, e)
						converted++
					}
					continue
				}
				label := strings.TrimSpace(l.Alias)
				if label == "" && l.HasFrag {
					label = l.Frag
					if strings.HasPrefix(label, "^") {
						label = ""
					} else if h := strings.LastIndexByte(label, '#'); h >= 0 {
						label = strings.TrimSpace(label[h+1:])
					}
				}
				if label == "" {
					label = noteTitle(in, tp, ctx)
				}
				repl := MarkdownLink(np, tp, label, l.Frag, l.HasFrag)
				if e, ok := diffEdit(text, l.Start, l.End, repl); ok {
					es = append(es, e)
					converted++
				}
				continue
			}
			// to wiki: internal markdown links (not images)
			if l.Wiki || l.Embed || !isInternalDest(l.Dest) {
				continue
			}
			tp, ok := ix.ResolveMarkdown(np, l.Dest)
			if !ok {
				skip("missing")
				continue
			}
			_, rawFrag, hasFrag := mdDestParts(l.Dest)
			frag := unescapeMD(rawFrag)
			if d, ch := decodePercent(frag); ch {
				frag = d
			}
			label := unescapeMD(l.Label)
			repl, ok := ix.WikiLink(np, tp, label, frag, hasFrag)
			if !ok || (hasFrag && !wikiSafeFrag(frag)) {
				skip("unsupported")
				continue
			}
			if e, ok := diffEdit(text, l.Start, l.End, repl); ok {
				es = append(es, e)
				converted++
			}
		}
		if len(es) > 0 {
			changed++
			steps = append(steps, rawStep{note: np, text: text, edits: es})
		}
	}
	return steps, map[string]any{"converted": converted, "skipped": skipped, "notes_changed": changed}, nil
}

func wikiSafeFrag(f string) bool { return !strings.ContainsAny(f, "|[]\r\n") }

// pinned: a position that also says which link was there (1.15.0).
func (t linkTarget) pinned() bool { return t.Line != nil && t.Col != nil && t.Text != nil }

// covers reports whether the position of t is inside the link l.
func (t linkTarget) covers(text string, l LinkRef) bool {
	if t.Line == nil || t.Col == nil {
		return false
	}
	line, col := lineCol(text, l.Start)
	return *t.Line == line && *t.Col >= col && *t.Col < col+Utf16Len(text[l.Start:l.End])
}

func targetMatches(text string, l LinkRef, ts []linkTarget) bool {
	for _, t := range ts {
		same := t.Text != nil && *t.Text == text[l.Start:l.End]
		if (same && !t.pinned()) || (t.covers(text, l) && (same || t.Text == nil)) {
			return true
		}
	}
	return false
}

// checkPinned refuses the whole call when a pinned target is not the link
// at its position: the note changed since it was read.
func checkPinned(note, text string, links []LinkRef, ts []linkTarget) *OpError {
	for _, t := range ts {
		if !t.pinned() {
			continue
		}
		var there any
		found := false
		for _, l := range links {
			if t.covers(text, l) {
				src := text[l.Start:l.End]
				there, found = src, found || src == *t.Text
			}
		}
		if !found {
			e := errf(ErrStaleAddress, "the link at %d:%d of %s is not the one given", *t.Line, *t.Col, note)
			e.Details = map[string]any{"fresh": map[string]any{"note": note, "line": *t.Line, "col": *t.Col, "text": there, "hash": Hash(text)}}
			return e
		}
	}
	return nil
}

// ---- note.move -------------------------------------------------------------------

type rewriteCount struct {
	Note  string `json:"note"`
	Count int    `json:"count"`
}

// note.move's relink values.
const (
	RelinkAll = "all" // default: every link of the book follows the note
	RelinkOwn = "own" // only the moved note's own links are rewritten
)

func planNoteMove(in *MultiIn, raw json.RawMessage, ctx *Ctx) ([]rawStep, any, *OpError) {
	var a struct {
		Path   string          `json:"path"`
		To     string          `json:"to"`
		Relink json.RawMessage `json:"relink"`
	}
	if err := decodeArgs(raw, &a); err != nil {
		return nil, nil, err
	}
	own := false
	if a.Relink != nil { // null, "" and unknown values are refused, not defaulted
		var v string
		if err := json.Unmarshal(a.Relink, &v); err != nil || (v != RelinkAll && v != RelinkOwn) {
			return nil, nil, errf(ErrInvalidArgs, "relink must be all or own")
		}
		own = v == RelinkOwn
	}
	from, err := cleanPath(a.Path, "")
	if err != nil {
		return nil, nil, err
	}
	_, ok := in.Notes[from]
	if !ok && path.Ext(from) == "" {
		from += ".md"
		_, ok = in.Notes[from]
	}
	if !ok {
		return nil, nil, errf(ErrNotFound, "note %q not found", a.Path)
	}
	ext := path.Ext(from)
	to := strings.TrimSpace(a.To)
	if strings.HasSuffix(to, "/") {
		to += path.Base(from)
	}
	to, err = cleanPath(to, "")
	if err != nil {
		return nil, nil, err
	}
	switch te := strings.ToLower(path.Ext(to)); {
	case te == strings.ToLower(ext):
	case te == ".md" || te == ".canvas":
		return nil, nil, errf(ErrInvalidArgs, "a move cannot change the note kind (keep %s)", ext)
	default:
		to += ext
	}
	if to == from {
		return nil, nil, errf(ErrInvalidArgs, "the note is already at %s", to)
	}
	if in.exists(to) {
		return nil, nil, errf(ErrConflict, "%s exists", to)
	}
	files := linkFiles(in)
	oldIx := NewLinkIndex(files)
	moved := make([]string, len(files))
	for i, p := range files {
		if p == from {
			moved[i] = to
		} else {
			moved[i] = p
		}
	}
	newIx := NewLinkIndex(moved)
	mapPath := func(p string) string {
		if p == from {
			return to
		}
		return p
	}
	// Notes that moved earlier in the request with relink "own": the links
	// between them and this one still name the paths before the request.
	batch := map[string]bool{}    // where they are now
	before := map[string]string{} // path now → path before the request
	origFiles := files
	if len(ctx.Moved) > 0 {
		origFiles = make([]string, len(files))
		for i, p := range files {
			o := p
			for k := len(ctx.Moved) - 1; k >= 0; k-- {
				if o == ctx.Moved[k].To {
					o = ctx.Moved[k].From
				}
			}
			if origFiles[i] = o; o != p {
				batch[p], before[p] = true, o
			}
		}
	}

	var notes []string
	for p := range in.Notes {
		notes = append(notes, p)
	}
	sort.Slice(notes, func(i, j int) bool {
		// the moved note first, then the others by path
		if (notes[i] == from) != (notes[j] == from) {
			return notes[i] == from
		}
		return notes[i] < notes[j]
	})
	// frontmatter reference keys, kind-scoped (SPEC-PROJECTS-V2 §3.4)
	oldKind, newKind := map[string]*LinkIndex{}, map[string]*LinkIndex{}
	kindIx := func(kind string, after bool) *LinkIndex {
		cache := oldKind
		if after {
			cache = newKind
		}
		if ix, ok := cache[kind]; ok {
			return ix
		}
		ps := kindPaths(in, ctx, kind)
		if after {
			for i := range ps {
				ps[i] = mapPath(ps[i])
			}
		}
		ix := NewLinkIndex(ps)
		cache[kind] = ix
		return ix
	}
	newKindIx := func(k string) *LinkIndex { return kindIx(k, true) }
	views := []moveView{{ix: oldIx, kind: func(k string) *LinkIndex { return kindIx(k, false) }, mapPath: mapPath}}
	ownViews := views
	canvasFrom := map[string]string{from: to} // canvas file nodes of the moved note
	if len(batch) > 0 && !batch[from] {
		// The moved note's text was written before the request: read its links
		// against the paths of that time first.
		now := map[string]string{}
		for p, o := range before {
			now[o] = p
			if o != from {
				canvasFrom[o] = p
			}
		}
		origKind := map[string]*LinkIndex{}
		ownViews = append([]moveView{{
			ix: NewLinkIndex(origFiles),
			kind: func(k string) *LinkIndex {
				ix, ok := origKind[k]
				if !ok {
					ps := kindPaths(in, ctx, k)
					for i, p := range ps {
						if o, ok := before[p]; ok {
							ps[i] = o
						}
					}
					ix = NewLinkIndex(ps)
					origKind[k] = ix
				}
				return ix
			},
			mapPath: func(p string) string {
				if n, ok := now[p]; ok {
					p = n
				}
				return mapPath(p)
			},
		}}, views...)
	}

	var steps []rawStep
	rewritten, left := []rewriteCount{}, []rewriteCount{}
	for _, np := range notes {
		n := in.Notes[np]
		vs, nodes := views, map[string]string{from: to}
		if np == from {
			vs, nodes = ownViews, canvasFrom
		}
		var es []Edit
		var mp *MetaPatch
		var cur map[string]any
		refs, lost := 0, 0
		if strings.HasSuffix(strings.ToLower(np), ".canvas") {
			es = canvasFileRewrites(n.Text, nodes)
		} else if isMarkdownNote(np) {
			es, lost = moveRewrites(n.Text, bodyStart(n.Text, ctx), np, mapPath(np), vs, newIx, func(before, want, dest string) bool {
				if np == from || before == from {
					return true
				}
				after, ok := newIx.ResolveMarkdown(np, dest) // the moved note took the name it reads
				return !ok || after != want
			})
			cur = noteMeta(n, ctx)
			if chs := moveRefRewrites(cur, np, mapPath(np), vs, newKindIx, func(before string) bool { return np == from || before == from }); len(chs) > 0 {
				fe, p := planRefChanges(n.Text, ctx.inline(), cur, chs)
				es = append(fe, es...)
				mp, refs = p, len(chs)
			}
		}
		if mp == nil {
			cur = nil
		}
		c := len(es) // inline: frontmatter values are hunks too
		if mp != nil {
			c += refs // external: one meta value each
		}
		if own && np != from && !batch[np] {
			if c+lost > 0 {
				left = append(left, rewriteCount{Note: np, Count: c + lost})
			}
			continue
		}
		if lost > 0 {
			left = append(left, rewriteCount{Note: mapPath(np), Count: lost})
		}
		if np == from {
			steps = append(steps, rawStep{note: from, moveTo: to, kind: kindOfPath(from, n.Text), text: n.Text, edits: es, meta: mp, cur: cur})
		} else if len(es) > 0 || mp != nil {
			steps = append(steps, rawStep{note: np, text: n.Text, edits: es, meta: mp, cur: cur})
		}
		if c > 0 {
			rewritten = append(rewritten, rewriteCount{Note: mapPath(np), Count: c})
		}
	}
	res := map[string]any{"from": from, "to": to, "rewritten": rewritten}
	if own || len(left) > 0 {
		res["left"] = left
	}
	return steps, res, nil
}

// moveView is one state of the book a note's links are read against: its
// paths, and where each of them ends up. The first view that resolves a
// link wins.
type moveView struct {
	ix      *LinkIndex
	kind    func(kind string) *LinkIndex
	mapPath func(string) string
}

// moveRewrites keeps every link of one note pointing where it pointed
// before the move: markdown links into or out of the moved note get a
// recomputed relative path (label, fragment and title kept); wikilinks
// and embeds that would now resolve elsewhere get the shortest
// unambiguous path (embeds: the full path), fragment and alias kept.
// follows(before, want, dest) says whether a markdown link is recomputed.
// A wikilink to a path no wikilink can hold becomes a markdown link or
// image; lost counts the ones that cannot (note transclusions).
func moveRewrites(text string, start int, oldPath, newPath string, views []moveView, newIx *LinkIndex, follows func(before, want, dest string) bool) (es []Edit, lost int) {
	for _, l := range ScanLinks(text, start) {
		if l.Wiki {
			if l.Target == "" {
				continue
			}
			exts := []string(nil)
			var want string
			ok := false
			for _, v := range views {
				var before string
				if before, _, ok = v.ix.Resolve(oldPath, l.Target, exts); ok {
					want = v.mapPath(before)
					break
				}
			}
			if !ok {
				continue
			}
			if after, _, ok := newIx.Resolve(newPath, l.Target, exts); ok && after == want {
				continue
			}
			var t string
			if l.Embed {
				t, ok = newIx.FullWikiTarget(newPath, want)
			} else {
				t, ok = newIx.ShortestWikiTarget(newPath, want)
			}
			start, end := l.TargetStart, l.TargetEnd
			if !ok {
				if t, ok = wikiAsMarkdown(l, newPath, want); ok {
					start, end = l.Start, l.End
				} else if t, ok = newIx.safeWikiSuffix(newPath, want); !ok {
					lost++
					continue
				}
			}
			if e, ok := diffEdit(text, start, end, t); ok {
				es = append(es, e)
			}
			continue
		}
		if !isInternalDest(l.Dest) {
			continue
		}
		var before, want string
		ok := false
		for _, v := range views {
			if before, ok = v.ix.ResolveMarkdown(oldPath, l.Dest); ok {
				want = v.mapPath(before)
				break
			}
		}
		if !ok || !follows(before, want, l.Dest) {
			continue
		}
		p, rawFrag, hasFrag := mdDestParts(l.Dest)
		var np string
		if strings.HasPrefix(strings.TrimSpace(unescapeMD(p)), "/") {
			np = "/" + want
		} else {
			np = RelLinkPath(newPath, want)
		}
		_, encoded := decodePercent(unescapeMD(p))
		var d string
		switch {
		case l.Angle:
			d = escapeDestPath(np, encoded)
			if hasFrag {
				d += "#" + rawFrag
			}
			d = "<" + strings.NewReplacer(`\`, `\\`, "<", `\<`, ">", `\>`).Replace(d) + ">"
		case encoded:
			d = notScheme(encodeDestPath(np))
			if hasFrag {
				d += "#" + rawFrag
			}
		default:
			d = escapeDestPath(np, false)
			if hasFrag {
				d += "#" + rawFrag
			}
			d = wrapDest(d)
		}
		if e, ok := diffEdit(text, l.DestStart, l.DestEnd, d); ok {
			es = append(es, e)
		}
	}
	return es, lost
}

// mediaExts are the files an `![](…)` embeds like `![[…]]` does (SPEC-LFM
// §3.7: images, video, audio, pdf).
var mediaExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".svg": true, ".avif": true, ".bmp": true, ".heic": true, ".heif": true, ".tiff": true,
	".mp4": true, ".webm": true, ".mov": true, ".m4v": true, ".ogv": true,
	".mp3": true, ".wav": true, ".ogg": true, ".m4a": true, ".flac": true, ".pdf": true,
}

var (
	reEmbedSize  = regexp.MustCompile(`^[0-9]+%?(x[0-9]+%?)?$`)
	reEmbedAlign = regexp.MustCompile(`(?i)^(left|center|right)$`)
)

// embedFields splits an embed's fields after the target (SPEC-LFM §3.14):
// the alias, and its size and alignment as written.
func embedFields(rest string) (alias string, params []string) {
	var fs []string
	start := 0
	for i := 0; i < len(rest); i++ {
		if rest[i] == '|' && (i == 0 || rest[i-1] != '\\') {
			fs, start = append(fs, rest[start:i]), i+1
		}
	}
	fs = append(fs, rest[start:])
	k, size, align := len(fs), false, false
	for k > 0 {
		f := strings.Trim(fs[k-1], " \t")
		if !size && reEmbedSize.MatchString(f) {
			size = true
		} else if !align && reEmbedAlign.MatchString(f) {
			align = true
		} else {
			break
		}
		k--
	}
	return strings.TrimSpace(strings.Join(fs[:k], "|")), fs[k:]
}

// wikiAsMarkdown writes a wikilink or a media embed as a markdown link or
// image to target, with the text it shows (the alias, else the target as
// written) and an embed's size and alignment. ok is false for a note
// transclusion, which markdown does not have.
func wikiAsMarkdown(l LinkRef, from, target string) (string, bool) {
	if l.Embed && !mediaExts[strings.ToLower(path.Ext(target))] {
		return "", false
	}
	rest := l.Alias
	if l.Cell { // a table cell: every `\|` is a plain `|` to the link
		rest = strings.ReplaceAll(rest, `\|`, "|")
	}
	text, params := strings.TrimSpace(rest), []string(nil)
	if l.Embed && l.HasAlias {
		text, params = embedFields(rest)
	}
	if text == "" {
		text = l.Target
	}
	// `\|` is a literal `|`: an image needs it escaped (a plain one would
	// start a size), a link's label does not.
	parts := strings.Split(text, `\|`)
	for i := range parts {
		parts[i] = MarkdownLabel(parts[i])
	}
	bar := "|"
	if l.Embed {
		bar = `\|`
	}
	label := strings.Join(append([]string{strings.Join(parts, bar)}, params...), "|")
	if l.Cell {
		label = strings.ReplaceAll(label, "|", `\|`)
	}
	s := "[" + label + "](" + MarkdownDest(from, target, l.Frag, l.HasFrag) + ")"
	if l.Embed {
		s = "!" + s
	}
	return s, true
}

// encodeDestPath percent-encodes a path like encodeURI plus what a bare
// destination cannot hold (spaces, parentheses, `%`, `<`, `>`, `#`, `?`,
// controls, non-ASCII), for links that were written encoded
// (`Texto%20e%20cita%C3%A7%C3%B5es.md`).
func encodeDestPath(p string) string {
	var b strings.Builder
	for i := 0; i < len(p); i++ {
		c := p[i]
		if c <= 0x20 || c >= 0x7f || strings.IndexByte("()%<>#?\\`|", c) >= 0 {
			b.WriteString("%")
			b.WriteByte("0123456789ABCDEF"[c>>4])
			b.WriteByte("0123456789ABCDEF"[c&15])
			continue
		}
		b.WriteByte(c)
	}
	return b.String()
}

// canvasFileRewrites points a canvas's file nodes at the moved notes: each
// `"file": "<from>"` string becomes `"<nodes[from]>"` (JSON Canvas paths
// are book-root relative).
func canvasFileRewrites(text string, nodes map[string]string) []Edit {
	var es []Edit
	for i := 0; ; {
		k := strings.Index(text[i:], `"file"`)
		if k < 0 {
			break
		}
		j := i + k + len(`"file"`)
		for j < len(text) && (text[j] == ' ' || text[j] == '\t' || text[j] == '\r' || text[j] == '\n') {
			j++
		}
		if j >= len(text) || text[j] != ':' {
			i = i + k + 1
			continue
		}
		j++
		for j < len(text) && (text[j] == ' ' || text[j] == '\t' || text[j] == '\r' || text[j] == '\n') {
			j++
		}
		if j >= len(text) || text[j] != '"' {
			i = j
			continue
		}
		e := j + 1
		for e < len(text) && text[e] != '"' {
			if text[e] == '\\' {
				e++
			}
			e++
		}
		if e >= len(text) {
			break
		}
		var s string
		if json.Unmarshal([]byte(text[j:e+1]), &s) == nil && nodes[s] != "" {
			if ed, ok := diffEdit(text, j, e+1, jsQuote(nodes[s])); ok {
				es = append(es, ed)
			}
		}
		i = e + 1
	}
	return es
}
