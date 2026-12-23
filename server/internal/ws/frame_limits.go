package ws

import (
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/util/ratelimit"
)

// frame_limits.go bounds how fast one seat may send actions and chat.
// Every applied action builds a frame for each viewer and appends a full
// view to the replay, and a chat line is queued to every connection at
// the table, whose send buffer disconnects it when full. Without a bound
// one looping client fills the disk and knocks slower players off.
//
// Buckets are per seat at a table, not per connection, so reconnecting
// or opening a second socket does not buy a fresh burst.

const (
	// actionBurst is how many actions a seat may send at once at full
	// speed. The client sends one declare_blocker per creature, so a wide
	// token board legitimately sends hundreds in one click.
	actionBurst = 240
	// actionsPerSecond is the pace past the burst.
	actionsPerSecond = 5
	// actionMaxWait is the longest an action is held. One connection
	// waits at most 1/actionsPerSecond at a time, because its next frame
	// is not read meanwhile; only many sockets on one seat reach this.
	actionMaxWait = 2 * time.Second

	// chatBurst stays under the 16-frame send buffer (Hub.ServeWS).
	chatBurst = 10
	// chatLinesPerSecond is the pace past the burst.
	chatLinesPerSecond = 1
)

func newActionLimiter(now func() time.Time) *ratelimit.Limiter {
	return ratelimit.NewWithClock(actionsPerSecond, actionBurst, now)
}

func newChatLimiter(now func() time.Time) *ratelimit.Limiter {
	return ratelimit.NewWithClock(chatLinesPerSecond, chatBurst, now)
}

// limitKey names whoever this connection speaks for at its table.
// Connections with neither a seat nor a spectator identity share one key.
func (c *Client) limitKey() string {
	who := c.playerID
	if who == uuid.Nil {
		who = c.spectatorID
	}
	return c.gameID.String() + "/" + who.String()
}

// paceAction holds an action until the seat's budget allows it, and
// reports whether to go on. It delays rather than refuses: a dropped
// declare_blocker would silently lose a block. The wait is on the
// connection's own read goroutine, so frames stay in order and nobody
// else at the table is held up. The server admin is not limited.
func (c *Client) paceAction(frame protocol.Frame) bool {
	if c.admin {
		return true
	}
	wait, ok := c.hub.actionLimit.Reserve(c.limitKey(), actionMaxWait)
	if !ok {
		c.sendError(frame.ID, protocol.CodeRateLimited, "too many actions at once: wait a moment")
		return false
	}
	if wait > 0 {
		time.Sleep(wait)
	}
	return true
}

// allowChat reports whether the connection may send another chat line,
// and answers with rate_limited when it may not.
func (c *Client) allowChat(frame protocol.Frame) bool {
	if c.admin || c.hub.chatLimit.Allow(c.limitKey()) {
		return true
	}
	c.sendError(frame.ID, protocol.CodeRateLimited, "you're chatting too fast: wait a moment")
	return false
}
