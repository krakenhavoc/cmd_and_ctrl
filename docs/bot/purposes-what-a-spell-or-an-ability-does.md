# Purposes: what a spell or an ability does

The catalog declares a `purpose` on a card, a mode, an alternative cost
or an activated row (`effects.Spec.Purpose`, [ADR 0126
§6](../decisions/0126-bots-that-play-their-decks.md)). It is declared by
hand, like `Completeness`. In S66, every card in the first four curated decks
in the priced classes declares one, and so does every catalog board
wipe. A card with no purpose is priced as before: an instant or sorcery
at `SpellPerMana` (0.60) times its mana value, with `SpellFloor` under
it.

With `PricePurposes` on, a purpose replaces that proxy (`purposeValue`):

```
Hand × (draws + TutorWeight × tutors + SelfMillWeight × self_mill_tutor)
− DiscardWeight × discards
+ (ManaSource + the ramp premium) × lands
+ TokenWeight × tokens
+ Weights.Energy × energy
```

`TutorWeight` is 1.50 (1.00 before #3615's pass 5, when a tutor priced at the card it costs and Diabolic Tutor was never cast). `SelfMillWeight` is 0.50, because Entomb finds a
card for a graveyard plan the policy cannot see. `DiscardWeight` is
0.60 and `TokenWeight` 0.50. `SpellFloor` stays under the result.

On a permanent, the purpose is its enters effect, added to its body:
Wood Elves' land, Mulldrifter's two cards. On the bot's own activated
row, it replaces `ActivateBase`, so a loot is priced by the card it
draws and a land sacrifice by the land it fetches. A row with no
purpose keeps the flat `ActivateBase` (0.50).

**Riders are added, never in place of the main effect**
([#4978](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4978),
`PriceRiders`, `riders.go`, ADR 0126's amendment of 2026-11-05). A
purpose's `scry`, `learn`, `discover`, `amass` and `ring_tempts` are
priced at `Hand × ScryWeight` (0.25) per card scried up to `ScryCap`
(3), `Hand × LearnWeight` (0.30) per learn, a card plus
`DiscoverPerMana` (0.30) per point of N per discover, the Army an amass
grows or the summoning-sick N/N it makes, and `RingTempt` (0.80) per
tempting, half with no creature to bear the Ring. A slot that declares
nothing else priced keeps its proxy, body or `ActivateBase` and adds the
rider to it, so Claim the Precious is Murder plus a tempting.
`heuristic-noriders` turns it off.

**Populate and proliferate are riders too**
([#7041](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7041),
`PricePopulateProliferate`, `populate_proliferate.go`). A purpose's
`populate` is priced at the best creature token the bot controls (as
`bestPopulateCopy` prices a sacrifice payoff's), and
nothing with none. Its `proliferate` is priced at what the engine's
suggested pick adds: a +1/+1 counter on each of the bot's creatures that
has one, a loyalty counter for each of its planeswalkers, `Weights.Energy`
when it has energy, and a -1/-1 counter on each opposing creature that
has one (all of it when that kills). Poison and other kinds are not
priced. A modal activated row whose own purpose prices nothing adds its
best bullet's riders to `ActivateBase`, and the `mode_pick` that follows
takes that bullet: Cayth, Famed Mechanist's "{2}, {T}: Choose one —
populate; or proliferate" declares one on each bullet. Needs
`PriceRiders`. `heuristic-nopopulate` turns it off.

With `Config.PopulateMakesNewToken` (`populate_new_token.go`,
[#7150](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7150)) the copy
is priced as the token it is: without the original's counters, nothing for
one that has no toughness without them (CR 704.5f) or is legendary (CR
704.5j), and summoning-sick on the bot's own turn before its attack.
Trostani, Selesnya's Voice, Vitu-Ghazi Guildmage and Xavier Sal, Infested
Captain declare their populate. A row that only populates is priced below
passing when no token gives a copy worth having, and the counter Xavier Sal
removes to pay is charged. Asked which token to copy
(`choose_destination: "copy"`), the bot names the best copy, not the first
listed. `heuristic-without:PopulateMakesNewToken` turns it off;
`BaselineConfig` leaves it off.

**An impulse is a card the bot can use this turn**
([#2480](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2480),
`PriceImpulse`, `impulse.go`). A purpose's `impulse` is the cards it
exiles that the bot may play this turn: Professional Face-Breaker's
"Sacrifice a Treasure: Exile the top card of your library. You may play
that card this turn." It is priced at `Weights.Hand` per card in the
bot's own main phase with an empty stack, when it still has a land drop
or two mana from its lands and rocks to play what it finds, and at
nothing anywhere else, where the card would be lost. With
`OneShotManaAsToken`, the Treasure the row sacrifices costs
`TokenWeight` (0.50), what making one is worth, rather than a mana
source's board value (1.00). So Face-Breaker's row is +0.40 in the bot's
own main phase (1.20 for the card, less 0.50 for the Treasure and 0.30
for tapping a creature that could block) and below zero everywhere
else. Before #2480 it was −0.80 everywhere, and the bot never took it.

**A land swap is priced by what it nets**
([#2469](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2469),
`NetLandSwaps`, `land_swap.go`). A cast that sacrifices lands of the
bot's own and whose purpose puts more lands onto the battlefield than it
sacrifices (Harrow: one land for two basics, untapped) is priced as a
swap plus a ramp spell:

- each sacrificed land is replaced one for one: it costs its own value
  (0.55 tapped, 1.00 untapped) and gives back an untapped land at
  `ManaSource`;
- only the lands beyond those are ramp, at `ManaSource` plus the ramp
  premium, with `SpellFloor` under that net amount.

Late in a game, with nothing in hand the bot cannot cast, Harrow is then
+0.10 sacrificing an untapped land and +0.55 sacrificing a tapped one,
at or above a Rampant Growth (+0.10). Priced gross, as two lands of ramp
floored before the sacrifice was charged, it was −0.20. Early, the ramp
premium is paid on the one land Harrow adds, not on both. A sacrifice of
anything but the bot's own lands, one land for one land, and a sacrifice
with no `lands` purpose are priced as before. The purpose does not say
whether the lands enter tapped. Harrow's do not; Roiling Regrowth and
Cycle of Renewal, whose lands do, declare no purpose, and one should not
be declared for them before the purpose can say so.

**A target is priced by what the purpose does to it**
([ADR 0126's amendment of 2026-10-08](../decisions/0126-bots-that-play-their-decks.md#amendment-2026-10-08-purposes-that-follow-a-modes-target-and-damage-priced-by-whether-it-kills),
#2689, `PriceTargetPurposes`, `target_purpose.go`). A purpose's
`targets` entries say what happens to the pick for each target clause:
cards drawn and discarded, tokens made, life gained and lost. A player
pick with such an entry is priced by those amounts, not as an attack:

```
x = Hand × draws − DiscardWeight × discards + TokenWeight × tokens
    + the life gained and lost, at what Strength counts it
    (+ the bot's discard payoffs, when the bot is the target)
```

and the move is worth the change in `ScoreEval` when that seat's
strength moves by `x`, the way a sweep is priced. Given to the bot it
is +x. Given to an opponent it costs `OpponentMean + OpponentMax` of
x at a two-seat table (1.5), a third of `OpponentMean` plus
`OpponentMax` for the strongest of three opponents, and a third of
`OpponentMean` for any other. A cast or row with such a pick drops the
mana-value proxy (or `ActivateBase`), because what it does is declared.
Prismari Command's loot and Treasure at the bot is then +0.50, and at
the opponent −3.75. Sign in Blood at the bot beats Sign in Blood at
an opponent. A pick with no entry keeps the old price.

**"Target player draws X" is a draw of the X** (#7959, `PriceTargetDrawsX`,
`target_draws_x.go`). Blue Sun's Zenith, Braingeyser and Here Comes a New
Hero! declared nothing for their player target, so it was priced as harm
to that player and the bot made an opponent draw the cards (10 of 10 casts
in bot69's audit games). The entry now declares `draws_is_x`, read as
`draws` of the X the move announces, so the gift price above aims the draw
at the bot. `heuristic-without:PriceTargetDrawsX` leaves the entry unread.

**Fireball's X is shared among its targets** (#7960, `PriceEvenSplitDamage`,
`even_split_damage.go`). Fireball declared nothing, so each target it named
was priced as an undeclared pick whatever share of X it got, and the bot
split X=2 among seven targets (0 damage each) over a lethal X=8 at one
creature. Its entry now declares `damage_is_x` with `damage_divided_evenly`:
each pick takes X divided by the number of picks, rounded down, priced as
declared damage below, and a split that gives each pick nothing is declined.
`heuristic-without:PriceEvenSplitDamage` hides the entry, so the picks are
priced as undeclared ones, as before.

**Declared damage is priced by whether it kills** (the same amendment,
`DamageByLethality`, `damageKills`). An entry's `damage` is priced by
what it does to its pick:

- **A creature:** removal if the damage kills it, and `DamageChip`
  (0.00) of removal if it does not. Marked damage is removed in
  cleanup, so 2 damage to a 2/4 is worth nothing. The kill test is the
  combat planner's: toughness less the damage already marked, no kill
  through indestructible or protection from the source, any damage from
  a deathtouch source. The bot's own creature costs its value if it
  dies and nothing if it survives.
- **A planeswalker:** the share of its loyalty removed, all of it at or
  above its loyalty.
- **A player:** `DamageToOpponent` (0.30) per point, as a strength
  change through the opposition weights, the bot's own life at
  `MarginalLife`, and `LethalBonus` when the life the move takes reaches
  the player's total.
- **A battle**, or a pick the view does not show, keeps the old price.

Lightning Bolt at a player on 40 is then +0.15 at two seats, not +1.20,
so the bot keeps it for a creature it kills or for the last points.

**Removal is priced net of what comes back** (#2679, `NetRemoval`,
`net_removal.go`). Removal of an opposing permanent is priced as its
value × `RemovalConfidence` × `LeaderBoost`. Two things now come off
that:

- **A commander comes back.** A destroyed, exiled, bounced or tucked
  commander may go to the command zone (CR 903.9a, 903.9b) and be cast
  again for {2} more (CR 903.8). An opposing commander its opponent owns
  is priced at `2 × CommanderTax + DamageToOpponent × power`, the tax
  and the damage it does not deal for one turn, never more than its
  value. Review game 2's Chaos Warp on a 2/4 commander drops from 6.65
  to 3.72, below casting the bot's own commander (4.17). `is_commander`
  is on the wire, so no catalog data is needed.
- **A bounced permanent is cast again** (#9464, #9477,
  `Config.PriceBounceTempo`, `bounce_price.go`). A pick whose statement
  declares `RemovesByBounce` keeps the share of its removal price its
  controller loses: `(gone + missed + recast × (value − gone)) ÷ value`,
  at most 1. `gone` is its counters, its controller's Auras on it and the
  mana to equip that seat's Equipment again; `missed` is a turn of
  attacks; `recast` is its mana value over the mana that seat's other
  permanents make, plus one for a land drop. In combat it adds
  `CombatGrant`, and an enters trigger it gets again comes off. A
  commander is recast from hand with no tax, so its share is of its whole
  value, still under the cap above. A token, a land, a permanent its
  controller doesn't own, one with no readable mana cost and one about to
  kill the bot keep the removal price. The target prompt of a modal
  trigger (Hullbreaker Horror) keeps it too, because the prompt doesn't
  carry the bullet's purpose
  ([measurement](../bot-measurements/9477-a-bounce-costs-a-turn.md)).
- **A declared gift comes back.** A target entry's `returns` says what
  the target's controller is given when it is removed: a creature token
  of a printed size (Rapid Hybridization, Pongify, Beast Within,
  Generous Gift, Stroke of Midnight), life equal to the target's power
  (Swords to Plowshares) or a land (Path to Exile, Assassin's Trophy).
  It is valued as that seat would value it (the token's body, the life
  at what `Strength` counts it, a land at `ManaSource`) and taken off on
  the removal's own scale. Review game 1's Rapid Hybridization on a 1/1
  drops from 3.45 to −1.77, so the bot passes. Chaos Warp's gift is
  whatever the owner reveals from the top of their library, which no
  printed amount says, so it declares nothing.

Only a target an opponent controls is netted, and a return does not make
the move purpose-priced.

**A face-down return is netted too** (#7894, `RemovalNetsFaceDown`,
`face_down_return.go`, judged60). Reality Shift and Unwanted Remake
declare their manifest as `returns.face_down` (#6724), which the kill
search already read (`KillCountsFaceDown`) and the removal price did not.
So Reality Shift was clean removal: in `judged-9255e5cd-239-s2` it was cast
at a 1/1 Pteramander on turn 2 for +3.42, handing heuristic0 a 2/2. Each
face-down return is now valued as a vanilla 2/2 of its controller's and
taken off on the removal's scale, as a token is above.
`heuristic-without:RemovalNetsFaceDown` turns it off; `BaselineConfig`
leaves it off.

**A change until end of turn is priced by whose permanent it is and what
it does this turn**
([#4302](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4302),
`PriceTemporaryEffects`, `temporary_effect.go`). With nothing on the wire
to say what "{1}{W}: Another target creature gains lifelink until end of
turn" does to its pick, Heliod, Sun-Crowned's row priced an opponent's
creature as removed (about 2.5 for a 3/3, plus `ActivateBase`). That beat
casting a two-drop or the commander, and since nothing was removed the
same move was on offer at the same price in the next window, until the
mana ran out. A target entry now declares `until_end_of_turn`, `benefit`
or `harm`, with the printed `pump` when there is one (`BenefitUntilEOT`,
`HarmUntilEOT` in `effects`):

- A benefit on an opponent's permanent, or a harm on the bot's own, costs
  that permanent's value, as a misplaced Aura does.
- A benefit on the bot's own creature is worth the attack it adds this
  turn: the pumped creature's attack less the plain one (more damage
  through, lifelink's life, an evasion past the blockers, haste on a
  summoning-sick creature), plus `LethalBonus` when it makes the kill.
  That is the price Unstable Hulk's flip gets. While the creature is
  attacking or blocking and damage is still to come, it is worth
  `CombatGrant` (0.50) more. Anywhere else the change ends at cleanup
  (CR 514.2) having done nothing, and is worth nothing.
- A benefit that adds nothing is below a pass: lifelink on a creature
  that has it (CR 702.15f), or a grant with no power or toughness to it
  that the same row already gave the same creature this turn. The policy
  remembers those for the turn, as it remembers a free activation,
  because a grant still on the stack shows nothing on the creature yet.
- A harm on an opponent's permanent is removal when its declared -N/-N
  kills (CR 704.5f, 704.5g), `CombatGrant` on a creature in combat when it
  does not, and nothing elsewhere. One with no printed amount (-X/-X)
  keeps the old removal price. "Can't block" is declared on its own, and
  an opt-in switch prices it by the attack it opens (#4977, below).
- In combat, such a move costing only mana and taps clears
  `LeftoverThreshold` when the mana left after it still pays for the
  biggest card in the bot's hand or command zone that its mana could cast
  (`spareCombatGrant`). On another player's turn all of the bot's mana is
  spare. Otherwise it needs `InstantThreshold`, so the bot keeps the mana
  for its second main phase.

So Heliod's lifelink goes on the bot's own attacker, once, with mana the
turn does not need, and a cast that develops the board comes first.
`TestUntilEndOfTurnRowsDeclareTheirDirection` holds every catalog activated
row whose text changes a target until end of turn to a direction that
matches its words (#4302 declared 74 rows; Liliana of the Dark Realms and
Zack Fair are exempt, each for a reason the test names; Soulbright
Seeker, exempt until #4980, now declares its direction beside its
`resolution_mana`). The arena's
`heuristic-notemporary` is today's heuristic with the switch off.

**A lifelink grant is worth the counters its life makes**
([#4979](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4979),
`PriceLifeGainPayoffs`, `lifegain_payoff.go`). A "whenever you gain life"
row declares a `life_gain_payoff` (landfall's fields, per life-gain
event): Heliod, Sun-Crowned's and Ajani's Pridemate's +1/+1 counter. Such
a trigger fires once per event, not per point (CR 119.9), and one lifelink
source's damage is one event (CR 702.15b, 702.15e). A grant that passes
`spareCombatGrant` and gives lifelink to a creature of the bot's that
lacks it and has power is worth one event of the bot's own payoffs more
per such creature, a counter at `Power` + `Toughness`. Before attacks, and
with mana a later cast needs, the grant keeps #4302's price, so it still
waits for combat and for spare mana. The attack of a creature that
already has lifelink, and life a spell or a trigger gains, are not
repriced.

**A team pump is worth the attack it adds**
([#4320](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4320),
`PriceTeamPumps`, `team_pump.go`). Purphoros, God of the Forge's "{2}{R}:
Creatures you control get +1/+0 until end of turn." has no target, so
#4302's entry could not say what it does, and it kept the flat
`ActivateBase` in every window: the bot pumped before combat in turns it
attacked with nothing, and again after combat damage. Such a row now
declares `team_pump` (the printed amounts and keywords), and it is worth
the attack the pump adds to each of the bot's creatures this turn
(`pumpAttackGain`, with `LethalBonus` once when it makes a kill), and to
each of its blocks before damage (the attacker a pumped blocker now
kills, the blocker that now survives, each at its permanent value), plus
`CombatGrant` once when that is something and one of them is in combat.
In a main phase with no creature able to attack, after combat damage,
and for a chump block it does not change, it is worth nothing and the
bot passes. In combat it
clears `LeftoverThreshold` with spare mana, as `spareCombatGrant` does for
a targeted grant. A keyword grant adds nothing to a creature that has the
keyword, nor a second time while the first is on the stack.
A team pump on a cast is priced too (#6594, `PriceFinishers`,
`finisher.go`): Overrun declares `team_pump` on the card and Craterhoof
Behemoth's enters effect `team_pump` with `team_pump_per_creature`, and
in the bot's own main phase before combat such a cast is worth the
attack the pump adds to each creature that can still swing and
`LethalBonus` once when the whole team pumped (with a hasty Craterhoof
among it) makes an all-in swing at some opponent lethal that was not.
Exsanguinate declares `lose_life_each_opponent_x`: its cast is worth X
at `DamageToOpponent` for each opponent and `LethalBonus` for each
opponent X kills. The arena's `heuristic-nofinishers` is today's
heuristic with the switch off.
Such a cast is priced once it is paid for (#7697,
`FinishersCountPayment`, `finisher_payment.go`). The bot's untapped
lands, rocks and pool may not pay the mana cost. When they don't, the
mana creatures that must tap to pay it are left out of the team: of
the attack the pump adds and of the lethal check. The ones given up are
those whose pumped attack is worth least. A team-pump instant or
sorcery that declares nothing else, and whose pump adds no attack and
no kill, is worth nothing in place of the mana-value proxy, and the card
stays in hand. That includes every such sorcery after combat. One that
adds an attack keeps the proxy beside it. In data59's Standard 1v1 games, 7 of
29 Overrun casts had been followed by no attack: three tapped the Llanowar
Elves or Druid of the Cowl the price had counted, and four kept the 1.80
proxy with nothing to swing. `heuristic-without:FinishersCountPayment`
is today's heuristic with the switch off.
A spell's announced mode that pumps the team is priced as the row is
(#7155, `PriceModeTeamPumps`, `mode_team_pump.go`): Return of the
Wildspeaker's second mode declares `team_pump` +3/+3 with
`team_pump_except_subtype` `Human`, and a cast of that mode alone is
worth, in place of the mana-value proxy, the attack it adds to each
non-Human that can still swing, each block it changes, the kill,
`CombatGrant` in combat and `HoldTeamPumps`' wait for the blocks. With
nothing it reaches able to attack or block this turn it is worth nothing
and the card stays in hand: it had been cast with no creature, and in an
opponent's main phase over one tapped Wurmcoil Engine. A cast that names
another priced mode beside it keeps its old price. The kill search leaves
out a pump limited by subtype rather than give it to every attacker.
Goblin Surprise's first mode declares `team_pump` +2/+0 (#7188): in 120
Standard 1v1 games every one of its 66 casts had been that mode in the
bot's own first main phase with nothing attacking, nine with no creature
at all, while the two-Goblins mode stayed at its token price.
`heuristic-modepumpflat` is today's heuristic with the switch off.
An opponent's "whenever you attack" pump still on the stack in the
declare attackers step is read into the attack at the bot (#8217,
`ReadsStackAttackPumps`, `stack_attack_pump.go`): Salvation Colossus's
trigger declares `fires` `you_attack`, `team_pump` +2/+2 and
indestructible, and `team_pump_others`, so a fog kept for that attack
weighs the damage the attackers will deal once it resolves.
`TestTeamPumpRowsDeclareTheirPump` holds 21 catalog rows to their words;
Sauron, the Lidless Eye's drain besides, loyalty abilities and
`survive`/`protect` rows declare none. The arena's `heuristic-noteampumps`
is today's heuristic with the switch off. Shadowspear's strip declares
`strips_protection` (#7112, below) and waits for something to strip.

**A team pump waits for the blocks**
([#6598](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6598),
`HoldTeamPumps`, `pump_timing.go`). Priced before attackers, a +1/+0 is
an estimate of an attack nobody has declared, and pumping then shows the
pump to the defender before it blocks: in 30 four-seat curated-deck
games the bot pumped 13 times in its first main phase and 7 times after
declaring attackers. On the bot's own turn, a team pump that grants no
haste or evasion (flying, trample, menace and the like, or "can't be
blocked") is now worth, before attackers, only the kill it makes
(`LethalBonus`: the attack decision cannot see a pump it would make
later); in the declare attackers step nothing while an attacker could
still be blocked; and in the declare blockers step what it changes in
the blocks on the battlefield (`pumpAfterBlocks`): an unblocked
attacker's extra damage, a blocked one's blockers it now kills and its
own survival, and the kill when the damage through now reaches a seat's
life. A pump that grants haste or evasion keeps #4320's price.
`heuristic-pumpsearly` is today's heuristic with the switch off.

**A trample pump waits for the blocks too**
([#8201](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8201),
`HoldTramplePumps`, `trample_pump_hold.go`). `grantsAnAttack` lists
trample beside haste and flying, so #7698's hold on an instant pump of
one creature let every pump with trample through, and the bot cast
Overprotect, Brute Strength and Gaea's Gift in its first main phase for
+0.30 to +1.50. Trample changes no block: it decides how a blocked
attacker's damage is assigned (CR 702.19b). With the switch on such a pump
is held as Giant Growth is, and in the declare blockers step an attacking
pick is worth at least what the pump changes in the blocks on the
battlefield (`pumpAfterBlocks` reaching only it: the damage it now
tramples over, the blockers it now kills, its own survival). Team pumps
and sorceries are as before. `heuristic-without:HoldTramplePumps` is
today's heuristic with the switch off.

**Spells declare it too**
([#4312](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4312)).
Giant Growth's "+3/+3 until end of turn", Dismember's -5/-5, Blossoming
Defense's +2/+2 and hexproof: every catalog instant, sorcery and mode
whose text changes a permanent it targets until end of turn declares the
direction on that target's entry, with the printed amounts, the keywords
(`protection` for protection from the colour of your choice) and
`cant_be_blocked` for "can't be blocked this turn". Before, the pick was
priced as removal, so a Giant Growth was worth casting at an opponent's
attacker. `TestUntilEndOfTurnSpellsDeclareTheirDirection` holds 106 spell
clauses to their words, from the oracle fixtures; Berserk, Fated Clash and
Martyrdom are exempt, each for a reason it names. An amount the spell
decides at resolution (-X/-X, Tragic Slip's morbid -13/-13) declares only
the direction, which keeps the removal price for a harm. A lasting rider
that helps the same creature (Beast Mode's counter, Monstrous Rage's
Role) does not stop the declaration and is left unpriced. A rider with an
amount the purpose can say is declared beside it (Expedite's card,
Ancestors' Aid's Treasure); scry, learn and the like are not priced. A
declared spell is priced by its purpose, so it loses the mana-value proxy,
as declared damage does.

**A grant that saves is priced as the save**
(#4312, `PriceGrantSaves`, `grant_save.go`). A targeted row cannot
declare `answers` (ADR 0142 §2), so Mother of Runes, Liliana the
Faultless and Plaza of Heroes were priced by the attack they add, which on
an opponent's turn is nothing. When the stack would remove the bot's
permanent, a benefit aimed at it is now worth what `answerSave` pays an
untargeted row (the permanent's value times the chance it is lost) when it
keeps the permanent:

- hexproof, shroud or protection, from what an opponent aims at it, not
  from a sweep (CR 608.2b, 702.11b, 702.18a, 702.16b). Protection from a
  colour of the bot's choice needs every targeting threat to share a
  colour, and the bot names it: an opponent's stack item aimed at one of
  the bot's permanents is the biggest threat in the `protect` colour
  policy;
- indestructible (and undying and persist, priced alike) from destruction
  and lethal damage, half of that against a targeted removal that
  declares no damage (CR 702.12b);
- toughness from declared damage and -N/-N it outgrows.

A save the bot already has on the stack for the same permanent is not
made twice. Such a move that costs only mana and taps clears
`LeftoverThreshold` when its mana is spare, as a combat grant does. So
Mother of Runes answers a Murder, and names black.

**Evasion is priced before attacks** (#4312, `PriceEvasionGrants`).
"Can't be blocked this turn" (Rogue's Passage, Artful Dodge) is the
`cant_be_blocked` restriction the creature will have, so a grant made in
the first main phase is worth the attack it turns from blocked into
unblocked. A trample grant is worth the damage over the defender's
biggest blocker (CR 702.19b). After blockers are declared neither changes
anything (CR 509.1h) and only `CombatGrant` is left. The arena's
`heuristic-nogrants` turns both of these off, and `--decks tricks-battle`
deals a deck with the cards in it.

**A pump of the announced X can be priced at the move's X**
([#4976](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4976),
`PriceXPumps`, `pump_x.go`; off by default, see below). Tyvar's Stand's "+X/+X", Hatred's "+X/+0"
and Mishra's Command's "+X/+0 and gains haste" print no amount, so they
declared only the direction and were worth `CombatGrant` and their
keywords at any X. The entry now declares `pump_power_is_x` and
`pump_toughness_is_x`, and `entryAtX` adds the move's `x_value` to the
pump, the X the engine announces and the effect reads back: Tyvar's
Stand cast for X=3 on an attacker before blocks is priced exactly as a
printed +3/+3 with hexproof and indestructible. Hatred's X is also the
life its additional cost pays, which the move's declared cost does not
carry, and the enumerator offers the largest X the life allows; under
the switch that life is charged as `LifeCostValue` (and below
`LifeFloor` refused), so the bot does not pay nineteen life for a swing
that does not kill. Primal Might, Bionic Blow, Kessig Wolf Run, Martyr
of Spores, Secluded Starforge and Tovolar's back face declare the same.
An X counted at resolution ("where X is the number of Elves") declares
nothing, and a -X/-X harm keeps the removal price.

The switch ships off: in the arena the price won nothing head-to-head,
and it moved Tyvar's Stand and Kessig Wolf Run from combat to the first
main phase, where the pump is cast before the bot knows which attackers
are blocked ([the measurement](../bot-measurements/4976-a-pump-of-the-announced-x.md)).
So `DefaultConfig` and `BaselineConfig` price these pumps as before, a
benefit with no amount, and Hatred's life is not charged.
`heuristic-xpumps` turns the price on in the arena, and `--decks
xpumps-battle` deals a deck with the cards in it.

**"Can't block" can be priced by the attack it opens**
([#4977](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4977),
`PriceCantBlock`, `cant_block.go`). "Can't block this turn" was a harm
with no printed amount, the same declaration as Tragic Slip's -X/-X, so
every pick was priced as removal: Daring Discovery's "up to three target
creatures can't block this turn" was three removal spells, and Untimely
Malfunction's third mode two. The entry now declares `cant_block`
(`Pump.CantBlock`, built by `effects.CantBlockUntilEOT`) on Daring
Discovery, Untimely Malfunction's third mode, Fifty Feet of Rope's Climb
Over row and Duel Tactics. With `PriceCantBlock` on, a move's
can't-block picks of opponents' creatures are priced together:

- on the bot's own turn, before blockers: the swing at the picks'
  controller with them unable to block, less the swing with them able,
  plus `LethalBonus` when they turn the all-in swing into a kill. The
  swing is the bot's attackers sent one at a time, biggest first, while
  `attackValue` says each is worth sending: in the first main phase and
  beginning of combat every creature that could still attack, and in the
  declare attackers step the ones attacking;
- after blockers are declared nothing (CR 509.1b), nor on another
  seat's turn, nor after combat.

So one of three blockers that can't block opens nothing while the other
two still block at a loss, and all three open the whole attack. A
Daring Discovery cast at no creature is priced by its discover, not by
the mana-value proxy, which would otherwise outbid the same cast at the
blockers. A pick whose declared shrink kills is still removal, and a pick
of the bot's own creature is still a harm on its own side. Tragic Slip
and the rest of the -X/-X family keep the removal price.
`TestCantBlockDeclarationsMatchTheirText` and the two direction audits
hold `cant_block` to the words "can't block". The enumerator offers at
most twelve target sets per spell (`MaxExpansionPerSource`), biggest
creatures first, so on a crowded board "up to three" is offered as one
or two picks. The switch **ships off**: in the arena the seats with it
held Daring Discovery for an attack, then mostly cast it at one creature,
and lost head-to-head ([the measurement](../bot-measurements/4977-cant-block-priced-by-the-attack-it-opens.md)).
Off, every can't-block pick is removal, as before. The arena's
`heuristic-cantblock` turns it on, and `--decks cantblock-battle` deals
BattleDeck with four Daring Discovery and four Untimely Malfunction.

**Haste is also worth the {T} ability it unlocks**
([#4324](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4324),
`PriceHasteTapRows`, `haste_tap.go`). A summoning-sick creature can't pay
a {T} cost (CR 302.6), and haste lifts that as well as the attack
(CR 702.10c). A declared haste grant on the bot's own sick, untapped
creature without haste is worth the best of that creature's {T} rows the
bot could then activate, less the tapped blocker, when that beats what the
grant was already priced at (its attack, or a save). The row has to cost
only the tap and mana the bot still has once the grant is paid for,
counting the grant's own source when it taps a mana source (Hanweir
Battlements). It is priced as the activation would be: its declared
purpose, or `ActivateBase` with none. Answer rows, rows that sacrifice
their source and mana abilities are left out. So Expedite on a fresh
creature with "{T}: Draw a card" is cast for the draw. No curated deck
holds a haste grant, so the evidence is the position tests
(`heuristic/haste_tap_test.go`). The arena's `heuristic-nohastetap`
turns the price off, and `--decks haste-battle` deals a deck with
Expedite, Hanweir Battlements and creatures with a {T} ping
([#4981](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4981); the
run is in [the measurement](../bot-measurements/4981-haste-for-a-t-ability-in-the-arena.md)).
