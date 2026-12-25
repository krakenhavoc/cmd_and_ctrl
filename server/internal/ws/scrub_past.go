package ws

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/replayfile"
)

// ErrFilesBusy is ScrubPastDeletion refusing a game whose files were written
// to within the last replayQuiet: a server may still be writing them.
var ErrFilesBusy = errors.New("the game's files were written to in the last hour")

// PastScrub counts what ScrubPastDeletion did to one game, or would do.
type PastScrub struct {
	Files    int // files with something to scrub
	NotShown int // log lines replaced because they may hold the name
	// NameUnknown is set when lines about the person were replaced without
	// learning what they were called, so a prompt or a label that holds the
	// name was not found.
	NameUnknown bool
}

// ScrubPastDeletion scrubs the files of a game whose player's account was
// deleted before the log lines were scrubbed with it (#7969). Their seat
// already reads name, so what they were called is read back from the lines
// that say nothing else, such as the start of their turns.
//
// It is for a process other than the server, so it takes no lock: it
// refuses a game that is not quiet, and a file that changes under it is
// left alone (replayfile.ErrChanged). dryRun writes nothing.
//
// learned, if set, gets the names the files gave before any file changes:
// afterwards nothing says them any more. It is not called for a game with
// no files, and its error leaves the files alone.
func ScrubPastDeletion(dir string, gameID uuid.UUID, players []uuid.UUID, name string, dryRun bool, now time.Time, learned func(names []string) error) (PastScrub, error) {
	replay, rest := gameFiles(dir, gameID)
	paths := append([]string{replay}, rest...)
	found := false
	for _, p := range append([]string{replayfile.Compressed(replay)}, paths...) {
		info, err := os.Stat(p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return PastScrub{}, err
		}
		if now.Sub(info.ModTime()) < replayQuiet {
			return PastScrub{}, ErrFilesBusy
		}
		found = true
	}
	if !found {
		return PastScrub{}, nil
	}

	s := newScrubber(players, name)
	for _, p := range paths[:2] { // the restore point has no finished lines
		if err := s.recoverNames(p); err != nil {
			return PastScrub{}, err
		}
	}
	if learned != nil {
		if err := learned(slices.Clone(s.names)); err != nil {
			return PastScrub{}, err
		}
	}
	var first error
	for _, p := range paths {
		scrub := s.file
		if dryRun {
			scrub = s.look
		}
		if err := scrub(p, p == replay); err != nil && first == nil {
			first = err
		}
	}
	return PastScrub{Files: s.files, NotShown: s.notShown, NameUnknown: len(s.names) == 0 && s.notShown > 0}, first
}

// look is file without the writing.
func (s *scrubber) look(path string, dropBad bool) error {
	f, err := replayfile.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	changed, err := s.lines(io.Discard, f, dropBad)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if changed {
		s.files++
	}
	return nil
}

// recoverNames learns what the log lines at path call the players.
func (s *scrubber) recoverNames(path string) error {
	f, err := replayfile.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	r := bufio.NewReaderSize(f, 1<<20)
	for {
		line, rerr := r.ReadBytes('\n')
		var frame struct {
			Game struct {
				Seats []struct {
					ID string `json:"id"`
				} `json:"seats"`
				Log []protocol.LogEvent `json:"log"`
			} `json:"game"`
		}
		// A line that does not decode is dealt with when it is scrubbed.
		if len(bytes.TrimSpace(line)) > 0 && json.Unmarshal(line, &frame) == nil {
			seats := frame.Game.Seats
			for _, e := range frame.Game.Log {
				if e.Seat < 0 || e.Seat >= len(seats) || !s.ids[seats[e.Seat].ID] {
					continue
				}
				if n, ok := protocol.SeatNameInLogText(e, len(seats)); ok && !slices.Contains(s.names, n) {
					s.addName(n)
				}
			}
		}
		if errors.Is(rerr, io.EOF) {
			return nil
		}
		if rerr != nil {
			return fmt.Errorf("read %s: %w", path, rerr)
		}
	}
}
