package ops

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestCanonicalLinkURL_Security pins the refusals that keep secrets and
// non-https schemes out of issue frontmatter (SPEC-PROJECTS §3.4).
func TestCanonicalLinkURL_Security(t *testing.T) {
	cases := []struct {
		in, want, reason string
	}{
		{"https://forge.example/acme/app", "https://forge.example/acme/app", ""},
		{"  HTTPS://Forge.Example:443/acme/App  ", "https://forge.example/acme/App", ""},
		{"https://forge.example", "https://forge.example/", ""},
		{"https://forge.example?x=1#y", "https://forge.example/?x=1#y", ""},
		{"https://forge.example:8443/a", "https://forge.example:8443/a", ""},
		{"https://[2001:DB8::1]:8443/a", "https://[2001:db8::1]:8443/a", ""},
		{"https://intranet/a%20b", "https://intranet/a%20b", ""},
		{"http://forge.example/a", "", LinkErrScheme},
		{"javascript:alert(1)", "", LinkErrScheme},
		{"data:text/html,x", "", LinkErrScheme},
		{"file:///etc/passwd", "", LinkErrScheme},
		{"https://user:pw@forge.example/a", "", LinkErrCredentials},
		{"https://user@forge.example/a", "", LinkErrCredentials},
		{"https://forge.example/a?private_token=abc", "", LinkErrCredentials},
		{"https://forge.example/a?x=1&Access_Token=abc", "", LinkErrCredentials},
		{"https://cdn.example/f?X-Amz-Signature=ab", "", LinkErrCredentials},
		{"https://app.example/cb#access_token=abc", "", LinkErrCredentials},
		{"https://lumi.example/api/calendars/lpc_0123456789abcdefXYZ.ics", "", LinkErrCredentials},
		{"https://forge.example/a b", "", LinkErrMalformed},
		{"https://forge.example/ação", "", LinkErrMalformed},
		{"https://forge.example/a%zz", "", LinkErrMalformed},
		{"https://-bad.example/", "", LinkErrMalformed},
		{"https://forge.example:0/", "", LinkErrMalformed},
		{"https://forge.example:99999/", "", LinkErrMalformed},
		{"https:/forge.example/a", "", LinkErrMalformed},
		{"https://", "", LinkErrMalformed},
		{"forge.example/a", "", LinkErrMalformed},
		{"https://forge.example/<script>", "", LinkErrMalformed},
		{"https://forge.example/" + strings.Repeat("a", IssueLinkURLMax), "", LinkErrTooLong},
	}
	for _, c := range cases {
		got, reason := CanonicalLinkURL(c.in)
		if got != c.want || reason != c.reason {
			t.Errorf("%q: got (%q, %q), want (%q, %q)", c.in, got, reason, c.want, c.reason)
		}
	}
}

func TestIssueLinkOf_Classify(t *testing.T) {
	cases := []struct {
		item                   string
		kind, repo, ref, label string
	}{
		{"https://forge.example/acme/app/commit/0123456789ABCDEF0123456789abcdef01234567", LinkCommit, "acme/app", "0123456", "acme/app@0123456"},
		{"https://git.example/grp/sub/app/-/commit/abcdef1", LinkCommit, "grp/sub/app", "abcdef1", "grp/sub/app@abcdef1"},
		{"https://forge.example/acme/app/commits/abcdef12", LinkCommit, "acme/app", "abcdef1", "acme/app@abcdef1"},
		{"https://forge.example/acme/app/pull/12", LinkPR, "acme/app", "#12", "acme/app#12"},
		{"https://forge.example/acme/app/pull/12/files", LinkPR, "acme/app", "#12", "acme/app#12"},
		{"https://git.example/grp/app/-/merge_requests/7", LinkPR, "grp/app", "#7", "grp/app#7"},
		{"https://code.example/acme/app/pulls/3", LinkPR, "acme/app", "#3", "acme/app#3"},
		{"https://code.example/projects/acme/repos/app/pull-requests/4", LinkPR, "projects/acme/repos/app", "#4", "projects/acme/repos/app#4"},
		{"https://forge.example/acme/app.git", LinkRepo, "acme/app", "", "acme/app"},
		{"https://forge.example/acme/app", LinkURL, "", "", "forge.example/acme/app"},
		{"https://forge.example/acme/app/", LinkURL, "", "", "forge.example/acme/app"},
		{"https://forge.example/app.git", LinkURL, "", "", "forge.example/app.git"},
		{"https://git.example/grp/sub/app.git", LinkRepo, "grp/sub/app", "", "grp/sub/app"},
		{"https://forge.example/acme/pull/12", LinkURL, "", "", "forge.example/acme/pull/12"},
		{"https://forge.example/acme/app/commit/xyz", LinkURL, "", "", "forge.example/acme/app/commit/xyz"},
		{"https://docs.example/", LinkURL, "", "", "docs.example"},
		{"https://docs.example/guide/a/b?x=1#h", LinkURL, "", "", "docs.example/guide/a/b"},
		{"[Build log](https://ci.example/runs/981)", LinkURL, "", "", "Build log"},
		{`[Fix \[x\] (b)](https://forge.example/acme/app/pull/12)`, LinkPR, "acme/app", "#12", "Fix [x] (b)"},
	}
	for _, c := range cases {
		l, ok := IssueLinkOf(c.item)
		if !ok || l.Kind != c.kind || l.Repo != c.repo || l.Ref != c.ref || l.Label != c.label {
			t.Errorf("%q: got %+v ok=%v, want kind=%s repo=%s ref=%s label=%s", c.item, l, ok, c.kind, c.repo, c.ref, c.label)
		}
	}
	for _, bad := range []string{"", "[](https://a.example/)", "[t](http://a.example/)", "[t]https://a.example/", "[a[b](https://a.example/)", "ftp://a.example/"} {
		if _, ok := IssueLinkOf(bad); ok {
			t.Errorf("%q: read as a link", bad)
		}
	}
}

func TestIssueLinkItemRoundTrip(t *testing.T) {
	for _, title := range []string{"plain", `a\b`, "[x]", "ação 🚀", "]("} {
		item := renderLinkItem("https://a.example/x", title)
		l, ok := IssueLinkOf(item)
		if !ok || l.Title != title || l.URL != "https://a.example/x" {
			t.Errorf("%q → %q → %+v ok=%v", title, item, l, ok)
		}
	}
}

func TestIssueLinkLimits(t *testing.T) {
	var items []string
	for i := 0; i < IssueLinksMax; i++ {
		items = append(items, "https://a.example/"+strings.Repeat("x", 3)+string(rune('a'+i%26))+string(rune('a'+i/26)))
	}
	meta := map[string]any{"lumi": "issue", "links": linkAny(items)}
	_, err := Run("issue.link.add", "", json.RawMessage(`{"url":"https://b.example/"}`), Ctx{Kind: "markdown", Meta: meta})
	if err == nil || err.Details["reason"] != LinkErrTooMany {
		t.Fatalf("33rd link: %v", err)
	}
	// already there: still idempotent at the cap
	out, err := Run("issue.link.add", "", json.RawMessage(`{"url":"`+items[0]+`"}`), Ctx{Kind: "markdown", Meta: meta})
	if err != nil || out.Meta != nil {
		t.Fatalf("re-add at the cap: %v %+v", err, out)
	}
	long := []string{}
	for i := 0; i < 5; i++ {
		long = append(long, "https://a.example/"+strings.Repeat(string(rune('a'+i)), 900))
	}
	meta = map[string]any{"lumi": "issue", "links": linkAny(long)}
	_, err = Run("issue.link.add", "", json.RawMessage(`{"url":"https://a.example/`+strings.Repeat("z", 900)+`"}`), Ctx{Kind: "markdown", Meta: meta})
	if err == nil || err.Details["reason"] != LinkErrTooLarge {
		t.Fatalf("over 4 KB: %v", err)
	}
	_, err = Run("issue.link.add", "", json.RawMessage(`{"url":"https://a.example/","title":"`+strings.Repeat("é", IssueLinkTitleMax+1)+`"}`), Ctx{Kind: "markdown", Meta: map[string]any{"lumi": "issue"}})
	if err == nil || err.Details["reason"] != LinkErrTitle {
		t.Fatalf("long title: %v", err)
	}
	_, err = Run("issue.link.add", "", json.RawMessage(`{"url":"https://a.example/"}`), Ctx{Kind: "board", Meta: map[string]any{"lumi": "issue"}})
	if err == nil || err.Code != ErrWrongKind {
		t.Fatalf("board: %v", err)
	}
}

func linkAny(s []string) []any {
	out := make([]any, len(s))
	for i := range s {
		out[i] = s[i]
	}
	return out
}
