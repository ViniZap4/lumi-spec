package ops

import "encoding/json"

// planNoteMoveAliased is note.move; on a model-2 book, moving a project,
// cycle or release note also appends the old file stem to its `aliases`,
// so the name stage of reference resolution keeps resolving every issue
// that points at it (SPEC-PROJECTS-V2 §3.4).
func planNoteMoveAliased(in *MultiIn, raw json.RawMessage, ctx *Ctx) ([]rawStep, any, *OpError) {
	steps, res, err := planNoteMove(in, raw, ctx)
	if err != nil || !ctx.model2() {
		return steps, res, err
	}
	for i := range steps {
		st := &steps[i]
		if st.moveTo == "" {
			continue
		}
		n := in.Notes[st.note]
		meta := noteMeta(n, ctx)
		aliases := movedAliases(meta, st.note, st.moveTo)
		if aliases == nil {
			continue
		}
		es, mp := aliasPatch(noteCtx(ctx, st.note, n), n.Text, meta, aliases, st.meta)
		st.edits = append(st.edits, es...)
		if mp != nil {
			st.meta, st.cur = mp, meta
		}
	}
	return steps, res, nil
}

// movedAliases is the new `aliases` of a project, cycle or release note
// whose file stem changes; nil when nothing is added.
func movedAliases(meta map[string]any, from, to string) []any {
	switch k, _ := meta["lumi"].(string); k {
	case "project", "cycle", "release":
	default:
		return nil
	}
	oldStem, newStem := linkStem(from), linkStem(to)
	aliases := stringList(meta["aliases"])
	if oldStem == newStem || containsFoldStr(aliases, oldStem) {
		return nil
	}
	return anyList(append(aliases, oldStem))
}

// aliasPatch lowers the aliases write: inline edits, or a meta patch that
// also carries the note's own reference rewrites (refs).
func aliasPatch(ctx *Ctx, text string, meta map[string]any, aliases []any, refs *MetaPatch) ([]Edit, *MetaPatch) {
	pt := newPatch(meta)
	pt.put("aliases", aliases)
	plan := &Plan{}
	withMeta(text, ctx, plan, pt.meta())
	if plan.Meta != nil && refs != nil {
		for k, v := range refs.Set {
			plan.Meta.Set[k] = v
		}
	}
	return plan.Edits, plan.Meta
}
