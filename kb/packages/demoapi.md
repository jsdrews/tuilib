---
type: Go Package
title: demoapi
description: 'Package demoapi is a fake API to build TUIs against: applications that can be listed, filtered, paged and sorted, and jobs that run against them and finish after real time has passed.'
resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/demoapi
tags:
- go-package
- tuilib
generated:
  by: okfgen/0.2
  at: '2026-12-29T19:37:36Z'
sources:
- id: tuilib-demoapi-source
  resource: https://github.com/jsdrews/tuilib/tree/v0.49.0/demoapi
  title: github.com/jsdrews/tuilib/demoapi source @ v0.49.0
x-okfgen-import-path: github.com/jsdrews/tuilib/demoapi
---

# demoapi

Package `github.com/jsdrews/tuilib/demoapi`.

## Package documentation

Package demoapi is a fake API to build TUIs against: applications that can be
listed, filtered, paged and sorted, and jobs that run against them and finish
after real time has passed.

It is a fixture. It has no authentication, it will fail or stall a request on
request, and the binary binds loopback on purpose. Do not deploy it.

### Why it is a handler

New returns an http.Handler rather than running a server, which is what lets one
fixture serve four uses:

    srv := httptest.NewServer(demoapi.New(demoapi.Options{Seed: 7}))  // tests
    client := demoapi.Client(demoapi.New(demoapi.Options{}))          // examples, no socket
    go run ./demoapi/cmd/demoapi                                      // a terminal
    import "github.com/jsdrews/tuilib/demoapi"                        // another project

A main cannot be shared. A handler can be shared four ways.

### Why it has no dependencies

Standard library only, plus pkg/query from this module. The cost of a package
here is not compile time — Go builds what is imported — it is go.mod: anything
demoapi required, every consumer of tuilib would require. The day this needs a
third-party import it should become a nested module.

### Latency and failure are per-request

Every endpoint honours ?latency=, ?fail= and ?flaky=. Per-request rather than
server-wide because the orderings worth testing are the asymmetric ones:
a slow reply to an abandoned filter arriving after a fast reply to the current
one is what source.Deliver's generation check exists for, and one knob for the
whole server cannot express it.

    GET /apps?q=eu&latency=900ms    // the abandoned query
    GET /apps?q=euro                // what the user actually typed

### Scenario knobs

Beyond latency and failure, the fixture can reproduce the behaviours a per-row
activity indicator has to survive. Each is a query parameter on the request it
applies to, or — where the effect has to outlive one request — an endpoint under
/chaos/.

The shape follows Argo CD, because that is the API the activity feature was
found wanting against. Sync is a comparison (Synced, OutOfSync) and never an
activity; work in progress is Phase. The three ways a client learns an operation
ended are all here, one per verb:

    POST /apps/{id}/sync                   // fire-and-observe: 202 at once, Phase says Running
    GET  /apps/{id}?refresh=normal         // blocking: held until reconciled, the app shows nothing
    GET  /jobs/{job}                       // job handle: the id the 202 returned

    GET  /apps/{id}?refresh=1&takes=5s     // how long the refresh holds the connection
    GET  /apps?stale=2s                    // a replica that has not caught up
    POST /apps/{id}/sync?reconcile=2s      // accepted now, reported later
    POST /apps/{id}/sync?blackhole=1       // accepted, given an id, dropped
    POST /apps/{id}/sync?say=Superseded    // a status no predicate was written for
    POST /apps/{id}/sync?phases=a,b,c      // a status that moves while it works
    POST /apps/{id}/sync?takes=800ms       // how long the work runs
    GET  /jobs?status=running              // the busy set as its own collection
    POST /chaos/down?for=5s                // every read 503s until it passes
    POST /chaos/delete/{id}                // a row leaves the set
    POST /chaos/spawn?id=X&busy=1          // a row arrives, already working

### Elasticsearch search

POST /logs-app/_search answers like Elasticsearch over a growing log index:
the 10,000-hit window, search_after with a required tiebreaker, totals that stop
counting, refresh, and documents ingested late. See es.go.

### AWX job events

Under /api/v2/jobs/ the fixture answers like AWX's job endpoints — counter
ranges, page mode capped at 200, stdout and outcome filters, a running job whose
late-saved events leave holes and whose event processing trails its status.
See awx.go.

Alternating ?stale= with a fresh read is how a read path that goes *backwards*
is reproduced — busy, settled, busy — which no client-side generation check can
repair, because neither reply overtook the other. Deleting an id and spawning it
again is how key reuse is reproduced.

### The world advances on the clock

A job started at T finishes at T+4s because four seconds passed, not because
four requests arrived — so a curl in another terminal sees the same world a TUI
does. Nothing runs in the background; each read applies whatever became due.
Options.Now pins the clock for a test, and the same code path serves both.

## Dependencies

It imports [pkg/query](/packages/pkg-query.md). Imported by [demoapi/cmd/demoapi](/packages/demoapi-cmd-demoapi.md). Used by the examples [examples/liveops](/examples/liveops.md), [examples/remotedata/anchored](/examples/remotedata-anchored.md), [examples/remotedata/events](/examples/remotedata-events.md), [examples/remotedata/records](/examples/remotedata-records.md).

## Exported API

```go
const SyncSynced = "Synced" ...
const PhaseRunning = "Running" ...
const JobRunning = "running" ...
const DefaultApps = 5000
const DefaultSchedule = 6 * time.Second
const EnvBase = "TUILIB_DEMO_API"
var ErrNoSuchApp = errors.New("no such application") ...
func Client(h http.Handler) *http.Client
func New(opts Options) http.Handler
type App struct{ ... }
type Job struct{ ... }
type Options struct{ ... }
type Target struct{ ... }
    func From(opts Options) Target
```

Source: [demoapi](https://github.com/jsdrews/tuilib/tree/v0.49.0/demoapi) at v0.49.0.
