# ADR 0096 — The monarch from a card effect

**Status:** Accepted · 2026-09-28 · S40 — S30's tail: protection, regeneration, emblems, winning by effect
**Issue:** [#1722](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1722) (relates to #1720, tracker [#883](https://github.com/krakenhavoc/cmd_and_ctrl/issues/883))
**Numbering:** swept with the AGENTS.md §4 check on 2026-09-28: `git fetch --all --prune`, then
every `docs/decisions/` file name in the history of every remote branch (37 heads). The highest
number present anywhere is **0095** (`0095-deck-coverage-and-deck-requests.md`), and no open
issue's claim comment reserves 0096. Reserved on #1722 before any code was written.
**Why a new ADR:** no ADR owns the monarch. The mechanic arrived with #375 / #899 as a bug fix
(`game/monarch.go`, the two CR 725.2 triggered abilities driven by a listener); ADR 0041 mentions
it only as two keyed bodies (`monarch/crown`, `monarch/draw`).
**Builds on:** [ADR 0026](0026-delayed-triggers.md) and its 2026-09-18 amendment (event-conditioned
delayed triggers, #663), [ADR 0041](0041-game-persistence.md) (keyed bodies and conditions, the
effect-key ledger, the snapshot shape record), [ADR 0063](0063-durations-and-control.md) (the
`Duration` model), [ADR 0074](0074-triggered-mana-abilities.md) (triggered mana abilities),
[ADR 0045](0045-combat-restrictions.md)'s 2026-09-28 amendment (block capacity, #1706).

---

## Context

The monarch (CR 725) is a designation, two inherent triggered abilities (CR 725.2) and a rule for
when its holder leaves (CR 725.4). All three were in the engine. What was missing was the one
thing every monarch card prints: **"you become the monarch."**

`Game.SetMonarch` is the sandbox action behind `set_monarch`, and it takes `g.mu` itself. A
resolving spell's `OnResolve` and a trigger's `Effect` already hold that lock, so calling it from a
card deadlocks. There was no locked-context twin, so no catalog card could use the monarch —
Palace Jailer, Queen Marchesa, the six Courts and the rest were all out of reach, and #1720 skipped
Entourage of Trest for exactly this reason.

Two more things a card needs were also missing:

- **An event.** `SetMonarch` wrote `Game.Monarch` and emitted nothing, so "whenever you become the
  monarch" (Custodi Lich) and "whenever an opponent becomes the monarch" (Knights of the Black
  Rose) had nothing to watch, and a static that reads the crown (Entourage of Trest's extra block)
  had nothing to invalidate on.
- **The crown as the turn began.** Knights of the Black Rose's "if you were the monarch as the
  turn began" is a fact about a moment that has passed.

## Decision

### 1. One write, and it announces itself

`becomeMonarchLocked` (`game/monarch.go`) is the only write to `Game.Monarch`. Every route goes
through it: the card effect (`SetMonarchForEffect`), the CR 725.2 combat-damage steal
(`monarch/crown`), the CR 725.4 hand-on (`monarchLeftTheGameLocked`) and the sandbox's manual
`SetMonarch`. It emits **`EventMonarchChanged`**, with `Actor` = the new monarch (`uuid.Nil` when
the designation is cleared) and `Target` = the previous one.

It emits **only on a real change**. CR 725.3 has one monarch, and "as a player becomes the
monarch" is a change of holder: a player who is already the monarch and is told to become it again
does not become it. So a second Court entering while you wear the crown does not trigger your
Custodi Lich, and nothing on the card side has to guard for it.

The manual set sharing the write is deliberate. A table that corrects the crown by hand gets the
same triggers and the same static re-read as the card would have produced; the sandbox action is a
way to reach a game state, not a way around what that state means. `SetMonarch` now also refuses a
seat that has left the game (`ErrPlayerNotFound`), which `becomeMonarchLocked` would otherwise have
ignored silently.

### 2. `SetMonarchForEffect`

`(*Game).SetMonarchForEffect(player)` is the `effect_api.go`-convention entry point: the caller
holds `g.mu` in write mode. It returns `ErrPlayerNotFound` for an ID that names no seat (a caller
bug) and does nothing for a seat that has left (CR 800.4a — the effect does as much as it can).

### 3. The layer pass invalidates on it

`layerVersionBump` bumps on `EventMonarchChanged`, unconditionally. "As long as you're the monarch"
is a layer input that no permanent moving stands in for — the crown changes hands with the board
untouched — and it changes a handful of times a game, so a gate would save nothing.

### 4. The crown as the turn began is a stamp

`TurnTally.MonarchAtStart`, set by `resetTurnTallyLocked` from `Game.Monarch` as each turn begins
and read through `Game.MonarchAsTurnBegan`. It rides the turn tally, so `Clone`, the snapshot and
undo carry it with no new plumbing. The snapshot shape grew by one additive field
(`turnTally.monarchAtStart`, recorded in `testdata/snapshot_shape/v7.txt`, no version bump): a file
written before it restores with nobody stamped, which only makes Knights of the Black Rose's
intervening "if" false for the rest of that turn — weaker, never stronger.

### 5. The card vocabulary

In `cards/effects/monarch.go`:

| Shape | Printed text |
|---|---|
| `BecomeTheMonarch{}` | "you become the monarch" (Player defaults to the controller) |
| `WhenThisEntersYouBecomeTheMonarch(name)` | the ETB every monarch permanent prints |
| `YouBecameTheMonarch` / `WheneverYouBecomeTheMonarch` | "Whenever you become the monarch" (Custodi Lich) |
| `AnOpponentBecameTheMonarch` | "Whenever an opponent becomes the monarch" (Knights of the Black Rose) |
| `YoureTheMonarch(g, you)` | "if / as long as / while you're the monarch" |
| `AnOpponentIsTheMonarch(g, you)` | "if an opponent is the monarch" (Queen Marchesa) |

Where the condition is read follows the card. The Courts' "If you're the monarch, … instead" is a
clause of the effect, read at resolution (CR 608.2), not an intervening "if" — a Court whose
controller lost the crown in response still pays the small half. Queen Marchesa's and Knights of
the Black Rose's are intervening "if"s (CR 603.4), checked at the trigger and again at resolution.
Entourage of Trest's is a layer-6 static (§3). Regal Behemoth's is the condition of a triggered mana
ability (ADR 0074), read as the land is tapped.

### 6. "Until an opponent becomes the monarch" is an event-conditioned delayed trigger

Palace Jailer exiles a creature "until an opponent becomes the monarch". The issue asked whether
the ADR 0063 duration model can express that. It cannot, and should not: a `Duration` says when a
*continuous effect* stops applying, and this is a one-shot exile with an "until" (CR 610.3), whose
end is a second one-shot that returns the card.

The shape that fits is the one ADR 0026's 2026-09-18 amendment built for "when you next cast": a
delayed trigger with an **event** condition. The exile schedules one with `On:
[EventMonarchChanged]`, the keyed condition `monarch/an-opponent-became` (new monarch ≠ the
trigger's controller, who is the player that controlled the Jailer's ability, CR 603.7d), the
exiled card as its payload, flicker's `flicker/return-exiled-to-owners` body, and an **Indefinite**
`Duration` — the "this turn" default every other event-conditioned trigger takes would silently
release nothing and drop the trigger at cleanup. Keyed, so a table with a creature jailed is a
restore point.

The return lives on the game, not on the Jailer, because the event is about the crown: a Jailer
that dies keeps its creature exiled, and one bounced and recast exiles a second creature without
releasing the first. An opponent who already wears the crown when the exile resolves releases
nothing — they did not *become* the monarch after it.

### 7. The log stays silent about it

`EventMonarchChanged` is on the log gate's silent list
(`protocol/log_event_kind_gate_test.go`): the line that moved the crown already says so — the
`LogResolve` of "Palace Jailer — you become the monarch" or "the monarch — Bob becomes the
monarch", or the `LogEliminated` of the monarch who left — and `GameView.monarch` carries the
holder. No wire change.

## Consequences

- Twelve catalog cards: Court of Grace, Court of Ambition, Court of Cunning, Court of Bounty,
  Court of Ire, Queen Marchesa, Palace Jailer, Entourage of Trest, Custodi Lich, Knights of the
  Black Rose, Regal Behemoth and Throne of the High City. Eleven are `full`; Palace Jailer carries
  one caveat (below).
- A test for CR 725.4's second clause (the active player is the monarch and leaves: the NEXT
  player takes it) now exists beside the first.
- The effect-key ledger gains `condition monarch/an-opponent-became`.

### Open

- **Palace Jailer when its controller leaves.** `eliminatePlayerLocked` drops the departed
  player's delayed triggers (CR 800.4a) *before* the CR 725.4 hand-on crowns someone else, so the
  jailed creature stays exiled for good even though the player who takes the crown is an opponent
  of the one who left. Declared as the card's caveat and pinned by
  `TestPalaceJailerControllerLeavingKeepsTheCreatureExiled`. Closing it means deciding what an
  "until" return owes when the player whose effect created it is gone — a question for every
  event-keyed "until", not for this card.
- **The return uses the stack.** CR 610.3 makes an "until" return an immediate one-shot; here it
  is a delayed trigger, so there is a response window with the creature still in exile. This is the
  posture the Oblivion Ring family (Ossification, Hostage Taker) already takes, uncaveated.
- **Court of Locthwain is not built.** Its first half is `ExileTopWithPermission` (any type,
  while exiled); its monarch half — "until end of turn, you may cast **a** spell from among cards
  exiled with this enchantment without paying its mana cost" — is a *single-use* free cast over a
  set of cards exiled by one source. `CastPermission.Cost: "{0}"` over that set would let every one
  of them be cast free, which is stronger than printed. It waits on a use-count on a granted
  permission.


## Amendment (2026-10-02, [#1729](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1729)): the three open items, closed

All three items under **Open** are built. §6's decision changes: the return is no longer a
delayed trigger.

**An "until" return is a one-shot effect, not a trigger.** CR 610.3 (September 25, 2026 edition):
"A second one-shot effect is created immediately after the specified event. This second one-shot
effect returns the object to its previous zone." The first two open items are the same mistake
seen from two sides: a delayed trigger used the stack, and it belonged to a controller CR 800.4a
and 800.4d could take out of the game. The Hostage Taker rulings of 2017-09-29 say both halves:
"Nothing happens between the two events, including state-based actions", and the return survives
its owner leaving "because the one-shot effect that returns the card isn't an ability that goes on
the stack".

So the record is `game.UntilReturn` (`game/until_return.go`), stored in `Game.DelayedTriggers` with
`Until` set and the `until/return-to-battlefield` body, and never fired by the trigger harvester:

- An event-keyed "until" keeps §6's `On` and `monarch/an-opponent-became`; the `untilReturns`
  listener marks it due when the event is emitted, with no catalog loaded and past any trigger
  suppressor.
- "Until this leaves the battlefield" names the object (`UntilLeaves`) and is due once it is not on
  the battlefield — a structural test, because leaving the game with its owner emits no zone-change
  event (ADR 0060) and is still the object leaving the battlefield.
- `resolveUntilReturnsLocked` performs every due return together (CR 610.3d) before the state-based
  actions and before any player receives priority, at the CR 704.3 boundary, at the next event
  batch, after a concession and after the sandbox's manual crown. The rest of a resolving spell
  runs first; no card in the catalog reads the returned object within the same resolution.
- `dropDelayedTriggersForLocked` keeps the record when its controller leaves. Palace Jailer's
  controller conceding while wearing the crown hands it to an opponent at that moment (CR 725.4),
  and the creature comes back. A controller who leaves without the crown leaves the record in
  place, and the next opponent of theirs to become the monarch (CR 800.4i) releases it.
- CR 610.3a/b, asked before the exile (`UntilEventHappenedForEffect`): an opponent who becomes the
  monarch after the Jailer's ability triggered means nothing is exiled, and an Ossification removed
  in response exiles nothing — which closes a bug the old leave trigger had, where the card was
  exiled for good.

`effects.ExileUntil` is the card-side primitive; Palace Jailer, Ossification, Hostage Taker and
Sheltered by Ghosts use it. Their old leave triggers stay as legacy rows that fire only for a card
exiled by an older binary, so a restore point from before this change still returns its card and
no restored card counts an ability as lost. Palace Jailer drops its caveat and is `full`.

**Court of Locthwain** is built on `CastPermission.CastsLeft`: one free-cast permission over the
CR 611.2c set, spent by the first spell it opens. Every card in the set also holds the play
permission, so the caster chooses which a cast uses by claiming the free one's alternative cost
(`CastPermissionForClaimLocked`, `CastOffersForLocked`). Locke, Treasure Hunter lands on the same
field.

## Amendment (2026-10-08, [#2039](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2039)): "you can't become the monarch this turn"

Jared Carthalion, True Heir crowns an opponent and then says "You can't become the monarch this
turn." Until now `becomeMonarchLocked` had no gate. No new ADR: the monarch's one write is already
this ADR's subject.

- **A rules gate, stored as data.** `ModCantBecomeMonarch` is a `ScopedEffect` kind with reader
  `rule`, scope game and `Mod.Player` naming the barred player, swept at cleanup (CR 514.2). It is a
  `ScopedEffect` rather than a flag on `Game` for the reason ADR 0109 §4 gave `cantPlayLands`: an
  older binary refuses the unknown kind on restore instead of silently dropping the bar. It follows
  the ADR 0107 §5 pattern (`cantGainLife`), and ADR 0041's vocabulary gains one additive kind under
  schema v7 (corpus file `cant_become_monarch.json`).
- **One reader, at the one write.** `becomeMonarchLocked` asks `playerCantBecomeMonarchLocked` and
  returns without a change, so the CR 725.2 combat-damage steal, a card's "you become the monarch"
  and CR 725.4's hand-on are all covered without per-route checks. The combat trigger still goes on
  the stack (the creature did deal combat damage); its resolution changes nothing. Jared's ruling
  falls out: when the player named can't become the monarch, the current monarch stays the monarch.
- **CR 725.4** says the crown goes to "the next player in turn order who can become the monarch".
  The hand-on skips a barred player; if every survivor is barred there is no monarch.
- **The sandbox's manual `SetMonarch` bypasses the gate** (`writeMonarchLocked`): it is an admin
  correction of the table, not an effect.
- **Authoring.** `effects.CantBecomeTheMonarchThisTurn{Player}` (default: the controller).

**Back-outs.** Deleting the gate line in `becomeMonarchLocked` fails
`TestJaredCarthalionBarsTheCrownForTheTurn` and `TestCantBecomeMonarchRefusesACardEffect`; removing
the skip in the hand-on loop fails `TestMonarchHandOnSkipsAPlayerWhoCantBecomeIt`.

## Amendment (2026-10-08, [#2696](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2696)): ascend and the city's blessing

The city's blessing (CR 702.131c) is the monarch's cousin: a player designation that no card holds,
that gates abilities ("if you have the city's blessing"), and that the layer pass has to notice. No new
ADR: this one already owns the player-level designations, and ADR 0071 (designations that switch an
object's own abilities on) is about objects. The monarch is one holder on the game; the blessing is a
fact about each player, so it lives on the player.

**The designation.** `Player.CitysBlessing` is a plain `bool`, written only by
`grantCitysBlessingLocked` (`game/citys_blessing.go`), which emits `EventCitysBlessing` (`Actor` the
player, `Source` the ascend object) and only on a real change. Nothing clears it: CR 702.131c says it
stays "even if the permanent that caused them to get it leaves the battlefield or they no longer
control ten or more permanents". Before this the catalog approximated "if you have the city's
blessing" with a live "you control ten or more permanents", so a board that shrank shut every card that
asked (Arch of Orazca, Orazca Relic, Tendershoot Dryad, Illustrious Wanderglyph each carried a caveat
for it; they are `full` now). It rides `Clone` and undo (`clonePlayer`), the snapshot
(`seats[].citysBlessing`, additive under schema 7, recorded in `testdata/snapshot_shape/v7.txt`; a
file written before it restores with nobody blessed, which only ever makes a card weaker) and the wire
(`PlayerView.citys_blessing`, public, identical for every viewer). The log narrates it
(`LogCitysBlessing`) because it arrives with no spell or ability of its own.

**Two checks, one per half of the rule.**

- *A permanent with ascend* (CR 702.131b) is a static ability that is true "any time" its controller
  has ten permanents. `citysBlessingSweepLocked` runs from `stateBasedActionsLocked`, after the layer
  recompute and before the destruction pre-pass. It is not a state-based action (CR 704 does not list
  it) and does not count toward `sbaFired`; that pass is simply the one place that runs after every
  action with the board settled and before a player receives priority, which is when an "any time"
  static is observable. A tenth permanent entering, a token arriving, a control change and a keyword
  granted to a permanent already there all reach it the same way. It recomputes the layers again when it
  grants, so statics that read the blessing are in place before the toughness checks. It walks nothing
  once every living player has the blessing.
- *An instant or sorcery with ascend* (CR 702.131a) is a spell ability: `ascendSpellLocked` runs as the
  spell resolves, right after `EventResolve` and before the catalog's `OnResolve`, so a clause that
  reads the blessing ("draw three cards instead") sees the answer the spell has just earned. A copy has
  the ability too. A permanent spell is not asked; its ascend is the static above, which begins when it
  lands.

`ascend` is a canonical keyword (`game.KeywordAscend`), so a deck-imported card works with no catalog
entry and the badge shows. The layer pass bumps on `EventCitysBlessing` for the same reason it bumps on
`EventMonarchChanged`: "as long as you have the city's blessing" is a layer input that no permanent
moving stands in for.

**Authoring.** In `cards/effects/citys_blessing.go`: `YouHaveTheCitysBlessing(g, you)` (the reader),
`YouHaveTheCitysBlessingCondition()` (an activation condition, "Activate only if you have the city's
blessing"), `YouHaveTheCitysBlessingNow` (an intervening "if" trigger condition, CR 603.4; re-check with
the reader in the effect), `WhileCitysBlessing(inner)`, `SelfPumpWhileCitysBlessing(p, t)` and
`SelfKeywordWhileCitysBlessing(kw)` for the common "this creature gets / has … as long as you have the
city's blessing" statics. Read it where the card reads it: "if you have the city's blessing, instead"
is a clause of the effect, read as it resolves (CR 608.2), not an intervening "if".

**Attack and block.** Wayward Swordtooth's "can't attack or block unless you have the city's blessing"
adds one clause to ADR 0107 §2's `AttackTargetRestriction`, `ControllerMustHaveCitysBlessing`: a fact
about the attacking creature's controller alone, so it refuses every target while unmet and the
creature's chip says "<you> doesn't have the city's blessing". The block half is the existing
`CantBlockUnless` block rule. `CantAttackUnlessYouHaveTheCitysBlessing` and
`CantBlockUnlessYouHaveTheCitysBlessing` build them.

**Client.** `PlayerIdentity` shows a read-only marker (the `flag` icon) beside the monarch and
initiative markers on every seat that has it, self and opponent alike. It is not a toggle: there is no
sandbox action for it.

**No new prompt, cost or activation.** The enumerator (`internal/legal`) and the bots need nothing: the
designation is a read, every card that uses it is an ordinary static, trigger or spell, and the one
new prompt (Expel from Orazca's "put it on top instead") is the shared confirm the enumerator already
offers both answers to.

**Back-outs.** Removing the sweep call in `stateBasedActionsLocked` fails
`TestAscendPermanentGrantsTheBlessingAtTen`; removing `ascendSpellLocked` from `resolveTopOfStackLocked`
fails `TestAscendSpellChecksAtResolution` and `TestSecretsOfTheGoldenCityEarnsTheBlessingBeforeItDraws`;
making `CitysBlessingForEffect` read the live permanent count again fails
`TestArchOfOrazcaDrawsWithTheCitysBlessing` and `TestSamiBOrazcaRelic`; removing the
`EventCitysBlessing` case from `layerVersionBump` fails
`TestRadiantDestinyGivesVigilanceWithTheBlessing` and `TestSlipperyScoundrelIsHexproofAndUnblockableWithTheBlessing`;
dropping the new clause from `unmetDefenderClauseLocked` fails `TestWaywardSwordtoothAttacksOnlyWithTheBlessing`.

**Cards (16, all Full).** Orazca Relic, Arch of Orazca, Tendershoot Dryad and Illustrious Wanderglyph
(caveats cleared); Wayward Swordtooth, Ocelot Pride, Twilight Prophet, Andúril Narsil Reforged, Vona's
Hunger, Radiant Destiny, Detective of the Month, Expel from Orazca, Kumena's Awakening, Secrets of the
Golden City, Slippery Scoundrel and Golden Demise. **Still open:** eleven ascend cards nobody has built
yet ([#2706](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2706)); Timestream Navigator also waits
on a "put this on the bottom of its owner's library" cost, and Tilonalli's Summoner on a "may pay
{X}{R}" as its trigger resolves.

## Amendment (2026-10-29, [#4475](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4475)): storied and the enduring story, one sweep with the blessing

The Hobbit's storied (CR 702.195, September 25, 2026 edition) is ascend's static with a different
count: "Any time you control three or more permanents that are artifacts, Sagas, and/or legendary and
you don't have an enduring story, you have an enduring story for the rest of the game" (702.195a). The
enduring story is a designation with no rules meaning of its own that any number of players may have
(702.195b), and the continuous effects are reapplied before triggers are checked once a player gets it
(702.195c). Those are CR 702.131b, c and d word for word. No new ADR: this amendment's 2026-10-08
predecessor already owns the per-player designation, and the right model is the same one.

**One sweep, not two.** `citysBlessingSweepLocked` becomes `earnedDesignationsSweepLocked`
(`game/earned_designations.go`), which walks a fixed table of rows: the keyword, the threshold, which
permanents count, the player's flag, and the one write that sets it. Ascend's row counts every permanent
(ten); storied's counts a permanent that is an artifact, legendary or a Saga after continuous effects,
once however many of the three it is (three). The table is package-level, never a field of `Game`, so the
closure census does not move. The call site in `stateBasedActionsLocked`, the recompute after a grant, the
zero-allocation tallies and the "walk nothing once everybody has it" exit are the blessing's, unchanged.
The blessing's spell half (`ascendSpellLocked`) stays where it was: storied appears only on permanents.

**The designation.** `Player.EnduringStory`, written only by `grantEnduringStoryLocked`
(`game/enduring_story.go`), which emits `EventEnduringStory` on a real change only. Nothing clears it.
It rides `Clone` and undo, the snapshot (`seats[].enduringStory`, additive under schema 9, recorded in
`testdata/snapshot_shape/v9.txt`; an older file restores with no story, which only makes a card weaker)
and the wire (`PlayerView.enduring_story`, public and identical for every viewer). The layer pass bumps
on the event (702.195c) and the log narrates it (`LogEnduringStory`, "Pat has an enduring story").
`storied` is a canonical keyword (`game.KeywordStoried`), so a deck-imported card works with no catalog
entry.

**Authoring.** `cards/effects/enduring_story.go` is the blessing's vocabulary renamed:
`YouHaveAnEnduringStory`, `WhileEnduringStory`, `SelfWhileEnduringStory`,
`SelfPumpWhileEnduringStory`, `SelfKeywordWhileEnduringStory`, and `DoesntUntapUnlessEnduringStory`
(Bombur's CR 502.3 restriction, read at each untap step). The bodies they share with the blessing's
helpers (`whileYouHave`, `selfCreature`, `pumpBy`) moved into `citys_blessing.go`, so the two sets cannot drift.

**Recruit.** CR 701.70a, "Draw a card, then discard a card. If you discarded a nonland card this way,
create a 1/1 white Human Soldier creature token", is connive's shape with a token for the counter, and
is built the same way (`effects.Recruit`, `cards/effects/recruit.go`): draw, then the player-chosen
discard with a registered continuation (`choose-cards/recruit-discarded`, #4253), so a table waiting on
the discard is a restore point and nothing is captured. The recruiter is the effect's controller, which
is "you recruit" on an opponent's turn too.

**Client.** `PlayerIdentity` shows a read-only marker (the `book` icon, `L.enduringStory`) beside the
city's blessing on every seat that has it.

**No new prompt, cost or activation** for the designation; recruit's prompt is the shared discard the
enumerator already answers.

**Back-outs.** Dropping storied's row from `earnedDesignations` fails
`TestStoriedGivesAnEnduringStoryAtThreeArtifactsSagasOrLegendaries`, `TestEachStoriedPermanentCountsOnce` and
`TestALegendaryStoriedPermanentCountsItself`; counting every permanent for storied fails the first two;
making the recruit continuation ignore the land check fails `TestRecruitDiscardingALandMakesNoToken` and
`TestRecruitTheDiscardIsTheRecruitersChoice`. The layer bump on `EventEnduringStory` is pinned by the
storied cards' tests, which land with the cards.

## Amendment (2026-12-28, [#9607](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9607)): an arrival settles the designations before anything triggers on it

The state-based-action pass runs between resolutions, so it was too late for the rest of the ability that
made the count. Ocelot Pride's Cat as the tenth permanent gave no blessing to "Then if you have the
city's blessing", and Bifur entering as the third legendary permanent didn't double his own trigger. CR
702.131b and 702.195a say "any time"; CR 702.131d and 702.195c put it before triggers are checked.

`settleEarnedDesignationsLocked` now runs just before every `EventETB`, on the shared entry, the manual
move and a spawn. It asks first whether a player still without a designation has its keyword on a
permanent or the face-up plane, so an ordinary arrival never pays for a recompute. The pass in
`stateBasedActionsLocked` stays, for a control change, a type change and a granted keyword.

**Not covered.** A control change, or a keyword granted by a layer effect, in the middle of a resolution
still waits for that pass.
