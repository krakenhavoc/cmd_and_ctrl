# ADR 0250 — Emperor as a table option (CR 809, 801, 804)

**Status:** Accepted · 2026-12-26 · S75 — Agents at the table: a current seat, quieter turns, sharper bots (owner-requested addition, epic [#8520](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8520), issue [#8523](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8523)).
**Numbering:** checked on 2026-12-26 at 21:34Z after `git fetch --prune`, with the loop in [README.md](README.md#picking-a-number) over `docs/decisions/` on all 878 remote heads. The highest number in use was 0249 (Oathbreaker), and no comment on #8520–#8524 claimed a higher one, so this ADR is **0250**. Star ([#8524](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8524)) was asked on #8523 to take 0251 or higher.
**Builds on:** [ADR 0248](0248-two-headed-giant-and-the-team-seam.md) (the team seam: `Player.Team`, `IsOpponent`, `AreTeammates`, the team's departure and win), [ADR 0231](0231-archenemy-as-a-table-option.md) (an option built before it is offered), [ADR 0093](0093-granted-abilities.md) (a layer-6 granted ability), [ADR 0148](0148-capacity-limits-for-a-public-launch.md) (the table-load cap) and [ADR 0041](0041-game-persistence.md) (additive snapshots).

---

## Context

Ian asked for Emperor on 2026-12-26 (epic #8520), after Two-Headed Giant, whose team seam it reuses. It is the first table above four seats.

The rules come from the pinned text (`MagicCompRules 20260925.txt`, "effective as of September 25, 2026", `work/s82-cards:cr.txt`). Every number below was checked against it:

- **CR 809.1.** Two or more teams of three players each.
- **CR 809.2.** Each team sits together. Its emperor sits in the middle, and the other two are generals.
- **CR 809.3a.** The range of influence is limited to 2 for emperors and 1 for generals (rule 801).
- **CR 809.3b.** Emperor games use the deploy creatures option (rule 804).
- **CR 809.3c.** A player can attack only an opponent seated immediately next to them, a planeswalker that player controls, or a battle that player protects.
- **CR 809.4.** Randomly determine which emperor goes first. Turn order goes to the players' left.
- **CR 809.5a–c.** A team wins if its emperor wins, loses if its emperor loses, and draws if its emperor draws.
- **CR 809.6a.** The seating puts no emperor within another emperor's range.
- **CR 809.7.** A team's resources are not shared. Teammates may review each other's hands. Teammates can't manipulate each other's cards or permanents.
- **CR 801.2.** A range of influence is measured in player seats, and it covers spells, abilities, effects, damage dealing, attacking, making choices and winning the game. **801.2b**: a player is always within their own range. **801.2c**: who is within each range is determined as each turn begins. **801.2d**: an object is within range if its controller is (a battle, also if its protector is).
- **CR 801.3.** Creatures can attack only opponents within their controller's range.
- **CR 801.4.** Objects and players outside a player's range can't be the targets of spells or abilities that player controls.
- **CR 804.2.** Each creature has "{T}: Target teammate gains control of this creature. Activate only as a sorcery."
- **CR 102.3.** A player's teammates are the other players on their team, and their opponents are every player not on it.
- **CR 103.8c.** In a multiplayer game other than Two-Headed Giant, no player skips the draw step of their first turn.

## Decision

### 1. The option and the six-seat table

`TableSettings.Emperor` (`emperor`, `omitempty`). It is locked at Start (`ErrEmperorLocked`), logged as the `emperor` settings line, and sent on the wire as `TableSettingsView.emperor`.

- **Six seats.** `TableSettings.SeatCap()` is six with the option on and the format's otherwise. `MaxPlayers` stays 4: every other table is unchanged, and `MaxTableSeats` (6) sizes the per-seat arrays (earned designations, planar ascension). `AddPlayer` and the lobby's `max_seats` read `SeatCap`.
- **Start refuses** a table without exactly six seats (`ErrEmperorSeats`, CR 809.1), and Emperor beside Archenemy or Two-Headed Giant (`ErrEmperorVariant`), since each seats the table its own way. Emperor is checked first.
- **Patch refusals.** The option can't be turned on in a two-seat format (`ErrEmperorFormat`), and it can't be turned off while more seats are taken than the format has (`ErrFormatSeats`).
- **Format.** Any multiplayer format. Commander's rules apply as usual: each player has their own life total (40) and their own commander damage (CR 903.10a), because CR 809.7 shares nothing.

Only CR 809.1's standard size is built: two teams of three. CR 809.6's larger teams need a bigger table than this beta has.

### 2. Teams, emperors and generals

`Player.Team` comes from the seat, as in ADR 0248 §2: seats 0–2 are team 1 and seats 3–5 team 2. The middle seat of each, 1 and 4, is its emperor (`IsEmperorLocked`). Around the table that reads general, **emperor**, general, general, **emperor**, general. So the two teams' generals sit next to each other on both sides, and each emperor's range of 2 reaches both opposing generals but never the other emperor, which is CR 809.6a's seating.

The lobby moves a player between roles by moving their seat (`SwapSeats`, from #8521). A bot can take any seat, so a bot can be an emperor or a general.

The team seam needed one split. ADR 0248 read "the game has teams" as "the teams share life and turns". `teamsInPlayLocked` now means any teams, and `sharedTeamLocked` (`Game.SharesTeamTurns`) means Two-Headed Giant's shared life, poison and turns. Every shared-team rule asks the second:
- shared turns, and the teammate as an active player;
- the first-draw skip (CR 103.8b; Emperor follows 103.8c);
- 15 poison;
- the defending team's combined block (`DefendsWith`; at an Emperor table only the attacked player blocks, CR 802.4a);
- one player's "can't lose" or "can't win" covering the team (`sharedTeammatesLocked`);
- `GameView.teams` and `TurnView.active_team`.

Hands follow CR 809.7: a teammate's hand is shown to its partners, through the same `teammateViewer` as CR 810.5.

### 3. Range of influence: attacking and targeting

`RangeOfInfluenceLocked(p)` is 2 for an emperor and 1 for a general, and 0 (no limit) at every other table. `WithinInfluenceLocked(of, who)` counts seats the shorter way round the table. A player is always within their own range (CR 801.2b).

**Turn begin (CR 801.2c).** Distances are counted around `Game.InfluenceSeats`, the seats still in the game as the turn began, which `noteTurnBegunLocked` records. A general who leaves mid-turn therefore still stands between their emperor and the next seat until the next turn begins. From then on the emperor sits next to the opposing general.

**This slice enforces two parts of CR 801:**
- **Attacking (CR 809.3c, which is narrower than 801.3).** `mayAttackPlayerLocked` lets a player attack only an opponent at distance 1, or a planeswalker or battle whose defending player is at distance 1. `canAttackTargetLocked` and `AttackTargetsForEffect` both ask it. So the client's picker, the legal-move enumerator and the declaration verb agree. An emperor between two generals can't attack at all.
- **Targeting (CR 801.4).** `canPlayerBeTargetedByLocked` and `canBeTargetedWithLocked` refuse a player or object outside the range of the source's controller. Those are the gates both the target enumeration and the legality check (at announce and on resolution, CR 608.2b) already go through. An object is placed with its controller on the battlefield and on the stack, and with its owner elsewhere. A battle is also in range through its protector (CR 801.2d). An ability on the stack is placed with its controller.

**"Target opponent" (CR 102.3).** `effects.Opponent()` now asks `IsOpponent`, so at any team table a teammate is no longer a legal "target opponent". This is part of ADR 0248's slice 2b. At a free-for-all table it is "another player", as before.

**Since #8605, four more parts** (each with its test in `emperor_test.go` or `tests/cr/deploy_creatures_test.go`):
- **Activating (CR 801.6).** `MayActivateForEffect` and `MayActivateManaLocked`, the gates the activation, the enumerator and the view share, refuse an ability of an object outside the activator's range. An object is placed with its controller, so this only ever refuses an "any player may activate" row and its kin.
- **Auras and Equipment (CR 801.8, 801.9).** `attachmentLegalLocked` holds an attachment's host to its controller's range (`attachmentWithinInfluenceLocked`). The state-based action then puts an Aura into its owner's graveyard (CR 704.5m) and unattaches an Equipment or Fortification (CR 704.5n), as for any other illegal attachment. A deployed creature that leaves its Equipment's controller's range drops it.
- **"Each opponent" (CR 801.10, 801.11, and CR 102.3).** `effects.Context.Opponents()`, which "each opponent" effects iterate, leaves out a teammate at any team table, and an opponent outside the controller's range at an Emperor table. This also completes ADR 0248's slice 2b for "each opponent". A free-for-all table is unchanged.
- **"You win the game" (CR 801.14).** `WinTheGameForEffect` makes each of the winner's opponents within their range lose instead, as one batch, each through their own "can't lose" gate. An emperor's win takes out both opposing generals but not the other emperor. A lost emperor takes their team (CR 809.5b). *(#9350)* "Every player wins" (`EveryPlayerWinsTheGameForEffect`) is ranged too: each player in range of the effect's controller makes their own opponents in range lose, in one batch. Before, it ended the game with everyone a winner.

**Since em3 (#8523), four more** (`emperor_reach.go`, each with its test in `emperor_reach_test.go`). Each gate answers "yes" at a table without a limited range, and lets an event through when it can't tell who controls its source:
- **Damage (CR 801.2, 801.10).** `damageThroughReplacementsLocked`, the one door every damage event goes through, drops an event whose source's controller (its last-known information) can't reach the player dealt damage, or the controller of the permanent dealt damage. The continuation runs with zero, as for damage prevented in full. So a sweeper like "deals 3 damage to each creature and each player" passes over everything out of range. A plane or phenomenon is exempt (801.18). The sandbox's manual damage mark is exempt too: it is a player's hand on the table, not a source.
- **Other effects (CR 801.10).** While a spell or ability resolves (`resolutionDepth > 0` and the resolving slot, the reading `life_instead.go` already makes), the engine's fire-and-forget entry points do nothing to a player or object out of its controller's range. These are destroy, sacrifice, exile, return to hand, tap, untap, put counters, draw, discard, mill, a life change, and the walk of `LoseLifeEachKeyedForEffect`. The rest of the effect works normally. This covers "destroy all creatures", "each player draws" and "each player sacrifices", whichever way the card walks the seats. Keyed entry points with a continuation (other than the life-loss walk) aren't gated yet (§11).
- **Triggers (CR 801.7).** `harvestMatchLocked` lets an ability trigger only if its event happens entirely within its source's controller's range. That means the event's actor, its target and its card. An object that has left the battlefield is placed where it is now, with its owner (the after-state of 801.7a). The beginning of a step names no object and isn't gated.
- **Choices (CR 801.5a).** `QueueChoosePlayerForEffect`, its as-enters form and `QueueChoosePermanentAsEntersForEffect` offer only players and permanents within the chooser's range.

**Since em4 (#8523), four more** (each with its test in `emperor_reach_test.go`, or in `protocol/emperor_view_test.go` for the hand):
- **The keyed effect entry points (CR 801.10).** The batch doors with a continuation, `DestroyPermanentsKeyedForEffect`, `SacrificeAllKeyedForEffect`, `ExileCardsKeyedForEffect` (and its single-card form), `BounceCardsToHandKeyedForEffect` and `TuckCardsToLibraryKeyedForEffect`, leave out what the resolving effect can't reach, so the continuation is told only what really moved. `ChangePlayerLifeKeyedForEffect` out of range tells its continuation zero, as for a player who has left the game. The "each player" prompt runs, which are the sacrifice legs (`sacrificeTogetherLegsLocked`) and the discard runs (`discardRunLocked`, `discardRunKeyedLocked`), don't ask a player out of range. That covers both the fire-and-forget form and the keyed form.
- **Choices among cards (CR 801.5a).** `QueueChooseCardsForEffect` offers only the cards within the chooser's range, and the pick's floor and ceiling drop with the candidates. When none is in range the offer stands as it is, the free-for-all reading, because CR 801.5c's "closest appropriate player to the left makes the choice" isn't modelled.
- **The world rule (CR 801.12).** `worldRuleDoomedLocked` judges each world permanent against the world permanents its controller can reach. So two emperors' worlds, three seats apart, both stay.
- **Hands (CR 809.7).** Teammates may review each other's hands. The view already showed them through the team seam's hand-review rule (ADR 0248 §6, CR 810.5). `TestEmperorTeammateSeesTheHand` now pins that rule at an Emperor table: both generals and the emperor see each other's hands, and the other team sees none.

**Since em5 (#8523), five more** (each with its test in `emperor_reach_test.go` or `emperor_test.go`, or in `cards/effects/tests/ds/emperor_decider_test.go` for Fact or Fiction):
- **The closest player to the left (CR 801.5c).** `ClosestDeciderToTheLeftForEffect` finds, when nobody the card admits is within its controller's range, the closest of them to the controller's left (the way turns pass, CR 809.4). Three questions use it. An `effects.ChoosePlayer` marked `Decides` (the opponent who separates piles, picks a card or guesses; 32 catalog rows) names that player without asking. The opponent who chooses the mode of an "an opponent chooses one" spell and the opponent who picks an "of an opponent's choice" target come from `decidingOpponentsLocked`, which is the opponents in range (CR 801.5a), or that one player. What such an opponent picks for someone else's spell must be within their own range too (`chooserReachesTargetsLocked`, the Cuombajj Witches example). `GiftOpponentsLocked`, the list for gift, the splice "an opponent gains N life" cost and the opponent choosers, now leaves out a teammate (CR 102.3) and an opponent out of range (CR 801.5a).
- **The single-object keyed doors (CR 801.10).** `MillToZoneKeyedForEffect` (and its "those cards" form), `DiscardRandomKeyedForEffect`, `DiscardCardsKeyedForEffect`, `AddCounterByKeyedForEffect`, and scry and surveil (`keywordLookAtTopForEffect`) do nothing to a player or object out of the resolving effect's controller's range. Their continuation still runs, told nothing happened.
- **Shields (CR 801.13).** A prevention shield a spell or ability made (a scoped record) prevents only what its controller's range reaches (`shieldWithinInfluenceLocked`, 801.13b). A shield on a source needs the source in range. A shield on a recipient needs the recipient in range. A shield that names neither, like Fog, needs both. A redirection that would send damage out of the original source's controller's range does nothing for that part (801.13a), because the redirected part goes back through the damage door. The Captain's Maneuver example is the test.
- **Draws (CR 801.15, 801.16, 809.5c).** "The game is a draw" (`DrawTheGameForEffect`) and a mandatory loop's draw (`declareLoopDrawLocked`, read for the looping ability's controller) are a draw for the controller and every player in their range. They leave the game with the new cause `LeftInADraw` (`"draw"`, a new value of the existing `Player.LossCause` and `loss_cause`, so additive). The others play on. An emperor's draw is a draw for their team too (`teamLeavesWithLocked`, 809.5c). A draw that covers everyone still in the game ends the game in a draw, as at any other table. The log reads "Alice left the game in a draw (Divine Intervention)".
- **Restarts (CR 801.17).** An effect that restarts the game (CR 727, Karn Liberated) is exempt from the range, so every player in the game is in the new one. The restart now seats the teams again (`assignTeamsLocked` in `finishRestartLocked`), as Start does. Before, the new game of an Emperor or Two-Headed Giant table had no teams at all. `TestEmperorRestartInvolvesEveryPlayer` and `TestTwoHeadedGiantRestartKeepsTheTeams` pin it.

**Since em6 (#8523), four more** (each with its test in `emperor_reach_test.go` or `emperor_test.go`, or in `cards/effects/tests/ds/emperor_prevention_static_test.go` for the statics):
- **A card choice with no card in range (CR 801.5a).** `QueueChooseCardsForEffect` now offers an empty set, and the pick is of nothing, when none of the cards is within the chooser's range: "they must choose one within their range of influence" leaves nothing to choose. Before, the offer fell back to every card. CR 801.5c is about who decides, not what is offered; for an opponent's decision the asking card names that player first (`ClosestDeciderToTheLeftForEffect`, since em5).
- **A loop between several players' objects (CR 801.16).** `declareLoopDrawLocked` draws for each player who controls an object in the loop and everyone within the range of any of them (`rangedDrawForLocked`). The players in the loop are the notice's controller and the controller of the source of every other ability whose run since the last player decision has reached the threshold (`loopControllersLocked`), the loop's other halves.
- **Prevention statics on a permanent (CR 801.13b, the first example).** A static built from `effects.PreventionStatic` (`PreventDamageDealtTo`, `PreventDamageASourceWouldDeal` and `PreventAllDamageDealtTo`, 69 catalog uses) always names its recipient (`To`), and names a source when it has `From`. Its `AppliesTo` now asks `PreventionReachesForEffect`, the same reading the scoped shields use: the recipient must be within its controller's range, and the source too when it names one. Prevention statics written by hand (`Prevention: true` outside the builder) still apply across the table (§11).
- **Teammates can't manipulate each other's cards (CR 809.7).** `TestEmperorTeammatesCantManipulateEachOthersCards` pins it: a general can't tap their emperor's land for mana or cast a card from the emperor's hand, and only the attacked player blocks.

**Since em9 (#8523), four more** (each with its test in `emperor_reach_test.go`, or in `cards/effects/tests/ds/emperor_continuous_test.go`, `emperor_prevention_rows_test.go` and `emperor_information_test.go`):
- **Continuous effects over matching permanents (CR 801.10, #9146).** The range is applied once, where each kind of continuous effect picks what it affects. A locked set (CR 611.2c), such as Toxic Deluge's "all creatures get -X/-X until end of turn", is filtered as its record is registered (`registerScopedEffectLocked`, `affectedWithinInfluenceLocked`). A static ability, such as Elesh Norn, Grand Cenobite's "Creatures your opponents control get -2/-2", and a live-rule record pick their objects as each layer pass runs, so `staticContinuousEffect.AppliesTo` holds them to their controller's range (`continuousEffectReachesLocked`). A change of the influence ring (CR 801.2c) invalidates the layer cache. `TestEmperorToxicDelugeShrinksOnlyWithinRange` and `TestEmperorStaticOverMatchingPermanentsOnlyWithinRange` pin it.
- **Prevention statics written by hand (CR 801.13b, #9147).** Every catalog row with `Prevention: true` now declares what it names in `PreventionNames`: the recipient ("prevent all damage that would be dealt to this creature", "if a source would deal damage to you"), the source ("dealt by enchanted creature", "by instant and sorcery spells"), both ("if a creature would deal damage to you"), neither, or either ("dealt to and dealt by enchanted creature", two preventions in one row). `game.WithPreventionReach` wraps each declared row's `AppliesTo` once, as a card's, a token's, an emblem's or a grant's rows are registered, so every reader of the rows sees the same answer. The builder's statics are `PreventionNamesGated`, since their `AppliesTo` already asks `PreventionReachesForEffect` (em6). `TestPreventionStaticsDeclareWhatTheyName` (`cards/effects/tests/p`) fails a row that declares nothing, and `TestEmperorHandWrittenPreventionStaticsOnlyWithinRange` pins Battletide Alchemist (recipient) and Plated Pegasus (source).
- **Information from out of range (CR 801.11, #9148).** This amendment records the choice between a shared counting helper and card-by-card rows: both, as one shared predicate that the rows move onto card by card. `Game.SeesForEffect(viewer, card)` says whether a spell or ability its viewer controls sees a permanent (placed with its controller, a battle with its protector too), and `effects.CountSeenOnBattlefield` is the count over the board built on it. A count of what the controller controls needs nothing more, since their own permanents are always in range (CR 801.2b). The first rows: Coat of Arms (the rule's own example; it counts by its controller's range even for a creature whose own range is smaller, the second example) and the four cards of `B42CountCreaturesWithSubtype` (Airborne Aid, Brightstone Ritual, Battlefield Medic, Timberwatch Elf). `TestEmperorCoatOfArmsCountsOnlyWithinRange` and `TestEmperorAirborneAidCountsOnlyWithinRange` pin it.
- **A trigger's before-state (CR 801.7a, #9148).** A leaves-the-battlefield event looks back in time (CR 603.10a), so `triggerEventInInfluenceLocked` places the permanent with the player who controlled it as it last existed on the battlefield (`Event.LeftUnderControlOf`), not with the owner whose graveyard it went to. The rule's Extractor Demon example is `TestEmperorLeavesTheBattlefieldLooksBack`. Any other card is placed where it is now, the after-state.

**Since em10 (#8523), two more:**
- **`CmdrB5CountBattlefield`'s rows (CR 801.11).** The helper takes the counting ability's controller and counts through `effects.CountSeenOnBattlefield`, so its twelve callers see only what is in range: Heedless One, Nameless One, Reckless One, Doubtless One, Soulless One, Caller of the Hunt, Elvish Guidance, Information Dealer, Ixidor's Will, Feeding Frenzy, Profane Prayers, and `CmdrB5CountYouControl` (whose own permanents are always in range). `CmdrB5CountAllGraveyards` skips the graveyard of a player outside the viewer's range: a graveyard card has no controller, so it is placed with the player whose graveyard holds it. `TestEmperorHeedlessOneCountsOnlyWithinRange` and `TestEmperorSoullessOneSeesOnlyGraveyardsWithinRange` pin it.
- **A control change (CR 801.7a).** A permanent changing controller moves out of one player's range and into another's. Its own "when you gain control of ~" or "when you lose control of ~" is about that move, and the trigger's controller is the player the appropriate state places it with (the after-state for the gainer, the before-state for the loser), so the event is within their range. The other player is where the permanent came from or went to, which the rule's Extractor Demon example leaves out, as it leaves out the graveyard. A control change that another permanent watches (Zedruu's shape, Elusen's donations) still names both players and the permanent, and all three must be in range (CR 801.7: the event happens entirely within it). `TestEmperorControlChangeLooksBeforeOrAfter` pins both.

**Since em11 (#9490), the census and the shared count families:**
- **A census of board counts (CR 801.11).** `TestEmperorBoardCountsAskWhatTheyCanSee` reads the effects tree for loops over the battlefield that count, and fails on one that neither reads a single controller (a comparison of `Controller` or `Owner`, a `ControlledBy` call) nor asks `Game.SeesForEffect`, unless it is on `tests/ds/testdata/range_information_counts.txt`. That list (143 loops at em11) may only shrink: a listed row that moves fails until its line comes off. It is a syntactic net, not a proof; a count in a called helper isn't seen.
- **The shared count families.** These now take the counting ability's controller and count through `effects.CountSeenOnBattlefield`: `AvB27SwampsOnTheBattlefield` (Swampbenders), `OldD037CreaturesOfTypeOnBattlefield` (Vile Deacon), `OldD053CountOnBattlefield` (Thunder of Hooves, Unified Strike), `FoodsOnTheBattlefield` (Forbidden Peach Orchard), `CountersOfKindAmongPermanents` (Grachtengordel), `FaceDownCreaturesOnBattlefield` (Ixidron), `AttackingCreatureCount` (Wingmate Roc, Veteran's Armaments) and `S82OldB365TappedLands` (Ignition Team). The cost path's `CountBattlefield`, under `PermanentsOnBattlefield` and `PermanentsYouControl`, asks `SeesForEffect` of the caster, so Blasphemous Act, Vanquish the Horde, Wall Off, Primeval Protector, Ancient Stone Idol and their kin cost less only for what the caster can see. `TestEmperorSharedCountHelpersCountOnlyWithinRange` checks each family at six seats and at a free-for-all table.

**Since em12 (#9609), the census at zero:**
- **Every listed row moved (CR 801.11).** The 143 loops em11 listed are gone, and `range_information_counts.txt` is empty: each loop asks `Game.SeesForEffect` of every card it counts, with the controller of the counting spell or ability as the viewer. A helper that already had that player (`controller`, `you`, `q.Controller`, a static's `source.Controller`, a stack item's `Controller`) uses it. A helper that had only an object id takes a `viewer` first, and its callers pass the ability's controller: `B18AurasAttachedTo` (11 callers), `Cmdr2B19AurasAttachedTo`, `S82AfrB08EquipmentAttachedTo`, `S82SncEquipmentAttachedTo`, `OldB572AurasAttachedTo`, `S82BroB20AttackingCreatures`, `AfrB18TotalPowerOfAttackingCreatures`, `OldB680MostCreatures`, `PlayerWithMostPermanentsOfType`, `OldB718ControlsMoreLandsThanEachOtherPlayer`, `S82OldB440CursesAttachedToPlayer` and the board-wide counts beside them. A comparison of boards ("an opponent controls more lands than you", "the player who controls the most creatures") counts a player out of range as holding none of what it compares, since the ability sees none of their permanents. The 52 card rows (`init`) moved the same way: Relentless Rats, Sliver Legion, Priest of Titania, Wirewood Channeler, Plague Rats, Cloudpost and the rest. Some listed loops read only one player's permanents, by a predicate the census can't see into (Ogre Chitterlord's Rats you control). Those ask too: `SeesForEffect` is always true for what the viewer controls.
- **Tests.** `TestEmperorMovedCountFamiliesCountOnlyWithinRange` covers the attachment, board-wide, attacking and opponents-only families. `TestEmperorComparisonsOfBoardsSeeOnlyWithinRange` covers the comparisons, with the most on a seat out of range. `TestEmperorMovedStaticsAndEffectsCountOnlyWithinRange` covers Pestilence Rats, Gaea's Avenger, Relentless Rats and Sliver Legion through the catalog, and Aurochs Herd's pump from a stack item. Each runs at six seats and at a free-for-all table, where nothing changes.

### 4. Turn order and the first turn (CR 809.4)

Every player takes their own turn, and turns go to the left in seat order. There are no shared turns. The opening roll picks a seat at random, and that seat's team's emperor takes the first turn (`emperorStartingSeatLocked`, called where Two-Headed Giant's primary seat is). With teams of equal size, each emperor is equally likely to go first. No player skips their first draw (CR 103.8c).

### 5. Winning and losing (CR 809.5)

- **A team loses with its emperor (809.5b).** `teamLeavesWithLocked`, ADR 0248's one door for a team's departure, takes an emperor's teammates out with the cause `LossTeam` (#9351), or with their own if they lose in the same batch. A general who loses or concedes leaves alone (CR 800.4a), and their team plays on.
- **A team wins with its emperor (809.5a).** The last team standing ends the game (ADR 0248 §4), and every player on it is a winner (`GameOutcome.WinnerSeats`). *(Amendment, 2026-12-27, [#9350](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9350).)* That includes a general who was already out: CR 104.2c says each player on the winning team wins, "even if one or more of those players had previously lost that game". This section used to leave them out, citing CR 104.3.
- **The game-end gates are not shared.** A general's Platinum Angel doesn't keep the emperor in the game.
- **Commander damage** is per player, as it is everywhere.
- **A draw for some players (809.5c, 801.15, 801.16)** is a departure with the cause `LeftInADraw` (§3, since em5). It is neither a loss nor a win, so no "can't lose" or "can't win" gate reads it, and those players are not winners by it. If their team goes on to win, they win with it (CR 104.2c, #9350).

### 6. Deploy creatures (CR 804.2)

The rules, not a card, give every creature the ability. It is a layer-6 grant, built the same way cipher's is (ADR 0093; `cipher.go`):
- `deployContinuousEffectsLocked` is one more source list in the layer pass. It applies `DeployCreaturesGrantKey` (`rules/deploy-creatures`) to every creature on the battlefield while an Emperor game is under way.
- `effects/deploy_creatures.go` files the bundle under `game.GrantKey`, the way a counter kind files its bundles: `{T}`, `SorcerySpeed`, target a player who `Teammate()` admits, and an indefinite `GainControlForEffect` on resolution.
- The key is an on-disk identity: a stack item and a snapshot name it, so it is never renamed.

Since it is an ordinary activated ability, it uses the stack, can be responded to, and is re-checked as it resolves (CR 608.2b). The teammate must be in range (CR 801.4), and the creature arrives with summoning sickness (CR 302.6). Nothing new is persisted: the grant is re-derived from the setting on every layer pass. The closure ratchet doesn't move.

### 7. Lobby and client: offered since #8605

The lobby takes `emperor` on `POST /games` and `PATCH /settings`. `GameMeta.emperor` and `max_seats` 6 come from the engine's settings, and `GET /config` reports `features.emperor`. The client has the create-form box and the settings-panel switch (`L.emperorSetting`), seat tiles that read "Emperor" or "General" (`L.emperorRole`, `L.generalRole`), and an Emperor or General tag on the board.

**Offered since #8605.** `game.EmperorOffered` was false until the board could draw six seats, and the lobby's settings route and the in-game `set_table_settings` action refused the option (`ErrEmperorNotOffered`, 400), the same approach ADR 0231 took with Archenemy. #8605 built the board and flipped the constant:
- **Six seats on the board.** `SeatPosition` gains `far` and `far_next`, the fourth and fifth opponents in turn order (`OPPONENT_POSITIONS`, `client/src/lib/cardTypes.ts`). The row and focus layouts keep one row of opponents, now five columns. The quadrant layout keeps your panel half the bottom row, as at four seats: at six seats the two opponents after you share the other half and the other three run along the top, so the order still runs clockwise round the screen. `seatIsFlipped` says which panels are drawn across the table. A spectator gets a three-by-two grid.
- **Range on the board.** `PlayerView.in_range` lists the other players within each player's range (CR 801.2c), and `PlayerView.attack_neighbours` the opponents they may attack (CR 809.3c). Each opponent's identity wears one mark against the viewer: `L.rangeAttackable`, `L.rangeIn` or `L.rangeOut` (`teams.ts influenceMark`). A teammate wears none. The team tag's tooltip names who is in that player's range.
- `tests-e2e/tests/emperor-8605.spec.ts` makes the table in the create form, starts it, and checks every avatar at 820 and 1440 px in the row and quadrant layouts.

### 8. Wire and snapshot

- `PlayerView.team`: 1 or 2, as at a Two-Headed Giant table.
- `PlayerView.emperor`: true for the emperors.
- `PlayerView.range_of_influence`: 2 or 1.
- `PlayerView.in_range` and `PlayerView.attack_neighbours` (#8605): the players within the range, and the opponents next to the player.
- `TableSettingsView.emperor`.
- `GameView.teams` and `TurnView.active_team` stay absent, since there are no shared totals or team turns.

All of these are public, and absent at every other table.

The snapshot adds `settings.emperor` and `influenceSeats`, alongside ADR 0248's `seats[].team`. Both are written only at an Emperor table, so they are additive within v9 (#522), and a free-for-all table's file is byte-identical. A binary from before them restores an Emperor game as a team game without ranges, deploy or the emperor's loss rule. That is weaker, never stronger, until the next deploy.

### 9. The bot

`Config.EmperorAware` (on by default; the arena's `heuristic-without:EmperorAware`) does three things:
- **It weights the emperors.** Each emperor's strength counts `EmperorWeight` (2) times in `ScoreEval`, and its threat counts the same in the opponent ranking. The bot's own emperor counts on its side and the other team's against it (CR 809.5a–b). The opposing emperor therefore ranks first as a focus whenever the rules let the bot reach it.
- **The emperor deploys.** When the bot is an emperor with no opponent beside it to attack (CR 809.3c), it deploys its strongest creature to a general who has one (CR 804.2). A bot with no such reason never deploys. Without the switch the bot never deploys at all.
- **Team play without shared life.** ADR 0248's team reads (`Config.TeamAware`) apply at an Emperor table with two exceptions. An attacker aimed at a teammate is not one aimed at the bot (no shared life). The teammate's creatures don't block for the bot, and the teammate's turn is not the bot's (no shared turns). `Config.TeamCoordination` (ADR 0248's pooled crack-back, the teammate's blockers at home, and 15 poison) is off there for the same reason.

Since em3 it also concedes as a team member (`concede.go`). An emperor never concedes while a teammate is still in the game, because its loss is its team's (CR 809.5b). A seat is judged hopeless only if an opponent seated next to it has creatures, since that is the only opponent that can attack it (CR 809.3c).

Arena runs pass `--emperor` (`botarena.Config.Emperor`). The first three specs are one team and the last three the other. `EmperorTeamOrder` swaps the sides and turns the emperor's chair within each team over six games. The team tally and teammate fire are reported as for Two-Headed Giant.

### 10. Capacity (ADR 0148)

ADR 0148's load is per seat, so a six-seat table needs no new code: it weighs `2 + 6 × seat weight`.
- A table of six humans weighs 8, against 6 for four humans.
- A table of six bots weighs 14, against 10 for four bots. The default cap of 180 holds 12 six-bot tables instead of 18 four-bot ones.
- A bot seat at an Emperor table is refused at the cap like any bot seat, and a create reserves its table's cost as before.

The one change is in the measurement. ADR 0148's ceiling was found with four-bot tables, so if Emperor tables become common, a load test of six-bot tables should check the bot weight before the cap is trusted at them. No default changes now.

### 11. Later slices

1. ~~**The six-seat board** (client), then flip `EmperorOffered`~~: done in [#8605](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8605) (§7).
2. **The rest of CR 801.** Until each lands, the per-table reading applies, which is weaker than the rules require, never stronger. Activating (801.6), Auras and Equipment (801.8, 801.9), "each opponent" (801.10) and "you win" (801.14) landed in #8605. Damage (801.2, 801.10), other effects at the fire-and-forget entry points (801.10), triggers (801.7) and choices of a player or a permanent as it enters (801.5a) landed in em3 (§3). Left:
   - information read from out of range (801.11), for the catalog rows not yet moved to `effects.CountSeenOnBattlefield` / `Game.SeesForEffect` (em9, em10, §3). A card that counts permanents of any controller with its own loop over `BattlefieldCardsForEffect` still counts the whole table; the move is card by card, onto the one shared predicate. `CmdrB5CountBattlefield`'s twelve callers moved in em10. The shared count families and the cost path's `CountBattlefield` moved in em11. em12 (#9609) moved the census's other 143 rows, and none are left: `range_information_counts.txt` is empty (§3). The census is a syntactic net, so a count it can't see (a loop in a called helper, or a count that compares a controller for another reason) may still read the whole table.
   A control change in a trigger event (801.7a) landed in em10 (§3), after em9's before-state for a permanent leaving the battlefield.
   Prevention statics written by hand (801.13b) and continuous effects over every matching permanent (801.10, Toxic Deluge) landed in em9 (§3).
   The fire-and-forget batches that mass effects use ("destroy all", "exile all", "return all to their owners' hands", "each player sacrifices all": `DestroyPermanentsForEffect`, `ExileCardsForEffect`, `ExileCardsLinkedForEffect`, `BounceCardsToHandForEffect`, `SacrificeAllForEffect`) skipped the range until em7, though their keyed twins already applied it. A general's Wrath of God took the whole table's creatures. They now filter through `effectReachesAllLocked` too.
   The keyed single-object doors, CR 801.5c, shields from spells and abilities (801.13) and draws (801.15, 801.16, 809.5c) landed in em5. Card choices with no card in range (801.5a) and loops between several players' objects (801.16) landed in em6 (§3).
3. ~~**CR 809.7's "teammates can't manipulate each other's cards"**~~: pinned by a test in em6 (§3). No verb lets one player act with another player's cards. The shared-turn and team-block reads that let a Two-Headed Giant teammate use a teammate's turn or block for them are gated on `sharedTeamLocked`, which is false at an Emperor table.
4. ~~**CR 809.6's larger teams**~~: built in the engine, the bot and the arena in em7, not yet offered (§12).

### 12. Larger teams and more teams (CR 809.1, 809.6; em7)

CR 809.1 allows "two or more teams of three players each", and CR 809.6 "any number of equally sized teams", with each player's range adjusted by 809.6a.

- **Layout.** `TableSettings.EmperorTeamSize` (3 to 5) and `EmperorTeams` (2 or 3), at most `EmperorMaxSeats` (10) seats in all. Both are additive, `omitempty`, and stored as 0 for the default two teams of three, so every existing snapshot is byte-identical. A team needs a middle seat with a general on each side (CR 809.2), so three is the smallest. `SeatCap()` is the product, `MaxTableSeats` is 10, and Start refuses a table with any seat of the layout empty (`ErrEmperorSeats`) or a layout outside these bounds (`ErrEmperorLayout`). Both are locked at Start.
- **Seating (CR 809.2).** Seats are dealt to teams in runs of the team size. The emperor sits in the middle of its run, or, for an even team, in the seat just left of the middle: seat `(size−1)/2` of the run. For teams of three that is the second seat, as in §2. The first turn goes to the rolled seat's team's emperor (CR 809.4).
- **Ranges (CR 809.6a).** Each player's range is computed from the seating the game began with: for a general, the least number of seats that reaches one general of another team; for an emperor, the least that reaches two. For teams of three this gives 809.3a's 1 and 2 at every table, three teams included. At two teams of four, the generals beside the other team have range 1, the general beside the emperor on the inside has range 2, and each emperor has range 3. The range doesn't change as players leave. Distances still shrink as they do (CR 801.2c, §3). Start also checks 809.6a's last sentence, that no emperor begins in another emperor's range. Every layout above passes it.
- **Attacking** stays next door (CR 809.3c), whatever the range. At two teams of four, a general seated between two teammates can't attack, and neither can an emperor.
- **Not offered (§7).** `game.EmperorLayoutOffered` is false. The lobby's settings route and `set_table_settings` refuse any layout but the default with `ErrEmperorLayoutNotOffered` (400), and the create form has no control for it. Two things stand in the way. The board draws at most five opponents. And §10's weighing covers six seats: a ten-bot table weighs 22 under ADR 0148, which the default cap of 180 holds 8 of. Bots and the arena play every layout now (`boteval arena --emperor --emperor-team-size N --emperor-teams M`).
- **Casual tables only (the owner's decision, 2026-12-27, on #8523; em10).** The larger layouts are for Casual tables; a standard Emperor table stays at two teams of three. The engine holds the rule, so the lobby, `set_table_settings` and the arena all meet it: `UpdateSettings` refuses a stored layout other than the default unless the table is Casual, and refuses turning Casual off under one, both with `ErrEmperorLayoutCasual` (400). The arena turns Casual on for a larger layout; the option changes only the lobby's deck check, which the arena doesn't run. `TestEmperorLargerTeamsNeedACasualTable` pins it. `EmperorLayoutOffered` stays false until the board draws seven or more opponents; the create form's layout control, shown only when Casual is ticked, comes with that flip. §10's weighing of a ten-seat table is the other step before the flip.

## Consequences

- An Emperor table is the first six-seat table. Every other table keeps MaxPlayers 4, and its snapshot is unchanged.
- ADR 0248's team seam now separates having teams from sharing them. A later team variant picks which of the two it needs.
- The variant was playable by bots, and measured in the arena, before humans could pick it. Since #8605 the create form offers it.
