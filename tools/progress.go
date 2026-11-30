package tools

import (
	"context"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// progressHeartbeat is how often a long tool call reports progress while
// no step has finished. MCP clients that reset their request timeout on
// progress (opencode does) then keep the call alive however long one
// step takes, as long as the heartbeat interval is under their timeout.
// A variable so tests can shorten it.
var progressHeartbeat = 30 * time.Second

// progressReporter sends MCP progress notifications for one tool call.
// Long distill calls (group_learners embedding a vault, rolling_pr
// opening one PR per theme) can outlast a client's request timeout; a
// client that resets that timeout on progress keeps the call alive as
// long as notifications keep arriving. A call whose client sent no
// progress token gets a no-op reporter.
type progressReporter struct {
	ctx     context.Context
	session *mcp.ServerSession
	token   any

	mu       sync.Mutex
	progress float64
	message  string
	stop     chan struct{}
	done     chan struct{}
}

// newProgressReporter returns a reporter for req and starts its
// heartbeat; call close when the call ends. It is a no-op when req is
// nil (direct calls in tests), has no session, or carries no progress
// token.
func newProgressReporter(ctx context.Context, req *mcp.CallToolRequest, message string) *progressReporter {
	p := &progressReporter{ctx: ctx, message: message}
	if req == nil || req.Session == nil || req.Params == nil {
		return p
	}
	p.token = req.Params.GetProgressToken()
	if p.token == nil {
		return p
	}
	p.session = req.Session
	p.stop = make(chan struct{})
	p.done = make(chan struct{})
	go p.heartbeat()
	return p
}

// step records that a step finished, with a message naming it, and
// notifies the client. Later heartbeats repeat the message.
func (p *progressReporter) step(message string) {
	if p.session == nil {
		return
	}
	p.mu.Lock()
	p.message = message
	p.mu.Unlock()
	p.notify()
}

// heartbeat re-sends the latest message every progressHeartbeat until
// close, so a slow step still produces notifications.
func (p *progressReporter) heartbeat() {
	defer close(p.done)
	t := time.NewTicker(progressHeartbeat)
	defer t.Stop()
	for {
		select {
		case <-p.stop:
			return
		case <-p.ctx.Done():
			return
		case <-t.C:
			p.notify()
		}
	}
}

// notify sends one notification. Progress must increase with every
// notification (MCP), so each send advances it by one whether it marks a
// finished item or a heartbeat; the message says which. Send errors are
// ignored: progress is advisory and must never fail the call.
func (p *progressReporter) notify() {
	p.mu.Lock()
	p.progress++
	params := &mcp.ProgressNotificationParams{
		ProgressToken: p.token,
		Progress:      p.progress,
		Message:       p.message,
	}
	p.mu.Unlock()
	_ = p.session.NotifyProgress(p.ctx, params)
}

// close stops the heartbeat and waits for it to exit.
func (p *progressReporter) close() {
	if p.session == nil {
		return
	}
	close(p.stop)
	<-p.done
}
