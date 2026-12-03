package game

import "errors"

// casual.go is the Casual table option (seam S7-32, the owner's answer
// Q0 on #6479): "Casual: any card". Un, acorn, playtest, Alchemy and
// other cards Scryfall marks not legal (or banned) in the table's
// format are accepted at a Casual table and refused at every other one.
//
// The engine holds the option and locks it at Start, like Planechase.
// It reads nothing at rules time: what the option changes is the deck
// check (deck.ValidateAt, deck.Table.Casual), which the lobby runs for
// every seat, a bot's included, against the table's settings. Plain
// data on TableSettings, so no route from Game to a func is added.

// SettingCasual is the Casual option's settings key.
const SettingCasual = "casual"

// ErrCasualLocked is returned by UpdateSettings when a patch changes
// Casual once the game has left the lobby: the decks were checked
// against the option the table had. Nothing in the patch is applied.
var ErrCasualLocked = errors.New("game: the casual option cannot change once the game has started")
