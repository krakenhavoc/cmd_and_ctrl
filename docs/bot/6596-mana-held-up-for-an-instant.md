# Mana held up for an instant (#6596, S75)

The turn plan spends this turn's mana on what is worth most now, and an
instant that is worth more on the opponents' turns had no price in it, so
the bot tapped out around it: in 30 games Fact or Fiction (64 windows)
and Teferi's Protection (31) were only ever offered on the bot's own
turn, and Teferi's Protection was never cast. With `Config.HoldUpMana`
(on), the bot's own main phase weighs passing with an instant's mana open
against what that mana would develop (`holdup.go`):

- **Hold cards.** Each instant in hand worth more on the opponents' turns
  has a value and a chance it is cast before the bot's next untap. A draw
  instant (Fact or Fiction, Pull from Tomorrow) is its cast price, for
  sure, since the end step before the bot's turn casts it with the mana
  left. A counterspell (`target_mode` `stack_spell`) is
  `holdCounterShare` (0.75) of `CounterValue` less the card, at the chance
  one of the opponents with cards casts a spell (each misses at 0.7). A
  shield (below) is what it saves at the threat model's danger signals: a
  wipe (0.15 when an opponent holds three cards) of the bot's nonland
  permanents, and a lethal attack (0.4 when an opponent's power, half of it
  blocked unless evasive, reaches the bot's life) at `shieldLethalSave`.
  Instant removal keeps its own hold, above, and is no hold card: priced
  as one it was counted twice beside a sorcery that removes the same
  creature.
- **The reserve.** The mana kept open is one hold card's cost, or the best
  draw's and a reactive card's together (Fact or Fiction and Counterspell,
  six mana). It is worth the best draw it casts plus each reactive card's
  chance times what it adds over the draw it would displace.
- **The comparison.** The window's decision stands when the casts it
  starts leave the reserve open. Otherwise the best set of this turn's
  casts with the reserve as a held member (the plan's `bestSet`, the
  reserve paid last) is weighed against the best set without it, and wins
  by more than `PassThreshold`. The bot then makes that set's first cast,
  or passes, with the reason `hold up: 3 mana for Teferi's Protection
  (+9.70) over <the decision it replaced>`.

A land drop is never held up. This sits beside ADR 0136 §5, which holds
only ramp and draw members of the plan for the end step; the reserve is
not a plan member and is never cast from the main phase.

**Shields** (`shield_save.go`, `Config.PriceShieldSaves`, on). A spell
with no target that declares only `survive`, `protect` or `prevent`
answers (Teferi's Protection, Flawless Maneuver) is priced by what it
saves: each of the bot's creatures an opponent's item on the stack would
remove, at the chance it does (creatures only, since a shield declares no
scope and Flawless Maneuver covers creatures alone) (`state.threatsTo`, as answers.go prices a
row), and, for `prevent`, the combat damage the unblocked attackers would
deal the bot once blockers are declared: `shieldLethalSave` (20) when it
is lethal or a commander's 21st point, else the life. With nothing to save
it is priced below passing (`shieldIdle`), whatever it costs, so the end
step before the bot's turn no longer casts it as leftover mana. Teferi's
Protection declares `prevent` since #6596: protection from everything
prevents all damage to its controller.

**An exile or a bounce from a trigger, an activation or a mode is no
destroy** (#8196, `item_beyond_destroy.go`,
`Config.ThreatReadsItemRemoval`, on). #8046's `ShieldSkipsExile`, the
indestructible grants and `answerSaveOthers` skip a threat `threatsTo`
marks beyond destroy. A targeted threat got that mark only from a spell
whose card declares `RemovesByExile`, and #7088's `bounceRemovalKnown`
was set and read nowhere. So boros-voltron cast a free Flawless Maneuver
into Bronzebeak Foragers' exile trigger at Aurelia in three games (seeds
11600015, 11600006, 11600007), and lost her anyway. The mark now also
comes from the spell's statement purpose for that target (the chosen
mode's, else the card's) declaring `RemovesByExile`, or `RemovesByBounce`
with `BounceIgnoresIndestructible` (Into the Roil), from an activated or triggered item's
row purpose declaring either, and from the enters trigger of a card that
declares `EntersExilesEachOpponent` (#7986). A spell's card on the stack
carries no `modes`, so Cryptic Command's bounce mode (11600212) is still
read as a destroy. `heuristic-without:ThreatReadsItemRemoval`
turns it off; `BaselineConfig` leaves it off.

**A fog that does something else is a shield too** (#7169,
`Config.ShieldsWithExtras`, on). A spell that also declares
`combat_grant`, `makes_blocker`, `remove` or a payoff failed
`defensiveAnswerOnly`, so it kept the flat cast price: at 16 life against
23 flying damage mkc-blame-game held Take the Bait through combat and died
(survive1, seed 154501, round 12). An untargeted, non-permanent spell that
declares `prevent` and `shields_controller` (`Purpose.ShieldsController`)
now takes the shield price against the combat damage coming at the bot,
and is held up for it like any shield. Eleven catalog fogs declare it:
Take the Bait, Illusionist's Gambit, Druid's Deliverance, Arachnogenesis,
Galadhrim Ambush, Inkshield, Comeuppance, Channel Harm, Judgment of
Alexander, Peel Out and Jaheira's Respite (`TestFullShieldsDeclareShieldsController`).
`heuristic-pureshields` seats today's heuristic without it.

**A fog is cast against half the bot's life** (#6770, `half_life_fog.go`,
`Config.FogSavesHalfLife`, on; the owner's decision of 2026-12-24). Those fogs
were cast only against a lethal attack. They are now cast against one that
costs at least half (`halfLifeShare`) of the bot's current life total. When
the bot casts, the damage is the combat damage that reaches it after blockers
are declared (unblocked attackers, and trample over a block). When it holds
the mana, nothing has attacked, so the damage is the most one opponent's
creatures can deal, with half of their non-evasive power blocked if the bot has
a creature (`attackReach`). Take the Bait can't be cast in the bot's main
phase, so it was held there for nothing, not even a lethal board; the hold now
reads it from the hand. A shield that also declares `survive` or `protect`
(Teferi's Protection) is left out. `BaselineConfig()` turns it off.

**A held fog's blockers are the ones that stay home** (#8274,
`fog_hold_blockers.go`, `Config.FogHoldSkipsAttackers`, on; the owner's
decision of 2026-12-25). A main-phase hold asks `attackReach` before the
bot's own combat, and attacking with its creatures leaves them tapped through
every opponent's turn: at 12 life the bot read 19 opposing power as 11, tapped
out for its commander over Riot Control, swung with all three creatures and
died to the 19. Now, for the holds against an attack (`shieldHoldValue`,
`halfLifeFogHold`, `attackBounceHoldValue`), a creature the bot can still
attack with this turn (its first main phase or beginning of combat, untapped,
not summoning sick, some power, no defender) and without vigilance is not a
blocker; the half-blocked reading applies only when some other creature is
home. After combat, and in every other reader of `attackReach`, every
creature counts as before. `heuristic-without:FogHoldSkipsAttackers` is
today's heuristic with the switch off; `BaselineConfig()` turns it off.

`BaselineConfig()` turns both off; `heuristic-noholdup` seats today's
heuristic without them. The measurement is in
[the measurement](../bot-measurements/6596-mana-held-up-for-an-instant.md).

**A Fog creature** (`fog_removal.go`, `Config.FogBeforeRemoval`, on,
#7172). Spore Frog's row ("Sacrifice this creature: Prevent all combat
damage that would be dealt this turn") declares only `prevent`, so it was
a defensive answer with nothing to answer, and `combatDamageSave` prices
only a spell: the bot held it in the declare blockers step through a
lethal attack, and with a bounce on the stack nothing weighed an attack
not yet declared (in 153500 group-hug, on 26 life, let Ephara's Dispersal
bounce the Frog in the attacker's precombat main and died to 26 flying
power). An untargeted row that sacrifices its own source and declares
`prevent` alone is now credited `shieldLethalSave` on an opponent's turn
before its combat damage, with no Fog or shield of the bot's already on
the stack, when either blocks are known and the combat damage still
coming at the bot kills it, or an opponent's item on the stack targets
the source (or a declared sweep there takes it) and the active seat's
attack kills the bot: the creatures attacking the bot once attackers are
declared, or else every creature of the active seat's that could attack
this turn, against the bot's untapped creatures other than the source,
matched as the crack-back matches them, by life or one commander's damage.
`BaselineConfig()` turns it off; `heuristic-nofogsave` seats today's
heuristic without it.
**A Fog that makes blockers is a shield** (#6770,
`Config.ShieldsMakeBlockers`, on). Arachnogenesis, Druid's Deliverance,
Inkshield and Galadhrim Ambush declare `makes_blocker` beside `prevent`,
which the shields' "defensive answers only" test refused, so none was a
hold card and its cast was priced as an ordinary instant. At 2 life,
facing a board that kills it through Propaganda and Sphere of Safety with
nine Treasures to pay, the bot cast Temple Bell with the Arachnogenesis
mana (`judged-caadad97-3019-s3`). A spell whose answers are `prevent`
and `makes_blocker` and nothing else is now a shield (`blockerShieldSpell`):
held up by `holdUp` and priced by what its prevention saves. The tokens
are left out of the price, never charged. `Policy.shieldSpell` is the one
test for both switches: a plain shield, a `fullShieldSpell` under
`ShieldsWithExtras` (#7169) and a `blockerShieldSpell` under this one, so
`shieldSave`, `shieldOnStack` and `shieldCastValue` read the same set.
The four catalog cards also declare `shields_controller`, so in a live
game the two switches overlap on them; this one also reads a view whose
purpose lacks that field, as the frozen judged20 board does.
`BaselineConfig()` turns it off; `heuristic-noblockershields` seats
today's heuristic without it.
**A shield saves the creatures combat would kill** (#8204,
`Config.ShieldSavesCombatDeaths`, on, `shield_combat_deaths.go`). After
blockers are declared the stack is empty, so `shieldSave` priced Flawless
Maneuver and Heroic Intervention at nothing there, and the bot passed with a
free Flawless Maneuver while Adeline and four Humans died blocking. In the
declare blockers and first-strike damage steps, with the stack empty, a
shield that declares `survive` and not `prevent` is now also worth each of
the bot's creatures in combat that the combat damage kills (`combatDeath`,
as #6637's `combatGrantSave` reads it for a targeted grant), less the card
as before. A `prevent` shield such as Teferi's Protection keeps its price by
the damage at the bot: it is the broader card to keep.
`heuristic-without:ShieldSavesCombatDeaths` is today's heuristic with the
switch off.
**Make a Stand is a shield** (#8205, `Config.ShieldsTakeTeamTricks`, on,
`shield_team_trick.go`). Make a Stand declares `survive` and `pump` with
no amount and no target, so the "defensive answers only" test refused it and
the mana-value proxy priced it a flat +0.60 in every window: the bot cast it
in its first main phase with no threat, and at an opponent's end step after
holding it through a combat its blocker died in. A cast with no permanent,
target or modes, whose purpose is not otherwise priced and declares no
`pump` or `team_pump` amount, and whose answers are only `survive`, `protect`
and `prevent` beside `pump` and `combat_grant` (one of them `survive` or
`protect`), is now a shield (`teamTrickShield`): held up by `holdUp`, cast
against a threat on the stack or for the creatures combat would kill.
Unbreakable Formation has the same shape, so its main-phase addendum is
given up. `heuristic-without:ShieldsTakeTeamTricks` is today's heuristic
with the switch off.
