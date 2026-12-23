package access

import "strings"

// Several organizations on one server (docs/SPEC-ENTERPRISE.md §22).

// TenantGroup is a group and the one organization it belongs to.
type TenantGroup struct {
	Org     string   `json:"org"`
	Slug    string   `json:"slug"`
	Members []string `json:"members"`
}

// TenantBook is a book: Org is set exactly for group and org books.
type TenantBook struct {
	Kind  string `json:"kind"`
	Org   string `json:"org,omitempty"`
	Owner string `json:"owner"`
	// Grants are subjects ("org:<id>" or "group:<id>") that hold a role that reads.
	Grants []string `json:"grants,omitempty"`
}

// Server is every organization a server holds.
type Server struct {
	Orgs   map[string]map[string]string `json:"orgs"` // org -> username -> role
	Groups map[string]TenantGroup       `json:"groups"`
	Books  map[string]TenantBook        `json:"books"`
	// Trusts maps a peer URL to the organization holding the live trust.
	Trusts map[string]string `json:"trusts"`
}

// orgsOf lists the organizations a person belongs to.
func (s *Server) orgsOf(user string) map[string]bool {
	out := map[string]bool{}
	for org, members := range s.Orgs {
		if _, ok := members[user]; ok {
			out[org] = true
		}
	}
	return out
}

// Subject checks a grant or folder subject ("org:<id>" or "group:<id>")
// on a book (§22.2 rule 3): "ok", "book_kind" or "unknown_group". An
// outside subject answers like one that does not exist.
func (s *Server) Subject(book, subject string) string {
	b := s.Books[book]
	if b.Kind == "personal" {
		return "book_kind"
	}
	org, isOrg := strings.CutPrefix(subject, "org:")
	if !isOrg {
		g, ok := s.Groups[strings.TrimPrefix(subject, "group:")]
		if !ok {
			return "unknown_group"
		}
		org = g.Org
	}
	allowed := s.orgsOf(b.Owner)
	if b.Org != "" {
		allowed = map[string]bool{b.Org: true}
	}
	if !allowed[org] {
		return "unknown_group"
	}
	return "ok"
}

// OrgGrantApplies tells whether a grant to org reaches user (rule 8).
func (s *Server) OrgGrantApplies(org, user string) bool {
	switch s.Orgs[org][user] {
	case "owner", "admin", "member":
		return true
	}
	return false
}

// GrantAccess tells whether the grants on a book let user read it. With several
// organizations a grant counts only while Subject would take it: one left by the
// former organization of the owner gives nothing (rules 3 and 4).
func (s *Server) GrantAccess(book, user string) bool {
	for _, subject := range s.Books[book].Grants {
		if len(s.Orgs) > 1 && s.Subject(book, subject) != "ok" {
			continue
		}
		if org, ok := strings.CutPrefix(subject, "org:"); ok {
			if s.OrgGrantApplies(org, user) {
				return true
			}
		} else if contains(s.Groups[strings.TrimPrefix(subject, "group:")].Members, user) {
			return true
		}
	}
	return false
}

// CallerOrg answers the singular /api/org routes (§22.4): the caller's
// organization, "not_found" or "org_ambiguous".
func (s *Server) CallerOrg(user string) string {
	mine := s.orgsOf(user)
	if len(mine) > 1 {
		return "org_ambiguous"
	}
	for org := range mine {
		return org
	}
	return "not_found"
}

// CreateOrg answers which organization an admin create that names none
// belongs to (§22.4): the only one, "org_required" or "org_ambiguous".
func (s *Server) CreateOrg() string {
	if len(s.Orgs) > 1 {
		return "org_ambiguous"
	}
	for org := range s.Orgs {
		return org
	}
	return "org_required"
}

// AdminSees tells whether user, as an admin of org, sees the metadata of
// a book (§22.2 rule 6).
func (s *Server) AdminSees(org, user, book string) bool {
	if r := s.Orgs[org][user]; r != "owner" && r != "admin" {
		return false
	}
	b := s.Books[book]
	if b.Org != "" {
		return b.Org == org
	}
	mine := s.orgsOf(b.Owner)
	return len(mine) == 1 && mine[org]
}

// RemoteGroup tells whether an incoming "<slug>@this server" subject from
// home reaches user (§22.7): only through groups of the organization that
// trusts home, or of the only organization.
func (s *Server) RemoteGroup(home, slug, user string) bool {
	org := s.Trusts[home]
	if org == "" {
		if len(s.Orgs) != 1 {
			return false
		}
		org = s.CreateOrg()
	}
	for _, g := range s.Groups {
		if g.Org == org && g.Slug == slug && contains(g.Members, user) {
			return true
		}
	}
	return false
}
