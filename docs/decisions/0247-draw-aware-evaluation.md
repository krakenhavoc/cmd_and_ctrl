# ADR 0247 — Draw-aware evaluation: the bot's own library, and opponents from public information only

**Status:** Accepted · 2026-12-26 · S75 — Agents at the table: a current seat, quieter turns, sharper bots (#8362).
**Numbering:** checked on 2026-12-26 after fetching every remote branch (853 refs) and listing `docs/decisions/` on each, as [README.md](README.md#picking-a-number) says. The highest number on any branch was 0246, so this is **0247**.
**Builds on:** ADR 0033 §3 (a policy reads the seat's view and nothing else) and its rule that a policy keeps nothing between games, and ADR 0246 (an opponent's hidden cards estimated from what it has shown).

## Context

The owner asked on 2026-12-25 (#8362, answering #8277) for bots that "look ahead of what someone would draw so that they can make the best decision".

The heuristic priced every draw off constants written for an average precon. A drawn card was a land at `drawnLandShare` (0.36: `draw_for_land.go`, and `revealed_lands.go`'s deck estimate), a milled card at `millLandShare` (0.40: `dredge.go`, `landfall.go`), and a free cast off the top hit at `cheapSpellShare` and `uncappedSpellShare` (`unused_rows.go`). A 30-land deck and a 42-land deck read the same, and so did the first draw of a game and the fortieth, after twenty lands had been played.

A player at the table knows more than that about their own deck: they built it, so they know what the library still holds by taking the cards they can see away from the list. They know nothing of an opponent's library but what the table has shown. The bot's view (ADR 0033 §3) carries neither the list nor any library's contents, so the first of these needs a channel and the second must stay without one.

## Decisions

1. **A seat is told its own decklist, once, and nothing else.** `aiseat.OwnDeckReader` is an optional policy extension (`aiseat/own_deck.go`). At the seat's first decision the runner hands it `OwnDeckOf(game, seat)`:
   - every non-token card the seat **owns** (CR 108.3), in any zone, and no card any other seat owns, wherever it is;
   - as a multiset grouped by name and sorted by name (name, land or not, mana value, copies), so neither the library's order nor which cards are in the library rather than elsewhere can be read from it;
   - once, so it says nothing about how the game has moved the cards since.

   It is read from the game's zones under the read lock, not from the lobby's deck, so a stand-in seated mid-game is told the same list. It is found through `aiseat.Capability`, so it reaches the heuristic inside `rules.Filter` and the model tiers. The pinned baseline does not implement it and is never told. This is the one place the runner passes a policy something the view does not carry, and the only thing it carries is what a human in the seat knows before the game starts. `Input` is unchanged, and so is the type gate: no policy package imports `internal/game`.

2. **The own-library model.** With `Config.DrawsReadOwnLibrary`, each decision the heuristic builds `ownLibrary` (`aiseat/heuristic/own_library.go`): the decklist less the seat's own cards it can see outside the library (hand, graveyard, command zone, battlefield, stack, exile, phased out; tokens and nameless face-down cards left out), scaled to the library's count on the view. The scaling spreads cards that left the library unseen (an opponent's face-down exile, a name the view spells differently) over what is left, and keeps the model from ever holding more cards than the library has. From it come the chance a card is a land, the share of nonland cards at a mana value or less, and the hypergeometric chance that n cards hold a land. The first consumers are the constants above:
   - `libraryLandEstimate` (`revealed_lands.go`), and so the reveal-for-lands price and `revealFindsLand` (`searched_land_drop.go`);
   - `draw_for_land.go`'s chance that a draw spell finds the land drop;
   - `dredge.go`'s mill and dredged-land shares and `landfall.go`'s expected landfalls;
   - `unused_rows.go`'s free-cast hit shares.

   With the switch off, or with no list told for this seat, every consumer keeps its constant.

3. **Opponents' draws are estimated from public information only.** No channel carries an opponent's decklist, library order or library contents to a policy, and none is to be added. An estimate of what an opponent may draw or hold reads only what the seat's view shows: cards seen this game, the visible commanders' colours, hand and library counts, and generic Commander base rates. ADR 0246's `counterChance` is the model for it. Where a future consumer needs an opponent's expected draw (an answer to a combo one draw away, #8277), it follows that pattern.

4. **Fairness is tested at both ends.** `aiseat/own_deck_test.go` holds that the list holds no card another seat owns (even one in the seat's own hand), no token, the same list for any library order, and that the runner tells the policy once, through a wrapper, before its first decision, for its own seat. `heuristic/own_library_internal_test.go` holds that changing everything an opponent has, in every zone the view carries, leaves the model unchanged, and that a list told for another seat is not used. `TestPolicyPackagesDoNotImportGame` still walks every policy package.

5. **A switch, measured before it ships.** `Config.DrawsReadOwnLibrary` lives in `config_lands.go`. It is off in `BaselineConfig`, and the arena seats it as `heuristic-with:DrawsReadOwnLibrary` / `heuristic-without:DrawsReadOwnLibrary`. It is on in `DefaultConfig`, because the 576-game head to head showed no regression: 287 of 574 decided games, 50.0% (95% CI 45.9–54.1%), Elo +0 (−28 to +28). The measurement is [8362-draws-read-the-own-library.md](../bot-measurements/8362-draws-read-the-own-library.md). Nothing changes on the wire, in a snapshot or in the catalog.

## Consequences

- The first consumers are narrow: land odds for draw spells and reveals, mill and dredge, landfall counts and free casts off the top. The owner's other examples (holding a counter because the bot likely draws gas, outs to a wipe) need consumers of their own, priced on the same model, each measured.
- The list is read once. A card that joins the deck mid-game (a card an opponent gives the bot to own, which is rare) is not counted, and one the bot loses ownership of still is. Both are spread by the scaling.
- Names are matched as the view spells them. A card whose view name differs from its game name (a transformed double-faced card on the battlefield) is not subtracted, and its weight is spread by the scaling.
- A human in the seat could also remember the cards they saw go to the bottom of the library, or a top card a scry left there. The model does not: it reads only where cards are now, and ADR 0033's rule that a policy keeps nothing between games is unchanged. A memory of the library's known cards would be a later amendment. (Amendment 4 does this, and needs no memory: the view already shows them.)

## Amendment 1 (2026-12-26, #8470): outs to a wipe

The Consequences above name "outs to a wipe" as a consumer the model did not have. This amendment adds it.

1. **The list says which of the seat's cards are wipes.** `aiseat.DeckCard` gains `Wipe`. It is set when the card's catalog purpose, or one of its modes, declares a sweep (ADR 0126 §4) that is not of attacking creatures only (`deckCardWipes`, `aiseat/own_deck.go`). §1's other rules hold: the flag is read once, only for cards the seat owns, from the text a player knows of their own deck. It never says which copies are in the library.
2. **The model counts the wipes left.** `ownLibrary.wipes` is the decklist's wipes less the bot's own wipes in sight, scaled like the rest of the model.
3. **The reserve counts the outs.** Under `Config.WipeReserveCountsOuts` (`heuristic/wipe_outs.go`, in `config_lands.go`), #6658's `KeepWipeReserve` is scaled by the chance that the bot's next `wipeOutsDraws` (2) draws hold no wipe, hypergeometric on the model. Three wipes left in 70 cards keep about 92% of it, six about 84%. With the switch off, or with no list told, the reserve is whole. It is off in `BaselineConfig` and on in `DefaultConfig`. The head to head ([8470-wipe-outs.md](../bot-measurements/8470-wipe-outs.md)) changed no game's result over 1,152 games on the curated and precon tables, 288 / 576 on each (Elo +0, −28 to +28), because those decks hold few wipes. On #6658's judged window the decision moves the way the amendment intends.
4. **Fairness.** `aiseat/own_deck_test.go` (`TestOwnDeckOfMarksTheSeatsWipes`) holds that another seat's wipe, even one in this seat's library, is not listed. `heuristic/wipe_outs_internal_test.go` holds that an opponent's wipes in every zone the view carries, including a library the view should never carry, leave the outs unchanged. It also holds that a list told for another seat is not used.

What is left of the look-ahead request is #8474.

## Amendment 2 (2026-12-26, #8588): outs in hand

Amendment 1 counts only the wipes the bot might draw. A second wipe already in its hand is a surer out, and so is a tutor in hand that can find any card while a wipe is left in the library. This amendment counts both (#8474 piece 3).

1. **The catalog says which tutors find any card.** `game.Purpose` gains `TutorsAnyCard`, the number of `Tutors` that can find any card ("Search your library for a card") and put it into the hand or on top of the library: Demonic, Vampiric, Grim, Diabolic and Cruel Tutor, Imperial Seal and twelve others. It is not set for a search that names a card type or quality (Mystical, Worldly, Enlightened Tutor), sends the card elsewhere (Beseech the Mirror), may not happen (Rhystic Tutor) or may lose the card (Gamble), or belongs to a permanent's ability rather than its cast (Wishclaw Talisman). `effects.CheckPurpose` refuses a count above `Tutors`. `TestAnyCardTutorsMatchThePrintedCard` (`cards/coverage`) holds every declaration to the printed text, and it holds every printed any-card search either to a declaration or to a listed reason. Nothing changes on the wire.
2. **The list carries it.** `aiseat.DeckCard` gains `TutorsAnyCard`, read once from the cast row of each card the seat owns, as `Wipe` is (§1's rules hold).
3. **The hand counts.** Under `Config.WipeOutsCountHand` (`heuristic/wipe_outs.go`, in `config_lands.go`, which needs `WipeReserveCountsOuts`), a sweep's cast pays none of #6658's reserve when another card in the bot's own hand has a wipe's name on its list, or a tutor-for-any-card's name with a wipe still left in the own-library model. The cast card itself is left out by instance. The kept wipe is still there, so nothing is spent. The measurement is [8588-wipe-outs-in-hand.md](../bot-measurements/8588-wipe-outs-in-hand.md).
4. **Fairness.** Only the bot's own hand is read, against its own list, and only cards the bot owns count. `heuristic/wipe_outs_hand_internal_test.go` holds that an opponent's wipes and tutors (in its hand, its graveyard, exile, and a library the view should never carry), a card of another owner in the bot's hand, and a list told for another seat leave the reserve whole. `aiseat/own_deck_test.go` (`TestOwnDeckOfMarksTheSeatsAnyCardTutors`) holds that another seat's tutor is not listed.

## Amendment 3 (2026-12-26, #8457): what a tutor cast would find

A tutor's cast was priced at one card in hand times `TutorWeight`, less the card spent, whatever the library still held: +0.60 for Demonic and Diabolic Tutor in every window. #8457 asked for a decision on how the cast reads what it would find. This amendment records it: the cast reads the model of §2, and nothing new reaches the policy.

1. **The find is the best reachable card the model expects.** Under `Config.PriceTutorCasts` (`heuristic/tutor_cast.go`, in `config_cards.go`), a hand tutor's find (an instant or sorcery that searches to hand or the top and need not find a land; `handTutor`) is priced as the highest mana value, at most the bot's mana sources plus one, at which the model expects at least half a nonland card: a card in hand (`Weights.Hand`) plus `Weights.PermanentPerMana` a mana. The flat `Hand × TutorWeight` is its floor. A deck with a 6-drop left and six mana next turn prices the find at 4.20 (the cast at +3.00); one with only 2-drops left keeps about its old price.
2. **§1 and §3 hold.** The price reads the decklist the seat was told and what it can see of its own cards, as §2 does. An opponent's tutor is never priced on the bot's library: the premium is only for a card the bot owns. With the switch off, or with no list told, the flat price stands.
3. **What it can't tell.** The list carries names, mana values, land and wipe flags only, so a 6-mana dud and a 6-mana finisher are priced alike. A per-card price in the list would be a later amendment, if a measurement shows the mana-value reading choosing badly.
4. **Measured before it ships.** On in `DefaultConfig`, off in `BaselineConfig` and as `heuristic-without:PriceTutorCasts`. The measurement is [8457-tutor-cast-reads-the-library.md](../bot-measurements/8457-tutor-cast-reads-the-library.md).

## Amendment 4 (2026-12-27, #8625): the library cards the seat knows

The Consequences say the model forgets a card the bot put on the bottom, or left on top, with a scry, and that remembering one would take a memory. The Context says that no library's contents are on the view. Both are wrong about the seat's own library, and this amendment corrects them (#8474 piece 4).

1. **Nothing is remembered: the view already says it.** The engine records who knows each card (`Card.KnownBy`), and the seat's view of its own library (`redactOwnLibrary`, `protocol/view.go`) shows each card the seat knows, by name, at its real position. The others are nameless and in instance-ID order, so their order says nothing. A shuffle clears the knowledge, a draw or a mill moves the card out, and a card put back by an effect the seat saw is known again. So the policy keeps no state for this, ADR 0033's rule that it keeps nothing between games is untouched, and no channel is added to §1.
2. **The model splits the library.** Under `Config.KnownLibraryCards` (`heuristic/known_library.go`, in `config_lands.go`, which needs `DrawsReadOwnLibrary`), the decklist less the cards in sight also loses the library's known cards, and what is left is scaled to the positions the seat does not know. A question about the next n cards reads each known card where it lies and draws only the unknown positions from that pool. A land on the bottom is no longer a likely draw, and a land left on top is a certain one. Questions about the whole library count both parts.
3. **Who asks about the next cards.** The draw that may find a land, the reveal for lands, expected landfalls, dredged lands, free casts off the top and outs to a wipe. With no known card in the library, or with the switch off, every price is what it was.
4. **Not while the library is being handled.** While the bot has a search, scry, surveil, look or put-back prompt open, the known cards are ignored: the cards on show are about to move, or the library is about to be shuffled.
5. **Fairness.** Only the seat's own library is read, and only cards the view marks known to it. The tests hold that an opponent's library never moves the model, even one full of named cards, that an unknown card in the bot's own library is never read, and that a real game's shuffle clears it.
6. **Measured before it ships**, off in `BaselineConfig` and as `heuristic-without:KnownLibraryCards`. The measurement is [8625-known-library-cards.md](../bot-measurements/8625-known-library-cards.md).

## Amendment 5 (2026-12-26, #8587): an opponent one piece from a drain loop

§3 lets an estimate of an opponent's draws read public information only, in the style of ADR 0246's `counterChance`. This amendment adds the first such consumer (#8474 piece 2). #8277's `alt_win.go` already prices a declared alternate win that is met now or one step away. What it did not price is a two-card win one piece short, and the catalog already declares one: #8011's drain loop, whose halves are the `life_gain` row with `LoseLifeThatMuch` (Sanguine Bond, Vito) and the `opponent_loses_life` row with `GainLifeThatMuch` (Exquisite Blood, Bloodthirsty Conqueror). No new seam and no catalog change is needed.

1. **The estimate.** Under `Config.OneDrawFromLoop` (`heuristic/one_draw_win.go`, in `config_lethal.go`, which needs `DrainLoopLethal`), an opposing seat that controls one half and none of the other has a chance of holding or drawing the missing half by its next turn (`oneDrawLoopChance`). It is `counterKnownShare` (0.85) when the bot has seen a missing half in that seat's hand (`KnownByYou`). Otherwise it is 0 when the seat's visible commanders have no black (every declared half is black; `mayCastColor`, which `mayCastBlue` now calls). Otherwise it is `oneDrawLoopDeckShare` (0.5, the chance a deck that runs one half runs the other), halved for each missing half the seat has lost to its graveyard or owns in exile, times (unseen hand + 1) / (unseen hand + library).
2. **The price.** Removal at the lone half (`threatRemovalValue`), and a counter at it as a spell (`counterThreatOf`), are priced at least `LethalClockFloor` × min(1, chance / `OneDrawWinShare`). With `OneDrawWinShare` at 0.5, a seen partner prices the lone half at the lethal-threat level, as an assembled loop is. An unseen one, at about 0.05 for a hand of five and a library of 60, prices it under 1, which is at or below a body's own board price. From public information a named card is about one draw in the library's size, so "one draw away" is a lethal threat only when the bot has seen the piece.
3. **Fairness.** `heuristic/one_draw_win_internal_test.go` (`TestOneDrawLoopReadsNoHiddenCard`) holds that an opponent's unseen hand cards carried with names and rows, and library cards carried in the view, leave the estimate and the price unchanged. `one_draw_win_test.go` holds that an unseen partner in hand does not move a removal pick.
4. **A switch, measured.** It is off in `BaselineConfig`; the arena seats it as `heuristic-without:OneDrawFromLoop`. The measurement is [8587-one-piece-from-a-drain-loop.md](../bot-measurements/8587-one-piece-from-a-drain-loop.md).

Combos that the catalog does not declare (#8587's other half, a combo one piece short in general) stay unpriced: reading them would need a catalog declaration of known pairs, an owner decision first.

## Amendment 6 (2026-12-27, #8549): the creatures the deck's own spells return

Amendment 3 left a per-card price out of the list. A reanimation deck needs one: whether Unburial Rites on Birds of Paradise is a waste depends on what Buried Alive could still find.

1. **The list says what the deck's reanimation could return.** `aiseat.DeckCard` gains `Creature`, `Power`, `Toughness`, `Keywords` and `ReturnedBy`. They are set only for a creature card that a spell on the same list declares it could return from its owner's graveyard, and `ReturnedBy` names those spells. The engine's own target clause decides (`game.ReanimationsAmongForEffect`), so Persist names no legendary creature, and a creature that leaves the graveyard on its own (Worldspine Wurm) is left out. §1's rules hold: it is read once, only for cards the seat owns, from what the cards print, and never says which are in the library.
2. **The model lists the ones left.** `ownLibrary.creatures` is those creatures less the bot's own in sight, whether or not the library's known cards (amendment 4) include them: a search finds either.
3. **One plan, two prices.** Under `Config.ReanimationWaitsForSetup` (`heuristic/reanimation_setup.go`, in `config_graveyard.go`), a targeted reanimation is charged what a better creature is worth over its target when an enabler the bot can use now would put that creature into its graveyard. The enabler's cast is credited with the same creature. It counts in full when the open mana pays for both, and at 0.6 when the spell waits for the next turn.
4. **It looks one turn ahead and no further.** An enabler the bot has no legal cast or activation of now is not counted, so a bomb stuck in hand with no way to discard it holds nothing back.
5. **What it can't tell.** The body is the printed one, so an enters trigger or a static ability is worth nothing in the library. The target on offer is priced with its triggers. Both err toward casting now.
6. **Fairness.** `aiseat/own_deck_test.go` (`TestOwnDeckOfMarksWhatTheSeatsSpellsReturn`) holds that another seat's creature is not listed and another seat's reanimation spell marks nothing. An opponent's library is never read (§3).
7. **Measured**, off in `BaselineConfig` and as `heuristic-without:ReanimationWaitsForSetup`. The measurement is [8549-a-reanimation-waits-for-its-setup.md](../bot-measurements/8549-a-reanimation-waits-for-its-setup.md).

## Amendment 7 (2026-12-28, #8457): a suite position may carry the list

Amendment 3's price could not be tested in the strength suite. A position stored only `aiseat.Input`, so the policy was told no deck and every tutor in the suite was at its flat price, with the switch on or off.

1. **A position may carry `own_deck`.** It is the seat's `[]aiseat.DeckCard`, the same list §1 gives a policy at a table, in JSON (`aiseat.DeckCard` gains JSON tags; nothing else serialises it). The field is optional and additive, so every existing position loads unchanged and is still asked with no deck.
2. **It is told for that position alone.** `suite.Run` asks the positions that carry a list one at a time, after the rest. It calls `SetOwnDeck` with the position's seat and list just before, and with no list just after. A policy that is not an `OwnDeckReader` is asked as before.
3. **§1 and §3 hold.** The list is the seat's own cards, as a table's runner would give it. A labeller who writes one by hand must not add another seat's cards.
4. **Harvest fills it (#9968).** The runner hands the list it told the policy to its observer as well (`aiseat.OwnDeckObserver`, optional, as `SpendObserver` is), and the decision log writes it as one `kind: "own_deck"` record per game and seat, before that seat's first window. The record is additive: `decisionlog.Scan` skips every record with a kind, so window counters and replays see what they saw before, and `RecordVersion` is unchanged. `suite harvest` reads the records with `ScanAll` and gives each position the list of its own game and seat; a seat told no list has no record and its positions none. The file already holds every seat's hand, so a list adds no new reader (the log stays operator-only).
