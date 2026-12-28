# ADR 0248 — Two-Headed Giant and the team seam (CR 810, 805)

**Status:** Accepted · 2026-12-26 · S75 — Agents at the table: a current seat, quieter turns, sharper bots (owner-requested addition, epic [#8520](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8520), issue [#8521](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8521)).
**Numbering:** checked on 2026-12-26 at 17:58Z after `git fetch --prune`, with the loop in [README.md](README.md#picking-a-number) over `docs/decisions/` on all 874 remote heads. The highest number in use was 0247, so this ADR is **0248**. Oathbreaker ([#8522](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8522)) is being built at the same time and was asked on that issue to take 0249 or higher.
**Builds on:** [ADR 0231](0231-archenemy-as-a-table-option.md) (a table option that is built before it is offered, and the team map its §6 left for later), [ADR 0216](0216-planechase-as-a-table-option.md) (a table option locked at Start), [ADR 0060](0060-leaving-the-game.md) (CR 800.4a, and the departure that ends the game keeps its board), [ADR 0057](0057-win-and-lose-by-effect.md) (one door for a loss, and `GameOutcome.WinnerSeats`), [ADR 0041](0041-game-persistence.md) (additive snapshots and the closure ratchet) and [ADR 0075](0075-table-settings-and-host-controls.md) (table settings).

---

## Context

Ian asked for Two-Headed Giant on 2026-12-26 (epic #8520). C2 had no notion of teams: every table was free-for-all, and the engine read "opponent" as "another player" everywhere. Emperor (#8523) will reuse whatever this ADR builds.

The rules come from the pinned text (`MagicCompRules 20260925.txt`, "effective as of September 25, 2026"). Every number below was checked against it:

- **CR 102.3.** In a game between teams, a player's teammates are the other players on their team, and their opponents are every player not on it.
- **CR 103.4a, 810.4.** Each team has a shared life total, which starts at 30.
- **CR 103.8b, 810.6.** The team that plays first skips the draw step of its first turn.
- **CR 104.2a.** A player still in the game wins once all of their opponents have left it.
- **CR 805.** The shared team turns option, which CR 810.2 makes part of Two-Headed Giant:
  - Teammates sit next to each other (805.1).
  - The primary player decides when the team disagrees (805.2).
  - Teams, not players, take turns (805.4), and each player on the team draws (805.4b) and may play a land (805.4c).
  - Teams, not players, have priority (805.5).
  - The team attacks as one, with one combined attack (805.10a–b), and the defending team blocks with one combined block (805.10d).
- **CR 810.1, 810.3.** Two teams of two, each sitting together.
- **CR 810.5.** Teammates may look at each other's hands. Nothing else is shared except life and poison.
- **CR 810.8.** Players win and lose only as a team (810.8a):
  - A concession takes the whole team out (810.8b).
  - A team at 0 or less life loses (810.8c, 704.6a).
  - A team with 15 or more poison counters loses (810.8d, 704.6b). CR 704.5c's ten is ignored in this variant.
  - "Can't lose" and "can't win" on one player apply to the whole team (810.8a).
- **CR 810.9.** Damage, life loss and life gain happen to each player individually, and the result is applied to the team's total. A player's own life total *is* the team's (810.9a). 810.9b–h cover payments, setting and exchanging life, and "can't gain" or "can't lose" life.
- **CR 810.10.** Poison counters are given to each player and shared by the team, and a player's own count is the team's (810.10a).
- **CR 903.10a.** A player who has been dealt 21 or more combat damage by the same commander loses the game.

## Decision

### 1. The option

`TableSettings.TwoHeadedGiant` (`twoHeadedGiant`, `omitempty`). It is locked at Start like `Planechase` (`ErrTwoHeadedGiantLocked`), logged as the `two_headed_giant` settings line, and sent on the wire as `TableSettingsView.two_headed_giant`.

Start refuses the option in two cases, before anything moves:
- unless exactly four seats are filled (`ErrTwoHeadedGiantSeats`, CR 810.1);
- when Archenemy is also on (`ErrTwoHeadedGiantArchenemy`), because the two options seat the table in different ways.

The variant works in any format. The CR 903 commander rules apply as usual, except where §5 says otherwise.

**Not offered yet.** Both the lobby's settings route and `set_table_settings` refuse to turn the option on (`ErrTwoHeadedGiantNotOffered`, 400) until shared team turns (§7, slice 2) and the client (slice 3) land. This is the same approach ADR 0231 took with Archenemy.

*(Amendment, 2026-12-28, #9355.)* Turning the option on is refused where the table could never start: in a format that seats two (`ErrTwoHeadedGiantFormat`, as Emperor's `ErrEmperorFormat`), and beside Emperor or Star (CR 800.2), which until now only `Start` refused. A table saved with such a pair keeps it until the host changes one of the two, so its other settings still work.

### 2. Teams and seats

`Player.Team` is plain data: 1 or 2, and 0 at a table without teams. The team comes from the seat: seats 0 and 1 are team 1, and seats 2 and 3 are team 2. That way teammates always sit next to each other (CR 805.1, 810.3), and a host moves a player to the other team by moving their seat in the lobby. A team's first seat is its primary player (CR 805.2, `PrimaryPlayerLocked`).

Bots can fill any seat, so a bot can be a teammate.

*(Amendment, 2026-12-28, #9353.)* Before the start a seat keeps its number when another one is freed, here and at an Emperor table, so a removal no longer moves the players after it to the other team. The next to sit down takes the first open place. The gap is the lobby's alone (`SeatInfo.Seat` and the `seats` row, `seat_place.go`): the engine's seats stay a list without gaps in the same order, and Start needs a full table, where the two agree. Every other table closes up as before.

### 3. Shared life and poison: one number, written on both seats

`Game.Teams` (`[]TeamTotals{ID, Life, Poison}`) holds each team's totals as of the last sync. Each teammate's `Player.Life` and poison always hold those same totals.

The engine keeps writing a change to the one player it happened to, which is what CR 810.9 says. `syncTeamTotalsLocked` then folds the change in. The team's new total is its last synced total plus the sum of every member's change since. That total is written back to each member, and the teammate's `LifeHistory` records the change.

- **Why mirror rather than redirect.** Every one of the engine's readers of `p.Life` and `p.Poison` already gives CR 810.9a's and 810.10a's answer: "you have 50 or more life", "pay half your life" and Serra Ascendant all read the team's total. So does every card helper and the bot. A pointer shared between two players would break `Clone` and the snapshot.
- **Why fold deltas.** Two teammates who each lose 3 before a sync leave the team 6 lower, and a sync with nothing new changes nothing. Any writer, a sandbox correction included, is caught by the next sync without having to know about teams.
- **When it runs.** After every life change (`damage_tail.go`, `life_tail.go`), after every player-counter placement of poison (`player_counters.go`), and at the top of every state-based-action pass. That last run catches a write made anywhere else before anything reads a total.

A team's starting life is CR 103.4a's 30. The exception is a host who has moved the table's `starting_life` away from its format's default; the team then starts at that number. That covers the 60-life Commander Two-Headed Giant house rule without a second setting. The CR has no Commander-specific starting life for Two-Headed Giant (CR 903 doesn't mention it), so 30 is the default because that is what the rules say. `setUpTeamLifeLocked` runs at the end of `beginPregameLocked`, so a restart (CR 727) and a new game of a match start the same way.

*(Amendment, 2026-12-28, #9355.)* That reading could not tell a host's 40 from the Commander default, so a chosen 40 started the teams at 30, and the lobby and settings said 40 while they did. `TableSettings.startingLifeChosen` (additive in v9) now records that the host set the format's own number at a Two-Headed Giant table. `EffectiveStartingLife` is the one reading of the starting life, and what the seats, the settings on the wire, the log and `Start` all use. A saved table without the field reads as before.

### 4. Winning and losing as a team

- **The team leaves together.** `leaveGameLocked`, the one door that both a loss and a concession go through, takes the player's teammates out too (CR 810.8a, 810.8b; `teamLeavesWithLocked`). *(Amendment, 2026-12-27, [#9351](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9351).)* They leave with a cause of their own, `LossTeam` (`"team"`), and the event's `Target` is the player whose loss it was. This ADR first gave them the same cause, so the log said a player had conceded, or been decked, when only their teammate had.
  - A teammate whose own loss applies in the same batch keeps it. A team at 0 life or 15 poison is two such losses, and so are two empty libraries.
  - The cause is a new value of `Player.LossCause`, `loss_cause` and the event's label, so it is additive in the snapshot. An old snapshot or log keeps the causes it was written with.
  - The statistics count the teammate's exit as the team's: the kind and the killer are the other player's. `conceded` is only the player who did.
- **Can't lose, can't win.** `canLoseLocked` reads every teammate's gates, so one player's "can't lose" covers the whole team. `winGateLocked` does the same for "can't win" (CR 810.8a, including the Platinum Angel example).
- **"Your opponents".** A `GateOpponents` gate reads CR 102.3's opponents (`gateAppliesTo`), so a player's Platinum Angel doesn't stop their own teammate winning.
- **Poison.** `poisonLethalLocked` makes the loss threshold 15 at a team table (CR 704.6b, 810.8d) instead of 704.5c's 10. The log's line gives the count that applied (`Event.PoisonLethal`, set only when it is not ten; #9351). CR 810.11's larger teams don't exist here, because the seat count is fixed at four.
- **Last team standing.** `checkGameOverLocked` ends the game when every player left is on one team, and that team wins as a team: `GameOutcome.WinnerSeats` names both seats (CR 104.2c). `gameGoesOnWithoutLocked` replaces `survivingSeatsLocked() > 1` on the departure path. A team's departure therefore ends the game *before* its objects are stripped, and the final board stays as it was (ADR 0060 Decision 5).
- **A win by a card** *(amendment, 2026-12-27, [#9350](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9350))*. An effect that says a player wins names their teammate too (CR 810.8a): `endGameWithWinnersLocked`, the one door for a win by effect, adds the team (`withWinningTeamsLocked`), so `GameOutcome.WinnerSeats` names both seats and `Winner` is empty, as for the last team standing. The gate is read first, for the whole team: a "can't win" on either teammate is one prevented win, and nobody wins. When an effect makes every player win, both teams do.
- **"If you would lose, instead…" (CR 614.6).** This is read only for the player whose loss it is. The teammate who leaves with them is not asked again: CR 810.8a makes the team's loss one event.

### 5. Commander damage is per player

CR 903.10a counts combat damage "dealt to" a player, and CR 810.9 says damage happens to each player individually. So commander damage stays on `Player.CommanderDamage`, the player it was dealt to, with the table's threshold (21). A player who reaches it loses, and so does their team (§4). It is not pooled per team: 20 from one commander to each teammate is not a loss. This needs no new code, only the team rule above.

### 6. Opponents, teammates and hands

- **Opponents and teammates.** `IsOpponent(a, b)` and `AreTeammates(a, b)` (CR 102.3), with `TeammatesLocked(p)`, are the team map that ADR 0231 §6 left for later. At a free-for-all table every other player is an opponent, as before. The engine's existing "another player" checks adopt the predicate in slice 2b. There are well over a hundred of them, in the engine and the card helpers, and the option isn't offered until they have. Slice 1 uses the predicate wherever a team rule depends on it: the game-end gates (§4).
- **Hands.** Teammates may look at each other's hands (CR 810.5). From slice 2, `FilterViewFor` shows each player the cards of their teammate's hand that the teammate knows (`teammateViewer`).

### 7. Shared team turns (slice 2)

Turns rotate by team (CR 805.4). `Turn.ActiveSeat` stays one seat: the active team's primary player. The rotation passes the teammate's seat the way it passes a seat that has left (`teamTurnPassesSeatLocked`), so turns go team 1, team 2, team 1. The team that plays first takes its turn on its primary seat, whichever of its players won the roll (CR 805.3, `teamStartingSeatLocked`).

The teammate is an active player too. `IsActiveTeamPlayerLocked` is what the turn structure asks, and so does the legal-move enumerator's `isActiveSeat`. With it, the teammate:
- has the team's turn begin for them: their `TurnsBegun`, so "until your next turn" ends for both; their summoning sickness; their undo budget;
- has their permanents untap and phase in the team's untap step;
- draws in the team's draw step, after the active seat (CR 805.4b, 805.6a);
- may play a land (CR 805.4c), since land drops are already counted per player;
- takes the precombat main phase's turn-based actions after the active seat: a lore counter on each of their Sagas (CR 714.3c; at the end step for bedtime story), the roll to visit their Attractions (CR 703.4g) and the crank of their Contraptions (#8955). A teammate's permanent with aggressive also adds the team's one additional combat phase;
- has sorcery timing (`SorcerySpeedOpenLocked`);
- discards to their own maximum hand size in cleanup.

The team that plays first skips its first draw (CR 103.8b, 810.6, `skipsFirstDrawLocked`).

Priority still passes seat by seat in turn order. All four seats passing in succession is the same as both teams passing in succession (CR 805.5b). Either teammate may act while their team holds priority (805.5a).

In combat:
- A teammate is never a legal attack target, and nor are their planeswalkers or the battles they protect (`canAttackTargetLocked`, `AttackTargetsForEffect`; CR 805.10a).
- The teammate's creatures join the active seat's declaration. The declaration verb has always taken each creature's own controller, so the team has one combined attack (805.10b).
- The active seat's pass in declare attackers hands the open declaration to its teammate, who is offered its own creatures' attacks (805.10b, #8618). Before #8618 the active seat's pass ended the declaration, so once it had attacked, its teammate could not.
- *(#9339)* The combined attack is announced once, when both players have declared (805.10b, 508.2b; `team_attack_declaration.go`). #8618 covered only attackers declared one at a time: the page sends the whole attack as one `declare_attackers`, which was announced, and so closed, on the spot.
  - While a teammate still has an attack to make, the first player's attackers are staged: tapped and attacking, attack tax paid, but with no `EventAttack`, no trigger, and exert and enlist not yet paid. Until they pass, the first player may add attackers or take one back. After it, their half is done.
  - The teammate's `declare_attackers`, or their pass, ends the declaration. Both players' attacks go out in one batch, and the active seat gets priority over the triggers (508.2). "Attacks alone" (506.5) and the attack limits count both players' creatures.
  - *(#9438)* The active seat gets that priority without triggers too, so everyone passes once over the whole attack, and the pass that handed the declaration over doesn't count. When neither player attacks it does count: the first player has already passed on that same board (117.4), and asking again would offer the attack again. `turn.team_attack_declared` tells the page the attack can't change any more, so on default settings a player with nothing to do there is passed automatically.
  - A teammate with no attack to make (nothing untapped, or Silent Arbiter's one slot is used) isn't waited for: the first player's attack is announced at once.
  - **Why not announce the first player's attack early and let the teammate add to it?** The first player's triggers would resolve, and the other team could respond, before the teammate had declared. Exalted would also trigger for an attack that turns out not to be alone.
  - Each player's own requirements (508.1d) and "can't attack with an odd number" are judged at their own pass. "Can't attack alone" is judged over the team at the end. A first player's lone creature that no teammate joins is taken out, as a lone blocker is (#9159), and the teammate isn't made to attack for it.
  - The hand-over finds the teammate by team. With the turn order reversed the next seat is an opponent, so the teammate used to be passed over.
  - *(#9439)* Not covered: a first player's staged attacker that leaves the battlefield before the teammate has declared loses its attack trigger and isn't counted as having attacked. At other tables the attack is announced just before it leaves (`announceAttackBeforeExitLocked`); here that would end the attack before the teammate's turn to declare.
  - Nothing new is stored. Who is still to declare follows from the priority holder and the board, so a restore point or an undo half-way resumes there.
  - *(#9440)* Under "you choose which creatures attack" (Master Warcraft) the chooser chooses for both players on the active team, whoever the chooser is (`team_chosen_attack.go`). It was the active seat's creatures only, and their teammate attacked as they liked.
    - The chooser goes through the first player's creatures, then the teammate's. Then each player says what their own creatures attack and pays for them (the card's ruling, 508.1b), in the same order. Priority says whose part it is, as above, and a player with nothing to decide is skipped. A chooser on the active team isn't asked again about their own attacks when those cost nothing.
    - A cost a player declines sends the choice back to the chooser for both players, except that a player who has already paid keeps their attack: nobody pays twice or needs a refund.
    - Blocks needed no change. Both defenders declare at the same time, and the chooser already declared for every defender but themselves.
- Either defending player may block a creature attacking either of them, or a planeswalker or battle of theirs (805.10d, `defendsAgainstLocked`). The same predicate decides who still owes a block declaration and what a "must block" requirement reads.
- *(#9085)* The team's blocks are announced together (805.10d). A defending player who finishes first can't block any more, but their blocks, `EventBlockersDeclared` and `EventAttacksUnblocked` wait in `Game.blocksHeld` until their teammate finishes. Until then no attacker reads as blocked or unblocked, so Coveted Jewel doesn't trigger on an attacker the teammate goes on to block. Both players' blocks are announced first, then each player's events, still naming that player.
- *(#9159)* The combined block is legal, or not, as a whole (805.10d, 509.1b). A teammate's blocker is company for "can't block alone", Orcish Conscripts and Okk (`block_not_alone.go`).
  - A creature short of company may be declared, and its controller may finish, while a teammate who is still declaring has a creature that could supply it. When that teammate finishes without doing so, the creature is taken out before anything is announced. If its controller is still declaring, they may block some other way.
  - A lone blocker about to be taken out obeys no requirement, so the last player to finish may owe the block instead.
  - Not covered: one creature from each player on a menace attacker. The first is refused with `too_few_blockers`, because an incomplete count is never staged.
- "The defending player" of an attacker stays the player it attacks (805.10e), which is what `defendingPlayerForAttackerLocked` already returns.

**Slice 2c** *(amendment, 2026-12-27, lane var2hg8, #8521)*. It closes the gaps this section used to list:

- **CR 805.4 and 805.4d: step triggers.** Under shared team turns, the upkeep, draw-step, precombat-main and end-step events are emitted once for each active player, the active seat first. Each names that player as its Actor (`team_step_events.go`). Where an ability triggers once for each player, `TriggerContext.AboutPlayer` keeps which player an instance is for, and the prompts, the stack and the log name them (#9448).
  - A teammate's "at the beginning of your upkeep" now triggers. So do suspend's tick, the initiative, the monarch's draw, rad counters and a delayed "your next upkeep", and every active player's `UpkeepsBegun` rises.
  - On a repeat event, an ability that already triggered on an earlier event of the same step does not trigger again. The exception is an ability whose "each player's" or "each opponent's" paragraph refers to "that player" or "that opponent", read from its rules text. So Howling Mine triggers once for each player of the active team, and Baleful Force triggers once.
  - `EventStepBegan` is still announced once. `StepBegan(step, true)` ("at the beginning of combat on your turn") matches any active-team player's source.
  - *(#9037)* The beginning of combat is announced for the active seat by `EventStepBegan`, and for each other active player by `EventTeammateBeginCombat`, straight after it. The second event exists only under shared team turns; free-for-all and Emperor tables log nothing new. `effects.AtBeginningOfThatPlayersCombat` watches both, for "at the beginning of combat on each player's / each opponent's turn" abilities that refer to that player: Sentinel of the Eternal Watch, Citadel Siege (Dragons), Peace in Our Time, Web of Inertia, Champions of Minas Tirith, Fight or Flight, Jace, Multiverse Architect, Zinnia, Born for the Stage and Kitt Kanto, Mayhem Diva. "Combat on your turn" and "each combat" stay on `EventStepBegan` alone.
- **CR 502.3: untapping.** Each active player decides which of their own permanents untap, the active seat first, under their own caps and opt-outs (`team_untap.go`). The team's permanents untap together after the last answer.
  - While a teammate is still to be asked, the prompt uses the continuation `choose-cards/untap-choice-team` and carries that teammate's permanents. The paused step is still a restore point.
  - A free-for-all table's prompt is unchanged.
- **CR 805.7: trigger order.** The trigger drain orders and places one group at a time (`team_trigger_order.go`). Under shared team turns a group is a whole team.
  - One trigger-order prompt covers both teammates' triggers. It goes to the team's primary player (CR 805.2), who may interleave them.
  - A batch whose triggers are all one player's goes to that player, with their own ordering preference ([#8931](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8931)). The team still chooses the order (805.7); the primary player's tiebreak is needed only when both players' triggers are in it.
  - The active team's group is placed first, so the nonactive team's triggers resolve first.
- **CR 805.8: extra turns and skips.**
  - An extra turn given to either teammate is queued on the team's primary seat (`teamTurnSeatLocked`), so `Turn.ActiveSeat` stays the primary player.
  - A teammate's skipped turn, untap step, draw step or combat is spent on the team's turn. `NextTurnSeat` passes over the teammate's seat.
  - The `...ForPlayersForEffect` entry points treat one effect that reaches several players as one effect, so each team gets one turn or skip. Brine Elemental uses the step form.

**Slice 2d** *(amendment, 2026-12-27, lane var2hg9, #8521)*. It closes the four items slice 2c left open:

- **CR 805.8's last sentence: controlling a player controls their team** (`player_control.go`, `turn_control.go`, `combat_control.go`).
  - A turn-long or combat-phase control begins and applies when the controlled player is any active player. Before, a control over a team's second player waited for a turn on that player's own seat, which never comes, so it never applied.
  - `ControllerOfPlayerLocked`, `ControlUntilOfPlayerLocked` and `ControlStageOfPlayerLocked` read a live record over a teammate as over the player too (`controlCoversLocked`). A controller on the affected team is never read as controlling themselves.
  - The view's `player_controls` lists each teammate under a copy of the record, so the controller sees and plays both seats. No snapshot field changed.
- **One per team: combat-phase skips and untap restrictions.**
  - `SkipNextCombatPhaseForPlayersForEffect`, `SkipNextCombatPhaseThisTurnForPlayersForEffect` and `SkipCombatPhasesOfNextTurnForPlayersForEffect` write one record per team, as the turn and step forms do. False Peace, Empty City Ruse, Moment of Silence and Stonehorn Dignitary send their targets through them as one effect.
  - The team's untap step is each of its players' "next untap step". A marker or player-wide skip naming either active player holds for a permanent either of them controls (`untapStepSkipsLocked`), and each is spent once, by the player it names. So the team counts one step.
- **CR 805.9: "the active player"** (`effects/the_active_player.go`).
  - `effects.TheActivePlayerThen` asks the ability's controller which active player is meant when there are two, and asks nothing at a free-for-all table.
  - Maddening Imp, Siren's Call and Belbe use it. Each has a new continuation key: `option-pick/maddening-imp-active-player`, `option-pick/sirens-call-active-player`, `option-pick/belbe-corrupted-observer-active-player`.
  - A target that reads "the active player" (Nettling Imp, Norritt, Arcum's Whistle) admits either active player's creature, because choosing the target chooses the player (`ControlledByAnActivePlayer`).
- **Storage Matrix** asks each active player in turn, the active seat first. Each pick narrows the permanents that player controls (`askUntapTypeChoicesLocked`), and the prompt's data is unchanged.

**Slice 2e** *(amendment, 2026-12-27, #8703)*. "Your turn" covers both teammates, on a card as in the turn structure (CR 805.4a; the project owner's decision on #8703).

- **Cards.** `effects.IsYourTurn` and `effects.IsActivePlayer` ask `IsActiveTeamPlayerLocked`. Every "during your turn", "as long as it's your turn", "if it's not that player's turn" and "your first, second, or third turn" reads one of them. `TestNoCardComparesAPlayerWithTheActiveSeat` keeps a card from comparing a player with `Turn.ActiveSeat` by hand, because that names only the primary player.
- **Engine.** The same question replaces the seat comparison in the cast and activation timing rules, cast bans, granted costs and permissions, foretell, sneak, super haste, assist, "your draw step", the mana-counter pool, speed (each teammate's rises), a land played as an effect resolves, and the "your next turn" durations. "An opponent's end step" (`opponentsEndStepLocked`) is any active opponent's.
- **Price of Glory** destroys neither active player's lands, and the auto-tapper's toll for it (`TapToll.OffTurnOnly`) is told whether it is the tapping player's turn.
- **Attacks stay their controller's.** Both teammates pass the "are you an active player" gate now, so the counts behind it ("creatures you attacked with", "opponents you attacked", "during their last turn") take only the attacks of creatures that player controlled (`attackIsPlayersLocked`).
- An Emperor table is unchanged: each player takes their own turn there (CR 809.4).

**Slice 2f** *(amendment, 2026-12-27, #9322)*. The client, and the verbs it sends, read the turn as the team's too. Before this the second player's main phases and attack were passed for them on default settings, because the client asked only whether they held `active_seat`.

- **One client question.** `isActivePlayer(view, playerID)` (`client/src/lib/turnSeats.ts`) is true for every member of `turn.active_team`, and at a table without it for `active_seat` alone. Auto-pass, the response windows, attack mode, the dock and the board's turn marker all ask it. What stays on the active seat is what the engine keeps there: turn order, and choosing the targets of an attack another player declared (`attack_handoff`).
- **End turn is each teammate's own.** `end_turn` keeps a standing pass for the player who sent it (`EndTurnByPassingFor`). The other teammate still gets each of their priority windows, so neither can end the other's turn. `pass_turn`, the sandbox jump, is either teammate's and does end it.
- **The log's step lines** name both teammates.
- *(#9340)* **Blocks.** `defendsAgainst` (`client/src/lib/attackTargets.ts`) mirrors the server's `DefendsWith`: where `turn.active_team` is sent, an attacker aimed at the viewer's teammate, or at that teammate's planeswalker or battle, is one the viewer may block (805.10d). The board clicks, the block list and the card menu all read it. At an Emperor table the attacked player still blocks alone (802.4a).
- **The MCP seat asks the same question.** `GameView.TakesTurnOf` (`server/internal/protocol/team_view.go`) is `isActivePlayer`'s rule in Go, read by `pass_until`, the declare attackers window, the board text, the bots' hold-burn rule and their block grace. Before this an agent in a team's second seat had its main phases and attack passed for it.

### 8. Wire

- `PlayerView.team`: 1 or 2.
- `GameView.teams` (`TeamView`: `team`, `players`, `life`, `poison`, `lost`).
- `TurnView.active_team`.
- `TableSettingsView.two_headed_giant`.

All of these are public, and absent at a table without teams. Each member's `PlayerView.life` and `poison` already carry the team's totals, so a client that ignores `teams` still shows the right numbers. `docs/protocol.md` and `client/src/lib/protocol.ts` carry the new fields.

The snapshot adds `settings.twoHeadedGiant`, `seats[].team` and `teams`. All three are written only at a team table, so they are additive within v9 (#522), and a free-for-all table's file is byte-identical. All the team state is plain data, so the closure ratchet doesn't move. At a Planechase table it also adds `planechase.dieRollsBy`, the planar die actions by player, because each teammate's cost counts only their own rolls (CR 901.12d).

## Slices

1. The option, teams, shared life and poison, team loss and leaving, the game-end gates, the opponent predicate, the snapshot and the wire. **This ADR's branch** (`feat/var2hg1-1`).
2. Shared team turns, priority and combat (§7), the first-turn draw skip, and teammates' hands (§6). Lane var2hg1, `feat/var2hg1-2`. 2c is §7's known gaps.
   2b. Opponent checks adopt `IsOpponent`, so a teammate is never "target opponent", never "each opponent", and never attacked. Then the option is offered.
       *(Amendment, 2026-12-27, [#8732](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8732).)* "An opponent controls" follows. `effects.OpponentControls()` asks `IsOpponent`, and so do the card rows and the engine's scoped effects, untap costs and chooser clauses that compared a permanent's controller by hand. "You don't control" is a different clause, `effects.YouDontControl()`, which a teammate's permanent passes; `TestOpponentControlsAndYouDontControlMatchThePrintedText` holds each card file to its printed wording. A "for each opponent" clause counts opponents, not seats (`OpponentSeatAfter`), and "for each player" keeps the teammate's (`PlayerSeatAfter`, `TargetSpec.SlotEachPlayer`).
       *(Amendment, 2026-12-27, [#8805](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8805).)* The rest of the clause follows: seat walks, an event's player, a card's owner, "an opponent's turn", cast, target and activation restrictions, hexproof and its variants (CR 702.11), and "your opponents" protection (CR 702.16i). A teammate can target your hexproof permanents and you. A check that can be asked without a game (`CanBeTargetedBy`, `ProtectionQuality.Matches`) still reads every other player as an opponent. The clauses that print another set of players keep the teammate and have their own helpers: `Context.OtherPlayers()`, `effects.OtherPlayers`, `AnotherPlayer()` and `OtherPlayersInTurnOrderAfter`.
3. The lobby create form with `L.<key>` labels, and the client's team display (lanes var2hg2 and var2hg3).
4. The bot: it never attacks its own team, it shares its read of threats, and it blocks for its teammate. Then an arena run on a Two-Headed Giant table.
5. CR 810.9b–h's life payments and life setting: a payment by both teammates capped at the team's total (810.9b, 119.4a), "each player's life total becomes" (810.9d), and no exchange between teammates (810.9e). Proliferate's one extra poison counter per team (CR 701.34b) is in this slice too. Until then these follow the per-player reading, and the sync applies the result to the team. 810.9g and 810.9h ("can't gain life" or "can't lose life" covering the team) come with them.
   5a. *(Amendment, 2026-12-26, lane var2hg6, #8521.)* Done: **810.9g and 810.9h.** The three readers (`playerCantGainLifeLocked`, `playerCantLoseLifeLocked`, `playerLifeLossLockedLocked`) ask each teammate's own record as well as the player's (`team_life_rules.go`), so a teammate can't gain life, lose life, or pay more than 0 life (`CanPayLifeLocked`) while either player is covered. "Your opponents can't gain life" now reads CR 102.3's opponents, so it no longer reaches the controller's teammate. **810.9e** holds with no change: teammates' totals are always equal (CR 810.9a, the sync), so an exchange between them moves nothing. **810.9d** holds for one number for every player (Repay in Kind, "each player's life total becomes 1"): the players are set in seat order and the team is synced after each, so the second member already stands at the number. Each has a test in `team_life_rules_test.go`. Still open: 810.9d where the number differs per player (Biorhythm: the team should choose its member, and the engine applies the last in seat order), 810.9b's cap on a joint payment, 810.9f's one member per team in a redistribution, and CR 701.34b.
   5b. *(Amendment, 2026-12-26, lane var2hg7, #8521.)* Done: **810.9b and 119.4a.** One player paying alone needs no new check: their `Life` is the team's total, so `CanPayLifeLocked` already reads 119.4a. Payments made one after another ("starting with you, each player may pay", Plague of Vermin, Protection Racket) need none either, because the sync runs after each payment and the next check reads what is left. For payments chosen before any is made, `CanPayLifeTogetherLocked` adds up each team's shares against its total, and `PayLifeTogetherForEffect` refuses the whole payment when they exceed it. No catalog card pays life jointly today; a card that does goes through that door. Tests are in `team_rules_more_test.go`, together with dedicated tests for CR 805.4c, 805.5–805.5b, 805.6, 805.6a and 805.10e.
   5c. *(Amendment, 2026-12-27, lane var2hg8, #8521.)* The rest of slice 5 is done.
   - **810.9d where the number differs per player.** `SetEachPlayersLifeForEffect` sets "each player's life total becomes" a number.
     - At a Two-Headed Giant table, when a team's members would get different numbers, the team's primary player (CR 805.2) chooses the one member it affects. The choice uses the existing option-pick seat prompt with a registered continuation, `option-pick/team-life-set-member`.
     - When the numbers are equal, nothing is asked and the primary player is the one affected.
     - Biorhythm and Shaman of Forgotten Ways use it.
   - **810.9f.** A redistribution (Reverse the Sands) that gives more than one member of a team a new total is refused (`redistributeLifeAllowedLocked`).
   - **701.34b.** A proliferate that chooses both members of a team gives the team one poison counter, to the member listed first in the answer. Other counter kinds are still given to each player chosen.
   - **810.10c.** A member's "can't get poison counters" or "can't get counters" stops the teammate's poison too (`cant_get_poison.go`).
   - **810.9c, 810.10b and 810.10d** already held through the shared-life and shared-poison sync. They now have dedicated tests in `team_life_set_test.go` and `team_poison_rules_test.go`.

## Consequences

- A team table is four seats, which is within [ADR 0148](0148-capacity-limits-for-a-public-launch.md)'s per-table caps. Emperor's six seats will need sizing there.
- A free-for-all table is unchanged. With no teams, every new predicate falls back to the old reading (`IsOpponent` is "another player", `survivingSidesLocked` is `survivingSeatsLocked`), and no team field is written.
- Emperor reuses `Player.Team`, `IsOpponent` and the team loss rules. Its life totals are per player, so it won't create `Game.Teams` entries.
