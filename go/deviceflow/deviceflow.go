// Package deviceflow is the reference for lumi's device authorization
// flow (docs/SPEC-ENTERPRISE.md §11): the state machine of one device
// code, the verify rate limiter of an approving session, and user-code
// normalisation. Vectors: vectors/device-flow.
//
// Times are seconds since the code was created.
package deviceflow

import "strings"

const (
	// ExpiresIn is the lifetime of a device code, in seconds.
	ExpiresIn = 600
	// Interval is the initial polling interval, in seconds.
	Interval = 5
	// SlowDownStep is added to the interval on every slow_down.
	SlowDownStep = 5
	// VerifyWindow and VerifyMaxFailures bound wrong user codes per session.
	VerifyWindow      = 600
	VerifyMaxFailures = 5
)

// Alphabet is the user-code alphabet (RFC 8628 §6.1: no vowels, no digits).
const Alphabet = "BCDFGHJKLMNPQRSTVWXZ"

// Code is the server-side state of one device code.
type Code struct {
	State    string `json:"state"` // pending|approved|denied|consumed|expired
	Interval int    `json:"interval"`
	LastPoll *int   `json:"last_poll"`
	User     string `json:"user,omitempty"`
}

// New returns a fresh pending code.
func New() *Code { return &Code{State: "pending", Interval: Interval} }

// Event is one thing that happens to a code.
type Event struct {
	T    int    `json:"t"`
	Op   string `json:"op"`             // poll | poll_unknown | approve | deny
	User string `json:"user,omitempty"` // approve
}

// Answer is what the server answers to an event.
type Answer struct {
	Result string `json:"result"` // authorization_pending|slow_down|token|access_denied|expired_token|invalid_grant|ok|invalid_user_code
	User   string `json:"user,omitempty"`
}

// Step applies one event and returns the answer.
func (c *Code) Step(e Event) Answer {
	if e.Op == "poll_unknown" {
		return Answer{Result: "invalid_grant"}
	}
	if e.T >= ExpiresIn && (c.State == "pending" || c.State == "approved" || c.State == "denied") {
		c.State = "expired"
	}
	switch e.Op {
	case "approve", "deny":
		if c.State != "pending" {
			return Answer{Result: "invalid_user_code"}
		}
		if e.Op == "approve" {
			c.State, c.User = "approved", e.User
		} else {
			c.State = "denied"
		}
		return Answer{Result: "ok"}
	case "poll":
		switch c.State {
		case "expired":
			return Answer{Result: "expired_token"}
		case "consumed":
			return Answer{Result: "invalid_grant"}
		case "denied":
			c.State = "consumed"
			return Answer{Result: "access_denied"}
		}
		early := c.LastPoll != nil && e.T < *c.LastPoll+c.Interval
		t := e.T
		c.LastPoll = &t
		if early {
			c.Interval += SlowDownStep
			return Answer{Result: "slow_down"}
		}
		if c.State == "approved" {
			c.State = "consumed"
			return Answer{Result: "token", User: c.User}
		}
		return Answer{Result: "authorization_pending"}
	}
	return Answer{Result: "invalid_op"}
}

// Limiter counts wrong user codes of one approving session.
type Limiter struct {
	failures []int
}

// Verify records a verify attempt at time t with the given outcome and
// returns ok, invalid_user_code or rate_limited. While the window holds
// VerifyMaxFailures failures every attempt is rate_limited and not counted.
func (l *Limiter) Verify(t int, valid bool) string {
	kept := l.failures[:0]
	for _, f := range l.failures {
		if f > t-VerifyWindow {
			kept = append(kept, f)
		}
	}
	l.failures = kept
	if len(l.failures) >= VerifyMaxFailures {
		return "rate_limited"
	}
	if valid {
		return "ok"
	}
	l.failures = append(l.failures, t)
	return "invalid_user_code"
}

// NormalizeUserCode upper-cases the input, drops "-" and spaces, and
// returns the 8-character code, or "" when it is not one.
func NormalizeUserCode(in string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(in) {
		switch {
		case r == '-' || r == ' ':
			continue
		case strings.ContainsRune(Alphabet, r):
			b.WriteRune(r)
		default:
			return ""
		}
	}
	if b.Len() != 8 {
		return ""
	}
	return b.String()
}

// FormatUserCode shows a normalised code as XXXX-XXXX.
func FormatUserCode(code string) string {
	if len(code) != 8 {
		return code
	}
	return code[:4] + "-" + code[4:]
}
