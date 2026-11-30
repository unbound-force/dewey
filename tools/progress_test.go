package tools

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// progressLog collects the progress notifications a test client receives.
type progressLog struct {
	mu    sync.Mutex
	notes []mcp.ProgressNotificationParams
}

func (l *progressLog) add(_ context.Context, req *mcp.ProgressNotificationClientRequest) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.notes = append(l.notes, *req.Params)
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
// tool result.
func waitForNotes(t *testing.T, log *progressLog, n int) []mcp.ProgressNotificationParams {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		notes := log.snapshot()
		if len(notes) >= n || time.Now().After(deadline) {
			return notes
		}
		time.Sleep(10 * time.Millisecond)
	}
}

type sleepInput struct{}

// TestProgressReporter_HeartbeatAndToken: a call carrying a progress
// token gets heartbeats with strictly increasing progress and its own
// token; a call without one gets no notifications.
func TestProgressReporter_HeartbeatAndToken(t *testing.T) {
	old := progressHeartbeat
	progressHeartbeat = 20 * time.Millisecond
	t.Cleanup(func() { progressHeartbeat = old })

	srv := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "v0"}, nil)
	mcp.AddTool(srv, &mcp.Tool{Name: "slow"}, func(ctx context.Context, req *mcp.CallToolRequest, _ sleepInput) (*mcp.CallToolResult, any, error) {
		prog := newProgressReporter(ctx, req, "slow: working")
		defer prog.close()
		time.Sleep(150 * time.Millisecond)
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "ok"}}}, nil, nil
	})
	cs, log := connectProgressClient(t, srv)

	params := &mcp.CallToolParams{Name: "slow", Arguments: map[string]any{}}
	params.SetProgressToken("tok-1")
	if _, err := cs.CallTool(context.Background(), params); err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	notes := waitForNotes(t, log, 2)
	if len(notes) < 2 {
		t.Fatalf("got %d notifications, want heartbeats during a call longer than several intervals", len(notes))
	}
	for i, n := range notes {
		if n.ProgressToken != "tok-1" || n.Message != "slow: working" {
			t.Errorf("note %d = token %v message %q, want tok-1 and the reporter's message", i, n.ProgressToken, n.Message)
		}
		if i > 0 && n.Progress <= notes[i-1].Progress {
			t.Errorf("progress %v after %v, want strictly increasing", n.Progress, notes[i-1].Progress)
		}
	}

	before := len(log.snapshot())
	if _, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "slow", Arguments: map[string]any{}}); err != nil {
		t.Fatalf("CallTool without token: %v", err)
	}
	time.Sleep(50 * time.Millisecond)
	if after := len(log.snapshot()); after != before {
		t.Errorf("a call without a progress token produced %d notifications, want none", after-before)
	}
}

// TestProgressReporter_NilRequestIsNoOp: direct calls (nil request, as
// in the handler tests) never touch a session.
func TestProgressReporter_NilRequestIsNoOp(t *testing.T) {
	prog := newProgressReporter(context.Background(), nil, "x")
	prog.step("y")
	prog.close()
}

// TestDistillRollingPR_ReportsProgressPerTheme: rolling_pr over MCP
// reports one progress notification per finished theme, naming it, so a
// client that resets its timeout on progress keeps a many-theme run alive.
func TestDistillRollingPR_ReportsProgressPerTheme(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // isolate from the real global config
	vault, _ := distillRunFixture(t)
	d := &Distill{vaultPath: vault, ghRunner: newFakeGH(t, 11)}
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
	notes := waitForNotes(t, log, 2)
	var themeNotes []string
	for _, n := range notes {
		if strings.Contains(n.Message, "themes done") {
			themeNotes = append(themeNotes, n.Message)
		}
	}
	// The fixture groups into two themes (auth, db).
	if len(themeNotes) != 2 || !strings.Contains(themeNotes[0], "1/2") || !strings.Contains(themeNotes[1], "2/2") {
		t.Errorf("per-theme notes = %q, want 1/2 then 2/2", themeNotes)
	}
}
