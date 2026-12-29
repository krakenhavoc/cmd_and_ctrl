# Known limitations

Stated plainly, because most of them are design decisions rather than
bugs.

**Play quality is capped by catalog coverage, not by the policy.** At
several thousand catalogued cards, a bot is a competent player of a
deliberately small format. A better model does not move this ceiling;
more cards do. This is the honest expectation to set.

**The heuristic plays most of its deck, but not all of it.** S66 taught
it to price what a card does ([above](../bot.md#how-the-heuristic-prices-a-card)).
At the S66 exit, in 64 four-deck games, each curated deck had at most
four non-land cards offered in five or more windows and never used:

- mono-black-aristocrats: Ashnod's Altar, Phyrexian Altar, Blood Artist,
  and Burnished Hart's activation;
- izzet-aggro: Lotus Petal, and Glint-Horn Buccaneer's and Professional
  Face-Breaker's activations;
- simic-ramp: Tarmogoyf, and Sakura-Tribe Elder's sacrifice;
- esper-control: Commander's Sphere.

The reasons are in the pricing:

- The Altars' mana abilities sacrifice a creature, so they are neither
  repeatable mana sources nor activated for floating mana. Lotus Petal's
  mana is one-shot, so it is not a mana source either.
- Blood Artist's 0/1 body and one triggered row are worth less than the
  card. A death payoff is priced while it is on the battlefield, when
  the bot chooses what to sacrifice, and not when it is cast.
- A one-mana rock drawn after the bot can already cast everything it
  holds is priced below zero on purpose. While the bot is short of mana,
  the rock often loses its window to the land drop or a bigger spell,
  and by the next window the deficit has closed. The exit run measured
  rocks and dorks cast in 210 of the 311 games in which they were
  offered while the bot was short, 68%.
- Harrow sacrifices a land as an additional cost. That is not a
  mana-and-taps cost, so it keeps the normal bar in the leftover
  windows, and two lands for one land and a card rarely clears it late
  in a game. It was cast in 8 of the 27 games it was offered in.
  Since #2469 a land sacrifice that the cast's `purpose.lands` more than
  replaces gets the leftover bar (see "The two leftover windows"), and
  is priced by the land it nets (see "Purposes").

Re-measured for [#2480](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2480)
(2026-10-12, ADR 0126's amendment of that date, accepted). Professional
Face-Breaker's activation is now taken (see "Purposes"). The rest is
held on purpose or priced short:

- Scrounging Skyray's and Marauding Mako's cycling lose to casting the
  creature, which is the better use of the card.
- Solphim's indestructible counter is a `survive` answer. It is taken
  when removal targets Solphim, and is a pure cost otherwise.
- Burnished Hart's land search is priced as two lands against its own
  body. In simic-ramp those lands are worth more than that, because
  Tatyova draws a card for each and Lotus Cobra adds mana, but no
  landfall payoff is priced.
- A Vehicle's crew is priced by the crewed Vehicle's attack only before
  the bot's own attackers (`Config.PriceCrewAttacks`, below). A crew to
  block on an opponent's turn keeps `ActivateBase` less the tapped
  creature, under `PassThreshold`.

**A non-tap activated ability with no declared purpose is a flat
+0.50.** That is `ActivateBase`, and S66 left it alone (ADR 0126 owner
decision 6). Syr Konrad's `{1}{B}` mill is the visible case.
Mono-black-aristocrats still wins about 60% of four-deck games, but an
experiment that lowered `ActivateBase` cut Konrad's mills by a third
and left black's win rate where it was. The deck, not this price, is
what [#2436](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2436)
rebalances.

**A plan for the turn's casts only.** In its own main phase with an
empty stack the heuristic plans which casts this turn's mana buys and in
what order: mana first, then draws, then the rest
([ADR 0136](../decisions/0136-planning-the-turns-mana.md),
[#2458](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2458);
`aiseat/heuristic/plan.go`). Everywhere else it prices one move at a
time ([How the heuristic plans a turn](../bot.md#how-the-heuristic-plans-a-turn)).
It does not plan activated abilities or casts with a non-mana cost
(Harrow's land swap aside), and it does not cast a ritual or crack a
Treasure for a specific spell. It prices cycling itself at the flat
`ActivateBase`: a hand row's declared draw makes the card a cheaper
discard ([#2457](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2457)),
but the activation is not priced by it.

**Purposes are declared for the curated decks and for board wipes
only.** Any other instant or sorcery is priced by its mana value, with
`SpellFloor` under it, so it is cast when mana is spare and not for
what it does. A permanent's ability rows say that it does something,
not how much, so a drawback row counts as a plus. The combat planner
compares bodies only (`CombatValue`), so a Blood Artist blocks like a
vanilla 0/1.

**A few moves are refused on a busy table.** Each seat decides on the
board it saw, and another seat can commit in between. Two refusals in
the arena reports are races of that kind and cost nothing: the runner
decides again on the new board.

- **A pass while a prompt is unanswered.** Rhystic Study's "pay {1}?"
  does not stop the table ([ADR 0018](../decisions/0018-triggers-on-the-stack.md)
  §6), so the other seats keep passing. When the payer declines, the
  Rhystic Study player's "draw a card?" opens, and that prompt does stop
  the table. A pass decided just before it opened is refused. Sun
  Titan's and other triggers' prompts race the same way.
- **An attack after the step moved on.** This one is a real defect,
  [#2462](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2462): the
  enumerator offers the active seat attacks after it has passed
  priority in declare attackers, and the runner takes one as its only
  move. Usually the attack lands, on a creature the policy had kept
  home; when the last seat passes first, the engine refuses it.

A cast refused for "insufficient mana" is also a defect, not a race:
the auto-tapper counts a bounce land's two mana as two of one colour
([#2461](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2461)).

**No politics, no deal-making, no bluffing, no table talk.** Bots
speak only to disclose an improvisation and, behind the setting
above, to explain a move. Commander is a political format and a bot
does not play that half of it. A four-bot table is four players who
never negotiate.

**No learning across games, and no opponent modelling.** Bots are
stateless between games. The one played you last night remembers
nothing about it.

**Improvisation does one clause at a time, and only a spell's.** It
fires when a spell the bot cast resolves into silence, and never for
an unimplemented permanent's triggers or activated abilities — so a
bot running an enchantment the engine will not honour plays as if the
enchantment were a blank piece of card for the rest of the game. That
is deliberate: a trigger that should have fired leaves no trace on the
board for anything to notice, and the alternative is a rate limit
pretending to be a rule.

**A card in a hidden or unordered zone has no value to the
evaluation.** `score.go` prices the battlefield and the seats; a card
in a graveyard, in exile or on top of a library is worth nothing to
it. Two consequences worth stating, because both look like bugs: the
bot cannot choose WHICH cards an escape cost eats (see
[above](673-enumerating-a-cast-from-a-zone-that-is-not-the-hand.md#the-card-component-of-an-alternative-cost)), and a
graveyard cast whose payoff is not a permanent — Lingering Souls'
two tokens, made by a sorcery's resolution the scorer does not model
— is priced at roughly nothing and taken only when nothing else is
on offer. The move is enumerated either way; what is missing is the
number, not the option.

**No deckbuilding.** A bot never builds, tunes or swaps a deck. In the
lobby, picking one of the curated decks is the whole of the
customisation. The API also takes a pasted decklist instead of a
curated one (`{tier, format, source}`, [above](../bot.md#under-the-hood)). The
test harness uses that path, and so can anyone trying a list that is
not in the picker. A pasted list is validated exactly like a human
upload, and its uncatalogued cards are listed in the response's
`unimplemented`. It is not covered by the curated decks' build-failing
test, though. The heuristic prices a card the engine does not
implement as a card spent for nothing, with no credit for what it
would have done ([ADR 0037](../decisions/0037-unimplemented-card-signal.md)).
The model tiers' prompt marks such cards too.

**On a one-model deployment, `strong` and `assisted` ask the same
model.** `CMDCTRL_BOT_FRONTIER_MODEL` defaults to `CMDCTRL_BOT_MODEL`,
so a local setup that names one model puts it in both slots. There
`strong` is not a better model. Both tiers already ask the model about
every window that survives the rules filter. `strong` sends each one as
an escalated request, over a wider candidate list. `assisted` escalates
only the windows that trip an escalation trigger. With a local endpoint,
`CMDCTRL_BOT_MAX_THINK`'s 20s default replaces both tiers' deadlines,
so the 5s-versus-2s difference goes too. Name a second, stronger model
in `CMDCTRL_BOT_FRONTIER_MODEL` if you want the gap between the tiers
to be the model as well.

**`strong` has no lookahead, and will not get one here.** The tier was
specified as a one-ply simulation over the top candidates. Simulating
a move means cloning a game; cloning a game means holding a
`*game.Game`; and a policy may not hold one — that is the
hidden-information guarantee in [ADR 0033 §3](../decisions/0033-ai-bot-seat.md),
enforced by an import test that fails the build over it. The two
requirements are incompatible and the guarantee is the more important
of the pair. What `strong` actually buys is the frontier model on
every surviving window and a wider candidate list.

**No Voltron and no combo deck.** See the deck section above.

**Bots do not concede lightly.** The concede heuristic is deliberately
conservative, on the grounds that a human playing a bot generally
wants the finish. A bot concedes only with no hand and no creatures,
three turns running, when an opponent can finish it: at 3 life or less
against any creature, or, at any life total, when one creature's next hit
loses to poison or to commander damage
([#9306](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9306),
`concede.go`). For those two it must also have nothing but lands and mana
artifacts, no commander it could soon cast, and have had a turn of its
own since. At a Two-Headed Giant table it never concedes while its
teammate is in the game
([#9441](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9441)). It still
plays on when two creatures together would finish it, or one with double
strike would. It can't see "players
can't get counters" (Solemnity) on an opponent's side, so it may concede
to poison that could not reach it.

**A bot is never offered an {X} spell or ability at X=0 when X is the
whole of what it does.** Soothsaying's "{X}: Look at the top X cards of
your library" is free at X=0, does nothing, and is back on the list the
moment it resolves — so a table of bots took it 79,519 times in five
minutes and never got past turn 18
([#810](https://github.com/krakenhavoc/cmd_and_ctrl/issues/810)). The
enumerator's rule is one line of policy: the smallest X it will
announce for such a cost is 1, and where X=1 cannot be paid for the
move is not offered at all. A card with a fixed rider — The Goose
Mother is a 2/2 flier before X buys anything — is still offered at X=0,
and then only when nothing larger is affordable, because the enumerator
always takes the largest X the seat can pay. Which cards are which is
the catalog's declaration (`Spec.XMatters`), not a guess. CR 602.2b
still makes X=0 a legal announcement and the engine still accepts one;
this is about what is worth putting in front of a player.

**A bot does not move an Equipment between its own creatures for
nothing.** Every equip used to be priced like a pump on the bot's own
creature, whatever the Equipment was already on, so a free one
(Lightning Greaves' Equip {0}) beat passing from either side. A
heuristic seat moved its Greaves back and forth until the CR 732
breaker named it, and the runner's hold on that permanent then stopped
the table
([#2449](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2449)).
Now an equip row says it is one on the wire (`equip`), and the
heuristic prices a move between two of its own creatures below passing
unless the new host, as it stands, is worth more than the current host
is with the Equipment on it. Re-equipping the creature it is already on
does nothing (CR 701.3b) and is never taken. The first equip of an
unattached Equipment keeps its old price on its best host (below). Comparing the new host
without the Equipment against the old one with it is what makes the
Equipment come to rest: the move back can never also look better.

**An Equipment or a buff Aura goes on the creature it adds most to**
([#7205](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7205),
`Config.PriceAttachHosts`, `attach_host.go`). The first equip used to
be the same flat price on every host, so the bot took the first
creature listed, the biggest body: Greaves on a creature that could
already attack, Warhammer on one cast this turn. The heuristic now
reads the attachment's static grant ("Attached creature gets +2/+0 and
has trample.") and prices each host by this turn's attack with it, the
lasting body (a keyword the host already has adds nothing) and a first
shield at 0.15 of the host's worth, 0.20 on the bot's own commander, which
costs {2} more each time it is cast again (CR 903.8). The best host keeps the old
price, so whether to equip at all is unchanged. A buff Aura (Rancor,
Battle Mastery) is ranked the same way, by the gain alone, so a bigger
body no longer wins by its size; a grant that lowers toughness
(Skullclamp) keeps its old price. `heuristic-flatattachhosts` turns it
off in the arena. A haste Equipment moved off one of the bot's
creatures onto a summoning-sick one is priced by `EquipHasteToFresh`
(#7150, `equip_haste.go`); with `PriceAttachHosts` that price is for
moves only, and a first equip is ranked here, so one equip is not
priced two ways (Greaves stays off a Sangromancer that already has
haste and hexproof).

**The host's own triggers count too**
([#7669](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7669),
`Config.PriceHostTriggers`, `attach_host_triggers.go`). The static rows
say nothing about "whenever equipped creature attacks" (Sword of the
Animist, Mage Slayer) or "deals combat damage to a player" (Sword of Fire
and Ice, Rogue's Gloves), so a creature cast this turn ranked with one
that can attack. The row now says which event it waits for
(`ability_rows[i].host_trigger`, read off what the row watches), and each
host is credited with one firing if it can attack this turn and half a
firing for later turns, times how likely the event is with the grant on
it: an attack the bot would make, a hit no blocker stops (half if a
blocker could only chump). A firing is worth the amounts the row's purpose
declares, or 0.60, half a card, when it declares none, as every Equipment
row does today. The best host still keeps the old price, and a move
between two of the bot's creatures is not affected.
`heuristic-without:PriceHostTriggers` turns it off.

**A first equip goes on a host the move rule leaves it on**
([#7864](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7864),
`Config.FirstEquipAtRest`, `attach_host.go`). The first equip ranks hosts by
what the grant adds to each, and the #2449 move rule moves an Equipment to a
creature whose body is worth more than its host's with the Equipment. When the
two disagreed the bot paid the equip twice in one main phase: Sword of Fire and
Ice onto a 2/1 Inspiring Overseer, then onto Aurelia (who already had
protection, so the shield went uncounted), and Sword of Feast and Famine onto a
4/4 Monk, then onto an 8/6 Loyal Warhound. A host the move rule would take the
Equipment off again (`equipRestsOn`: another legal host's `CreatureValue` beats
this one with the grant; a fresh creature that needs a haste Equipment to
attack stays put, as `hostNeedsHaste` says) now has the second equip taken off
its gain, 0.1 plus 0.2 per mana of the equip cost, and the shortfall is
measured against the best host so priced. A kill this turn's attack makes still
wins (Sword of the Animist on the 2-power attacker that puts 5 through). The
best host it stays on keeps the flat price. The same switch keeps the move rule
from undoing #7669's host-trigger pricing (`triggerHoldsHost`): before the
bot's attack, an Equipment whose row waits on its host's attack or combat
damage (Mage Slayer, Sword of the Animist) is not moved off a host that can
still fire it this turn onto one that can't. `BaselineConfig()` turns it off;
`heuristic-without:FirstEquipAtRest` in the arena.

The same switch covers two more moves. An Equipment's own trigger that
attaches it ("When Embercleave enters, attach it to target creature you
control", `attach_pick.go`) picks the host the grant adds most to: the
pick was priced by the creature's body, with nothing for one whose power
already kills, so Embercleave went on a 2/1 Thalia over a 14/14 Aurelia.
Once attackers are declared, a creature at home is priced below every
attacker, since it cannot use the grant this turn. And an equip that moves
an Equipment onto a creature that already has everything it gives
(`attachAddsNothing`: Greaves onto a commander in Swiftfoot Boots) is
priced below passing, like the idle moves above.

**A host that is a creature only this turn keeps the attachment only this
turn** ([#7833](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7833),
`Config.AttachHostsLastTheTurn`, `attach_host.go`). Bello, Bard of the
Brambles makes its controller's big artifacts and enchantments 4/4
creatures during that player's turn only, and a manland is a creature
until end of turn. When the turn ends the permanent stops being a
creature, an Equipment on it becomes unattached (CR 301.5c) and an Aura
on it goes to the graveyard (CR 704.5m). The engine names such a
permanent in `CardView.creature_this_turn_only`
(`game.CreatureOnlyThisTurnForEffect`: a resolved effect that adds the
Creature type until end of turn, or a layer-4 static that declares
`StaticAbility.OnlyDuringControllersTurn`). Under `PriceAttachHosts` such a
host is priced by this turn's attack alone, with no lasting body and no
shield, so Lightning Greaves go on Bello and not on the Ghirapur Orrery it
animates (judged58's `judged-33aa5414-1133-s3`), and a move of an Equipment
off a creature that keeps it onto such a host is idle (`equip_move.go`). `BaselineConfig()` turns
it off; `heuristic-without:AttachHostsLastTheTurn` in the arena.

**An attacker's own tokens count in the kill check** (#7205,
`Config.SelfAttackTokensInKill`, `self_attack_tokens.go`). A triggered row
declared `fires: self_attacks` with `creature_tokens` and `per_opponent`
(Ainok Strike Leader's Goblins) adds its tokens to the all-in swing as 1/1s
when that creature is in it, as `AttackTokensInKill` does for a "whenever
you attack" row. With them the bot sees that Sword of the Animist on its
2-power attacker is lethal through two blockers.
`heuristic-noselfattacktokens` turns it off in the arena. An Equipment's
own "whenever equipped creature attacks" trigger declares nothing the bot
reads, so it is not part of a host's price.

Reconfigure follows the same host comparison (#4321,
`Config.PriceReconfigure`), using the row's `reconfigure` flag. A first
attachment and a move to a plainly better host remain worthwhile. The
heuristic holds the unattach half: it cannot yet price the returned body
against the boost the host loses. This also prevents a detach/reattach
cycle from replacing the repeated attach. The engine still offers both
halves. `heuristic-noreconfigure` disables this pricing in the arena;
`BaselineConfig` disables it too.

An Equipment that is itself a creature (an animated Skullclamp) and has
no reconfigure falls off whatever it equips (CR 301.5c, CR 704.5n), so
with `Config.IdleEquipWhileCreature` (`equip_creature.go`, #7400) its
equip is priced below passing. `BaselineConfig()` turns it off;
`heuristic-equipascreature` seats today's heuristic without it.

A modal spell's "Target creature you control fights target creature you
don't control" bullet declares no purpose. With `Config.PriceFightBullets`
(`fight_bullets.go`, #7456), its two picks are priced as the fight they
are (`fightValue`, CR 701.14a): the kill when the bot's fighter's power
kills the other creature, less the fighter when the other's power kills it
back, after any +1/+1 counter bullet that comes earlier in the same cast
(CR 608.2c). Off, the fighter kept the flat own-permanent price and the
other creature was priced as removed whatever the powers, so Dromoka's
Command sent a 3/4 Wingmate Roc into a 5/5 Steelbane Hydra at +8.07. A
whole-spell fight (Prey Upon) is not read: its clauses look like an
undeclared bite's. `BaselineConfig()` turns it off;
`heuristic-fightbulletflat` seats today's heuristic without it.

**A haste Equipment follows the creature the planner would send**
([#7207](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7207),
`Config.MoveHasteByPlan`, `haste_equip_move.go`). In the first main
phase, a move of an Equipment that grants haste (Lightning Greaves,
Swiftfoot Boots) between two of the bot's creatures onto a
summoning-sick one is made, whatever the host comparison above says,
when the bot's own attack planner, run before combat on the board after
the move (`plannedAttack`, `attack_dry_run.go`), sends the new host and
more damage than it sends from the board as it is; a shield moved
between the two hosts counts at 0.15 of each one's worth. A first try
priced the move by the creature's own attack and moved onto creatures
the planner then kept home (4 of 6 in replays). An Equipment moves this
way once a turn, so a host left sick cannot pull it back. This is the
one price of such a move: #7150's `EquipHasteToFresh` (`equip_haste.go`)
priced it by the new host's lone attack (`attackGivenUp`), and with
`MoveHasteByPlan` that price is kept for a first equip only. A planner
that keeps the new host home to block, or a commander that would lose
its shroud for a token's 2 damage, now leaves the Equipment where it is;
a swing the lone price reads as a trade (a deathtouch blocker that can
stop only one of two attackers) now moves it. `MoveHasteByPlan` needs
`EquipHasteToFresh` on. `heuristic-hastestays` turns it off in the
arena, which prices the move as `EquipHasteToFresh` alone did.
With `Config.HasteMoveGuardsCommander`
([#7283](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7283)), the
shield such a move takes off the bot's own commander counts at 0.30 of
its worth, not 0.15: a commander removed costs {2} more to cast again
(CR 903.8), and in data28 Greaves left Yuriko for Thrummingbird and
Kynaios and Tiro for Orzhov Advokist, one power each, at the flat share.
A non-commander host keeps the flat share, so Greaves still leave Ureni
for Teval. `heuristic-hastecommanderflat` turns it off in the arena.
With `Config.HasteMovePaysMana` (#7283), the mana the equip costs comes
off the move too, at `AttackTaxPenalty` a mana, the price an attack tax
is charged at: either way the mana buys an attack. On data28's curated
52210 A, Swiftfoot Boots' {1} took hexproof off a 3/3 Grumgully that is
not the commander for a 2/2 Thopter's attack, a net +0.15 with the {1}
unread; it is now -0.15 and the Boots stay. A bigger swing still pays
(Boots from Sai onto Wurmcoil Engine), and Lightning Greaves' {0} is
priced as before. `heuristic-hastemovefree` turns it off in the arena.

**After combat the Greaves go back to the commander**
([#7626](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7626),
`Config.ShieldCommanderAfterCombat`, `shield_commander.go`). In the second
main phase, a move of an Equipment that grants only shroud or hexproof and
haste, between the bot's commander and another of its creatures, is judged by
the shield it gives through the opponents' turns: 0.20 of the commander's
worth against 0.15 of the other's, less the equip's mana at
`AttackTaxPenalty`. Each worth leaves out what the Equipment grants, so at
most one direction pays and it can't loop.

**Before combat an equip can free an attacker from a kill**
([#7150](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7150),
`Config.EquipSplitsKill`, `equip_split.go`). In the bot's first main phase
with an empty stack, a move of an Equipment between two of its creatures is
judged by the attack its planner makes with the Equipment on each
(`plannedAttack`), when one of the two attacks kills a seat: first by the
seats killed, then by the damage landed, at most each seat's life. A better
attack is worth `LethalBonus` a kill and `DamageToOpponent` a point, less the
equip's mana at `AttackTaxPenalty` and the shield moved. A worse one is
refused, so the better body does not take the Equipment back, and an
Equipment this rule moved stays put until combat. Damage alone gives way to a
Skullclamp's cards: while an equip would kill another host for its draws, a
move that adds no kill is priced under that one (`ClampKillsFirst`, #7146). In
`judged-8f93164a-1548-s1` Aurelia's Skullclamp goes to Puresteel Paladin for
{0}: the Paladin kills the seat on 6 alone and Aurelia hits another for 18.
A first equip, a haste Equipment onto a creature that needs the haste, and an
Equipment that grants protection, "can't be blocked" or anything the grant
reader does not know keep their rules.

**One decision dry-runs a bounded number of equip moves**
([#9944](https://github.com/krakenhavoc/cmd_and_ctrl/issues/9944),
`Config.CapEquipDryRuns`, `equip_dry_run_cap.go`). The two rules above
price each equip by a whole dry run of the attack planner, and a dry run
asks the planner again before each of its up to 16 declarations. Swiftfoot
Boots beside a dozen creatures made twelve such runs in one main-phase
window (curated table 2, seed 15702006: 3.3 s on an idle core, 3.5–4.1 s
under load, past the 2 s think limit). Now a decision makes as many moved
runs as fit in 48 declarations at the cost of the base run (the attackers
it sends, plus one), at least three and at most eight. A small board's runs
are cheap and all of them are made. When a window offers more equip moves
that need a run, the ones whose new host has the most combat power get one,
ties in the moves' order. Each other haste move is not proven (the
Equipment stays), and each other split is left to the equip rules above
it, as when no kill is in reach. The cap is a count, not a clock, so the
same game replays the same on any machine.
`heuristic-without:CapEquipDryRuns` runs every move, as before.

**A bot does not untap a Monolith for no net mana.** Basalt Monolith
taps for {C}{C}{C} and untaps for {3}, and priced like any activation of
the bot's own, "{3}: Untap Basalt Monolith" beat passing every time: tap
for three, pay three, again. A heuristic seat repeated it until the CR
732 breaker named it and the runner's hold parked the seat
([#2500](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2500), the
same shape as #2449). A row whose whole effect is untapping its own
source says so on the wire (`untap_self`, declared by hand on the card
file), and the heuristic prices it below passing unless the source's
best repeatable mana ability makes more than the untap costs. Basalt
nets 0 and Grim Monolith (`{4}`) nets -1, so neither is taken. This is
#2493's "no gain, no move" for an activated row that nets nothing; it
does not model an untap that enables a spell this window, because the
mana that spell would spend is the mana the untap costs.

**A self-untap reads whether its source is tapped (#7772,
`untap_untapped.go`).** #2500's rule never asked. Sage of the Maze makes
two mana and its untap taps a Gate, so it untapped an untapped Sage, and
Staff of Compleation's `{5}: Untap this artifact.` declared nothing and
was taken as a mana sink: seven times in one main phase at an untapped
Staff in data63's seed 7950101. The Staff, Staff of Domination and
Retrofitter Foundry now declare `untap_self`, so #2500's rule reads their
untaps. With `SelfUntapReadsTapped` on, an `untap_self` row at an
untapped source is priced below passing whatever it nets. At a tapped
source #2500's rule decides, as before. Off (`BaselineConfig`,
`heuristic-without:SelfUntapReadsTapped`), only #2500's rule applies.

**A bot makes a free activation once a turn.** Shaman en-Kor's "{0}: The
next 1 damage that would be dealt to this creature this turn is dealt to
target creature you control instead" costs nothing, so priced like any
activation of the bot's own it beat passing in every window, and a
heuristic seat bought the same shield over and over until the CR 732
breaker paused the table
([#2777](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2777), the
same shape as #2449 and #2500). What a free row buys is not on the wire,
but the policy knows what it chose: a row of its own that costs nothing
at all (no mana, no tap of anything, no other cost component) keeps its
usual price the first time in a turn and is priced below passing after
that, until the turn ends. A row that costs anything is bounded by what
it costs and is not capped.

**A bot crews a Vehicle only while it can still attack or block with
it.** Crew is not free (it taps creatures), so the once-a-turn cap above
does not reach it, and priced at the flat activation price a crew beat
passing in every window. In an opponent's end step a seat with Thopter
Fabricator crewed it 26 times, tapping a fresh Thopter each time, until
the CR 732 breaker named the Crew ability. That stopped a lockstep table
([#6615](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6615), the
same shape as #2449, #2500 and #2777). Now a crew is priced below passing
when the Vehicle is already a creature, or when the turn's plan
(`turn.upcoming`) has no declare-attackers step left on the bot's turn,
or no declare-blockers step left on an opponent's
(`Config.PriceIdleCrew`; `heuristic-noidlecrew` turns it off). A saddle
and a tap-for-power row share the crew fields and are not affected.

**A crew before the bot's own attackers is priced by the attack the
Vehicle makes** (`Config.PriceCrewAttacks`, `crew_attack.go`;
`heuristic-nocrewattacks` turns it off, [#6663](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6663)).
At the flat activation price less the creatures it taps, a crew never
cleared passing: in the round 7 sweep (144 games on 48 decks dealt from
the dump) the bot cast ten Vehicles and crewed none, in 0 of 34
seat-games. In the bot's precombat main phase and beginning of combat a
crew is now worth the crewed Vehicle's best attack (`attackGivenUp`, the
number `decideAttack` weighs an attacker at), in place of `ActivateBase`.
The crew still pays `tapCreatureCost` for each creature it taps, which
before combat is that creature's own best attack, so the trade is the
Vehicle's attack against the crew's. A Vehicle that is tapped, a
defender, or entered this turn without haste is worth nothing to crew.
The view marks only creatures as summoning-sick, so "entered this turn"
is read from the log: a zone event that put it onto the battlefield on
this turn's `turn.seq`.

**And by the attack triggers the crewed Vehicle sets off**
(`Config.CrewCountsAttackTriggers`, `crew_attack.go`'s `crewAttackTriggers`,
[#8240](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8240); off is
`heuristic-without:CrewCountsAttackTriggers`). `attackGivenUp` is
`attackValue` alone, and `decideAttack` adds an attacker's declared attack
triggers (`attackTriggerValue`) only once it is a creature, so a crew never
counted them. In judged77's 24 games Rolling Hamsphere ("whenever this
Vehicle attacks, create three 1/1 red Hamster creature tokens, then it
deals X damage …") was offered its crew 533 times and crewed none. The crew
now adds `attackTriggerValue` for the crewed Vehicle, at the opponent its
attack is worth the most against. The Hamsphere's trigger declares
`Fires: "self_attacks"` and its three 1/1 Hamsters; its X damage declares
nothing. Crew uses the stack and the Vehicle is not a creature until it
resolves, so with the switch on a crew of the bot's own that is still on
the stack (`rowOnStack`) is worth nothing more: the first replay crewed
three times in a row and tapped three crews' worth of creatures.

**A saddle before the bot's own attackers is priced by what the saddled
attack pays** (`Config.PriceSaddleAttacks`, `saddle_attack.go`, #6851;
`heuristic-nosaddleattacks` turns it off). The crew price leaves saddle
out, so a saddle kept the flat activation price less its saddlers, and
Autarch Mammoth's Saddle 5 was offered in 59 windows of round 12 and
taken in none. A row that fires when its Mount attacks while saddled
declares `Fires: "saddled_attacks"` (Autarch Mammoth, Bridled Bighorn,
Gilded Ghoda), and a purpose may declare its creature tokens' size
(`CreatureTokenPower`, `CreatureTokenToughness`). In the bot's precombat
main phase and beginning of combat a saddle of a Mount that is not
saddled and could attack is worth one firing of those rows, a declared
token priced as a body, when the Mount's attack with that payoff is
worth sending. The saddlers pay `tapCreatureCost`, as crew does.

The enumerator offers one crew payment (`legal.crewPayment`), and it
used to take the creatures with the most power first, so Smuggler's
Copter's crew 1 tapped the 5/5 that would have swung and the crew then
cost that 5/5's attack. Since #6663's second slice a crew the board can
pay with one creature is paid with the cheapest one to tap: a
summoning-sick creature first (it cannot attack this turn anyway), then
the least real power. Otherwise the greedy set is built from the
summoning-sick creatures first. Saddle and tap-for-power costs share the
walk.

**An X paid in LIFE is priced the same way, one short of the life
total.** Toxic Deluge is `{2}{B}` with no `{X}` in it — its X is
announced by paying X life as an additional cost — so the affordable-X
search saw no `{X}` slot, announced 0, and offered a board wipe that
swept for -0/-0
([#957](https://github.com/krakenhavoc/cmd_and_ctrl/issues/957)). The
same floor applies (1, because the card declares `XMatters`), the
ceiling is the seat's life total minus one — CR 119.4 forbids paying
more life than you have, and a sweep a bot does not survive is not the
one offer to hand it — and `MaxX` caps it like any other X. A bot at 13
life is offered Toxic Deluge at X=12; a bot at 1 life is not offered it
at all. The rule is keyed on the cost component, so the next card that
prints "pay X life" is priced without a line of its own.

**Phyrexian symbols can be paid with life, on spells and abilities
alike.** A `{B/P}` is one black mana or 2 life (CR 107.4f), and the
caster announces how many symbols the life buys as `phyrexian_life`.
Abilities have had this since
[#917](https://github.com/krakenhavoc/cmd_and_ctrl/issues/917). Casts
priced only the mana until
[#1677](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1677), so a
bot with one Swamp was never offered Dismember at any life total. Each
cast now gets at most two payments. The first is all mana when the
seat can pay it, and otherwise the fewest symbols paid with life that
make the cast affordable. The second pays every symbol with life, and
is offered once per card out of the budget the targets left over. The
counts in between are the same trade paid partly, so they are not
offered. Every count is bounded by the engine's own life predicate
(CR 119.4, and CR 119.8's locked life total). The move label says
`paying 4 life instead of mana`, and `Move.Cost` carries the life
twice: in `life`, with the rest of what the move charges, and in
`phyrexian_life`, the part that buys nothing extra.

That second field is how the heuristic gets it right. Other life costs
earn a small payoff (`LifePayoff`), because what a card charges is the
only evidence of what it does. Phyrexian life gets no payoff: it buys
the same spell the mana would. So wherever the seat can pay mana, the
mana payment scores higher. The heuristic also never pays Phyrexian
life that would leave it below 10 (`phyrexianLifeFloor`, the default
`DangerLife`). The random tier picks among the legal moves like any
other.

The same payment is offered for a `{B}` under K'rrik, Son of Yawgmoth
([ADR 0131](../decisions/0131-krrik-pay-life-for-black-mana.md)), and for
the two payments that are not casts: a mana ability's own mana cost (the
move carries `phyrexian_life`) and a mana `pay_unless` such as ward
(the "pay" answer carries it). The enumerator offers the fewest symbols
paid with life that make the move payable, after mana. The heuristic
prices a life-paid ward like a Phyrexian cast: declined below the floor
of 10, and below the all-mana answer above it.

**A tax for targeting is a pure price too.** Terror of the Peaks makes
an opponent's spell that targets it cost an additional 3 life
([ADR 0080](../decisions/0080-attack-taxes.md)'s 2026-10-15 amendment,
#3860). The enumerator prices every target set with the accessor the
engine charges with, so a cast at the Dragon carries the 3 life in
`Move.Cost.Life` and, broken out, in `target_tax_life`; the label says
`paying 3 life for what it targets`. A seat that cannot pay it (CR 119.4,
against the sum of every life cost of the cast, Phyrexian symbols and an
alternative cost's life included) is not offered that target at all, and
every other target of the same spell still is. The heuristic reads
`target_tax_life` as buying nothing, like Phyrexian life: of two equal
targets it takes the untaxed one, and it refuses a tax that would pay its
last life.

**"Discard your hand" is priced by the hand it throws away.** Lion's
Eye Diamond, Diamond Lion, Null Brooch and Slate of Ancestry
([#1600](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1600)) pay
with every card in hand, so the move names none of them: the engine
refuses `discard_ids` for the clause. `Move.Cost.Hand` carries the
count instead (the activator's hand, less the source if it is in that
hand), and the label says `discarding your hand (N cards)`. The
heuristic charges `Weights.Hand` per card, the price a cast already
pays for leaving the hand, so Slate of Ancestry with seven cards in
hand ranks well below the same activation with an empty one, and an
empty hand costs nothing. Lion's Eye Diamond and Diamond Lion are only
offered while the seat could cast an instant: holding priority, owing
no prompt, with no prompt stopping the table. The auto-tapper never
cracks one to pay for a cast.

**A −X loyalty cost is a choice of X** (#1944, [ADR
0032](../decisions/0032-planeswalkers.md)'s amendment of 2026-10-10). A mana
{X} is offered once, at the largest X the seat can pay, because more X
only buys more. A −X loyalty cost is the other way round: each point is
a loyalty counter lost, and the last one loses the planeswalker. So the
enumerator offers every X from the floor to the loyalty there (CR 606.6),
one move per X, with `Move.Cost.Loyalty` −X. The heuristic already
charges `Weights.Loyalty` per counter and the whole permanent for the
last one. A damage row declared `damage_is_x` (Chandra, Awakened
Inferno's −X, Jeska's) is priced at the X the move names, by whether it
kills: so the bot takes the smallest X that kills its target, and a
bigger X is loyalty spent for nothing. A row with no declared purpose
keeps the mana-value proxy per point of X, which outweighs the loyalty
price, so it takes the largest X that keeps the planeswalker alive.

**Energy is priced at a flat amount per counter** ([ADR
0129](../decisions/0129-energy-getting-and-paying-it.md) §7, owner decision
5). An activation that pays energy is only offered when the seat has it,
through the predicate the engine refuses with, and `Move.Cost.Energy`
names the counters it removes: "Pay N {E}", or N + X for "Pay X {E}",
whose X the enumerator bounds by the seat's energy. The heuristic charges
`Weights.Energy` (0.30, a quarter of a card in hand) per counter spent,
and credits the same per counter a declared `energy` purpose gives, so a
sink is used when what it buys is worth more than its counters. The
baseline prices energy at nothing. The model tiers and the MCP seat read
each seat's energy and other player counters on its board-text line
("4 energy, 2 poison").

**A "Mill N cards" cost is priced like a dredge's mill** (#3870). The
component (#3845) names no card, so `Move.Cost.Mill` carries the count,
on activated abilities (Sinister Concoction, Rot Farm
Skeleton, Millikin), and the MCP seat's move line says `mills 4 cards
from your library`. Under `PriceMillCost` the heuristic prices each
milled card as the dredge answer does: the mean fuel value of its
graveyard less `Weights.Library`, so a graveyard it casts from makes the
mill worth more. A mill that would leave fewer than `DredgeLibraryFloor`
(10) cards in the library is declined, whatever the ability buys. A row
with a mill component no longer counts as costing only mana and taps
(ADR 0126 §5). The baseline reads the mill as free.

**An "Exile the top N cards of your library" cost is priced like a
mill without the fuel** (#3966). ADR 0109 §7's component names no card
either, so `Move.Cost.LibraryExile` carries the count (Seasoned
Tactician, Arc-Slogger, Phyrexian Devourer), and the MCP seat's move
line says `exiles the top 4 cards of your library`. Under
`PriceLibraryExileCost` each exiled card costs the `Weights.Library` it
was and buys nothing back, since exile is no graveyard to cast from, and
the same `DredgeLibraryFloor` declines an exile that would leave fewer
than 10 cards in the library. The baseline reads the exile as free.

**"Tap any number of untapped creatures" is offered at each count**
(#3961). Burn at the Stake and Explosive Singularity read the count, so
the enumerator offers one cast per count: none, one to three creatures
off the policy's cheapest-to-tap order, and every option, each priced
with its own discount (an Explosive Singularity the lands alone cannot pay
is offered only at the counts that make it affordable). The heuristic
charges each tap as it does #3868's, and reads a damage entry declared
`damage_per_tapped` at the count the move names, so Burn at the Stake
taps the fewest creatures that kill its target. A cast that taps none for
a damage that is all per-creature does nothing and is declined.

**A spell whose target count is X is offered with X equal to the
number of targets it picks.** Crackle with Power deals five times X
damage to each of up to X targets, so the count and the announcement
are one decision, not two — the enumerator used to make them
separately and offer one target at X=0, which the engine refused
outright
([#619](https://github.com/krakenhavoc/cmd_and_ctrl/issues/619)). A bot
now sees Crackle at one target for X=1, two for X=2, and so on as far
as its mana reaches, and never sees the cast that bounces.

**A bot takes one CR 732 shortcut per loop per turn, then stops.** When
the loop breaker fires ([ADR 0055](../decisions/0055-loop-breaker.md)) the
repeating ability's controller is asked how many more times it should
resolve. `internal/legal` offers a bot seat 10 first — and a bot takes
the first offer — then 100, then "stop here"; on the turn's **second**
ask for the same loop it offers nothing but stop. So a bot-only table
that finds a real loop runs the threshold's worth of iterations, then
ten more, and comes to rest with the notice naming the ability. The
guarantee is in the enumerator rather than in a policy on purpose: a
policy that can rank "100 more" top can rank it top every time, and a
random one eventually will. A human at the same prompt types any
number up to 1000 into the client's field.

**A bot passes through a mandatory loop's notice, and the game is a
draw.** When the loop that tripped the breaker has only mandatory
actions and its last iteration gave the game back exactly as it found
it (CR 732.4, [#2506](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2506),
ADR 0055's amendment of 2026-10-15), the notice is marked `mandatory`
and no shortcut is asked. The runner does not hold its pass on that
notice (`Game.PassFeedsLoop`): nobody has to break a loop
(CR 732.5), and a bot looks for no way to. If every seat passes the
loop round once more and it comes back unchanged, the game ends in a
draw. A loop that changes anything on the way round — a counter, a
token, a card moved — keeps the stop above.

**A bot passes through an activation loop's notice, too.** A loop fed
one activation at a time ([#810](https://github.com/krakenhavoc/cmd_and_ctrl/issues/810))
marks its notice `activated`. The runner holds the bot's activations of
the permanent the notice names, and nothing else: a pass only resolves
what is on the stack, which cannot turn that loop again. When the
policy picks the held activation anyway, the seat passes in its place.
Holding the pass as well left a bot-only table at rest after the
loop's "stop here", with nobody holding a move that was not a pass
([#6761](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6761)).

**A bot accepts every demonstrated loop and never records one.** When a
player records a loop and proposes repeating it
([ADR 0193](../decisions/0193-demonstrate-a-loop-record-once-replay-n-times.md),
CR 732.2), each other seat gets a `loop_proposal` prompt. `internal/legal`
offers a bot seat exactly one answer, accept (owner decision 9), so every
policy accepts; a person or an agent seat is also offered a shorten. The
recording verbs (`loop_record_start` and the rest) are enumerated only for
an agent seat (`is_agent`), so a bot is never offered them. A bot that
finds and records combos is strategy work for a separate issue.

**A loop the bot is feeding itself gets "stop" on the first ask, and
the bot stops activating.** An activation loop is the other shape of
runaway: nothing repeats on its own, the seat just keeps taking the
same free ability. "Resolve it ten more times" is no kind of shortcut
past a crank somebody has to keep turning, so for a loop whose
repeating ability is an activated ability of the chooser's own
permanent the enumerator offers only "stop here" — and while the notice
stands, a bot runner holds on an activation of that permanent exactly
as it holds on a pass. The table comes to rest at the threshold with
the notice naming the ability, which is [ADR 0055
§5](../decisions/0055-loop-breaker.md)'s outcome for a bot-only table.

**A real loop stops a bot-only table outright; a batch of triggers
does not.** When a trigger or activation loop's shortcuts run out (the
second ask offers only "stop here"), autopass stays suspended and no
bot seat has a move that keeps the loop going. The room's commit
sequence stops with the notice naming the ability and count still in
the game state. The table does not finish, and it does not spin forever
([ADR 0055](../decisions/0055-loop-breaker.md) §5).

A batch is different. Three of ADR 0126's measurement tables stopped
at the breaker after a wrath killed about thirty creatures with
mono-black-aristocrats' Syr Konrad and Exquisite Blood out: each Konrad
trigger pinged three opponents, each ping triggered Exquisite Blood, and
Blood's count passed 25 with nobody deciding anything
([#2450](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2450)).
That is a finite number of triggers from one event (CR 603.2c), not a
loop. Since ADR 0055's amendment of 2026-10-07 the engine measures the
work left on the stack as each triggered ability begins to resolve, and
a new low restarts every run: a batch keeps making new lows and runs to
the end, and a loop, which replaces what it resolves, trips the breaker
as before. It is engine-wide, so a human's autopass plays through a
batch too. (Sanguine Bond with Exquisite Blood never tripped it: each
Bond trigger asks for a target, and answering is a decision.)

**A loop that is ending the game plays out.** Exquisite Blood with
Marauding Blight-Priest is a real mandatory loop, and it grows the
stack rather than draining it, but every iteration takes each opponent
to a new low. A life total makes only so many lows before its player
loses, so the engine counts a new lowest life total this turn, a new
highest poison count this turn, or a player leaving the game as
progress, and progress restarts the runs (ADR 0055's amendment of
2026-10-07, option B). The loop steps on until its controller wins. A
player who can't lose the game that way (ADR 0057) makes no progress
that way. A loop that makes no progress, such as gaining life forever,
still trips the breaker, and still stops a bot-only table.
