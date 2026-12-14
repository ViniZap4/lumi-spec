// Package access is the reference for lumi's enterprise access model
// (docs/SPEC-ENTERPRISE.md §4, §6, §8): the effective capabilities of a
// user in a book from direct membership, group grants, the organization
// grant and the owning group's owners, the ceilings that clamp them, and
// the level of each path under restricted folders. It also checks group
// tree edits (depth and cycles) and grant authorisation (no escalation).
// Vectors: vectors/access.
//
// Paths are compared after Fold. The server applies Unicode NFC first;
// the vectors use precomposed text, so Fold here only lower-cases.
package access

import (
	"sort"
	"strings"
)

// MaxDepth is the deepest a group may sit (a root group is depth 1).
const MaxDepth = 5

// Vocabulary is every capability the vectors expand wildcards against,
// in the order of SPEC.md "Capability vocabulary".
var Vocabulary = []string{
	"note.read", "note.create", "note.edit", "note.delete", "note.move", "note.comment",
	"members.invite", "members.manage", "roles.manage",
	"vault.manage", "vault.export", "vault.federate",
	"audit.read", "folder.manage", "book.kind",
}

var (
	archiveKeep  = []string{"note.read", "vault.export", "audit.read"}
	readOnlyKeep = []string{"note.read", "note.comment", "vault.export"}
	mirrorKeep   = []string{"note.read", "vault.export"}
)

// Group is a node of the group tree.
type Group struct {
	ID      string            `json:"id"`
	Parent  *string           `json:"parent"`
	Members map[string]string `json:"members,omitempty"` // username -> owner|maintainer|member
}

// Book is the book under test.
type Book struct {
	Kind       string `json:"kind"` // standard|personal|group|org
	Owner      string `json:"owner"`
	OwnerGroup string `json:"owner_group,omitempty"`
	ReadOnly   bool   `json:"read_only,omitempty"`
	Archived   bool   `json:"archived,omitempty"`
	Mirror     bool   `json:"mirror,omitempty"`
}

// Grant is a book grant to a group ("group:<id>") or the organization ("org").
type Grant struct {
	Subject   string `json:"subject"`
	Role      string `json:"role"`
	NoInherit bool   `json:"no_inherit,omitempty"`
}

// ACL is one allow-list row of a restricted folder.
type ACL struct {
	Subject string `json:"subject"` // user:<name> | group:<id> | org
	Level   string `json:"level"`   // read | write
}

// Rule is a restricted folder.
type Rule struct {
	Prefix string `json:"prefix"`
	Allow  []ACL  `json:"allow"`
}

// World is everything the resolver reads.
type World struct {
	Org     map[string]string   `json:"org"` // username -> owner|admin|member|guest; null = no organization
	Groups  []Group             `json:"groups,omitempty"`
	Roles   map[string][]string `json:"roles"`
	Book    Book                `json:"book"`
	Members map[string]string   `json:"members,omitempty"` // username -> role name
	Grants  []Grant             `json:"grants,omitempty"`
	Folders []Rule              `json:"folders,omitempty"`
}

// Agent is an lpk_ token acting for the user (docs/SPEC-AI.md §3).
type Agent struct {
	Scope  string `json:"scope"`  // read | write | destructive
	Policy string `json:"policy"` // off | read | allowed
}

// Result is the resolver's answer.
type Result struct {
	Caps     []string          `json:"caps"`
	Level    string            `json:"level"` // admin|edit|comment|read|none
	ReadOnly bool              `json:"read_only"`
	Via      []string          `json:"via"`
	Ceilings []string          `json:"ceilings"`
	Paths    map[string]string `json:"paths,omitempty"` // path -> none|read|write
}

// Fold is the path comparison form (§8.3), NFC assumed.
func Fold(p string) string { return strings.ToLower(p) }

// Has reports whether a capability set (wildcards allowed) grants c,
// with the semantics of server/internal/domain CapabilitySet.Has.
func Has(set []string, c string) bool {
	for _, g := range set {
		if g == "*" || g == c {
			return true
		}
		if strings.HasSuffix(g, ".*") {
			prefix := strings.TrimSuffix(g, "*")
			if strings.HasPrefix(c, prefix) && len(c) > len(prefix) {
				return true
			}
		}
	}
	return false
}

// Covers reports whether set grants every entry of other (wildcards
// included), like domain CapabilitySet.Covers.
func Covers(set, other []string) bool {
	for _, c := range other {
		if !Has(set, c) {
			return false
		}
	}
	return true
}

// expand returns the vocabulary entries a set grants, in vocabulary order.
func expand(set []string) []string {
	out := []string{}
	for _, c := range Vocabulary {
		if Has(set, c) {
			out = append(out, c)
		}
	}
	return out
}

func intersect(a, keep []string) []string {
	out := []string{}
	for _, c := range a {
		for _, k := range keep {
			if c == k {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func (w *World) group(id string) *Group {
	for i := range w.Groups {
		if w.Groups[i].ID == id {
			return &w.Groups[i]
		}
	}
	return nil
}

// inSubtree reports whether user is a member of group root or, when
// inherit is set, of any descendant of it. The walk up from each group is
// capped at MaxDepth+1 steps, so a corrupt tree cannot loop.
func (w *World) inSubtree(user, root string, inherit bool) bool {
	for _, g := range w.Groups {
		if _, ok := g.Members[user]; !ok {
			continue
		}
		if g.ID == root {
			return true
		}
		if !inherit {
			continue
		}
		cur := g.Parent
		for steps := 0; cur != nil && steps <= MaxDepth; steps++ {
			if *cur == root {
				return true
			}
			p := w.group(*cur)
			if p == nil {
				break
			}
			cur = p.Parent
		}
	}
	return false
}

// orgMember reports whether the user receives organization grants
// (owner, admin or member; never guest, §6.2).
func (w *World) orgMember(user string) bool {
	if w.Org == nil {
		return false
	}
	switch w.Org[user] {
	case "owner", "admin", "member":
		return true
	}
	return false
}

func (w *World) subjectApplies(subject, user string, inherit bool) bool {
	switch {
	case subject == "org":
		return w.orgMember(user)
	case strings.HasPrefix(subject, "group:"):
		return w.inSubtree(user, strings.TrimPrefix(subject, "group:"), inherit)
	case strings.HasPrefix(subject, "user:"):
		return strings.TrimPrefix(subject, "user:") == user
	}
	return false
}

// base is the union of every applicable source (§6.2) and the sorted
// via list.
func (w *World) base(user string) ([]string, []string) {
	var caps []string
	via := map[string]bool{}
	add := func(role, why string) {
		rc, ok := w.Roles[role]
		if !ok || len(expand(rc)) == 0 {
			return
		}
		caps = append(caps, rc...)
		via[why] = true
	}
	if user == w.Book.Owner {
		add("Admin", "owner")
	}
	if w.Book.Kind == "personal" {
		// Owner only: every grant and every other member row is ignored.
		if r, ok := w.Members[user]; ok && user == w.Book.Owner {
			add(r, "direct")
		}
		return expand(caps), sortedKeys(via)
	}
	if r, ok := w.Members[user]; ok {
		add(r, "direct")
	}
	for _, g := range w.Grants {
		if g.Subject == "org" {
			if w.Org != nil && w.orgMember(user) {
				add(g.Role, "org")
			}
			continue
		}
		if strings.HasPrefix(g.Subject, "group:") && w.subjectApplies(g.Subject, user, !g.NoInherit) {
			add(g.Role, g.Subject)
		}
	}
	if w.Book.Kind == "group" && w.Book.OwnerGroup != "" {
		if g := w.group(w.Book.OwnerGroup); g != nil && g.Members[user] == "owner" {
			add("Admin", "group-owner:"+g.ID)
		}
	}
	return expand(caps), sortedKeys(via)
}

func sortedKeys(m map[string]bool) []string {
	out := []string{}
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Resolve answers the effective access of user in the world's book, with
// the level of each path (§6.3, §6.6, §8.3).
func Resolve(w World, user string, agent *Agent, paths []string) Result {
	caps, via := w.base(user)
	ceil := map[string]bool{}
	clamp := func(keep []string, name string) {
		next := intersect(caps, keep)
		if len(next) < len(caps) {
			ceil[name] = true
		}
		caps = next
	}
	hadManage := contains(caps, "vault.manage")
	if w.Book.Archived {
		clamp(archiveKeep, "archived")
	}
	if w.Book.ReadOnly && !hadManage {
		clamp(readOnlyKeep, "read_only_book")
	}
	if w.Book.Mirror {
		clamp(mirrorKeep, "mirror")
	}
	if agent != nil {
		clamp(agentKeep(agent), "agent")
	}
	r := Result{Caps: caps, Via: via, Ceilings: sortedKeys(ceil)}
	switch {
	case contains(caps, "vault.manage"):
		r.Level = "admin"
	case contains(caps, "note.edit"):
		r.Level = "edit"
	case contains(caps, "note.comment"):
		r.Level = "comment"
	case contains(caps, "note.read"):
		r.Level = "read"
	default:
		r.Level = "none"
	}
	r.ReadOnly = contains(caps, "note.read") && !contains(caps, "note.edit")
	if len(paths) > 0 {
		r.Paths = map[string]string{}
		for _, p := range paths {
			r.Paths[p] = w.pathLevel(user, caps, p)
		}
	}
	return r
}

// agentKeep is scopeCaps ∩ policyCaps ∩ note.* (docs/SPEC-AI.md §3).
func agentKeep(a *Agent) []string {
	scope := map[string][]string{
		"read":        {"note.read"},
		"write":       {"note.read", "note.create", "note.edit", "note.comment"},
		"destructive": {"note.read", "note.create", "note.edit", "note.comment", "note.delete", "note.move"},
	}[a.Scope]
	switch a.Policy {
	case "allowed":
		return scope
	case "read":
		return intersect(scope, []string{"note.read"})
	}
	return []string{}
}

var levelRank = map[string]int{"none": 0, "read": 1, "write": 2}

// FolderLevel is folder(u, b, p) of §8.3: the minimum over every rule
// matching the path of the best allow row that applies to the user. The
// owner of a standard or personal book is on every allow-list; on group
// and org books nobody is implicitly.
func (w *World) FolderLevel(user, path string) string {
	fp := Fold(path)
	level := "write"
	for _, rule := range w.Folders {
		if !strings.HasPrefix(fp, Fold(rule.Prefix)) {
			continue
		}
		l := "none"
		if user == w.Book.Owner && (w.Book.Kind == "standard" || w.Book.Kind == "personal") {
			l = "write"
		} else {
			for _, a := range rule.Allow {
				if w.subjectApplies(a.Subject, user, true) && levelRank[a.Level] > levelRank[l] {
					l = a.Level
				}
			}
		}
		if levelRank[l] < levelRank[level] {
			level = l
		}
	}
	return level
}

func (w *World) pathLevel(user string, caps []string, path string) string {
	if !contains(caps, "note.read") {
		return "none"
	}
	f := w.FolderLevel(user, path)
	switch {
	case f == "none":
		return "none"
	case f == "read" || !contains(caps, "note.edit"):
		return "read"
	}
	return "write"
}

// Node is a group in a tree edit case.
type Node struct {
	ID     string  `json:"id"`
	Parent *string `json:"parent"`
}

// TreeOp is a create or a re-parent.
type TreeOp struct {
	Kind   string  `json:"kind"` // create | reparent
	ID     string  `json:"id"`
	Parent *string `json:"parent"`
}

// ApplyTree checks one edit of the group tree (§4.2). It returns the
// depth of every group after the edit, or an error code: group_cycle,
// group_depth, unknown_group, group_exists.
func ApplyTree(nodes []Node, op TreeOp) (map[string]int, string) {
	parent := map[string]*string{}
	for _, n := range nodes {
		parent[n.ID] = n.Parent
	}
	switch op.Kind {
	case "create":
		if _, ok := parent[op.ID]; ok {
			return nil, "group_exists"
		}
	case "reparent":
		if _, ok := parent[op.ID]; !ok {
			return nil, "unknown_group"
		}
	default:
		return nil, "unknown_op"
	}
	if op.Parent != nil {
		if _, ok := parent[*op.Parent]; !ok {
			return nil, "unknown_group"
		}
		// A cycle: the new parent is the group itself or one of its descendants.
		cur := op.Parent
		for steps := 0; cur != nil && steps <= len(parent)+1; steps++ {
			if *cur == op.ID {
				return nil, "group_cycle"
			}
			cur = parent[*cur]
		}
	}
	parent[op.ID] = op.Parent
	depth := map[string]int{}
	for id := range parent {
		d := 1
		cur := parent[id]
		for cur != nil {
			d++
			if d > len(parent)+1 {
				return nil, "group_cycle"
			}
			cur = parent[*cur]
		}
		if d > MaxDepth {
			return nil, "group_depth"
		}
		depth[id] = d
	}
	return depth, ""
}

// GrantAction is a grant someone tries to create or change.
type GrantAction struct {
	Subject string `json:"subject"` // group:<id> | org
	Role    string `json:"role"`
}

// AuthorizeGrant checks a grant by actor (§6.1): "ok" or an error code:
// book_kind, org_required, unknown_group, unknown_role, forbidden.
func AuthorizeGrant(w World, actor string, g GrantAction) string {
	if w.Book.Kind == "personal" {
		return "book_kind"
	}
	switch {
	case g.Subject == "org":
		if w.Org == nil {
			return "org_required"
		}
	case strings.HasPrefix(g.Subject, "group:"):
		if w.group(strings.TrimPrefix(g.Subject, "group:")) == nil {
			return "unknown_group"
		}
	default:
		return "unknown_group"
	}
	role, ok := w.Roles[g.Role]
	if !ok {
		return "unknown_role"
	}
	eff := Resolve(w, actor, nil, nil).Caps
	if !contains(eff, "members.manage") {
		return "forbidden"
	}
	if actor == w.Book.Owner {
		return "ok"
	}
	// Wildcard entries are structural: only the owner may grant them, so a
	// role never reaches capabilities added to the vocabulary later.
	for _, c := range role {
		if c == "*" || strings.HasSuffix(c, ".*") {
			return "forbidden"
		}
	}
	if !Covers(eff, role) {
		return "forbidden"
	}
	return "ok"
}
