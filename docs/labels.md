# Contract labels

<!-- Generated from client/src/lib/labels.ts by client/src/lib/labels.test.ts. Do not edit by hand:
     change the registry, then run `UPDATE_LABELS_DOC=1 npm test -- labels` in client/. -->

The accessible names the tutorial, the first-use hints and the e2e suite rely on
([ADR 0125](decisions/0125-a-walkthrough-that-keeps-up.md) §2,
[ADR 0076](decisions/0076-tutorial.md) §2.4, [ADR 0111](decisions/0111-action-dock.md) §10).
Each lives once, in `client/src/lib/labels.ts`, and its owner files render it as `L.<key>`
(or `L.<key>(…)`), never as a literal. `labels.test.ts` fails when an owner stops rendering
its entry, when a registered `aria` name is copied as a literal anywhere else under
`client/src`, when a tutorial step or a first-use hint anchors to a name that is not
registered, or when this file is stale.

- **Kind** `aria` is an `aria-label`, or a dialog's or group's name passed through a prop
  that becomes one; only these can be anchors. `text` is a name a button, link or menu item
  gets from its visible text.
- A name with a variable part is matched by its fixed stem when used as an anchor
  (`L.<key>.any`), with the CSS operators `^=`, `$=` or `*=`.
- A trigger's dialog is named by the trigger's reason, which comes from the game, so it has
  no entry here.
- To rename a label, change its value in the registry: tutorial steps and hints follow on
  their own. The older e2e specs select on literals on purpose, so the nightly E2E goes red
  until they are updated; run it on the branch (`gh workflow run "cmd_and_ctrl E2E" --ref <branch>`).

| Key | Name | Role | Kind | Owners | What it is |
|---|---|---|---|---|---|
| `yourBoard` | `your board` | region | aria | `lib/components/board/PlayerPanel.svelte` | the viewer's own board panel; scopes the tutorial's lands and creatures anchors |
| `seatBoard` | `<name> board` (ends with ` board`) | region | aria | `lib/components/board/PlayerPanel.svelte`<br>`lib/components/board/SeatSummary.svelte` | another seat's board panel; the tutorial's attack step points at the bot's while it plays (the stem also ends other names, so anchor by the full name) |
| `tombstoneRip` | `R. I. P.` | generic | text | `lib/components/board/Tombstone.svelte` | #4449: the epitaph on the tombstone that stays on an eliminated player's panel |
| `tombstoneDecked` | `Decked` | generic | text | `lib/components/board/Tombstone.svelte` | #4879: the epitaph on the stone of a player who lost by drawing from an empty library (CR 704.5b), in place of the R. I. P. |
| `tombstoneOf` | `<name> is out of the game` (ends with ` is out of the game`) | group | aria | `lib/components/board/Tombstone.svelte` | #4449: the tombstone on an eliminated player's panel; its text is the player's name, their commander and the epitaph |
| `finalBoard` | `Final board` | button | text | `lib/components/board/Tombstone.svelte`<br>`lib/components/board/FinalBoardModal.svelte` | #4912: the button on an eliminated player's tombstone that opens their final board, what they had when they left the game; also the final board dialog's title |
| `finalBoardOpen` | `show <name>'s final board` (ends with `'s final board`) | button | aria | `lib/components/board/Tombstone.svelte` | #4912: the tombstone's Final board button, named for the player whose board it opens |
| `finalBoardOf` | `final board of <name>` (starts with `final board of `) | dialog | aria | `lib/components/board/FinalBoardModal.svelte` | #4912: the read-only dialog of an eliminated player's final board: battlefield, hand, graveyard, exile and command zone as they left the game, never the library |
| `reflowNextUp` | `Next up` | generic | text | `lib/expansion.ts` | ADR 0077 (amended 2026-10-17, #4102): the chip on a reflow avatar card whose seat plays straight after the active player (drawn upper case) |
| `reflowAfterYou` | `After you` | generic | text | `lib/expansion.ts` | ADR 0077 (amended 2026-10-17, #4102): the chip on a reflow avatar card whose seat plays straight after the viewer (drawn upper case) |
| `reflowAfter` | `After <name>` (starts with `After `) | generic | text | `lib/expansion.ts` | ADR 0077 (amended 2026-10-17, #4102): the chip on a reflow avatar card naming the opponent who plays right before it (drawn upper case) |
| `yourHand` | `your hand` | generic | aria | `lib/components/board/Hand.svelte` | the viewer's hand; the tutorial's read-hand, play-land and cast-creature steps anchor here |
| `lands` | `lands` | list | aria | `lib/components/board/PlayerPanel.svelte` | a board's land row; every board has one, so anchor it within your board |
| `creatures` | `creatures` | list | aria | `lib/components/board/PlayerPanel.svelte` | a board's creature row; every board has one, so anchor it within your board |
| `attractionDeck` | `attractions` | button | text | `lib/components/board/PileBar.svelte` | a seat's face-down Attraction deck in the rail (ADR 0207, CR 717.2), drawn only while it holds a card; a count, not openable |
| `junkyard` | `junkyard` | button | text | `lib/components/board/PileBar.svelte` | a seat's face-up junkyard in the rail (ADR 0207, CR 717.6a), drawn only while it holds a card; opens the zone browser's junkyard tab |
| `tickets` | `tickets` | status | aria | `lib/components/board/PlayerIdentity.svelte` | a seat's ticket counters ({TK}, ADR 0208, CR 107.17) in its marker column, drawn only while it has one; a count, no stepper |
| `enduringStory` | `an enduring story` | status | aria | `lib/components/board/PlayerIdentity.svelte` | a seat's enduring story (CR 702.195b, #4475) in its marker column, drawn only once storied has given it; read-only, there is no toggle |
| `draftNotes` | `draft notes` | status | aria | `lib/components/board/PlayerIdentity.svelte` | what a seat noted during the draft its deck came from (CR 905.2b, #6102) in its marker column, the notes on hover; drawn only for a drafted deck that noted something |
| `stickerSheets` | `sticker sheets` | status | aria | `lib/components/board/PlayerIdentity.svelte` | a seat's three sticker sheets (ADR 0208, CR 123.2c): how many stickers are still free, the sheets and their stickers on hover |
| `stickersOnCard` | `stickers` | status | aria | `lib/components/board/StickerBadge.svelte` | the stickers on a card (ADR 0208, CR 123): a count on the card's left edge, the stickers on hover |
| `commandZone` | `<name> command zone, <N> card(s)` (contains ` command zone, `) | group | aria | `lib/components/board/ExileStrip.svelte`<br>`lib/components/board/CommandStrip.svelte` | a seat's command zone beside its hand (#2349): yours in the castable strip, others' in their command strip; the tutorial's commander step and the table.commander hint anchor to yours, within your board |
| `companion` | `<seat> companion, <card name>` (contains ` companion, `) | group | aria | `lib/components/board/CompanionSlot.svelte` | a seat's revealed companion while it waits outside the game (ADR 0172), beside its commanders |
| `takeCompanion` | `Pay <cost>: put <card name> into your hand (companion)` (ends with ` into your hand (companion)`) | button | aria | `lib/components/board/CompanionSlot.svelte` | the companion special action (CR 116.2g, ADR 0172): pay {3} to put your companion into your hand; greyed outside your main phase |
| `conspiracies` | `<seat> conspiracies, <N> card(s)` (contains ` conspiracies, `) | group | aria | `lib/components/board/ConspiracySlot.svelte` | a seat's conspiracy cards in the command zone (CR 315, ADR 0227), beside its commanders; a face-down hidden agenda shows its back to everyone but its owner |
| `revealAgenda` | `Reveal hidden agenda <card name>` (starts with `Reveal hidden agenda `) | button | aria | `lib/components/board/ConspiracySlot.svelte` | the hidden agenda special action (CR 702.106c, ADR 0227): turn your face-down conspiracy face up and reveal the chosen name, any time you have priority |
| `ignoreEffect` | `Ignore <card name> (sacrifice a permanent)` (ends with ` (sacrifice a permanent)`) | button | aria | `lib/components/board/IgnoreEffects.svelte` | the CR 116.2d special action (#1986): sacrifice a permanent of your choice to ignore a static ability's effect until end of turn (Damping Engine); on your own panel while the effect bears on you, and it opens the sacrifice picker |
| `ignoreEffectPay` | `Pay to ignore <card name>` (starts with `Pay to ignore `) | button | aria | `lib/components/board/IgnoreEffects.svelte` | the CR 116.2d special action paid in mana (#6247): pay the cost (Leonin Arbiter's {2}) to ignore a static ability's effect until end of turn; on your own panel while the effect bears on you, and it pays at once with auto-tap |
| `payToCancel` | `Pay <cost> (<card name>) before that step` (ends with ` before that step`) | button | aria | `lib/components/board/PayToCancel.svelte` | #6220: pay a cost now so a delayed trigger waiting on you never happens ("… unless they pay {1} before that draw step", Nafs Asp); on your own panel while it waits, live while you have priority and can pay |
| `expandBoard` | `Expand <name>'s board, or Expand your own board` (starts with `Expand `) | button | aria | `lib/components/board/Board.svelte` | a board's expand button (ADR 0120); null names the viewer's own |
| `stackPile` | `stack: <N> on the stack` (starts with `stack: `) | region | aria | `lib/components/board/StackLaneHost.svelte`<br>`lib/components/board/StackOverlay.svelte` | the stack pile (ADR 0119), and the floating stack overlay; the tutorial's stack step anchors here |
| `stackAbility` | `Activate <card name> on the stack: <cost>` (contains ` on the stack: `) | button | aria | `lib/components/board/StackAbilityButtons.svelte` | #1865: a spell's ability that works while it is on the stack (Lightning Storm's discard a land card), on every stack surface beside Counter; offered to each seat that may activate it |
| `emblemAbility` | `Activate emblem <emblem name>: <cost>` (starts with `Activate emblem `) | button | aria | `lib/components/board/PlayerIdentity.svelte` | #5868: an emblem's activated ability (Karn, Living Legacy's), the button beside its owner's emblem chip; only the owner's frame carries the row |
| `stackAbilityGone` | `<card name> left the stack` (ends with ` left the stack`) | status | text | `lib/components/board/Board.svelte` | #4043: the notice that closes the discard picker when the spell whose stack ability was being announced resolves or is countered first |
| `attention` | `attention` | region | aria | `lib/components/board/Board.svelte` | the attention strip, top left: bot chatter, reveals, the roll call |
| `turnPhase` | `turn and phase indicator` | generic | aria | `lib/components/board/PhaseDisplay.svelte` | the turn number, the active player and the step |
| `abilityChip` | `<N> <kind> ability, or <N> <kind> abilities (kind: triggered, static or activated)` (contains ` abilit`) | button | aria | `lib/components/board/AbilityKindChips.svelte` | an art tile's ability chip (#2219): one per kind the card has, its hover or focus lists the server's labels; the e2e suite reads Mulldrifter's |
| `crewedBadge` | `crewed by <names>, or crewed this turn` (starts with `crewed `) | generic | aria | `lib/components/board/Card.svelte` | a Vehicle's crewed badge (ADR 0186 §6): the creatures tapped this turn to crew it; the names come from the board, and an ID with no card there is left out |
| `pairedBadge` | `paired with <name>, or paired` (starts with `paired`) | generic | aria | `lib/components/board/Card.svelte` | a paired creature's badge (#5675, CR 702.95b): the creature a soulbond ability paired it with; the name comes from the board, and an ID with no card there is left out |
| `saddledBadge` | `saddled by <names> until end of turn, or saddled until end of turn` (starts with `saddled `) | generic | aria | `lib/components/board/Card.svelte` | a Mount's saddled badge (ADR 0186 §6): the creatures tapped this turn to saddle it; the names come from the board, and an ID with no card there is left out |
| `actions` | `actions` | region | aria | `lib/components/board/ActionDock.svelte` | the action dock; the tutorial's move-along step and its detours anchor here |
| `waitToRespond` | `wait, let me respond` | button | aria | `lib/components/board/ActionDock.svelte` | the stack hold countdown's one-click hold (#2853): keeps priority on the stack auto-pass was about to pass |
| `jumpChip` | `Your decision on <Bob's | your own> board` (starts with `Your decision on `) | status | aria | `lib/components/board/HandoffChip.svelte` | the small chip over the dock while the viewer plays another seat's turn and the next decision is owed on the board not shown (#4434); the board never switches by itself |
| `jumpToBoard` | `Jump` | button | text | `lib/components/board/HandoffChip.svelte` | the jump chip's button: switches to the board that owes the decision (#4434) |
| `priorityControls` | `priority controls` | group | aria | `lib/components/board/ActionDock.svelte` | the dock's toggles: Skip to my turn, undo, the ⋯ menu |
| `rollPlanarDie` | `Roll planar die` | button | text | `lib/components/board/ActionDock.svelte` | the dock's planar die button at a Planechase table (ADR 0216 §10): the CR 901.9 special action, its cost beside it; disabled, not hidden, outside the active player's main phase |
| `planarZone` | `planes` | group | aria | `lib/components/board/PlanarZone.svelte` | the face-up plane at a Planechase table (ADR 0216 §10), drawn landscape at the table's left edge; the planar-zone hint points at it |
| `planarDeck` | `planar deck, <n> cards` (starts with `planar deck`) | status | aria | `lib/components/board/PlanarZone.svelte` | the communal planar deck's count beside the face-up plane (ADR 0216 §10) |
| `planechaseSetting` | `Planechase` | checkbox | text | `lib/components/TableSettingsPanel.svelte`<br>`routes/Lobby.svelte` | the Planechase table option (ADR 0216 §1): the new-table form's box and the table settings switch, locked once the game starts; offered where the server offers it |
| `tableFormat` | `Format` | radiogroup | aria | `routes/Lobby.svelte` | the new-table form's format picker (ADR 0222 §1): one radio per format, Commander first and chosen by default; the format is fixed once a seat has a deck |
| `formatCommander` | `Commander` | radio | text | `lib/formats.ts` | the Commander format's name (ADR 0222 §1): the format picker's first radio, and a deck's or a table's format wherever it is named |
| `formatStandard` | `Standard` | radio | text | `lib/formats.ts` | the Standard format's name (ADR 0222 §1): the format picker's radio, a Standard table's chip and rules line, and a Standard deck's tag in the pickers |
| `formatLimited` | `Limited` | text | text | `lib/formats.ts` | the limited format's name (ADR 0222 §6, #5440): the format of a table a draft opens for one of its matches; never in the format picker |
| `matchBestOfOne` | `Best of one` | radio | text | `lib/matchLength.ts` | the match length picker's first radio (ADR 0222 §3): one game, the default at a table whose format plays matches |
| `matchBestOfThree` | `Best of three` | radio | text | `lib/matchLength.ts` | the match length picker's second radio (ADR 0222 §3), and a best-of-three table's chip in the table list |
| `matchScore` | `match score` | group | aria | `lib/components/board/MatchScore.svelte` | the command bar's score of a best-of-three (ADR 0222 §3): the game number and each seat's games won; absent at a Commander table and a best-of-one |
| `sideboarding` | `sideboarding between games` | dialog | aria | `lib/components/board/SideboardingSheet.svelte` | the screen between two games of a match (ADR 0222 §3): your deck and sideboard, the play-or-draw choice, the timer and Ready |
| `sideboardingBanner` | `between games of the match` | group | aria | `routes/Game.svelte` | the strip's banner between two games of a match (ADR 0222 §3): the last result, the score, the timer and who is ready; a spectator sees this and no sideboarding screen |
| `sideboardReady` | `Ready for the next game` | button | text | `lib/components/board/SideboardingSheet.svelte` | the sideboarding screen's primary: readies you up; the next game starts when both players are ready or the timer runs out |
| `concedeMatch` | `Concede match` | button | text | `lib/components/board/SideboardingSheet.svelte`<br>`lib/components/board/GameMenu.svelte` | concedes the whole match (ADR 0222 §3), from the sideboarding screen and from the game menu's concede confirmation; conceding the game alone is the menu's other button |
| `skipToMyTurn` | `Skip to my turn` | button | aria | `lib/components/board/ActionDock.svelte` | the dock's Skip to my turn toggle (ADR 0143 §4.2, formerly autopass; state in aria-pressed): passes for you until your next main phase; the tutorial's let-the-bot-play step anchors here, within actions |
| `recordLoop` | `Record loop` | menuitem | text | `lib/components/board/GameMenu.svelte` | the ⋯ menu entry (ADR 0193 first amendment, CR 732.2a), never hidden (2026-10-30 amendment, #4736): any seat in an active game may start one, partway through a resolution too, and it begins at their next priority with nothing open; every action from then on, any seat's, is one iteration of a loop. Disabled with a one-line reason for a spectator, a game not active, or a loop already standing; once recording, Stop and Cancel are the dock's status line |
| `stopLoop` | `Stop recording the loop` | button | aria | `lib/components/board/LoopControl.svelte` | ends the demonstration (ADR 0193): at your priority, the next one if you do not hold it now (#4736), the server checks the board came back, keeps the loop to propose, or discards it and says why in the log |
| `cancelLoop` | `Cancel the loop` | button | aria | `lib/components/board/LoopControl.svelte`<br>`lib/components/board/LoopProposeSheet.svelte` | discards the recording and any proposal still being answered (ADR 0193) |
| `proposeLoop` | `Propose the loop` | dialog | aria | `lib/components/board/LoopProposeSheet.svelte` | the recorder's sheet once the loop closed (ADR 0193 §9): the iteration, its net change and how many more times to repeat it |
| `loopProposal` | `Loop shortcut proposal` | dialog | aria | `lib/components/board/LoopProposalSheet.svelte` | another player's proposal to repeat a loop (CR 732.2b): accept it, or shorten it to one of your own steps |
| `pass` | `Pass` | button | aria | `lib/components/board/ActionDock.svelte` | the dock's primary while the stack holds something (#3267): pass priority so the top item can resolve (its visible text and its aria-label); the tutorial's stack step anchors here, within actions |
| `next` | `Next` | button | aria | `lib/components/board/ActionDock.svelte` | the dock's primary on an empty stack (#3267): pass priority so the game moves to the next step (its visible text and its aria-label); the tutorial's stack step anchors here too, within actions |
| `nextEndsTurn` | `Pass · turn ends` | button | aria | `lib/components/board/ActionDock.svelte` | the dock's primary at your last priority of your own turn (#3826, turn.pass_hint ends_turn): a pass hands the turn over; ringed, and named so End turn stays the one button of that name (its visible text and its aria-label) |
| `nextYourTurn` | `Pass · your turn next` | button | aria | `lib/components/board/ActionDock.svelte` | the dock's primary at your last priority before your turn begins (#3826, turn.pass_hint your_turn_next): your next decision is in your own turn; ringed (its visible text and its aria-label) |
| `attackWith` | `Attack with <N>` (starts with `Attack with `) | button | aria | `lib/components/board/ActionDock.svelte` | the dock's primary in declare attackers while creatures are staged (#3266): sends them as one declaration, then passes (its visible text and its aria-label) |
| `noAttacks` | `No attacks` | button | aria | `lib/components/board/ActionDock.svelte` | the dock's primary in declare attackers while creatures could attack and none has (#3267): pass priority with no attackers, which skips the rest of combat (CR 508.8) |
| `attackAll` | `Attack <name> with all <N> creature(s)` (contains ` with all `) | button | aria | `lib/attackAll.ts` | the dock's attack-with-all button in a duel (its aria-label equals its visible text); the tutorial's attack step anchors here, within actions |
| `endTurn` | `End turn` | button | text | `lib/components/board/ActionDock.svelte` | the dock's secondary, shown to the active player only (ADR 0143 §4.2, formerly Pass turn): passes for you through every step of the rest of your turn |
| `sandboxPassTurn` | `Skip to next turn (sandbox)` | menuitem | text | `lib/components/board/GameMenu.svelte` | the ⋯ menu's sandbox jump to the next turn (pass_turn): skips the end step, its triggers and the cleanup discard, and the log says so |
| `declareAttackers` | `declare attackers` | dialog, group | aria | `lib/combatDock.ts` | the attack request's dialog and its row group |
| `attackPlain` | `Attack` | button | text | `lib/combatDock.ts` | ADR 0130 §7: the dock's choice for a creature that may be exerted, attacking without exerting it |
| `attackAndExert` | `Attack and exert` | button | text | `lib/combatDock.ts` | ADR 0130 §7: the dock's choice for a creature that may be exerted, attacking and exerting it |
| `declareAttackerAndExert` | `Declare attacker and exert` | menuitem | text | `lib/contextMenu.logic.ts` | ADR 0130 §7: the card menu's row beside Declare attacker, for a creature that may be exerted |
| `exertAttacker` | `Exert <name>` (starts with `Exert `) | switch | aria | `lib/components/board/AttackDeclarationModal.svelte` | ADR 0130 §7: the Choose attackers picker's per-row Exert toggle |
| `bandAttacker` | `Band <name>` (starts with `Band `) | switch | aria | `lib/components/board/AttackDeclarationModal.svelte` | ADR 0224: the Choose attackers picker's per-row Band toggle, shown when a creature there has banding |
| `attackAndEnlist` | `Enlist <name>` (starts with `Enlist `) | button | text | `lib/combatDock.ts` | #5658: the dock's choice for an attacker with enlist, attacking and tapping that creature to add its power |
| `declareAttackerAndEnlist` | `Declare attacker and enlist <name>` (starts with `Declare attacker and enlist `) | menuitem | text | `lib/contextMenu.logic.ts` | #5658: the card menu's row beside Declare attacker, one for each creature an attacker with enlist may enlist |
| `enlistFor` | `creature enlisted by <name>` (starts with `creature enlisted by `) | combobox | aria | `lib/components/board/AttackDeclarationModal.svelte` | #5658: the Choose attackers picker's per-row choice of the creature an attacker with enlist enlists |
| `attackPayWithLife` | `pay the attack tax with life` | group | aria | `lib/components/board/AttackLifeStepper.svelte` | #4198: the stepper that pays a Phyrexian attack tax (Norn's Annex's {W/P}) with 2 life per symbol; drawn in the Choose attackers picker and in the Pay the attack tax sheet |
| `declareBlockers` | `declare blockers` | dialog, group | aria | `lib/combatDock.ts` | the block request's dialog and its row group |
| `removeBlock` | `Remove block` | button | text | `lib/combatDock.ts` | #3898: the dock's button that takes the selected blocker's block back while blockers are declared on the board |
| `chooseBlockers` | `choose blockers` | dialog | aria | `lib/components/board/BlockListSheet.svelte` | #3898: the block declaration as a list, opened from the block request's Show as list; the keyboard path |
| `opensFlashNeededNow` | `needed to cast it now` | generic | text | `lib/components/board/AlternativeCostModal.svelte` | #5363: under an optional cost in the cost picker that the chosen cost can be cast with right now only if it is paid (CR 601.3c); the picker ticks it |
| `mulligan` | `keep or mulligan your hand` | dialog | aria | `routes/Game.svelte` | the opening hand sheet; the tutorial's play-land and cast-creature steps detour here while it waits |
| `keepHand` | `Keep hand` | button | text | `routes/Game.svelte` | the opening hand sheet's primary |
| `openingHandDecisions` | `opening hand decisions` | generic | aria | `routes/Game.svelte` | the strip's roll call while hands are kept or mulliganed |
| `discard` | `Discard <N> card(s)` (starts with `Discard `) | dialog | aria | `lib/components/board/DiscardPromptModal.svelte` | the discard request (cleanup or an effect) |
| `crewCountsAs` | `counts as <N>` (starts with `counts as `) | generic | text | `lib/components/board/CrewCostModal.svelte` | ADR 0186 Decision 6 (#3550): the crew or saddle picker's note on a creature that counts for something other than its power on this cost |
| `facePickerOmen` | `omen · CR 720.3` | generic | text | `lib/components/board/FacePickerModal.svelte` | #5191: the face picker's source tag on an omen card (CR 720.3: cast it normally or as an Omen), which Scryfall lays out as an adventure; known by the Omen spell type on its second half's type line |
| `facePickerPrototype` | `prototype · CR 718.3` | generic | text | `lib/components/board/FacePickerModal.svelte` | #5656: the face picker's source tag on a prototype card (CR 718.3: cast it normally or prototyped) |
| `facePrototyped` | `Prototyped` | generic | text | `lib/components/board/FacePickerModal.svelte` | #5656: the face picker's caption on a prototype card's inset, the choice that casts it with the smaller cost and size (CR 718.3b) |
| `faceNotPrototyped` | `Not prototyped` | generic | text | `lib/components/board/FacePickerModal.svelte` | #5656: the face picker's caption on a prototype card cast normally |
| `selectTarget` | `Select target for <card>` (starts with `Select target for `) | dialog | aria | `lib/targetingDock.ts` | the targeting request |
| `targetPlayersLead` | `Players →` | generic | text | `lib/targetingDock.ts` | #4435: the lead of the targeting request's row of legal players, so a player a dialog or a hand covers on the board is still one press away |
| `targetPlayer` | `Target <player>` (starts with `Target `) | button | aria | `lib/targetingDock.ts` | #4435: the targeting request's button for one legal player (a seat-colour dot and the name); it picks that player exactly as a click on their avatar does |
| `chooseOnBoard` | `Choose on the board for <card>` (starts with `Choose on the board for `) | dialog | aria | `lib/targetingDock.ts` | a card-set pick answered by clicking permanents on the board (#2394) |
| `showAsList` | `Show as list` | button | text | `lib/targetingDock.ts`<br>`lib/combatDock.ts` | a board-answered card-set pick's fallback: open the same choice as the list; #3898: the block request's way to the blockers list |
| `castPayingOnPaper` | `Cast <card> and pay the rest on paper?` (ends with ` and pay the rest on paper?`) | dialog | aria | `lib/targetingDock.ts` | Cast anyway's confirm (ADR 0118 §2, renamed by #3855), with its Cast and Cancel |
| `paperPayment` | `What did you pay for <card>?` (starts with `What did you pay for `) | dialog | aria | `lib/components/board/PaperPaymentModal.svelte` | the paper payment picker (#3855): what a waived payment something reads paid outside the pool |
| `paperSlotOnX` | `on X` | generic | text | `lib/components/board/PaperPaymentModal.svelte` | the paper payment picker's tag on a slot of the cost's {X} part, the mana a spend-only-on-X clause restricts (#3941) |
| `xPickerTurnFaceUp` | `Turn face up` | button | text | `lib/components/board/Board.svelte` | the X picker's confirm verb for a turn-face-up cost with an {X} (Aurelia's Vindicator's disguise {X}{3}{W}, #5249); the button reads Turn face up with X = <n> |
| `xPickerManaCeiling` | `You can pay for X up to <n> right now.` (starts with `You can pay for X up to `) | paragraph | text | `lib/components/board/XCostModal.svelte` | the X picker's ceiling for a special action's {X} (#5249, CR 107.3d): the largest X the server says the viewer can pay from the pool and auto-tap |
| `castFree` | `Cast without paying its mana cost` | button | text | `lib/components/board/PaperPaymentModal.svelte` | the paper payment picker's other answer: an effect on paper let you cast it free (#3855) |
| `cast` | `Cast` | button | text | `lib/targetingDock.ts` | Cast anyway's confirm: cast it, the pool paying what it can and the rest paid on paper |
| `cancel` | `Cancel` | button | text | `lib/targetingDock.ts`<br>`lib/dock.ts` | Cast anyway's confirm, and every flow's Cancel (the dock's cancelAction), the first-turn confirm's included |
| `castAnyway` | `Cast anyway (pay on paper)` | menuitem | text | `lib/castAnyway.ts` | the card menu's row that casts what the pool can't pay, the rest paid on paper (ADR 0118 §2, renamed by #3855) |
| `energyToPay` | `energy to pay` | group | aria | `lib/components/board/ChoicePromptModal.svelte` | the pay_amount prompt's stepper (ADR 0129 §3): how much energy to pay, from its floor to the seat's energy |
| `payEnergy` | `Pay <N> {E}` (ends with ` {E}`) | button | text | `lib/choiceDock.ts` | the pay_amount prompt's primary: pays the stepper's amount |
| `payNothing` | `Pay nothing` | button | text | `lib/choiceDock.ts` | the pay_amount prompt's decline when the card says any amount; it reads Don't pay when the card says one or more |
| `lifeToPay` | `life to pay` | group | aria | `lib/components/board/ChoicePromptModal.svelte` | the pay_amount prompt's stepper when it asks for life (#1941): how much life to pay, from nothing to the seat's life total |
| `payLife` | `Pay <N> life` (ends with ` life`) | button | text | `lib/choiceDock.ts` | the pay_amount prompt's primary when it asks for life (#1941): pays the stepper's amount |
| `sacrifice` | `Sacrifice` | button | text | `lib/components/board/ChoicePromptModal.svelte` | a sacrifice choice's confirm in the dock (sacrifice_choice, entry_sacrifice, an edict's choose_cards): enabled once the permanents are picked, in the sheet or on the board (#2880) |
| `numberToChoose` | `number to choose` | group | aria | `lib/components/board/ChoicePromptModal.svelte` | the pay_amount prompt's field when it asks for a number that is not paid (#1941): Volcano Hellion's amount of damage |
| `chooseNumber` | `Choose <N>` (starts with `Choose `) | button | text | `lib/choiceDock.ts` | the pay_amount prompt's primary when it asks for a number that is not paid (#1941): answers the field's number |
| `chooseColors` | `Choose colors` | button | text | `lib/choiceDock.ts` | a choose_color prompt's primary when it asks for the color or colors of your choice (#6146): sends the colors toggled in the picker, and stays disabled until at least one is |
| `playerManaAbility` | `<source>: pay <N> life, add <mana>` (contains ` life, add `) | button | aria | `lib/components/board/PlayerManaAbilities.svelte` | a mana ability the viewer has as a player, bound to no card (#4885, Channel): beside the mana pool on your own panel until end of turn; each press pays the life and adds the mana, greyed when the life can't be paid (CR 119.4) |
| `payLifeForMana` | `Pay life for {B}…` | menuitem | text | `lib/payLifeForMana.ts` | the card menu's row that opens the life stepper for the {B} in a cost, under K'rrik (ADR 0131 §4) |
| `manaChosenPlayer` | `Choose a player` | dialog | aria | `lib/components/board/ManaChosenPlayerModal.svelte` | the sheet a "Choose a player. That player adds one mana of any color they choose." row opens before it is activated (#6101, Spectral Searchlight): one button per player still in the game, you first; another player then chooses the colour |
| `rollForFirstTurn` | `roll for the first turn` | dialog | aria | `lib/components/board/OpeningRollDock.svelte` | the opening roll's request; the tutorial's roll step anchors here while the viewer owes a die |
| `roll` | `Roll` | button | text | `lib/components/board/OpeningRollDock.svelte` | the opening roll's primary |
| `rollForEveryone` | `Roll for everyone left` | button | text | `lib/components/board/OpeningRollDock.svelte` | the host's secondary on the opening roll |
| `chooseFirstTurn` | `choose who takes the first turn` | dialog | aria | `lib/components/board/OpeningRollDock.svelte` | the roll winner's sheet; the tutorial's roll step detours here |
| `goesFirst` | `<name> goes first` (ends with ` goes first`) | button | text | `lib/openingRoll.ts` | the chooser's button for another seat |
| `iGoFirst` | `I go first` | button | text | `lib/openingRoll.ts` | the chooser's button for their own seat |
| `giveFirstTurn` | `Let <name> take the first turn?` (ends with ` take the first turn?`) | dialog | aria | `lib/openingRoll.ts` | the confirm when the chooser gives the first turn away, with Confirm and Cancel; in the tutorial's roll detour |
| `confirm` | `Confirm` | button | text | `lib/components/board/OpeningRollDock.svelte` | the first-turn confirm's primary |
| `openingRoll` | `opening roll` | group | aria | `lib/components/board/OpeningRollBanner.svelte` | the strip's banner during the roll; stands in for opening hand decisions until the winner chooses; the tutorial's roll step anchors here while the table waits on the bot |
| `moreActions` | `more actions` | button | aria | `lib/components/board/GameMenu.svelte` | the ⋯ button that opens the game menu |
| `gameActions` | `game actions` | menu | aria | `lib/components/board/GameMenu.svelte` | the ⋯ menu itself |
| `dice` | `Dice` | none | text | `lib/components/board/GameMenu.svelte` | the ⋯ menu's heading over the table rolls; plain text, not a group, with no name of its own |
| `sortHand` | `Sort hand` | none | text | `lib/components/board/GameMenu.svelte` | the ⋯ menu's heading over the one-time hand sorts (#3028), and the sortHand shortcut's row in the keymap |
| `rollD6` | `Roll a d6` | menuitem | text | `lib/gameMenu.ts` | a table roll (ADR 0121 §5); disabled for 2 s after the viewer's own roll |
| `rollD20` | `Roll a d20` | menuitem | text | `lib/gameMenu.ts` | a table roll (ADR 0121 §5) |
| `flipCoin` | `Flip a coin` | menuitem | text | `lib/gameMenu.ts` | a table roll (ADR 0121 §5) |
| `powerUpUsed` | `already activated (power-up)` | generic | text | `lib/contextMenu.logic.ts` | the reason on a power-up ability row the server marked power_up_used (#4527, CR 702.193a: activate each power-up ability only once), in the card menu and the mana-ability popover |
| `onceUsed` | `already activated` | generic | text | `lib/contextMenu.logic.ts` | the reason on an ability row the server marked once_used (#5221, CR 602.5b: activate only once, without the exhaust keyword), in the card menu |
| `rulings` | `Rulings` | menuitem | text | `lib/components/board/CardContextMenu.svelte`<br>`lib/components/board/ManaAbilityMenu.svelte` | a card menu's link to the card's official rulings in a new tab (#3831); not offered for a hidden or face-down card or a token |
| `adminViews` | `admin views` | navigation | aria | `routes/Admin.svelte` | the admin views' tabs: Live now, Games, Accounts |
| `adminLiveNowTab` | `Live now` | link | text | `routes/Admin.svelte` | the admin views' first tab |
| `adminGamesTab` | `Games` | link | text | `routes/Admin.svelte` | the admin views' tab for every table |
| `adminAccountsTab` | `Accounts` | link | text | `routes/Admin.svelte` | the admin views' tab for every account |
| `adminReportsTab` | `Reports` | link | text | `routes/Admin.svelte` | the admin views' tab for what players have reported at their tables (#2984) |
| `adminStatsTab` | `Stats` | link | text | `routes/Admin.svelte` | the admin views' tab for game statistics (ADR 0165 §8, #3425) |
| `advancedStatsSwitch` | `Advanced stats` | checkbox | text | `lib/components/StatsSettings.svelte`<br>`routes/Stats.svelte` | Settings → Stats and the head of #/stats: the person's own advanced-stats switch (PUT /me/stats/prefs); off unless they, an admin or the server default turned it on |
| `advancedStatsOptIn` | `Turn on advanced stats` | button | text | `lib/components/AdvancedStatsOptIn.svelte` | the opt-in card on #/stats while advanced stats are off for the person |
| `advancedStatsDefault` | `Advanced stats for everyone who hasn't chosen` | checkbox | text | `lib/components/admin/AdvancedStatsDefault.svelte` | admin Accounts: the server's advanced-stats default (PUT /admin/stats/advanced-default); anyone who chose for themselves keeps their answer |
| `accountAdvancedStats` | `advanced stats for <name>` (starts with `advanced stats for `) | checkbox | aria | `lib/components/admin/AccountAdvancedStats.svelte` | admin Accounts and one account: an admin's advanced-stats switch for that person (PUT /admin/users/{id}/advanced-stats) |
| `statsMakeupFilter` | `Table makeup` | group | text | `lib/components/stats/StatsFilters.svelte` | #/stats and a shared view: the radio group that filters by who else sat at the table |
| `statsRangeFilter` | `Date range` | group | text | `lib/components/stats/StatsFilters.svelte` | #/stats and a shared view: the radio group that filters by when the game ended |
| `statsMakeupAll` | `All tables` | radio | text | `lib/advancedStats.ts` | the table makeup filter: every counted game (the default) |
| `statsMakeupPeople` | `People only` | radio | text | `lib/advancedStats.ts` | the table makeup filter: games where every other seat was a person |
| `statsMakeupWithBots` | `With bots` | radio | text | `lib/advancedStats.ts` | the table makeup filter: games with at least one bot and one person among the other seats |
| `statsMakeupBots` | `Bots only` | radio | text | `lib/advancedStats.ts` | the table makeup filter: games where every other seat was a bot |
| `statsRangeAll` | `All time` | radio | text | `lib/advancedStats.ts` | the date range filter: every game (the default) |
| `statsRange90` | `90 days` | radio | text | `lib/advancedStats.ts` | the date range filter: games that ended in the last 90 days |
| `statsRange30` | `30 days` | radio | text | `lib/advancedStats.ts` | the date range filter: games that ended in the last 30 days |
| `showAsTable` | `Show as table` | disclosure | text | `lib/components/stats/ChartFigure.svelte` | under every stats chart: the same numbers as a table with headers (ADR 0217 §8) |
| `shareStats` | `Share my stats` | button | text | `routes/Stats.svelte` | #/stats: opens the share dialog (ADR 0217 §6) |
| `shareStatsDialog` | `share your stats` | dialog | aria | `lib/components/stats/ShareStatsDialog.svelte` | the share dialog: make, copy and revoke the link to a read-only copy of your stats |
| `makeShareLink` | `Make a link` | button | text | `lib/components/stats/ShareStatsDialog.svelte` | the share dialog, with no link yet: mints one (POST /me/stats/share-link) |
| `makeNewShareLink` | `Make a new link` | button | text | `lib/components/stats/ShareStatsDialog.svelte` | the share dialog, with a link: mints a new one, and the old one stops working |
| `copyShareLink` | `Copy link` | button | text | `lib/components/stats/ShareStatsDialog.svelte` | the share dialog: copies the link just made; it is shown only once |
| `revokeShareLink` | `Revoke link` | button | text | `lib/components/stats/ShareStatsDialog.svelte` | the share dialog: the link answers not found from now on (DELETE /me/stats/share-link) |
| `deckStats` | `Deck stats` | link | text | `lib/components/decks/DeckCard.svelte`<br>`lib/components/draft/DraftStatsOverlay.svelte` | a deck's card on #/decks: opens that deck's advanced stats page, #/stats/deck/<deck_id> (ADR 0217 §8); also the heading and name of the draft room's full stats overlay (#5848) |
| `statsVersionPicker` | `Deck version` | combobox | text | `routes/StatsDeck.svelte` | a deck's stats page: picks which list's games to show, since the last edit, all time or one earlier version (ADR 0217 §5) |
| `statsAllDeckGames` | `Show all time` | button | text | `routes/StatsDeck.svelte` | a deck's stats page after an edit with no games yet: switches to every game with the deck |
| `liveNow` | `live now` | region | aria | `lib/components/admin/LiveNow.svelte` | who is on now and the tables in play |
| `gamesTable` | `games` | table | aria | `lib/components/admin/GamesList.svelte` | the admin view's list of tables |
| `accountsTable` | `accounts` | table | aria | `lib/components/admin/AccountsList.svelte` | the admin view's list of accounts |
| `createGame` | `create game` | form | aria | `routes/Lobby.svelte` | the Tables page's new-table form, opened by + New table (ADR 0158 §1 item 1) |
| `newTable` | `new table` | button | aria | `routes/Lobby.svelte` | the Tables page head's + New table, which opens the new-table form; the lobby.create hint points at it |
| `suggestTableName` | `suggest a name` | button | aria | `lib/components/NewTableRow.svelte` | the dice next to the Lobby's game-name box: fills it with a generated table name (#2630) |
| `deckLink` | `deck link` | textbox | aria | `routes/Decks.svelte` | the Decks page's deck-link field; the decks.check hint points at it |
| `choosePrintings` | `Choose printings` | button | text | `lib/components/decks/DeckCard.svelte` | saved-deck printing picker |
| `printingPicker` | `card printings` | region | aria | `lib/components/decks/PrintingPicker.svelte` | saved-deck printing picker |
| `printingCard` | `Card to customize` | combobox | aria | `lib/components/decks/PrintingPicker.svelte` | saved-deck printing picker |
| `filterPrintings` | `Filter printings` | searchbox | aria | `lib/components/decks/PrintingPicker.svelte` | saved-deck printing picker |
| `savePrintings` | `Save printings` | button | text | `lib/components/decks/PrintingPicker.svelte` | saved-deck printing picker |
| `cancelPrintings` | `Cancel printing changes` | button | text | `lib/components/decks/PrintingPicker.svelte` | saved-deck printing picker |
| `updateDeck` | `Update deck` | button | text | `lib/components/decks/DeckCard.svelte` | a saved deck's action that opens the update sheet (#2036) |
| `deckUpdateSheet` | `update deck` | region | aria | `lib/components/decks/UpdateDeckSheet.svelte` | the sheet that updates a saved deck from its link, a new link or a pasted list (#2036) |
| `deckUpdateChoices` | `how to update` | group | aria | `lib/components/decks/UpdateDeckSheet.svelte` | the update sheet's three ways in: re-pull, new link, paste list (#2036) |
| `previewUpdate` | `Preview changes` | button | text | `lib/components/decks/UpdateDeckSheet.svelte` | the update sheet's first step: read the new list and show the diff, writing nothing (#2036) |
| `saveUpdate` | `Save update` | button | text | `lib/components/decks/UpdateDeckSheet.svelte` | the update sheet's confirm: commits the previewed list (#2036) |
| `cancelUpdate` | `Cancel update` | button | text | `lib/components/decks/UpdateDeckSheet.svelte` | closes the update sheet without saving (#2036) |
| `yourDecks` | `your decks` | list | aria | `routes/Decks.svelte`<br>`lib/components/DeckPicker.svelte` | a signed-in person's saved decks: the Decks page's grid (the decks.library hint points at it) and the deck picker's My decks grid |
| `settingsSections` | `settings sections` | navigation | aria | `lib/components/Settings.svelte` | the Settings dialog's section tabs; the settings.display hint points at it |
| `searchCatalogue` | `search the catalogue` | textbox | aria | `routes/Catalog.svelte` | the Catalogue's search field; the catalog.search hint points at it |
| `filterCatalogueBySet` | `filter the catalogue by set` | combobox | aria | `lib/components/SetPicker.svelte` | the Catalogue's set picker (#4790): a combobox that filters the sets by name or set code as you type, narrows the grid to the picked set's cards and shows how many of its cards the game plays |
| `clearCatalogueSet` | `clear the set filter` | button | aria | `lib/components/SetPicker.svelte` | the set picker's clear button (#4790): empties the box and goes back to All sets |
| `cataloguePager` | `catalogue pages` | navigation | aria | `routes/Catalog.svelte` | #6120: the Catalogue's pager under the grid: previous and next links and the page numbers |
| `cataloguePage` | `page <n>` (starts with `page `) | link | aria | `routes/Catalog.svelte` | #6120: one page number in the Catalogue's pager; the current page carries aria-current |
| `cataloguePrevPage` | `previous page` | link | aria | `routes/Catalog.svelte` | #6120: the pager's Previous link; on page 1 it is drawn disabled, not as a link |
| `catalogueNextPage` | `next page` | link | aria | `routes/Catalog.svelte` | #6120: the pager's Next link; on the last page it is drawn disabled, not as a link |
| `cataloguePageSize` | `cards per page` | combobox | aria | `routes/Catalog.svelte` | #6120: the Catalogue's page size selector (25, 50, 75, 100 or 250; 50 by default) |
| `searchRoadmap` | `search the roadmap` | textbox | aria | `routes/Roadmap.svelte` | the Roadmap's search field; the roadmap.search hint points at it |
| `lobbyTitle` | `cmd_and_ctrl · lobby` | heading | aria | `routes/Lobby.svelte` | the Lobby's title (its visible text is Tables); the lobby.practice hint anchors here |
| `seatTile` | `seat <n>: <name>` (starts with `seat `) | listitem | aria | `lib/components/SeatTile.svelte` | a lobby table's seat tile, numbered from 1 as people count; an open one is `seat <n>: open` (ADR 0212 §1) |
| `readinessLine` | `ready <n> of <seated>` (starts with `ready `) | group | aria | `routes/Lobby.svelte` | a lobby table's readiness line, in its footer: how many of the seated players have a deck in (ADR 0212 §2) |
| `everyDeckIn` | `Every deck is in[ at <table>]. You can start the game. (or: Waiting for <host> to start.)` (starts with `Every deck is in`) | status | text | `lib/readyMoment.ts` | the lobby page's polite live region, said once when this client sees a lobby table go from not-all-ready to two or more seated with every deck in (ADR 0212 §2, lib/readyMoment.ts); the table's name follows only when you take part in more than one lobby table |
| `chooseYourDeck` | `Choose your deck` | button | text | `lib/tablesPage.ts`<br>`routes/Lobby.svelte` | a lobby table's primary while your seat has no deck: opens the deck picker under the seats (ADR 0212 §2) |
| `startGame` | `Start game · <n> players` (starts with `Start game`) | button | text | `lib/tablesPage.ts` | a lobby table's primary once every seated player has a deck, for whoever may start it; plain Start game at four (ADR 0212 §2) |
| `waitingFor` | `Waiting for <who>` (starts with `Waiting for `) | button | text | `lib/tablesPage.ts` | a lobby table's disabled primary: Waiting for 2 players, Waiting for players, Waiting for <host> to start (ADR 0212 §2) |
| `openTable` | `Open table` | button | text | `lib/tablesPage.ts`<br>`routes/Lobby.svelte` | opens a lobby table on the board: the primary for a seat held elsewhere and for the admin, otherwise a ghost button in the footer and a right-click item |
| `inviteButton` | `Invite` | button | text | `routes/Lobby.svelte`<br>`lib/components/SeatTile.svelte` | opens a table's Invite menu: the footer's Invite ▾, and the same on each open seat (ADR 0212 §4) |
| `inviteMenu` | `invite to <table name>` (starts with `invite to `) | menu | aria | `routes/Lobby.svelte` | a table's Invite menu: the two links, Invite by DM, #looking-for-game and Make new links (ADR 0212 §4) |
| `copyInvite` | `Copy invite` | menuitem | text | `routes/Lobby.svelte`<br>`lib/components/PlayedWithDrawer.svelte` | copies a lobby table's player invite link, from the Invite menu and the right-click menu; a Played with row's button where the server has no bot to DM it (ADR 0213 §1) |
| `newInviteLink` | `New invite link…` | menuitem | text | `routes/Lobby.svelte` | mints a new player invite after a confirm, then copies it; the current link stops working |
| `copySpectatorLink` | `Copy spectator link` | menuitem | text | `routes/Lobby.svelte` | copies a table's read-only link, from the Invite menu and the right-click menu |
| `newSpectatorLink` | `New spectator link…` | menuitem | text | `routes/Lobby.svelte` | mints a new spectator link after a confirm, then copies it; the current link stops working |
| `tableSettingsLine` | `table settings: <summary>` (starts with `table settings: `) | button | aria | `routes/Lobby.svelte` | a table card's settings summary, life and undos and then what else differs: opens the table settings panel (read-only for a non-host) |
| `tableMenu` | `actions for <table name>` (starts with `actions for `) | menu | aria | `routes/Lobby.svelte` | a table card's right-click menu (also the Menu key, Shift+F10 or a long press) |
| `deckPicker` | `choose your deck` | region | aria | `routes/Lobby.svelte` | the deck picker under a lobby table's seats, its notch at your seat: the tabs, the grid and the detail line (ADR 0212 §3) |
| `myDecksTab` | `My decks` | tab | text | `lib/components/DeckPicker.svelte` | the deck picker's tab of saved decks, with their count; absent for a guest or an empty library (owner decision 7) |
| `prebuiltTab` | `Pre-built` | tab | text | `lib/components/DeckPicker.svelte` | the deck picker's tab of pre-built decks, with their count; where a guest opens |
| `pasteListTab` | `Paste a list` | tab | text | `lib/components/DeckPicker.svelte` | the deck picker's tab with the decklist box: an Archidekt or Moxfield link, or a plain-text list |
| `prebuiltDecks` | `pre-built decks` | radiogroup | aria | `lib/components/DeckPicker.svelte`<br>`lib/components/BotPicker.svelte`<br>`routes/Decks.svelte` | the Pre-built grid, a radio group of deck tiles, in the deck picker and the Add bot picker; the Decks page's read-only list of them |
| `decklistSource` | `decklist source` | textbox | aria | `lib/components/DeckPicker.svelte` | Paste a list's box: a deck link, or a plain-text decklist |
| `sitDownWithThisDeck` | `Sit down with this deck` | button | text | `lib/components/DeckPicker.svelte` | seats the deck selected in My decks or Pre-built (#4655): the lobby card's footer primary while the picker is open, or the deck dialog's button (ADR 0212 §2) |
| `uploadDeck` | `Upload deck` | button | text | `lib/components/DeckPicker.svelte` | seats the decklist pasted in Paste a list: the footer primary, or the deck dialog's button |
| `importDeck` | `Import deck` | button | text | `lib/components/DeckPicker.svelte` | what Upload deck says when Paste a list holds a deck link |
| `addBot` | `Add bot` | button | text | `lib/components/SeatTile.svelte`<br>`lib/components/BotPicker.svelte` | an open seat's Add bot, which opens the bot picker; then the footer primary that seats the bot (owner decision 8) |
| `addBotTo` | `Add a bot to seat <n>` (starts with `Add a bot to seat `) | region | text | `lib/components/BotPicker.svelte` | the bot picker under the seats, named by its title: the tier, your own model key, and the Pre-built grid (owner decision 8) |
| `botTier` | `bot tier` | radiogroup | aria | `lib/components/BotPicker.svelte` | the bot picker's tier control; a tier the server cannot run is disabled, and the line under it says why |
| `reportABug` | `Report a bug or idea` | button | aria | `routes/Game.svelte`<br>`lib/components/SiteHeader.svelte` | the bug button: the table's command bar, and the site header on every other page for someone signed in with Discord (#3492); the Guide and About name it |
| `navTables` | `Tables` | link | text | `lib/components/SiteHeader.svelte` | the site header's link to #/lobby, first in the signed-in nav (it read Lobby before ADR 0156) |
| `siteMenu` | `Site menu` | button | aria | `lib/components/SiteHeader.svelte` | the site header's menu button below 600px, which opens the nav links (a disclosure: aria-expanded, Escape closes it); hidden at tablet width and up (#3877) |
| `navPods` | `Pods` | link | text | `lib/components/SiteHeader.svelte`<br>`routes/Stats.svelte` | the signed-in nav's link to #/pods, after Stats, and the Pods link on #/stats (ADR 0220 §11) |
| `newPod` | `New pod` | button | text | `routes/Pods.svelte` | #/pods' one primary: asks for a name and makes a pod with you as its owner (ADR 0220 §5) |
| `acceptPodInvite` | `Join pod` | button | text | `routes/Pods.svelte` | accepts a friend's invite to a pod, on #/pods; the invite's own yes (ADR 0220 §3a) |
| `declinePodInvite` | `Decline` | button | text | `routes/Pods.svelte` | takes a pod invite off your list, silently: the pod still sees it pending (ADR 0220 §3a) |
| `inviteToPod` | `Invite a friend` | button | text | `routes/Pod.svelte` | opens the friend picker on a pod's page; any member can invite one of their own friends (ADR 0220 §3a) |
| `leavePod` | `Leave pod` | button | text | `routes/Pod.svelte` | leaves a pod after a one-line confirm; silent, nobody is told (ADR 0220 §3) |
| `removePodMember` | `Remove` | button | text | `routes/Pod.svelte` | the owner's removal of a member, with its Also make a new invite link checkbox (ADR 0220 §3) |
| `makePodOwner` | `Make owner` | button | text | `routes/Pod.svelte` | the owner hands the pod to a member and stays a member (ADR 0220 §2) |
| `makePodLink` | `New link` | button | text | `routes/Pod.svelte` | mints or rotates the pod's invite link; the old one stops at once and the new one is shown once (ADR 0220 §3b) |
| `copyPodLink` | `Copy invite link` | button | text | `routes/Pod.svelte` | copies the just-minted invite link; the token is never shown again (ADR 0220 §3b) |
| `makeSuggestedPod` | `Make this pod` | button | text | `routes/Pods.svelte` | a suggested pod's yes, on #/pods: asks for a name, makes the pod with you as its owner and invites the others in the suggestion (ADR 0220 §4, slice 4) |
| `dismissPodSuggestion` | `Not now` | button | text | `routes/Pods.svelte` | hides a suggested pod from you for 180 days and from nobody else (ADR 0220 §4, slice 4) |
| `sharePodsSwitch` | `Share my stats with my pods` | checkbox | text | `lib/components/PodShareSwitch.svelte` | Settings → Stats and a pod's page: the person's one pod-sharing switch (PUT /me/stats/prefs share_pods); it covers every pod they are in, and joining a pod never turns it on (ADR 0220 §7) |
| `podStatsLink` | `Pod stats` | link | text | `routes/Pod.svelte` | a pod's page: the link to #/pods/<id>/stats, the pod's leaderboard and the sharing members' records (ADR 0220 §11) |
| `joinPod` | `Join` | button | text | `routes/PodJoin.svelte` | the invite link page's yes: joins the pod (ADR 0220 §3b) |
| `friendsButton` | `Friends` | button | aria | `lib/components/SiteHeader.svelte` | the site header's people button, for someone signed in with Discord (ADR 0213 §9; it read People you've played with in slice 2); opens the friends drawer, which fetches then and never polls |
| `friendsDrawer` | `Friends list` | dialog | aria | `lib/components/PlayedWithDrawer.svelte` | the header's drawer (ADR 0213 §9): Requests, Friends and Played with, each Played with row with Add friend and Invite; covers the page at tablet width (it was the Played with dialog in slice 2) |
| `playedWith` | `Played with` | heading | text | `lib/components/PlayedWithDrawer.svelte` | the friends drawer's section of the people you have shared a table with and are not friends with yet, newest first (ADR 0213 §1) |
| `addFriend` | `Add friend` | button | text | `lib/friends.ts`<br>`lib/components/SeatTile.svelte` | sends a friend request (POST /me/friends/requests): a Played with row by account, another signed-in person's seat at your own table by seat (ADR 0213 §2) |
| `acceptFriend` | `Accept` | button | text | `lib/friends.ts`<br>`lib/components/PlayedWithDrawer.svelte` | answers yes to a friend request: a Requests row in the drawer, or a Played with row of someone who asked you (ADR 0213 §2) |
| `ignoreFriend` | `Ignore` | button | text | `lib/components/PlayedWithDrawer.svelte` | takes a friend request off your list, silently: the sender still sees it pending until it expires (ADR 0213 §2) |
| `manageFriends` | `Requests sent, blocks and settings` | link | text | `lib/components/PlayedWithDrawer.svelte` | the friends drawer's link to #/friends (ADR 0213 §9) |
| `cancelFriendRequest` | `Cancel request` | button | text | `routes/Friends.svelte` | withdraws a friend request you sent, on #/friends |
| `removeFriend` | `Remove friend` | button | text | `routes/Friends.svelte` | ends a friendship from your side, silently (ADR 0213 §2), on #/friends after a confirm |
| `blockPerson` | `Block` | button | text | `routes/Friends.svelte` | blocks a friend, a requester or someone you played with, after a confirm that says what it ends (ADR 0213 §3); on #/friends |
| `unblockPerson` | `Unblock` | button | text | `routes/Friends.svelte` | lifts a block on #/friends; it brings back nothing the block ended |
| `whoCanRequest` | `Who can send me friend requests` | radiogroup | aria | `routes/Friends.svelte` | the #/friends setting: people I've played with (default) or nobody (ADR 0213 §2) |
| `whoCanSee` | `Who can see what I'm doing on CMD & CTRL` | radiogroup | aria | `routes/Friends.svelte` | the #/friends setting: my friends (default), my friends and people I've played with, or nobody (ADR 0213 §5); stored now, shown to others from slice 4 |
| `historyWithPeople` | `With people` | button | text | `lib/tablesPage.ts` | Tables › History's filter for a table where another person (not a bot) sat; ADR 0158 called it With friends until ADR 0213 §9 |
| `historyWithFriends` | `With friends` | button | text | `lib/tablesPage.ts` | Tables › History's filter for a table where one of your current friends sat (ADR 0213 §9) |
| `signInWithDiscord` | `Sign in with Discord` | link | text | `routes/FrontPage.svelte` | the front page's Discord sign-in, shown when the server has Discord sign-in configured |
| `joinDiscordServer` | `Join our Discord server` | link | text | `routes/FrontPage.svelte` | the front page's link to the C2 Discord invite; hidden when GET /community names none |
| `tryPracticeGame` | `Try a practice game` | link | text | `routes/FrontPage.svelte`<br>`routes/RequestAccess.svelte` | the front page's and the gate page's way in without an account: #/practice, a guest practice game when signed out |
| `findAPod` | `Find a pod` | link | text | `routes/Lobby.svelte` | the Lobby's empty state: the C2 Discord invite, in the No pod yet? card; hidden when GET /community names none |
| `help` | `help` | button | aria | `lib/components/HelpMenu.svelte` | the site header's Help button; the menu it opens is named by it (aria-labelledby), and the site.help hint anchors here |
| `tipsForThisPage` | `Tips for this page` | menuitem | text | `lib/components/HelpMenu.svelte` | Help: shows this page's tips again, one after another, even with tips off |
| `tipsForTheTable` | `Tips for the table` | menuitem | text | `lib/components/board/GameMenu.svelte` | the ⋯ menu's Help group: shows the table's tips again at the next quiet moments |
| `showAllTipsAgain` | `Show all tips again` | menuitem | text | `lib/components/HelpMenu.svelte`<br>`lib/components/Settings.svelte` | Help, and Settings → Advanced: forgets every dismissed tip and turns tips back on |
| `practiceGame` | `Practice game` | menuitem | text | `lib/components/HelpMenu.svelte`<br>`routes/Lobby.svelte` | Help, and the Lobby's empty-state card: opens a practice table, a guest one when signed out (ADR 0156 §2) |
| `gettingStarted` | `Getting started` | menuitem | text | `lib/components/HelpMenu.svelte` | Help: opens the getting-started guide (#/guide) |
| `keyboardShortcutsItem` | `Keyboard shortcuts` | menuitem | text | `lib/components/HelpMenu.svelte`<br>`lib/components/board/GameMenu.svelte` | Help, and the ⋯ menu's Help group: opens the keymap overlay |
| `replayTutorial` | `Replay the tutorial` | menuitem | text | `lib/components/board/GameMenu.svelte`<br>`lib/components/Settings.svelte` | Settings → Advanced, and the ⋯ menu on the practice table only: opens a fresh practice table |
| `legalNotice` | `Legal notice` | menuitem | text | `lib/components/board/GameMenu.svelte` | the ⋯ menu's Help group: opens the fan-content notice, which the site footer carries everywhere else (#2982) |
| `showTips` | `Show tips` | checkbox | text | `lib/components/Settings.svelte` | Settings → Advanced: on unless Hide tips was pressed on a tip |
| `stackArrivalToggle` | `Stack: trace each spell or ability in from its source` | checkbox | text | `lib/components/Settings.svelte` | Settings → Animations: the arrival trace, animations.stackArrival (ADR 0119 amendment 2026-10-16 §D) |
| `opponentCardFacing` | `Opponents' cards` | combobox | text | `lib/components/Settings.svelte` | Settings → Display: whether a top-row opponent's cards face them (turned 180°, the default) or the viewer, display.opponentCardFacing (#4555) |
| `keywordFlourishesToggle` | `Show keyword flourishes on battlefield cards` | checkbox | text | `lib/components/Settings.svelte` | Settings → Display: the quiet per-keyword cues on battlefield cards (flying hover, reach lean, deathtouch edge, strike blades, lifelink glow), display.keywordFlourishes (#4556) |
| `effectsSetting` | `Table effects` | combobox | text | `lib/components/Settings.svelte` | Settings → Animations: Full, Short or Off for the generic table effects, animations.effects (ADR 0209 §1, #4396) |
| `effectBadgeDestroyed` | `Destroyed` | status | text | `lib/components/board/TableEffects.svelte` | the still badge a destroyed permanent leaves where it was, when effect motion is off or reduced (ADR 0209 §1) |
| `effectBadgeDied` | `Died` | status | text | `lib/components/board/TableEffects.svelte` | the still badge for a permanent that died to a state-based action (lethal damage, zero toughness) |
| `effectBadgeExiled` | `Exiled` | status | text | `lib/components/board/TableEffects.svelte` | the still badge for a permanent that was exiled, so an exile is never read as a death |
| `effectBadgeSacrificed` | `Sacrificed` | status | text | `lib/components/board/TableEffects.svelte` | the still badge for a sacrificed permanent |
| `effectBadgeBounced` | `Returned to hand` | status | text | `lib/components/board/TableEffects.svelte` | the still badge for a permanent that went back to a hand |
| `effectBadgePwEnter` | `Planeswalker arrived` | status | text | `lib/components/board/TableEffects.svelte` | the still badge for a planeswalker entering the battlefield |
| `effectBadgePwLeave` | `Planeswalker gone` | status | text | `lib/components/board/TableEffects.svelte` | the still badge for a planeswalker that died |
| `effectBadgeWipe` | `Board wipe: <N> permanent(s)` (starts with `Board wipe: `) | status | text | `lib/components/board/TableEffects.svelte` | the one still badge a board wipe leaves over the table (three or more permanents leaving in one batch from one source) |
| `effectExtort` | `Extort` | status | text | `lib/components/board/ExtortScales.svelte` | the caption under the Scales of Souls, the table effect an extort drain plays (#4544); the whole scene is aria-hidden, the log and the life popups carry the news |
| `effectExtortMany` | `Extort ×<N>` (starts with `Extort ×`) | status | text | `lib/components/board/ExtortScales.svelte` | the same caption when several extort triggers resolved in one scale's wait and were merged into it |
| `startPractice` | `Start practice` | link | text | `routes/LobbyPractice.hint.ts`<br>`routes/Lobby.svelte` | the lobby.practice tip's action, to #/practice, and the Lobby's Practice game card; the tip's Got it reads Not now beside it |
| `tip` | `tip` | complementary | aria | `lib/components/hints/HintCard.svelte` | a first-use hint's card (ADR 0125 §3.6); one at a time, and Go to the tip (i) moves focus to it |
| `keyboardShortcuts` | `keyboard shortcuts` | dialog | text | `lib/components/ShortcutsOverlay.svelte` | the keymap overlay (?), named by its heading |
| `gameClosed` | `This table was closed.` | status | text | `lib/gameClosed.ts`<br>`lib/connectionBanner.ts` | ADR 0211 §4, #5082: what a refused join, spectate, start, deck, bot or setup says for the server's `game_closed` code, and the connection banner's headline once a failed redial finds the table archived |
| `idleCloseNotice` | `This game closes <when> unless someone moves` (ends with ` unless someone moves`) | status | text | `lib/idleClose.ts` | ADR 0211 §6: the one-line notice over the action dock once a started game has had no move by a person for 36 hours; `when` is the closing time in the viewer's own clock (`idle_close_at`), and any person's move takes it away |
| `closedIdleLobby` | `Closed: never started` | generic | text | `lib/idleClose.ts` | ADR 0211 owner decision 4: the result chip in Tables › History and the admin views for a table the server closed after a day unstarted with no activity (`closed_reason: idle_lobby`) |
| `closedIdleGame` | `Closed: no moves` | generic | text | `lib/idleClose.ts` | ADR 0211 owner decision 4: the result chip for a started game the server closed after two days with no move by a person (`closed_reason: idle_game`) |
| `closedIdleBots` | `Closed: only bots left` | generic | text | `lib/idleClose.ts` | ADR 0211 owner decision 4: the result chip for a game the server closed after an hour with only bots playing and nobody at the table (`closed_reason: idle_bots`) |
| `rememberThisAnswer` | `Remember this answer` | button | text | `lib/choiceDock.ts` | the toggle under a prompt that can take a standing answer; on, the next button pressed also sets the rule (Yes or Pay: Always; No or Don't pay: Never) |
| `recommendedAnswer` | `Recommended` | generic | text | `lib/choiceDock.ts` | the tag after the recommended answer of the which-skip question, "Use my skip" (ADR 0188 Decision 12); Enter takes it |
| `choosingNextTurn` | `Choosing the next turn` | generic | text | `lib/components/board/PhaseDisplay.svelte` | the step label while the turn change waits on the which-skip question (turn.between_turns, ADR 0188 Decision 12): the old turn is over and the next has not begun |
| `automaticAnswer` | `automatic answer` | dialog | aria | `lib/autoAnswerPref.ts` | the dock's notice after the server answered a prompt for you ("Rhystic Study: paid {1} for you"), for about six seconds |
| `undoAutomaticAnswer` | `Undo` | button | text | `lib/autoAnswerPref.ts` | the automatic-answer notice's undo; greyed once anything else is the top undo entry |
| `autoPassNotice` | `auto-pass notice` | dialog | aria | `lib/passReason.ts` | the dock's chip after the client passed priority for you ("Passed for you: nothing to respond with", #3343), for about six seconds |
| `undoAutoPass` | `Take back the pass` | button | aria | `lib/passReason.ts` | the auto-pass chip's Undo (visible text "Undo"); sends the ordinary undo and is shown only while that undo would take the pass back. Named apart from the dock's "Undo (N left)" so a /^Undo/ locator still finds one button |
| `askMeNextTime` | `Ask me next time` | button | text | `lib/autoAnswerPref.ts` | the automatic-answer notice's button that removes the rule (sets Ask); the answer just given stands |
| `automaticAnswers` | `automatic answers` | region | aria | `lib/components/AutoAnswersSettings.svelte` | Settings → Gameplay's list of standing answers; the settings.auto-answers hint points at it |
| `forgetAutoAnswer` | `Forget` | button | text | `lib/components/AutoAnswersSettings.svelte` | removes one standing answer in Settings → Gameplay, so its prompt is asked again |
| `respondValueInstantsToggle` | `Value instants (Opt, Brainstorm) on an opponent's spell` | checkbox | text | `lib/components/Settings.svelte` | Settings → Gameplay → Advanced, What counts as a response: off by default, so a value instant does not stop you on an opponent's spell; it still does in combat and at an opponent's end step, gameplay.respondValueInstants (#2877) |
| `respondTurnFaceUpToggle` | `Turning a face-down creature face up` | checkbox | text | `lib/components/Settings.svelte` | Settings → Gameplay → Advanced, What counts as a response: on by default, so a morph, disguise or manifested creature you can turn face up stops you on an opponent's spell, gameplay.respondTurnFaceUp (#2861) |
| `respondOtherSpecialActionsToggle` | `Other special actions (foretell, suspend, plot, unlock)` | checkbox | text | `lib/components/Settings.svelte` | Settings → Gameplay → Advanced, What counts as a response: off by default, so a special action that answers nothing does not stop you; on your own main phase it still counts as something to do, gameplay.respondOtherSpecialActions (#2861) |
| `useThisOrderAgain` | `Use this order again` | button | text | `lib/components/board/ChoicePromptModal.svelte` | the toggle under the trigger-order list (#3016, ADR 0018's eighth amendment); on, the next batch of the same abilities is ordered the same way for you. Disabled on an order that splits one card's triggers apart |
| `searchLibraryAndGraveyard` | `Library and graveyard` | button | text | `lib/components/board/ChoicePromptModal.svelte` | the primary of the question a "search your library and/or graveyard" prompt asks before it shows anything (#4519, CR 701.23): search both zones. The library is shuffled afterwards |
| `searchLibraryAndHand` | `Library and hand` | button | text | `lib/components/board/ChoicePromptModal.svelte` | the primary of the question a "search your hand and/or library" prompt asks before it shows anything (#4519, CR 701.23): search both zones. The library is shuffled afterwards |
| `searchEveryZone` | `Graveyard, hand and library` | button | text | `lib/components/board/ChoicePromptModal.svelte` | the primary of the question a "search your graveyard, hand, and/or library" prompt asks before it shows anything (#5408, CR 701.23): search all three zones. The library is shuffled afterwards |
| `castWhileSearching` | `Cast <name> from your library` (ends with ` from your library`) | button | text | `lib/components/board/ChoicePromptModal.svelte` | a search prompt's cast of a card its owner may cast while searching their library (#6216, CR 608.2g, Panglacial Wurm): casts it, auto-tapping, and the search goes on |
| `searchGraveyardAndHand` | `Graveyard and hand` | button | text | `lib/components/board/ChoicePromptModal.svelte` | a "search your graveyard, hand, and/or library" prompt zone question (#5408): search the graveyard and the hand, not the library; it is never shown or shuffled |
| `searchLibraryOnly` | `Library only` | button | text | `lib/components/board/ChoicePromptModal.svelte` | an and/or search's zone question (#4519): search the library alone; it is shuffled afterwards |
| `searchGraveyardOnly` | `Graveyard only` | button | text | `lib/components/board/ChoicePromptModal.svelte` | a "search your library and/or graveyard" (or "graveyard, hand, and/or library", #5408) prompt zone question (#4519): search the graveyard alone; the library is never shown or shuffled |
| `searchHandOnly` | `Hand only` | button | text | `lib/components/board/ChoicePromptModal.svelte` | a "search your hand and/or library" (or "graveyard, hand, and/or library", #5408) prompt zone question (#4519): search the hand alone; the library is never shown or shuffled |
| `forgetTriggerOrders` | `Forget remembered trigger orders (<N>)` (starts with `Forget remembered trigger orders`) | menuitem | text | `lib/components/board/GameMenu.svelte` | the ⋯ menu's entry that forgets every trigger order you asked to reuse this game (#3016); shown while you have one |
| `volumeMaster` | `Master volume` | generic | text | `lib/components/Settings.svelte` | the slider in Settings → Audio that sits over every category and the music |
| `volumeInterface` | `Interface volume` | generic | text | `lib/components/Settings.svelte` | the slider for your-turn, priority, prompt and timer cues (ADR 0209 §2); an interface cue ducks the other buses while it plays |
| `volumeCards` | `Cards volume` | generic | text | `lib/components/Settings.svelte` | the slider for draw, play, tap, untap and shuffle sounds (what Effects volume was before settings v29) |
| `volumeCombat` | `Combat volume` | generic | text | `lib/components/Settings.svelte` | the slider for attack, block and combat damage sounds |
| `volumeEffects` | `Effects volume` | generic | text | `lib/components/Settings.svelte` | the slider for the generic effect cues and signature card effects (ADR 0209 §3, §4) |
| `volumeVoice` | `Voice volume` | generic | text | `lib/components/Settings.svelte` | the slider for planeswalker voice lines (ADR 0209 §5); none ship yet |
| `volumeMusic` | `Music volume` | generic | text | `lib/components/Settings.svelte` | the slider for the ambient music bed |
| `damageAutoAssigned` | `combat damage assigned` | dialog | aria | `lib/damageAssignment.ts` | the dock's notice after Auto-assign combat damage assigned an attacker's damage for you (lethal to each blocker, the rest over), for about six seconds |
| `alwaysAskCombatDamage` | `Always ask` | button | text | `lib/damageAssignment.ts` | the combat-damage notice's button that turns Auto-assign combat damage off; the assignment just made stands |
| `addDamage` | `Add 1 damage to <name>` (starts with `Add 1 damage to `) | button | aria | `lib/components/board/DamageStepper.svelte`<br>`lib/components/board/ChoicePromptModal.svelte` | the + on a blocker (on the board and in the damage sheet) while you assign combat damage; the defending player's trample line uses it too |
| `removeDamage` | `Remove 1 damage from <name>` (starts with `Remove 1 damage from `) | button | aria | `lib/components/board/DamageStepper.svelte`<br>`lib/components/board/ChoicePromptModal.svelte` | the − beside addDamage |
| `opponentModeChoice` | `Choose the mode of <caster>'s <spell>` (starts with `Choose the mode of `) | radiogroup | aria | `lib/components/board/ChoicePromptModal.svelte` | the bullets of an "An opponent chooses one" spell another player is casting (#5771, CR 700.2e), offered to the opponent who chooses its mode |
| `awayOffer` | `move on without an away player` | dialog | aria | `lib/away.ts` | the dock sheet a decider sees when a seat the table waits on has been offline for the away time (ADR 0177 §2) |
| `awayStandIn` | `Hand <name>'s seat to a bot` (ends with `'s seat to a bot`) | button | text | `lib/away.ts` | the away offer's hand-over: a heuristic bot plays the seat until its player takes it back |
| `awayConcede` | `Concede for <name>` (starts with `Concede for `) | button | text | `lib/away.ts` | the away offer's concession, made for the away player |
| `awayWait` | `Keep waiting` | button | text | `lib/away.ts` | the away offer's third answer: hide the offer for another away time |
| `takeBackSeat` | `Take it back` | button | text | `lib/components/board/StandInBanner.svelte` | the banner a player sees on their own seat while a bot plays it: they play it again (ADR 0177 §6) |
| `holdShiftToFlip` | `Hold Shift to flip` | note | text | `lib/components/board/HoverZoomOverlay.svelte` | the hover zoom's hint under a two-faced card's inset, on pointer devices only (#4106): holding Shift shows the other face big |
| `draftPlayBooster` | `Play booster` | generic | text | `lib/draftSets.ts` | the draftable sets page: a set whose packs are modelled on a play booster (sets released from February 2024 on) |
| `draftDraftBooster` | `Draft booster` | generic | text | `lib/draftSets.ts` | the draftable sets page: a set whose packs are modelled on a draft booster (sets before play boosters) |
| `draftRatingsCredit` | `Card ratings from 17Lands` | link | text | `lib/components/draft/DraftRatingsBar.svelte` | the credit 17Lands' data is used on: shown wherever a 17Lands rating shows beside a draft card; links to 17lands.com (the owner's condition, 2026-11-11) |
| `draftRatingsShow` | `Show card ratings` | checkbox | text | `lib/components/draft/DraftRatingsBar.svelte` | the viewer's switch for the rating beside each draft card, kept in this browser only; on by default |
| `draftArchetypesTitle` | `Colour pairs` | heading | text | `routes/DraftSets.svelte`<br>`lib/components/draft/DraftArchetypesPanel.svelte` | a set's ten colour pairs with a short label and the gold uncommons that name each: the disclosure on the draftable sets page and the panel beside a draft |
| `draftArchetypesHide` | `Hide colour pairs` | button | aria | `lib/components/draft/DraftArchetypesPanel.svelte` | #5848: the draft room's colour-pair panel's collapse button; the panel folds sideways into a narrow strip and the pack takes the width |
| `draftArchetypesShow` | `Show colour pairs` | button | aria | `lib/components/draft/DraftArchetypesPanel.svelte` | #5848: the collapsed colour-pair strip, one button that opens the panel again; beside its label it shows a pip for each colour with three or more Main picks |
| `draftThisSet` | `Draft this set` | link | text | `routes/DraftSets.svelte` | the draftable sets page: a ready set's link to the create form with that set chosen (#/draft?set=<code>) |
| `draftAgainstBots` | `Draft against bots` | link | text | `routes/FrontPage.svelte` | the front page's way into a draft without an account: #/draft, a solo draft against bots when signed out |
| `draftNewTitle` | `Start a draft` | heading | text | `lib/components/draft/DraftCreate.svelte` | the create form's page title, at #/draft |
| `draftSetField` | `Set to draft` | combobox | text | `lib/components/draft/DraftCreate.svelte` | the create form's set picker: the draftable sets only, newest first |
| `draftPickMode` | `Pick mode` | radiogroup | text | `lib/components/draft/DraftCreate.svelte` | the create form's pick mode group: pick one or pick two |
| `draftPickOne` | `Pick one` | radio | text | `lib/draft.ts` | a draft's pick mode: one card from each pack (the create form's option, the join page, the draft's head) |
| `draftPickTwo` | `Pick two` | radio | text | `lib/draft.ts` | a draft's pick mode: two cards from each pack, offered first at four seats |
| `draftSeatsField` | `Seats` | combobox | text | `lib/components/draft/DraftCreate.svelte` | the create form's number of seats, 2 to 8; a seat no person takes is a bot |
| `draftNameField` | `Draft name` | textbox | text | `lib/components/draft/DraftCreate.svelte` | the create form's optional name for the draft |
| `draftCreate` | `Create draft` | button | text | `lib/components/draft/DraftCreate.svelte` | the create form's primary: POST /draft, then the draft's own page |
| `draftReturn` | `Return to your draft` | link | text | `lib/components/draft/DraftCreate.svelte` | the create form's link back to a draft this browser still holds a seat in |
| `draftSeeSets` | `See which sets can be drafted` | link | text | `lib/components/draft/DraftCreate.svelte` | the create form's link to #/draft/sets |
| `draftGuestName` | `Name at the draft` | textbox | text | `lib/components/draft/DraftJoin.svelte` | the join page's name field, shown to a visitor who is not signed in |
| `draftJoin` | `Join draft` | button | text | `lib/components/draft/DraftJoin.svelte` | the join page's primary: POST /draft/{id}/join with the link's invite |
| `draftStart` | `Start draft` | button | text | `lib/components/draft/DraftRoom.svelte` | the draft lobby's primary, for the host: every open seat becomes a bot and the first pack is dealt |
| `draftLeave` | `Leave draft` | button | text | `lib/components/draft/DraftRoom.svelte` | leave a draft: frees the seat in the lobby; once picking has begun it asks first, because a bot takes the seat |
| `draftLeaveConfirm` | `Leave and let a bot draft` | button | text | `lib/components/draft/DraftRoom.svelte` | the second step of leaving a draft that is picking: the seat becomes a bot for the rest of the draft |
| `draftStay` | `Keep drafting` | button | text | `lib/components/draft/DraftRoom.svelte` | the way back from the leave question in a draft that is picking |
| `draftCopyInvite` | `Copy draft invite` | button | text | `lib/components/draft/DraftRoom.svelte` | the draft lobby's copy button beside the host's invite link; never shown in a solo draft |
| `draftInviteLink` | `draft invite link` | textbox | aria | `lib/components/draft/DraftRoom.svelte` | the read-only field that holds the host's invite link in the draft lobby |
| `draftSeats` | `seats at this draft` | list | aria | `lib/components/draft/DraftSeats.svelte` | the draft's seat list: each seat's name and status (host, bot, picking, picked, away) and how many cards it has drafted, and only the cards the rules make public: those drafted face up and what the seat noted (CR 905.2b-c, #6102) |
| `draftReveals` | `cards revealed as drafted` | list | aria | `lib/components/draft/DraftSeats.svelte` | the cards seats revealed as they drafted them and what each noted (CR 905.2b, #6102), newest first; drawn only once a card has been revealed |
| `draftPack` | `the pack you hold` | group | aria | `lib/components/draft/DraftPack.svelte` | the pick screen's pack: one toggle button per card, named for the card |
| `draftConfirmPick` | `Pick <n> card(s)` (starts with `Pick `) | button | text | `lib/draft.ts` | the pick screen's primary: sends draft_pick with the chosen cards, enabled only when exactly that many are chosen |
| `draftTimer` | `pick timer` | timer | aria | `lib/components/draft/DraftRoom.svelte` | the pick screen's countdown, run from the server's clock; urgent in the last 10 seconds |
| `draftDeckView` | `Deck view` | button | text | `lib/components/draft/DraftCornerButtons.svelte` | #5848: the pick screen's corner button (key D) that swaps the pack for the deckbuilding layout of the picks so far, while the pick clock keeps running |
| `draftBackToPack` | `Back to the pack` | button | text | `lib/components/draft/DraftCornerButtons.svelte` | #5848: the corner button's other state, in Deck view (key D): returns to the pack |
| `draftPickActions` | `Your face-up cards` | heading | text | `lib/components/draft/DraftRoom.svelte` | the pick screen's list of the viewer's face-up Conspiracy cards it may use on the pick (CR 905.2c, #6102), each a checkbox; drawn only while it holds one |
| `draftAddPack` | `Add a booster pack if you draft Lore Seeker` | checkbox | text | `lib/components/draft/DraftRoom.svelte` | Lore Seeker's "you may add a booster pack to the draft" (#6102), offered on a pick whose pack holds one; sends add_pack |
| `draftRandomPick` | `Draft at random` | button | text | `lib/components/draft/DraftRoom.svelte` | the pick while Archdemon of Paliano is face up (#6102): the pack is hidden and this drafts its cards at random |
| `draftWholePack` | `Draft the whole pack` | button | text | `lib/components/draft/DraftRoom.svelte` | Agent of Acquisitions' pick (#6102), shown once it is ticked: drafts every card of the pack |
| `draftLooking` | `Passed without drafting` | heading | text | `lib/components/draft/DraftRoom.svelte` | the pack the viewer passed this step without drafting from it (Leovold's Operative, Agent of Acquisitions, #6102), which it may look at |
| `draftColorPrompt` | `Choose a colour` | heading | text | `lib/components/draft/DraftRoom.svelte` | a colour the viewer is asked to choose as a seat drafts Regicide or Paliano, the High City (#6102); one button per colour still open, sends draft_choice |
| `draftGuess` | `Spire Phantasm's guess` | combobox | text | `lib/components/draft/DraftRoom.svelte` | the guess sent with a pick that drafts Spire Phantasm (#6102): one of the other cards of the pack |
| `draftLook` | `Turn face down and look` | button | text | `lib/components/draft/DraftRoom.svelte` | Illusionary Informant's and Whispergear Sneak's look (#6102): sends draft_action with the seat or pack chosen beside it |
| `draftSeen` | `What you have seen` | heading | text | `lib/components/draft/DraftRoom.svelte` | the cards and packs the viewer looked at with Cogwork Spy, Illusionary Informant or Whispergear Sneak (#6102); its own |
| `draftTrade` | `Deal Broker's trade` | heading | text | `lib/components/draft/DraftRoom.svelte` | Deal Broker's trade at the start of the build (#6102): the drafter reveals a card, each other seat may offer one, the drafter may accept one; sends draft_trade |
| `draftTradeReveal` | `Reveal for trade` | button | text | `lib/components/draft/DraftRoom.svelte` | Deal Broker's drafter reveals the chosen pool card (#6102) |
| `draftTradeOffer` | `Offer in trade` | button | text | `lib/components/draft/DraftRoom.svelte` | another seat offers the chosen pool card for Deal Broker's revealed card (#6102) |
| `draftTradeAccept` | `Accept this trade` | button | text | `lib/components/draft/DraftRoom.svelte` | Deal Broker's drafter accepts that seat's offer (#6102) |
| `draftTradeDecline` | `Pass on the trade` | button | text | `lib/components/draft/DraftRoom.svelte` | declines this stage of Deal Broker's trade: no reveal, no offer, or no offer accepted (#6102) |
| `draftWaiting` | `Waiting for the others` | heading | text | `lib/components/draft/DraftRoom.svelte` | the pick screen after the viewer has picked, above the names of the seats still picking |
| `draftYourPicks` | `Your picks` | heading | text | `lib/components/draft/DraftRoom.svelte` | the pick screen's list of the viewer's own picks so far, grouped by colour and mana value |
| `draftYourPool` | `Your pool` | heading | text | `lib/components/draft/DraftRoom.svelte` | a finished draft's card pool, grouped by colour and mana value |
| `draftFinished` | `The draft is finished` | heading | text | `lib/components/draft/DraftRounds.svelte` | a finished draft's headline, once its rounds are over or every person has left |
| `draftBuildDeck` | `Build your deck` | heading | text | `lib/components/draft/DraftBuild.svelte` | the deckbuilding screen's headline, once a draft's last pick is made |
| `draftBuildTimer` | `build timer` | timer | aria | `lib/components/draft/DraftRoom.svelte` | the deckbuilding screen's countdown, run from the server's clock; when it ends a deck is built for anyone who has not submitted one |
| `draftDeckZone` | `Main` | heading | text | `lib/components/draft/DraftSplit.svelte` | #5699: the picks' main area, beside the pack and on the deckbuilding screen: the cards to play, each a button that moves it to the sideboard, and a drop target; also the stats' heading for the main cards |
| `draftSideboardZone` | `Sideboard` | heading | text | `lib/components/draft/DraftSplit.svelte` | #5699: the picks' sideboard, beside the pack and on the deckbuilding screen: every pick not in main, each a button that moves it back, and a drop target |
| `draftBasicLands` | `Basic lands` | heading | text | `lib/components/draft/DraftBuild.svelte` | the deckbuilding screen's steppers, one per basic land type; any number may be added |
| `draftBasicStepper` | `how many <basic land>` (starts with `how many `) | group | aria | `lib/components/draft/DraftBuild.svelte` | one basic land's stepper on the deckbuilding screen: a fewer button, the count and a more button |
| `draftCurve` | `mana curve of your deck` | img | aria | `lib/components/draft/DraftCurve.svelte` | the stats' curve of the main cards (#5702), on the pick and deckbuilding screens: the cards that are not lands, counted by mana value from 0 to 6 and more |
| `draftStatTypes` | `Card types` | heading | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5702: the stats' count for each card type; a card with two types is in both counts |
| `draftStatCurve` | `Mana curve` | heading | text | `lib/components/draft/DraftStatsOverlay.svelte`<br>`lib/components/draft/DraftStatsStrip.svelte` | #5702: the heading above a stats curve |
| `draftStatColours` | `Colours` | heading | text | `lib/components/draft/DraftStatsOverlay.svelte`<br>`lib/components/draft/DraftStatsStrip.svelte` | #5702: the stats' count for each colour, then several colours and none; a card of two colours is in both counts |
| `draftTypeCreature` | `Creatures` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5702: the stats' creature count |
| `draftTypeInstant` | `Instants` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5702: the stats' instant count |
| `draftTypeSorcery` | `Sorceries` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5702: the stats' sorcery count |
| `draftTypeArtifact` | `Artifacts` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5702: the stats' artifact count |
| `draftTypeEnchantment` | `Enchantments` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5702: the stats' enchantment count |
| `draftTypePlaneswalker` | `Planeswalkers` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5702: the stats' planeswalker count |
| `draftFullStats` | `Full stats` | button | text | `lib/components/draft/DraftRoom.svelte` | #5848 §6: the corner button beside Deck view (key S) that opens the full-screen deck stats |
| `draftStatsClose` | `Close` | button | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: the full stats overlay's close button (Esc or S also close it); focus starts on it |
| `draftStatsMore` | `More detail` | heading | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: the overlay's section of type lines, creatures, what the cards do, and timing and colour, laid out in full |
| `draftStatsPipsNote` | `coloured symbols in Main's costs` | text | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: says what the colour bar counts |
| `draftStatsNoColour` | `No coloured cards in Main yet.` | text | text | `lib/components/draft/DraftColours.svelte` | #5848 §6: the colours' text when Main has no coloured mana symbols |
| `draftStatsOtherSpells` | `Other spells` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: the overlay's count of spells that are neither creatures nor lands |
| `draftStatsNoCards` | `No cards in Main yet.` | text | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: the overlay's text for a section when Main is empty |
| `draftStatsTypeLines` | `Type lines` | heading | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: the overlay's list of every type line in Main (Artifact Creature, Enchantment (Aura)) |
| `draftStatsCreatureTypes` | `Creature types` | heading | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: the overlay's eight most common creature types in Main |
| `draftStatsSmall` | `Small (power 2 or less)` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: creatures with power of 2 or less |
| `draftStatsMedium` | `Medium (power 3 to 4)` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: creatures with power of 3 or 4 |
| `draftStatsBig` | `Big (power 5 or more)` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: creatures with power of 5 or more |
| `draftStatsEvasive` | `Evasive` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: creatures with flying, trample, menace or that can't be blocked |
| `draftStatsDo` | `What they do` | heading | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: the overlay's roles section, read from keywords, type lines and rules text |
| `draftStatsTiming` | `Timing and colour` | heading | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: the overlay's section of instant speed, sorcery speed and colour counts |
| `draftStatsInstant` | `Instant speed` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: instants and cards with flash |
| `draftStatsSorcery` | `Sorcery speed` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: every spell that is not an instant or does not have flash |
| `draftStatsTwoColours` | `Two or more colours` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: cards of more than one colour |
| `draftRoleRemoval` | `Removal` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: cards that destroy, exile or damage a creature |
| `draftRoleFliers` | `Fliers` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: creatures with flying |
| `draftRoleDraw` | `Card draw` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: cards that draw cards |
| `draftRoleTricks` | `Combat tricks` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: instants that pump a creature until end of turn |
| `draftRoleCounters` | `Counterspells` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: cards that counter a spell |
| `draftRoleBounce` | `Bounce` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: cards that return a permanent to its owner's hand |
| `draftRoleTokens` | `Token makers` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: cards that create tokens |
| `draftRoleRamp` | `Mana and ramp` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: cards that add mana or fetch a basic land |
| `draftRoleLifegain` | `Life gain` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: cards that gain life or have lifelink |
| `draftRoleDiscard` | `Discard` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: cards that make a player discard |
| `draftRoleAnswers` | `Answers to artifacts or enchantments` | term | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: cards that destroy or exile an artifact or an enchantment |
| `draftReasonRemoval` | `Removal: it deals with a creature, so it fits almost any deck in its colour.` | text | text | `lib/draftReasons.ts` | #5848 §3: a rating reason for a removal spell |
| `draftReasonFlier` | `A flier: evasion wins a lot of limited games.` | text | text | `lib/draftReasons.ts` | #5848 §3: a rating reason for a creature with flying |
| `draftReasonCounter` | `A counterspell: weaker in limited, because you have to leave mana open.` | text | text | `lib/draftReasons.ts` | #5848 §3: a rating reason for a counterspell |
| `draftReasonDraw` | `Card draw: steady value, but it rarely wins a game alone.` | text | text | `lib/draftReasons.ts` | #5848 §3: a rating reason for a card that draws cards |
| `draftReasonPlain` | `A plain creature: it fills a gap in your curve.` | text | text | `lib/draftReasons.ts` | #5848 §3: a rating reason for a creature with no keywords or rules text |
| `draftReasonTwoColours` | `Two colours: strong, but only if you end up in both.` | text | text | `lib/draftReasons.ts` | #5848 §3: a rating reason for a card of two colours |
| `draftReasonManyColours` | `Three or more colours: only worth it if your deck can cast all of them.` | text | text | `lib/draftReasons.ts` | #5848 §3: a rating reason for a card of three or more colours |
| `draftReasonInHouse` | `No 17Lands win rate for this card yet, so this rating is C2's own, worked out from its text.` | text | text | `lib/draftReasons.ts` | #5848 §3: a rating reason for a card with no 17Lands data |
| `draftStatsBasics` | `17 basics by pips: <list>` (starts with `17 basics by pips: `) | text | text | `lib/components/draft/DraftColours.svelte` | #5848 §6: the lands a 17-land deck wants, split by coloured mana symbols |
| `draftStatsCards` | `<n> card(s)` (contains `card`) | text | text | `lib/components/draft/DraftColours.svelte` | #5848 §6: a colour's number of cards in Main |
| `draftStatsCreatureNote` | `Most limited decks want 15–17 creatures; you have <n>.` (starts with `Most limited decks want`) | text | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: shown below 13 creatures in Main |
| `draftStatsAverageMv` | `average mana value <n>` (starts with `average mana value `) | text | text | `lib/components/draft/DraftCurve.svelte` | #5848 §6: the curve's average mana value, lands left out |
| `draftStatsAverageSize` | `average <power>/<toughness>` (starts with `average `) | text | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: the creatures' average power and toughness |
| `draftStatsMainSide` | `Main <n> · Sideboard <n>` (starts with `Main `) | text | text | `lib/components/draft/DraftStatsOverlay.svelte` | #5848 §6: the overlay header's counts of cards in Main and in the Sideboard |
| `draftRatingHeading` | `Rating <value> (<grade>)` (starts with `Rating `) | heading | text | `lib/draftReasons.ts` | #5848 §3: the box under the large preview: the card's rating and, for 17Lands, its grade |
| `draftReasonWinRate` | `Wins <rate>% of games when drawn, <+/-n> against this set's average.` (contains `of games when drawn`) | text | text | `lib/draftReasons.ts` | #5848 §3: a rating reason from the card's win rate when drawn against the set's |
| `draftReasonWinRateOnly` | `Wins <rate>% of games when drawn.` (contains `of games when drawn`) | text | text | `lib/draftReasons.ts` | #5848 §3: a rating reason when the set's average is not known |
| `draftFooterWinRate` | `GIH WR <rate>%` (starts with `GIH WR `) | text | text | `lib/draftReasons.ts` | #5848 §3: the preview box's footer: the 17Lands win rate when in hand |
| `draftFooterManaValue` | `Mana value <n>` (starts with `Mana value `) | text | text | `lib/draftReasons.ts` | #5848 §3: the preview box's footer: the card's mana value |
| `draftFooterSource` | `Source: 17Lands, <date> | Source: C2's own rating` (starts with `Source: `) | text | text | `lib/draftReasons.ts` | #5848 §3: the preview box's footer: where the rating comes from |
| `draftStatsStripName` | `colours and curve of your main` | region | aria | `lib/components/draft/DraftStatsStrip.svelte` | #5848 §6: the compact colours and mana curve of Main, always in view under the picks and across the top of Deck view and the deckbuilding screen |
| `draftUseSuggestion` | `Use the suggested lands` | button | text | `lib/components/draft/DraftBuild.svelte` | the deckbuilding screen's button that sets the basic land steppers to the land-count suggestion |
| `draftSubmitDeck` | `Submit deck` | button | text | `lib/components/draft/DraftBuild.svelte` | the deckbuilding screen's primary: sends draft_deck; disabled below the 40-card minimum |
| `draftMatchLength` | `Matches` | radiogroup | text | `lib/components/draft/DraftCreate.svelte` | the create form's choice of the draft's match length: best of one (the default) or best of three |
| `draftBuildTime` | `Deck building` | radiogroup | text | `lib/components/draft/DraftCreate.svelte` | the create form's choice of how deck building after the last pick runs (#5700): on a timer (the default) or untimed |
| `draftBuildTimed` | `Timed` | radio | text | `lib/components/draft/DraftCreate.svelte` | the create form's deck building radio for a timer: when it ends, a deck is built for anyone who has not submitted one |
| `draftBuildUntimed` | `Untimed` | radio | text | `lib/components/draft/DraftCreate.svelte` | the create form's deck building radio for no timer: the rounds begin when every person has submitted a deck |
| `draftBuildMinutes` | `Minutes to build` | combobox | text | `lib/components/draft/DraftCreate.svelte` | the create form's length of the deck building timer, 2 to 30 minutes, shown while deck building is timed |
| `draftRound` | `Round <n> of <m>` (starts with `Round `) | heading | text | `lib/components/draft/DraftRounds.svelte` | the rounds screen's headline while a round is in play |
| `draftPlayMatch` | `Play your match` | button | text | `lib/components/draft/DraftRounds.svelte` | the rounds screen's primary: POST /draft/{id}/match, then the limited table the match is played at |
| `draftRecords` | `Win-loss table` | heading | text | `lib/components/draft/DraftRounds.svelte` | the rounds screen's table of every seat's wins and losses; the draft's only standings |
| `draftBackToDraft` | `Back to the draft` | button | text | `routes/Game.svelte` | the way out of a draft match's table: the game-over corner button and the leave control go to the draft, not the lobby |
| `myDrafts` | `My drafts` | link | text | `routes/MyDrafts.svelte`<br>`lib/components/draft/DraftCreate.svelte`<br>`lib/components/draft/DraftRounds.svelte` | a signed-in person's finished drafts at #/drafts: the page's title, and the link to it from the draft pages |
| `myCubes` | `My cubes` | link | text | `routes/MyCubes.svelte`<br>`lib/components/draft/DraftCreate.svelte` | a signed-in person's saved cubes at #/cubes: the page's title, and the link to it from the create-draft form |
| `cubeNew` | `Add a cube` | heading | text | `routes/MyCubes.svelte` | the My cubes page's form for a new cube: a name, a pasted list or a deck link, and the singleton box |
| `cubeNameField` | `Cube name` | textbox | text | `routes/MyCubes.svelte` | the new-cube form's name; with a deck link it may be left empty and the deck's own name is used |
| `cubeListField` | `Card list` | textbox | text | `routes/MyCubes.svelte` | the new-cube form's pasted list, one card a line, and the same field when a saved cube's list is edited |
| `cubeLinkField` | `Deck link` | textbox | text | `routes/MyCubes.svelte` | the new-cube form's link to a list on a supported deck site, in place of a pasted list |
| `cubeSingleton` | `Singleton: one copy of each card` | checkbox | text | `routes/MyCubes.svelte` | a cube's singleton setting, on by default: off, the list may repeat a card; basic lands are never limited |
| `cubeSave` | `Save cube` | button | text | `routes/MyCubes.svelte` | the new-cube form's primary: POST /me/cubes, then the cube appears in the list with its check |
| `cubeCheck` | `Check cube` | button | text | `routes/MyCubes.svelte` | a saved cube's check: GET /me/cubes/{id}, then the cards that block it are named under the cube |
| `cubeDropBlockers` | `Drop the cards that are not ready` | button | text | `routes/MyCubes.svelte` | under a checked cube with cards that are unknown or not fully built: saves the list without them (PUT /me/cubes/{id}) |
| `cubeEditList` | `Edit list` | button | text | `routes/MyCubes.svelte` | under a checked cube: opens its list in a text field to change and save |
| `cubeSaveList` | `Save list` | button | text | `routes/MyCubes.svelte` | saves an edited cube list (PUT /me/cubes/{id}) and shows the new check |
| `cubeDelete` | `Delete cube` | button | text | `routes/MyCubes.svelte` | a saved cube's delete; it asks once before DELETE /me/cubes/{id} |
| `cubeDeleteConfirm` | `Delete it for good` | button | text | `routes/MyCubes.svelte` | the second step of deleting a cube |
| `cubeDraft` | `Draft this cube` | link | text | `routes/MyCubes.svelte` | a ready cube's link to the create-draft form with that cube chosen (#/draft?cube=<id>) |
| `draftSource` | `What to draft` | radiogroup | text | `lib/components/draft/DraftCreate.svelte` | the create form's choice between a set's packs and one of the caller's cubes; signed-in people only |
| `draftSourceSet` | `A set` | radio | text | `lib/components/draft/DraftCreate.svelte` | the create form's source: packs of one draftable set |
| `draftSourceCube` | `One of my cubes` | radio | text | `lib/components/draft/DraftCreate.svelte` | the create form's source: packs cut from a saved cube |
| `draftCubeField` | `Cube to draft` | combobox | text | `lib/components/draft/DraftCreate.svelte` | the create form's cube picker: the caller's cubes, the ones that cannot be drafted disabled with the reason |
| `draftPackSize` | `Cards in a pack` | combobox | text | `lib/components/draft/DraftCreate.svelte` | the create form's pack size for a cube draft, 9 to 20, 15 by default; a set's packs have their own size |
| `homeDraftCard` | `Draft a set` | heading | text | `routes/Lobby.svelte` | the signed-in Home's start card for a booster draft, beside Practice game and Bring a deck; opens #/draft |
| `draftGone` | `This draft is gone` | heading | text | `routes/Draft.svelte`<br>`lib/components/draft/DraftJoin.svelte`<br>`lib/components/draft/DraftRoom.svelte` | a draft that closed, or a seat that is no longer the viewer's: a plain message and the way to a new draft |
| `draftNewDraft` | `Start another draft` | link | text | `routes/Draft.svelte`<br>`lib/components/draft/DraftJoin.svelte`<br>`lib/components/draft/DraftRoom.svelte` | the link to the create form from a finished or closed draft |
| `draftGroupWhite` | `White` | heading | text | `lib/draft.ts` | a drafted pool's group of white cards |
| `draftGroupBlue` | `Blue` | heading | text | `lib/draft.ts` | a drafted pool's group of blue cards |
| `draftGroupBlack` | `Black` | heading | text | `lib/draft.ts` | a drafted pool's group of black cards |
| `draftGroupRed` | `Red` | heading | text | `lib/draft.ts` | a drafted pool's group of red cards |
| `draftGroupGreen` | `Green` | heading | text | `lib/draft.ts` | a drafted pool's group of green cards |
| `draftGroupMulticolour` | `Multicolour` | heading | text | `lib/draft.ts` | a drafted pool's group of cards of two or more colours |
| `draftGroupColourless` | `Colourless` | heading | text | `lib/draft.ts` | a drafted pool's group of colourless cards that are not lands |
| `draftGroupLands` | `Lands` | heading | text | `lib/draft.ts` | a drafted pool's lands, kept apart from the colours |
