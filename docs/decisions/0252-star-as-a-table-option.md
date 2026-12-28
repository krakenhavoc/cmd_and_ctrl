# ADR 0252 — Star as a table option: five seats, two fixed enemies each

**Status:** Accepted · 2026-12-27 · S75 — Agents at the table: a current seat, quieter turns, sharper bots (owner-requested addition, epic [#8520](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8520), issue [#8524](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8524)).
**Numbering:** checked on 2026-12-27 at 10:50Z after `git fetch --all --prune`, with the loop in [README.md](README.md#picking-a-number) over `docs/decisions/` on all 946 remote heads. The highest number in use was 0251 (what a background gives a commander creature), and no issue or comment since 2026-12-26 named 0252, so this ADR is **0252**.
**Builds on:** [ADR 0250](0250-emperor-as-a-table-option.md) (a table above four seats, `SeatCap`, the board's `far` slots), [ADR 0248](0248-two-headed-giant-and-the-team-seam.md) (a variant locked at Start and refused beside another that seats the table), S8-16's Team-Up! rule (`multi_winner.go`: a win read from who sits beside whom, several winners at once), [ADR 0057](0057-win-and-lose-by-effect.md) (`GameOutcome.WinnerSeats`, "can't win" gates), [ADR 0148](0148-capacity-limits-for-a-public-launch.md) (the table-load cap) and [ADR 0041](0041-game-persistence.md) (additive snapshots).

---

## Context

Ian asked for Star on 2026-12-26 (epic #8520), after Two-Headed Giant and Emperor. It needs a fifth seat and a win condition that is each player's own.

**Star is not in the Comprehensive Rules.** In the pinned text (`MagicCompRules 20260925.txt`, "effective as of September 25, 2026", `work/s82-cards:cr.txt`) neither "star variant" nor "pentagram" appears, and section 8 lists no such variant. #8524 asks for Wizards' published description to be cited as the source. Wizards described Star among its casual multiplayer formats (the "Casual Formats" feature on magic.wizards.com, 2008-08-11). **That page could not be fetched from the session that wrote this ADR** (its host is outside the session's network allowance), so this ADR does not quote it. It builds the variant as #8524 and the owner's request state it, which agree with every secondary account found:

- Five players sit in a circle.
- Each player's **enemies** are the two players not sitting next to them. The two beside them are their allies.
- The first player to defeat both of their enemies wins.

A later session that can reach the page should add the quote here and check §§2–4 against it. Nothing below goes beyond those three sentences except where it says it is a C2 decision.

What the pinned CR does say, and this ADR relies on (each checked against the text):

- **CR 100.1.** The rules apply to multiplayer games.
- **CR 102.3.** Teammates and opponents are defined for "a multiplayer game between teams". Star is not one: its allies are not a team (nothing is shared, and they don't win together).
- **CR 104.2a.** A player still in the game wins once all of their opponents have left it, and this overrides every effect that would stop them.
- **CR 104.2b.** An effect may state that a player wins.
- **CR 104.4a.** If every player left loses at once, the game is a draw.
- **CR 104.5, 800.4.** A player who loses leaves the game, and a multiplayer game can go on without them.
- **CR 800.2.** A game may use several options but only one variant.
- **CR 103.8c.** In a multiplayer game other than Two-Headed Giant, no player skips the draw step of their first turn.
- **CR 806.1.** In Free-for-All, players compete as individuals. Star is played the same way, with its own winning rule on top.

## Decision

### 1. The option and the five-seat table

`TableSettings.Star` (`star`, `omitempty`). It is locked at Start (`ErrStarLocked`), logged as the `star` settings line, and sent as `TableSettingsView.star`.

- **Five seats.** `TableSettings.SeatCap()` is five with the option on, in a multiplayer format. `MaxPlayers` stays 4 and `MaxTableSeats` stays 6 (Emperor's), so the per-seat arrays already fit five.
- **Start refuses** a table without exactly five seats (`ErrStarSeats`), and Star beside Archenemy, Two-Headed Giant or Emperor (`ErrStarVariant`): each seats the table its own way, and CR 800.2 allows one variant.
- **Patch refusals.** The option can't be turned on in a two-seat format (`ErrStarFormat`), or on beside Emperor (`ErrStarVariant`, since the two seat caps disagree). It can't be turned off while more seats are taken than the format has (`ErrFormatSeats`).
- **Format.** Any multiplayer format. Commander's rules apply as usual: 40 life each, and commander damage per player.
- **Offered at once** (`StarOffered`). The six-seat board of #8605 already draws four opponents (`next`, `across`, `across_next`, `far`), so nothing in the client stands between the engine and a player.

### 2. Allies and enemies

Seats are numbered 0–4 around the table. Seat `s`'s enemies are seats `s+2` and `s+3` (mod 5), the two not beside it, and its allies are `s+1` and `s+4` (`StarEnemySeats`). Turn order goes around in seat order, so a player's allies take the turns just before and just after theirs.

- **Fixed for the game (C2 decision).** Enemies are read from the seats the game started with, and never change. Seating does not close up when a player leaves, as for Team-Up! (`neighboursOutWinLocked`). This is the reading of "the two players not sitting next to them" that keeps every player's goal the same for the whole game; with a seat empty, "next to" would otherwise skip over it and hand two players new enemies mid-game.
- **Not teams.** `Player.Team` stays 0 and `IsOpponent` keeps its free-for-all answer, so every other player is an opponent: "target opponent", "each opponent", Platinum Angel's "your opponents can't win" and every other rule read the table as Free-for-All (CR 806.1). An ally is an opponent who happens to share an enemy with you.
- **Attacking allies is allowed (C2 decision, #8524's open question).** The three-sentence description says nothing against it, the CR makes an ally an opponent, and the engine's attack rules are Free-for-All's (CR 802, attack multiple players, as at every Commander table). Forbidding it would need a rule the source doesn't state. The bot chooses not to (§6).
- **Hands, life, poison and turns** are each player's own. Nothing is shared.

### 3. Winning

`starEnemiesOutWinLocked` is read by `checkGameOverLocked` after every batch of departures, before the last-standing rule, in the same place as Team-Up!'s:

- A player **still in the game** whose two enemies have **both left** wins, and the game ends at once. The outcome's cause is `star_enemies_out` (`OutcomeCauseStarEnemiesOut`).
- **Whoever took the enemy out doesn't matter** (C2 decision on #8524's question "what happens when an enemy leaves to another player"). The description's "defeat both of their enemies" is read as "both enemies are out of the game". An enemy who concedes, loses to an ally's attack, or decks out counts the same. This is also the only reading a game can check: a loss often has no one cause (a Pestilence, an empty library, a concession).
- **Several at once.** One batch of departures can complete more than one player's pair: with seat 2 already out, seats 3 and 4 leaving together finish both seat 0 (enemies 2, 3) and seat 1 (enemies 3, 4). They win together (`GameOutcome.WinnerSeats`), as Team-Up!'s several winners do. The description's "the first player" has no answer for a tie, and splitting the win is the reading that names no one arbitrarily.
- **"Can't win the game"** (an opponent's Platinum Angel-style "your opponents can't win", Abyssal Persecutor's "you can't win") stops a Star win: the win is a rule of the variant, not CR 104.2a, so the gates apply, as they do to Team-Up!. A prevented win emits `EventWinPrevented` and is not remembered (CR 614.17a, ADR 0057). The check runs again after the next departure.
- **CR 104.2a still holds.** The last player standing wins whatever the gates say. In practice a Star win always comes first: by the time one player is left, every other player's enemies include someone who is out.
- **A draw** is CR 104.4a's: every player left losing at once. A player who leaves in the same batch that completes their pair has left, and doesn't win (CR 104.5).
- **Allies leaving** changes nothing for you: your goal is your enemies, and your allies remain opponents in every rule.

Each rule here has a test in `star_test.go`.

### 4. Turn order and the first turn

The opening roll picks the first player at random from the five, as at any table, and turns go to the left in seat order. No player skips their first draw (CR 103.8c). Nothing here is new code.

### 5. Wire, snapshot and client

- `TableSettingsView.star`, `GameMeta.star` and `max_seats` 5 in the lobby, `GET /config`'s `features.star`.
- `PlayerView.star_enemies`: each player's two enemies' IDs, at a Star table only. Public: seating is public.
- The snapshot adds `settings.star`, written only at a Star table, so it is additive within v9 (#522) and every other table's file is byte-identical. Enemies are derived from the seats, so nothing else is persisted. A binary from before this field restores a Star game as a five-seat Free-for-All game, which is weaker, never stronger, until the next deploy.
- **Client.** The create form's box and the settings panel's switch (`L.starSetting`). On the board each opponent's identity wears `L.starEnemy` or `L.starAlly` against the viewer (`teams.ts starMark`), and its tooltip names that player's own enemies. The game-over line reads "wins the game — both enemies are out." Five seats use the board's existing five-opponent layout less one slot.

### 6. The bot

`Config.StarAware` (on by default; the arena's `heuristic-without:StarAware`). The bot reads `PlayerView.star_enemies` and never imports the engine (AGENTS.md §5).

- **Its enemies are its targets.** An enemy's strength counts `StarEnemyWeight` (2) times in `ScoreEval`, and its threat the same in the opponent ranking (`rankOpponents`) and in the table threat model (`AssessTable`, which prices each point of attack damage). The threat model is fixed by seats, not by who leads the table.
- **Its allies are allies of convenience.** An ally's strength and threat count `StarAllyWeight` (0.5): it still competes with the bot, but taking it out wins the bot nothing.
- **Except an ally about to win.** An ally whose own first enemy is already out is one elimination from winning, which ends the bot's game. Its weight rises to `StarRacingAllyWeight` (1.5), so the bot stops helping it over the line.
- **Enemies rank first.** The opponent ranking puts the enemies and a racing ally above every other ally, whatever their boards, so the bot's attack focus is an enemy whenever one is in the game. An ally can still be attacked: by a lethal swing, or when the aggression rotation (`threat.go`) turns away after three ineffective turns into an enemy's blockers.
- **No kingmaking (bot263, #9458).** `Config.StarKingmakerSeat` (`star_kingmaker.go`): the bot plans no kill (all-in push, margin, race, attrition line, lethal line, an "each opponent" bullet) at a player whose departure would complete another player's pair while the bot doesn't win with them, and declares no attack at that player at all. A departure that wins the bot the game, alone or shared (§3), is still taken.
- **No kill at an ally of convenience (bot263, #9459).** `Config.StarSparesAllies`: the same kill plans skip an ally whose own enemies are both still in. Taking it out wins the bot nothing and leaves one of the bot's enemies a departure from winning. A racing ally is still a kill target. So "by a lethal swing" above now means a racing ally's.

Arena runs pass `--star` (`botarena.Config.Star`) with five deck specs. `--rotate` turns the five specs round the table (the ordinary `Order`), so over five games each deck sits in each chair. The report's Star section counts how the games ended (`star_enemies_out`, last standing, none) and the attacks and removals aimed at enemies against allies, from the pressure record. A shared Star win counts as a win for each of its winners in the Play tables, not as a draw.

### 7. Capacity (ADR 0148)

The load is per seat, so a five-seat table needs no new code: it weighs `2 + 5 × seat weight`.

- Five humans weigh 7, against 6 for four.
- Five bots weigh 12, against 10 for four. The default cap of 180 holds 15 five-bot tables instead of 18 four-bot ones.
- A bot seat at a Star table is refused at the cap like any other, and a create reserves its table's cost as before.

ADR 0148 §5's bound on how far humans can push the load past the cap becomes five per admitted table at a Star table. The ceiling was measured with four-bot tables; a load test of five- and six-bot tables should check the bot weight before the cap is trusted at them, as ADR 0250 §10 already notes. No default changes.

### 8. Later

- Quote Wizards' description here once a session can fetch it, and check §§2–3 against it.
- A ten-player "double star" and color-assigned Star decks are out of scope: the beta's tables top out at six seats.

## Consequences

- C2's second table above four seats, and its first with a per-player goal other than "last one standing".
- Star reuses Team-Up!'s shape (a rule read from the seating at each departure batch, several winners at once) rather than the team seam: Star has no teams.
- The bot gets a fixed threat model for the first time: its enemies are known at the start and never change.
