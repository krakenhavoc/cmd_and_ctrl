// Command deletionscrub takes the names of people who have already deleted
// their account out of the files of the games they played in (#7969).
//
//	deletionscrub -data-dir /var/lib/cmd_and_ctrl/data [-apply]
//
// Until #7969 an account deletion left the person's name in the game log's
// lines. For every seat whose account is deleted this scrubs the game's
// replay, last view and restore point as a deletion does now. It prints
// counts, and game ids where something needs looking at, and never a name.
//
// Without -apply it only counts and changes nothing. It is run by hand:
// nothing starts it. It is safe to run again, and beside a running server:
// it only reads the database, skips a game whose files were written to in
// the last hour, and replaces each file whole or not at all.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/accountdelete"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/db"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/replayfile"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

func main() {
	dataDir := flag.String("data-dir", os.Getenv("CMDCTRL_DATA_DIR"),
		"server data directory (default $CMDCTRL_DATA_DIR)")
	apply := flag.Bool("apply", false, "rewrite the files; without it nothing is changed")
	flag.Parse()
	if *dataDir == "" || flag.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "usage: deletionscrub -data-dir <dir> [-apply] (or set CMDCTRL_DATA_DIR)")
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	sum, err := run(ctx, *dataDir, *apply, time.Now(), os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "deletionscrub:", err)
		os.Exit(1)
	}
	if sum.Busy > 0 || sum.Failed > 0 {
		os.Exit(1)
	}
}

// summary counts what a run did, or without -apply what it would do.
type summary struct {
	Games       int // games with a deleted player
	Scrubbed    int // of those, games with something to scrub
	Files       int
	NotShown    int // log lines replaced because they may hold the name
	NameUnknown int // games whose files do not say what the person was called
	Busy        int // games skipped: written to in the last hour
	Failed      int
}

func run(ctx context.Context, dataDir string, apply bool, now time.Time, out io.Writer) (summary, error) {
	order, players, err := deletedSeats(ctx, dataDir)
	if err != nil {
		return summary{}, err
	}
	var sum summary
	for _, id := range order {
		if err := ctx.Err(); err != nil {
			return sum, err
		}
		sum.Games++
		res, err := ws.ScrubPastDeletion(dataDir, id, players[id], accountdelete.DeletedPlayerName, !apply, now)
		switch {
		case errors.Is(err, ws.ErrFilesBusy), errors.Is(err, replayfile.ErrChanged):
			sum.Busy++
			_, _ = fmt.Fprintf(out, "busy     %s: written to recently, run again later\n", id)
		case err != nil:
			sum.Failed++
			_, _ = fmt.Fprintf(out, "FAIL     %s: %v\n", id, err)
		}
		if res.Files > 0 {
			sum.Scrubbed++
			sum.Files += res.Files
			sum.NotShown += res.NotShown
		}
		if res.NameUnknown {
			sum.NameUnknown++
			_, _ = fmt.Fprintf(out, "unnamed  %s: no log line says what the player was called\n", id)
		}
	}
	verb := "scrubbed"
	if !apply {
		verb = "dry run, nothing changed: would scrub"
	}
	_, _ = fmt.Fprintf(out, "%s %d files in %d of %d games with a deleted player; %d log lines not shown, %d games with no name found, %d busy, %d failed\n",
		verb, sum.Files, sum.Scrubbed, sum.Games, sum.NotShown, sum.NameUnknown, sum.Busy, sum.Failed)
	return sum, nil
}

// deletedSeats lists the seats of deleted accounts by game. A seat claimed
// before its person had a users row has no account to follow, but the
// deletion renamed it.
func deletedSeats(ctx context.Context, dataDir string) ([]uuid.UUID, map[uuid.UUID][]uuid.UUID, error) {
	d, err := db.OpenReadOnly(ctx, dataDir)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = d.Close() }()
	rows, err := d.QueryContext(ctx,
		`SELECT s.game_id, s.player_id FROM seats s LEFT JOIN users u ON u.id = s.user_id
		 WHERE u.deleted_at IS NOT NULL OR (s.user_id IS NULL AND s.guest_name = ?)
		 ORDER BY s.game_id, s.seat`, accountdelete.DeletedPlayerName)
	if err != nil {
		return nil, nil, fmt.Errorf("list deleted seats: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var order []uuid.UUID
	players := map[uuid.UUID][]uuid.UUID{}
	for rows.Next() {
		var g, p string
		if err := rows.Scan(&g, &p); err != nil {
			return nil, nil, fmt.Errorf("list deleted seats: %w", err)
		}
		game, gerr := uuid.Parse(g)
		player, perr := uuid.Parse(p)
		if gerr != nil || perr != nil {
			continue // not an engine id; it has no files
		}
		if players[game] == nil {
			order = append(order, game)
		}
		players[game] = append(players[game], player)
	}
	return order, players, rows.Err()
}
