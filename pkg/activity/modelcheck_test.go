//go:build modelcheck

// Bounded model check of the row-activity Set against a small model of the
// server and the network. The Set under test is the real one: every step calls
// Dispatch / Done / BeginRead / Accept / ObserveRows exactly as pkg/table's
// Dispatch, Done, BeginRead and ApplyRead do. Only the server and the wire are
// modelled, and the checker explores every order of their steps breadth-first,
// so a counterexample is a shortest one.
//
// Run: go test -tags modelcheck ./pkg/activity -run TestModelCheck -v
// See .cursor/skills/verify-activity/SKILL.md.
package activity

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
)

const key = "app"

// Server phases. Queued is a write the server accepted that its reconciler has
// not picked up yet: reads still report the old status.
const (
	idle = iota
	queued
	running
)

var phaseName = [...]string{"idle", "queued", "running"}

type cfg struct {
	name     string
	settle   int  // Options.Settle
	lag      int  // reads the server may serve post-ack while still queued; must be <= settle
	revision bool // Options.Revision supplied (status carries a finish counter)
	fifo     bool // reads are served in the order they were issued
	modes    []Mode
	maxOps   int
	maxReads int
	maxExt   int // syncs the server starts on its own
	inflight int // polls that may be outstanding at once (pkg/poll keeps one)
}

type wireRead struct {
	live, served, quiet bool
	n                   int // R1, R2, … in issue order
	rd                  Read
	phase, rev          int // snapshot, set when served
}

// env is the server and the wire. A value type, so copying it copies all of it.
type env struct {
	phase, rev int
	userRun    bool // the run in progress was started by the user's request
	lagUsed    int

	req     int // 0 none, 1 in flight, 2 answered
	applied bool
	mode    Mode
	op      Op
	ops     int
	acked   bool

	// userWork: the user's request is open, or the work it started has not
	// finished. failedAfterAck: a read failed while an acknowledged Observed
	// claim was waiting on reads — the documented case where it is withdrawn.
	userWork, failedAfterAck bool

	reads                [2]wireRead
	readsIssued, extUsed int
	quietReads           int
}

type node struct {
	s      Set
	e      env
	parent *node
	step   string
}

func cloneSet(s Set) Set {
	c := s
	c.busy = make(map[string]State, len(s.busy))
	for k, v := range s.busy {
		c.busy[k] = v
	}
	c.expected = make(map[string]claim, len(s.expected))
	for k, v := range s.expected {
		c.expected[k] = v
	}
	if s.scope != nil {
		c.scope = make(map[string]bool, len(s.scope))
		for k, v := range s.scope {
			c.scope[k] = v
		}
	}
	if s.statuses != nil {
		c.statuses = make(map[string]string, len(s.statuses))
		for k, v := range s.statuses {
			c.statuses[k] = v
		}
	}
	return c
}

// fingerprint is the Set's logical state (no times, no spinner) plus env, with
// operation ids renamed to "current" / "earlier" so equal states from
// different branches collide.
func fingerprint(n *node) string {
	var b strings.Builder
	s, e := n.s, n.e
	opName := func(id uint64) string {
		switch {
		case id == 0:
			return "v1"
		case id == e.op.id:
			return "cur"
		default:
			return "old"
		}
	}
	keys := func(m map[string]State) []string {
		out := make([]string, 0, len(m))
		for k := range m {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}
	for _, k := range keys(s.busy) {
		fmt.Fprintf(&b, "b%s=%s;", k, s.busy[k].Label)
	}
	for k, c := range s.expected {
		fmt.Fprintf(&b, "c%s=%s,%q,%d,%s,%d,%v,%d,%d,%v,%v;", k, c.st.Label, c.at, c.spare, opName(c.op), c.mode, c.acked,
			int64(c.ackAt)-int64(s.clock), int64(c.from)-int64(s.clock), c.seen, c.judged)
	}
	for k, v := range s.statuses {
		fmt.Fprintf(&b, "st%s=%q;", k, v)
	}
	fmt.Fprintf(&b, "|%v,%v,%d,%d,%v|", s.held, s.failing, int64(s.applied)-int64(s.clock), int64(s.obsAt)-int64(s.clock), s.fromRd)
	re := e
	re.op = Op{}
	for i := range re.reads {
		if re.reads[i].live {
			re.reads[i].rd = Read{at: uint64(int64(re.reads[i].rd.at) - int64(s.clock) + 1000)}
		}
	}
	fmt.Fprintf(&b, "%+v", re)
	return b.String()
}

var errRead = errors.New("read failed")
var errRefused = errors.New("409 conflict")

func status(c cfg, phase, rev int) (label string, busy bool, r string) {
	label = "Synced"
	if phase == running {
		label, busy = "Running", true
	}
	if c.revision {
		r = fmt.Sprint(rev)
	}
	return label, busy, r
}

func (e *env) quiescent() bool {
	return !e.userWork && e.req != 1 && e.phase == idle
}

func (e *env) disturb() {
	e.quietReads = 0
	for i := range e.reads {
		e.reads[i].quiet = false
	}
}

// successors lists every step enabled in n.
func successors(c cfg, n *node) []*node {
	var out []*node
	add := func(step string, f func(s *Set, e *env)) {
		s, e := cloneSet(n.s), n.e
		f(&s, &e)
		out = append(out, &node{s: s, e: e, parent: n, step: step})
	}

	e := n.e
	// The user dispatches a verb on the row (table.Dispatch).
	if e.req != 1 && !e.userWork && e.ops < c.maxOps && e.phase == idle {
		for _, m := range c.modes {
			m := m
			name := map[Mode]string{Observed: "Observed", Held: "Held"}[m]
			add("user dispatches "+map[Mode]string{Observed: "an", Held: "a"}[m]+" "+name+" verb: Dispatch([app], \"Running\", "+name+")", func(s *Set, e *env) {
				op, _ := s.Dispatch([]string{key}, "Running", m)
				e.op, e.mode, e.req, e.applied, e.acked, e.ops = op, m, 1, false, false, e.ops+1
				e.userWork, e.failedAfterAck = true, false
				e.disturb()
			})
		}
	}
	// The request reaches the server.
	if e.req == 1 && !e.applied {
		if e.mode == Observed {
			if c.lag == 0 {
				add("server accepts the request and starts the run: status Running", func(s *Set, e *env) {
					e.applied, e.phase, e.userRun = true, running, true
				})
			} else {
				add("server accepts the request (work queued for the reconciler)", func(s *Set, e *env) {
					e.applied, e.phase, e.userRun, e.lagUsed = true, queued, true, 0
				})
			}
		} else {
			add("server starts the held request (nothing shows on the row)", func(s *Set, e *env) { e.applied = true })
		}
	}
	if e.phase == queued {
		add("server's reconciler starts the run: status Running", func(s *Set, e *env) { e.phase = running })
	}
	if e.phase == running {
		add("server finishes the run: status Synced", func(s *Set, e *env) {
			e.phase, e.rev = idle, e.rev+1
			if e.userRun {
				e.userRun = false
				if e.mode == Observed {
					e.userWork = false
				}
			}
		})
	}
	if e.phase == idle && !e.userWork && e.req != 1 && e.extUsed < c.maxExt {
		add("server starts a sync of its own: status Running", func(s *Set, e *env) {
			e.phase, e.extUsed = running, e.extUsed+1
			e.disturb()
		})
	}
	// The request's reply arrives (screen calls table.Done).
	if e.req == 1 && e.applied {
		add("request answers OK: Done(op, nil)", func(s *Set, e *env) {
			s.Done(e.op, nil)
			e.req, e.acked = 2, true
			if e.mode == Held {
				e.userWork = false
			}
		})
	}
	if e.req == 1 && !e.applied {
		add("request is refused: Done(op, 409)", func(s *Set, e *env) {
			s.Done(e.op, errRefused)
			e.req, e.userWork = 2, false
		})
	}
	// Reads.
	live := 0
	for _, r := range e.reads {
		if r.live {
			live++
		}
	}
	for i := range e.reads {
		i := i
		r := e.reads[i]
		if !r.live {
			if e.readsIssued < c.maxReads && live < c.inflight {
				add(fmt.Sprintf("poll R%d issued: BeginRead()", e.readsIssued+1), func(s *Set, e *env) {
					e.reads[i] = wireRead{live: true, rd: s.BeginRead(), quiet: e.quiescent(), n: e.readsIssued + 1}
					e.readsIssued++
				})
			}
			break // one free slot is enough; slots are symmetric
		}
	}
	for i := range e.reads {
		i := i
		r := e.reads[i]
		if !r.live {
			continue
		}
		label := fmt.Sprintf("R%d", r.n)
		if !r.served {
			ok := true
			if c.fifo {
				for j := range e.reads {
					if j != i && e.reads[j].live && !e.reads[j].served && e.reads[j].rd.at < r.rd.at {
						ok = false
					}
				}
			}
			if e.phase == queued && e.acked && e.mode == Observed && e.lagUsed >= c.lag {
				ok = false // the reconciler's lag is at most c.lag post-ack reads
			}
			if ok {
				add(fmt.Sprintf("server answers poll %s from its current state (%s)", label, phaseName[e.phase]), func(s *Set, e *env) {
					e.reads[i].served, e.reads[i].phase, e.reads[i].rev = true, e.phase, e.rev
					if e.phase == queued && e.acked {
						e.lagUsed++
					}
				})
			}
		} else {
			add(fmt.Sprintf("poll %s lands showing %s: ApplyRead", label, phaseName[r.phase]), func(s *Set, e *env) {
				rr := e.reads[i]
				e.reads[i] = wireRead{}
				if s.Accept(rr.rd, nil) {
					l, b, rv := status(c, rr.phase, rr.rev)
					s.ObserveRows([]string{key}, func(int) (string, bool, string) { return l, b, rv })
					if rr.quiet {
						e.quietReads++
					}
				}
			})
		}
		add(fmt.Sprintf("poll %s fails: ApplyRead(err)", label), func(s *Set, e *env) {
			rr := e.reads[i]
			e.reads[i] = wireRead{}
			s.Accept(rr.rd, errRead)
			if e.userWork && e.acked && e.mode == Observed {
				e.failedAfterAck = true
			}
		})
	}
	return out
}

type violation struct {
	name, harm string
	n          *node
}

// check returns every property n breaks.
func check(c cfg, n *node) []violation {
	var out []violation
	_, shown := n.s.State(key)
	e := n.e
	if e.userWork && !e.failedAfterAck && !shown {
		out = append(out, violation{"NoFalseIdle",
			"the row stops spinning while the user's request is open or its work is queued or running", n})
	}
	if e.quiescent() && e.quietReads > c.settle && shown {
		out = append(out, violation{"NoStuckSpinner",
			fmt.Sprintf("the row still spins after %d successful polls issued once the work was over", e.quietReads), n})
	}
	return out
}

func trace(n *node) []string {
	var steps []string
	for ; n.parent != nil; n = n.parent {
		steps = append(steps, n.step)
	}
	for i, j := 0, len(steps)-1; i < j; i, j = i+1, j-1 {
		steps[i], steps[j] = steps[j], steps[i]
	}
	return steps
}

var properties = []string{"NoFalseIdle", "NoStuckSpinner"}

// explore walks every reachable state breadth-first and returns the shortest
// counterexample to each property. A state that breaks a property is not
// expanded, so one bug does not bury another behind it.
func explore(c cfg) (int, map[string]violation) {
	root := &node{s: New(Options{Settle: c.settle})}
	// The table has been populated once: the row is known and Synced.
	l, b, rv := status(c, idle, 0)
	root.s.ObserveRows([]string{key}, func(int) (string, bool, string) { return l, b, rv })
	seen := map[string]bool{fingerprint(root): true}
	found := map[string]violation{}
	queue := []*node{root}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		if vs := check(c, n); len(vs) > 0 {
			for _, v := range vs {
				if _, ok := found[v.name]; !ok {
					found[v.name] = v
				}
			}
			continue
		}
		for _, m := range successors(c, n) {
			fp := fingerprint(m)
			if !seen[fp] {
				seen[fp] = true
				queue = append(queue, m)
			}
		}
	}
	return len(seen), found
}

// configs is every scope checked. Three scopes:
//
//   - clean: one operation, no sync the server starts itself, and polls
//     answered in the order they were issued. This is where a broken guard in
//     the Set shows up.
//   - earlier-run: a second operation and a server-started sync, so a poll
//     can report a run that is not the user's (#140, #139).
//   - reordered-polls: one operation, two polls in flight answered in either
//     order. Under reconciler lag (settle >= 1) it fails, and that is a known
//     limit, not a bug: two polls both issued after the answer, the later one
//     answered from older state. Ordering by issue is all a client can do.
//
// The expected outcome of every config is testdata/modelcheck.golden.
func configs() []cfg {
	both := []Mode{Observed, Held}
	type shape struct {
		scope           string
		ops, ext, polls int
		fifo            bool
		reads           int
	}
	shapes := []shape{
		{"clean", 1, 0, 1, true, 5},
		{"clean", 1, 0, 2, true, 5},
		{"earlier-run", 2, 1, 1, true, 4},
		{"reordered-polls", 1, 0, 2, false, 4},
	}
	var out []cfg
	for _, sh := range shapes {
		for _, rev := range []bool{false, true} {
			for _, sl := range [][2]int{{0, 0}, {1, 1}, {2, 2}} {
				out = append(out, cfg{
					name: fmt.Sprintf("%s/polls=%d revision=%v settle=%d lag=%d",
						sh.scope, sh.polls, rev, sl[0], sl[1]),
					settle: sl[0], lag: sl[1], revision: rev, fifo: sh.fifo, inflight: sh.polls,
					modes: both, maxOps: sh.ops, maxReads: sh.reads, maxExt: sh.ext,
				})
			}
		}
	}
	return out
}

var (
	update = flag.Bool("update", false, "rewrite testdata/modelcheck.golden from this run")
	outTo  = flag.String("out", "", "also write this run's result to the named file")
)

const golden = "testdata/modelcheck.golden"

// TestModelCheck explores every config and compares the outcome — pass, or the
// shortest counterexample to each property — with the golden file. Any
// difference fails: a new counterexample is a new bug (or a model change), and
// a vanished one means a finding was fixed and the golden needs -update.
func TestModelCheck(t *testing.T) {
	cs := configs()
	type result struct {
		states int
		found  map[string]violation
	}
	results := make([]result, len(cs))
	var wg sync.WaitGroup
	for i, c := range cs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			states, found := explore(c)
			results[i] = result{states, found}
		}()
	}
	wg.Wait()
	var b strings.Builder
	for i, c := range cs {
		states, found := results[i].states, results[i].found
		if len(found) == 0 {
			fmt.Fprintf(&b, "== %s: PASS (%d states)\n", c.name, states)
			continue
		}
		fmt.Fprintf(&b, "== %s: FAIL (%d states)\n", c.name, states)
		for _, p := range properties {
			v, ok := found[p]
			if !ok {
				continue
			}
			fmt.Fprintf(&b, "   %s: %s\n", v.name, v.harm)
			for i, s := range trace(v.n) {
				fmt.Fprintf(&b, "   %2d. %s\n", i+1, s)
			}
			_, shown := v.n.s.State(key)
			fmt.Fprintf(&b, "   => spinner shown: %v; server %s\n", shown, phaseName[v.n.e.phase])
		}
	}
	got := b.String()
	if *outTo != "" {
		if err := os.WriteFile(*outTo, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s", golden)
		return
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("%v (run with -update to create it)", err)
	}
	if got != string(want) {
		gl, wl := strings.Split(got, "\n"), strings.Split(string(want), "\n")
		for i := 0; i < len(gl) || i < len(wl); i++ {
			var g, w string
			if i < len(gl) {
				g = gl[i]
			}
			if i < len(wl) {
				w = wl[i]
			}
			if g != w {
				t.Errorf("first difference from %s at line %d:\n  want: %s\n  got:  %s", golden, i+1, w, g)
				break
			}
		}
		t.Errorf("full result of this run:\n%s", got)
	}
}
