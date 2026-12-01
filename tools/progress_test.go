package tools

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// progressLog collects progress notifications, either as a test client's
// handler or as a reporter's sender.
type progressLog struct {
	mu    sync.Mutex
	notes []mcp.ProgressNotificationParams
	err   error // returned by send, to simulate a failing session
}

func (l *progressLog) add(_ context.Context, req *mcp.ProgressNotificationClientRequest) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.notes = append(l.notes, *req.Params)
}

func (l *progressLog) send(_ context.Context, p *mcp.ProgressNotificationParams) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.notes = append(l.notes, *p)
	return l.err
}

func (l *progressLog) snapshot() []mcp.ProgressNotificationParams {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]mcp.ProgressNotificationParams(nil), l.notes...)
}

// connectProgressClient connects an in-memory client that records
// progress notifications to srv.
func connectProgressClient(t *testing.T, srv *mcp.Server) (*mcp.ClientSession, *progressLog) {
	t.Helper()
	ctx := context.Background()
	t1, t2 := mcp.NewInMemoryTransports()
	ss, err := srv.Connect(ctx, t1, nil)
	if err != nil {
		t.Fatalf("server.Connect: %v", err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	log := &progressLog{}
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "v0.0.1"},
		&mcp.ClientOptions{ProgressNotificationHandler: log.add})
	cs, err := client.Connect(ctx, t2, nil)
	if err != nil {
		t.Fatalf("client.Connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs, log
}

// waitForNotes waits until log holds at least n notifications; the
// client handles notifications asynchronously, so they can trail the
// tool result. It fails the test if they never arrive.
func waitForNotes(t *testing.T, log *progressLog, n int) []mcp.ProgressNotificationParams {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		notes := log.snapshot()
		if len(notes) >= n {
			return notes
		}
		if time.Now().After(deadline) {
			t.Fatalf("got %d progress notifications, want at least %d", len(notes), n)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// assertTokenAndIncreasing checks every note carries token (compared as
// text, since JSON decoding may change its Go type) and that progress
// strictly increases.
func assertTokenAndIncreasing(t *testing.T, notes []mcp.ProgressNotificationParams, token any) {
	t.Helper()
	for i, n := range notes {
		if fmt.Sprint(n.ProgressToken) != fmt.Sprint(token) {
			t.Errorf("note %d token = %v, want %v", i, n.ProgressToken, token)
		}
		if i > 0 && n.Progress <= notes[i-1].Progress {
			t.Errorf("note %d progress %v after %v, want strictly increasing", i, n.Progress, notes[i-1].Progress)
		}
	}
}

// TestProgressReporter_Heartbeat: the reporter notifies once at start
// and once per tick, with its token, its message, and strictly increasing
// progress; close stops the tick source. Ticks are driven by the test, so
// no wall-clock timing is involved.
func TestProgressReporter_Heartbeat(t *testing.T) {
	log := &progressLog{}
	ticks := make(chan time.Time) // unbuffered: each send waits for the heartbeat to take it
	stopped := false
	p := startProgressReporter(context.Background(), log.send, "tok-1", "slow: working", ticks, func() { stopped = true })
	ticks <- time.Time{}
	ticks <- time.Time{}
	p.close() // waits for the heartbeat, so the second tick's send is done

	notes := log.snapshot()
	if len(notes) != 3 {
		t.Fatalf("got %d notifications, want 3 (start + 2 ticks)", len(notes))
	}
	assertTokenAndIncreasing(t, notes, "tok-1")
	for i, n := range notes {
		if n.Message != "slow: working" {
			t.Errorf("note %d message = %q, want the reporter's message", i, n.Message)
		}
	}
	if !stopped {
		t.Error("close did not stop the tick source")
	}
}

// TestProgressReporter_StepUpdatesMessage: step notifies with its
// message, and later notifications repeat it.
func TestProgressReporter_StepUpdatesMessage(t *testing.T) {
	log := &progressLog{}
	ticks := make(chan time.Time)
	p := startProgressReporter(context.Background(), log.send, 3, "start", ticks, func() {})
	p.step("one done")
	ticks <- time.Time{}
	p.close()

	var got []string
	for _, n := range log.snapshot() {
		got = append(got, n.Message)
	}
	if want := []string{"start", "one done", "one done"}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("messages = %q, want %q", got, want)
	}
	assertTokenAndIncreasing(t, log.snapshot(), 3)
}

// TestProgressReporter_SendErrorsAreAdvisory: a session that fails every
// send neither stops the reporter nor surfaces an error; later steps and
// heartbeats are still attempted.
func TestProgressReporter_SendErrorsAreAdvisory(t *testing.T) {
	log := &progressLog{err: errors.New("connection closed")}
	ticks := make(chan time.Time)
	p := startProgressReporter(context.Background(), log.send, "t", "start", ticks, func() {})
	p.step("after a failed send")
	ticks <- time.Time{}
	p.close()
	if n := len(log.snapshot()); n != 3 {
		t.Errorf("attempted %d sends, want 3: a failed send must not stop later ones", n)
	}
}

// TestProgressReporter_NilRequestIsNoOp: a nil request (direct calls, as
// in the handler tests) yields a reporter that starts no heartbeat
// goroutine and sends nothing.
func TestProgressReporter_NilRequestIsNoOp(t *testing.T) {
	for name, req := range map[string]*mcp.CallToolRequest{
		"nil request": nil,
		"no session":  {Params: &mcp.CallToolParamsRaw{Name: "x"}},
	} {
		p := newProgressReporter(context.Background(), req, "x")
		if p.send != nil || p.done != nil {
			t.Errorf("%s: reporter has a sender or heartbeat, want a no-op", name)
		}
		p.step("y")
		p.close() // must return at once: there is no goroutine to wait for
		if p.progress != 0 {
			t.Errorf("%s: progress = %v after step, want 0 (nothing sent)", name, p.progress)
		}
	}
}

// TestProgressReporter_TokenOnlyOverMCP: over a real MCP session, a call
// without a progress token gets no notifications and a call with one
// does. The tokenless call runs first; a session delivers notifications
// in order, so once the tokened call's note arrives, any stray note from
// the tokenless call would already be in the log.
func TestProgressReporter_TokenOnlyOverMCP(t *testing.T) {
	srv := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "v0"}, nil)
	mcp.AddTool(srv, &mcp.Tool{Name: "work"}, func(ctx context.Context, req *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		prog := newProgressReporter(ctx, req, "work: started")
		defer prog.close()
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "ok"}}}, nil, nil
	})
	cs, log := connectProgressClient(t, srv)

	if _, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "work", Arguments: map[string]any{}}); err != nil {
		t.Fatalf("CallTool without token: %v", err)
	}
	params := &mcp.CallToolParams{Name: "work", Arguments: map[string]any{}}
	params.SetProgressToken("tok-2")
	if _, err := cs.CallTool(context.Background(), params); err != nil {
		t.Fatalf("CallTool with token: %v", err)
	}
	notes := waitForNotes(t, log, 1)
	assertTokenAndIncreasing(t, notes, "tok-2") // a tokenless note would carry no token
	if notes[0].Message != "work: started" {
		t.Errorf("message = %q, want the reporter's message", notes[0].Message)
	}
}

// TestDistillGroupLearners_ReportsProgress: group_learners over MCP with
// a progress token notifies with that token while it groups, so the
// embedding pass that first triggered the timeout keeps the call alive.
func TestDistillGroupLearners_ReportsProgress(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // isolate from the real global config
	vault, _ := distillRunFixture(t)
	d := &Distill{synth: testSynth{}, vaultPath: vault, ghRunner: newFakeGH(t, 11)}
	runID := scopeRunID(t, d)

	srv := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "v0"}, nil)
	mcp.AddTool(srv, &mcp.Tool{Name: "group_learners"}, d.GroupLearners)
	cs, log := connectProgressClient(t, srv)

	params := &mcp.CallToolParams{Name: "group_learners", Arguments: map[string]any{"run_id": runID}}
	params.SetProgressToken(9)
	res, err := cs.CallTool(context.Background(), params)
	if err != nil || res.IsError {
		t.Fatalf("CallTool(group_learners): err %v, result %+v", err, res)
	}
	notes := waitForNotes(t, log, 1)
	assertTokenAndIncreasing(t, notes, 9)
	for i, n := range notes {
		if !strings.HasPrefix(n.Message, "group_learners: grouping ") {
			t.Errorf("note %d message = %q, want the grouping message", i, n.Message)
		}
	}
}

// TestDistillRollingPR_ReportsProgressPerTheme: rolling_pr over MCP
// reports one progress notification per finished theme, naming the count
// done, with the call's token and strictly increasing progress, so a
// client that resets its timeout on progress keeps a many-theme run alive.
func TestDistillRollingPR_ReportsProgressPerTheme(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // isolate from the real global config
	vault, _ := distillRunFixture(t)
	d := &Distill{synth: testSynth{}, vaultPath: vault, ghRunner: newFakeGH(t, 11)}
	runID := scopeRunID(t, d)
	if res, _, err := d.GroupLearners(context.Background(), nil, DistillGroupInput{RunID: runID}); err != nil || res.IsError {
		t.Fatalf("GroupLearners: err %v, result %+v", err, res)
	}

	srv := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "v0"}, nil)
	mcp.AddTool(srv, &mcp.Tool{Name: "rolling_pr"}, d.RollingPR)
	cs, log := connectProgressClient(t, srv)

	params := &mcp.CallToolParams{Name: "rolling_pr", Arguments: map[string]any{"run_id": runID}}
	params.SetProgressToken(7)
	res, err := cs.CallTool(context.Background(), params)
	if err != nil || res.IsError {
		t.Fatalf("CallTool(rolling_pr): err %v, result %+v", err, res)
	}
	// Start note plus one per theme; the fixture groups into two themes
	// (auth, db).
	notes := waitForNotes(t, log, 3)
	assertTokenAndIncreasing(t, notes, 7)
	var themeNotes []string
	for _, n := range notes {
		if strings.Contains(n.Message, "themes done") {
			themeNotes = append(themeNotes, n.Message)
		}
	}
	if len(themeNotes) != 2 || !strings.Contains(themeNotes[0], "1/2") || !strings.Contains(themeNotes[1], "2/2") {
		t.Errorf("per-theme notes = %q, want 1/2 then 2/2", themeNotes)
	}
}
