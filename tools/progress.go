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
const progressHeartbeat = 30 * time.Second

// progressSender sends one progress notification; in production it is
// the call's ServerSession.NotifyProgress.
type progressSender func(context.Context, *mcp.ProgressNotificationParams) error

// progressReporter sends MCP progress notifications for one tool call.
// Long distill calls (group_learners embedding a vault, rolling_pr
// opening one PR per theme) can outlast a client's request timeout; a
// client that resets that timeout on progress keeps the call alive as
// long as notifications keep arriving. A call whose client sent no
// progress token gets a no-op reporter: no notifications, no goroutine.
type progressReporter struct {
	ctx   context.Context
	send  progressSender
	token any

	mu       sync.Mutex
	progress float64
	message  string
	stop     chan struct{}
	done     chan struct{}
}

// newProgressReporter returns a reporter for req, sends a first
// notification, and starts a heartbeat every progressHeartbeat; call
// close when the call ends. It is a no-op when req is nil (direct calls
// in tests), has no session, or carries no progress token.
func newProgressReporter(ctx context.Context, req *mcp.CallToolRequest, message string) *progressReporter {
	if req == nil || req.Session == nil || req.Params == nil {
		return &progressReporter{}
	}
	token := req.Params.GetProgressToken()
	if token == nil {
		return &progressReporter{}
	}
	ticker := time.NewTicker(progressHeartbeat)
	return startProgressReporter(ctx, req.Session.NotifyProgress, token, message, ticker.C, ticker.Stop)
}

// startProgressReporter sends the first notification at once, so the
// client's timeout resets as soon as the call starts, then sends one per
// value received from ticks until close. stopTicks releases the tick
// source when the heartbeat exits. Tests drive ticks directly.
func startProgressReporter(ctx context.Context, send progressSender, token any, message string,
	ticks <-chan time.Time, stopTicks func()) *progressReporter {
	p := &progressReporter{
		ctx:     ctx,
		send:    send,
		token:   token,
		message: message,
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
	}
	p.notify()
	go p.heartbeat(ticks, stopTicks)
	return p
}

// step records that a step finished, with a message naming it, and
// notifies the client. Later heartbeats repeat the message.
func (p *progressReporter) step(message string) {
	if p.send == nil {
		return
	}
	p.mu.Lock()
	p.message = message
	p.mu.Unlock()
	p.notify()
}

// heartbeat re-sends the latest message on every tick until close or the
// call's context ends, so a slow step still produces notifications.
func (p *progressReporter) heartbeat(ticks <-chan time.Time, stopTicks func()) {
	defer close(p.done)
	defer stopTicks()
	for {
		select {
		case <-p.stop:
			return
		case <-p.ctx.Done():
			return
		case <-ticks:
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
	defer p.mu.Unlock()
	p.progress++
	// Sending under the lock keeps notifications in progress order when a
	// step and a heartbeat race.
	_ = p.send(p.ctx, &mcp.ProgressNotificationParams{
		ProgressToken: p.token,
		Progress:      p.progress,
		Message:       p.message,
	})
}

// close stops the heartbeat and waits for it to exit.
func (p *progressReporter) close() {
	if p.send == nil {
		return
	}
	close(p.stop)
	<-p.done
}
