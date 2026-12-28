# An attacker is charged what it is worth at home (#6608, S75)

The attack price asked what the defender's block does to an attacker,
never what the attacker leaves behind: one without vigilance is tapped
through every opponent's turn before the bot untaps. At 2 life facing a
table of fliers a Mulldrifter swung for 2, and at 5 life a Thopter
swung while the opponents' fliers waited.

With `Config.AttackKeepsBlockers` (on, `crack_back.go`), an attacker
without vigilance that joins no kill this turn is charged `keepValue`:
the crack-back's cost with it tapped less the cost with it home. The
crack-back pools every opponent's creatures against the bot's creatures
at home with the race's pessimistic edges (`crackBackPower`): each
blocker stops one attacker in all, since a chump dies once, and the
biggest threats are stopped first. What gets through is shared among
the opponents (each picks one of them to attack). An infect point
counts as life scaled by the poison budget, so ten poison weighs the
bot's whole life total. That expected loss is priced on the life curve
(`lifeLossCost`, `LifeCostValue` not stopped at zero), and each
opponent whose swing alone would kill the bot adds
`Config.CrackBackDeath` (8.0) shared among the opponents. The charge is
taken after the focus bonus, so it weighs the whole attack price. At a
comfortable total the curve is flat and a 1/1 still swings; it climbs
steeply as the total falls. An attacker the defender's block kills is
also lost at its board value (a Zulaport Cutthroat at its engine's
worth, not its 1/1 body). `BaselineConfig()` turns it off;
`heuristic-noblockersathome` seats today's heuristic with it off. The
measurement is in
[the measurement](../bot-measurements/6608-attackers-kept-home.md).

An attacker with a mana ability is also charged the mana it would have
made (#7191, `Config.AttackKeepsCastMana`, `attack_cast_mana.go`): a
creature that attacks without vigilance is tapped, so its mana ability
can't be activated after combat. The charge is what the bot's hand casts this turn with
the mana it can make now, plus a land drop still to come, less what it
casts with the attackers' mana gone (`castableHandValue`, as
`tax_before_main.go` prices a tax). Judged21's Llanowar Elves swung for
1 with a Chromatic Lantern in hand and three mana untapped, and the
Lantern waited a turn. A hand that needs none of that mana costs the
attack nothing. The single attack, the wide swing (`wideValue`) and the
attack at a planeswalker carry it; the race and the all-in kill do not.
`heuristic-dorksattack` seats today's heuristic with it off.

A creature whose {T} saves a creature stays home (#7538,
`Config.AttackKeepsSavers`, `attack_keeps_savers.go`). Ian and Luke watched
the bot swing Mother of Runes for 1, which left her tapped and her
protection gone for the turn cycle. A saver is read off the activation's
declared purpose, not its name: a {T} row that doesn't sacrifice its
source and grants a target protection, hexproof, shroud or indestructible
until end of turn, or declares a `protect` or `survive` answer for a
target or for its controller's other permanents (Mother of Runes, Giver
of Runes, Samite Elder). Without vigilance it is offered no attack, except
at a seat an all-in swing kills (`lethalPush`) that the swing no longer
kills with the saver home. The filter sits in front of `decideAttack`, and
the attack dry run uses it too. `heuristic-saversattack` seats today's
heuristic with it off.

The same saver's own {T} grant waits for a use (#8454,
`Config.SaverHoldsIdleTap`, `saver_idle_tap.go`). On its own turn the bot
tapped Mother of Runes for protection that shut out no blocker, at #4302's
"spare mana in combat" bar or in its main phase. She was still tapped on
the next seat's turn and could not save Aurelia from Blasphemous Act. Now
a saver's grant on the bot's own permanent is priced at `emptyActivation`,
below a pass, unless it saves its pick from the stack or from combat
damage (`grantSave`), or is protection on an attacker, after attacks and
before blocks, that shuts out every blocker its defender could use
(`protectionAgainst`). Before attacks the grant waits for the attack, and
`protectionOpensKill` still takes one that opens a kill.
`heuristic-without:SaverHoldsIdleTap` seats today's heuristic with it off.

An attacker is also charged for the other jobs it does untapped (#7644,
`Config.AttackKeepsHomeJobs`, `attack_home_jobs.go`), when one of them is
worth more than the life the crack-back takes. A planeswalker that lives
through an opponent's whole swing with the attacker home, and dies without
it, counts at its board value times the change in its chance to survive the
turn cycle. Poison that gets through without it is priced on the poison
track. A {T} ability counts when it is offered in the window above
`PassThreshold`, or above `InstantThreshold` when its target is in combat.
Vigilant attackers pay nothing, and the all-in kill, the race and the
attrition plan don't read it. `heuristic-without:AttackKeepsHomeJobs` seats
today's heuristic with it off.

Kaust's "{T}: Turn target face-down attacking creature you control face up."
is priced from its words (#7644, `Config.PriceFaceUpTapper`,
`face_up_tapper.go`): what a free turn-face-up prompt is worth, half of it
when the target is blocked. It waits for the declare blockers step, where
`PassThreshold` is its bar. While a creature that can use it is untapped, a
face-down creature's attack that connects is worth that much more, and the
creature pays for it when it attacks instead. Rows with other words (Skirk
Alarmist's sacrifice, Ixidor's mana) keep their price.
`heuristic-without:PriceFaceUpTapper` seats today's heuristic with it off.

Two switches make that crack-back see what the board does not show
(`crack_back.go`, #6608's second slice). At 8 poison, Neriv swung while
the Phyrexian Hydra waited: unpumped, a Goblin chumps the 7/7, but
Goreclaw's attack trigger makes it an 8/8 trampler.

- `Config.CrackBackAttackPumps` (on) reads each opponent's attack
  triggers into its attackers (`attackPumped`): a triggered row that
  declares `fires: self_attacks` and a `team_pump` (Goreclaw, with
  `team_pump_min_power` 4) pumps every attacker of that opponent at the
  power floor, one row after another (CR 611.2c). The crack-back has
  every opponent swing everything, so the row's source attacks too.
  `heuristic-noattackpumps` turns it off.
- `Config.CrackBackTrample` (on) lets a blocker at home soak up what it
  absorbs of a trampler (`crackThrough`). Before, a trampler was
  through in full unless one blocker held all of it, so a chump in
  front of an 8/8 counted for nothing. Now the blocks are the
  maximum-weight matching of `trample.go`'s slots: one blocker to an
  attacker without trample, a slot each on a trampler, each point priced
  at the trampler's weight (an infect point at its share of the poison
  budget). Menace still counts as unblockable. Whether an opponent alone
  kills the bot is still read the pessimistic way. `heuristic-nocrackbacktrample`
  turns it off.

Below `ReserveLife` (25), with an opposing creature on the table, the bot
also keeps `AttackReserve` (1) bodies home before any price is read: an
attacker is skipped while the bodies left number no more than the
reserve. With `Config.ReserveCountsBlockers` (on, `attack_reserve.go`,
#7284) those bodies are the bot's untapped creatures that can block (a
goaded one or a suspected one is not counted), not only the creatures
offered an attack. A summoning-sick creature cannot attack but blocks
the crack-back: at 13 life, with Kamber and Laurine summoning sick,
Olivia, Opulent Outlaw was the only creature offered an attack, so she
stayed home though no opponent had an untapped flyer.
`heuristic-reservebyattackers` turns it off.

With `Config.ReserveYieldsToWalkerKill` (on, `attack_reserve_walker.go`,
#7284) the reserve lets one attack through: at an opponent's planeswalker
whose whole loyalty the attacker's power covers, with nothing untapped
there that could block it (an uncrewed Vehicle counts as a blocker), when
no opponent could kill the bot alone without the attacker at home, even
with half again the damage its board shows. The attack still pays its
`keepValue`. `heuristic-reserveoverwalkerkill` turns it off.

With `Config.ReserveYieldsToCrackBack` (on, `reserveYields`, #7284) the
reserve lets that last body attack while the bot would live through every
opponent swinging everything at it before it untaps, with nothing at home
and half again the damage. `keepValue` then prices the attack as it does
above `ReserveLife`. At 17 life, with 9 power on three boards, Shredder,
Shadow Master attacks; at 8 life, with 10, Kynaios and Tiro stay. The margin
(`reserveCrackBackMargin`) and the games are in
[the measurement](../bot-measurements/7284-the-reserve-yields-to-a-survivable-crack-back.md).
`heuristic-without:ReserveYieldsToCrackBack` turns it off.

`BaselineConfig()` turns all four off.

**The crack-back reads goad (#7170).** With `Config.CrackBackReadsGoad`
(on, `goad_crack.go`) the same crack-back reads the two halves of goad
the view carries. A creature of the bot's marked `must_attack` (goaded,
or "attacks each combat if able", while the declaration owes it) and
without vigilance is not a blocker at home: it will be tapped on the
opponents' turns whatever the bot does with the rest. An opponent's
creature whose `goaders` include the bot is left out of the swing at the
bot while its controller has another live player outside its goaders to
attack (CR 701.15b), since the goad lasts until the bot's next turn, the
whole crack-back window. A goad by another seat changes nothing, and
with no other player to attack the creature swings at the bot as
before. It applies wherever the crack-back is read: the keep-home price,
the wide swing, the dead-anyway swing, the lookahead and the race's
`raceAfter`. `heuristic-blindgoad` turns it off; `BaselineConfig()`
turns it off.

**A lone blocker their board can answer (#6791).** With
`Config.CrackBackAnswered` (on, `crack_answered.go`) an opponent whose
swing the creatures at home stop is asked again with any one of them gone,
when it has an activated ability on the battlefield that removes that
creature, deals it enough damage or phases it out, and that it can pay for
on its next turn: a planeswalker's loyalty by then, or mana up to the
lands it controls. A walker that activates on any player's turn (Teferi,
Master of Time) adds its best plus once for each turn until then. If the
swing then kills the bot, by life or by commander damage (CR 903.10a), the
opponent counts as one who could kill it. So at 16 commander damage from
an 8/8 flying Atraxa, with Teferi beside her, the bot's second flying
blocker stays home. The race and the attrition exchanges read the
crack-back as lethal in the same case, but only when their own swing opens
it. A removal spell in a hand is not guessed at.
`heuristic-without:CrackBackAnswered` turns it off; `BaselineConfig()` turns it off.

**The crack-back reads team growth (#7546).** With
`Config.CrackBackTeamGrowth` (on, `crack_back_growth.go`) an opponent's
attackers swing as big as the best of its own activated growth rows makes
them on its next turn: a declared `team_counters` or a `team_pump` with
power (and its toughness and keywords), narrowed by the row's subtype and
minimum-power fields. The row is activated as often as the seat can pay.
The mana is what its noncreature permanents make, tapped or not (only
the untapped ones on its own turn). Its creatures don't count, since the
crack-back has them all attacking. A sacrifice clause is paid from the
row's `sacrifice_options`, noncreature permanents only, and a Treasure
sacrificed that way makes no mana: Olivia, Opulent Outlaw beside six lands
and five Treasures counts twice, and with one Treasure not at all. A row
that taps or sacrifices its source, or costs life, cards, counters or
energy, counts once. Left out: a row with X or no mana cost, a
per-creature pump, a spent or barred row, and a creature with no power
before the growth. It applies to the keep-home price, the wide swing, the
dead-anyway swing, tap costs, the lookahead, the race's `raceAfter`, the
attrition wait, the low-life picks (`stopsNextKill`) and the
"this commander makes its seat's swing lethal" removal read. The block
side's next swing (`swingAfter`, `nextAttackLethal`) still reads power as
it is. `BaselineConfig()` turns it off; `heuristic-without:CrackBackTeamGrowth`
seats today's heuristic without it.

**The crack-back reads beginning-of-combat counters (#7692).** With
`Config.CrackBackCombatCounters` (on, `crack_back_combat.go`) an opponent's
attackers swing with the +1/+1 counters its own `your_combat` rows put on
them first: a declared `team_counters` (Hakbal of the Surging Soul's Merfolk,
Hollowhenge Huntmaster's two on each creature) or
`team_counters_source_power` (Ouroboroid's own power). The printed numbers go
on first, so a source whose power is the number counts them. Each placement
gains the `extra_plus_one_counters` its controller's permanents declare and is
then doubled by each `doubles_plus_one_counters`. Ouroboroid at 9 power beside
Doubling Season makes a team of 9, 9 and 3 power one of 27, 27 and 21. The rows
are free and fire once, so nothing is paid. On the opponent's own turn they
count until they have resolved, and not from there to combat damage.
`CrackBackTeamGrowth` reads activated rows only, so no row counts in both; what
a seat could activate before combat to raise Ouroboroid's number is not
counted. It applies wherever the team growth does. The bot's own rows are
read elsewhere: `PriceCombatCounterCasts` (#7671) prices a creature cast before
its combat by the same declared `team_counters`, but not yet by
`team_counters_source_power`. A row with a condition or a
cost (Loyal Guardian, Sentry Bot) declares nothing. `BaselineConfig()` turns it
off; `heuristic-without:CrackBackCombatCounters` seats today's heuristic
without it.

**The crack-back reads loose Equipment (#9811).** With
`Config.CrackBackEquips` (on, `crack_back_equips.go`) an opponent's
Equipment counts in its next swing when it isn't on one of the counted
attackers: unattached, or left on a creature that is gone or not attacking.
It goes onto the seat's best attacker while the seat's next-turn mana pays
the equip costs, the largest grant first. That mana is the same as for team
growth and isn't shared with the growth rows. The best attacker is the
hardest to block (can't be blocked, flying, menace, trample), then the
biggest, and the grant's power, toughness, keywords and "can't be blocked"
go with it. Grants come from the static rows (`readAttachGrant`). Left out:
a grant that lowers toughness (Skullclamp), and an equip row with X or with
any cost besides mana. In look18's audit (seed 1018206, turn 11) a race at
5 life read Aurelia's 4 and missed the Loxodon Warhammer beside her, which
her seat equipped the next turn. It applies wherever the team growth does.
`BaselineConfig()` turns it off; `heuristic-without:CrackBackEquips` seats
today's heuristic without it.

**A creature kept home that protects nothing (#7640).** Three switches
(on, `home_worth.go`) drop the charge for leaving home where nothing at
home helps. What the attack is worth, and what a block costs it, are
priced as before.

- `BorrowedCreaturesAttack`: a creature the bot controls until end of turn
  is no blocker on the opponents' turns and no attacker next turn, and is
  sent when the planner leaves it out. The view has no field for how long
  a control lasts, so it is read off this turn's log: the control entry,
  and the ability label or declared `threatens` of what resolved with it.
- `TurnCreaturesAttack` (#8702, `turn_creature_attack.go`): a permanent
  that is a creature only this turn (`creature_this_turn_only`: a crewed
  Vehicle, an artifact Bello, Bard of the Brambles animates) blocks nothing
  on an opponent's turn either. When the planner leaves it out it attacks
  the seat its damage is worth most among those where no set of untapped
  creatures able to block it kills it. One whose {T} makes mana, without
  vigilance, stays out, and so does an attack that costs mana.
- `DoomedKeepsNothing`: with one opponent left whose next swing kills the
  bot through every blocker it could have, an attacker is charged nothing
  for leaving and the flat reserve is off. Attackers already declared and
  creatures in hand the open mana casts count as blockers. The opponent may
  hold back, so the kill must stand without the weakest quarter of its
  attackers, and two swings by everything the bot can send must reach that
  opponent's life.
- `ReserveReadsGoad`: the flat reserve is off when the bot goaded every
  creature that could otherwise attack it.

`heuristic-without:<Switch>` turns one off; `BaselineConfig()` turns all
three off.

**The swing that stops a token burn (#7640).** With `Config.SwingAtLethalBurn`
(on, `attack_enter_burn.go`) the bot asks whether one opponent's free token
makers and creature-enter damage kill it next turn (Krenko, Mob Boss beside
Purphoros, counted as `BlockCountsEnterBurn` counts them). No blocker stops
that, so when it does the bot swings at that opponent, biggest attackers
first, if the swing kills the opponent however it blocks, or leaves it alive
only by blocking with creatures whose deaths bring the burn below the bot's
life (a Goblin that dies is one token fewer). It sends no more than that
takes. If blockers that cost no burn are enough to keep the opponent alive,
the attack is priced as before. A maker that costs mana is not counted, nor is
an attack that does.
`heuristic-without:SwingAtLethalBurn` turns it off; `BaselineConfig()` turns
it off.

**No second goad by the bot (#7253).** With `Config.GoadSkipsGoaded`
(on, `goad_regoad.go`, #3615 judged25) a goad at a creature the bot has
already goaded is worth nothing. Goad lasts until the goading player's
next turn, so the second goad ends with the first and adds
no attack. A goad-only row ("Goad target creature.", Laurine, the
Diversion) drops such a pick, and a goad trigger prices it at nothing. A
creature goaded only by another seat keeps its price: the bot's goad adds
the bot to the seats it must not attack. Without it Laurine paid {2} and
a sacrifice to goad Nelly Borca again. `heuristic-regoad` turns it off;
`BaselineConfig()` leaves it off.

**The focus bonus by the attacker's damage.** `FocusBonus` (1.00) is
the pressure the rotation puts on one seat. Flat, a 1/1 Goblin's poke at
the focus seat earned three times its own damage. With
`Config.FocusByDamage` (on, `attack_focus.go`) the bonus is
`FocusBonus` times the attacker's power over `Config.FocusFullPower`
(4), at most the whole bonus; an infect point counts as four, the share
of the poison budget it is. `heuristic-flatfocus` turns it off;
`BaselineConfig()` turns it off.
