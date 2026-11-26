package vectors

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
)

// ---- crdt ------------------------------------------------------------

type crdtStep struct {
	Op          string   `json:"op"`
	Peer        string   `json:"peer"`
	From        string   `json:"from"`
	To          string   `json:"to"`
	Peers       []string `json:"peers"`
	As          string   `json:"as"`
	Base        string   `json:"base"`
	Update      string   `json:"update"`
	Note        string   `json:"note"`
	Index       int      `json:"index"`
	Length      int      `json:"length"`
	Text        *string  `json:"text"`
	Before      *string  `json:"before"`
	ExpectEdits []Edit   `json:"expect_edits"`
	Exact       *bool    `json:"exact"`
	Bounds      *struct {
		MaxHunks    *int `json:"max_hunks"`
		MaxDeleted  *int `json:"max_deleted"`
		MaxInserted *int `json:"max_inserted"`
	} `json:"bounds"`
}

type crdtVector struct {
	ID    string `json:"id"`
	Level string `json:"level"`
	Setup struct {
		Seed  string            `json:"seed"`
		Note  string            `json:"note"`
		Notes map[string]string `json:"notes"`
	} `json:"setup"`
	Steps  []crdtStep `json:"steps"`
	Expect struct {
		Text            map[string]string   `json:"text"`
		TextUnpinnedIDs map[string][]string `json:"text_unpinned_ids"`
		UTF16Length     map[string]int      `json:"utf16_length"`
		Converged       []string            `json:"converged"`
		Relpos          map[string]struct {
			Peer string `json:"peer"`
		} `json:"relpos"`
		ClientText map[string]string `json:"client_text"`
		ServerText map[string]string `json:"server_text"`
		Destroyed  []string          `json:"destroyed"`
	} `json:"expect"`
}

var vecFile = regexp.MustCompile(`^v(\d{2})([a-z]?)(-ext)?-[a-z0-9-]+\.json$`)

func (c *familyCtx) crdtVector(file string, data []byte) {
	var v crdtVector
	if err := json.Unmarshal(data, &v); err != nil {
		return // schema already reported it
	}
	if c.ids == nil {
		c.ids = map[string]string{}
	}
	if prev, ok := c.ids[v.ID]; ok {
		c.problem(file, "id %s already used by %s", v.ID, prev)
	}
	c.ids[v.ID] = file
	// File name encodes the id: V6b -> v06b-..., V17-ext -> v17-ext-...
	if m := vecFile.FindStringSubmatch(file); m == nil {
		c.problem(file, "file name must look like vNN[x][-ext]-slug.json")
	} else {
		want := "V" + strings.TrimLeft(m[1], "0") + m[2] + m[3]
		if want != v.ID {
			c.problem(file, "file name encodes id %s, file says %s", want, v.ID)
		}
	}

	if v.Level == "session" {
		notes := map[string]bool{v.Setup.Note: true}
		for n := range v.Setup.Notes {
			notes[n] = true
		}
		for i, st := range v.Steps {
			if st.Note != "" && !notes[st.Note] {
				c.problem(file, "step %d: note %q is not declared in setup", i, st.Note)
			}
		}
		for _, m := range []map[string]string{v.Expect.ClientText, v.Expect.ServerText} {
			for n := range m {
				if !notes[n] {
					c.problem(file, "expect: note %q is not declared in setup", n)
				}
			}
		}
		for _, n := range v.Expect.Destroyed {
			if !notes[n] {
				c.problem(file, "expect.destroyed: note %q is not declared", n)
			}
		}
		return
	}

	peers := map[string]bool{"S": true}
	snaps, updates, relpos := map[string]bool{}, map[string]bool{}, map[string]bool{}
	need := func(i int, kind string, set map[string]bool, name string) {
		if !set[name] {
			c.problem(file, "step %d: %s %q is not defined before use", i, kind, name)
		}
	}
	for i, st := range v.Steps {
		switch st.Op {
		case "empty", "fork":
			if peers[st.Peer] {
				c.problem(file, "step %d: peer %q defined twice", i, st.Peer)
			}
			if st.Op == "fork" {
				need(i, "peer", peers, st.From)
			}
			peers[st.Peer] = true
		case "insert", "delete", "replace_all", "set_text", "system_replace":
			need(i, "peer", peers, st.Peer)
		case "sync":
			for _, p := range st.Peers {
				need(i, "peer", peers, p)
			}
			if len(st.Peers) == 2 && st.Peers[0] == st.Peers[1] {
				c.problem(file, "step %d: sync with itself", i)
			}
		case "snapshot":
			need(i, "peer", peers, st.Peer)
			snaps[st.As] = true
		case "three_way":
			need(i, "snapshot", snaps, st.Base)
			need(i, "peer", peers, st.To)
		case "capture":
			need(i, "peer", peers, st.Peer)
			updates[st.As] = true
		case "apply":
			need(i, "peer", peers, st.Peer)
			need(i, "update", updates, st.Update)
		case "relpos":
			need(i, "peer", peers, st.Peer)
			relpos[st.As] = true
		}
		c.checkStepEdits(file, i, st)
	}
	for p := range v.Expect.Text {
		if !peers[p] {
			c.problem(file, "expect.text: peer %q is not defined", p)
		}
	}
	for p, alts := range v.Expect.TextUnpinnedIDs {
		if !peers[p] {
			c.problem(file, "expect.text_unpinned_ids: peer %q is not defined", p)
		}
		if want, ok := v.Expect.Text[p]; ok && !contains(alts, want) {
			c.problem(file, "expect.text_unpinned_ids[%s] must include expect.text[%s]", p, p)
		}
	}
	for p, n := range v.Expect.UTF16Length {
		if want, ok := v.Expect.Text[p]; ok && UTF16Len(want) != n {
			c.problem(file, "expect.utf16_length[%s]=%d but expect.text has %d units", p, n, UTF16Len(want))
		}
	}
	for _, p := range v.Expect.Converged {
		if !peers[p] {
			c.problem(file, "expect.converged: peer %q is not defined", p)
		}
	}
	for k, r := range v.Expect.Relpos {
		if !relpos[k] {
			c.problem(file, "expect.relpos: %q was never created", k)
		}
		if !peers[r.Peer] {
			c.problem(file, "expect.relpos[%s]: peer %q is not defined", k, r.Peer)
		}
	}
}

// checkStepEdits re-derives the reference edits for whole-text steps whose
// "before" text is stated, so a vector can never carry edits that do not
// produce its own text.
func (c *familyCtx) checkStepEdits(file string, i int, st crdtStep) {
	if st.Before == nil || st.Text == nil {
		return
	}
	before := *st.Before
	var after string
	switch st.Op {
	case "set_text":
		after = *st.Text
		if st.ExpectEdits != nil && (st.Exact == nil || *st.Exact) {
			if got := PrefixSuffix(before, after); !reflect.DeepEqual(got, st.ExpectEdits) {
				c.problem(file, "step %d: §3.2 prefix/suffix gives %+v, vector says %+v", i, got, st.ExpectEdits)
			}
		}
	case "system_replace":
		n := UTF16Len(before)
		if st.Index < 0 || st.Length < 0 || st.Index+st.Length > n {
			c.problem(file, "step %d: replacement range out of bounds", i)
			return
		}
		after = SliceUTF16(before, 0, st.Index) + *st.Text + SliceUTF16(before, st.Index+st.Length, n)
	default:
		return
	}
	if st.ExpectEdits == nil {
		return
	}
	got, err := ApplyEdits(before, st.ExpectEdits)
	if err != nil {
		c.problem(file, "step %d: expect_edits: %v", i, err)
		return
	}
	if got != after {
		c.problem(file, "step %d: expect_edits do not produce the step's text", i)
	}
	if st.Bounds != nil {
		del, ins, hunks := EditCost(st.ExpectEdits)
		b := st.Bounds
		if b.MaxHunks != nil && hunks > *b.MaxHunks || b.MaxDeleted != nil && del > *b.MaxDeleted || b.MaxInserted != nil && ins > *b.MaxInserted {
			c.problem(file, "step %d: reference edits exceed their own bounds (hunks %d, deleted %d, inserted %d)", i, hunks, del, ins)
		}
	}
}

func (c *familyCtx) textdiffCases(file string, data []byte) {
	var doc struct {
		Cases []struct {
			Name  string `json:"name"`
			From  string `json:"from"`
			To    string `json:"to"`
			Edits []Edit `json:"edits"`
		} `json:"cases"`
	}
	if json.Unmarshal(data, &doc) != nil {
		return
	}
	names := map[string]bool{}
	for _, tc := range doc.Cases {
		if names[tc.Name] {
			c.problem(file, "duplicate case name %q", tc.Name)
		}
		names[tc.Name] = true
		got := PrefixSuffix(tc.From, tc.To)
		if len(got) == 0 && len(tc.Edits) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, tc.Edits) {
			c.problem(file, "%q: reference gives %+v, vector says %+v", tc.Name, got, tc.Edits)
			continue
		}
		if out, err := ApplyEdits(tc.From, tc.Edits); err != nil || out != tc.To {
			c.problem(file, "%q: edits do not produce \"to\" (%v)", tc.Name, err)
		}
	}
}

// ---- bookstatus ------------------------------------------------------

func (c *familyCtx) bookstatus(file string, data []byte) {
	var doc struct {
		Defaults map[string]json.RawMessage   `json:"defaults"`
		Cases    []map[string]json.RawMessage `json:"cases"`
	}
	if json.Unmarshal(data, &doc) != nil {
		return
	}
	names := map[string]bool{}
	for i, cs := range doc.Cases {
		var name string
		_ = json.Unmarshal(cs["name"], &name)
		if names[name] {
			c.problem(file, "case %d: duplicate name %q", i, name)
		}
		names[name] = true
		if doc.Defaults == nil {
			continue // legacy table: every case is explicit
		}
		for k, raw := range cs {
			if k == "name" || k == "expect" {
				continue
			}
			def, ok := doc.Defaults[k]
			if !ok {
				c.problem(file, "case %q: override %q has no default", name, k)
				continue
			}
			if string(raw) == "null" {
				continue
			}
			// Overrides may only name fields the default has.
			var dm, om map[string]any
			if json.Unmarshal(def, &dm) == nil && json.Unmarshal(raw, &om) == nil {
				for f := range om {
					if _, ok := dm[f]; !ok {
						c.problem(file, "case %q: %s.%s is not a field of the default", name, k, f)
					}
				}
			}
		}
	}
}

// ---- kanban ----------------------------------------------------------

func (c *familyCtx) kanban(file string, data []byte) {
	var doc struct {
		Cases []struct {
			Name             string  `json:"name"`
			Fixture          string  `json:"fixture"`
			Inline           *string `json:"inline"`
			EOL              string  `json:"eol"`
			TrailingNewline  *bool   `json:"trailing_newline"`
			PreambleContains string  `json:"preamble_contains"`
			FooterPrefix     string  `json:"footer_prefix"`
			Lanes            []struct {
				Title string `json:"title"`
			} `json:"lanes"`
			LaneTitles     []string `json:"lane_titles"`
			LaneCardCounts []int    `json:"lane_card_counts"`
		} `json:"cases"`
	}
	if json.Unmarshal(data, &doc) != nil {
		return
	}
	names := map[string]bool{}
	for _, tc := range doc.Cases {
		if names[tc.Name] {
			c.problem(file, "duplicate case name %q", tc.Name)
		}
		names[tc.Name] = true
		var text string
		switch {
		case tc.Fixture != "" && tc.Inline != nil:
			c.problem(file, "%q: fixture and inline are exclusive", tc.Name)
			continue
		case tc.Fixture != "":
			b, ok := c.readFixture(file, tc.Fixture)
			if !ok {
				continue
			}
			text = string(b)
		case tc.Inline != nil:
			text = *tc.Inline
		}
		checkEOL(c, file, tc.Name, text, tc.EOL)
		if tc.TrailingNewline != nil && strings.HasSuffix(text, "\n") != *tc.TrailingNewline {
			c.problem(file, "%q: trailing_newline=%v does not match the text", tc.Name, *tc.TrailingNewline)
		}
		if tc.PreambleContains != "" && !strings.Contains(text, tc.PreambleContains) {
			c.problem(file, "%q: text does not contain preamble %q", tc.Name, tc.PreambleContains)
		}
		if tc.FooterPrefix != "" && !strings.Contains(text, strings.ReplaceAll(tc.FooterPrefix, "\n", eolOf(tc.EOL))) {
			c.problem(file, "%q: text does not contain footer %q", tc.Name, tc.FooterPrefix)
		}
		titles := tc.LaneTitles
		for _, l := range tc.Lanes {
			titles = append(titles, l.Title)
		}
		for _, t := range titles {
			if !strings.Contains(text, "## "+t) {
				c.problem(file, "%q: no lane heading %q in the text", tc.Name, t)
			}
		}
		if tc.LaneCardCounts != nil && tc.LaneTitles != nil && len(tc.LaneCardCounts) != len(tc.LaneTitles) {
			c.problem(file, "%q: lane_card_counts and lane_titles differ in length", tc.Name)
		}
	}
}

func eolOf(eol string) string {
	if eol == "" {
		return "\n"
	}
	return eol
}

func checkEOL(c *familyCtx, file, name, text, eol string) {
	switch eol {
	case "\n":
		if strings.Contains(text, "\r") {
			c.problem(file, "%q: eol is LF but the text has CR (was the fixture normalised by git?)", name)
		}
	case "\r\n":
		if strings.Count(text, "\n") != strings.Count(text, "\r\n") {
			c.problem(file, "%q: eol is CRLF but the text has a bare LF (was the fixture normalised by git?)", name)
		}
	}
}

// ---- canvas ----------------------------------------------------------

func (c *familyCtx) canvasRead(file string, data []byte) {
	var doc struct {
		Cases []struct {
			Name       string           `json:"name"`
			Fixture    string           `json:"fixture"`
			Inline     *string          `json:"inline"`
			Exact      *string          `json:"exact"`
			StrictJSON *bool            `json:"strict_json"`
			Heal       *json.RawMessage `json:"heal"`
			Read       string           `json:"read"`
			NodeIDs    []string         `json:"node_ids"`
		} `json:"cases"`
	}
	if json.Unmarshal(data, &doc) != nil {
		return
	}
	names := map[string]bool{}
	for _, tc := range doc.Cases {
		if names[tc.Name] {
			c.problem(file, "duplicate case name %q", tc.Name)
		}
		names[tc.Name] = true
		var text string
		switch {
		case tc.Fixture != "" && tc.Inline != nil:
			c.problem(file, "%q: fixture and inline are exclusive", tc.Name)
			continue
		case tc.Fixture != "":
			b, ok := c.readFixture(file, tc.Fixture)
			if !ok {
				continue
			}
			text = string(b)
		case tc.Inline != nil:
			text = *tc.Inline
		}
		if tc.Exact != nil && text != *tc.Exact {
			c.problem(file, "%q: fixture bytes differ from \"exact\"", tc.Name)
		}
		if tc.StrictJSON != nil && json.Valid([]byte(text)) != *tc.StrictJSON {
			c.problem(file, "%q: strict_json=%v but encoding/json says %v", tc.Name, *tc.StrictJSON, !*tc.StrictJSON)
		}
		if tc.Heal != nil && string(*tc.Heal) != "null" {
			var healed string
			if json.Unmarshal(*tc.Heal, &healed) == nil {
				if !json.Valid([]byte(healed)) {
					c.problem(file, "%q: healed text is not valid JSON", tc.Name)
				}
				if strings.ReplaceAll(healed, ",", "") != strings.ReplaceAll(text, ",", "") {
					c.problem(file, "%q: healing may only add commas", tc.Name)
				}
			}
		}
		if tc.Read == "ok" && tc.StrictJSON != nil && *tc.StrictJSON && tc.NodeIDs != nil {
			var top struct {
				Nodes []struct {
					ID any `json:"id"`
				} `json:"nodes"`
			}
			if json.Unmarshal([]byte(text), &top) == nil && len(tc.NodeIDs) > len(top.Nodes) {
				c.problem(file, "%q: expects %d nodes but the text has %d", tc.Name, len(tc.NodeIDs), len(top.Nodes))
			}
		}
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
