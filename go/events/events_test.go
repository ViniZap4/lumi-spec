package events

import (
	"encoding/json"
	"os"
	"testing"
)

type sigDoc struct {
	Tolerance int `json:"tolerance_seconds"`
	Sign      []struct {
		Name      string   `json:"name"`
		Secrets   []string `json:"secrets"`
		ID        string   `json:"id"`
		Timestamp int64    `json:"timestamp"`
		Body      string   `json:"body"`
		Expect    string   `json:"expect"`
	} `json:"sign"`
	Verify []struct {
		Name      string   `json:"name"`
		Secrets   []string `json:"secrets"`
		ID        string   `json:"id"`
		Timestamp string   `json:"timestamp"`
		Signature string   `json:"signature"`
		Body      string   `json:"body"`
		Now       int64    `json:"now"`
		Seen      []string `json:"seen"`
		Expect    string   `json:"expect"`
	} `json:"verify"`
}

func keys(t *testing.T, ss []string) [][]byte {
	t.Helper()
	var out [][]byte
	for _, s := range ss {
		k, err := DecodeSecret(s)
		if err != nil {
			t.Fatalf("%s: %v", s, err)
		}
		out = append(out, k)
	}
	return out
}

// TestSignatureVectors runs vectors/events/signature.json.
func TestSignatureVectors(t *testing.T) {
	b, err := os.ReadFile("../../vectors/events/signature.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc sigDoc
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Tolerance != Tolerance {
		t.Fatalf("tolerance %d, want %d", doc.Tolerance, Tolerance)
	}
	if len(doc.Sign) < 4 || len(doc.Verify) < 20 {
		t.Fatalf("too few cases: %d sign, %d verify", len(doc.Sign), len(doc.Verify))
	}
	for _, c := range doc.Sign {
		if got := SignatureHeader(keys(t, c.Secrets), c.ID, c.Timestamp, []byte(c.Body)); got != c.Expect {
			t.Errorf("sign %s:\n got  %s\n want %s", c.Name, got, c.Expect)
		}
	}
	for _, c := range doc.Verify {
		seen := map[string]bool{}
		for _, s := range c.Seen {
			seen[s] = true
		}
		got := Verify(keys(t, c.Secrets), c.ID, c.Timestamp, c.Signature, []byte(c.Body), c.Now, func(id string) bool { return seen[id] })
		if got != c.Expect {
			t.Errorf("verify %s: got %s, want %s", c.Name, got, c.Expect)
		}
	}
}

func TestDecodeSecretRefusesGarbage(t *testing.T) {
	for _, s := range []string{"", "whsec_", "whsec_***"} {
		if _, err := DecodeSecret(s); err == nil {
			t.Errorf("%q decoded", s)
		}
	}
}
