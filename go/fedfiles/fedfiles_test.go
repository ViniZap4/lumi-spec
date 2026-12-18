package fedfiles

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

const dir = "../../vectors/fedfiles/"

func load(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile(dir + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

// expandHex turns a hex string or a list of segments (hex strings and
// {repeat, count}) into bytes.
func expandHex(t *testing.T, raw json.RawMessage) []byte {
	t.Helper()
	var s string
	if json.Unmarshal(raw, &s) == nil {
		b, err := hex.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	var segs []json.RawMessage
	if err := json.Unmarshal(raw, &segs); err != nil {
		t.Fatal(err)
	}
	var out []byte
	for _, sg := range segs {
		var rep struct {
			Repeat string `json:"repeat"`
			Count  int    `json:"count"`
		}
		if json.Unmarshal(sg, &rep) == nil && rep.Count > 0 {
			b, err := hex.DecodeString(rep.Repeat)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, bytes.Repeat(b, rep.Count)...)
			continue
		}
		out = append(out, expandHex(t, sg)...)
	}
	return out
}

// TestRefsVectors runs vectors/fedfiles/refs.json.
func TestRefsVectors(t *testing.T) {
	var doc struct {
		Books map[string][]string `json:"books"`
		Cases []struct {
			Name        string         `json:"name"`
			Files       string         `json:"files"`
			Note        string         `json:"note"`
			Body        string         `json:"body"`
			Frontmatter map[string]any `json:"frontmatter"`
			Expect      []string       `json:"expect"`
		} `json:"cases"`
	}
	load(t, "refs.json", &doc)
	if len(doc.Cases) < 20 {
		t.Fatalf("too few cases: %d", len(doc.Cases))
	}
	for _, c := range doc.Cases {
		book := doc.Books[c.Files]
		if book == nil {
			t.Fatalf("%s: unknown book %q", c.Name, c.Files)
		}
		atts := map[string]bool{}
		for _, p := range book {
			if IsAttachment(p) {
				atts[p] = true
			}
		}
		got := Refs(c.Note, c.Body, c.Frontmatter, book, atts)
		if !reflect.DeepEqual(got, c.Expect) {
			t.Errorf("%s: got %q, want %q", c.Name, got, c.Expect)
		}
	}
}

// TestEligibilityVectors runs vectors/fedfiles/eligibility.json.
func TestEligibilityVectors(t *testing.T) {
	var doc struct {
		Allowlist []string `json:"allowlist"`
		Cases     []struct {
			Name string `json:"name"`
			World
			Expect Result `json:"expect"`
		} `json:"cases"`
	}
	load(t, "eligibility.json", &doc)
	if !reflect.DeepEqual(doc.Allowlist, Allowlist) {
		t.Fatalf("allowlist %v, want %v", doc.Allowlist, Allowlist)
	}
	if len(doc.Cases) < 15 {
		t.Fatalf("too few cases: %d", len(doc.Cases))
	}
	for _, c := range doc.Cases {
		got := Eligible(c.World)
		if !reflect.DeepEqual(got, c.Expect) {
			t.Errorf("%s:\n got  %+v\n want %+v", c.Name, got, c.Expect)
		}
		// Every file is classified exactly once.
		if len(got.Eligible)+len(got.Excluded) != len(c.Files) {
			t.Errorf("%s: %d classified, %d files", c.Name, len(got.Eligible)+len(got.Excluded), len(c.Files))
		}
	}
}

// TestFramesVectors runs vectors/fedfiles/frames.json: encode and decode
// of frames 13–19 and the decode errors with their caps.
func TestFramesVectors(t *testing.T) {
	var doc struct {
		Caps   map[string]int               `json:"caps"`
		Enums  map[string]map[string]uint64 `json:"enums"`
		Frames []struct {
			Name       string          `json:"name"`
			Frame      json.RawMessage `json:"frame"`
			Hex        json.RawMessage `json:"hex"`
			DecodeOnly bool            `json:"decode_only"`
		} `json:"frames"`
		Errors []struct {
			Name  string          `json:"name"`
			Hex   json.RawMessage `json:"hex"`
			Error string          `json:"error"`
		} `json:"decode_errors"`
	}
	load(t, "frames.json", &doc)
	wantCaps := map[string]int{"max_path_bytes": MaxPathBytes, "hash_bytes": HashBytes, "max_manifest_page": MaxManifestPage,
		"max_manifest_entries": MaxManifest, "chunk_bytes": ChunkBytes, "max_want_bytes": MaxWantBytes}
	if !reflect.DeepEqual(doc.Caps, wantCaps) {
		t.Fatalf("caps %v, want %v", doc.Caps, wantCaps)
	}
	for kind, m := range map[string]map[uint64]string{"frame": typeNames, "reason": RemoveReasons, "code": NackCodes, "state": AckStates, "cause": SkipCauses} {
		if len(doc.Enums[kind]) != len(m) {
			t.Fatalf("enum %s: %v vs %v", kind, doc.Enums[kind], m)
		}
		for name, code := range doc.Enums[kind] {
			if m[code] != name {
				t.Fatalf("enum %s: %s=%d, reference %q", kind, name, code, m[code])
			}
		}
	}
	types := map[string]bool{}
	for _, c := range doc.Frames {
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(c.Frame, &raw); err != nil {
			t.Fatal(err)
		}
		if d, ok := raw["data"]; ok {
			s, _ := json.Marshal(hex.EncodeToString(expandHex(t, d)))
			raw["data"] = s
		}
		norm, _ := json.Marshal(raw)
		var want Frame
		if err := json.Unmarshal(norm, &want); err != nil {
			t.Fatal(err)
		}
		types[want.Type] = true
		wire := expandHex(t, c.Hex)
		got, err := Decode(wire)
		if err != nil {
			t.Errorf("%s: decode: %v", c.Name, err)
			continue
		}
		if want.Type == "fileManifest" && want.Entries == nil {
			want.Entries = []FileMeta{}
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: decode\n got  %+v\n want %+v", c.Name, got, want)
		}
		if c.DecodeOnly {
			continue
		}
		enc, err := Encode(want)
		if err != nil {
			t.Errorf("%s: encode: %v", c.Name, err)
			continue
		}
		if !bytes.Equal(enc, wire) {
			t.Errorf("%s: encode\n got  %x\n want %x", c.Name, enc, wire)
		}
	}
	if len(types) != 7 {
		t.Errorf("frames cover %d of 7 types", len(types))
	}
	errs := map[string]error{"truncated": ErrTruncated, "cap": ErrCap, "invalid": ErrInvalid}
	for _, c := range doc.Errors {
		_, err := Decode(expandHex(t, c.Hex))
		if !errors.Is(err, errs[c.Error]) {
			t.Errorf("%s: got %v, want %s", c.Name, err, c.Error)
		}
	}
}

// TestFramesEncodeRefusesWhatDecodeRefuses: a sender never emits a frame
// that would close the link.
func TestFramesEncodeRefusesWhatDecodeRefuses(t *testing.T) {
	h := strings.Repeat("ab", 32)
	busy := uint64(10)
	for _, f := range []Frame{
		{Type: "nope"},
		{Type: "fileRemove", Path: "", Reason: "deleted"},
		{Type: "fileRemove", Path: strings.Repeat("a", MaxPathBytes+1), Reason: "deleted"},
		{Type: "fileRemove", Path: "a.png", Reason: "gone"},
		{Type: "fileAnnounce", Path: "a.png", SHA256: "abcd"},
		{Type: "blobWant", Path: "a.png", SHA256: h, Length: 0},
		{Type: "blobWant", Path: "a.png", SHA256: h, Length: MaxWantBytes + 1},
		{Type: "blobChunk", Path: "a.png", SHA256: h, Data: ""},
		{Type: "blobChunk", Path: "a.png", SHA256: h, Data: strings.Repeat("00", ChunkBytes+1)},
		{Type: "blobNack", Path: "a.png", SHA256: h, Code: "busy"},
		{Type: "blobNack", Path: "a.png", SHA256: h, Code: "unavailable", Retry: &busy},
		{Type: "fileAck", Path: "a.png", SHA256: h, State: "skipped"},
		{Type: "fileAck", Path: "a.png", SHA256: h, State: "present", Cause: "scan"},
		{Type: "fileManifest", Entries: make([]FileMeta, MaxManifestPage+1)},
	} {
		if b, err := Encode(f); err == nil {
			t.Errorf("%+v encoded to %x", f, b)
		}
	}
}

// TestTransferVectors runs vectors/fedfiles/transfer.json.
func TestTransferVectors(t *testing.T) {
	var doc struct {
		ChunkBytes int `json:"chunk_bytes"`
		MaxWant    int `json:"max_want_bytes"`
		Lifetime   int `json:"partial_lifetime_seconds"`
		Chunks     []struct {
			Name   string `json:"name"`
			Want   Span   `json:"want"`
			Expect []Span `json:"expect"`
		} `json:"chunks"`
		Resume []struct {
			Name    string  `json:"name"`
			Partial Partial `json:"partial"`
			Expect  struct {
				Action string `json:"action"`
				Want   Span   `json:"want"`
			} `json:"expect"`
		} `json:"resume"`
		Receive []struct {
			Name    string  `json:"name"`
			Receipt Receipt `json:"receipt"`
			Expect  struct {
				Ack   string `json:"ack"`
				Cause string `json:"cause"`
			} `json:"expect"`
		} `json:"receive"`
	}
	load(t, "transfer.json", &doc)
	if doc.ChunkBytes != ChunkBytes || doc.MaxWant != MaxWantBytes || doc.Lifetime != PartialLifetimeSeconds {
		t.Fatalf("constants %d %d %d", doc.ChunkBytes, doc.MaxWant, doc.Lifetime)
	}
	for _, c := range doc.Chunks {
		if got := Chunks(c.Want); !reflect.DeepEqual(got, c.Expect) {
			t.Errorf("chunks %s: got %v, want %v", c.Name, got, c.Expect)
		}
	}
	for _, c := range doc.Resume {
		act, w := Resume(c.Partial)
		if act != c.Expect.Action || w != c.Expect.Want {
			t.Errorf("resume %s: got %s %v, want %s %v", c.Name, act, w, c.Expect.Action, c.Expect.Want)
		}
	}
	causes := map[string]bool{}
	for _, c := range doc.Receive {
		ack, cause := Receive(c.Receipt)
		if ack != c.Expect.Ack || cause != c.Expect.Cause {
			t.Errorf("receive %s: got %s/%s, want %s/%s", c.Name, ack, cause, c.Expect.Ack, c.Expect.Cause)
		}
		causes[cause] = true
	}
	var all []string
	for _, c := range SkipCauses {
		all = append(all, c)
	}
	sort.Strings(all)
	for _, c := range all {
		if !causes[c] {
			t.Errorf("receive vectors never produce cause %q", c)
		}
	}
}
