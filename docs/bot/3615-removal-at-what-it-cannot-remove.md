# Removal at what it cannot remove (#3615, S75)

The wire says that a spell removes (`answers: ["remove"]`), not how, so
`cardTargetValue` prices every opposing permanent an instant or a
sorcery points at as removed. With `Config.PriceWastedTargets`
(`wasted_targets.go`) two picks of a clause that declares nothing for
them are read as removing nothing, or nothing more:

- an **indestructible** permanent keeps a quarter of its removal price,
  because most removal destroys and destroy does nothing to it (CR
  702.12b). The spell prefers a target it can remove, and an exile is
  still cast at a big indestructible creature when nothing else is worth
  it. Before it, Krosan Grip, Feed the Swarm and Withering Torment went
  at Purphoros, God of the Forge;
- a **second pick of the same permanent or spell** (Mystic Confluence's
  three modes each returning one creature) is worth nothing, since the
  first takes it (CR 608.2b).

When every pick is one of these, or any pick repeats, the cast also loses
the mana-value proxy that stands for what an undeclared spell does: a
modal cast that names a mode with a declared purpose (Confluence's draw)
gets no proxy, so the repeat would otherwise outbid it. A declared
damage pick is priced by whether it kills (`damageKills` already reads
indestructible). `heuristic-nowastedtargets` turns it off in the arena;
`BaselineConfig` leaves it off.

`Config.EmptyEdictBullets` (data35, `edict_bullets.go`) adds a third:
a modal cast's edict bullet ("Target player sacrifices an enchantment of
their choice.", read off the bullet's label) at a player who controls no
permanent of that kind is worth nothing. Dromoka's Command's sacrifice
at a player with no enchantment had beaten its +1/+1 counter on the
bot's own fighter. The kind is a card type, "permanent" or "nonland
permanent", with "nontoken", "attacking" and "or" read too; a bullet the
reader does not understand keeps its price. `heuristic-emptyedicts`
turns it off.

A modal bullet that helps the player it picks is not damage at that
player (#7451). With `Config.PlayerBulletHelpsPick`
(`player_bullets.go`) a chosen mode's player pick whose clause is
declared `Beneficial`, or whose bullet reads "Target player gains N
life" (or X, where X is the greatest power among creatures they
control), is priced by the life it gives: at the bot, `Weights.Life` a
point; at another player, the same as a cost. A `Beneficial` pick the
reader cannot count is worth nothing at the bot and the damage price as
a cost at an opponent. Inscription of Abundance's life at an opponent
had priced as damage at them (+1.80 for a seat with no creature, over
Brainstorm); it now prices −0.36, and its clause declares `Beneficial`.
`heuristic-playerbulletdamage` seats the switch off.

A modal bullet that grows a creature is not removal either (#7347). With
`Config.CounterBulletIsGift` (`counter_bullets.go`) a chosen mode whose
bullet reads "Put a +1/+1 counter (or N +1/+1 counters) on target
creature" and declares nothing is priced by what the counters add to the
picked creature's body: a gain at the bot's own creature (times its
counter doublers), the same amount as a loss at another player's, and its
removal price is taken back. Dromoka's Command's counter on an opponent's
Twinblade Assassins had priced as removing the Assassins (+9.35 with the
sacrifice against +2.20 on the bot's own Undercover Crocodelf); it now
goes on the Crocodelf. `heuristic-counterbulletflat` seats the switch off.

With `Config.HelpfulCastSparesOpponents` (`helpful_cast_pick.go`, #7713,
judged52) a spell's pick of another player's creature through a statement
whose answers only help it (`pump` or `survive`, with `protect`, `prevent`,
`combat_grant` or `animate` beside them, and no `remove`) is priced as a
gift, below passing, the way a Beneficial trigger's pick is, and its removal
price is taken back. A cast whose every pick is another player's permanent,
that way or through a buff Aura (`Purpose.Aura` `benefit`), is credited none
of the card's own value. Presumed Dead had gone at an opponent's creature in
24 of its 24 casts in judged52's games (Radiant Essence at +5.87, the bot's
own Savanti at +0.40), and Gigantiform went on an opponent's Delighted
Halfling when the bot had no creature (+1.11 over Mind Stone).
`heuristic-without:HelpfulCastSparesOpponents` seats the switch off.

Neither gift took back the attacker-removal credit (#7973). With
`Config.GiftPicksSaveNothing` (`gift_attacker_save.go`) the lethal-attack
credit `CreditAttackerRemoval` (#7089) gives a pick of an attacker is taken
back for each pick that only helps an opponent's creature: a +1/+1 counter
bullet, a helpful statement's pick, or a pick in a clause the card declares
`Beneficial`. What the cast's other picks save is kept. In data74 (seed
7407302, turn 6) the bot, at 12 life with no creature and 13 coming,
put Inscription of Abundance's two +1/+1 counters on the attacking Hakbal
at +17.54: the counter bullet's gift had taken back the removal price, but
the plain pick still counted as stopping Hakbal's 7 damage. Inscription of
Abundance's, Jund Charm's and Quandrix Command's counters bullets now
declare `Beneficial`. `heuristic-without:GiftPicksSaveNothing` seats the
switch off. [Measurement](../bot-measurements/7973-a-gift-pick-stops-no-attacker.md).

With `Config.ChosenTypeKeepsMost` (`chosen_type_keep.go`, #7756,
judged54) the creature type the bot names for its own sweep that spares
the chosen type (Kindred Dominance, Kindred Judgment, Crippling Fear,
Raise the Palisade: `Sweep.SparesChosenType`, declared beside `Partial`)
is the one that keeps the most. Each of the bot's own creatures of that
type counts at what losing it would cost, and each opponent's at minus its
value, both weighted by the share the sweep would otherwise take. Before
it, no reader priced the `choose_creature_type` prompt: the first offered
type (the bot's most common) was named, and seed 7854601's Kindred Dominance
kept two Ornithopters and destroyed Yuriko, the bot's commander, where
Ninja keeps Yuriko and spares nothing else. A sweep that hits the chosen
type (Extinction) does not declare the field and keeps the first answer
(#7757). `heuristic-without:ChosenTypeKeepsMost` seats the switch off
([measurement](../bot-measurements/7756-kindred-dominances-creature-type.md)).

With `Config.PriceVoteSweeps` (`vote_sweep.go`, #7777) a sweep the votes
decide (Mob Verdict: `Sweep.ByVote`, declared beside `OpponentsOnly` and
`Partial`) is priced by the votes it expects. The caster's vote goes to any
opponent alike, and each opponent votes for another opponent alike (with one
opponent left, that opponent can only vote for the caster, who draws). Each
opponent's chance of each number of votes weighs one more 2-damage strike on
their creatures (the sweep price, up to three strikes) and the damage to the
player at `DamageToOpponent`, with `LethalBonus` for the chance it kills.
Before it Mob Verdict declared nothing and was cast in about 3 of 150
windows; declared as a `Partial` sweep alone it was not cast more often.
`heuristic-without:PriceVoteSweeps` prices it as any other `Partial` sweep
([measurement](../bot-measurements/7777-mob-verdict-votes.md)).

Three readings narrow it (#7088, #7086, S75). With
`Config.ExileIgnoresIndestructible` a cast whose purpose (card, modes or
kicker) declares `RemovesByExile` keeps the whole price at an
indestructible permanent: Anguished Unmaking at Purphoros removes it,
where Withering Torment does not. `Config.BounceIgnoresIndestructible`
does the same for a cast that declares `RemovesByBounce` (Into the
Roil, Repulse), kept apart from `RemovesByExile` so the bot does not sacrifice its
own target in response to a bounce that only returns it to hand;
`heuristic-nobounceindestructible` turns it off. Every catalog card
that returns a target an opponent may control to its owner's hand
declares it where it does so, on the card, a mode, or an activated or
triggered row; `TestBouncesDeclareRemovesByBounce` (`cards/coverage`)
fails for one that doesn't and isn't listed there as an exception
(#9477).
`Config.BounceModesIgnoreIndestructible` reads it on a chosen mode: the
bounce bullet of a modal spell (Cryptic Command, Mystic Confluence,
Crosis's Charm, …) declares it on the mode, so that pick keeps its
price at an indestructible permanent while the card's destroy bullets
still take the discount. A mode that declares only how it removes still
reads as bare for `Config.BareModesRemove`; `heuristic-nobouncemodes`
turns it off. Eldrazi Confluence's +3/-3 mode
declares a harm until end of turn (a harm may add power when it also
takes toughness), and with `Config.StackShrinkPicks`
(`stacked_shrinks.go`) the toughness several picks of one move take from
one opposing creature adds up: the creature is priced once, as removed
when the sum kills it (three -3s on a 7/8), and a spread that kills
nothing is worth nothing. Its flicker mode declares `Flickers`, and with
`Config.PriceFlickers` (`flicker_picks.go`) an opposing pick is removal
only on a token, which can't come back (CR 111.7); any other comes back
at once (CR 400.7) and is worth nothing. `heuristic-noexileindestructible`,
`heuristic-nostackshrinks` and `heuristic-noflickers` turn them off, and
`heuristic-noremovalpicks` all three.

A destroy pick is worth what its controller pays to keep the creature
(`Config.DestroySeesKeptPicks`, `destroy_kept_picks.go`, #8222). bot120's
audit had four destroys aimed at Yahenni, Undying Partisan, whose
"Sacrifice another creature: Yahenni gains indestructible" costs no
mana, and each was answered with a sacrifice. The bot already read those
saves when it blocks (`killSaveCap`) and when it sweeps
(`freeSaveShare`). Now a plain pick at an opposing creature, of a cast
that declares no exile or bounce, keeps at most three things. One is the
cheapest free save (`freeSaveCost`, the block's two reads: a `survive`
row with a `Saves` class on another permanent for no mana, or the
creature's own free row and its cheapest fodder). Another is
`IndestructibleShare` for a creature that returns by itself
(`returnsByItself`, Bloodghast). The last is its price less what it
comes back as, for one that returns as a noncreature
(`returnsAsNoncreature`, Enduring Curiosity). An exile keeps the whole
price, so Path to Exile goes where Terminate would be wasted.
`heuristic-without:DestroySeesKeptPicks` turns it off, and
`BaselineConfig` leaves it off
([measurement](../bot-measurements/8222-a-destroy-sees-what-its-pick-keeps.md)).

With `Config.PriceStackRemoval` (`stack_doom.go`), the removal already
on the stack that `PriceStackDoom` reads includes an instant or a
sorcery that declares `remove` and declares nothing else for its pick:
Doom Blade, Anguished Unmaking, Beast Within. Before it only declared
damage and exiles counted, and the bot cast three removal spells at one
creature, each while the one before was still on the stack. An
indestructible pick is not counted removed. `heuristic-nostackremoval`
turns it off; `BaselineConfig` leaves it off.

With `Config.PriceOwnRemoval` (`own_removal.go`, #6566), an instant's or
a sorcery's pick of the bot's own permanent is priced at what losing it
costs, as a `Harmful` clause's is, when the pick's statement declares
`remove` and none of `protect`, `survive`, `pump`, `prevent`,
`combat_grant` or `animate`, and its clause declares nothing else for
the pick. Before, every pick of its own was the flat `OwnPermanentTarget`
(+0.40, a presumed pump), so with no opposing creature on the table Go
for the Throat destroyed the bot's own Consecrated Sphinx rather than
wait. `heuristic-noownremoval` turns it off; `BaselineConfig` leaves it
off.

With `Config.BareModesRemove` (`own_removal.go`, #6849), a chosen mode
that declares no purpose of its own is read with the card's purpose when
`PriceOwnRemoval` asks whether its pick of the bot's own permanent
removes it. Abrade declares `remove` on the card and a purpose only on
its damage mode, so its "Destroy target artifact." mode at the bot's own
Sol Ring read as a pump (+0.40) and was cast twice in round 12. A bullet
whose label aims at "you control" (a charm's counter or protection mode)
keeps the flat price. `heuristic-baremodes` turns it off;
`BaselineConfig` leaves it off.

With `Config.BeneficialClauseKeeps` (`beneficial_clause.go`, #7818), a
pick in a cast's clause that the card declares `Beneficial` is left out
of `PriceOwnRemoval`'s reading. Ruinous Intrusion declares `remove` for
its exile, and its "put X +1/+1 counters on target creature you control"
clause was read with it. Each own pick counted as exiling that creature,
so its commander Pantlaza was priced at −2.25 and the counters went on a
0/2 Hornet Nest (judged57). The clause now declares `Beneficial`.
`heuristic-without:BeneficialClauseKeeps` turns it off; `BaselineConfig`
leaves it off.

With `Config.TokenRemovalShare` (`token_removal.go`, #6568, 0.5), a
spell that declares `remove` and has one pick, an opposing token its
clause declares nothing else for, keeps half its removal price. A body
priced a 1/1 flying Thopter token at 3.79 against 3.60 for Veyran, the
opposing commander, and Mortify went at the Thopter; at half, the
commander comes first, and a token is still the target when nothing
else is worth more. A spell with several picks, or a declared damage
pick, is priced as before. `heuristic-notokenremoval` sets the share to
1; `BaselineConfig` leaves it at 1.

With `Config.PriceBeneficialPicks` (`beneficial_pick.go`), a trigger's
`pick_target` whose clause is declared `Beneficial` (the wire's
`pick_target.beneficial`, [protocol.md](../protocol.md)) goes to the bot's
own permanent, its best creature first, and an opponent's is priced
below nothing. Bristly Bill, Spine Sower, Duskshell Crawler and Ivy Lane
Denizen declare it: their +1/+1 counter went on an opponent's Reveillark
or Kokusho, because a pick that says nothing was priced as removal. A
beneficial trigger can feed itself (Ivy Lane Denizen and Scurry Oak make
a Squirrel per counter), so the policy remembers how often each source
gave its pick to each target this turn, and after two the target ranks
below every other permanent of the bot's own. `heuristic-nobeneficialpicks`
turns it off; `BaselineConfig` leaves it off.

With `Config.StopOptionalLoops` (`optional_loop.go`, #6992), the bot ends
an optional loop that only it can stop. Ondu Spiritdancer under Secret
Arcade is an enchantment. Each token copy it makes triggers on its own
entry with a fresh "once each turn", so a seat that always answers the
`trigger_prompt` yes never finishes the turn. The precon table at seed
28507 made 58 copies in one step and ran out the 30-minute wall. CR
104.4b says such a loop is not a draw. The engine's breaker never sees
it, because each iteration is a new source and an answered prompt
(ADR 0055). So the policy counts its own yes answers this turn by the
prompt's words. After 25 (the engine's `DefaultLoopThreshold`) it
declines that prompt until the turn ends. `BaselineConfig` leaves it off.

The same switch ends a loop that runs on the bot's "no" (#9254,
`tap_offer_loop.go`). With a Charismatic Conqueror on each side, a declined
tap makes a Vampire, and the Vampire has the other Conqueror ask its own
controller. After 25 declines in a turn of one opponent's offers from cards
of one name, the bot taps what it is asked about, which makes no token. The
cap covers the bot's own answers only.

With `Config.StopTargetLoops` (`target_loop.go`, #7392), the bot also
ends a loop that runs through a mandatory trigger's target pick. A token
copy of an opponent's Venser, Fervent Forger (Stolen Identity, Sakashima
the Impostor) has Venser's enter trigger, and its "create two tokens that
are copies of target permanent an opponent controls" offers that same
opposing Venser again. Each pick makes two more triggers, and the cube
deal 1042215 ran out the 10-minute wall in both seatings. There is no
"yes" here for `StopOptionalLoops` to count. So the policy counts its own
picks of each target this turn by the prompt's words and the target's ID.
After 25 picks, that target is priced below every other target the prompt
offers. `heuristic-targetloops` turns it off; `BaselineConfig` leaves it off.

A trigger's "up to one target" prompt lists each candidate and, last, an
answer with no target (#7651). It is marked always legal, so it is also what a
seat falls back on after three refusals. Until then the list held only the
candidates, and the bot had to pick one even when each pick hurt it. With
`Config.DeclineUpToPicks` (`decline_up_to.go`), the no-target answer is worth
nothing, so it is taken only when every candidate is priced below nothing: its
own creature under a clause declared Harmful, an opponent's under one declared
Beneficial, a fight it loses, a target past the loop cap above. A clause that
no reader knows prices the bot's own permanent at `OwnPermanentTarget`, above
nothing, so that pick is still made, a harmful one included (Werefox
Bodyguard's exile when only the bot's own creature is legal). A pick priced at
exactly nothing is made too. `heuristic-without:DeclineUpToPicks` never takes
the no-target answer; `BaselineConfig` leaves it off.

With `Config.PriceDestroyIndestructible` (`destroy_targets.go`, #6699), a
`pick_target` of the bot's own trigger, or an activated row's target,
whose label only destroys (`destroy target …`, with no exile, return,
damage or sacrifice in it) prices an opposing indestructible permanent at
nothing (CR 702.12b) and a permanent of the bot's own at what losing it
costs. Acidic Slime and Loran of the Third Path had aimed their destroy at
Purphoros, God of the Forge, over a Sol Ring. A cast keeps
`PriceWastedTargets`' quarter, since its view does not say what the spell
does. `heuristic-nodestroyindestructible` turns it off; `BaselineConfig`
leaves it off. With `Config.DestroyAnotherOnly` (#3615 judged23), a label
that reads `destroy another target …` counts as a destroy too: Noxious
Gearhulk's enters trigger had gone to Heliod, Sun-Crowned, which it cannot
destroy, and its life is gained only "if a creature is destroyed this
way". `heuristic-destroyanotherflat` turns that reading off;
`BaselineConfig` leaves it off.

With `Config.DestroyLabelSkipsCost` (`destroy_targets.go`, #3615
judged42), the destroy-only reading above skips a row's cost, the text
before the first ": ". A cost that sacrifices, taps or exiles is paid by
the bot, not done to the pick, so it no longer keeps an indestructible
pick priced as removal. Seal of Cleansing's "Sacrifice this enchantment:
Destroy target artifact or enchantment." had gone at an indestructible
Thassa, God of the Sea at +10.84, giving up the Seal for nothing.
`heuristic-destroyreadscost` turns it off; `BaselineConfig` leaves it off.

Omo, Queen of Vesuva's two everything-counter clauses and the shared
partner-with tutor's "target player" (Ukkima, Cazur and every other
"Partner with" card) are declared `Beneficial` (#7098), so the bot puts
the counters on its own land and creature and tutors its own partner.
With `Config.BeneficialLandsSkipCreatures` (`beneficial_pick.go`), a
Beneficial pick whose clause picks a land and no creature ranks a land
that is also a creature (Forest Dryad) below the bot's other lands: the
counter is lost with the creature. `heuristic-landpickcreatures` turns
it off; `BaselineConfig` leaves it off.

With `Config.DeathGrantOnCheapest` (`death_grant_pick.go`, #8192), a
pick among the bot's own creatures that grants a "when this creature dies"
payoff goes to the creature cheapest to lose. #6895's `own_pick_gain.go`
prices a helping grant by the host's body, which suits a pump and is
backwards for a payoff its death cashes: Clavileño's Demon grant went on
the commander over Viscera Seer, which can sacrifice itself
(`judged-516c6d6a-538-s3`, and judged24's `judged-29098c95-1339-s2`). The
gain is now what losing the host costs (`sacrificeLoss`, the commander's
tax included) taken from a fixed ceiling, and halved for a host none of the
bot's own sacrifice outlets lists in its `sacrifice_options`. So Master of
Dark Rites' "Sacrifice another creature" sends the grant to the Vampire
token, not to Master (`judged-b6ea36f1-977-s3`). The wording read is the
row's "gains a dies trigger" or a quoted "when this creature dies" grant
that draws or creates. `heuristic-without:DeathGrantOnCheapest` turns it
off; `BaselineConfig` leaves it off.

With `Config.BeneficialSkipsHeldCounters` (`held_counter_pick.go`,
#7536), a Beneficial pick that adds a counter the pick already has the
effect of ranks that permanent below the bot's other legal ones, still
above an opponent's: a second everything counter (one makes a land every
land type and a creature every creature type), or a keyword counter on a
creature that already has the keyword (ADR 0101). Before it the first
land offered won the tie, and data54 saw 34 of 52 of Omo's land picks go
to a land already marked, an Island reaching six counters beside unmarked
lands. `heuristic-heldcounterblind` turns it off; `BaselineConfig` leaves
it off.

With `Config.PowerUnlockPicks` (`power_unlock.go`, #7380), a trigger of
the bot's own that puts a +1/+1 counter on its pick and then checks for
a creature with power N or greater declares N on its row
(`Purpose.UnlocksAtPower`, `unlocks_at_power`: Fight Rigging's 7, whose
check lets its controller play the hidden card free). When no creature
of the bot's has that power yet and a pick on offer reaches it with the
counter, a pick that reaches it is worth one card (`Weights.Hand`) and
one that does not is worth nothing. Before it the pick had no price of
its own. On dsc-jump-scare's round 6 (`judged-2f651eeb-987-s0`) the
counter went on Zimone, 4/4 to 5/5, beside a 6/6 Fear of Sleep
Paralysis that the counter takes to 7. `heuristic-powerunlockflat` turns
it off; `BaselineConfig` leaves it off.

With `Config.StunSkipsStunned` (`stun_picks.go`, #7099), a trigger of
the bot's own whose label only taps or stuns its pick (Fear of Sleep
Paralysis's eerie trigger) prices an opposing creature already tapped
with a stun counter at nothing: it will not untap anyway (CR 122.1d).
Under a stun lock of the bot's own (Fear's "Stun counters can't be
removed from permanents your opponents control", read from its static
row), a stun keeps its pick tapped for good, so an opposing creature is
priced at its removal price with no commander discount: a locked
commander stays on the battlefield instead of going home.
`heuristic-restun` turns it off; `BaselineConfig` leaves it off.
With `Config.StunSparesOwn` (#7592), a stun on the bot's own creature
is a loss of half its value: it is tapped and misses its next untap, and
the lock never keeps it there. With every opposing creature already
stunned the pick is one of those, where the stun does nothing, and with
only its own creatures to pick the bot names no target
(`Config.DeclineUpToPicks`, #7651); before, the own creature took
the plain target price, +0.40, and data55's 7700200 stunned its own
commander. `heuristic-without:StunSparesOwn` turns it off;
`BaselineConfig` leaves it off.

With `Config.FaceDownWard` (`ward_targets.go`, #7099), the unpaid-ward
test of `Config.PriceUnpaidWard` (#6896) reads the ward {2} a face-down
disguised or cloaked permanent has (CR 702.168a, CR 701.58a). The view
shows a face-down permanent with no abilities, so Fear of Sleep
Paralysis's stun went at a cloaked 2/2 with every land tapped, and ward
countered it. A manifested permanent has no ward.
`heuristic-blindfacedownward` turns it off; `BaselineConfig` leaves it
off.

With `Config.PriceCopyRetargets` (`copy_retarget.go`, #7099), the bot's
pick of a new target for a copy of a spell ("Choose new … for the copy
(or re-pick the same)": storm, Tempt with Mayhem, Twincast) is priced by
what the copied spell declares it does. When it removes, exiles or deals
damage, the bot's own permanent is priced at what losing it costs; an
opposing creature or planeswalker the copy damages is worth its removal
price only where the damage already on the stack plus the copy's kills
it; and an opponent is priced at the copy's damage (`giftsValue`), not
the flat price of a burn spell of unknown size. A Tempt with Mayhem copy
of Reality Shift had re-picked the bot's own Atraxa, and a Grapeshot copy
had gone at a 3/4 it could not kill over a 2-loyalty Kiora.
`heuristic-nocopyretargets` turns it off; `BaselineConfig` leaves it off.

With `Config.PriceCombatDoom` (`combat_doom.go`, #7099), a removal or
damage pick at an opposing creature that this combat's damage still to
come already kills is priced at nothing, as `PriceStackDoom` does for the
stack. The damage is the bot's blockers' on an attacker, or the bot's
attacker's on its only blocker. In the first-strike damage step only a
double striker or a creature without first strike deals any more (CR
510.4); earlier, a dealer the doomed creature's first strike could kill
first is left out. Boros Reckoner's trigger had put its damage on a
Kellogg that Ainok Survivalist's regular damage was about to kill, over
the Olivia attacking it unblocked. `heuristic-nocombatdoom` turns it off;
`BaselineConfig` leaves it off. With `Config.CombatDoomFreesAttackers`
(`combatDoomedAtNothing`, #6767), a doomed blocker of the bot's attacker
whose removal still changes the combat is priced as before: one whose
blockers kill the attacker with it and not without it (a deathtouch
blocker), or one whose removal puts a trampler's lethal damage through
(CR 702.19e). Without it the bot let its 4/4 trade with a 1/2 deathtouch
blocker it held Mortify for. `heuristic-doomblockers` turns it off.

With `Config.PriceSagaChapters` (`saga_chapters.go`, #6719), removal at
an opposing noncreature Saga is priced at the share of its chapters still
to come: a chapter whose lore counter is on it has already triggered, and
the Saga goes after its last (CR 704.5s). Loran of the Third Path's
destroy had taken The Mending of Dominaria at lore 1 of 3 over an
opponent's Guardian Project. A Saga creature and a Saga that transforms
keep their whole price. `heuristic-wholesagas` turns it off;
`BaselineConfig` leaves it off.

With `Config.PriceOpposingPayoffs` (`opposing_payoffs.go`, #7211), the
opposing yield also reads a triggered row that says what it pays but not
how often: a `creature_enter_payoff` (Purphoros, God of the Forge,
Impact Tremors, Witty Roastmaster) at `engineCreatureCastsPerTurn` firings
a turn, as a `creature_enters` row, and a `cast_payoff` (Guttersnipe,
Firebrand Archer, Y'shtola) at `engineCastsPerTurn` (1). One firing is
`landfallRowValue` of what it pays its controller, `DamageToOpponent` for
each point at each of that seat's opponents, weighed by
`opposingYieldShare` with the rest. Purphoros below its devotion had been
a 4-mana enchantment at 3.50, under a 2/3 pinger. `heuristic-nopayoffengines`
turns it off; `BaselineConfig` leaves it off.

With `Config.CommanderCapYield` (`commander_engine.go`, #7212), #2679's
cap on removal at an opposing commander, its tax and one turn of the
commander, counts that turn as its combat power plus one turn of what its
declared engine rows yield (`opposingYield` before `opposingYieldShare`,
over one of `engineTurns`). The cap still applies. Purphoros below its
devotion deals no combat damage, and a turn without it is a turn without
its 2 damage to each opponent per creature. In `judged-f50eed11-668-s1`
Bronzebeak Foragers had exiled a Brimstone Vandal over Purphoros; with
both switches it takes the God. A commander that declares no engine is
capped as before. A rule that lifted the cap whenever the owner's mana fell
short of the recast was tried and dropped: early in the game every owner
is short, and it spent Swords to Plowshares on a turn-3 Veyran
(`judged-152bdc18-352-s2`). `heuristic-commandercap` turns it off;
`BaselineConfig` leaves it off.

With `Config.PriceBeneficialRows` (#6715), the same price covers the
bot's own activations: a pick of an activated row's `Beneficial` clause
(`legal_targets.beneficial` on the row, or on a `zone_abilities` row
activated from the graveyard) that helps an opponent, their permanent or
the opponent themself, is priced below nothing. Qarsi Revenant's Renew
had put flying, deathtouch and lifelink on an opponent's Massacre Wurm,
and Fertilid had ramped an opponent; both now declare `Beneficial`, which
a player clause may since #6715. The flag also answers an `option_pick`
whose branches are one pump and one shrink of its `subject`
("+X/+X or -X/-X", Liliana of the Dark Realms' −3, `pump_sign.go`) by whose
creature the subject is. `heuristic-nobeneficialrows` turns both off;
`BaselineConfig` leaves them off.

With `Config.PriceTargetOutcomes` (`target_outcomes.go`, #6763), a
`pick_target` of the bot's own trigger whose row declares no target entry
is priced by what its label says happens to the pick, for five texts the
round-10 judged study found priced as removal:

- a **fight** ("it fights up to one target creature you don't control",
  CR 701.14a) is the kill when the bot's creature's power kills the pick,
  less the bot's creature when the pick's power kills it back: Apex
  Altisaur no longer fights a 21/21, and Voracious Hydra kills Veyran
  instead of chipping a 2/4;
- a plain **"N damage to any target"** (Raging Regisaur) is priced as if
  the row declared its damage, so a creature it does not kill is a chip;
- **"destroy …, Elephants for their controllers"** (Terastodon) gives the
  3/3 to the permanent's controller: an opponent's pick is the removal
  less the token, the bot's own land the token less the land;
- **"target land you control becomes a creature with haste"** (Druid
  Class) prefers an untapped land, which can attack this turn;
- **"exile target player's graveyard"** (Bojuka Bog) is worth what is in
  the graveyard, a creature card more, not the seat's threat.

With `Config.PriceFightPrompts` (`fight_prompt.go`, #6763), the bot's own
"you may have it fight <creature>" trigger prompt (Grothama,
All-Devouring's grant on every other creature) is answered by the same
fight price, the prompt's named creature read from its text: a fight that
only loses the bot's creature is declined. Valgavoth, attacking unblockably
in the air, no longer fights the 10/8 Grothama. With
`Config.PriceExileTokenCounter` (`mana_sink.go`), a graveyard exile that
declares `exile_counter_at` (Summoner's Sending, 4) adds the token's
+1/+1 counter to a pick of at least that mana value, so an opponent's
Grothama or Kykar goes before their two-drop. `heuristic-freefights` turns
both off; `BaselineConfig` leaves them off.

With `Config.EquipStaysOnAttacker` (`equip_reattach.go`, #7301), an
optional trigger that moves the bot's own Equipment onto a creature that
just entered (Sword of the Squeak's "you may attach this Equipment to that
creature"; Inventor's Goggles, Hero's Blade and Quintessential Katana ask
the same) is declined on the bot's own turn before attackers while the
Equipment is on its untapped creature that can attack, unless the
Equipment grants haste. The creature that entered cannot attack this
turn, so the move only shrinks the attacker: judged30 saw Sword of the
Squeak leave a hasty 10/9 Rose Room Treasurer for a summoning-sick
Squirrel token. After combat, or with a host that cannot attack, the yes
stands. `heuristic-equipfollowsentry` turns it off; `BaselineConfig`
leaves it off.

An activated row that gives its target "+X/+X or -X/-X" with X a count
of the bot's permanents (Liliana of the Dark Realms' −3, #6715) prices an
opposing creature as removal only when -X/-X kills it, so three Swamps no
longer read as an answer to a 25/23. The flag also gives declared damage at an opponent at or under
`DangerLife` the danger premium an undeclared pick gets in `targetsValue`,
so Niv-Mizzet's ping goes at the seat on 4 rather than the leader on 17.
`heuristic-notargetoutcomes` turns it off; `BaselineConfig` leaves it off.

With `Config.LifelinkTeamDrain` (`lifelink_drain.go`, #6919), a team
lifelink grant (Vito, Thorn of the Dusk Rose's `{3}{B}{B}`, a `team_pump`
of `lifelink` and no power) is priced once attackers are declared and
nothing is left to block, or after blocks, by the damage each attacker
it gives lifelink deals, blocked or not (CR 702.15b), as life at the
bot's life price; each `life_gain` row of the bot's with
`lose_life_that_much` (Vito's own trigger, Sanguine Bond) makes an
opponent lose that much again, and that loss counts toward a kill
beside the combat damage the seat takes, with `LethalBonus` when it
makes one. Before it, #6598's hold priced the grant by the power it adds,
which is none, and the bot passed it in every window.
`heuristic-nolifelinkdrain` turns it off; `BaselineConfig` leaves it off.

With `Config.PriceDrawPunishers` (`draw_punisher.go`, #6920), each card a
move draws for the bot costs the life its opponents' declared per-draw
punishers make it lose: every `opponent_draw` row with `drawer_loses_life`
on an opponent's permanent (Sheoldred, the Apocalypse's 2, #6626), and the
damage of one that hits any target (Orcish Bowmasters' 1, which its
controller may aim at the seat that drew), at the
bot's life price (`LifeCostValue`). It is charged on a draw spell or row
(`drawsValue`: Pull from Tomorrow's X, Divination, Read the Bones) and on a
payoff row's draw (`landfallRowValue`: Tatyova's landfall card), and a
draw whose life is all the bot has left is refused. A "you may draw"
prompt (Rhystic Study's offer, Solemn Simulacrum's death trigger) now says
how many cards its yes draws (`accept_draws`), and `may_draw.go` answers it
the same way: declined when the punisher's life is all the bot has, when
the library can't cover it (`Config.PriceLibraryClock`), or when the cards
under the clock's floor are worth less than the life; otherwise answered as
before. Nekusar, the Mindrazer's ping declares `drawer_loses_life` 1.
Orcish Bowmasters is not declared: its 1 damage goes to any target, not
necessarily the drawer. `heuristic-nodrawpunishers` turns it off;
`BaselineConfig` leaves it off.

With `Config.PriceDrawTax` (`draw_tax.go`, #7574, #3615 data56), a "you
may draw" whose source's triggered row declares that its yes makes the
chooser's spells cost {N} more this turn (`yes_spell_tax`: Academy
Loremaster's "draw an additional card? (Your spells cost {2} more this
turn.)", 2) fills the mana the bot can make now, plus a land drop, with
its hand's casts, worth most first, as `tax_before_main.go` does: once at
their printed costs and once with {N} more on each. When the casts lose more
than the cards the yes draws are worth (`Weights.Hand` each, less any the
cleanup step would discard), it declines; otherwise the prompt is answered as
before. `heuristic-without:PriceDrawTax` turns it off; `BaselineConfig`
leaves it off.

With `Config.PriceSacrificePunishers` (`sacrifice_punisher.go`, #7023),
each permanent a move sacrifices gets the bot the poison its opponents'
declared per-sacrifice punishers give: every `opponent_sacrifice` row
with `sacrificer_poison` on an opponent's permanent (Bloodroot
Apothecary's 2, for a noncreature token: `sacrificed_noncreature_token`).
It counts a row that sacrifices its own source (a Blood token's draw), the
permanents a cost names, a mana ability's sacrifice, and the Treasures a
payment cracks: the mana a move spends beyond the bot's untapped
repeatable sources, paid by its unpunished sacrifice sources first, since
the auto-tapper spends a self-sacrificing source last. The counters are
priced as `PoisonCostValue`, and a move that reaches ten is refused
(CR 704.5c). `heuristic-nosacpunishers` turns it off; `BaselineConfig`
leaves it off.

With `Config.PriceShrinkPicks` (`shrink_picks.go`, #6699), a Harmful
`pick_target` of the bot's own creature whose label puts -1/-1 counters
on it (Plague Belcher's "put two -1/-1 counters on target creature you
control") is priced by what the counters cost: the creature and its
declared engine when they kill it (CR 704.5f), else the power and
toughness they take. Before, the cheapest creature went, so the counters
killed Blood Artist and its drain. `heuristic-noshrinkpicks` turns it
off; `BaselineConfig` leaves it off.

With `Config.ShrinkPicksCreditDeaths` (`shrink_credit.go`, #7615) a creature
those counters kill is credited with its own "when this dies" row and with
the `death_payoff` rows the bot keeps, as a sacrifice of it is. Before, the
Belcher left Morbid Opportunist a -1/1 rather than kill Bloodghast under the
Opportunist and Syr Konrad. `BaselineConfig` leaves it off.

The land Auras whose triggered mana ability adds mana for the enchanted
land's controller (Wild Growth, Utopia Sprawl, Fertile Ground and the
rest) declare `Purpose{Aura: AuraBenefit}` since #6699, so a cast one goes
on the bot's own land; `TestLandAurasThatAddManaDeclareAuraBenefit`
holds the catalog to it. Since #6967 the "Enchant land" Auras that grant
the land an ability (Tarmogoyf Nest's "{1}{G}, {T}: Create a Tarmogoyf
token.", Squirrel Nest, Abundant Growth, the Genjus) declare it too, and
`TestLandAurasThatGrantAnAbilityDeclareAuraBenefit` holds them to it;
Lithoform Blight, which also strips the land's types, is left out.

With `Config.PriceTapPicks` (`tap_targets.go`, #6968), the pick of an
ability of the bot's own whose whole text taps its target (Drowner of
Hope's "Sacrifice an Eldrazi Scion: Tap target creature.") is priced by
what the tap stops, not as removal: on the bot's own turn before blocks,
the attack the tapped blocker no longer meets (`cantBlockValue`, as a
"can't block" is priced); on the creature's controller's turn before
attackers, a quarter of its removal price; nothing at a creature already
tapped, after combat, or on a third player's turn. A {T} ability is not
counted: its controller can use it in response. Before, Drowner of Hope
sacrificed a Scion to tap a Steelbane Hydra that was already tapped, at
+15.99. `heuristic-notappicks` turns it off; `BaselineConfig` leaves it
off.

With `Config.TapStopsAttackers` (`tap_stops.go`, #7319), a tapper's own
{T} (Giant Killer's "{1}{W}, {T}: Tap target creature.") is charged by
`TapKeepsBlockers` only for the attackers it would still have met: the
opposing creature its pick taps on that creature's controller's turn,
before attackers, is left out of both crack-backs `tapKeepExtra`
compares, since it attacks nobody this cycle. A tap-only pick of the
bot's own permanent is refused. Before, at 9 life with Goldspan Dragon
untapped at its controller's beginning of combat, the tap priced −2.69,
the 1/2 charged as the blocker for a flier it cannot block, and in the
leftover window Giant Killer tapped itself. `heuristic-tapkeepsattacker`
turns it off; `BaselineConfig` leaves it off.

With `Config.StationStopsWhenFull` (`station_full.go`, #7819), station
loses its payoff (`stationPowerPayoff` per point of the tapped
creature's power, #759) once the Spacecraft's charge counters reach its
highest station number. The view now carries that number as
`station_max` (`game.HighestStationNumber`). Before, Exploration
Broodship at 11 charge counters, past its 8+, tapped Evercoat Ursine
before combat at +0.50 for counters that unlock nothing (judged57).
`heuristic-without:StationStopsWhenFull` turns it off; `BaselineConfig`
leaves it off.

With `Config.PriceManaValueAnimate` (`mv_animate.go`, judged32), the
pick of an ability of the bot's own that makes "target noncreature
artifact [become] an artifact creature with power and toughness each
equal to its mana value" (Karn, the Great Creator's +1, Xenic
Poltergeist) is priced by what the change does, not as removal. An
opponent's artifact of mana value 0 (Everflowing Chalice, Silverbluff
Bridge, a Treasure) becomes a 0/0 and dies (CR 704.5f), so it keeps the
removal price. Any other opponent's artifact becomes their creature until
the bot's next turn, a body that can attack or block, so it is priced at
`manaValueAnimateGift` (0.1) below no pick. The bot's own picks keep the
ordinary price. Before, the +1 went at an opponent's Sol Ring (+2.22)
over the Chalice it kills (+1.70), and at an Arcane Signet over no
target. `heuristic-mvanimateflat` turns it off; `BaselineConfig` leaves
it off.

With `Config.ManaValueAnimateSparesOwn` (`mv_animate_own.go`, #7583,
judged50), the same change at the bot's own noncreature artifact of mana
value 0 is priced as that permanent lost, `manaValueAnimateOwnLoss`
(0.5) below no pick: it dies as a 0/0 just as an opponent's does
(CR 704.5f). Before, the bot's own pick kept the ordinary price, a bonus
over no pick, and Karn's +1 went at its own Treasure (+1.30) over the +1
with no target (+0.90), so the Treasure that paid for Alchemist's
Talent's level 3 died (`judged-d21cdc1a-1190-s3`). An own artifact of
mana value 1 or more keeps the ordinary price.
`heuristic-without:ManaValueAnimateSparesOwn` turns it off;
`BaselineConfig` leaves it off.

With `Config.PriceForcedAttacks` (`forced_attack.go`, #7041), a row that
declares `forces_opponents_attack` (Bident of Thassa's "{1}{U}, {T}:
Creatures your opponents control attack this turn if able") is priced by
when it does something. On the bot's own turn, once the active
opponent's attackers are declared, when that player has nothing that can
attack, or when those creatures' total power is at or over the bot's
life, it is priced below passing (`idleForcedAttack`). Before an
opponent's attack, each of that player's creatures that can attack and
has no vigilance is worth what a tap pick on it is then
(`tapAttackShare` of its removal price): it is still tapped on the bot's
turn, where it cannot block. Where each attacker goes is not modelled.
Before, the row kept the flat `ActivateBase` and was taken whenever mana
was spare, the bot's own turn included. `heuristic-noforcedattacks`
turns it off; `BaselineConfig` leaves it off.

With `Config.HoldForcedAttackMana` (`forced_attack_hold.go`, #7164), an
untapped permanent with such a row is one of `HoldUpMana`'s hold cards,
read from the declared purpose. Before, `holdCards` read the hand alone,
so the bot spent the row's mana on its own turn and never had it on an
opponent's. The hold is worth `forcedAttackChance` (0.75) of the first
opponent's forced attack, in turn order before the bot untaps, that
clears `InstantThreshold`, the bar of the window that takes it. That
attack is the tap share above of each creature that stayed home (one
tapped on the bot's turn attacked without being made to, and earns
nothing), plus the attackers the bot's untapped creatures kill without
dying, less the life the unblocked ones take. A net loss there counts at
the chance the attack comes at the bot: certain heads-up or when every
other player it could go at has more untapped creatures than the bot,
else an even share. A net gain counts only heads-up, since with another
player to attack the attackers would not pick the bot's blockers. An opponent with nothing that can attack, or whose attackers
could kill the bot, is no hold. `holdUp` weighs it against the turn's
casts as it does any hold, so a cast worth more still taps the mana, and
one that leaves the mana is made. The same exchange is added to the row's
price in the opponent's window, and the row's colours are reserved when
another cast is paid (`keep_mana.go`). `heuristic-without:HoldForcedAttackMana` turns it
off; `BaselineConfig` leaves it off.

With `Config.GoadedReturnNeedsTwo` (`goaded_return.go`, #7939), a spell
that declares `returns_goaded_to_opponent` (Immortal Obligation: an
opponent's creature card back to them, goaded, unable to attack the
caster or block the caster's creatures) is declined while fewer than two
opponents are left. Its creature can then attack nobody, so the cast
only hands the last opponent a creature. With two or more it keeps its
flat price. In #3615 judged62 (`judged-3781c5f8-1535-s0`) the bot cast it
heads-up on Emperor Mihail II, a Merfolk for the opponent's Hakbal deck.
`heuristic-without:GoadedReturnNeedsTwo` seats today's heuristic without
it.

With `Config.PriceMassGoad` (`mass_goad.go`, #7154), a spell that
declares `goads_opponents` (Disrupt Decorum, Fast Forward, Taunt from the
Rampart: "goad all creatures you don't control") adds to its cast, for
each opposing creature it goads, the forced attack's price: the tap
share of a creature without vigilance, which must attack and is still
tapped on the bot's turn. While that creature's controller has another
live opponent, it gets the same share again for the attack it turns away
from the bot (CR 701.15b). That is at most half a removal: the goad lasts
one round and the creature stays. A creature with defender, or one the
bot has goaded already, adds nothing. With one opponent left the goaded
creatures must attack the bot; they get the tap share only, and when
their power reaches the bot's life the cast is priced below passing.
Before, the spell declared nothing and kept the flat proxy, and was cast
in 0 of 62 windows on the mkc table. Whether this weight is the right
one is still the owner's call on #7154. `heuristic-nomassgoad` turns it
off; `BaselineConfig` leaves it off.

With `Config.KillPricesManaCreatures` (`kill_mana_creature.go`, #6763),
a fight trigger's pick that the bot's creature kills is also worth the
mana the killed creature makes, priced as an untapped rock of the same
size (`ManaSource`, plus `ManaPerExtra` per further mana) and scaled like
the rest of the kill. A creature's price never reached ADR 0126 §2's
rock arm, so Voracious Hydra's fight took a tapped 1/1 flying Thopter
over a tapped Palladium Myr. Only fights read it: on damage spells it
made a turn-two Arc Trail at a mana dork outbid a Talisman.
`heuristic-nokillmana` turns it off; `BaselineConfig` leaves it off.

With `Config.PriceAttackTaxRelief` (`attack_tax_relief.go`, #6767), an
opponent's permanent whose static row taxes attacks at a fixed `{N}` a
creature (Propaganda, Ghostly Prison, Windborn Muse) is priced as a
removal target with the attacks it stops: for each creature of the bot's
that could attack (power above zero, no defender, no `cant_attack`
restriction), the lesser of N at `AttackTaxPenalty` and one hit at
`DamageToOpponent`. One combat's worth, since the bot can attack another
seat instead. A tax of `{X}` or of life is not read. Before, Ugin, Eye of
the Storms exiled a 2/1 Ninja over a Propaganda that taxed three Soldiers,
an Elephant and a morph (`judged-d7c8e7e3-2292-s1`).
`heuristic-notaxrelief` turns it off; `BaselineConfig` leaves it off.

With `Config.SurplusRocks` (`surplus_rock.go`, #6764), once the bot's
mana sources reach `RampWantCap`, a mana rock in hand with no ability row
besides its mana keeps, in the bot's own discard, at most half of what a
surplus land keeps per mana it makes. #6816 took the land floor from a
surplus land but left a rock at its board price, so at nine sources the
cleanup discard threw away Exotic Orchard and kept Fellwar Stone.
`heuristic-nosurplusrocks` turns it off; `BaselineConfig` leaves it off.

With `Config.IdleEquipmentKeep` (`idle_equipment.go`, #6768), an
Equipment in hand keeps half its keep value in the bot's own discard
while the bot's noncreature Equipment on the battlefield is at least as
many as its creatures: it has no creature to go on that the Equipment
already out could not take. With Swiftfoot Boots out and no creature, the
cleanup discard threw away Swords to Plowshares and kept Lightning Greaves
(`judged-4cb170f6-613-s3`). Removal's own price is unchanged: two floors
for it were tried and dropped. `heuristic-noidleequipment` turns it off;
`BaselineConfig` leaves it off.

With `Config.PriceEnteredCounters` (`entered_counters.go`, #6715), an
activated row of the bot's own whose label puts a +1/+1 counter on each
creature (of one colour, or that you control) that entered this turn
(Oran-Rief, the Vastwood and two others) is priced by the counters it
puts, as Leyline of Abundance's `team_counters` row is: a summoning-sick
creature stands for one that entered, since the view carries no such
bit, and an opponent's counts against the row unless the label says
"you control". With none it is below passing. It was the flat
`ActivateBase`, so the bot tapped Oran-Rief with nothing entered.
`heuristic-noenteredcounters` turns it off; `BaselineConfig` leaves it off.

With `Config.PriceFreeFaceUp` (`free_face_up.go`, #6764), a free "you may
turn a permanent you control face up" prompt (Zimone, Mystery Unraveler's
second landfall, Bustle, Ugin's Mastery) is priced as the turn-face-up
special action without its mana: `SpecialActionValue`, the mana spared at
`SpellPerMana`, and what the face declares it does as it turns up.
Choosing nothing is 0. Every answer scored the same before, so Zimone
chose nothing 8 of 8 times in round 13's games. The prompt carries no
purpose, so its wording is the signal; `free_face_up_bot_test.go` pins it.
`heuristic-nofreefaceup` turns it off; `BaselineConfig` leaves it off.

With `Config.PriceRedirectChoices` (`redirect_choices.go`, #6764), two
prompts that ask which way an effect cuts on a permanent already chosen
are priced. A `retarget` prompt (CR 115.7: Deflecting Swat's "you may
choose new targets") names its stack item (`retarget_item`, `retarget_slot`);
for an opponent's item, each answer is priced by what the item does to the
target it ends with, as the bot's own pick of it would be (`targetsValue`),
and "leave the target unchanged" by the target it has now. The bot's own
item is not priced there. A "tap or untap that permanent" pick (Merrow
Reejerey, Gandalf the Grey) names the permanent as its `subject`: an
opponent's is tapped and the bot's own untapped. Every answer scored the
same before, so round 13's free Deflecting Swat left an opponent's removal
on the bot's own permanent and the Reejerey tapped 10 times out of 10.
`redirect_choices_bot_test.go` pins both prompts' wiring. A cast whose
target entry declares `redirects` (`TargetPurpose.Redirects`: Deflecting
Swat, Misdirection, Bolt Bend, Ricochet Trap, Imp's Mischief, Meddle,
Redirect Lightning, Divert) is priced by what the picked item would do to
the bot through the targets it has now (its own creature at what losing
it costs, the bot at `SelfTargetPenalty`, its own spell at a counter's
price), not as a counter of the item: an item with no targets, the bot's
own, or one aimed only at opponents gives nothing to move. Before, a free
Swat was cast at an opponent's Damnation (+29.26).
`heuristic-flatredirects` turns it off; `BaselineConfig` leaves it off.

With `Config.CastPickCountsLandDrop` (`returned_card.go`, #6764), the card
a trigger lets the bot cast this turn (`casts_this_turn`: Dire Fleet
Daredevil) may be paid for with the land the bot still has to play: one
mana, unless that land is known to enter tapped. With every source tapped
all nine cards were uncastable before, and the first listed was exiled
(`judged-7a537e1e-1454-s2`).

With `Config.PriceCopyPicks` (`foreign_picks.go`, #6764), each player's leg
of a pick that copies one of what it names (`choose_destination: "copy"`:
Benthic Anomaly) names that player's best creature. Nothing priced a
`their_permanents` prompt before, so the first creature listed was named.
`BaselineConfig()` turns both off, and `DredgeCountsReturnedLands`.

With `Config.PricePlayFreePicks` (`free_play_pick.go`, #6764), a
choose_cards pick that declares `choose_destination: "play_free_exile"`
(`game.ChoosePlayFreeFromExile`: Evercoat Ursine's "you may play one of
the exiled cards without paying its mana cost") is priced as the play: a
land by `putGain` when the bot has a land drop left (the engine skips it
otherwise), any other card by what it resolves into for no mana
(`resolvedValueFor`), as a free cast from hand is. Choosing nothing is 0.
Every answer took choose_cards' flat price before, so the Ursine chose
nothing 7 of 7 times in round 12's games. `heuristic-noplayfree` turns it
off; `BaselineConfig` leaves it off.

With `Config.PriceHideawayPicks` (`hideaway_pick.go`, #7147), a hideaway's
face-down exile (CR 702.75a: Evercoat Ursine, Cemetery Tampering, Fight
Rigging) is priced as the free play the hidden card becomes: a nonland
card at what it resolves into (`resolvedValueFor`) plus `SpellPerMana`
per mana the free play saves, a land at the take floor. The prompt
declares no destination, so it is matched by `effects.Hideaway`'s
question ("— exile one of them face down", over the bot's own library;
Vivien, Champion of the Wilds asks the same and is left out), and an
aiseat test pins that wording. Before it the pick took the library tutor
price, which hid a Mountain over Kalonian Hydra in #3615's judged20.
`heuristic-hideawaysearch` turns it off; `BaselineConfig` leaves it off.

With `Config.PriceExilePuts` (`exile_put.go`, #7190), Winter, Cynical
Opportunist's delirium is priced by the permanent it puts. Its put prompt
now declares the battlefield (`game.ChooseOntoBattlefield`), and a pick
over the bot's own exiled cards with that destination takes the take floor
plus the card's `cardValue`. A creature card with printed toughness 0 and
an {X} in its cost (Walking Ballista) is worth only the floor, because put
rather than cast it enters with X = 0 and dies. The exile pick before it
("…from your graveyard with four or more card types among them") is priced
as the best permanent among the named cards less 0.05 for each card exiled,
so the smallest set that holds that permanent wins. It is matched by its
question's wording, which an aiseat test pins against the real card. Before
it the exile was a graveyard take that summed every card, so the bot exiled
its whole graveyard, and the put took choose_cards' flat price, so it put
Walking Ballista as a 0/0 over Demolisher Spawn in #3615's judged21.
`heuristic-exileputflat` turns it off; `BaselineConfig` leaves it off.

With `Config.ExilePutsByBoard` (`exile_put_board.go`, #7643), the card such
a put chooses is priced as the permanent it becomes, not by `cardValue`,
which discounts what the bot's untapped mana can't cast: Winter asks at the
end step with the lands tapped, so a land read as one of the first few and
went in over Carrion Grub (`judged-7bd6bdf4-1205-s2`). A land is now a
hand put's (`putGain`), anything else a reanimated card's
(`returnedPermanentValue`). In the exile pick, the permanent it will put
also counts the best creature its own enters trigger returns from what the
set leaves in the graveyard, so Metamorphosis Fanatic goes in and brings
Titania back (`judged-15383311-1401-s3`). The trigger is read only when its
row declares a reanimation, says no other time it fires and takes any
"creature card from your graveyard". The put prompt itself can't see it,
because an exiled card shows no ability rows, so the choice between
permanents stays by body. The exception is an enchantment that is neither a
creature nor an Aura: its hidden rows are all it does, so it is credited a
card for them, and Black Market Connections goes in over a 0/5 Carrion Grub
(`judged-0970e17d-841-s2`). The price per exiled card is unchanged.
`BaselineConfig` leaves it off.

With `Config.PriceCastLockout` (`cast_lockout.go`, #7643), the cast Conduit
of Worlds offers as its ability resolves ("if you do, you can't cast
additional spells this turn") costs the best spell in the bot's hand or
command zone that it has the mana for and that needs no target. It cast a
1/1 and locked out The Eldest Reborn (`judged-42393ea4-1325-s2`). It is
matched by the source's row text, which an aiseat test pins; whether to
activate the ability is not priced here. `BaselineConfig` leaves it off.

With `Config.PriceForeignExilePuts` (`exile_put.go`'s `takesForeignExile`,
#6764), the same put rule prices cards another player owns in exile when
the question ends "onto the battlefield under your control": Oblivion
Sower's lands, whose prompt now declares the battlefield too. Each land
named is the take floor plus its card value, so every land offered is
taken. Before it the opponent's cards kept the rule out, and the flat
price let the enumerator's first offer, nothing, win: three free lands
declined in #3615's judged22 (`judged-4edd8c21-588-s0`).
`heuristic-foreignexileflat` turns it off; `BaselineConfig` leaves it off.

With `Config.PriceConvertPicks` (`convert_pick.go`, #6764), Currency
Converter's "put a card exiled with this artifact into its owner's
graveyard", asked once its tap is paid, is priced by the token the pick
makes: a land card's Treasure at `foodTreasureValue`'s price (a mana
source while the hand holds a card the bot's sources cannot cast yet,
half that otherwise), any other card's 2/2 Rogue as the body it is.
Choosing nothing is 0. The prompt declares
`choose_destination: "graveyard_for_token"`
(`game.ChooseGraveyardForToken`). Before it every answer had
choose_cards' flat price and the enumerator's first offer, nothing, won:
12 of 12 in #3615's round 12 and `judged-edc8a9d9-2098-s0` in judged22.
`heuristic-convertflat` turns it off; `BaselineConfig` leaves it off.

With `Config.PriceTokenCopyPicks` (`copy_pick.go`, #7216), a trigger's
pick among the bot's own permanents for a token copy (Satya, Aetherflux
Genius's attacking copy, Hazel of the Rootbloom's "a copy of target token
you control, or two if it's a Squirrel", Echoing Assault) is priced by the
copies it makes. Each candidate counts at its board value as an untapped,
unsick body without its counters, twice when the wording says "or two if
it's a" one of its subtypes. That gain is a tiebreak under
`OwnPermanentTarget`. A copy of a legendary permanent adds nothing, since
the legend rule keeps one of the two. The rule reads the prompt's wording
("token copy", or "token" with "copy of"), as `own_pick_gain.go` does,
because a token copy of a permanent declares nothing on the wire.
`copy_value.go` is the sibling for a copy of a spell or ability on the
stack. Before it every candidate kept the flat price and the first offer
won: Satya copied Ledger Shredder over Wurmcoil Engine at 4 life in
#3615's judged22, and Hazel copied a Treasure over a Squirrel in judged21.
`heuristic-copypickflat` turns it off; `BaselineConfig` leaves it off.
With `Config.CopyPickSeesToughness` (#7286), a creature whose toughness is
all counters, such as Walking Ballista, adds nothing either: its copy
enters as a 0/0 and dies. Before it, Satya copied the Ballista over Cayth
in data28 (mixed 55601 A). `heuristic-copyzerobody` turns it off.

With `Config.PriceOpposingCopyPicks` (`copy_opposing_pick.go`, #7256), a
pick a token copies among other players' permanents (Venser, Fervent
Forger's "Create two tokens that are copies of target permanent an opponent
controls") is worth its body times the copies the bot keeps. The legend rule
keeps one copy of a legendary permanent, and none when the bot already
controls one with that name. Before it the pick was priced as removal, so
the best permanent to destroy won. A Venser copied an opponent's Venser,
each copy's trigger did the same, and the game never ended (seed 49605 on
the `ta11c` cube decks, turn 5). The loop breaker does not count that loop:
each time round has a new token as its source and two answered prompts in it
(ADR 0055 §3). A modal trigger's wording comes from the prompt's
`target_mode_label`, since its `reason` is only the target clause.
`heuristic-copyasremoval` turns it off; `BaselineConfig` leaves it off.

With `Config.CastCopiesReadLegends` (`copy_held_legend.go`, #7575), a cast
that makes a token copy of its target reads the legend rule the same way
(`copiesKept`, CR 704.5j). Stolen Identity and the other spells that make a
plain token copy of their target declare it (`makes_token_copy`), and a cipher
copy is a cast, so it is priced alike. A pick that is a legend the bot already
controls is worth only what is left when one of the two has gone: how much
better the new copy is than the bot's own (shrunk, restricted or frozen), the
copy's declared enters effect and the bot's creature-enter payoffs, and the
death of the one that goes. That is usually nothing, and the cast then has no
mana-value proxy either, so the card is kept when no other target is on offer.
Before it Stolen Identity's cipher copied an opponent's Black Widow twice while
the bot had a Black Widow token. Every other pick keeps its price, as do copies
that aren't legendary, copies with another exception or that leave at the end
step, a modal card's mode and a trigger's pick. `heuristic-without:CastCopiesReadLegends`
turns it off; `BaselineConfig` leaves it off.

With `Config.AttackKeepsShield` (`attack_shield_hold.go`, #8197), in an
opponent's declare attackers step with creatures attacking the bot, a cast or
an activation that would leave a fog in hand uncastable waits for the blockers
step. The fog's save is read from the attackers as they stand, priced as
`combatDamageSave` and the half-life fog price read it once blockers are
declared, less its card, and it counts only over `InstantThreshold`, where the
fog would be cast. A take at a permanent outside the combat is weighed at
`holdRemovalShare` of its price, since only its chance before the bot's next
turn is lost. A take at an attacker, or another fog, is never held, but
`atBestPick` (`held_pick.go`) no longer moves a cast off an attacker onto the
card's best pick outside the combat while that would strand the fog: on seed
11500207 round 10 Generous Gift at the attacking Hideous Taskmaster was moved
to a summoning-sick Salvation Colossus, and Arachnogenesis stayed in hand.
`heuristic-without:AttackKeepsShield` turns it off; `BaselineConfig` leaves it
off.

With `Config.PriceModeTokenCopies` (`spree_copy_mode.go`, #8198), a modal
card's bullet that makes a token copy of the bot's own permanent is priced by
the copy. Three Steps Ahead's copy bullet declares `makes_token_copy`, so a
copy of a legend the bot already controls is read as above. A Spree bullet
whose copy the legend rule leaves worth nothing is charged half
`OwnPermanentTarget`, so the same cast without it ranks above it; any other
copy gets `copyPickTie` on the copy's worth, as `copy_pick.go` prices a
trigger's copy. Before it the azorius seat copied its own Dragonlord Ojutai
(seed 11500105 round 5), tied with a copy of its Fellwar Stone.
`heuristic-without:PriceModeTokenCopies` turns it off; `BaselineConfig` leaves
it off.

With `Config.CommanderKillByRecast` (`commander_kill.go`, #7316), an
opposing commander that a division of the bot's combat damage kills counts
at what the death costs its owner: the mana of its next cast (its mana
value and {2} for each earlier cast, CR 903.8), its counters, which are
lost, and one turn of it, never above its uncapped price. Before it the
division used #2679's removal cap, the tax and one turn, which is about
whether to spend a card. A division spends none, and it killed a 2/1 and a
Zombie token over a 13/15 Mirko, Obsessive Theorist, and Warren Soultrader
over a Meren of Clan Nel Toth due to cost ten mana (#3615's judged31).
Removal spells keep the cap. A blocker's own death trigger (Scrap Trawler)
is still not read. `heuristic-commanderkillcap` turns it off;
`BaselineConfig` leaves it off.

With `Config.KillReadsAbilityThreat` (`kill_ability_threat.go`, #7641), a
blocker the same division kills also counts half of the best permanent of
the bot's that the blocker's own activated ability could destroy (Cathar
Commando's "Destroy target artifact or enchantment"), at
`RemovalConfidence`. It adds nothing when the bot has nothing the row can
target, when only indestructible permanents are, when the blocker is
indestructible, or when its controller has too few mana sources to pay.
Before it Omo's one damage killed Loyal Warhound 3/1 and left the Commando
facing the bot's Seer's Sundial (`judged-ab6922d2-1137-s1`).
`heuristic-without:KillReadsAbilityThreat` turns it off; `BaselineConfig`
leaves it off.

With `Config.CommanderPickByRecast` (`commander_pick.go`, #6719), a target
prompt of the bot's own effect prices an opposing commander by the same
recast cost (`commanderRecastCost`), never above its uncapped price nor
below #2679's cap. The cap answers whether to spend a card on a commander;
by the prompt the trigger is already happening, and it only asks which
permanent goes. Bronzebeak Foragers had exiled a 1/1 H.E.R.B.I.E. and Grasp
of Fate an idle Ugin's Mastery, both over Mirko, Obsessive Theorist. A
spell or an activation still being weighed keeps the cap (Swords to
Plowshares on a turn-3 Veyran, `judged-152bdc18-352-s2`). So does a prompt
that also offers players: it is damage, and where its row declares no
amount the price takes every permanent as removed, which sent Pyrogoyf's 6
damage at a 5/9 commander. `heuristic-without:CommanderPickByRecast` turns it off;
`BaselineConfig` leaves it off.

With `Config.CommanderCapCounters` (`commander_cap_counters.go`, #8195), the
cap on a spell's or an activation's removal of an opposing commander also
counts the body its counters give, the same term `commanderRecastCost`
counts (`CreatureValue` less that of `copyBody`), never above the uncapped
price. The commander comes back, but its counters don't (CR 122.2, 400.7).
Heads-up at 41 life the bot had Terminated a 6/6 Demon (13.07) over a 12/12
Valgavoth with eight counters (6.72), whose two hits are 24 commander
damage (seed 11600315). A commander with no counters keeps the cap, and a
target prompt of the bot's own is left to `CommanderPickByRecast`, so the
Pyrogoyf prompt above keeps the cap.
`heuristic-without:CommanderCapCounters` turns it off; `BaselineConfig`
leaves it off.

With `Config.ActivationsWaitOffTurn` (`activation_wait.go`, #7217), an
activation that costs no mana and works at instant speed waits in the
bot's own main phase when it gives nothing usable this turn. A card-flow
row (its effect only scries, surveils or draws) that costs only a tap
waits while the bot has no untapped mana and no land to play; the end step
before the bot's turn takes it (ADR 0126 §5), so Temple Bell's card reaches
the opponents a turn cycle later. A row that also costs life is not held,
since no later window would take it. A card-flow sacrifice outlet keeps an
untapped creature, a blocker (Woe Strider's Goat). A fetch waits unless the
land it puts down untapped makes castable a card in hand or the command
zone that no cast on offer names, by colour, either beside the cheapest
cast on offer or in place of the casts (a static "<type> spells you cast
cost {N} less" row counted, The Ur-Dragon's for Tiamat), or a landfall
payoff is out or on offer. A card that is a mana source does not count
when a mana source's cast is already on offer. A waiting fetch is cracked
at `PassThreshold` in the end step before the bot's turn, so its life is
paid on an opponent's turn (Bloodstained Mire under Valgavoth).
`heuristic-activatenow` turns it off; `BaselineConfig` leaves it off.

With `Config.ManaSourceWaitsForUse` (`mana_source_wait.go`, #7624), a mana
source's own free, instant-speed "sacrifice this" row waits in every window
while the bot can't use the card it gives. A draw (Commander's Sphere) waits
with no mana open and no land drop left; a card returned from the graveyard
(Atzocan Seer) waits until the open mana covers its mana value. The source
makes its mana again meanwhile, and the row is still taken in response to
removal. An untapped source's own mana counts as open. Colours are not read.
`heuristic-without:ManaSourceWaitsForUse` turns it off; `BaselineConfig`
leaves it off.

With `Config.ManaSourceKeepsBestReturn` (#8365), the return's targets are
weighed together, since every target shares the one sacrifice. A target
the bot could cast now also waits while another target of the same row
waits at a higher price. In data100 (seed 10010503), Atzocan Seer took back
Sunfrill Imitator (+0.87) with Apex Altisaur's return (+5.34) held for want
of mana, and the Altisaur stayed in the graveyard for good
(`judged-d6f6d9fa-2342-s1`). `heuristic-without:ManaSourceKeepsBestReturn`
turns it off; `BaselineConfig` leaves it off.

With `Config.RemovalRowsHarmOwn` (`own_removal_row.go`, #7274), an
activated row that destroys or exiles its pick, never returns it, and
declares no purpose entry for the pick (Seal of Cleansing's "Sacrifice
this enchantment: Destroy target artifact or enchantment.") prices a pick
of the bot's own permanent as `harmful_target.go` prices a Harmful
clause: at what losing the permanent costs. A row whose only picks are the
bot's own then ranks below passing. A pick at an opponent's permanent keeps
its price. It is `own_removal.go`'s rule for a cast that declares `remove`
(#6566), read from the row's label because the row declares nothing.
Before it such a pick kept the flat `OwnPermanentTarget`, so the row was
spent as a "mana sink last" on the bot's own Arcane Signet in #3615's
judged27. A fight between two of the bot's own creatures (Wayta) and a
flicker have their own readings (below). `heuristic-ownremovalflat` turns
it off; `BaselineConfig` leaves it off.

With `Config.CastReadsWard` (`ward_cast.go`, #7275), a cast whose pick is
an opponent's permanent with a ward the bot cannot pay after paying for
the spell is declined below passing, because the ward counters it (CR
702.21a). The reader is `ward_targets.go`'s, which `Config.PriceUnpaidWard`
(#6896) applies to a trigger's pick: a mana ward against the untapped mana
left once the spell's own mana (`moveManaCost`) is spent, a life ward
against the bot's life, and a discard ward against the hand without the
cast card. Before it, in #3615's judged27, Pongify was cast at Hulking
Raptor (ward {2}) with one mana left after the {U}.
`heuristic-castignoresward` turns it off; `BaselineConfig` leaves it off.

With `Config.ActivateReadsWard` (`ward_activate.go`, #7829), an activated
ability of the bot's whose pick is an opponent's permanent with a ward it
cannot pay, once the ability's own mana is spent, is declined in the same way.
The ability's other costs are lost with it: a counter, loyalty or a tap.
`Config.WardReadsAttached` (`ward_targets.go`) reads a ward that an Equipment
or Aura grants from that attachment's triggered `Ward …` row. That row is where
the engine puts it (`effects.WardAttached`: Winged Boots, Lavaspur Boots, Plate
Armor, Sheltered by Ghosts, …), and the host's own view shows no ward. The
reader serves casts, triggers and activations alike. Before them, in data68's
seed 680100, Walking Ballista pinged Pteramander, which wore Winged Boots,
three times with every land tapped, and the ward {4} countered each ping.
`heuristic-without:ActivateReadsWard` and `heuristic-without:WardReadsAttached`
turn them off; `BaselineConfig` leaves both off.

A creature that lost all abilities after the attachment was put on it has no
ward from it (CR 613.7). The view marks that attachment `host_lost_grants`, and
`Config.WardReadsLostGrant` (#9608) skips it; `heuristic-without:WardReadsLostGrant`
turns that off, and `BaselineConfig` leaves it off.
[Measurement](../bot-measurements/9608-a-granted-ward-the-creature-has-lost.md).

With `Config.CastNeedsLandTypes` (`cast_land_types.go`, #7442), a cast
whose purpose declares `needs_land_types` is declined below passing while
the bot controls no land with one of those types, read off each land's type
line. March from Velis Vel declares every nonbasic land type, and a spell
that only counts one type of its caster's lands declares that type (Corrupt
"Swamp", Gates Ablaze "Gate"). Before it, March was cast with two Islands
and a Forest, and no type it could name animated a land.
`heuristic-landlesscasts` turns it off; `BaselineConfig` leaves it off.

Three more readings close #7274's other judged27 windows, each its own
switch. With `Config.FightRowsHarmOwn` (`own_fight_row.go`), an activated
fight row that declares nothing ("Target creature you control fights
another target creature", Wayta, Trainer Prodigy and Ulvenwald Tracker, or
"This creature fights another target creature") is priced, when both
fighters are the bot's own creatures, by `fightValue` (what each death
costs) below passing, in place of two flat `OwnPermanentTarget` picks and
`ActivateBase`. It has no opinion while a permanent of the bot's has a
triggered row that fires when a creature is dealt damage (enrage, Boros
Reckoner): for that deck the fight is the point. A fight at an opponent's
creature keeps its price. With `Config.OwnFlickersPriced`
(`flicker_picks.go`), a declared flicker (`flickers`, Eldrazi
Confluence's second mode) of the bot's own permanent is priced by what it
does: a token is gone (its board value), and a nontoken permanent with no
enters trigger, out of combat and with nothing on the stack harming it,
gains nothing; anything else keeps the own-permanent price. With
`Config.IdleKeywordGrants` (`idle_keyword_grant.go`), a row that gives its
own source one combat keyword until end of turn (Boros Reckoner's first
strike) waits for the stack in the bot's own postcombat main phase and end
step, unless the stack threatens the source, as an idle toughness pump
does (`idle_pump.go`). `heuristic-ownfightflat`, `heuristic-ownflickerflat`
and `heuristic-idlekeywordgrant` turn each off; `BaselineConfig` leaves all
three off.

With `Config.IdleCombatRows` (`idle_combat_rows.go`, #7573, #3615 data56),
and nothing of an opponent's on the stack, two neighbours of that rule wait
for the stack too. A self pump of power alone (Immolating Souleater's
"{R/P}: +1/+0", which paid 26 life after combat in seed 7710005) or a self
grant of combat or evasion keywords only, landwalk included (Shore Snapper's
islandwalk), waits in a postcombat main or end step of any turn, the
opponents' included. A row that declares it reads only the creatures
attacking as it resolves (`needs_attackers`, Tidal Flats) waits while no
creature is in combat. Toughness pumps stay `idle_pump.go`'s,
and keywords that save or work outside combat (indestructible, hexproof,
protection, lifelink, deathtouch) keep their price.
`heuristic-without:IdleCombatRows` turns it off; `BaselineConfig` leaves it
off.

With `Config.CombatGrantWindows` (`combat_grant_window.go`, #7761, #3615
data62), the same holds inside combat. A change until end of turn on the
bot's own creature in combat is priced below passing, and not at
`CombatGrant`, when everything it grants is past its window. Haste or
vigilance on a creature already attacking counts (Otepec Huntmaster tapped
to give the attacking Wrathful Raptors haste, seed 7930702), and so does reach
in combat. Evasion counts on a blocker or once blockers are declared: "can't
be blocked", flying, menace, landwalk, fear, intimidate, skulk, shadow and
horsemanship (Higure made itself unblockable while it blocked, seed
7930306). Haste keeps its price on a summoning-sick creature with a {T} row.
Power, toughness, damage keywords and a choice of keywords keep theirs.
`heuristic-without:CombatGrantWindows` turns it off; `BaselineConfig`
leaves it off.

With `Config.PriceKeywordChoices` (`keyword_choice.go`, #7554), "gains your
choice of reach, trample, or haste until end of turn" (Shifting Ceratops)
is worth the best of its keywords now, in place of `ActivateBase`, and
nothing when none does anything. The row declares the list
(`pump.one_of`), and each option of the question says its keyword and who
gains it (`pick_options[].grants`, `grants_to`), so the answer is priced
the same way. Before blocks in the bot's turn a keyword is worth the attack
it adds (`pumpAttackGain`): haste only for a summoning-sick creature. When
opponents attack the bot, reach, flying or shadow is worth the block it
opens. After blocks, evasion is worth nothing and first strike, deathtouch,
trample, lifelink and double strike the difference they make to that
combat. A keyword that saves the creature is worth the save (`grantSave`).
Banding is not priced. `heuristic-keywordchoiceflat` turns it off, as
`BaselineConfig` does.

With `Config.HasteNeedsOpenAttack` (`haste_window.go`, #7150), haste for a
summoning-sick creature is worth nothing once the bot has declared an
attacker: the pass that lets the haste resolve ends the declaration
(CR 508.1), so the creature could not join it. With nothing declared yet it
keeps its price. `heuristic-without:HasteNeedsOpenAttack` turns it off;
`BaselineConfig` leaves it off.

With `Config.FightRowsReadEnrage` (`own_fight_row.go`, #7406, #3615
data41), a triggered row the view labels by its ability word alone
(Ripjaw Raptor's "Enrage: draw a card"; not a card named "Enraged …") is
also `FightRowsHarmOwn`'s payoff, and under a payoff a fight between the
bot's own creatures that kills one of them is charged that creature,
while one that kills nothing keeps the row's price. Wayta fights Ripjaw
Raptor (1 damage to it, 4 to the 1/5 Wayta), not Pantlaza at Ripjaw.
`heuristic-enrageunread` turns it off; `BaselineConfig` leaves it off.

With `Config.PricePickedRemoval` (`picked_removal.go`, #6921), a cast whose
card declares `picked_removal` (Council's Judgment: each player votes for a
nonland permanent its caster doesn't control, and nothing is targeted) is
worth, beside its other prices, the removal price (`cardTargetValue`, what
a targeted exile of the same permanent gets, threat and all) of the best
permanent it may pick, and the bot's own ballot in an object vote is
scored by that same price, so the vote goes where the cast meant. It had
sat at the 0.60 cast floor in all 21 windows of #3615 round 13. With
`Config.RemovalSeesAttackGrowth`, removing an opponent's creature whose own
attack trigger doubles its +1/+1 counters (Kalonian Hydra's row declares
`fires: self_attacks` with `doubles_team_counters`) is priced at the size
its next attack makes it. `heuristic-nopickedremoval` turns both off;
`BaselineConfig` leaves them off.

With `Config.AttackPunishers` (`attack_punisher.go`, #6922), the attacker
the attack decision picks is checked against its opponents' attack-count
triggers: a triggered row with `fires: player_attacks` and
`attackers_at_least` N (Aurelia, the Law Above's 3 and 5) fires when the
bot's declared attackers reach N. The firing is priced as gifts (the
card and life to its controller, its `damage_each_opponent` to the bot and
every other opponent of that player). The bot passes, ending its
declarations, in place of an attacker whose firing deals it its last life,
one that is spare in a kill its declared attackers already make, or one
whose attack is worth less than the firing costs; an attacker a kill
still needs is sent. `heuristic-noattackpunishers` turns it off;
`BaselineConfig` leaves it off.

With `Config.PunisherKill` (`attack_punisher_kill.go`, #6922), the all-in
kill is made under such a threshold when it can be. The push declares
its attackers one at a time, and while the seat's blockers meet every
one an attacker adds nothing, so a 1/1 could go first and a fifth
attacker after four 3/3s set off Aurelia for a kill the 3/3s made alone.
When the push's pick is an attack at its seat and a threshold that costs
the bot something is still ahead, the bot finds the fewest of its
undeclared attackers that kill the seat through its best blocks; when
the pick is in no kill that crosses no more thresholds than that one,
the biggest attacker of the kill found goes in its place. A kill that
needs the threshold is left to `AttackPunishers` as before.
`heuristic-nopunisherkill` turns it off; `BaselineConfig` leaves it off.
