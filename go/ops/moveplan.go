package ops

import (
	"path"
	"strings"
)

// MovePlan rewrites the links of a book for many moves made together (a
// folder rename; SPEC-OPS §7.8 "Many moves at once"). It is built once from
// the book as it was before the moves and then asked note by note. It is
// read-only after NewMovePlan: Note may run from several goroutines.
type MovePlan struct {
	ctx              Ctx
	to               map[string]string // path before → path after, moved files only
	views            []moveView
	newIx            *LinkIndex
	oldKind, newKind map[string]*LinkIndex
}

// NoteRewrite is what the moves change in one note. Edits and Inverse are
// never nil; Meta and MetaInverse are nil when the frontmatter stays (and
// always in inline mode, where it is part of the text).
type NoteRewrite struct {
	Path        string // where the note is after the moves
	Edits       []WireEdit
	Inverse     []WireEdit
	Meta        *MetaPatch
	MetaInverse *MetaPatch
	Count       int // links and references rewritten, as note.move counts them
	Left        int // links that cannot be written to the new path and are left (note.move's left)
}

// Empty reports whether there is nothing to write in the note.
func (r *NoteRewrite) Empty() bool { return len(r.Edits) == 0 && r.Meta == nil }

// NewMovePlan prepares the link rewrites of moves, which all happen at
// once: every From is a path of in (a note or a file of Paths) and names it
// as it is before any of them, so names may be swapped or taken over
// (A → B with B → C). in holds every path the caller can see. In external
// mode the notes' texts are not read, only their meta (`lumi`).
func NewMovePlan(in MultiIn, moves []NoteMove, ctx Ctx) (*MovePlan, *OpError) {
	ctx.Moved = nil
	files := linkFiles(&in)
	exists := make(map[string]bool, len(files))
	for _, p := range files {
		exists[p] = true
	}
	p := &MovePlan{ctx: ctx, to: make(map[string]string, len(moves)), oldKind: map[string]*LinkIndex{}, newKind: map[string]*LinkIndex{}}
	taken := make(map[string]bool, len(moves))
	for _, m := range moves {
		from, err := cleanPath(m.From, "")
		if err != nil {
			return nil, err
		}
		to, err := cleanPath(m.To, "")
		if err != nil {
			return nil, err
		}
		if !exists[from] {
			return nil, errf(ErrNotFound, "%q not found", m.From)
		}
		if to == from {
			return nil, errf(ErrInvalidArgs, "%s is already there", to)
		}
		if noteExt(from) != noteExt(to) {
			return nil, errf(ErrInvalidArgs, "a move cannot change the note kind (%s)", from)
		}
		if _, dup := p.to[from]; dup {
			return nil, errf(ErrInvalidArgs, "%s is moved twice", from)
		}
		if taken[to] {
			return nil, errf(ErrConflict, "two moves to %s", to)
		}
		p.to[from], taken[to] = to, true
	}
	for to := range taken {
		if _, leaves := p.to[to]; exists[to] && !leaves {
			return nil, errf(ErrConflict, "%s exists", to)
		}
	}
	p.newIx = NewLinkIndex(p.mapAll(files))
	p.views = []moveView{{ix: NewLinkIndex(files), kind: func(k string) *LinkIndex { return p.oldKind[k] }, mapPath: p.mapPath}}
	for kind, ps := range allKindPaths(&in, &ctx) {
		p.oldKind[kind], p.newKind[kind] = NewLinkIndex(ps), NewLinkIndex(p.mapAll(ps))
	}
	return p, nil
}

// noteExt is `.md` or `.canvas` for a note, "" for any other file.
func noteExt(p string) string {
	switch e := strings.ToLower(path.Ext(p)); e {
	case ".md", ".canvas":
		return e
	}
	return ""
}

func (p *MovePlan) mapPath(f string) string {
	if to, ok := p.to[f]; ok {
		return to
	}
	return f
}

func (p *MovePlan) mapAll(ps []string) []string {
	out := make([]string, len(ps))
	for i, f := range ps {
		out[i] = p.mapPath(f)
	}
	return out
}

// Note plans one note: notePath is its path before the moves, text and meta
// what it holds now (meta is ignored in inline mode). It reads nothing else
// and changes neither, so it can run under the note's lock. The text must
// not have been through the plan already.
func (p *MovePlan) Note(notePath, text string, meta map[string]any) (NoteRewrite, *OpError) {
	to := p.mapPath(notePath)
	r := NoteRewrite{Path: to, Edits: []WireEdit{}, Inverse: []WireEdit{}}
	n := NoteIn{Text: text, Meta: meta}
	var es []Edit
	var mp *MetaPatch
	var cur map[string]any
	switch noteExt(notePath) {
	case ".canvas":
		es = canvasFileRewrites(text, p.to)
		r.Count = len(es)
	case ".md":
		// One end moved: recomputed, as note.move does. Both or neither: only
		// when the link would no longer read as the same file.
		es, r.Left = moveRewrites(text, bodyStart(text, &p.ctx), notePath, to, p.views, p.newIx, func(before, want, dest string) bool {
			if (before != want) != (notePath != to) {
				return true
			}
			after, ok := p.newIx.ResolveMarkdown(to, dest)
			return !ok || after != want
		})
		r.Count = len(es)
		cur = noteMeta(n, &p.ctx)
		chs := moveRefRewrites(cur, notePath, to, p.views, func(k string) *LinkIndex { return p.newKind[k] }, func(string) bool { return true })
		if len(chs) > 0 {
			var fe []Edit
			fe, mp = planRefChanges(text, p.ctx.inline(), cur, chs)
			es = append(fe, es...)
			r.Count += len(fe)
			if mp != nil {
				r.Count += len(chs)
			}
		}
		if to != notePath && p.ctx.model2() {
			if aliases := movedAliases(cur, notePath, to); aliases != nil {
				ae, am := aliasPatch(noteCtx(&p.ctx, notePath, n), text, cur, aliases, mp)
				es = append(es, ae...)
				if am != nil {
					mp = am
				}
			}
		}
	}
	es, err := Normalize(text, es)
	if err != nil {
		return r, errf("internal", "planner produced bad edits for %s: %v", notePath, err)
	}
	if len(es) > 0 {
		r.Edits, r.Inverse = ToWire(text, es), ToWire(Apply(text, es), Inverse(text, es))
	}
	if !mp.empty() {
		r.Meta, r.MetaInverse = mp, metaInverse(cur, *mp)
	}
	return r, nil
}
