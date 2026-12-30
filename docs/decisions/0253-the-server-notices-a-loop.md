# ADR 0253 — The server notices a loop: a mandatory one is a draw or runs, an optional one opens the shortcut (CR 104.4b, 732)

**Status:** Accepted (owner request, 2026-12-29) · 2026-12-29 · Sprint: S75 — Agents at the table: a current seat, quieter turns, sharper bots.
**Issue:** [#10139](https://github.com/krakenhavoc/cmd_and_ctrl/issues/10139).
**Amends:** [ADR 0193](0193-demonstrate-a-loop-record-once-replay-n-times.md) (a loop is now noticed by the server, not only recorded by hand) and [ADR 0055](0055-loop-breaker.md) (the breaker steps aside for a mandatory loop the detector has in hand).
**Numbering:** checked with the [README sweep](README.md) on 2026-12-29 after `git fetch --prune origin`. That covered all 1,402 remote branches, including `origin/develop`, `origin/main`, `origin/work/s82-cards` and every `feat/bot-r11-*` lane branch. The highest number in use on any of them is 0252, so this ADR takes **0253**.

The owner asked for this on 2026-12-29:

> Also I need c2 to be smart enough to realize an infinite loop or a repetition of triggers at least and just allow resolve with no stopping asking to pass.

Before this ADR, a loop was shortened only when a player recorded it by hand (ADR 0193: Record loop, then Propose the loop). ADR 0055's breaker paused automatic passing once one ability had resolved 25 times with no decision in between. It called a mandatory loop a draw only after the position came round exactly unchanged twice more, with every person passing by hand.

## The rules

Every number below was checked against the pinned text, `MagicCompRules 20260925.txt` ("These rules are effective as of September 25, 2026"), the copy at `work/s82-cards:cr.txt`:

- **CR 104.4b:** "If a game that's not using the limited range of influence option (including a two-player game) somehow enters a "loop" of mandatory actions, repeating a sequence of events with no way to stop, the game is a draw. Loops that contain an optional action don't result in a draw."
- **CR 104.4f:** "In a multiplayer game using the limited range of influence option, if the game somehow enters a "loop" of mandatory actions, repeating a sequence of events with no way to stop, the game is a draw for each player who controls an object that's involved in that loop, as well as for each player within the range of influence of any of those players. Only those players leave the game; the game continues for all other players." (CR 801.16 says the same in the variant's own section.)
- **CR 732.1b:** "Occasionally the game gets into a state in which a set of actions could be repeated indefinitely (thus creating a "loop"). In that case, the shortcut rules can be used to determine how many times those actions are repeated without having to actually perform them, and how the loop is broken."
- **CR 732.2a–c:** the player with priority proposes a sequence of choices repeated a number of times; each other player, in turn order, accepts or shortens it; the shortcut is then taken. ADR 0193 quotes them in full.
- **CR 732.4:** "If a loop contains only mandatory actions, the game is a draw. (See rules 104.4b and 104.4f.)"
- **CR 732.5:** "No player can be forced to perform an action that would end a loop other than actions called for by objects involved in the loop."
- **CR 704.5a** (a player with 0 or less life loses) and **CR 104.2a** (the last player in the game wins) are why a loop that drains a player who can lose ends rather than draws.

**An Emperor table is not a CR 104.4b table.** Emperor uses the limited range of influence option (ADR 0250), and 104.4b names only games that don't. There a mandatory loop is CR 104.4f's draw, for the players it reaches, and the others play on. The detector uses the engine's existing ranged draw (`rangedDrawForLocked`) for it.

## Decisions

### 1. A cycle is three identical iterations of beats

The game keeps a short history of **beats** on `TurnTally.LoopBeats`, the last 48 of the turn:

- a **resolution beat** as each stack item begins to resolve. It records the item's kind, label and controller (an activated ability's source too, so three tokens each tapping for the same ability are three objects, not one looping), and a fingerprint of the board's structure: turn, step, active seat, how many steps are still to come in the turn (#10182: a run of extra combats uses one up each time round, so it is finite and never matches), live seats, the stack and the waiting triggers by kind, label and controller, the open prompts, and every nontoken permanent's controller and tapped, face, phased and attached state. It also records the **numbers** a loop may change: ADR 0193's totals per player (life, poison, energy, hand, library, graveyard, exile, tokens, mana, player counters, counters on their permanents) plus the damage marked on their permanents.
- a **decision beat** at each player decision (ADR 0055 §3's list: a cast, an activation, a declaration, an answered prompt), a **target beat** for a `pick_target` answer to a clause that needs at least one target (an "up to" clause's answer is a decision beat, §2), and an **auto beat** for a standing answer (ADR 0127).

A **cycle** of period *p* (1 to 16 beats) is found when the last 3*p* beats are three copies of the same *p* beats: the same tags and structure, and every resolution beat's numbers moved by the same amount since the beat *p* before it. Tokens are counted, not fingerprinted, so a loop that makes a token each time round (Kiki-Jiki) keeps its shape. Each player's **untapped** tokens are one of the numbers too (#10214), since the shape can't see a token tapped: a cost that taps a different token each time round uses them up (§4). A batch draining (CR 603.2c) never matches, because its stack shrinks every beat. The issue's number is three, and a loop gets there in seconds.

### 2. Mandatory or optional

A cycle is **mandatory** when every resolution in it is a triggered ability with no "you may", and no decision or standing answer falls inside it. A target picked for such an ability is a choice inside a mandatory action, and every target keeps the loop going, so it is no way to stop it. Sanguine Bond's "target opponent" is the example. An **"up to" clause** is different (#10213): it may be answered with no target, which stops the loop, so its pick is an optional action, a decision beat like any other. Apex Altisaur's "up to one target creature you don't control" is the example. Any other decision, a standing answer, an activation, a spell or a "may" makes the cycle **optional**: CR 104.4b's "loops that contain an optional action don't result in a draw".

### 3. A mandatory loop is a draw, runs to its end, or stays with the breaker

The net change of one iteration decides:

- **It moves toward an end.** Some number falls: a life total of a player who can lose by it, a library, a hand, a mana pool or counters. Or poison rises on a player who can lose by it, or damage or -1/-1 counters pile up. That loop ends, so it is not "no way to stop", and it **runs** (`outcome: "runs"`). ADR 0055's breaker steps aside. Bots pass, and every client passes through it automatically (§5) until it ends or its shape breaks. Sanguine Bond and Exquisite Blood heads-up drain the opponent to 0 and the controller wins.
- **It changes nothing, or only life that can never end the game.** That is a loop with no way to stop. The table is told (`outcome: "draw"`, and ADR 0055's notice, marked mandatory). People hold their automatic passing and bots pass. **If the loop comes round once more** after the announcement, the game is a draw (CR 104.4b), or a CR 104.4f / 801.16 draw on a limited-range table. One more iteration with every seat passing keeps ADR 0055's reason: CR 732.5 says nobody has to break the loop, not that nobody may, so everyone gets one conscious pass after being told. A decision in that iteration breaks the cycle, and no draw follows. Sanguine Bond and Exquisite Blood into a Platinum Angel is the census case: the drained player can't lose, so their life falls for ever.
- **It piles up tokens, cards or counters.** It may be heading for a threshold no total here can see, so the detector does not claim it. ADR 0055's breaker keeps it as before: a notice at 25 and the CR 732 shortcut prompt. This is the conservative direction. A wrong draw ends a game, and a missed one only costs clicks.
- **Abilities piling up under it are no progress (#10142).** The stack is counted among the numbers, per controller by kind and label, instead of fingerprinted in §1's structure. So one more of the same triggered or activated ability left under the loop each time round keeps the loop's shape. The arena case is Luminous Broodmoth returning an X = 0 Hangarback Walker under an opponent's Archetype of Imagination, which takes away the flying counter's flying: the Walker's Thopter trigger is left under the return every time. Such abilities never resolve while the loop runs, and no total counts them, so they neither stop the draw nor show as the net change. A spell copy piling up is counted like a card. A stack that shrinks each time round is a batch draining, and it is no loop. The **order** chosen for triggers put on the stack together (CR 603.3b), by hand or from a standing answer, is an order beat: like a target, every order puts the same mandatory triggers on the stack, so it does not make the loop optional (§2). Beats of one iteration may now differ in which numbers they hold, so each layout is held to its own net change.

### 4. An optional loop opens ADR 0193's shortcut

**A repetition that spends a stock is not a loop.** Some optional cycles pay for every iteration out of something that runs out: tokens, untapped tokens, mana, energy, cards in exile, or counters (a "remove a +1/+1 counter: deal 1 damage" activated again and again, or Eldrazi Scions sacrificed for each activation, or Station tapping a different token each time). These are not "a set of actions [that] could be repeated indefinitely" (CR 732.1b), so they are not announced. A loop's draws, damage and life changes are its effects, not its costs, so Niv-Mizzet with Curiosity still counts.

The **controller** of an optional loop is the controller of its first activated ability, else of its first optional trigger. The detector arms an ADR 0193 recording for them, marked `auto`, as if they had chosen "Record loop" (`outcome: "proposal"`). The next iteration is captured as they play it, from their next quiet priority. The recording **closes by itself** at the first quiet priority of theirs where the board is the one it started from (ADR 0193 §3's closure check), and it gives up after 200 steps. The client opens the propose sheet when the recording is ready, as it already did for a recording closed by hand. From there everything is ADR 0193's: the proposal (CR 732.2a), each opponent's accept or shorten (CR 732.2b–c), and the replay without per-iteration passes.

So the proposal opens after the **fourth** iteration, not the third. The first three are how the loop is noticed. The fourth is the one ADR 0193 needs as the demonstrated iteration, with every seat's choices in it, because CR 732.2a's proposal is "a sequence of game choices, for all players". The detector's history has no choices to replay.

A bot never records or proposes a loop (ADR 0193 owner decision 9). A bot's optional loop is only noted (`outcome: "noted"`). If the player cancels the automatic recording, it is not armed again while the same cycle goes on.

### 5. Passing through a running loop

`GameView.loop_cycle.outcome == "runs"` is a new rule 1b in the client's `autopassDecision`. It comes after the hard blocks (an open prompt, the breaker's pause, the viewer's own loop demonstration) and before everything else, and it **passes** whatever the pass mode. Nobody has a choice in the loop, so a pass is all a player could do. The hold toggle and a pinned stop still keep the cursor: these are the player's stop points. A bot passes because no notice stands.

### 6. Wire, snapshot and log

- **Wire:** `GameView.loop_cycle` (omitempty, public, identical for every seat): `{ kind, outcome, controller?, name?, iterations, net? }`. `loop_recording.auto` (omitempty) marks the automatic recording. Both are in `docs/protocol.md`.
- **Snapshot:** `Game.LoopCycle` and `TurnTally.LoopBeats` are plain data, carried by `Clone`, `RestoreFrom` and the snapshot, additive within schema 9 (#522). `LoopRecording.Auto` is additive. `noLoopCycle` is a test knob, dropped, like `LoopThreshold` in spirit. Nothing new is reachable from `Game` as a func or an interface, so the closure census is unchanged.
- **Log:** the announcement is an `EventLoopRecording` with a new phase, `detected`. It is one public `loop` line naming the loop and its net change ("Luke controls a loop of mandatory actions: Sanguine Bond ⇄ Exquisite Blood (each time: …); it runs on until it ends").

### 7. The client

The dock's status line, where ADR 0055's "loop detected" tag already sat, shows the detected loop for every seat (`L.loopDetected`). A draw announcement says one more time round is a draw. A running loop says it passes for everyone until it ends, with its net change. For an optional loop, the controller reads that one more iteration opens the shortcut, and everyone else reads who is repeating what. The draw itself is the existing game-over line for `cause: "mandatory_loop"`.

## Tests

- `server/internal/game/loop_cycle_test.go`, on ADR 0055's Ebb and Flow engines at the production threshold: a draw announced after three iterations and taken one iteration later; a decision under the announcement is no draw; a draining loop runs to a win; a life loop into a player who can't lose is a draw; an optional loop arms the automatic recording; a bot's optional loop is only noted; a counter-piling loop is left to the breaker; an undo rewinds the cycle.
- `server/internal/aiseat/loop_census_test.go`, the census with the real catalog and engine, every move a legal move through `actions.Dispatch`: Sanguine Bond + Exquisite Blood heads-up runs to the win; Kiki-Jiki + Zealous Conscripts and Niv-Mizzet, the Firemind + Curiosity open the shortcut after three iterations; Sanguine Bond + Exquisite Blood and Marauding Blight-Priest + Exquisite Blood into a Platinum Angel are draws.
- False positives: `boteval arena` records each game's announcements (`GameResult.loops`). The first 204-game, all-heuristic, four-seat run over the six precon tables flagged 4 games, all bots' "noted" repetitions: three tokens sharing a tap ability, two repeated counter-removal activations, and a Scion-sacrificing activation. That gave the source key and the spend rule above, and `TestARepeatedChoiceThatSpendsCountersIsNoLoop`. The flagged tables were then run again, and the numbers are on #10139.
- Client: `loopCycle.test.ts` covers rule 1b and its overrides, and the dock line.

ADR 0055's own breaker tests set `noLoopCycle` where the detector would otherwise answer first (one test). The rest pass unchanged.

## Consequences

- A loop people used to click through 25 times is named after three. A mandatory loop that ends runs without anyone pressing anything, and one that can't end is a draw one conscious pass later.
- An optional loop needs one more iteration played by hand before its shortcut opens. That costs one iteration, and in return the shortcut is replayed through the engine (ADR 0193 owner decision 1) with no new replay machinery.
- The detector takes a fingerprint at every resolution: one hash of the board per stack item.
- Loops that alternate targets, grow X, or cross a step are not seen, as ADR 0193 does not record them either.
