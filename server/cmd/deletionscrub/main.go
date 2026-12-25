// Command deletionscrub takes the names of people who have already deleted
// their account out of the files of the games they played in (#7969).
//
//	deletionscrub -data-dir /var/lib/cmd_and_ctrl/data [-apply]
//
// Until #7969 an account deletion left the person's name in the game log's
// lines. For every seat whose account is deleted this scrubs the game's
// replay, last view and restore point as a deletion does now, and takes the
// person's name out of the table's name (#8242). It prints counts, and game
// ids where something needs looking at, and never a name.
//
// Without -apply it only counts and changes nothing. It is run by hand:
// nothing starts it. It is safe to run again, and beside a running server:
// in the database it changes only table names, it skips a game whose files
// were written to in the last hour, and it replaces each file whole or not
// at all.
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/accountdelete"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/db"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/lobby"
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
	Games       int // games with a deleted player or creator
	Scrubbed    int // of those, games with something to scrub
	Files       int
	TableNames  int // table names with the person's name in them
	NotShown    int // log lines replaced because they may hold the name
	NameUnknown int // games whose files do not say what the person was called
	Busy        int // games skipped: written to in the last hour
	Failed      int
}

func run(ctx context.Context, dataDir string, apply bool, now time.Time, out io.Writer) (summary, error) {
	open := db.OpenReadOnly
	if apply {
		open = db.OpenUnmigrated
	}
	d, err := open(ctx, dataDir)
	if err != nil {
		return summary{}, err
	}
	defer func() { _ = d.Close() }()
	order, players, err := deletedSeats(ctx, d)
	if err != nil {
		return summary{}, err
	}
	var sum summary
	for _, id := range order {
		if err := ctx.Err(); err != nil {
			return sum, err
		}
		sum.Games++
		// The table's name first: once the files are scrubbed, nothing says
		// what the person was called.
		named := false
		tableName := func(names []string) error {
			named = true
			changed, err := cleanTableName(ctx, d, id, names, apply)
			if changed {
				sum.TableNames++
			}
			return err
		}
		res, err := ws.ScrubPastDeletion(dataDir, id, players[id], accountdelete.DeletedPlayerName, !apply, now, tableName)
		if err == nil && !named { // the game has no files
			err = tableName(nil)
		}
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
	_, _ = fmt.Fprintf(out, "%s %d files in %d of %d games with a deleted player and %d table names; %d log lines not shown, %d games with no name found, %d busy, %d failed\n",
		verb, sum.Files, sum.Scrubbed, sum.Games, sum.TableNames, sum.NotShown, sum.NameUnknown, sum.Busy, sum.Failed)
	return sum, nil
}

// cleanTableName takes the names of a game's deleted players out of its
// table's name, and reports whether there was one. names are those its files
// gave; a generated name says its creator's by itself.
func cleanTableName(ctx context.Context, d *sql.DB, id uuid.UUID, names []string, apply bool) (bool, error) {
	var old string
	var creatorGone bool
	err := d.QueryRowContext(ctx, `SELECT g.name, u.deleted_at IS NOT NULL
		FROM games g LEFT JOIN users u ON u.id = g.created_by WHERE g.id = ?`, id.String()).Scan(&old, &creatorGone)
	if err != nil {
		return false, fmt.Errorf("read table name: %w", err)
	}
	rows, err := d.QueryContext(ctx, `SELECT s.guest_name FROM seats s LEFT JOIN users u ON u.id = s.user_id
		WHERE s.game_id = ? AND u.deleted_at IS NULL`, id.String())
	if err != nil {
		return false, fmt.Errorf("read seats: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var others []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return false, fmt.Errorf("read seats: %w", err)
		}
		others = append(others, n)
	}
	if err := rows.Err(); err != nil {
		return false, fmt.Errorf("read seats: %w", err)
	}
	// A rematch keeps the first table's name, so its creator may not be the
	// person named: not if someone who stays is called that.
	if n, ok := lobby.CreatorInTableName(old); ok && creatorGone && !slices.Contains(others, n) {
		names = append(names, n)
	}
	name := accountdelete.CleanTableName(old, names, others)
	if name == old || !apply {
		return name != old, nil
	}
	return true, accountdelete.RenameTable(ctx, d, id.String(), old, name)
}

// deletedSeats lists the seats of deleted accounts by game, and the games
// such an account created without a seat at them. A seat claimed before its
// person had a users row has no account to follow, but the deletion renamed
// it.
func deletedSeats(ctx context.Context, d *sql.DB) ([]uuid.UUID, map[uuid.UUID][]uuid.UUID, error) {
	rows, err := d.QueryContext(ctx,
		`SELECT s.game_id, s.player_id, s.seat FROM seats s LEFT JOIN users u ON u.id = s.user_id
		 WHERE u.deleted_at IS NOT NULL OR (s.user_id IS NULL AND s.guest_name = ?)
		 UNION SELECT g.id, NULL, NULL FROM games g JOIN users u ON u.id = g.created_by WHERE u.deleted_at IS NOT NULL
		 ORDER BY 1, 3`, accountdelete.DeletedPlayerName)
	if err != nil {
		return nil, nil, fmt.Errorf("list deleted seats: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var order []uuid.UUID
	players := map[uuid.UUID][]uuid.UUID{}
	for rows.Next() {
		var g string
		var p sql.NullString
		var seat sql.NullInt64
		if err := rows.Scan(&g, &p, &seat); err != nil {
			return nil, nil, fmt.Errorf("list deleted seats: %w", err)
		}
		game, gerr := uuid.Parse(g)
		if gerr != nil {
			continue // not an engine id; it has no files
		}
		if _, seen := players[game]; !seen {
			order = append(order, game)
			players[game] = nil
		}
		if player, err := uuid.Parse(p.String); err == nil {
			players[game] = append(players[game], player)
		}
	}
	return order, players, rows.Err()
}
