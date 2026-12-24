# AI bot seats (S31)

A bot is a seat at the table with no browser attached. A goroutine on
the server watches the room, asks a policy which of its legal moves to
make, and dispatches it down exactly the path a WebSocket client's
action takes — so a bot's move is one `seq`, one snapshot and one replay
line, the same as yours. Its undo entry is a barrier: nobody, the admin
included, can take a bot's move back or undo past it
([ADR 0194](decisions/0194-snapshot-only-what-someone-can-undo.md)). An
improvisation (below) is the exception, and anyone can undo it.

This page is the player-facing guide: how to add one, what the tiers
and decks are, and what a bot will and will not do. The architecture,
and the reasoning behind every decision below, is in
[ADR 0033 — AI bot seat](decisions/0033-ai-bot-seat.md); the eval loop
and decision harness that measure and tune the model tiers — decision
logs, the position suite and the bot-vs-bot arena — are in
[ADR 0052](decisions/0052-bot-decision-harness-and-eval.md). The HTTP
surface is specified in [docs/lobby.md](lobby.md); the chat and view
fields are in [docs/protocol.md](protocol.md).

A seat you run yourself, played by an AI agent through MCP rather than
by the server, is a different thing: see [docs/mcp-seat.md](mcp-seat.md).

> **What is actually wired today.** All four tiers and all four
> curated decks are reachable from the lobby. `random` and `heuristic`
> need nothing but the binary; `assisted` and `strong` call a model,
> and a server with no model endpoint configured reports them
> unavailable — with a reason the picker shows — rather than offering
> a seat that would play the heuristic under a model tier's name. See
> [the model endpoint](#the-model-endpoint) for the one environment
> variable that turns them on.
>
> **Improvisation is live on the model tiers.** An `assisted` or
> `strong` bot that casts a card the rules engine cannot run will
> apply the card's text **by hand**, announce it in chat, and leave it
> undoable by any player for free — see
> [below](#improvisation-and-why-an-undo-is-free) for exactly when,
> and for the one environment variable that turns it off. `random` and
> `heuristic` never improvise: neither has a model, and reading a
> card's oracle text is the whole job.

---

## Adding a bot

**Any player already seated at an unstarted table can add one** — this
is not an admin chore. Admins can too, and a spectator cannot: a
spectator's session carries the game ID but not a seat, and the
request is refused with a 403.

In the lobby, an open seat grows an **add bot** control. It opens a
small picker with two dropdowns — tier and deck — and the seat appears
immediately, filled, with a **BOT** chip. A bot seat carries a real
deck, so it satisfies the "every seat has uploaded a deck" gate and
**Start** lights up exactly as if a human had joined and uploaded.

Removing one is the same control in reverse, on the bot's seat, and
works only while the game is unstarted. Removing a bot closes the gap
in seat numbering, which is why the API keys the delete on the seat's
**player UUID** rather than its index — an index is a value the client
would have to re-read between reading it and using it.

### Seat arithmetic

**Bots take real seats.** The table holds four, so a seated human can
add **at most three**. There is no way for a player to make a
four-bot table: making one would require a fourth bot in the seat the
requesting human is sitting in.

A four-bot table is reachable only through the admin path (`POST
/games` is already admin-only, so an admin can create a table and fill
all four seats). That is deliberate — the all-bot table is the
engine's fuzz harness, not a player flow.

One human plus one bot is a legal game (`MinPlayers` is 2) and is the
solo-practice case.

### Under the hood

| | |
|---|---|
| `GET /bot/options` | What the picker renders from: the tier list and the deck catalog. Game-independent, so the client fetches it once. |
| `POST /games/{id}/seats/bot` | `{tier, deck}` — or `{tier, format, source}` to paste a decklist instead of naming a curated one. 201 with the updated game. |
| `DELETE /games/{id}/seats/bot/{player_id}` | While unstarted. 200 with the updated game. |

The deck travels exactly as it does for a human's upload: the same
`ParseText` → `Resolve` → `Validate` pipeline, the same 422 violation
shape. A bot cannot be seated with a deck you could not have uploaded
yourself, and a curated deck that rots — a renamed card, a new ban —
fails loudly at the same place a human's would rather than silently
seating a broken library.

Full request and response shapes, and every error code, are in
[docs/lobby.md](lobby.md#get-botoptions-s31).

### Lifecycle

`Start` launches one runner goroutine per bot seat. A runner exits on
its own the moment the game leaves the active state, so the end of a
game needs no explicit stop. Deleting a game and shutting the server
down both cancel the runners and wait for them. When the admin undoes
past the end of a game (ADR 0057) the lobby starts the bots and
stand-ins of that table again (`lobby/reopen.go`), unless it is archived.

`Start` **subscribes the seat to the room before it returns**, on the
caller's goroutine rather than on the runner's. That is what makes
"the bot is seated" a fact you can order other things against: nobody
schedules the runner goroutine, so a subscription taken inside it left
a window — as wide as a loaded machine cares to make it — in which a
commit reached every other seat at the table and not this one. The
runner would still see the *effect* of that commit, because its first
look is at the live game rather than at a payload; what it lost was the
WAKE. A seat that wants nothing from a window parks until the next
commit, so a commit that landed in the window is one it would never be
woken for, and the last bot seated at a busy table could sit out the
rest of the game (#938).

**A bot survives a deploy.** `is_bot`, `bot_tier` and `bot_deck` ride
both the engine snapshot and the persisted lobby metadata, and the
lobby's restore path relaunches a runner for every bot seat in a game
that came back active.

---

## The four tiers

> **The model tiers are not the stronger ones yet.** Until an arena run shows
> `assisted` or `strong` at or above the heuristic, the picker labels both
> "(experimental)" with their measured result, and `heuristic` is the
> default (#3341). Tier names run weakest-first in the picker's order, not
> in strength. Drop the label from `tierCatalog` in
> `server/internal/aiseat/tier.go` when a measurement justifies it.

The tier is the difficulty slider, set per bot at add time and shown
on the seat's chip. All four names are declared by the API from the
first release so the wire shape never changes as policies land.

| Tier | Plays | `MaxThink` | Needs |
|---|---|---|---|
| `random` | Picks uniformly among its legal moves. | 2s | nothing |
| `heuristic` | Scores the board and plays the best move it can see. Free and deterministic. | 2s | nothing |
| `assisted` | The heuristic, with a model consulted on the close calls. **Experimental**: it lost 58 of 60 games to the heuristic (#3059), so the client defaults to `heuristic` and the picker labels it so. | 2s | a model endpoint |
| `strong` | A model on every window that survives the rules filter, over a wider candidate list. **Experimental and never measured**; it may play worse than the heuristic. | **5s** | a model endpoint |

`MinThink` is 700ms for every tier: a fast decision is held so the
table does not feel precognitive. A seat whose only legal move is to pass has no decision to hide, so it
passes without the hold (#2898); the stack hold below still applies. `MaxThink` is a hard deadline, not a
target — on expiry the runner takes the fallback answer and logs the
miss. **The table never waits on a model.**

**The table's own pace setting overrides both, per decision.** ADR
0075's host controls add a `bot_pace` table setting —
`fast` / `normal` / `slow` — and the runner re-reads it before every
single decision a bot makes, not once when the seat was added, so a
host changing it mid-game is live on the bot's very next move:

| Table pace | `MinThink` | `MaxThink` | Stack hold |
|---|---|---|---|
| `fast` | 0 | 2s | 0 |
| `normal` (default) | 700ms | 2s | 2s |
| `slow` | 2s | 8s | 3s |

The **stack hold** ([ADR 0119](decisions/0119-a-stack-you-can-follow.md)
§2) is how long another seat's spell or ability must have been on top
of the stack before the bot passes on it, so the people at the table
can read it. It is measured from the commit at which the bot first saw
the item, and it overlaps `MinThink` rather than adding to it. Since
[ADR 0143](decisions/0143-gameplay-settings-overhaul.md) §2.6 the
people at the table hold for the same time: the host's control is
called **Table pace** in the client, and each person's auto-pass reads
its hold from this same setting (`client/src/lib/stackHold.ts`
`STACK_HOLD_BY_PACE`, which a client test pins to `botPacePresets`). A bot
passes on its own item at once (CR 117.3c), and if the top of the stack
changes while it waits it decides again. Every seat measures from about
the same moment, so a table of bots holds once, not once per seat. A
seat built with a hand-made `Config` (tests) or stepped in lockstep
(`boteval arena --lockstep`) never holds.

`strong`'s longer 5s deadline is never shortened by the table pace —
a `fast` table still gives a model-backed seat its full budget, and
`MaxThink` is always the larger of the table's preset and the tier's
own deadline. Only `slow` (8s) lengthens it further. A game whose
settings were never given a pace (an old snapshot, or a raw `Game`
built outside the normal lobby path) behaves exactly as before this
setting existed.

Those `MaxThink` figures are sized for a hosted model. A model running
on your own hardware is usually slower than either, so the deadline is
a deployment setting (`CMDCTRL_BOT_MAX_THINK`) and defaults to **20s**
when a local endpoint is configured. Getting this wrong is quiet
rather than loud: a model that never answers in time means the
heuristic plays every window while the chip still says `assisted`. The
server logs `bot model call TIMED OUT` per window when that is
happening, and the funnel counts it separately from an outage.

**`random` is not a joke tier.** A four-`random` table playing
unattended is the cheapest rules-engine fuzzer this project will ever
get. Its first hour of unattended play found four engine bugs, two of
which had been wrong in every human game for months. It is not an
opponent; it is a warm body.

**`heuristic` is the safety net under everything above it.** It is the
fallback whenever a model call times out, errors, or returns an
unusable answer, which is why it had to be built before the model
tiers and why it must stand alone.

### What a bot gives up

**A prompt that asks a bot to name cards in its own hand is scored by
what the answer KEEPS**, so the bot pitches the cards it values least
rather than the first ones it happens to be holding. Every effect
discard arrives as that one prompt — Mind Rot's forced two, a loot's
discard after the draw, a rummage's before it — and the valuation is
the same one the cleanup-step discard to hand size uses, so "the worst
card in hand" means one thing wherever a bot has to give a card up.
Keeping is never worth less than nothing, so a prompt that says "up
to" is answered with as few cards as it will accept.

The rule is about giving cards up, and it reads every hand prompt that
way: asked to name a card from hand for something *good* — "you may
put a land from your hand onto the battlefield" — a bot names its
worst one, or, where the prompt allows it, declines.

**A prompt that asks a bot to name cards in its own library is scored
by what the answer TAKES (#1831)** — the opposite sign. Every such
prompt is a look at the top of the library that moves the named cards
somewhere the bot wants them: into its hand (Horn of the Mark, Explore
the Vastlands), onto the battlefield, or under a hideaway land. So the
bot takes the most valuable card it may, by the same valuation the
library search uses; "any number" takes them all, and a "you may" is
never declined while there is a card to take. Which sets are legal
(Explore the Vastlands' "a land and/or an instant or sorcery") is the
enumerator's business, so the bot only ranks the answers it is offered.

A prompt over anything else (the battlefield, a graveyard, an
opponent's hand or library) carries nothing on the wire that says what
naming a card costs, so the bot takes the first answer offered.

**Banding ([ADR 0224](decisions/0224-banding.md) §6, #5723).** The bot
never forms a band. It blocks a creature in a band (`attack_band` on the
view) only when it is otherwise dead this combat, and then counts the
damage the block stops from the whole band, since blocking one member
blocks them all (`aiseat/heuristic/banding.go`). A damage division that
banding hands it (`damage_assignment.banding`, CR 702.22j-k) is answered
with the enumerator's first split, which for such a prompt is the one
that loses it the least (`legal.CanonicalDamageSplit`).

### Automatic answers are for people (ADR 0127)

A person can tell the server to answer a repeated prompt for them —
"never pay for Rhystic Study", "always draw two off Consecrated Sphinx"
([ADR 0127](decisions/0127-answering-repeated-prompts-for-you.md),
`set_auto_answers`). Bots do not use it. A bot answers its own prompts
through the enumerator, as it always has: the enumerator never offers
`set_auto_answers`, the server refuses rules for a bot seat, and the room
checks that a seat is human before it answers anything for it. A
person's automatic answer reaches a bot as an ordinary state change and
an `auto_answer` log line.

The same holds for a remembered trigger order ("use this order again",
#3016, ADR 0018's eighth amendment). A bot orders its triggers from the
heuristic at no cost, so it is never offered the `remember: true` answer
and never sends `forget_trigger_order`; the server ignores `remember`
from a bot seat, which therefore never has a memory. An agent seat (MCP)
is offered one extra move on a keyed trigger-order prompt, "…, and use
this order again", since it pays for every prompt in tokens.

### What a bot answers when somebody else's card asks (#796 / #568 / #929)

Three prompt shapes reach a bot seat from a spell or ability it does
not control, and none of them is a card-from-hand pick, so the section
above does not price them.

**A free yes/no at resolution (`confirm`, #796).** `MayChoice` is the
"you may [do X]. If you do, [Y]" a resolving effect asks — Eden's
sacrifice, Mask of Memory's optional draw, Combustible Gearhulk's
question to its target. It rides the existing `confirm` kind, so the
policy is the one `confirm` already has: both branches are offered, the
accept branch carries whatever life the card charges as
`LegalMoveView.cost.life`, and the DECLINE is the kind's always-legal
answer. A bot therefore never takes a life payment it cannot see the
price of, which is the #547 rule pointed at a prompt instead of an
activated ability.

**An option pick (`option_pick`, #568).** "Choose one of the
following", addressed to any seat: Torment of Hailfire's three-way
question, and the pile a Fact or Fiction chooser takes. Every branch is
enumerated, in the card's printed order, and each carries its declared
life cost — so "lose 3 life" and "discard a card" are priced
differently and a bot at 3 life is not handed a way to kill itself for
free. **The first option is the always-legal one**, by the kind's own
contract: an effect builds its option list out of what this seat can
actually do (CR 608.2), and the branch it puts first is one that never
fails ("lose 3 life", which needs no permanent and no card in hand).
A policy with nothing better to say takes it, which terminates.
When two options read the same and each names one card (Council's
Judgment over two Sol Rings, #7591), the move's label adds whose
permanent it is and its ID, `(controlled by Bob (seat 2), [id])` or
`(yours, [id])`; a card in a graveyard gets the ID alone.

**An option pick whose options cost mana (`option_pick`, #2854).**
Winter's Chill's "its controller may pay {1} or {2}" and Lim-Dûl's
Hex's "unless they pay {B} or {3}". A costed option is offered only
when the seat can pay it now (the enumerator asks the pay-unless
probe), and its move carries the price as `cost.mana`; the free option
is still first and always legal. The heuristic pays: every costed
option is worth more than paying nothing, and among them it takes the
cheapest by mana value, keeping the most mana for the rest of the turn
(`heuristic/costed_options.go`). On Winter's Chill that is the {1}
branch: the creature survives and deals no combat damage. An option
pick with no costed option keeps the enumerator's first answer.

**A villainous choice (`option_pick` again, #3140, CR 701.55).** The
player who faces it picks one of two bad options. The enumerator offers
both whatever the seat's board, because the rules let a player pick an
option they can't carry out (CR 701.55b); each answer carries its life as
`cost.life`, and the card adds `pick_options[].harm`, what the option costs
besides life and mana in cards (a card from hand is 1, a creature 2; zero
for an option that would do nothing to this seat right now). The heuristic
takes the cheapest loss: the life through `LifeCostValue` plus the harm as
that many cards in hand, and never an option that costs its last life
(`heuristic/villainous_choice.go`). A prompt whose options carry no harm
keeps the enumerator's first answer.

The same reader answers every "lose N life unless you sacrifice a creature /
discard a card" and "exile this creature unless you pay 2 life" (#7593,
Fandaniel, Braids, Torment of Hailfire, Morgul-Knife Wound). Those cards
declare the same two prices: the life, or the damage, as `life_cost`, and
`harm` from `effects.SacrificeHarm` for a sacrifice (the cheapest thing the
player could give up: 1 for a spare token, 2 for anything else), 1 per card
discarded, and 1 for a tapped creature or a permanent back in hand. A branch
that costs this player nothing ("let them draw a card") carries none, so it
wins. `harm` is coarse: a 7/7 and a 2/2 are both 2.

**Sacrifice, or hand the creature over (`option_pick` again, #7496).**
Custody Battle asks its host's controller every upkeep: sacrifice a land,
or an opponent gains control of the creature. The options say what each
gives up (`pick_options[].sacrifices`, `pick_options[].gives_source_to`),
and with `Config.PriceControlTax` (on, `heuristic/control_tax.go`) the
heuristic takes the cheaper loss: the creature at what losing it for good
costs, against its cheapest permanent of the named type, dearer while it
has fewer than `LandsWanted` mana sources and counted twice in its own
upkeep, because the question comes back. So a seat on three lands with
spells to cast gives up Knight of Glory 2/1 and keeps the land, and pays
for a 5/5 flier or out of nine lands. An option pick without the two
fields keeps the enumerator's first answer.
`heuristic-controltaxpaid` seats today's heuristic without it.

**A venture's next room (`option_pick` again, ADR 0203, #4096, CR
701.49b).** When two arrows lead on from the bot's room, the enumerator
offers both and each option names its room (`pick_options[].room`). The
heuristic prices the room by its key against the board it can see: Forge
only with a creature of its own to take the counters (otherwise the
required target is an enemy creature), Arena only with an enemy creature
to goad, Trap! highest, then Catacombs, Archives, Stash and Lost Well
(`heuristic/venture.go`).

**A nonbasic land type for the bot's own lands (`option_pick` again,
#7442).** March from Velis Vel's "Choose a nonbasic land type. Each land
you control of that type becomes a copy of target creature you control"
asks for the type as an option pick whose options are CR 205.3i's
nonbasic land types. With `Config.LandTypePickCountsOwn`
(`heuristic/land_type_pick.go`) the heuristic names the type the most of
its own lands have, reading each land's subtypes after the dash ("Urza's"
with Urza's Mine and Urza's Tower out, where Cave animates nothing).
Only a prompt that says "nonbasic land type" is read this way: Illusionary
Presence's "choose a land type" is about the defending player's lands.
`heuristic-landtypefirst` turns it off; `BaselineConfig` leaves it off.

**A choose-a-player prompt (`option_pick` again, #929).** "Choose a
player" / "choose an opponent" — Gluntch, Skullwinder, Slithermuse —
is an option pick whose branches are SEATS, one option per eligible
player, labelled with that player's name. Nothing is hidden and
nothing costs life, so there is no price to read; what decides the
answer is the ORDER, and the order is the policy: **the eligible seats
are offered most life first**, ties by seat, so the always-legal first
offer a policy takes with nothing better to say is the player with the
highest life total. `Game.QueueChoosePlayerForEffect` does the
ordering, which is why there is no second copy of this judgement in
`internal/aiseat`.

It is a legality-and-termination policy, not a strength one, and the
weakness is worth naming: the best pick is frequently not the
highest-life seat (Slithermuse wants the opponent with the fullest
hand; Skullwinder wants the one with the worst graveyard). A card
whose clause makes that gap matter should change the ordering the
prompt is queued with, not teach a policy to special-case the card.

**A target of somebody else's spell or ability (`pick_target`, #2055).**
"Target creature of an opponent's choice" (Nova Pentacle, Evangelize,
Arena) asks the bot to choose a target for an effect it does not control;
the prompt's `pick_target.chosen_for` names the controller, and its legal
set is judged for that controller. The enumerator offers it like any
other pick_target. The heuristic gives up the least
(`opponentsChoiceValue`, `heuristic/moves.go`): a permanent of its own is
priced at what losing it costs and a card the controller would get back
from their graveyard at what it is worth, so the worst of them is chosen;
anything else (a creature or a player for a damage effect) is priced as
the bot's own pick would be, which aims the effect away from itself. When
the bot is the CONTROLLER, its enumerator names no target for such a
clause and the "which opponent" question is the choose-a-player prompt
above.

**A pick the bot makes for itself that hurts what it picks
([#4249](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4249)).**
The Abyss and Magus of the Abyss ("destroy target nonartifact creature
that player controls of their choice") are chosen by the player whose
upkeep it is. On the controller's own upkeep that is the controller, so
the prompt has no `chosen_for`, and `targetsValue` gave every permanent
the bot controls the same flat `OwnPermanentTarget`: it destroyed
whichever creature was listed first, its best one included. The clause is
now declared `Harmful` (`effects.Harmful`, `game.TargetSpec.Harmful`),
which the prompt carries as `pick_target.harmful`, and the heuristic
prices such a pick with `opponentsChoiceValue` for itself: a permanent of
its own costs what losing it does, so the least valuable creature goes,
and a legal permanent of an opponent's, when there is one, still comes
first. The opponent's-upkeep case (`chosen_for` set) is unchanged.

The flag also rides the cast-path clause views (`legal_targets` and
`clauses` of a card, an alternative cost, a mode and an activated row,
[#4314](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4314)), and
`pricedTargetsHarm` (`heuristic/harmful_target.go`) prices a pick of the
bot's own permanent in such a clause with `opponentsChoiceValue`, so
Simulacrum ("deals that much damage to target creature you control")
and Plague Belcher's enters trigger (two -1/-1 counters on "target
creature you control") go at its least valuable creature. A casting that
can only hurt the bot's own permanent now scores below what it did, so
the bot casts such a spell less often. Only those three clauses use the
flag today; a new self-harm clause (one the controller must aim at their
own permanent, never one that may also be aimed at an opponent's) declares
it the same way. A blink (Cloudshift, Ephemerate) is not harmful.

**A pile split** needs no policy of its own. Its first half is an
ordinary `choose_cards` prompt over public, revealed cards, so the
existing card-set enumeration offers the subsets — including the empty
pile, which is this prompt's always-legal answer — and its second half
is the option pick above, two branches, each labelled with its pile's
size. A heuristic that takes the first offer splits and then takes
pile one; that is a weak split rather than an illegal one, and it
terminates, which is the bar this list exists to clear.

The general rule behind all four: a prompt from somebody else's card
carries nothing on the wire that says what an answer is WORTH beyond
its declared cost, so a bot prices what it can see and takes the first
offer otherwise — the same posture the paragraph above takes for a
prompt over anything but the bot's own hand.

**Which permanents untap (`untap_choice`, #826, CR 502.3).** The one
card-set pick whose sign is never in doubt. Under a Winter Orb or a
Static Orb the untap step stops and asks the active player which of
their permanents untap, and a permanent the bot names is a permanent it
gets back — so the heuristic scores an answer as the total
`permanentValue` of the cards it names and takes the best, the same
valuation the sacrifice prompt uses with the opposite sign. That
settles the count as well as the choice: untapping is never worth less
than nothing, so a bot under a cap takes a full legal set rather than a
short one, and among full sets the most valuable.

It is a greedy pick over legal sets, not a plan — the bot does not know
which colours its hand will want three spells from now, and the wire
carries nothing that would say. What it does guarantee is that the
answer is always legal and the table always moves: the enumerator
offers only sets the engine accepts (the cap solver runs inside
`ChooseCardsPickLegalLocked`), and this is the one prompt that can open
in a step where nobody holds priority, so a seat with no answer here
would stop the game outright rather than merely stall its own turn.

**Riot and unleash (`entry_riot`, and `optional_replacement` with
`entry_keyword: "unleash"`, ADR 0109 §10).** Riot takes haste when the
creature enters during the bot's own turn before attackers are declared
and could attack (it has no defender), and the +1/+1 counter otherwise.
Unleash always takes the counter, unless it is an opponent's turn and the
entering creature would be the bot's only untapped creature, which a
counter would stop from blocking (CR 702.98a). See
`aiseat/heuristic/riot.go`.

**Read ahead (`entry_read_ahead`, #2123).** The bot starts every
read-ahead Saga on chapter I, so it gets every chapter the Saga prints.
It has no measure of when trading the skipped chapters for tempo is
worth it. See `readAheadValue` in `aiseat/heuristic/choices.go`.

**What an entering attacker attacks (`entry_attack_target`, CR 508.4).**
The bot sends a creature that enters tapped and attacking (Kira Nerys,
Firebrand) at the opponent with the least life, skipping a seat that
can't lose for life, and on a tie keeps it with the attack it already
made (the first option). Planeswalkers and battles are offered but never
preferred. See `entryAttackTargetValue` in `aiseat/heuristic/choices.go`.

With `Config.PriceEntryAttacks` (#7552, `entry_attack.go`) that question is
priced as the attack it is, and so is the same question asked as an
`option_pick` with `control_purpose: "attack"` (Arthur, Marigold Knight,
Winota, Joiner of Forces and every other "put onto the battlefield attacking"
card). No rule read that one, so every answer scored 0 and the first listed
opponent was attacked: 3 of 3 in data53, once into an untapped 13/13 and 9/8
with another seat open. Each prompt now names its defenders and shows its
chooser the attacker as `subject`. A seat is worth `attackValueOf` with its
best block, a kill the attackers already sent do not make alone, the crown and
the creature's hit triggers, plus up to `FocusBonus` for how close it is to
dying; a seat already dying to those attackers scores last. A planeswalker is
worth `walkerAttackValue`. With no attacker on the wire (a token not yet made)
the least life decides, as before. Off with
`heuristic-without:PriceEntryAttacks`.

**A secretly chosen opponent (Stalking Leonin, #7553).** Its reveal exiles
an attacking creature only if the player it secretly chose controls it, so
naming a seat that never attacks wastes the card. No rule read the prompt and
the first listed opponent was named, 8 of 8 in data53. The prompt now carries
`control_purpose: "defense"` (Guardian Archon's too), and
`Config.PriceDefensePicks` (`defense_pick.go`) names the opponent with the
most power to attack with, evasive power counted again, and on level power the
one the threat model reads as closest to winning. Emissary of Grudges turns a
spell back on the player chosen, so it declares `"harm"` and
`PricePlayerChoices` names the leader. The runner narrates no answer to a
secret prompt: its label is the answer, and "the biggest attacker" is nearly
one. Off with `heuristic-without:PriceDefensePicks`.

**Sending a commander home (`commander_return`, [ADR 0115](decisions/0115-commanders-die.md),
CR 903.9a).** When the bot's commander has been put into a graveyard or
exile, the state-based action asks its owner whether it goes to the
command zone. The bot says yes, unless the prompt's `playable_from_zone`
is set, meaning it could cast the commander from where it is (escape,
flashback, an adventure in exile). Then it says no and leaves the card
there (owner decision 2). The model prompt names the card and says when
it is castable where it is. Since ADR 0115 PR 3 this is how a destroyed,
sacrificed, countered, discarded, milled or exiled commander is asked;
the `optional_replacement` above is left for a commander headed for a
hand or a library (CR 903.9b). It also says no while the commander is owed
a return to the battlefield (`CommanderAwaitsReturn`, #7784): a delayed
trigger in `delayed_triggers` whose label is a return and whose `cards`
names it (Disorder in the Court, Otherworldly Journey, Flickerwisp), unless
an opponent's return puts it "under your control", or a waiting trigger in
`pending_triggers` from the commander itself labelled "… — return it" or
"… — return <its name>" (Supernatural Stamina, undying). Sent home, it would
be a new object (CR 400.7), the return would find nothing, and the next cast
from the command zone would cost {2} more (CR 903.8). Off with
`heuristic-without:CommanderAwaitsReturn`.

**The other "may" replacements (`optional_replacement`, `entry_pay_life`,
`copy_target`, #2390).** Until #2390 the heuristic said yes to every
optional replacement, so once dredge (#2388) used that prompt a bot with
a dredge card in its graveyard dredged on every draw. Each one now has an
answer of its own (`aiseat/heuristic/replacement.go`, `dredge.go`):

- **Dredge** (the prompt carries `dredge`, the N it mills, and the card in
  `source`). The yes is worth the card in hand, plus `DredgePlaySoon` if
  the bot could play it this turn or next, plus N milled cards at the mean
  fuel value of the bot's graveyard (so a graveyard it casts from makes
  milling worth more), less what the card was worth in the graveyard. A
  spell that declares it takes land cards back to hand
  (`returns_lands_to_hand`, Life from the Loam 3) also adds a land in hand
  for each land card in the graveyard and each the mill is expected to
  find, up to that number (`Config.DredgeCountsReturnedLands`, #6764). The
  no is the draw, priced at the mean value of the cards the bot has already
  seen from its library, so a bot short of lands values its draw higher. A
  dredge that would leave fewer than `DredgeLibraryFloor` (10) cards in the
  library is declined, whatever it returns. The Necrobloom's grant names no
  card; the bot prices it as its best land card in the graveyard.
- **A commander headed for a hand** (CR 903.9b; the prompt sets
  `playable_from_zone`): no. In hand it is cast without the commander tax,
  which is owner decision 2 of ADR 0115 applied to the one zone a commander
  can always be cast from. That includes the question asked before a cost
  is paid (ninjutsu, "return a creature you control to its owner's hand",
  Daze's alternative cost), which says where the card is going since #2420.
  Headed for a library: yes.
- **Library of Leng and Moonlit Meditation**: yes. Leng's prompt does not
  name the discarded card (it is in a hand), so the bot cannot price it, and
  keeping a card beats losing it. Moonlit Meditation enchants a permanent
  the bot chose, and the copies are the Aura's only text.
- **A "may" redirection to the bot** (#2056, Blood of the Martyr's "you may
  have that damage dealt to you instead"; the prompt carries
  `redirect_amount`, `redirect_from` and `redirect_to`): yes only when the
  damage would destroy a creature the bot controls (its toughness less the
  damage already marked) and the bot's life stays at or above
  `phyrexianLifeFloor` (10) after paying it. An opponent's creature, a
  creature that survives the hit, or a price below the floor is a no.
  Deathtouch and indestructible are not read, so it errs toward keeping the
  life.
- **Unleash**: unchanged, see riot and unleash above.
- **A shockland's "pay 2 life"** (`entry_pay_life`): the pay move now carries
  its life as `cost.life`. The bot pays only when the untapped land lets it
  cast more before the land would untap anyway (spells and its commander on
  its own turn, instants and flash otherwise), and only when the mana is
  worth more than the life at `LifeCostValue`'s price, which rises steeply
  near death. At 2 life it never pays 2. With `Config.ShockPayNeedsTarget`
  (#7378, judged36), a hand card whose spell needs a target it has none of
  now (`handCardHasNoTarget`, as the land drop reads it since #6625) buys
  nothing: on turn 1 Hallowed Fountain paid 2 life for Path to Exile with
  no creature on the table. Off is the arena's `heuristic-shockpaysblind`.
- **"Enter as a copy of"** (`copy_target`): the most valuable permanent on
  offer, as the bot's own. It used to take the first answer, which declines,
  so a Clone entered as a 0/0 and died. A legendary permanent the bot
  already controls is passed over (the legend rule keeps one), which is
  weaker than Spark Double but never a dead copy.

Mox Diamond, the reveal lands, the sacrifice lands and devour have prompt
kinds of their own (`entry_discard_from_hand`, `entry_reveal_from_hand`,
`entry_sacrifice`), priced in `choices.go`, and never reached the old
default. So does ADR 0170's `entry_choose_permanents` (Phylactery Lich's
artifact, Sin's "any number of" countered permanents): the card sends its
recommended pick as `choose_suggested`, and the bot scores overlap with it
exactly as it scores a proliferate (`proliferateValue`). The enumerator
always offers the suggested set, so it survives the subset cap.

**Devour (`entry_sacrifice` with `devour`, CR 702.82a, #2419).** "You may
sacrifice any number of creatures; it enters with N +1/+1 counters for
each" is the one sacrifice prompt whose empty answer is legal, so the
bot prices each creature on its own (`heuristic/devour.go`): N counters
at `Weights.Power + Weights.Toughness` each, plus what the creature's own
"for each creature it devoured" ability pays per creature (a card at
`drawValue` for Skullmulcher, `Weights.Life` per point for Marrow
Chomper), minus what the creature is worth on the board, a premium for a
nontoken (`DevourPermanent`), and a large one for its own commander
(`DevourCommander`). A set is the sum of its creatures, so the bot eats
every creature worth less than its counters and stops there; tokens go
first, and a 1/1 token is only eaten for N of two or more. The
enumerator orders the pool cheapest first, so the best set is always
among the offered prefixes. The fixed-count sacrifice lands carry no
`devour` and keep the cheapest-set rule.

**Whom to give it to (`entry_controller`, ADR 0102, CR 614.12a).** "This
enters under the control of an opponent of your choice" is offered as
one answer per opponent. The heuristic reads the prompt's
`control_purpose`: a harmful permanent (Captive Audience, Xantcha) goes
to the opponent with the highest `SeatEval.Strength`, a helpful one
(Pendant of Prosperity) to the lowest. It does not use `Threat`, which
ranks a seat by how close it is to dying — "your life total becomes 4"
costs a seat at 5 life almost nothing.

**What an Aura enchants (`aura_host`, #3158, CR 303.4f).** An Aura put
onto the battlefield without being cast (Sun Titan's Animate Dead,
Replenish, a fetched Aura) is offered one answer per legal host. A card
in a graveyard is priced at its creature value whoever owns it, because
every Aura with a graveyard clause returns that card under the bot's
control: Animate Dead takes the best creature in any graveyard. A
permanent or a player is read the way an Aura spell's target is: an
opponent's creature as answered, the bot's own at `OwnPermanentTarget`
with its best creature first. An Aura that declares `purpose.aura`
(`"benefit"` or `"harm"`, #3309; the prompt carries it as `aura_purpose`)
is priced by it on a battlefield permanent, in the cast and here: a buff
(Rancor) is worth a quarter of the creature's value on the bot's own
and costs all of it on an opponent's, a curse (Pacifism) costs the value
of the bot's own creature and keeps the removal price on an opponent's.
`PriceAuraPurpose` turns it off. An Aura that declares nothing keeps the
old reading. The quarter is #6612's (`ShareAuraBenefit`,
`heuristic-fullaurahost` turns it off): at the whole value, All That
Glitters at +1/+1 on Thalia outbid Inspiring Overseer in hand. The
Aura's own card value prices what it adds, and the share only ranks the
hosts. The same issue declared `AuraBenefit` on 100 catalog Auras that
only help their host (Angelic Destiny, Eldrazi Conscription, the
Runemarks), which had been going on opponents' creatures.

**A flash permanent that is sacrificed at cleanup waits for the main phase**
(#3712). A card that prints "you may cast this spell as though it had flash;
if you cast it any time a sorcery couldn't have been cast, sacrifice it at the
next cleanup step" (Necromancy, Lightning Reflexes, Parapet, the Visions Auras)
rides the wire as `purpose.flash_cleanup_sacrifice`. Outside the bot's own
sorcery-speed window the bot declines its cast unless the permanent does
something before cleanup: an Aura on its own permanent with something on the
stack, an Aura on its own attacking or blocking creature, or a non-Aura at an
opponent's declare attackers (a blocker) or at declare blockers with its own
creature in combat. `HoldFlashSacrifice` turns it off
(`flash_sacrifice.go`).

**A creature cast for evoke, warp, dash or blitz is a body that leaves**
(#3802). The bot reads the alternative-cost key off the cast move (`evoke`,
`warp`, `dash`, `blitz`, and a bound offer such as `blitz-graveyard`) and
prices the cast as what it buys: the lasting board value of the creature is
taken out, its enters effect stays (it rides the card's purpose), a creature
that will attack this turn with haste (dash and blitz, and a warped creature
that has haste) is worth that attack when it is still ahead, a blitz adds the
card its death draws, and dash and warp, which keep the card, give back the
card the cast spends. So with the mana for both, the bot hard-casts a body it
wants rather than blitzing it, and still evokes Mulldrifter when the two cards
are the point or dashes a haste attacker when the swing is lethal.
`PriceTemporaryBodies` turns it off (`temporary_body.go`).

**A reanimation target is priced as the permanent it becomes** (#3161,
[ADR 0154](decisions/0154-auras-that-enchant-a-card-in-a-graveyard.md) Q5).
A spell that declares `reanimates` on a graveyard target entry (Reanimate,
Animate Dead, Dance of the Dead, Zombify, Beacon of Unrest, Dread Return,
Late to Dinner, Soul Exchange, Rewrite Regrets) puts the pick onto the
battlefield under its caster's control, so the pick is worth the creature's
value whoever owns the graveyard. Before, an opponent's graveyard was worth
`OwnPermanentTarget` and the bot's own `cardValue`, whose 0.6 "can't cast it
for a while" discount took 40% off exactly the expensive creature that
reanimation exists for. `PriceReanimation` turns it off (it needs
`PriceTargetPurposes`).

**A graveyard exile is priced by what it takes away** (#4559,
`PriceGraveyardExile`, `mana_sink.go`). A row that declares `exiles` on a
graveyard target entry (Lion Sash, Scavenging Ooze, Deluge of the Dead,
Feral Appetite) removes the pick, so `cardTargetValue`'s reading of a
graveyard pick as recursion is backwards for it: it priced exiling the
bot's own Baneslayer Angel at +8.09 as though the Sash returned it, and
every opposing card at the same flat `OwnPermanentTarget`. Now a card of
the bot's own costs `fuelValue`, what a cost that exiled it would charge;
an opponent's denies them `FuelIdle` (`FuelFloor` for a land), scaled by
`LeaderBoost`, since the bot cannot see what they can recast; and a pick
of the type `exile_grows` names (`permanent` for the Sash, `creature` for
the Ooze) adds a +1/+1 counter on the source at `Power + Toughness`. The
Sash then exiles an opponent's creature or land first and an instant for
next to nothing. The Ooze's life and the tokens Deluge and Feral Appetite
make are left unpriced, so their prices are floors. It needs
`PriceTargetPurposes`. Suffer the Past declares `exiles` on its card
clause (#7420): before, its picks of the bot's own graveyard were read as
recursion, and judged39 saw it cast for X=2 at the bot's own Cultivate
and Sol Ring for a net-zero drain.

**An exile that lends abilities is priced by what the bot gains** (#7588,
`PriceExileLends`, `exile_lends.go`). Hazel's Brewmaster gives every Food the
exiled creature card's activated abilities, but its pick was undeclared, so
it was read as recursion and the bot exiled its own Kopala, Warden of Waves,
over an opponent's Walking Ballista. Six cards now declare `exiles` and
`exile_lends` (the Brewmaster, Agatha's Soul Cauldron, Myr Welder, Patchwork
Crawler, Rex, Steward of the Harvest). On top of the graveyard price above,
the pick's best activated ability is worth `Power + Toughness`, each other
one a quarter of its share, and each permanent after the first that gains
them, up to four, a quarter more. An ability that declares no effect counts
half and mana 0.35. One that only changes its own body (a pump, a counter, a
keyword, a shield) counts nothing when no creature gains it. Nothing is
added when no permanent gains the abilities now or by the same effect, when
the source has left, or when a card of that name already lends. The bot's
best creature card is charged what a reanimation spell in its hand would
return. A pick that only hurts scores below no pick, but the enumerator
offers no empty answer to a trigger's one-target "up to one" prompt, so
today the bot then takes the pick that hurts least. The view shows a
graveyard card's rows without their costs, so an ability the bot can't pay
for is priced like one it can.

**A repeatable mana sink is spent last** (#4559, `SinkManaLast`,
`mana_sink.go`). A sink is an activation of the bot's own permanent whose
only cost is mana: no `{T}`, nothing sacrificed, discarded or exiled, no
life, counters, loyalty, energy or crew; equip and reconfigure are not
sinks. Nothing stops it being activated again, so each activation spends
mana a spell would use, and priced one window at a time it outbid any
cheap cast it scored above, then did so again with the next {W}. In
`decideGeneral` a sink is now taken only when no other move clears its
bar, and the turn plan is weighed against the best move that is not a
sink. Its own price and bar are unchanged: with nothing else to do it is
still taken in the main phase, and an instant-speed sink still clears
`LeftoverThreshold` in the end step before the bot's turn, with the mana
it kept up. The reason reads `…, mana sink last`. In the bot's own upkeep
and draw step, stack empty, a sink waits for the main phase as an instant
cast does under `WaitForMain`: a land tapped there stays tapped through
both main phases, and an exile priced above `InstantThreshold` (the Sash
at an opposing creature card is +1.60) would otherwise spend the turn's
mana before its spells were on offer. A sink that grows an attacker
before combat is not preferred to a cast for that, and one priced above
`InstantThreshold` in a combat step can still spend mana a postcombat
cast wanted.

**A mana sink waits for the stack** (#6692, `SinkWaitsForStack`,
`sink_stack.go`). With anything on the stack the sorcery-speed casts that
would have outbid a sink are not on offer, so "taken only when nothing else
clears the bar" took it in their place: Mirror Entity's `{X}` fired with the
bot's own Wild Slash on the stack and spent the lands its turn plan had kept
for Loxodon Warhammer and Boros Charm, and in the bot's draw step an
opponent's Smothering Tithe trigger on the stack let it spend the main
phase's mana (the `WaitForMain` hold above needs an empty stack). Priority
comes back once the item resolves (CR 117.3b), with the same sink on offer.
So an untargeted sink waits while the stack is not empty, with the reason
`wait for the stack to resolve: <move>`, unless an opponent's item there
threatens one of the bot's permanents (`threatsTo`), when it may be an
answer. A targeted sink (a graveyard exile) is unchanged. `BaselineConfig()`
turns it off; `heuristic-sinkonstack` seats today's heuristic without it.

**An activation waits for the same ability on the bot's own stack** (#7587,
`AnswerWaitsForOwnCopy`, `answer_own_stack.go`). With its own Wickerbough
Elder on the stack, the bot paid Steelbane Hydra's {2}{G} and a +1/+1
counter to destroy Garruk's Uprising, which the Elder does for {G} once it
resolves. A targeted activation now waits, with the reason above, while
every stack item is the bot's own and one is a permanent spell with an
activated row whose text after the cost is the same. The costs are not
compared here: the next window has both rows on offer and prices them, the
first one included if the spell was countered. An activation's price reads
what its cost takes (the Hydra's counter) but not its mana, so two rows that
differ only in mana still tie, and the one listed first is taken.
`BaselineConfig()` turns it off, `heuristic-without:AnswerWaitsForOwnCopy`
in the arena. [Measurement](bot-measurements/7587-an-answer-waits-for-its-cheaper-copy.md).

With `Config.SinkWaitsOnOwnStack` (#7584, judged50, `sink_own_stack.go`)
a targeted sink waits too while every item on the stack is the bot's own,
since there is nothing there for it to answer. Before, with its own
Temple of Malady's scry trigger on the stack, the bot paid all 7 mana for
Ishkanah, Grafwidow's `{6}{B}` "target opponent loses 1 life for each
Spider you control" with one Spider, and Grist, Cultivate and Deluge of
Doom, offered again once the scry resolved, went uncast
(`judged-67550432-1270-s1`). `BaselineConfig()` turns it off, as does
`heuristic-without:SinkWaitsOnOwnStack`.

**A mana sink leaves a held card's mana** (#6770, `SinkKeepsHeldMana`,
`sink_hold.go`). A card held for a later window (instant removal held for
an opponent's turn, a draw held for the end step before the bot's turn, a
held flash creature) passes the window on purpose, so "taken only when
nothing else clears the bar" spent its mana: Suspended Sentence was held
through main phase 2, then Theater of Horrors' ping took its four mana in
the next opponent's beginning of combat (seed 50406). The sink now waits
when the mana left after paying it no longer casts a held card that the
same mana pays now. The end step before the bot's turn is exempt, as
everything untaps next. `BaselineConfig()` turns it off;
`heuristic-sinkspendsheld` seats today's heuristic without it.

**Held-up mana is charged for a row's cost, and kept from instant-speed
spends** (#7083 `HoldUpChargesRows`, #7084 `InstantKeepsHeldMana`,
`held_spend.go`). holdUp's check that the window's line leaves a held
shield's mana open read an activation whose move carries no stamped cost
(a Class level, Lion Sash's {W}) as free, so a "mana sink last" tapped the
lands held for Riot Control and Teferi's Protection, and both seats died
holding the shield (54001 A, 55202 B). The line now charges such an
activation its row's mana, and outside the bot's own main phase the sink
guard above also keeps a held shield's or counterspell's mana when the
sink is worth less than the hold. With `InstantKeepsHeldMana`, at instant
speed a cast or activation that would leave held instant removal
uncastable waits unless it is worth more than half the removal (Abrade
at a Bident with Terminate's only red source, 54406 A), and an opponent's
"pay {N}?" tax on its own turn is declined on the same terms against the
removal the bot's last window held (Smothering Tithe with Infernal Grasp
held, 55302 A). `BaselineConfig()` turns both off;
`heuristic-freerowsinks` and `heuristic-instantspendsheld` seat today's
heuristic without one.

**What can be activated later leaves a held answer's mana** (#6770
`LaterActivationsKeepAnswer`, `later_answer.go`). In the bot's own main
phase the turn plan's hold must win by `PassThreshold`, so a counterspell's
never outbid even a flat +0.50 activation. An instant-speed mana sink (on offer
again in the end step before the bot's turn) now waits when its mana leaves
a payable counterspell or shield uncastable and the hold is worth more. An
equip after combat (on offer again next turn) waits when the hold is worth
more than half the equip. `BaselineConfig()` turns it off.
`LaterCardFlowKeepsAnswer` reads a tapped surveil, scry or draw (Tocasia's Dig
Site, Castle Vantress), which is no mana sink, the same way.

**A held X draw keeps its X** (#6770 `InstantKeepsHeldX`,
`held_xdraw.go`). `InstantKeepsHeldMana` leaves a held draw out, because
the end step still casts it. An X draw is different: mana spent before
that end step is cards Pull from Tomorrow no longer draws, and the mana
is gone at the bot's untap. Curated 150000, game `2375e93c`, seat 0,
round 9: simic-ramp held Pull for X=9 (+7.20) through an opponent's main
phase, cast Return of the Wildspeaker's pump mode there (+1.80, over one
tapped Wurmcoil Engine), and drew 3 in the end step. Now, outside the
bot's own main phase and the end step before its turn, a cast,
activation or mana sink that leaves the held draw a smaller X waits when
the draw's price falls by more than the spend is worth. Both X values
come from the bot's own mana model. A counterspell at a wipe still goes.
`judged-2375e93c-1835-s0` is the window. `BaselineConfig()` turns it off;
`heuristic-instantshrinksx` seats today's heuristic without it.

**An activation leaves a held answer's mana** (#6770
`ActivationsKeepAnswer`, `activation_answer.go`). Outside the bot's own
main phase a counterspell's or shield's mana was kept from a mana sink and
held removal's from every move, so an activation above `InstantThreshold`
was never weighed against a counterspell: Phyrexian Reclamation at +4.61,
twice in one opponent's main phase, left Counterpoint dead for the next
opponent's turn. An activation whose mana leaves a counterspell or shield
uncastable that is payable now waits when the hold (holdUp's value times
its chance) is worth more than it (a mana sink stays with the guard
above). It also waits, whatever its price, when
the end step before the bot's turn makes the same activation: an
instant-speed row that only scries, surveils or draws, or returns a card
from the bot's own graveyard to its hand, for mana, taps and life. The mana
does not come back before the bot's untap step, so that wait costs
nothing. In the bot's own main phase holdUp still does the weighing, and
only the second kind waits, when it would spend the last of the mana with
no land drop left. Nothing waits in the end step before the bot's turn, or
for an answer that stays payable. `BaselineConfig()` turns it off;
`heuristic-without:ActivationsKeepAnswer` seats today's heuristic without it.

**A clamped creature is not charged for what it doesn't lose** (#7243
`ClampKeepsEquipment`, `clamp_equipment.go`, and `ClampDropsTemporary`,
`clamp_loss.go`). Skullclamp's equip onto a creature it kills is two cards
less what the creature is worth. That worth now leaves out what its own
Equipment grants it (the Boots stay on the battlefield) and any keyword it
has only until end of turn: Localized Destruction left a 1/1 Human token
indestructible, which added 2.20 and priced the clamp at −1.25 (56603 A).
The engine names those keywords in `CardView.temporary_keywords`
(`game.TemporaryKeywordsForEffect`). `BaselineConfig()` turns both off;
`heuristic-clampequipped` and `heuristic-clamptempkept` seat today's
heuristic without one.

**Skullclamp's draws are taken** (#7146, `clamp_loss.go`). Three rules on
top of `PriceClampDraws` and `ClampKillsFirst`:

- `ClampReplacementLoss`: a creature the clamp kills costs at most what the
  same body costs to have again, a card (`Weights.Hand`) and
  `PermanentPerMana` for each mana, plus its ability rows. The old price was
  the whole body and a card on top, so a 1/1 flier for {U} was worth more
  than two cards. An "Enters with ..." row is spent and not charged. A mana
  creature costs `ManaSource` more while the bot makes four mana or less and
  holds a card it can't cast. A token's body is charged as before.
- `CreditClampDeaths`: a creature that already wears a clamp draws as the bot
  sacrifices it, so giving it up costs that much less. (A block's credit is
  `BlockReadsClampDeaths`, #7140.) After combat the clamp also moves (+0.35,
  over a pass and under any cast) onto the cheapest creature when a trigger
  of the bot's own "may sacrifice a permanent" (Spirit-Sister's Call).
- `ImpulseNeedsMana` (`impulse.go`): an impulse that leaves the bot no mana
  is worth a land's chance (0.4) of a card, not a card, so Professional
  Face-Breaker no longer eats the last Treasure that would pay for an equip.

`BaselineConfig()` turns all four off; `heuristic-clampwholeloss`,
`heuristic-clampdeathsfree` and `heuristic-impulsenomana` seat today's
heuristic without one.

**A token the clamp kills costs a one-mana card at most** (#7364
`ClampCapsTokens`, `clamp_loss.go`). `ClampReplacementLoss` caps a card, but
a token has no card to cast again, so its whole body was charged, and flying
made a 1/1 Thopter 2.95 against the clamp's two cards at 2.40. The bot left
six Thopters unclamped and re-equipped the clamp onto Wurmcoil Engine, its
own host, about 20 times (judged35, `judged-8ed14473-2798-s2`). A token is
now charged no more than a one-mana creature card: `Weights.Hand` plus one
`PermanentPerMana` (1.70). `BaselineConfig()` turns it off;
`heuristic-clamptokenbody` seats today's heuristic without it.

**Which creature a clamp goes on, kills, or is given up for** (#7619,
`clamp_host.go`). A clamp is an Equipment that lowers its host's toughness
and draws when the host dies. Five switches:

- `ClampHostByGain`: an equip onto a creature the clamp doesn't kill. It
  always ranks under a killing equip that clears the bar; the old cap was
  compared with `ActivateBase` alone, so Trostani at +0.90 beat a Human token
  at +0.70. Otherwise the equip is worth what it adds: this turn's attack
  with the grant (a quarter more for a commander, whose damage counts twice),
  and a chance of the draw by how little toughness the host has left, less
  half the host's worth when the point of power puts it in range of a sweep an
  opposing planeswalker can pay for (Satya under Elspeth, Sun's Champion). A
  move between two of the bot's creatures is worth only the new host's gain
  over the old one's. One unblocked damage is +0.30, under a Clue's card. With
  no attack to add to, only a host left with one toughness, or any host while
  the bot has a sacrifice outlet, is worth the mana, at +0.35; for the rest
  the equip is below passing. So is one that spends the mana that pays for an
  instant in hand, unless the pump is lethal.
- `ClampDropsSpentRows` (`clamp_loss.go`): a trigger the creature has used
  isn't charged. The row carries `spent` (`ability_rows[i].spent`) when it
  triggers only as its object is cast, enters or is turned face up and that
  object is on the battlefield. Part of the card's mana paid for that trigger,
  so the body is capped as a token's is (1.70). Cloud of Faeries went from
  −0.40 to +0.70 for the clamp. Nothing changes while the bot holds or
  controls a card that declares it flickers its own permanents.
- `ClampFodderReturns`: an X/1 that returns itself to the battlefield
  (undying, persist, or a triggered row that declares `returns_source`, as
  Bloodghast's does) costs half its body, and its rows cost nothing.
- `ClampKeepsUseful`: an X/1 whose block keeps an opponent's next swing from
  killing the bot is charged `CrackBackDeath`, with the blockers' lifelink
  counted (CR 510.2, CR 120.3f). Of two equal bodies the one that makes mana
  is killed last.
- `SacrificeReadsClamps`: a creature given up to pay a cost draws for the
  clamp it wears, and the clamp itself is worth its next kill's cards while
  the bot has a creature for it. Deadly Dispute no longer takes Skullclamp
  over the Delighted Halfling wearing it.

A sixth switch, `ClampBodyBySize` (#7146, `clamp_loss.go`): the mana part of
`ClampReplacementLoss`'s cap is at most the creature's power, and at least 1.
Cloud of Faeries' second mana bought a trigger that is spent, and a 1/1 is what
one mana buys, so the clamp takes its two cards even where the view doesn't say
`spent` ([measurement](bot-measurements/7146-a-clamp-charges-a-body-by-its-size.md)).

Four of the suite's windows were frozen before the rows said `spent` or
`returns_source`. `TestClampPositions7619Stamped` answers them with the rows a
live view carries, and `ClampBodyBySize` answers the two Cloud of Faeries
windows as frozen.

`BaselineConfig()` turns all six off; `heuristic-without:<Switch>` seats
today's heuristic without one.

**Myr Battlesphere taps its Myr** (#7365 `PriceTapXHits`, `tap_x_hit.go`).
Its attack trigger asks "tap X untapped Myr you control" as a `choose_cards`
whose rows declare nothing, so every answer was the flat 0.50 and the first,
"choose nothing", won (`judged-6eddd497-3018-s0`). Each named permanent is
now two points of `DamageToOpponent` (the X damage and the +X/+0) less what
tapping it costs (`tapCreatureCost`). Battle Myrsphere asks the same question
of its battles. `BaselineConfig()` turns it off; `heuristic-tapxflat` seats
today's heuristic without it.

**A pick is priced by where the card goes** (#7147, `library_pick.go`).
Four picks used `cardValue`, a card's worth as a board piece:

- `LibraryPicksByHand`: a library look whose prompt puts the card into the
  bot's hand (Dragonlord Ojutai, Dig Through Time, Professor Onyx) prices it
  as a card in hand (`nonlandKeepValue`). An instant the bot can cast is
  worth at least a card (`Weights.Hand`), and one it can't cast yet is
  discounted once, however far off it is. A land or a plain mana rock is a
  spare (0.30 a mana) with seven sources, with two lands in hand, or with one
  land in hand and five sources.
- `PriceGraveyardSearch`: a search into the bot's graveyard (Entomb, Buried
  Alive) prices what the card does there. A reanimation spell cast from the
  graveyard itself (`CardView.casts_from_graveyard`: Dread Return) is worth
  half the best creature already there. A creature is worth what it adds over
  that one, a quarter of it with no reanimation to hand. A land is worth
  nothing.
- `SearchBounceLand`: a land that returns a land as it enters, searched onto
  the battlefield with a land drop open and no land in hand, earns one more
  `ManaSource`: the returned land is that drop.
- `ManifestKeepsCreature`: a creature card manifested from hand keeps half
  its keep value, since it can be turned face up for its mana cost
  (CR 701.40b).

`BaselineConfig()` turns all four off; `heuristic-librarypickflat`,
`heuristic-entombbest`, `heuristic-bouncelandflat` and
`heuristic-manifestdiscards` seat today's heuristic without one.

**A card searched into the graveyard is priced by its graveyard plans**
(#7566, `GraveyardPickByUse`, `graveyard_pick.go`). It replaces
`PriceGraveyardSearch`'s price, which it needs. A heuristic seat on the Syr
Konrad deck cast Entomb and took a five-mana sorcery: with a bigger body
already in the graveyard every creature priced at nothing over it, tied the
sorcery, and the first card listed won. Each candidate is now priced, in
order, as:

- a reanimation target: `CreatureValue` over the best creature already there,
  plus a quarter of the rest (a backup target), times how soon it can return.
  A reanimation spell in hand, a castable one in the graveyard or a
  reanimating row on the bot's battlefield is ready (all of it); one the
  search's own candidates show in the library, or a reanimating commander in
  the command zone, is soon (half); none is later (a quarter). Living Death
  (`returns_graveyard_creatures`) counts as reanimation;
- a card that works from there: `casts_from_graveyard` or
  `graveyard_uses` (unearth, embalm, eternalize, scavenge, a self-return
  trigger, dredge) keeps half its worth, and a reanimation spell cast from
  there half the best creature there, as before. A creature takes the better
  of this and its reanimation price;
- plus, for a creature card, each `death_payoff_creature_cards` row on the
  bot's battlefield (Syr Konrad): its damage to each opponent at
  `DamageToOpponent`;
- anything else is worth nothing.

It covers every search whose prompt puts the card into the bot's graveyard:
Entomb, Buried Alive (all three picks), Final Parting's second search,
Unmarked Grave, Vile Entomber, Corpse Connoisseur. Entomber Exarch has no such
pick (its modes return a creature card and make a discard), and Intuition is
not in the catalog. Threshold and delirium are not read: no card declares
either. `BaselineConfig` turns it off, and `heuristic-entombhand` seats
today's heuristic without it.

**An escape keeps the creature cards it can bring back**
(#7899, `FuelKeepsReanimationTargets`, `reanimation_fuel.go`). `fuelValue`
priced every graveyard card the bot can't cast from there at `FuelIdle`, so
Woe Strider's escape offers tied, and the first listed exiled Butcher of
Malakir beside a spent Altar's Reap. A creature card in the bot's own
graveyard now costs a quarter of its `CreatureValue`, times the share
`GraveyardPickByUse`'s plan (`graveyardPlanFor`) gives a return (ready,
soon or later), on top of `FuelIdle`. The enumerator orders escape, delve and
exile-N payments by the same price, so the sets it offers first spend the
cards that do nothing there. `BaselineConfig()` turns it off.
**A look that bins the rest prices the bin** (#7643's audit, `LookBinsByUse`,
`look_bin.go`). A look that puts the cards it names into the hand and the rest
into the graveyard (Forbidden Alchemy, Professor Onyx's +1, Taigam, Waker of
Waves) adds the price above for every card it leaves. With Reanimate in hand
it bins the Griselbrand it can't cast and keeps the card it can. **A card
that leaves at once is worth nothing there** (`GraveyardLeaversWorthless`):
an option with `leaves_graveyard` (Worldspine Wurm, Kozilek) is no
reanimation target and no graveyard use, in a search or a look; only a
creature-card payoff (Syr Konrad) still counts.

**Whip of Erebos (#7901, `PriceReanimatingEngines`, `reanimate_engine.go`).**
Its "{2}{B}{B}, {T}: Return target creature card from your graveyard to the
battlefield. It gains haste. Exile it at the beginning of the next end step…"
declared no purpose, and a cast reads none of a permanent's activated rows, so
Whip was a four-mana enchantment that does nothing: +1.70 on all 13 offers in
bot66's games, never cast. The row now declares
`TargetPurpose.ReanimatesForTurn` (`reanimates_for_turn` beside `reanimates`,
`effects.ReanimatesForTurn`), so `rowsReanimate` above counts a Whip on the
battlefield, and a static row's keyword grants ride the wire on the card in
hand (`ability_rows[i].grants_keywords`, `AbilityRow.GrantsKeywords`). With
the switch, the activation's pick is priced as unearth is
(`graveyard_return.go`): the attack its haste makes this turn, its enters
effect and enters removal, not the permanent it keeps. The cast of a
permanent with a declared reanimating activated row adds
`reanimateEngineShare` (half) of the best creature card in the bot's
graveyard, and a static keyword grant adds each keyword's table value for
each of the bot's creatures without it. `BaselineConfig()` turns it off;
`heuristic-without:PriceReanimatingEngines` seats today's heuristic without
it. Measured in
[7901-whip-of-erebos.md](bot-measurements/7901-whip-of-erebos.md).

**A tutor's pick reads what the board needs** (#7411, `TutorReadsBoard`,
`tutor_board.go`). A search or a look still starts from the price above,
then four corrections apply. Removal (an instant or sorcery that declares
`remove`) with nothing to hit keeps 0.3 of its price: no live opponent
controls a permanent of the class its `target_mode` names. A library card
carries no `legal_targets`, so a narrower filter is read as the wider class.
A mana dork (power 2 or less) or a plain rock keeps 0.25 once the bot has
mana to spare, by the test above. Removal that returns a body to the
removed permanent's controller (Rapid Hybridization's 3/3) gives back that
body's price, at most half its own. An X drain that kills a seat at the
bot's mana sources, plus what its cast payoffs deal (Y'shtola's 2), earns
half of `LethalBonus` per seat. So Diabolic Tutor takes Exsanguinate over
Utter End against empty boards. `heuristic-tutorflat` seats today's
heuristic without it.

**A tutored wipe counts the seats its deaths kill** (#6610,
`TutorSeesWipeKills`, `tutor_wipe_kill.go`). A declared sweep named out of
a library earns the same half of `LethalBonus` for each live opponent the
bot's own death drains then kill. The deaths and drains are the ones
[a cast wipe is charged for](#a-wipe-that-sets-off-the-opponents-death-drains-6712-s75)
when the drains are an opponent's, read for the bot's side. It earns
nothing unless the bot can pay the card's printed cost with the mana open
now, in its own main phase, or with next turn's. A creature an opponent
can save for free is not counted, nor is a seat whose own drains gain it
life, nor a wipe whose deaths would kill the bot. So with Syr Konrad, the
Grim and eight other creatures out, Demonic Tutor takes Damnation over
Wurmcoil Engine against a seat on 7. Only the pick changes: the cast is
priced by what the sweep removes, as before. `heuristic-tutorwipeblind`
seats today's heuristic without it.

**A looked-at card says what it does** (#7411, `ReadLookPurposes`,
`look_purposes.go`). A library search's options carried `purpose`; those of
a look (Dragonlord Ojutai's pick into hand, a hideaway) carried neither
`purpose` nor `ability_rows`, so the corrections above and the hideaway's
sweep price never applied there: Rapid Hybridization and Swords to
Plowshares both read as a blank one-mana instant. The server now stamps
both fields on those options ([protocol.md](protocol.md)), and the bot reads
them as it reads a hand card's. So Ojutai takes Swords to Plowshares, and
Evercoat Ursine no longer hides a wipe that would exile the bot's own wide
board. `heuristic-lookpurposeflat` seats today's heuristic without it.

**A looked-at removal is worth what it would remove** (#7147,
`LookWantsAnswer`, `look_answer.go`). A look into hand priced an instant or
sorcery by its mana value and a creature by its body, so Dragonlord Ojutai
took Welcoming Vampire over Stroke of Midnight with only counterspells in
hand. The server now also stamps `legal_targets` on a look's options. A
removal spell the bot can cast next turn is worth at least its best opposing
target there (`cardTargetValue` times `RemovalConfidence`), less what it
gives back, and an instant one card more (`Weights.Hand`). It is not raised
for a permanent a removal spell in hand already answers, for damage short of
its toughness, for an indestructible one it would destroy, or when the
removal doesn't last (a flicker, a threaten). `BaselineConfig()` turns it
off; `heuristic-without:LookWantsAnswer` seats today's heuristic without it.

**Removal and life gain are credited with the lethal combat they stop**
(#7089 `CreditAttackerRemoval`, #7087 `DrawSavesFromLethal`,
`attacker_save.go`). Removal at an attacker was priced by the attacker's
body alone, so at 4 life with an unblocked 5/5 Demon token coming the bot
passed with Rapid Hybridization in hand and died (55705 B). Once blocks
are known (an opponent's declare blockers step, or its declare attackers
step when the bot has no untapped creature), a pick that destroys,
exiles, bounces or phases out an attacker, or deals it lethal damage, is
credited `shieldLethalSave`, the prevention spell's credit
(`combatDamageSave`), when the combat damage coming at the bot kills it
(by life or one commander's damage) and without that attacker no longer
does. The catalog now declares a spell's X life gain
(`Purpose.GainLifeX`, `gain_life_x`: Sphinx's Revelation, Overrule), and a
draw instant held for the end step is released and given the same credit
when its life gain at the offered X keeps the bot alive through that
damage: current0 had died at 1 life holding Revelation for 3 against a 3/3
(52014 A). `BaselineConfig()` turns both off; `heuristic-noattackersave`
and `heuristic-nolifesave` seat today's heuristic without one.
With `LifeSaveReadsStack` (#7087, `stack_life_save.go`) the loss that
life gain must outlive also counts what opponents' items on the stack
declare at the bot: a targeted entry's damage or life loss at its X, and
a spell's damage or life loss to each opponent. Revelation cast in
response resolves first, so at 4 life under a Lava Axe it is cast, not
held for the end step. `heuristic-nostacklifesave` seats today's
heuristic without it.

**A special action pays for the mana it takes from a held answer** (#7115,
`HoldUpChargesSpecials`, `hold_specials.go`). `holdUp` weighed casts and
activations against an instant held for the opponents' turns, but a CR 116.2
special action carries no stamped cost, so it was never charged: with Pongify
held at +6.52 the bot foretold Lifestream's Blessing for +1.00 with its only
blue source (54402 B). The action's cost is now read off the card's
special-action row (its charged cost, else the printed one, with the announced
X), in the line before the opponents' turns and at instant speed. With mana
for both, or nothing held, it is taken as before. `BaselineConfig()` turns it
off; `heuristic-freespecials` seats today's heuristic without it.

**A shield is held against commander damage, and a flash creature can be
one** (#7116, `HoldCommanderShields`, `commander_shield.go`). The lethal
attack a shield is held for was read by life alone, and only instants were
held: at 17 life with 14 commander damage from an unblockable Morska the bot
tapped out for Endbringer with Selfless Squire in hand and died (54206 A). An
opposing commander whose next hit reaches lethal commander damage and that the
bot's untapped creatures cannot stop is now a lethal attack too, and a flash
permanent that declares `shields_controller` (`Purpose.ShieldsController`:
Selfless Squire, Haze Frog, Herald of Eternal Dawn, Hyperion) is held for it,
released and credited `shieldLethalSave` once the combat damage coming at the
bot kills it. A flash creature that only declares `prevent` is not held: most
of them save another creature or prevent a few points. `BaselineConfig()`
turns it off; `heuristic-shieldlifeonly` seats today's heuristic without it.

**An optional self-mill keeps the library's floor** (#7175,
`MillsKeepLibrary`, `self_mill.go`). A "you may mill" confirm was answered
"take the offer" and a row whose effect mills its controller was a mana sink
at any library: dsc-death-toll milled itself out with Cemetery Tampering and
Skola Grovedancer and lost to an empty draw at 31 life (154201). The prompt
now carries `accept_mills` (`MayChoice.Mills`, `PendingChoice.AcceptMills`)
and the row declares `self_mills` (`Purpose.SelfMills`: Skola Grovedancer,
Morgue Thrull, Molt Tender, Waterlogged Hulk, Wand of Vertebrae, Skull
Prophet, Excavated Wall). Either is declined when it would leave the library
under the floor a mill cost keeps (`libraryFloorOr`, as `mill_cost.go` does).
`BaselineConfig()` turns it off; `heuristic-millsfree` seats today's
heuristic without it.

**A declared row's life is only a cost** (#7117, `DeclaredRowsPayLife`,
`declared_life.go`). `LifePayoff` (0.35 a point) stands in for a payoff the
bot cannot read, and was added to a declared one as well, so Staff of
Compleation's "{T}, Pay 4 life: Draw a card" was +2.12 at any life above
`DangerLife`; two seats paid 8 life for two cards and died short of it
(54503 A, 54508 A). A row whose own purpose is priced keeps its payoff and is
charged the life alone, at the life total the strongest opponent's attack
would leave (`attackReach`, the reach the shield hold reads), so four life at
24 facing 30 power is refused and at 37 facing nothing is paid.
`BaselineConfig()` turns it off; `heuristic-lifeproxystack` seats today's
heuristic without it.

**A graveyard card coming to the bot's hand is worth that card** (#7071,
`PriceGraveyardToHand`, `graveyard_to_hand.go`). A graveyard card an opponent
owns was priced at the flat `OwnPermanentTarget` whatever the clause did, so
Bind to Secrecy's conjure chose among an opponent's creature cards at one
price. The catalog declares the clause
(`TargetPurpose.ToHand`, `to_hand` on the wire), and the pick is priced at
`cardValue`, as a card of the bot's own is. Nantuko Slicer's kicked clause
cannot declare it: its trigger builds its targets as it triggers
(`TargetsFrom`), where no target purpose can be checked. `BaselineConfig()` turns it off.

**A Dire Fleet Daredevil waits for the mana for its spell** (#7322,
`CastPickNeedsMana`, `cast_pick.go`). The Daredevil exiles an instant or
sorcery card from an opponent's graveyard and lets the bot cast it this turn
only; a card not cast stays in exile. On OTC 390018's turn 12 the bot cast
Cazur first and the Daredevil with its last two lands, so the spell it
exiled was stranded and the Daredevil was a 2/1. The rule reads the clause
#6699 declares (`casts_this_turn`). The cast is declined while the best
instant or sorcery in an opponent's graveyard that a turn of the bot's whole
mana could pay for after the Daredevil (untapped and tapped sources) is not
payable with what is left after it now; mana of any type pays, so the count
of units left, untapped Treasures included, is the test. Best is the price #6699 gives the trigger's pick
(`castFromGraveyardValue`), so a counterspell holds nothing back, and
neither does a spell out of reach on any such turn: the Daredevil is then
cast as the body it is. This prices only the cast; the pick is still
`PriceReturnedCards`'. A spell is read at its printed cost, since the view
does not price a graveyard card's own modifier, so Blasphemous Act counts as
nine mana whatever the board. `BaselineConfig()` turns it off;
`heuristic-strandpick` seats today's heuristic without it.

**So is a rider row's, and a Harmful row's** (#7187, `RiderRowsPayLife`,
`declared_life.go`). Once the Staff's draw was charged its life, its two
other rows still earned the proxy and outbid it: "{T}, Pay 3 life:
Proliferate." with no counter on the table at +1.19, and "{T}, Pay 1 life:
Destroy target permanent you own." at its own Forest at +1.13 (54404 B, turns
3 and 4). The catalog declares the first as a `proliferate` rider and the
second's clause `Harmful`. A row whose only declared payoff is a rider is
charged its life and is worth the rider alone, without `ActivateBase`; a row
that picks through a Harmful clause is charged its life too. Needs
`DeclaredRowsPayLife` and `PriceRiders`. `BaselineConfig()` turns it off;
`heuristic-riderlifeproxy` seats today's heuristic without it.

**Life the bot can't gain is worth nothing** (#7626, `ReadLifeGainLock`,
`gain_lock.go`). While the bot's seat has `cant_gain_life`, a token whose every
ability sacrifices it and declares `life_gain` alone (a Food) costs 0.15 to
give up, not its board value, and is not eaten: Trading Post, whose draw
row now declares its card, turns the Food into one.

**A held card's fuel price reads its alternative costs** (#7204,
`FuelReadsAltCosts`, `fuel.go`). A card in hand that a cost would spend (a
pitch, a discard) was priced by `resolvedValue` of its own purpose, so
Cyclonic Rift counted as its single-target bounce and Force of Negation
exiled it over a Divination (170015 A, turn 5). It is now priced at the best
of its own purpose and each alternative cost's declared purpose, the
overload's one-sided bounce sweep for the Rift. `BaselineConfig()` turns it
off; `heuristic-fuelprintedonly` seats today's heuristic without it.

**A counter reads an engine's yield** (#7204, `CounterReadsYield`,
`counter_threat.go`, [ADR 0243](decisions/0243-what-an-opponents-draw-pays.md)).
A counter was priced by the board value of the permanent at stake, so a
Doom Blade at the bot's Consecrated Sphinx took a 4/6 flier, under the bar
of a pitched Force of Negation. It now adds what the permanent's declared
firing rows will yield its controller, the removal price's own number
(`yieldFor` in `opposing_yield.go`): for the bot's permanent a spell is
aimed at, and for the permanent an opponent is casting. The Sphinx declares
`{fires: opponent_draw, draws: 2}`; Ob Nixilis, the Hate-Twisted and
Razorkin Needlehead declare their `drawer_loses_life: 1`.
`BaselineConfig()` turns it off; `heuristic-counterbodyonly` seats today's
heuristic without it.

**A Food feeds a life-gain payoff** (#7080, `FoodFeedsLifePayoffs`,
`food_life.go`). A Food's "{2}, {T}, Sacrifice this artifact: You gain 3
life" declares `life_gain: 3` (owner decision, 2026-12-23), on the token, on
the Food cards with that row and on the row Gourmand's Talent grants. Each
Food the bot controls counts as one life-gain event, at most one a turn over
`engineTurns`, in the price of a level or a permanent that pays off life gain
(Gourmand's Talent's levels 2 and 3, Sanguine Bond). Eating a Food adds what
one such event pays the bot now to `ActivateBase`. When the only payoff
fires once a turn and has fired this turn, or belongs to a level the bot's
Class has yet to gain, the Food is kept for it, unless the bot is at
`DangerLife` or below or the Food is dying anyway. A Food with nothing to feed keeps the flat price. An artifact card made a Food by
another permanent is not counted: eating it gives up its own job (#7079).
`BaselineConfig()` turns it off; `heuristic-foodlifeblind` seats today's
heuristic without it.

**A +1/+1 counter pick its trigger summary names** (#7314,
`CounterPickReadsSummary`, `counter_picks.go`). #7098's undeclared counter
pick reads "put … +1/+1 counter … on target creature". Heliod, Sun-Crowned's
prompt carries its trigger summary, "heliod, sun-crowned — a +1/+1 counter on
target creature or enchantment", which has no "put", so every own permanent
kept the flat `OwnPermanentTarget` and the first offer won: Heliod took its
own counter at devotion 3, while it was not a creature, over Adeline
(#3615's judged31). The summary form ("— … +1/+1 counter … on target
creature") is now read too, so the pick is priced by what the counter adds,
and a non-creature permanent gains nothing. `BaselineConfig()` turns it off;
`heuristic-countersummaryblind` seats today's heuristic without it.

**A +1/+1 counter on each of up to two target creatures** (#7431,
`CounterPickReadsEachOf`, `counter_picks.go`). Rishkar, Peema Renegade,
Weftblade Enhancer and Miles Morales enter with "put a +1/+1 counter on each
of up to two target creatures", a clause the catalog declares neither
Beneficial nor Harmful. #7098's reader knew only "on (up to one) target
creature", so the pick was priced as removal and a counter went on an
opponent's biggest creature. The "each of up to N" form is now read too.
`BaselineConfig()` turns it off; `heuristic-countereachblind` seats today's
heuristic without it. Love Song of Night and Day's chapter III, the same
clause behind a summary with no "target" in it, is declared `Beneficial` in
the catalog instead (judged41's `judged-7ad67a21-1842-s0`: the counter went
on an opponent's Hydra Omnivore), so `PriceBeneficialPicks` prices it.

**A +1/+1 counter row the bot activates** (#7561,
`RowCounterPicksBeneficial`, `row_counter_pick.go`). #7098's reader sees a
trigger's prompt; an activated row's pick is priced in the move, where only a
declared Beneficial clause (#6715) kept an opponent's creature from the
removal price. Shambling Shell's "Sacrifice this creature: Put a +1/+1
counter on target creature" declares neither way, so the bot sacrificed a
fresh 3/1 to grow an opponent's Chief Warg's Company 5/3 (judged49). A row
whose effect, the label after its cost, puts +1/+1 counters on "target
creature" is now priced as a Beneficial row: an opponent's creature below
nothing, the bot's own at the row's usual price. `BaselineConfig()` turns it
off; `heuristic-without:RowCounterPicksBeneficial` seats today's heuristic
without it.

**A "becomes a copy of" pick by the body it copies** (#7315,
`PriceBecomeCopyPicks`, `copy_pick.go`). #7286's token-copy pick reads
"token … copy of" only, and `own_pick_gain.go` leaves any "copy" wording
alone, so Sunfrill Imitator's "become a copy of another target Dinosaur you
control" kept the flat `OwnPermanentTarget` for every candidate and copied
the first offer, Ripjaw Raptor, over Wakening Sun's Avatar (7/7) into an
empty board (#3615's judged31). A pick among the bot's own permanents whose
source becomes a copy of it is now priced as the token copy is: by the
picked body without its counters, and nothing for a legendary one (CR
704.5j). `BaselineConfig()` turns it off; `heuristic-becomecopyflat` seats
today's heuristic without it.
A reflexive "when you do" trigger has no catalog row the view can show, so
its prompt's reason has to say it: Aurora Shifter's copy pick asked only
"another target creature you control", and the bot copied its own
legendary commander, Satya, as the biggest body (#7422, judged39's
`judged-0dce49f8-1253-s3`). Its reason is now "another target creature you
control for this creature to become a copy of"; it is the only reflexive
"becomes a copy of" trigger in the catalog.

**A threaten is worth its attack** (#7025, #7118, `PriceThreatens`,
`threaten.go`). "Gain control of target creature until end of turn. Untap it.
It gains haste" was priced as removal of its pick, so Coercive Recruiter took
Yawgmoth over an Atraxa that would have attacked, a Thassa that is no creature
under the bot's devotion, and the bot's own creature that could attack
already. The catalog declares the clause (`TargetPurpose.Threatens`,
`threatens` on the wire, on 64 cards), and a trigger that declares nothing is
read from its label. The pick is worth the bot's best swing with it untapped,
hasty and on the bot's side less the swing without it, so the blocker an
opponent loses counts too; `LethalBonus` when that is the kill; and, with a
sacrifice row of the bot's that costs no mana and no tap, the removal the
sacrifice makes of it. An own permanent the untap and the haste change nothing
about is below a pass. `BaselineConfig()` turns it off;
`heuristic-threatenremoval` seats today's heuristic without it.

**An offer is weighed against what it replaces** (#7119,
`PriceReplacedValue`, `replaced_value.go`). A discover's free cast of a card
with {X} in its cost has X = 0, so it is declined and the card goes to hand; a
cascade's is still cast, since declining loses the card. A dredge that only
fetches lands (Life from the Loam) is declined for the draw when the bot has
the lands it wants and two more in hand. Mimic Vat's "you may exile that card"
is declined when the card already exiled with it (`CardView.exiled_with`) is
worth more than the creature that died. `BaselineConfig()` turns it off;
`heuristic-blindswap` seats today's heuristic without it.

**A steal is worth nothing from a seat that dies this turn** (#7022,
`StealLeavesWithOwner`, `owner_leaves.go`). A permanent leaves the game with
its owner (CR 800.4a), so, as `ReanimateLeavesWithOwner` does for a
reanimation, a steal that lasts is declined when the coming attack kills the
owner of everything it targets: a spell or an Aura that declares `steals`, and
an activated or triggered row whose label says "gain control of" with no "until
end of turn". A kill the lethal search makes with spells is cast before
anything else is priced, so it needs no rule. `BaselineConfig()` turns it off;
`heuristic-stealsdoomed` seats today's heuristic without it.

**A cast pays the life its own board takes** (#7061, `ChargeOwnCastLife`,
`own_cast_life.go`). Under the bot's own Teval, Arbiter of Virtue a cast costs
its mana value in life. That comes off its price, a cast for the last life is
declined, and no mana rock is cast before a hold when that leaves the bot at
`DangerLife` or less.
`BaselineConfig()` turns it off; `heuristic-owncastlifefree` seats today's
heuristic without it.

**Two precon rows that were priced flat** (#7081, `PricePreconRows`,
`precon_rows.go`). An Aura's "exile enchanted creature" (`exiles_host`,
Redemption Arc) is worth the creature it is on. The bot's own creature is not
exiled, nor is one the bot goads while two opponents live, since it attacks one
of them each combat (CR 701.15b). "You may put a land card from your hand onto
the battlefield" (`lands_from_hand`, Growth Spiral) counts as a land only when
the hand has one left after this turn's land drop. Without one, Growth Spiral is
a one-card draw and is cast in the end step before the bot's turn.
`BaselineConfig()` turns it off; `heuristic-preconrowsflat` seats today's
heuristic without it.

**A damage pick reads the swing and the other copies** (#7099,
`DamagePicksReadCombat`, `combat_picks.go`). A "N damage to any target" trigger
adds the kill to its price at a player when the swing falls short by no more than N, and a fifth of `LethalBonus` when
the swing is lethal with less than N to spare. A damage copy (storm) counts the
copies still to be aimed, which the view shows as prompts of their own, less the
damage they could deal a player. A trigger that puts -1/-1 counters on a creature is
worth that creature when they kill it, else the power and toughness they take. `BaselineConfig()` turns it off;
`heuristic-blindpicks` seats today's heuristic without it.

**Four rows that cheat a card out are priced by the card** (#6665, #7041,
`PriceUnusedRows`, `unused_rows.go`), in place of the flat `ActivateBase`,
which what they cost outweighed:

- a free play from exile (`free_play_exiled`, Dauthi Voidwalker and Lobelia's
  first mode), by the dearest card it reaches, in the bot's own main phase;
- a creature from the hand or the top of the library
  (`puts_creature_from_hand_or_top`, Eladamri), by the creature when the bot
  cannot pay for it, else by its mana;
- a mode that drains each opponent (`lose_life_each_opponent`, Lobelia's
  second), by the life it moves;
- a free cast off the library (`free_cast_top`, Perception Bobblehead), at a
  discover's price times the chance of a hit in the cards it looks at;
- with `Config.PriceFreeCastTopCount` (#7941), a free cast off a fixed number
  of top cards (`free_cast_top_count`, Aetherworks Marvel's six) the same way.
  With no mana-value cap a card is a hit at the library's nonland share
  (0.6), and the hit is priced at five mana. In #3615 judged62's games Marvel
  was offered 34 times and taken 0 times: six energy and the tap left it at
  −1.30 against the flat price. `heuristic-without:PriceFreeCastTopCount`
  seats today's heuristic without it.

`BaselineConfig()` turns it off; `heuristic-unusedrows` seats today's heuristic
without it.

**An activation that costs nothing is taken** (#7120,
`PriceFreeActivations`, `free_activation.go`). "{T}, Remove a +1/+1 counter
from Mikaeus: Put a +1/+1 counter on each other creature you control" is worth
the counters it puts less the one it takes, once combat is over on the turn
before the bot's own: Mikaeus untaps before it could block. In any earlier
window it keeps its flat price. A sacrifice of a tapped creature to an outlet
that grows (Carrion Feeder) is free when Meren of Clan Nel Toth's end step
returns it: its mana value is within the experience counters and the graveyard
holds no other creature card. A tapped creature that nothing returns keeps its
whole price, because it untaps on the bot's next turn. `BaselineConfig()`
turns it off; `heuristic-idlefree` seats today's heuristic without it.

With `LookBeforeDraw` (#7647, `look_before_draw.go`), a "{T}: Scry N." or
"{T}: Surveil N." row of a noncreature permanent that makes no mana is used in
the bot's upkeep, before the draw it can choose, at the main phase's bar. The
Grim Captain's Locker used to surveil in the main phase, after the draw. It
waits when the library is down to four cards.

With `FreeArtifactTeamCounters` (#7150), the same free tap covers a row that
puts a +1/+1 counter on each artifact creature the bot controls, its source
included: Steel Overseer is tapped at the end step before the bot's turn,
when it untaps before it could block. With `EquipHasteToFresh`
(`equip_haste.go`), an equip of a haste Equipment (Lightning Greaves,
Swiftfoot Boots) onto a summoning-sick creature of the bot's own, in its
precombat main phase, is worth the attack that creature then makes
(`attackGivenUp`): Greaves move from Ureni, which attacks without them, to
Teval. A host that entered this turn keeps them. `BaselineConfig()` turns
both off; `heuristic-idlefreevalue` seats today's heuristic without them.

**A cost nothing else can use is no cost** (#7150, `idle_mana.go`). ADR 0126
§5 lowers the bar in the bot's last main phase and in the end step before its
turn. Mana is idle earlier than that when, after the move is paid for, what is
left still pays for every instant and flash card in hand together and for the
dearest other activation on the bot's battlefield, and on the bot's own turn
for its biggest castable card, with no land left to play. A card the open mana
cannot reach is not counted, since the mana does not grow before the untap
step.

- `IdleManaNow`: with idle mana, a one-shot source that only draws, scries or
  surveils (a Clue) is cracked in any opponent's end step, and a sorcery-speed
  one (a Map) in the first main phase, so the creature it grows attacks with
  it. Mana floating in the pool pays before a Treasure would, and the first
  main phase's idle rock no longer keeps mana for an instant it cannot reach
  (`Config.IdleRockKeepsPayable`, #7632). A mana dork the opponents' statics
  would kill as it enters is not cast that way
  (`Config.IdleRockSurvivesEntry`), which also reads
  `Purpose.OpponentsCreaturesShrink` (Elesh Norn, Grand Cenobite 2).
- `CopyIdleTriggers`: Strionic Resonator copies the bot's own trigger that
  declares no purpose when its text creates a creature token, or destroys an
  opponent's creature and another one is left. A text that also makes the bot
  lose life, sacrifice, discard or pay is not copied.
- `IdleEnergyFree`: the energy a sorcery-speed row spends costs nothing when no
  other row of the bot's, on the battlefield or on a card in hand, spends any
  (Stone Idol Generator).

`BaselineConfig()` turns all three off; `heuristic-idlecostskept` seats today's
heuristic without them.

**A drain counted from the board is priced by the count** (#7584,
`PriceCountedLifeLoss`). "Target opponent loses 1 life for each Spider you
control" declared no amount, so 1 life was priced like a full drain. The clause
now names the subtype (`life_loss_per_controlled`: Ishkanah `spider`, Bishop of
the Bloodstained `vampire`) and the bot counts its permanents of it. Only the
bot's own rows are counted. `BaselineConfig()` turns it off.

**A sacrifice the end step brings back** (#7150, `SacrificesRecur`,
`recurred_sacrifice.go`). A free outlet whose whole cost is one creature
(Viscera Seer, Umbral Collar Zealot, Carrion Feeder) is priced by what is left
at the end of the turn when the bot's own end-step trigger returns the
creature: the outlet's scry, surveil or +1/+1 counter, the bot's death payoffs
with Meren's experience counter among them, and the creature coming back, less
the creature now. Meren of Clan Nel Toth returns any creature card, to the
battlefield within her experience counters and otherwise to hand, where it is a
cast less that cast's mana. Mirko, Obsessive Theorist returns one with less
power than his, counting the counter the outlet's own surveil gives him. The
creature must have nothing left to do this turn (it can't attack in a combat
still to come or tap for an ability), it comes back without its counters, and
the trigger must have no other creature card it could take, so a second
sacrifice the same turn pays full price, and one made while a creature it
could take may still die attacking waits until after combat. `BaselineConfig()` turns it off;
`heuristic-without:SacrificesRecur` seats today's heuristic without it.

**A strip waits for something to strip** (#7112). Shadowspear's "Permanents
your opponents control lose hexproof and indestructible until end of turn"
declared `restrict`, whose answer windows are an opponent's upkeep and any
opposing spell, so its controller's client stopped there for nothing. It, and
the four other cards with that text and Arcane Lighthouse, now declare `value`
with `strips_protection`, which no window matches; the bot prices the row at
`valueInResponse` until it has a use for it.

**A cast waits for the bot's own stack items** (#6696,
`CastWaitsForOwnStack`, `cast_own_stack.go`). With only the bot's own items
on the stack there is nothing to answer, and priority comes back once they
resolve, with whatever they add. Round 9's judged windows had the bot cast
Dig Through Time before its own Mana Drain trigger added six mana (the
judge let the mana arrive and cast Consecrated Sphinx), and Beast Within at
Vile Entomber before its own Hydroid Krasis trigger drew. While one of
the bot's own abilities on the stack adds mana or draws cards, a cast is
held like a sink waiting for the stack (`wait for the stack to resolve:
<move>`). Neither trigger declares a purpose, so the item's label and
printed ability text are read ("add {C} × 6", "draw half X cards"). An
own item that adds neither holds nothing: Havoc Eater's counters trigger
would make a Showstopping Surprise aimed at it kill the bot's own
commander, so it is cast now. An opponent's item anywhere on the stack
lifts the hold, and activations are left alone (a sacrifice in response
to the bot's own trigger can be its point). `BaselineConfig()` turns it off;
`heuristic-castonownstack` seats today's heuristic without it.

`Config.CastWaitsForOwnLandSearch` (#7015) widens the hold to the bot's
own ability that searches for a land and puts it onto the battlefield (a
basic, a land card or a basic land type: fetch lands, Prismatic Vista,
Evolving Wilds, Myriad Landscape, Wood Elves's entry). `FetchBeforeCasts`
(#6903) cracks a fetch before the casts, which left the bot holding
priority with only that ability on the stack; round 14's judged study had
it cast there 6 times in 104 games, Cyclonic Rift on Rampaging Baloths
in response to its own Prismatic Vista where the plan the fetch was
cracked for was "Damnation first, hold up Cyclonic Rift". A search that
puts a creature onto the battlefield (Birthing Pod) holds nothing.
`BaselineConfig()` turns it off; `heuristic-castonownfetch` seats today's
heuristic without it.

**So does an activation the bot's own items can only help** (#7671,
`ActivationWaitsForOwnStack`, `activation_own_stack.go`). On the bot's own
turn, with only its own items on the stack, an activation that costs mana
waits when its targets are all cards in the bot's own graveyard, or when it
makes creature tokens while an item adds mana or draws cards (a declared
spell or Class level counts). Not held: a row that sacrifices or exiles
another permanent, a source the stack is about to remove, and a card put on
top of the library under the bot's own draw. The rule moves the activation
later; what it is worth then is its own price.

**Two more prices for a weak activation** (#7671). `PriceCombatCounterCasts`
(`combat_counters_cast.go`): a creature cast before combat is also worth the
+1/+1 counters the bot's own `your_combat` rows put on it this turn (Hakbal's
explore on a Merfolk). `LastManaTapKept` (`last_mana_tap.go`): a permanent
that sacrifices itself costs a mana source more while it is the only card one
of the bot's other permanents can tap for mana (`tap_others_options`: the
Food under Hazel of the Rootbloom), unless the bot is in the danger zone or
the permanent is dying anyway. All three are on, and
`heuristic-without:<Switch>` seats each off.

**An activation is not stacked on its own** (#6750, `AbilitiesOnStack`,
`own_stack.go`). A targeted sink still goes with the stack busy, and
priority comes back after each activation with the same pick at the same
price, so the bot stacked one activation on another: Scavenging Ooze's
exile went at one Cathar Commando 27 times in one upkeep, and four Walking
Ballista pings at one 2/1. The first item takes the pick and the rest do
nothing (CR 608.2b). A graveyard exile at a card the bot's own stack item
already targets is now worth nothing, and the stack-doom read
(`stack_doom.go`, below) counts a pending activated ability's declared
damage or exile pick as it counts a spell's, the row matched by its label.
An activation identical to one of the bot's own still on the stack (same
source, row and permanents or cards picked) is priced below a pass when a
second resolution adds nothing: not damage (summed as above), a pump or a
change until end of turn, nor any pick of a player. Zacama destroyed one
Thassa four times, Phyrexian Reclamation returned one card five times.
`BaselineConfig()` turns it off; `heuristic-restack` seats today's
heuristic without it.

A row with no picks that declares only a combat grant for its own source
is the same case (#7353, `GrantsOnStack`): a keyword does not stack, so
while the bot's own activation of that row of that source is on the
stack, the next one is priced below a pass. In data36 (seed 836904 B,
turn 9) Aethersphere Harvester's "Pay {E}: This Vehicle gains lifelink
until end of turn" went 26 times in a declare-attackers step, where no
pass is on offer and the flat `ActivateBase` beat the owed attacks. A row
that also declares a pump is left alone. `BaselineConfig()` turns it off;
`heuristic-restackgrants` seats today's heuristic without it.

**A trigger does not repeat a batch-mate's pick** (#7025,
`SpreadTriggerPicks`, `spread_triggers.go`). Triggers that go on the stack
together each had their target priced alone, so all three of Hullbreaker
Horror's bounces went at one Mondrak, three Omnath pings of 3 at a
1-loyalty planeswalker, and two Coercive Recruiter steals at one Thassa;
every one after the first fizzled. A trigger's targets are chosen as it is
put on the stack (CR 603.3d), so an announced batch-mate waits in
`pending_triggers` with its picks. On a `pick_target` of the bot's own
whose clause is not beneficial, an opposing permanent that an item of its
own on the stack or in that batch already targets with an effect a second
resolution adds nothing to (a bounce, a steal, an exile, a destroy, or no
declared entry; `restackPick`) is dropped from the answer's price and the
answer charged 0.5, so the next-best pick wins. The stack-doom read counts
the pending batch too, and a planeswalker whose loyalty the pending damage
already takes is worth nothing to a ping. Damage to a creature still sums,
and a player pick is never dropped. `BaselineConfig()` turns it off;
`heuristic-nospreadtriggers` seats today's heuristic without it.

**Whether to reveal (`entry_reveal_from_hand`, #1198, CR 614.1c).** The
one card-set pick whose answer is FREE, and the reason it is a branch
of its own rather than a second spelling of `choose_cards`. "As this
land enters, you may reveal an Island or Swamp card from your hand. If
you don't, it enters tapped" names a card and takes nothing: revealing
is not a zone change, so the card is still in hand afterwards, and what
it buys is an untapped land this turn. Both of the valuations this
package already has would get it backwards — the `choose_cards` branch
scores an answer by what it KEEPS, because a card named there is a card
given up, and the cost-fuel pricer (#1028) prices a card EATEN by a
cost. Through either, "reveal nothing" wins and every reveal-land in
the deck comes down tapped forever.

So the branch is flat and unambiguous: naming any card beats naming
none. The count settles itself (every printed member of the family
reveals at most one), and the enumerator offers the decline FIRST, so
this preference is exactly what breaks a tie the "take the first offer"
default would otherwise decide the wrong way.

What the bot gives up is information — the table learns one card in its
hand — and that is deliberately not priced. Against an untapped land on
curve it is the trade a human takes almost every time, and pricing it
would need an opponent model this policy does not have. A bluff (holding
a matching card and declining anyway, to keep the hand hidden) is a real
play and is out of reach for the same reason.

### An unavailable tier is refused, not downgraded

Every declared tier is listed by `GET /bot/options`, including the
ones no policy is wired for, each carrying an `available` flag. The
picker greys out the unavailable ones; asking for one anyway is a
**422**, deliberately, and never a silent downgrade to `random`.

A bot whose chip says "strong" and which plays at random is worse than
no bot at all, because you would tune your play against a label that
is lying to you.

### The model endpoint

`assisted` and `strong` need one, and either of two kinds will do. The
server picks the local one when both are set.

| Variable | What it is |
|---|---|
| `CMDCTRL_OPENAI_ENDPOINT` | An OpenAI-compatible `/v1/chat/completions` server — Ollama, LM Studio, llama.cpp's server, vLLM. A URL (`http://192.168.1.18:11434` for a box on the LAN), or `1` for a stock Ollama on this machine. |
| `CMDCTRL_OPENAI_API_KEY` | Optional; most local servers want no key at all. |
| `CMDCTRL_OPENAI_SEND_THINK` | `0` stops the client sending the two thinking-off fields below. Only for a server that rejects one of them — see below. |
| `CMDCTRL_BOT_MODEL` | The model id to ask for. **Required for a local endpoint** — it is the name your server serves, e.g. what you `ollama pull`ed. |
| `CMDCTRL_BOT_FRONTIER_MODEL` | The model for escalated windows. Defaults to `CMDCTRL_BOT_MODEL`; one model in both slots is a supported configuration, and escalation then changes how a window is asked, not which model answers it (see [Known limitations](#known-limitations)). |
| `CMDCTRL_BOT_MAX_THINK` | The model tiers' hard deadline, as a Go duration. Defaults to 20s with a local endpoint. |
| `CMDCTRL_BOT_THINK` | `1` lets the model think before it picks a move. An experiment, off by default — see [Letting the model think](#letting-the-model-think-2196). |
| `CMDCTRL_BOT_MAX_TOKENS` | The decision calls' reply budget in tokens. Unset keeps 128 routine / 256 frontier, or 8000 with `CMDCTRL_BOT_THINK` on. |
| `CMDCTRL_BOT_TEMPERATURE` | The decision calls' sampling temperature on a local endpoint, `0` to `2`. Unset sends none, so the server's own default applies. Its effect on play has not been measured. `boteval probe`, `suite run` and `arena` take it as `--temperature`. |
| `CMDCTRL_BOT_CONTEXT_TOKENS` | A local model server's context size in tokens. Set, a decision prompt estimated not to fit drops the opponents' graveyards, then the decklist. Unset or `0`, the default, never shrinks a prompt. Its effect on play has not been measured. |
| `CMDCTRL_BOT_IMPROVISE` | `0` turns [improvisation](#improvisation-and-why-an-undo-is-free) off. On by default for the model tiers. |
| `CMDCTRL_ANTHROPIC_API_KEY` | The hosted alternative. `CMDCTRL_ANTHROPIC_ENDPOINT` overrides the URL. Subject to the spend caps below. |
| `CMDCTRL_BOT_MODEL_DAILY_TOKENS` | Cap on hosted-model tokens per UTC day. Default `1000000`; `0` turns it off. |
| `CMDCTRL_BOT_MODEL_MONTHLY_TOKENS` | Cap on hosted-model tokens per UTC month. Default `10000000`; `0` turns it off. |

**On an Ollama host, raise the context length.** Set
`OLLAMA_CONTEXT_LENGTH=8192` or more in the environment of the Ollama
server itself (not this one), or `num_ctx` in a Modelfile, and restart
Ollama. A decision prompt is about 5,000 to 7,000 tokens, and Ollama's
stock context on a 16 GB card is 4,096. Ollama drops the front of a
prompt that does not fit and reports no error, so the instructions go
first and the bot plays on without them. This server cannot set it: the
`/v1/chat/completions` endpoint has no field for it. Thinking needs more,
because the reply is written into the same context: add
`CMDCTRL_BOT_MAX_TOKENS` to the size of the prompt.

- **Check it** with `boteval probe`, which reads the loaded model's
  context from Ollama and says whether the prompt fitted. While a bot
  plays, watch the log for `bot prompt may have been cut short`.
- **If you cannot raise it**, set `CMDCTRL_BOT_CONTEXT_TOKENS` to the
  context the server does have. The bot then chooses what to leave out.
  Its token estimate runs high, so it can drop material from a prompt
  that would just have fitted: raise the context first.

### Spend caps, the kill switch, and what is never charged for (#2980)

A hosted model costs the operator money, so the server bounds it
([ADR 0033](decisions/0033-ai-bot-seat.md), amendment 2026-10-12).

- **What the server does with a key.** With `CMDCTRL_ANTHROPIC_API_KEY`
  (or `ANTHROPIC_API_KEY`) set, `assisted` and `strong` call the hosted
  model while under the caps. With neither key nor
  `CMDCTRL_OPENAI_ENDPOINT`, they are `available:false` in
  `GET /bot/options` and a request to seat one is a 422. Both unset is a
  supported server, not a broken one. The code cannot see production's
  environment: whoever runs the server confirms which of these it is.
- **Daily and monthly caps**, counted in *weighted* tokens from the API's
  `usage` fields (input, output, cache reads and cache writes), per UTC
  day and UTC month. Each class is multiplied by the answering model's
  list price per million tokens, so a weighted token is a micro-dollar
  and the caps read as dollars: **on by default** at 5,000,000 a day
  (about $5) and 50,000,000 a month (about $50);
  `CMDCTRL_BOT_MODEL_DAILY_TOKENS` and `CMDCTRL_BOT_MODEL_MONTHLY_TOKENS`
  change them, and `0` turns a cap off. The default prices are Haiku
  1 / 5 / 0.10 / 1.25, Sonnet 3 / 15 / 0.30 / 3.75 and Opus
  5 / 25 / 0.50 / 6.25 dollars per million (input / output / cache read /
  cache write), matched by the model id; a model the table does not know
  is priced as Opus, so an unlisted model stops the cap early rather than
  late. `CMDCTRL_BOT_MODEL_PRICES` overrides or extends the table. It is
  a weight, not an invoice: list prices move, so refresh the table. The
  metric and endpoint names still say "tokens"
  ([ADR 0184](decisions/0184-weighted-model-budget-and-a-share-per-table.md)).
- **A share for each table.** One table may use `25`% of the daily cap
  (`CMDCTRL_BOT_MODEL_TABLE_SHARE_PERCENT`; `0` or `100` is off). Past
  it, that table's model seats play the heuristic until 00:00 UTC, as
  over a cap, and every other table still seats and runs model bots; the
  picker stays open and `GET /admin/bot/model` shows `tables_at_share`.
  The per-table counts are in memory, so a restart gives a table a fresh
  share; the persisted pool still bounds the sum. **Own-key seats**
  ([ADR 0182](decisions/0182-your-own-model-key-for-ai-seats.md)) spend
  their owner's key, so they are in neither the pool nor a table's share. They do not apply to a
  self-hosted `CMDCTRL_OPENAI_ENDPOINT` model, which has no bill. The
  counters live in the database and survive a restart.
- **Over a cap**, the model tiers behave as they do with no key: a seat
  already at a table keeps playing on the rules filter and the heuristic,
  the picker greys the tiers out with a reason, and `GET /bot/options`
  carries a `model_note` saying the budget is used up and when it resets
  (00:00 UTC).
- **The kill switch.** An admin turns every model call off without a
  redeploy with `PUT /admin/bot/model {"enabled": false}` and reads the
  counters with `GET /admin/bot/model`
  ([lobby.md](lobby.md#get-and-put-adminbotmodel-admin-only)). It
  survives a restart. Turning it back on does not lift a cap.
- **No tier is ever paywalled.** All four tiers are free to every player
  on a server that offers them. A cap protects the operator's bill; it is
  not a product boundary, and nothing in the code checks for payment or
  entitlement.

**Thinking is turned off on the local transport, and that is a
deadline decision.** Several strong local models — qwen3 among them —
ship hybrid thinking on by default, and a thinking model inside a
2-to-20 second budget spends the budget on thinking tokens and answers
nothing. Turning it off was measured, against a real host (Ollama
0.34.0, `qwen3:14b`), to need two fields, not one: `think: false`
alone is IGNORED by `POST /v1/chat/completions` — the model kept
thinking, the reply came back empty, and every call scored as a
malformed reply, with the seat quietly playing the heuristic under the
`assisted` label. `reasoning_effort: "none"` is the field that
endpoint actually honours, so the server now sends both — `think:
false` for a server that honours it, `reasoning_effort: "none"` for
one that (like Ollama's) does not. `CMDCTRL_OPENAI_SEND_THINK=0` stops
both fields being sent, for a server that rejects one of them — at the
cost of getting the behaviour above back.

### Your own model key (ADR 0182)

A signed-in player can run the `assisted` and `strong` bots **they** add on
their own model API key, on any server with a database and
`CMDCTRL_IDENTITY_KEY` set — whether or not the server has a model of its
own.

1. **Settings › AI opponents.** Pick a provider (Anthropic, OpenAI,
   OpenRouter, Groq, Together AI, Mistral, DeepSeek, or another
   OpenAI-compatible API by its https address), a model, and paste the key.
   Set your limits: games a day, and model calls per game. **Test key**
   makes one small call and says whether it worked.
2. **At a table**, open **Add bot** and tick **Run on my model key**. The
   tier list becomes `assisted` and `strong`; the model field starts at your
   key's model and can be changed for this seat. The seat is marked "own
   key" in the lobby.

The key is stored encrypted, never shown again (Settings shows the provider,
the model and the last four characters), never logged, and used only by bots
you add: there is no way to put a seat on somebody else's key. The calls go
to the provider you chose, on your account, and do not count against the
server's spend caps above.

If the provider refuses the key, says it is out of quota or does not know the
model, or one of your limits is reached, the bot keeps playing on the
built-in heuristic for the rest of the game, says so once in chat, and the
reason is shown under the key in Settings. A rate limit or a slow answer
only costs that one move. A custom address is held to the same guard as
every request on a key: https only, a public address checked when the
connection is made, no redirects, a short timeout and a size cap on the
reply. See [ADR 0182](decisions/0182-your-own-model-key-for-ai-seats.md).

### Letting the model think (#2196)

`CMDCTRL_BOT_THINK=1` (or `--think` on `boteval probe`, `suite run`
and `arena`) turns thinking back ON for the decision calls, as an
experiment. It is off by default and nothing about a default
deployment changes. With it on:

- the client stops sending `think: false` and `reasoning_effort:
  "none"`, and sends `think: true`;
- the reply budget rises from 128 / 256 tokens to
  `CMDCTRL_BOT_MAX_TOKENS` (`--max-tokens`), 8000 when unset, because
  the model writes its thinking out of the same budget;
- the deadline, when `CMDCTRL_BOT_MAX_THINK` (`--max-think`) is unset,
  is 120s rather than the local 20s. `CMDCTRL_BOT_MAX_THINK` still
  wins when it is set, and it can only widen a tier's deadline.

Measured on Ollama 0.35.1 with `qwen3.6:35b-a3b`: thinking works WITH
the `json_schema` constraint. The thinking arrives in
`message.reasoning`, unconstrained, and `content` is the
schema-constrained answer, written after it. The answer is read from
`content` only; the thinking is never parsed, and its length is
recorded (`Trace.ReasoningChars`, `Stats.ReasoningChars`, the suite's
`reasoning` line, the arena's note under the funnel table). A server
that sends the thinking inline as a leading `<think>…</think>` block
has that block moved out of the answer first.

The failure ADR 0052 §7 names is unchanged: **thinking that reaches
the token cap leaves `content` empty**, `finish_reason` is `length`,
and the window scores as malformed and plays the heuristic's move.
`boteval probe --think` says `THINKING: on, and it RAN OUT OF BUDGET`
when that happens. Raise `--max-tokens`, and the deadline with it: at
about 80 tokens a second on a 16 GB card, 8000 tokens of thinking is
about 100 seconds.

What it bought, measured 2026-10-04 on the 22-position suite with the
dump (`qwen3.6:35b-a3b`, Ollama 0.35.1, 16k context): agreement rose
from a mean of 54% over ten runs with thinking off (range 45–64%) to
62% at 4000 tokens / 60s and 70% at 8000 tokens / 120s (three runs
each, range 55–73% and 68–73%), and reject-hits fell from 8.7 a run to
6.0 and 5.7. The median model call went from about 1s to about 22s,
the median reply from 30 tokens to about 1,700, and 8000 tokens left
no reply cut off (4000 cut one). It is still worse than the heuristic
on mulligans: three of the six are missed on most thinking runs. And
it is too slow to play: one two-seat arena game against the heuristic
had not finished after 17 minutes. Use it to measure, not at a table.

**Probe the endpoint before you trust it.** `boteval probe` sends one
request in the funnel's exact shape and prints what came back: the
endpoint and model it dialled, the prompt's byte size and a rough
token estimate, `usage.prompt_tokens` and `completion_tokens`, the
server's prefix-cache hit count, `finish_reason`, whether the reply
text was empty, whether a `reasoning` field came back, the first 300
characters of the reply, the parsed index and copied label or the
parse error, whether the reply was constrained by a `json_schema`, the
move list it was shown with the answer marked, and the wall time. It
ends with a verdict line for each of the three failures that make a
model seat look like a heuristic seat: **truncation** (the server
counted far fewer prompt tokens than were sent, so it silently dropped
the front of the prompt — the primer and the instructions; when the
server's context size is known, from `--context N` or read from
Ollama's `/api/ps` after the call, a count under 90% of it is `ruled
out` and one that fills it is `likely`, and a reply that ignores the
format with a plausible count and no known context is only
`possible`), **thinking
not suppressed** (a `reasoning` field came back, or `finish_reason` was
`length` with nothing usable in `content`), and the **answer** — which
move the reply comes to, read exactly as a seat reads it, or `INDEX:
out of range` when it names a number that is not on the list and no
label that picks one out (#2196). It always exits 0: it is a
diagnostic, and "the endpoint is down" is a finding.

**A seat watches for truncation while it plays.** After every answered
decision call it compares the server's prompt token count with its own
estimate, and looks at the reply's shape. A count under 60% of the
estimate, or a reply that ignored the format with no thinking and no
budget cut-off to explain it, adds one to `Stats.PromptTruncations`, is
named in the trace as `prompt_truncation` (`count` or `format`), and logs
`bot prompt may have been cut short`, at most once per seat every ten
minutes. The move is played as usual. `format` is the weaker sign: a
model that read the instructions and ignored them looks the same, so
confirm it with `boteval probe`. `boteval arena` prints the count under
its funnel table when there is one. Seats on the Anthropic transport are not
watched: that API refuses a prompt that does not fit.

**The reply names its move twice, and on a local endpoint it cannot
name one that is not listed (#2196).** The model answers `{"index": n,
"move": "<that entry's text>", "why": "…"}`. On the OpenAI-compatible
transport the request carries `response_format: json_schema` with
`index` an enum of exactly the listed indices and `move` an enum of
their labels, so a server that applies the schema as a grammar (Ollama
does) cannot write a number past the end of the list — which was half
of qwen3.6:35b-a3b's replies on the probe's window before this. A
server that 400s on `response_format` is asked again without it, once,
and is not sent it again for the life of the process. Whatever the
transport, the funnel then resolves the reply against the list it
showed: the number when the label agrees or is absent; the label when
the number is off the list or names a different move and the label
names exactly one listed entry; the number again when the label names
none (or names two identical lines); and the heuristic's move when
neither names a move. Neither can select a move that was not shown.
How each used reply resolved is counted in `Stats.ByPick` and the
arena's `picks` column (`index`, `index-unlabelled`, `label-rescued`,
`label-corrected`, `label-mismatch`), next to `out-of-range` under
`fallbacks`.

**The picks land, and they are still worse than the heuristic's.**
Measured 2026-10-11 (#2196), `qwen3.6:35b-a3b` Q4_K_M on Ollama
0.35.1, 16k context, thinking off: on the probe's window the pre-fix
build named an unlisted move 4 times in 10 and the fixed build 0 in 10.
A 60-game two-seat arena (assisted against the heuristic, mirror
izzet-aggro, rotation on, seed 2026100401) made 3,199 model calls with
0 out-of-range replies and 0 timeouts (10 picks label-corrected, 6
replies malformed by a `why` cut off at the 128-token cap), and the
heuristic won 58 of 60: the model seat's win rate was 3.3%, 95% CI
0.9–11.4%. The model chose the heuristic's move on 35% of the windows
it decided. A third of the rest were a mana ability or an activation
where the heuristic passed or cast a spell, and the model seat missed
twice as many land drops in its turns 2–4 (19% against 10%).

The probe sends what the seat sends — the same `OpenAIClient`, so both
thinking-off fields go with it — which means **`THINKING: suppressed`
is the expected verdict now that `reasoning_effort` ships**. A probe
that still says "not suppressed" is telling you this server honours
neither field, and that tier will play the heuristic on every window.

Point it at a Scryfall dump. Without one the static block is the deck
NAME alone, about 1.5 KB, and the truncation verdict is then measuring
a prompt an order of magnitude smaller than the one a real seat sends.

```bash
make -C server build-boteval
CMDCTRL_BOT_MODEL=qwen3:14b \
  ./server/bin/boteval probe --endpoint http://192.168.1.18:11434 \
    --dump data/scryfall/default-cards.json
```

**Running without one is still a supported deployment.** The model
tiers are complete policies with no endpoint — they play the rules
filter plus the heuristic — which is what makes every model failure
cheap, and what the model-outage drill proves: kill the endpoint
mid-game and the table plays on to a winner without stalling. What a
server with no endpoint does NOT do is offer those tiers in the
picker, because a seat playing the heuristic under the `assisted`
label tells you something false about the game you are in. A seat
already at the table when an endpoint goes away keeps playing; a new
one cannot be seated at a tier this server cannot honour.

---

## Which colour a bot names (#780)

Every `choose_color` prompt (CR 105.4) offers five legal answers and, on
its own, says nothing about which one the card wants. So a bot with no
other information named the colour its hand needed most — right for
Coldsteel Heart, right by accident for Selective Obliteration, and a
self-inflicted board wipe for Wash Out, where a mono-green bot named
green and bounced its own permanents while leaving the opposition's
alone.

The prompt now carries the card's own declaration of what it will do
with the answer (`color_purpose` on the wire, `game.ColorPurpose` in the
catalog), and the policy is one function switching on it —
`colorChoiceValue` in `aiseat/heuristic/choices.go`. There are no
per-card branches anywhere in it.

| Purpose | Cards | What the bot names |
|---|---|---|
| `mana` | Coldsteel Heart, the Thriving lands, the Gates, and the one-colour lands (Uncharted Haven, Crossroads Village, Mirage Mesa, Valgavoth's Lair) | the colour its **hand** asks for most — the pre-#780 rule, unchanged |
| `benefit` | Heraldic Banner, Selective Obliteration | the same, with the colour it has most of on its **own board** breaking ties. Selective Obliteration's prompt is the exception below |
| `harm` | Wash Out | the colour that costs the **opposition** most net of what it costs the bot, priced with the same `permanentValue` the board evaluation uses |
| `filter` | Oona, Queen of the Fae | the colour most common among the opponents' **known** cards — their battlefield, their graveyards and the stack. Libraries and hands are counts on the wire and stay that way ([ADR 0033 §3](decisions/0033-ai-bot-seat.md)), so this is a proxy, and on a board that has shown nothing every colour ties and the enumerator's order decides |
| `protect` | Mother of Runes (Story Circle and the Circles of Protection are unwritten) | the colour of an opponent's spell or ability on the stack that targets one of the bot's permanents, first (#4312: what the grant is answering); then the **biggest threat** pointed this way: a declared attacker first (doubled, because protection is bought a beat before it is needed), then any creature, then any other permanent, then a spell on the stack. A creature in combat reads the opponent it is fighting instead (#7641, [below](#protection-is-evasion-6723-s75)) |

**A colour that keeps only itself (`PriceColorKeep`, `color_keep.go`,
#7696).** Selective Obliteration exiles every permanent unless it is
colourless or *only* its controller's chosen colour, so a multicoloured
permanent goes whatever its controller names. Under the benefit arm the
hand led: in data57's seed 7800205 a seat holding a mono-black 9/10
Fandaniel and a black-green Hazel named green for the green cards in its
hand and lost both. A benefit prompt whose source on the stack is a
partial exile or destroy sweep of all permanents (the card's declared
`Sweep{all_permanents, exile, Partial}`) is now priced by the
`permanentValue` of the bot's own permanents of exactly that one colour,
the hand's need only breaking ties. `heuristic-without:PriceColorKeep`.

**An undeclared prompt keeps the old rule.** The purpose is a string,
its zero value is "nothing was said", and the default arm is the
hand-need scoring exactly as it was — so a card nobody has annotated
plays no worse than it did yesterday. What stops one *staying*
unannotated is a catalog guard rather than a runtime check:
`cards/effects/color_purpose_guard_test.go` scans the catalog's source
and fails the build for a `choose_color` prompt whose first argument is
not one of the declared constants, in the style of #806's and #810's
lints.

**The ENUMERATOR orders by the purpose too (#986).** The table above is
the policy's scoring; it is not the only reader. Until #986 the
enumerator offered every colour prompt's answers in one order — "what
this seat has most of on the battlefield" — whatever the prompt was
for, which meant the `random` tier, a heuristic that scored two colours
the same, and any future "take the first offered answer" all got the
Coldsteel Heart answer for a Wash Out. `legal.OrderColorOptionsLocked`
(`server/internal/legal/color_order.go`) now ranks them by the same
purpose, in battlefield counts only:

| Purpose | Ranked by |
|---|---|
| `mana`, `benefit`, undeclared | permanents the chooser controls of that colour — the pre-#986 rule, unchanged |
| `harm` | permanents the OTHER seats control of that colour, minus the chooser's own |
| `filter` | permanents the other seats control of that colour; the chooser's own board is not a term |
| `protect` | the greatest POWER among creatures other seats control of that colour — one 8/8 outranks four 1/1s |

It is an ORDERING and never a filter: every answer the engine accepts
is still offered, so the policy still sees all five and still re-ranks
them. It is not a second scorer either — it is battlefield counts, not
`Weights`, and it is deliberately the crudest public proxy for each of
the questions `colorChoiceValue` asks properly. What it fixes is the
seats that have no policy: the `random` tier, a tie-broken heuristic,
and the human, whose `color_options` buttons come off the same call so
that the first button and the first enumerated move are always the same
colour.

This is a FUNCTION and not an `Options` hook, which is the difference
from #687's `OrderTargets`. Ranking a board by what a spell is worth
against it is a policy question and `legal` may not import `aiseat`, so
the target ordering is injected by the seat. A colour prompt's order is
a reading of the card's own printed text against public counts, it has
to be identical for a bot and for a human because both read it off the
same prompt, and `legal` is the layer both already go through.

## How the heuristic prices a card

[ADR 0126](decisions/0126-bots-that-play-their-decks.md) (S66) rebuilt
this. Before it, every non-creature permanent was worth exactly what a
card in hand is worth (`Weights.Permanent` 1.20 against `Weights.Hand`
1.20), a small creature or a cheap spell was worth less, and the
heuristic never cast about a third of each curated deck: every mana
rock, every enchantment engine, the tutors, the loots and the
sacrifice outlets.

The heuristic still reads no oracle text ([ADR 0033
§3](decisions/0033-ai-bot-seat.md)). Every price below comes from a
field the seat's own view carries: `mana_abilities`, `ability_rows`,
`activated_abilities`, `additional_cost`, and the catalog-declared
`purpose` ([docs/protocol.md](protocol.md)).

### The bar a move has to clear

A cast is priced as what the card is worth once it resolves, less
`Weights.Hand` (1.20) for the card leaving the hand (`valueOfCast`,
`resolvedValue`). The bot takes the best move that scores above its bar:

| Where | Bar |
|---|---|
| Its own main phase, empty stack | `PassThreshold`, 0.25 |
| Anywhere else | `InstantThreshold`, 1.50: holding an instant is a real option |
| One of the two leftover windows (below), for a move that costs only mana and taps | `LeftoverThreshold`, 0.00 |
| Any window, for a move whose only non-mana cost is sacrificing permanents that are dying anyway | `LeftoverThreshold`, 0.00 |
| Any window, for a row that spends counters from its own source while that source is dying anyway, at nothing of the bot's own (#6682) | `DoomedCounterBar`, −1.00 |
| Any window, for a row whose only costs are mana and tapping its own source while that source is dying anyway (#7303, `DoomedTapRows`) | `LeftoverThreshold`, 0.00 |

### Mana sources

**On the battlefield** (`permanentValue`), a non-land mana source is
worth `ManaSource` (1.00) for its first mana and `ManaPerExtra` (1.00)
for each further mana its best repeatable ability makes. Repeatable
means a tap ability with no sacrifice or exile-itself cost. The amount
is the number of symbols in `produced`, net of the ability's own mana
cost: Sol Ring makes two and is worth 2.00, and a Signet's "{1}, {T}:
Add two" makes one. A land is priced as before. A mana creature is
priced as a creature.

**At cast time only**, a ramp premium (`rampPremium`): `RampPerMana`
(1.00) times the smaller of the mana the source makes and the bot's
mana deficit.

```
want    = the largest mana value among the other cards in hand and the
          commander (with its tax), capped at RampWantCap (7)
sources = the mana the bot's own repeatable sources make, tapped or not
deficit = max(0, want − sources)
```

The premium is large while the bot cannot cast what it holds, and it
falls to nothing as the bot catches up, with no turn counter:

| Card, situation | Price |
|---|---:|
| Sol Ring, turn 1, a five-drop in hand | 2.00 + 2 × 1.00 − 1.20 = **+2.80** |
| Arcane Signet, deficit 3 | 1.00 + 1.00 − 1.20 = **+0.80** |
| Arcane Signet, deficit 0 | 1.00 − 1.20 = **−0.20**: not cast |

Rituals, Lotus Petal, Treasures and the Altars are not priced as mana
sources. Their mana is one-shot, and what it is worth is the spell it
lets the bot cast this turn, which needs a plan the heuristic does not
make. That is still so after #6666: with `Config.PriceOneShotCasts`
(`one_shot_cast.go`) the cast of a one-shot permanent (not a land, a
creature or a planeswalker; no triggered or static row; every activated
or mana ability sacrifices it: Lotus Petal, Lion's Eye Diamond, Wayfarer's
Bauble) is not charged `Weights.Hand` for the card it spends, since in
hand it does nothing and cast it keeps its use. So Lotus Petal (−0.20
before, cast in 2 of 17 seat-games) is cast and waits for a payment that
needs it, but the turn plan does not count its mana. A card in hand
carries its activated rows as `ability_rows` labels only, read for
"Sacrifice <name>" or "Sacrifice this". The row that cracks such a
permanent is #6759's `Config.CrackOneShots`. Off in `BaselineConfig` and
in the arena's `heuristic-nooneshotcasts`.

### Other permanents, by role

A permanent that is not a creature, a planeswalker, a land or a mana
source (an enchantment or artifact engine, an Equipment, a Vehicle, an
Altar) is worth:

```
max(Permanent 1.20, PermanentPerMana 0.50 × mana value) + rowUtility
```

`rowUtility` adds `RowTriggered` (0.60) for each triggered row in
`ability_rows`, `RowStatic` (0.50) for each static row and
`RowActivated` (0.40) for each activated row, counting at most `RowCap`
(3) rows. A creature gets the same `rowUtility` on top of its body,
before the tapped, summoning-sick and restriction multipliers.
Keywords and mana abilities are not rows, so a flier is not paid twice
and a mana elf is priced as a mana source.

Rhystic Study (mana value 3, one triggered row) is 1.50 + 0.60 − 1.20 =
+0.90. Viscera Seer (a 1/1 with one activated row) is
0.90 × (1.45 + 0.40) − 1.20 = +0.47.

The rows say that a card does something, not how much. A drawback row
(Sulfuric Vortex's damage to its own controller) counts as a plus. A
card the engine does not implement has no rows, and keeps the flat
`Permanent` and [ADR 0037](decisions/0037-unimplemented-card-signal.md)'s
penalty.

This is the same `permanentValue` the board evaluation uses, so an
opponent's Rhystic Study is now worth removing, and a Blood Artist is
worth more than a vanilla 1/1 when the bot chooses what to sacrifice.
`CombatValue`, which the combat planner compares attackers and blockers
with, is still the body alone.

### The two leftover windows

Mana empties between steps, and a tapped permanent untaps in its
controller's untap step. So in two windows, with the stack empty, a
move that spends only mana and taps costs nothing the bot would
otherwise keep, and it needs to clear only `LeftoverThreshold`
(`LeftoverWindows`, `windows.go`):

- **The bot's own second main phase**, for sorcery-speed moves that tap
  no creature. An instant, a flash spell or an instant-speed ability
  waits for the next window instead, keeping the mana up meanwhile.
- **The end step of the seat whose turn comes just before the bot's.**
  This is the end-of-turn Entomb, Vampiric Tutor or loot. "Whose turn
  comes next" is the engine's answer, `turn.next_seat`
  ([ADR 0188](decisions/0188-skipped-turns-and-turn-bound-effects.md)
  Decision 9, #3566): a queued extra turn, a skip charge and a departed
  seat are all in it. Until #3566 the heuristic rotated from the
  ACTIVE seat, so in seat 2's extra turn after seat 0's it named seat 3
  where seat 1's turn begins, and it opened this window for the wrong
  bot. A view without the field (an older server) falls back to that walk.

A Treasure's mana does not empty: it keeps to the next turn until it is
sacrificed. With `LeftoverKeepsTreasures` (`leftover_treasure.go`, #7244),
a move whose mana is more than the bot's untapped repeatable sources make
(the source a row taps left out) is not leftover, since the auto-tapper
would crack a Treasure, a Gold or a Lotus Petal to pay it; it keeps the
normal threshold. The bot had cracked three Treasures for Tocasia's Dig
Site's surveil 1 in the end step before its turn.
`heuristic-leftovertreasures` turns it off; `BaselineConfig` leaves it off.
With `LeftoverTreasureBuysMana` (#7360) a cast that makes at least the
mana its Treasures pay every turn after (a mana rock or dork by its
repeatable mana, a spell by the lands its purpose puts onto the
battlefield) is leftover again: the Treasure becomes a mana every turn,
so nothing that keeps is lost. Roll-up 38 had held Arcane Signet,
Perception Bobblehead and Rampant Growth in hand beside a Treasure.
`heuristic-treasurekeptfromramp` turns it off; `BaselineConfig` leaves it
off.
With `LeftoverRampSparesCreatures` (#7443) that mana must come from
one-shot sources that are not creatures: a Treasure, a Gold or Lotus Petal
pays, and an Eldrazi Scion or Spawn does not. A Scion is a body and a
sacrifice outlet's fuel, so a rock it would pay for keeps the normal
threshold. data47 found roll-up 45 sacrificing a Scion for Thought Vessel
and two Scions beside Drowner of Hope for Conversion Apparatus, both at the
leftover bar. `heuristic-rampsacscreatures` turns it off; `BaselineConfig`
leaves it off.

### Extra and skipped turns (#3566)

A whole turn is priced by one weight, `Weights.Turn` (6.00: a draw, a land
drop, a full untap and the mana to spend it, in the units of a 1.20 card
in hand). A declared purpose's `extra_turns` (Capture of Jingzhou, the
extra-turn rows of Magosi, Magistrate's Scepter, Avatar Kuruk and
Timestream Navigator) is credited that much, and `skips_turns` (Magosi's
third ability, Meditate's clause) is charged it. "Target player takes an
extra turn" (Time Warp 1, Time Stretch 2) is a target entry, priced like
a draw: a turn gained at the bot, a turn gained at an opponent counted
against it, so the bot aims it at itself. A spell that skips a turn is
exempt from `SpellFloor`: the floor is a card that replaces itself, and
the turn is a price. `BaselineConfig` sets the weight to zero, which
prices turns at nothing and keeps the mana-value proxy.

A turn skipped only when an optional cost is paid, or only when the
permanent is turned face up, is declared under `kicked` or
`turned_face_up` (#3762). The bot adds `kicked` to a cast that pays the
kicker (Waterspout Elemental: the creature bounce and the lost turn) and
prices the unkicked cast as the body it is. It charges `turned_face_up` to
the `turn_face_up` special action (Unstable Hulk), so at `Weights.Turn`
6.00 it will not flip a Hulk for the flat special-action value on its own.
The +6/+6 and trample ride the same slot as a `pump` (#3776): the flip is also
worth the attack the pump enables this turn, the pumped creature's attack less
the plain one, plus the lethal bonus when the pump is what makes the swing
kill a seat, so a flip for lethal is taken and a flip with nothing to attack
into, or after combat, is not. `PriceFaceUpPump` turns it off
(`face_up_pump.go`).

Final Fortune, Last Chance and Warrior's Oath take an extra turn and lose
the game at its end step, so they declare no `extra_turns`: a bot that
priced the turn as a gain would cast them. Lethal Vapors' "you skip your
next turn" is on an any-player row, which `Register` refuses a turn
amount on, so a bot never activates another player's copy.

The model prompt and the MCP seat read the same facts from
`aiseat/boardtext`: the turn line says "(combat 2)" or "(main 3)" in an
added phase and ends "next turn: <seat>", and a seat line says "skips
their next turn" or "skips their next 2 turns".

When the engine's `turn.pass_hint` is set (#3826) the turn line ends with "last
priority this turn: passing ends your turn" or "last priority before your
turn: passing starts your turn", so a model weighs its last window to act
before the turn changes.

A land sacrifice counts as mana here when the same cast's declared
`purpose.lands` more than replaces it
([#2469](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2469),
`landSacrificeIsNetMana`). Harrow sacrifices a land and puts two onto the
battlefield untapped, so it ends with a land more than it began with and
spends nothing the bot would keep; it gets `LeftoverThreshold` like a
move that costs mana and taps. A land sacrifice with no `lands` purpose
behind it, one that does not replace what it sacrifices, and a sacrifice
of anything but the bot's own land keep the normal bar. Its price is
the land it nets (see "Purposes" below).

**The bot's own upkeep and draw step are not a spend window.** A land
tapped there stays tapped through both of its main phases, so the mana
is exactly what the turn's main-phase plays would use. With
`WaitForMain` on (`waitmain.go`, ADR 0126's amendment of 2026-10-12, the
owner's gate on [#2457](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2457)),
an instant cast there with an empty stack waits for the main phase,
where the same cast is still on offer beside every sorcery-speed use of
that mana. Its reason reads `wait for the main phase: …`. A cast in
answer to something on the stack is not held. With
`ActivationsWaitForMain` (#6700) an instant-speed activated ability with a
mana cost waits the same way: round 9's judged windows had Treasure Vault
for X=3 (six mana and the land for three Treasures) and Academy Ruins
putting an Ornithopter on top in place of the draw, both in the bot's own
upkeep. An activation that costs no mana is not held.
`heuristic-upkeepactivations` seats today's heuristic without it.

The gate read instant speed off the card, and an activation off the
battlefield, so two plays from hand slipped past it (#6700). With
`Config.WaitForMainFromHand` (`waitmain_hand.go`) a cast from hand that
costs mana waits whatever gives it instant speed (Kianne, Corrupted Memory
gave Thelonite Hermit flash, and four of six mana went in the upkeep), and
so does an ability that discards its own card, cycling and channel (Shark
Typhoon for X=3 in the draw step). Three plays the main phase offers too
late, or not at all, are not held: a miracle cast (CR 702.94a), an
activation labelled "only during your upkeep", and in the upkeep a channel
at a permanent that punishes the bot's draw. `heuristic-without:WaitForMainFromHand`
seats today's heuristic without it.

A stack that holds only triggered abilities that target nothing is held
the same way (`Config.WaitPastTriggers`, #6719). In round 11's
`judged-aa4f5409-1047-s2` two opponents' triggers that made the bot draw
(Dictate of Kruphix's and Kami of the Crescent Moon's) were on the stack in
its own draw step, and it cast Assassin's Trophy at Kaito in response.
Removing a source does not counter its trigger, and priority comes back
with the stack empty once they resolve, where the gate holds the cast. A
spell, an activated ability or a trigger with a target on the stack is
still answered. `heuristic-answerstriggers` seats today's heuristic
without it.

Two prices go with the windows:

- `SpellFloor` (1.30): an untargeted instant or sorcery the engine
  implements is worth at least a card that replaces itself and does a
  little more. That is 0.10 above the card it costs, so it clears
  `LeftoverThreshold` and stays under `PassThreshold`: cheap spells fill
  the leftover windows and do not crowd out development. A targeted
  spell is priced by its targets instead.
- `TapByTiming`: tapping one of the bot's untapped creatures to pay a
  cost is free in the end step before its turn. In the bot's own first
  main phase it costs the blocker and the attack it gives up. Elsewhere
  it costs a flat 0.30 for the blocker.

### Purposes: what a spell or an ability does

The catalog declares a `purpose` on a card, a mode, an alternative cost
or an activated row (`effects.Spec.Purpose`, [ADR 0126
§6](decisions/0126-bots-that-play-their-decks.md)). It is declared by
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
`populate` is priced at the best creature token the bot controls (the
copy untapped, as `bestPopulateCopy` prices a sacrifice payoff's), and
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
([ADR 0126's amendment of 2026-10-08](decisions/0126-bots-that-play-their-decks.md#amendment-2026-10-08-purposes-that-follow-a-modes-target-and-damage-priced-by-whether-it-kills),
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
are blocked ([the measurement](bot-measurements/4976-a-pump-of-the-announced-x.md)).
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
and lost head-to-head ([the measurement](bot-measurements/4977-cant-block-priced-by-the-attack-it-opens.md)).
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
run is in [the measurement](bot-measurements/4981-haste-for-a-t-ability-in-the-arena.md)).

### Board wipes

A purpose's `sweep` names what it removes (`matches`), how (`destroy`,
`exile`, `bounce`, `damage`, `minus`, `sacrifice`) and, for damage and
−N/−N, how much. With `PriceSweeps` on, a wipe is worth the change it
makes to the bot's own score (`sweepValue`):

```
ScoreEval(with the swept permanents removed) − ScoreEval(now) − Hand
```

`ScoreEval` weighs the opposition by `OpponentMean` and `OpponentMax`,
so a wipe into the table's leader is worth a lot, and a wipe into the
bot's own winning board is worth less than nothing.

- A destroy sweep spares an indestructible permanent.
- Damage and −N/−N spare a creature whose toughness is above the amount.
- A bounce takes half a permanent's value, because it comes back, and
  all of a token's.
- A sweep marked `partial` takes half of each permanent it matches,
  because the view does not say which ones it spares.
- `opponents_only` spares the bot's own permanents.
- `keeps_one_of_each_type` (#7399, #3615 judged37: Liliana, Dreadhorde
  General's −9) is a sacrifice of all permanents, declared `partial`, in
  which each affected player keeps one permanent of each type. With
  `Config.PriceKeepOneOfEach` (`keep_one.go`) it takes every permanent but
  each player's most valuable artifact, battle, creature, enchantment,
  land and planeswalker, instead of half of each. `BaselineConfig()` turns
  it off; `heuristic-keeponeflat` seats today's heuristic without it.
- `returns` (#7682) is what the sweep gives the players whose permanents it
  takes. With `Config.PriceSweepReturns` (`sweep_returns.go`) each player's
  loss is less by it: a creature token at its body, a card at `Hand`, a land
  at `ManaSource`, for each permanent taken (half for a `partial` sweep) or
  once with `per_player`. `total_power_counters` is one token as big as the
  power that player lost. Oversimplify, priced as a clean wipe (+12.52),
  leaves each opponent a Fractal of all the power it took, so the bot plays
  Island for Kodama of the East Tree instead (`judged-bbfde25a-920-s3`, with
  the declaration on its card). An opponent's sweep on the stack is read the
  same way, and the tokens block a swing planned after the bot's own.
  `BaselineConfig()` turns it off; `heuristic-without:PriceSweepReturns`
  seats today's heuristic without it.
  [Measurement](bot-measurements/7682-what-a-sweep-gives-back.md).
- A counted amount (`amount_counted`, #6703) is counted on today's board
  with `CountSweeps` on (`sweep_count.go`): the bot's permanents of
  `count_subtype` (Olivia's Wrath's Vampires, Mutilate's Swamps), its
  artifact creatures (Battle of Wolf 359), its domain (Planar Despair,
  Drag to the Bottom's 1 plus), the power of the creature the move
  targets (Showstopping Surprise, Chandra's Ignition), or its own
  graveyard: the card types
  among its cards (Deluge of Doom) or its permanent cards (Terror Tide),
  round 11 (#6755). The sweep then spares what it names:
  `spares_subtype` (the Wrath's Vampires) and, with `spares_target`, the
  creature it targets. Before, these sweeps read the move's X, which they
  announce none of, and removed nothing.
- `damages_opponents` (Chandra's Ignition, Soul Immolation, #7655): with
  `Config.PriceSweepOpponentDamage` on (`sweep_opponent_damage.go`), the
  sweep's X or counted damage to each opponent is priced by `giftsValue`,
  as every declared damage is: the points, the premium for a seat in danger,
  `LethalBonus` for a seat it kills. The kill search counts it as damage to
  each opponent, and lets the creature that `spares_target` spares attack
  after the sweep. Off in `BaselineConfig()`;
  `heuristic-without:PriceSweepOpponentDamage` seats today's heuristic
  without it. [Measurement](bot-measurements/7655-a-decking-mill-and-a-sweeps-damage.md).
- A triggered sweep on the stack (#7803, judged56) is read where a spell's
  is, with `Config.StackTriggerSweeps` (`trigger_sweep.go`): the "dying
  anyway" share of a sacrifice and the doom a permanent is first seen
  under. `aiseat.TriggeredItemSweep` reads the item's row's own `sweep`
  (a saga chapter), or else its source's card-level sweep when that
  source has one bare triggered row and the item names it (Bane of
  Progress, Whiptongue Hydra). Layer A's value-only rule escalates under
  such an item. Before, Bane of Progress's enters trigger doomed nothing,
  and the bot passed a free sacrifice outlet with its artifacts about to
  die. `BaselineConfig()` turns it off;
  `heuristic-without:StackTriggerSweeps` seats today's heuristic without
  it. [Measurement](bot-measurements/7803-a-triggered-sweep-dooms-what-it-takes.md).

A wipe gets no `SpellFloor`.

### Discards and discard payoffs

With `DiscardCostByCard` on, a card discarded to pay a spell's cost
costs what that card is worth to the bot (`cardValue`, the price the
cleanup discard used before #2691), not a flat 1.20. A spare land late in
the game costs about 0.30. The bot's last land in hand, while it has
fewer than `LandsWanted` (5) sources, costs `LastLandDiscard` (1.00)
more. The enumerator offers one payment per combination of cards, so
the bot pays with the cheapest. Unexpected Windfall discarding a spare
land is cast. Discarding the only land in hand early, it is not.

With `DiscardCountsAllSources` (on, #7814, `discard_cost_sources.go`), both
"sources" above are the mana sources the bot controls, tapped or not
(`manaSources`), not the mana it has untapped right now. A bot that
tapped out in its main phase keeps its lands tapped through every
opponent's turn. Read off the untapped count, eight lands with two open
made a ninth land in hand a "wanted" one, and the last-land penalty
applied too. Thrill of Possibility pitching that Swamp was priced
−1.30, and it was cast once in 607 offers over data67's 32 precon games.
`heuristic-without:DiscardCountsAllSources` seats the old count.

With `DiscardKeepsHeldPick` (on, #7177), a removal card the window holds
for an opponent's turn (`hold_removal.go`) costs at least its best held
cast (`held_pick.go`'s `heldPickBest`) when a cost would discard it. A
held Lightning Strike at a 3/3 is not pitched to Windfall at its flat
0.60. `heuristic-discardsheld` seats today's heuristic with it off.

A triggered row can declare a `discard_payoff`. Mary Read and Anne
Bonny makes a Treasure for each Island, Pirate or Vehicle discarded,
and Marauding Mako takes a +1/+1 counter for any card. With
`PriceDiscardPayoffs` on, every discard of the bot's own card, whether
it pays a cost, answers a loot or happens at cleanup, costs `cardValue`
less what its payoffs pay:

```
TokenWeight × tokens
+ (Weights.Power + Weights.Toughness) × counters
+ DamageToOpponent × damage_each_opponent × live opponents
```

So with Mary Read out, the bot loots away the Island rather than the
Mountain.

A discard an opponent forces is priced by what the card does
(`discard_by_opponent.go`, ADR 0153 §5,
[#1861](https://github.com/krakenhavoc/cmd_and_ctrl/issues/1861)). The
hand card's `discard_by_opponent` is declared by the catalog
(`battlefield`, `library` or `trigger`), never read from its name, and the
bot uses it only when the prompt's `source` is a spell or ability an
opponent controls. A `battlefield` card (Obstinate Baloth, Dodecapod) is
put onto the battlefield instead of the graveyard, so discarding it gains
`cardValue`: with a Baloth and a land in hand, an opponent's Mind Rot
makes the bot pitch the Baloth. A `trigger` card costs less by what its
`on_opponent_discard` row pays, in the units above (Metrognome's four
Gnomes are `4 × TokenWeight`). `library` is declared and not priced. The
bot does not hold a Baloth in hand to bait the discard.

A card that can turn itself into a card is a cheaper discard
(`SelfReplacingDiscards`, `self_replacing.go`, ADR 0126's amendment of
2026-10-12, [#2457](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2457)).
The bot reads it from the hand card's `zone_abilities`: a `discard_self`
row whose cost is otherwise mana and whose declared purpose draws
(cycling) or tutors (typecycling, transmute). Discarding it spares the
mana cycling it would cost, so it costs `SpellPerMana` per mana of that
row less, and never less than the card cycling would find
(`Weights.Hand` per card):

```
min(price, max(Hand × cards, price − SpellPerMana × the row's mana value))
```

`price` is what the discard costs otherwise (`cardValue` for a cost,
`handKeepValue` for a discard the bot chooses). A 1/1 with cycling {2}
costs one card; a 6/6 with cycling {2}{G} keeps its price less 1.80. A
land is left alone: it is a land drop first. In the S66 review position
`do-not-windfall-away-the-last-land` Unexpected Windfall now prefers to
pitch Marauding Mako (+1.50) over Arcane Denial (+1.00).

### Which card a discard gives up (#2691)

With `DiscardByDistance` on, a card the bot discards from its own hand
(the cleanup discard, a discard prompt, the cards a loot or a rummage
names) is priced by `handKeepValue` (`card_choices.go`), not
`cardValue`:

- **Spells and permanents share a scale.** An instant or sorcery is
  worth `DiscardSpellPerMana` (1.00) per mana value, about what a
  creature's body prices per mana. `cardValue` prices it at
  `SpellPerMana` (0.60), a cast-time proxy, so a cheap answer was always
  the first card out.
- **Distance to castable.** The card is multiplied by
  `DistanceDiscount` (0.60) for each mana it is short: the larger of its
  mana value less the bot's mana sources and the lands in its hand, and
  its coloured pips less the sources and lands in hand of each colour.
  On two lands with none in hand, a seven-drop is five short (×0.08) and
  a Counterspell with one blue source is one short (×0.60), so the
  seven-drop goes. `cardValue`'s flat ×0.60 for any card more than one
  mana away is not applied.
- **A land is worth what it brings the hand closer to castable**: for
  each nonland card in hand, its keep value with the land less its keep
  value without it, and never less than the land's `cardValue`. While
  the bot has fewer than `RampWantCap` (7) mana sources it is also never
  less than `DiscardLandFloor` (2.50), the land drop it will want later:
  that keeps the old order between a land and a spell on the new scale
  (a land beats a two-mana spell and loses to a three-mana one). Past
  seven sources, with everything castable or a second land in hand
  covering the same gap, a land is worth its `cardValue` and is the card
  to pitch. Without the floor, raising the spells tipped the discard onto
  lands, and the bot missed more land drops.

The cast-cost discard (`DiscardCostByCard` above), the scry, the
sacrifice and the fuel pricer still read `cardValue`.

**A surplus land is not kept over a spell (#6768, S75).** The land floor
went to every land in hand below seven sources, so at five lands with four
more in hand the bot discarded Doom Blade and kept every land. With
`Config.LandFloorCountsHand` (on, `surplus_land.go`) a land gets the floor
only while the bot's sources and the other lands in its hand stay below
`RampWantCap` without it. A surplus land is priced by what it brings the
hand closer to castable, as above seven sources. `BaselineConfig()` turns
it off; `heuristic-landfloorall` seats today's heuristic without it.
`Config.RockCoversLand` (on, `surplus_land.go`) counts a mana rock in hand
whose mana value the bot's sources already pay as one more source toward
that cap: at six lands, Frantic Search's discard kept a Mountain over
Talisman of Creativity and Thermo-Alchemist (`judged-2bbd079a-1393-s0`).
`heuristic-rocksnoland` turns it off.

`Config.DiscardSeesGraveyard` (on, #7242, `discard_graveyard.go`) prices a
nonland discard by what the card still does. A hand card whose flashback the
bot can pay (`flashback_cost`, plus `flashback_life` below its life) keeps
1 − `FuelRecast` (0.45) of its keep value, since it is cast again from the
graveyard: connive pitches Deep Analysis over Lightning Strike
(`judged-50945cb6-1177-s1`). A spell whose declared life loss to its caster
(`damages_controller`) is at least the bot's life keeps nothing: at 1 life
Anguished Unmaking (now declaring 3) goes before a Mountain
(`judged-719f0c8c-1807-s2`). With it off, a flashback that pays life is
not credited to a hand cast either. `heuristic-discardmissesgraveyard` turns
it off.
`Config.DiscardSeesCheapFlashback` (on, #6768) also credits a flashback that
is cheaper than the hand cast with the mana it saves, less the life it pays,
at the same `FuelRecast` share. Deep Analysis ({3}{U}, flashback {1}{U} and 3
life) keeps under 1.0 rather than 1.8 at a healthy life total, so it goes
before Rapid Hybridization (`judged-403ae8ad-1380-s2`). A flashback that
costs more than the hand cast (Faithless Looting) is priced as before.
`heuristic-without:DiscardSeesCheapFlashback` turns it off.

`Config.DiscardSeesUncastable` (on, #7242, `discard_uncastable.go`) reads two
more ways a card in hand can't be cast to any use, both already on the view.
A `{C}` pip can be paid only with colourless mana (CR 107.4c), so it counts
as a gap like a colour's when the bot's sources and the lands in its hand
make none: on Islands and Swamps, Eldrazi Confluence goes before the only
land (`judged-520d49c6-507-s1`). An instant or sorcery whose declared draw is
more cards than the library holds would lose the game (CR 704.5b) and keeps
nothing: Shamanic Revelation goes before Counterspell
(`judged-e772f1dc-2289-s3`). The `{C}` gap is also read by a look at the
library and the opening hand's bottom. `heuristic-without:DiscardSeesUncastable`
turns it off.

`Config.DiscardKeepsAnswers` (on, #7242, `discard_answers.go`) charges 0.5
more for discarding a card that declares the `remove` answer (removal or a
counterspell), discounted for the mana the bot is short of casting it. A
card the bot has no use for (`DiscardSeesDeadCards`) gets nothing. By
body alone, High Priest of Penance (1/1) went to Mindlash Sliver before
Elvish Healer (1/2) (`judged-d085e272-341-s2`).
`heuristic-without:DiscardKeepsAnswers` turns it off.

`Config.DiscardSeesReturn` (on, #7242, `discard_return.go`) credits a
discard with `FuelRecast` (0.55) of the card's keep value when a row of the
card declares that it returns itself from the graveyard (`self_return`) for
mana and life the bot can pay, unless a permanent exiles every discard. A
creature a held reanimation would return as well gets the larger of the two
credits, not both. Bloodghast goes to Lord Windgrace before
Aftermath Analyst (`judged-7cfe592e-755-s0`) and Abrade
(`judged-acea2fa5-832-s0`), and Master of Death before Whispering Snitch
(`judged-3f9daae6-1343-s3`); those frozen views now carry the declaration,
as #6655's and #6696's refreshes did, and leave `known-misses.txt`. The owner
decided on 2026-12-24 that the return is declared on the card, not read from
the row's label or zone. Declared so far: the landfall and upkeep returns
(Bloodghast, Squee, Master of Death, Pyre Zombie, Silvan Reveler, Hormagaunt
Horde, Ghastly Remains, Akoum Firebird) and seven with a mana cost
(Reassembling Skeleton and its kin). A return with another condition or cost
is left out. So is Anger, which works from the graveyard without returning
(`judged-42c4382e-1797-s0`, `judged-7edd50c5-1208-s2` stay known misses).
`heuristic-without:DiscardSeesReturn` turns it off.

Three more switches (`discard_board.go`, #7615), on by default and off in
`BaselineConfig`, read the bot's battlefield for what a hand card is worth to
keep. `DiscardKeepsEntryPayoffs` adds the creature-enter payoffs the bot
controls to a creature card, so with Purphoros out Big Score goes before
Person of Interest. `DiscardKeepsVehicles` keeps a Vehicle at no less than
half its crewed body while the bot controls a creature, so Ugin's Mastery
goes before Skysovereign. `DiscardKeepsScarceColor` breaks a tie between two
lands of one price: the land of the colour with fewer sources is kept.

Two more (`color_short.go`, #7615), on by default and off in
`BaselineConfig`, come from `judged-c340ace4-642-s3`. `ShortPaysPipsOnce`
lets each source pay as many coloured pips as it makes mana, so one
Spectator Seating no longer pays both the {R} and the {W} of a card held;
it changes every price that asks whether a hand card can be cast soon.
`DiscardKeepsLastLand` adds `LastLandDiscard` to the only land in hand while
the bot has fewer than `LandsWanted` sources, as a discard paid as a cost
already did. `heuristic-without:<switch>` turns each off.

`Config.DiscardSeesDeadCards` (on, #7242, `discard_dead_cards.go`) reads four
more cards the bot has no use for:

- A spell whose mana value in damage from an opponent's cast punisher
  (`damage_is_cast_mv`: Kaervek the Merciless) is at least the bot's life
  keeps nothing: at 2 life Thought Vessel goes before a Swamp
  (`judged-da80e21d-2070-s3`).
- A spell that only adds mana for each of something (`mana_counted`) keeps
  nothing while there is none on the board and none in the bot's hand or
  command zone: Brightstone Ritual with no Goblin (`judged-3f43e1c9-1821-s0`).
- An instant or sorcery that only puts lands onto the battlefield is spare
  once the bot has `RampWantCap` sources, can cast all it holds and has no
  landfall payoff. It goes after a surplus land and before a live spell:
  Farseek at 11 lands goes before Ghostly Prison (`judged-d32a21ac-1795-s0`).
- A land loses `DiscardLandFloor` when the bot can play better lands from the
  same hand through the end of its next turn, and those give it `LandsWanted`
  sources and cast everything it holds. More mana, then untapped, then the
  colours the hand needs say which land is better: a tapped dual goes before
  the Mountain and before Abrade (`judged-7833f2c6-658-s2`).

It changes every price that reads a hand card's keep value: a discard, the
cleanup, a rummage's or loot's cost, a put from hand and Sylvan Library's
pick. `heuristic-without:DiscardSeesDeadCards` turns it off.

`Config.DiscardSeesGains` (on, #7242, `discard_gains.go`) prices what a
discard gets the bot. The row asking for it may draw more for some cards:
Lord Windgrace's +2 draws one more for a land (`discard_payoff.draws`), worth
`Weights.Unknown` a card. The seat's `hand_from_graveyard` says which hand
cards are still of use in the graveyard. A land the bot could play from there
(Titania, Nature's Force), or that a permanent it can activate returns
(Windgrace's −3), keeps `FuelRecast` of its worth. The best creature a
reanimation it can pay for would return (Persist in hand) is worth its body,
less the best body that reanimation could already return; Currency
Converter's "you may exile that card" is then declined. A permanent that
exiles every discard (Bag of Holding, `exiles_discard`) takes the land's and
the creature's credit away, and one that may takes the land's.
`heuristic-without:DiscardSeesGains` turns it off.

### The order of its own triggers (#6676, S75)

When several of the bot's triggers wait at once, the engine asks it to
order them (CR 603.3b) unless it can tell the order changes nothing
(#2884). The answer lists them in resolution order, first resolves
first. Until #6676 every ordering scored the same and the declared one
won, so Tatyova's landfall draw resolved before Temple of Mystery's
scry, and City of Brass's 1 damage before Y'shtola's 2 life.

`Config.OrderTriggers` (`trigger_order.go`) reads each trigger from its
label and its source's declared row purpose and prices an ordering by
the pairs it puts the right way round: a token or creature maker before
what counts the board or pumps the team; +1/+1 counters before what
reads power; a draw before a discard or "put a land from your hand"; a
scry or surveil before a draw; life gain before the bot's own life loss
(decisively when the loss would be lethal) and before a life-total
check; what kills before what counts the creatures that died this turn.
A batch it cannot read keeps the declared order. Placing a trigger an
opponent would want to respond to is not priced.
`heuristic-notriggerorder` turns it off in the arena; `BaselineConfig`
leaves it off. The rules live in `protocol/trigger_order_suggest.go`
(#6689), where the view also uses them to pre-sort a player's
trigger-order prompt (`trigger_order_suggested`), so a player's default
is the order the bot would pick. An ability the printed clause quotes (a
token's, in its reminder text) is not read as the trigger's own, so an
investigate is no draw and a Food maker no life gain (#6751). A count of
cards in a graveyard or of what the trigger itself destroyed is no board
count, "for each attacking creature" is one, and a count of creatures
puts only creature makers first (#6799). "Each player draws" is the
controller's draw too, connive is a draw then a discard, and "a +1/+1
counter on each Vampire you control" puts a Vampire maker first (#6766,
three round-10 judged positions). A put from the hand onto the
battlefield ("a permanent card", "creature cards": Kodama of the East
Tree, Ghalta) is a creature maker and a hand reader a draw goes before,
"reveal the top card of your library and put it into your hand" is a
draw, and "Drakes you control each get +X/+X" is a team pump that puts
a Drake maker first (#6864, round-12 audit). +1/+1 counters go before
what proliferates them, doubles them or counts the creatures with one,
and evolve is a counter maker (#6863: Avenger of Zendikar before
Evolution Sage, Scurry Oak's evolve before Armorcraft Judge). A
proliferate goes before a doubling of +1/+1 counters, which then doubles
the counter it adds (#7095: Evolution Sage before Mossborn Hydra). A
batch of more than six triggers is not priced in every order: it is
improved by moving one trigger at a time to wherever the order's price
rises most, so a trigger no rule orders cannot block a move, as it did
when adjacent swaps left ten Cordial Vampire counters before Clavileño's
Vampire Demons (#7094). A trigger
that copies its controller's other triggered abilities (Ulalek, Fused
Atrocity) resolves before the ones it would copy (#6862). Energy a
trigger gives ("you get {E}{E}", Satya, Aetherflux Genius) goes before a
trigger that pays energy ("you may pay {E}{E}", Filigree Racer,
Aetherstorm Roc) or counts it ("the amount of {E} you have", Razorfield
Ripper); a delayed payment the trigger sets up is not read as its own
(#6942). An exile with a hit counter (Mari, the Killing Quill's, Etrata,
the Silencer's) goes before a trigger that removes one ("you may remove a
hit counter from a card that player owns in exile"), so the removal can
take a card that died in the same step (#7474). Mana or a mana token a
trigger gives its controller (a Treasure, Gold or Powerstone, an Eldrazi
Spawn or Scion, "add {R}") goes before their "you may pay {N}. If you do,
…" (Emperor Mihail II, Lifecrafter's Bestiary, Timothar, Baron of Bats),
so a tapped-out player can pay with it; a maker that pays mana itself, or
costs life before a payment that also takes life, keeps its place
(#7491). An untap
(Amulet of Vigor's "untap it") resolves before a bounce land's "return a
land you control to its owner's hand", so the land can be tapped for mana
before the return (#6962). A pump until end of turn ("it gets +2/+2")
resolves before what reads power, and a fight reads power, so Trail of
Mystery's +2/+2 comes before Temur War Shaman's fight (#6963). Neither
power rule moves a pair when the counter or pump lands only on its own
source and the other trigger reads only its own source's power, from a
different source (Valgavoth's counter and Gleeful Arsonist's damage,
Marauding Raptor's +2/+0 and Apex Altisaur's fight): either order does
the same there; "tokens equal to this creature's power" (Jacked Rabbit)
is such a read too (#7158). A counter on "it", the creature that entered, or a team
pump still goes first (#7045). A mill or a
sacrifice (an annihilator, an edict) resolves before what counts the
cards or card types in a graveyard (Annihilator before Altar of the
Goyf), and Mimic Vat's optional imprint before a dying card's own "put
it on the bottom of its owner's library" (Murderous Rider) (#6964). A
surveil goes before a self-mill's "twenty or more cards in your
graveyard" (Aminatou's surveil 2 before Cemetery Tampering) only when
the graveyard, after the mill, is short of the count by no more than
the surveil's N, which the pre-sort reads from the controller's
graveyard in the view; otherwise the mill goes first, as a surveil
before it only arranges the cards it takes, and after it picks the next
draw. A manifest, a manifest dread or a cloak resolves before an
untargeted "you may turn a face-down creature you control face up"
(Curator Beastie before Ugin's Mastery): the new face-down creature is
one more for the "may" to choose. A targeted one chose as it went on the
stack, and a manifest's reminder text is no turn face up (#7067). A
permanent card put onto the battlefield, or a token copy of one, resolves
before what counts its controller's devotion (Metamorphosis Fanatic's
return before Gray Merchant of Asphodel's drain): devotion counts the
mana symbols of the permanents there as the drain resolves, and a plain
token has no mana cost, so it is not moved (#7096). Mimic Vat's optional
imprint resolves before Patron of the Vein's exile of the same dying card,
whose counters do not depend on the exile (#7100). Nightmare Shepherd's
"you may exile it. If you do, create a token that's a copy" (Kinzu's
"pay 2 life and exile it", Timothar's "pay {1}") is the same kind of take,
so it resolves before Moldgraf Monstrosity's "exile it, then return two
creature cards", whose return happens whether or not its exile found the
card, and before Murderous Rider's move (#7390). Sage-Eye Avengers' "if
its power is less than this creature's power" and Carmen, Cruel
Skymarcher's "mana value less than or equal to Carmen's power" read their
source's power as they resolve, so the Avengers' own Melee, or Gleam of
Battle's counter on Carmen, goes first; another creature's Melee keeps its
place (#7393). Morbid's "if a creature died this turn" right after the
trigger condition is an intervening "if", already true when it triggered,
so it is no count of deaths: Mobilize's sacrifice of the Warriors no longer
goes before Muster the Departed's populate (#7402). A return of your exiled
cards to the battlefield (Ghostway's "return the exiled creatures", Gisa,
Glorious Resurrector's put) resolves before a sacrifice of your choice
(Birthing Ritual, Demonic Taskmaster), which can then choose among them; a
return to a hand or under an owner's control keeps its place (#7403). "The
number of tapped creatures you control" (Throne of the God-Pharaoh) is a
count of creatures that an untapped token does not raise, and a count of
its controller's creatures goes before a forced sacrifice of their own
(Stenchskipper's "sacrifice this creature", Mobilize's Warriors), unless
it reads deaths or the graveyard (#7404). A doubling of the +1/+1
counters on each creature you control (Kalonian Hydra) gains nothing
from a new token without counters, so Threefold Thunderhulk's Gnomes no
longer go first and the doubling goes before the Thunderhulk's read of
its power (#7414). "If you control a creature with power 4 or greater"
after the effect (Scalestorm Summoner's Dinosaur, Fight Rigging's free
cast) is checked as the trigger resolves, so a pump or a counter (Kolaghan,
the Storm's Fury's +1/+0) goes before it and its token no longer goes
first under "tokens before what counts them"; the same check right after
the trigger condition (Ferocious) is an intervening "if" and keeps its
place (#7415). An effect-side "if creatures you control have total power
N or greater" (Finneas, Ace Archer; Ultra Magnus, Armored Carrier) and
"then if Cloud has power 7 or greater" (Viv Vision's "if her power is 4
or greater") are read the same way, so a pump goes before them, though
not a spell's power on the stack (Eshki); Formidable's and Owlbear
Shepherd's, which open the effect, keep their place (#7428). An
effect-side "if you control N or more <kind>" of creatures, a creature
type or attacking creatures (Docent of Perfection's Wizards, Stormbeacon
Blade's attackers, Rabble Rousing's ten creatures) is a count of the
board as it resolves, so a token maker of that kind goes before it under
"tokens before what counts them"; an intervening one keeps its place.
"Then if it has three or more +1/+1 counters on it" (the Ordeals,
Hadana's Climb) reads the counters as it resolves, so another counter
maker goes before it; other kinds of counter keep their place, since
Cursed Recording's seventh time counter hurts its controller (#7429). A
maker of a creature token with at least such a floor's power goes before
it ("a token big enough for a power check before it"): Gut, True-Soul
Zealot's 4/1 Skeleton before the Summoner's power 4, and any creature token
before a total power. It is weighed above "tokens before a sacrifice of
your choice", since the wrong order there loses the whole token; a floor
on one creature ("if Cloud has power 7") keeps its place (#7433). A
discard of its controller's whole hand ("discard your hand": Manabond,
Smellerbee, Ox of Agonas; "each player discards their hand") goes
before that player's draws, a loot's included, since a card drawn first
is discarded with the rest ("your hand discarded before you draw"), and
after a discard of one chosen card that draws nothing (Wolf of Devil's
Breach), which takes a card that was going anyway. One that counts what
it discarded (Malfegor's "for each card discarded this way") or draws
"that many" back (Book Devourer) keeps "draws before discards", and a
refill of "that many" (Mindmoil) is no draw it can waste (#7453). A
team grant of an ability until end of turn ("creatures you control gain
trample", "attacking creatures you control gain flying", "Warrior
creatures you control gain menace") is given to the creatures there as
it resolves (CR 611.2c), so it is counted like a team pump: Rite of
Ascension's tapped and attacking Warriors go before Thunderhawk
Gunship's flying. A grant to targets (K't'inga-Class Battle Cruiser) or
to a narrower set ("legendary creatures", "attacking modified
creatures") keeps its place (#7454). A +1/+1 counter put on
the creature that entered (Llanowar Reborn's graft, The Great Henge)
resolves before what reads that creature's toughness or power (Pantlaza,
Sun-Favored's discover X, Trostani), #7101. "You draw a card and lose 1
life" (Phyrexian Arena) is read as a loss, so a life gain goes first
(#7102). A +1/+1 counter that lands on a creature the trigger's
controller controls (evolve, a counter on its source, "on each creature
you control") resolves before damage dealt to each creature (evolve
before Raging Swordtooth's "1 damage to each other creature"): the
counter raises the toughness the damage has to reach. A counter on
"target creature" may go on another player's creature, so it keeps its
place, as does a sweep of only the opponents' creatures (#7103, owner
decision). Evolve's counter is on its own source, the evolving creature,
so it misses another source's own fight (#7130). Evolve's own comparison
reads the creature that entered as it resolves, so a graft onto that
creature goes before it, and graft's reminder ("enters with a +1/+1
counter") is no read of the counters already there (#7157). Counters
on a token the trigger creates (Printlifter Ooze's "the token enters
with X +1/+1 counters") miss a fight or another read of creatures set
before it resolves, so they aren't put before Temur War Shaman's fight
(#7180); a read across the board (Goreclaw) still comes after them. A
count of attacking creatures (Drana's "each attacking creature you
control") misses a Treasure or a manifest, which doesn't enter attacking
(CR 508.4), so only a maker of tapped and attacking tokens goes before
it (#7181). A loss of a share of a life total that includes the
controller (Dire Fleet Ravager's "each player loses a third of their
life, rounded up") resolves before that player's life gain, which would
only make the share larger, unless the share would take them to 0; then
the gain goes first (#7197). Decayed's reminder text ("sacrifice it at
end of combat") is no sacrifice, and a sacrifice or mill that fills only
another player's graveyard (annihilator, an opponent's edict) isn't put
before a count of the controller's own graveyard (Demolisher Spawn's
delirium); a count of all graveyards (Altar of the Goyf) still comes
after it (#7198). A manifest, a manifest dread or a cloak is a creature
maker, so it resolves before a team pump (Curator Beastie before
Salvation Colossus) or a count of creatures (#7199). A loss of half an
opponent's life (Shredder, Shadow Master's "that player loses half their
life" after combat damage) resolves before a fixed loss that may reach
that opponent (Yuriko's "each opponent loses life equal to …", Massacre
Wurm's "that player loses 2 life"), which would only shrink the half; a
halving that can reach its controller (Havoc Festival) keeps its place
(#7232). A sacrifice of tokens only (Satya's "sacrifice the token")
puts no card in a graveyard, so it isn't put before a count of one
(#7233). A creature card returned to the battlefield (Valkyrie's Call's
"return that card to the battlefield", a reanimation of "target creature
card") is a creature maker too, so it resolves before Sally Pride's
"+1/+1 counter on each creature you control" or a team pump, and its
"with a +1/+1 counter on it" no longer reads as a counter reader (#7250).
A pump that raises the toughness of its controller's own creatures
(Steel-Plume Marshal's "other attacking creatures you control with flying
get +2/+2") resolves before damage to each creature, as a +1/+1 counter
on them does, and damage to "each attacking creature" (Lightmine Field)
is read as such damage (#7267). A count of the controller's own
graveyard (Graveblade Marauder's "creature cards in your graveyard")
resolves before a trigger that takes a card out of it (Archpriest of
Shadows' "return target creature card from your graveyard"), unless that
trigger mills first (#7268). An upkeep "sacrifice this creature unless
you exile the top creature card of your graveyard" (Barrow Ghoul, Anurid
Scavenger) is such a take, not a feeder, and a count that is a condition
checked as it resolves (Oversold Cemetery's "four or more creature cards
in your graveyard") goes before it even though it takes a card itself
(#7288). "Draw a card for each graveyard with seven or more cards in it"
counts graveyards, so a mill goes first (#7289), and a discard of the
controller's own card (a loot) feeds their graveyard (#7290).
Damage dealt to each creature (Kozilek's
Return's "5 damage to each creature") resolves before a trigger that
puts its controller's creature onto the battlefield (Artisan of
Kozilek's reanimation, a creature token, a manifest), so the new
creature is not dealt it: the counterpart of a counter on your creature
going first (#7159, owner decision). A maker of another player's
creature ("target opponent creates"), a return from any graveyard under
its owner's control, and a token copy (Benthic Anomaly's copy of the
creatures the sweep may kill) keep their places, as does damage whose
amount counts the board. Prowess, Exalted and Melee carry only their
label ("Prowess — +1/+1 until end of turn"), which is read as a +1/+1
on its controller's creature, so Monastery Swiftspear's Prowess goes
before Tibor and Lumia's "1 damage to each creature without flying"
(#7298). "+1/+1 counters on each other creature you control" (Canopy
Gargantuan's upkeep) counts the board as the singular "+1/+1 counter on
each creature you control" does, so Wolfcaller's Howl's Wolves come
first and get their counters (#7307); "on each of up to two target
creatures" does not. "Target creature you control with power 2 or less
gets +1/+0" (Slimy Dualleech) is a ceiling, not Goreclaw's "power 4 or
greater", so it goes before Training Regimen's counter on that creature
(#7335). Pathbreaker Ibex's "+X/+X, where X is the greatest power among
creatures you control" reads power, and a label that is only a pump of
its source ("Slimy Piper — +1/+1 until end of turn") is a pump, so the
pump goes first (#7336). A token maker goes before its controller's
sacrifice of a permanent of their choice (Mycoloth's Saprolings before
Chitterspitter's "you may sacrifice a token"), unless the maker counts
deaths or its controller's graveyard, which the sacrifice can raise
(#7337). "Each player sacrifices a creature of their choice" (Fleshbag
Marauder, Plaguecrafter) is such a sacrifice too, since its controller
chooses their own; "each player sacrifices a nontoken creature" is not
(#7580). Exploit is such a sacrifice, read from its label since its only
text is reminder text, and Genesis Chamber's "that creature's controller
creates a Myr" is its controller's own token when the batch holds an
enter trigger of a nontoken creature they control (Silumgar Scavenger's
exploit), so the Myr goes first and the exploit can take it (#7394). A token named by its creature type alone ("create a Citizen",
"create an Eldrazi Spawn") is a creature, so it comes before a count of
creatures; Sanctuary Warden's "remove a counter from a creature" needs a
counter there, so it keeps its place against a counter maker (#7338).
A count of creatures "with power 2 or less" (Arabella, Abandoned Doll)
resolves before a +1/+1 counter, a pump of +1 or more power or a
doubling of power, which can only take a creature out of it; Haazda
Vigilante's target with that ceiling goes first the same way (#7291).
Kinscaer Sentry's "X is the number of attacking creatures you control"
and Rampaging Classmate's "for each other attacking creature" count
attackers, so Adeline's tapped and attacking Humans go first; Lightmine
Field's damage "equal to the number of attacking creatures" keeps its
place, since more attackers is more damage to them (#7363). Evolve goes
before the creature that entered's own boost of the others (End-Raze
Forerunners' "other creatures you control get +2/+2", Ridgescale Tusker's
counters): evolve compares the two creatures as it resolves, and the boost
raises only the evolving one. A boost from another source reaches both and
keeps its place (#7376).
An "if" that compares an opponent's count with its controller's is
checked again as it resolves (CR 603.4), so it goes before its
controller's own trigger that raises that count: Keeper of the Accord's
"if that player controls more creatures than you" before Thalisse's
Spirits or a return of exiled creatures, Knight of the White Orchid's
"more lands than you" before Solemn Simulacrum's land, Joined
Researchers' "more cards in hand than you" before a draw. A life
comparison is read with the life checks (#7707).

keeps its place (#7376). A check that its controller has N or less life
(Second Chance, Convalescent Care) and a life total set to a new number
(Form of the Dragon, Elderscale Wurm, Soulgorger Orgg's "lose all but 1
life") go before that player's life gain, which would fail the check or be
wasted; "N or more life" still gets the gain first (#7658). Rakdos, the
Showstopper's "flip a coin for each creature" is no count: he destroys the
ones that come up tails (#7659). With no cards in hand, "draw a card if
you have no cards in hand, otherwise discard a card" (Flubs, the Fool)
goes before the controller's other draws; with a card in hand the draw
goes first, as before any discard. The hand size is read from the view,
as the graveyard's is (#7661). Whose tokens a maker makes is read from
the subject of its "create": Wolfcaller's Howl's Wolves "for each
opponent" are its controller's own and go before Demonic Taskmaster's
sacrifice, while "its controller creates" and "each opponent creates" are
another player's (#7662). #7159's order also covers its controller's own
"destroy all" and "destroy each" (#7674, owner decision, 2026-12-23):
Novablast Wurm goes before Razorkin Hordecaller's Gremlin and Rakdos, the
Showstopper before Blessed Sanctuary's Unicorn. A destroy that can't hit
the new creature (the opponents' creatures only, a type or colour it
isn't, an indestructible token), one that counts or replaces what it
destroys, and a sweep that exiles, returns, shrinks or makes players
sacrifice keep their places. So does a maker whose condition or count
needs creatures where its own might outlive the destroy (Endless Ranks
of the Dead and Rakdos, but not Novablast Wurm, which would kill the new
Zombies too). A maker whose condition or count needs lands, artifacts or
enchantments its controller's destroy takes goes before the destroy when
the destroy can't hit its new creature (#7876): Dragonmaster Outcast's
"six or more lands" before Impending Disaster, Honden of Life's Web's
Shrines before Serenity. A need of another player's permanents (Priest of
the Blessed Graf) and a maker whose creature the destroy would also hit
(Thopter Spy Network's Thopter and Hulk) keep their places. A maker that
exiles or returns its controller's own permanents is not put behind
their destroy (#7875, decided 2026-12-24): Abdel Adrian, Gorion's Ward's
"exile any number of … until Abdel Adrian leaves the battlefield" goes
before a destroy that may hit creatures (so do Glorious Protector and
Lumbering Battlement), since what he exiles comes back when the destroy
takes him; Day of the Dragons and Indoctrination Attendant keep their
places. The same holds for #7159's damage dealt to each creature
(Kozilek's Return beside Abdel Adrian).
The
expert check behind these is
in [Trigger prompts a player
sees](bot-measurements/6720-trigger-prompts-a-player-sees.md).

### The order of replacements on damage to it (#7460, S75)

When two or more replacement or prevention effects would modify one
event, the affected player, or the controller of the affected
permanent, picks the order (CR 616.1). For damage that is the player
or permanent dealt it, so a damage prompt reaches the bot only for
damage to itself or its own permanents. Until #7460 the bot took the
listed order. Two Gisela, Blade of Goldnight, an opponent's doubling the
damage to the bot and the bot's own preventing half of it, doubled 5 to
10 and then prevented 5: it took 5. Halving first prevents 3 and then
doubles 2, so it would have taken 4.

With `Config.OrderDamageReplacements` (`replacement_order.go`), when
every option's label reads as a damage modifier, the bot takes the order
that leaves the least damage. The modifiers it reads are double or triple
that damage, prevent half (rounded up or down), deal half, prevent N and
prevent all. The prompt does not say how much damage it is, so each
order is summed over the amounts 1 to 10. A tie keeps the listed order. A
prompt with any other option (an exile instead, a counter moved) keeps
the listed order, as before. `heuristic-replacementlisted` seats the
switch off.

### Its own trigger's target (#6679, S75)

A target the bot picks for one of its own triggers used to fall through
to `targetsValue`, which prices every opposing permanent as removed, so
Niv-Mizzet, Parun's 1 damage went at a 6/6 Sun Titan with a 1/1
deathtouch Snake on offer, and Sword of Fire and Ice's 2 damage at a
12/12 Ghalta over Soul Warden. `Config.PriceTriggerTargets`
(`trigger_targets.go`) finds the source's triggered row that declares
target entries (the only one, or the one the prompt's `shared_target_key`
names) and prices the pick through `pricedTargetsValue`, as a cast's or
an activation's pick is: damage at a creature is removal only if it
kills, damage at a player is that seat's strength change. A row that
declares no entries keeps the old price. `heuristic-notriggertargets`
turns it off in the arena; `BaselineConfig` leaves it off.

### A sweep whose X is paid in life (#6711, S75)

Toxic Deluge ("as an additional cost to cast this spell, pay X life")
declares a sweep of X, and the move is priced by what −X/−X removes at
the move's X. The life is not in the move's declared cost
(`legal.MoveCost.Life` counts only fixed and Phyrexian life), and the
enumerator offers only the largest X the life allows, life − 1. Before
this the X was free: the bot paid 20 of 34 life for a Deluge whose
largest toughness on the board was 5, and 7 of 8 life into an opponent's
Cauldron of Essence, which then drained it out (#3615 round 9, five lost
games). With `Config.PriceXLifeSweeps` (on, `xlife_sweep.go`) such a cast
pays `LifeCostValue` for its X, as `pumpXLifeCost` charges a pump of X,
without the `LifePayoff` proxy, and a cast that would leave the bot below
`LifeFloor` is refused. `BaselineConfig()` turns it off.
`heuristic-freexlife` seats today's heuristic without it.

The enumerator announced such a cast once, at the largest X the life
allows (capped by `Options.MaxX`, 20), and the bot chooses among moves,
so a priced Deluge was still X=20 or nothing. A sixth enumeration hook
fills the gap (#6711): `aiseat.XOfferer`, threaded in as
`legal.Options.OfferX`, names more X values for a cast whose X is paid in
life and whose mana cost has no {X}. The enumerator offers each one
inside the move's open X range as the same cast at the same price with
another `x_value`, out of the budget the target walk left, as the
all-life and full delve payments are. With `Config.OfferXLifeSteps` (on,
`xlife_offer.go`) the heuristic names each distinct toughness of a
creature on the battlefield, the X that removes every creature that
tough or less, and the move price (the sweep less the life) picks the
smallest X that removes what the sweep is worth casting for. The card is
looked up wherever a cast can come from (#7548): the hook read only the
bot's hand and command zone, so a free cast out of exile (cascade,
discover), a graveyard (Diluvian Primordial) or an opponent's hand
(Extract Brain) still had only the largest X, and the bot paid 20 of 36
life against a largest toughness of 6. On the judged window `judged-cb617918-1012-s2` (34 life, toughnesses 3, 4 and
6) a live enumeration would offer X=3, 4 and 6 beside 20, and the bot
casts X=6; the judge preferred Austere Command for mana alone, so the
position stays a known miss (its frozen move list has only X=20).
`heuristic-maxxlife` seats today's heuristic without the hook;
`BaselineConfig()` turns it off.

### A draw each player gets (#6714, S75)

Folio of Fancies' "{X}{X}, {T}: Each player draws X cards" declared only
`value`, so it took the flat activation price whatever its X and whoever
drew. In #3615's round 9 the group-hug seat activated it in its own
upkeep at 6 and 7 life (X=5, X=8), holding Supreme Verdict, Propaganda
and Ghostly Prison and a hand of 11 to 35 cards: each opponent drew as
many as it did, and the main phase's mana was gone (five windows, judged
wrong blind). The row now declares `each_player_draws_x`, and with
`Config.PriceSymmetricDraws` (on, `symmetric_draw.go`) the bot's own X
is priced as `draw_value.go` prices a draw, by the room in its hand (with
no maximum hand size, Folio's own static, the room of a seven-card
hand), and each live opponent's X is a gift priced by `giftsValue` at
the opposition weights, as a draw given to a targeted opponent is. At a
four-seat table that is never worth it, and the bot holds its mana for
the main phase. `BaselineConfig()` turns it off; `heuristic-freedraws`
seats today's heuristic without it.

Folio's other row mills each opponent for the cards in their hand. A card or
an activated row declares that as `each_opponent_mills` (Fractured Sanity 14)
or `each_opponent_mills_counted` (#7655). With `Config.PriceDeckingMills`
(on, `decking_mill.go`) each live opponent whose whole library it takes adds
`LethalBonus`, since they lose at their next draw (CR 704.5b). Any other
mill adds nothing and the move keeps its flat price. With
`Config.DeckingMillBeforeMain` (on) an activation that decks an opponent
also goes in the bot's own upkeep or draw step, past
`ActivationsWaitForMain`: only another kill is a better use of the mana, and
waiting lets the opponents spend the hand it counts or remove its source.
A replacement of the mill and a graveyard that shuffles back are not read.
Both are off in `BaselineConfig()`, and `heuristic-without:<switch>` seats
today's heuristic without one.
[Measurement](bot-measurements/7655-a-decking-mill-and-a-sweeps-damage.md).

A printed number each player draws is priced the same way with
`Config.PriceFixedSymmetricDraws` (on, #7764, #3615 data62). The purpose
declares it as `each_player_draws`: Temple Bell's "{T}: Each player draws a
card" 1, Vision Skeins 2. Before, the Bell got the flat activation price
and was tapped at 7 and 3 life with three opponents (seed 7930800), and in
a duel on five turns running (seed 7930705). It now prices below passing in
both. With the bot's own draw punisher out (`ownPunisherDrain`), it is
tapped when the drain pays. Faerie Mastermind's `{3}{U}` row declares
nothing: its own trigger pays the bot for the opponent's second card, which
this price can't see. `heuristic-without:PriceFixedSymmetricDraws` turns it
off; `BaselineConfig` leaves it off.

**The bot's own triggers on a card it hands an opponent** (#7681,
`Config.CreditOwnDrawTriggers`, on, `own_draw_triggers.go`). Loran of the
Third Path's "You and target opponent each draw a card" was the bot's card
less the opponent's, even with Consecrated Sphinx and Smothering Tithe on
the bot's side. Wherever `giftsValue` prices cards an opponent draws, each
of the bot's triggered rows that declares `fires: opponent_draw` now adds
its `draws` for each of those cards, in the hand room left after the cards
the same move draws the bot, and its `tokens` at `TokenWeight`. A token
counts half while that opponent has open mana, since the only such row, the
Tithe's, lets them pay {2} instead. With the Sphinx out and four cards in
hand the bot draws with Loran; with nine in hand it still passes, because
most of the cards would be discarded (`judged-ef3707ec-1685-s2`, a known
miss). `BaselineConfig()` turns it off;
`heuristic-without:CreditOwnDrawTriggers` seats today's heuristic without
it. [Measurement](bot-measurements/7681-own-triggers-on-a-given-draw.md).

**An each-player draw under the bot's own draw punisher** (#6724,
`Config.PriceOwnDrawPunishers`, on, `symmetric_draw.go`). Scrawling
Crawler's "Whenever an opponent draws a card, that player loses 1 life"
now declares `fires: opponent_draw` with `drawer_loses_life: 1`, as
Sheoldred's and Nekusar's rows do, so an opponent's heuristic charges its
own draws under the bot's Crawler (#6920). From the bot's side, an
each-player draw of X now also adds what its own punishers take: X times
their life at each live opponent, at `DamageToOpponent` a point, and
`LethalBonus` for each seat it kills, as `xDrainCastValue` prices
Exsanguinate. Folio of Fancies for X=1 with the Crawler out kills a seat
on 1; priced as a gift of a card to each opponent it was −0.60, and the
bot passed (`judged-ca6e3e44-1248-s0`, whose frozen view now carries the
Crawler's declaration, as #6655's and #6696's refreshes did; it leaves
`known-misses/`).
`BaselineConfig()` turns it off; `heuristic-blindpunishers` seats today's
heuristic without it.

### Hydroid Krasis's half-X draw (#7138, S75)

Hydroid Krasis's cast trigger ("you gain half X life and draw half X
cards, round down each time") declared nothing, so the cast was priced by
its X/X body alone and the bigger X always looked better. In seed 124803
(#7124's closeout1 audit) simic-ramp cast it for X=20 at a 22-card
library with a full hand, discarded twelve at cleanup and decked two
rounds later at 73 life. The card now declares `draws_is_x` and
`gain_life_x` with `halves_x`, and with `Config.PriceHalfXDraws` (on)
`draw_value.go` counts half the announced X, rounded down, as cards, so
the hand room (`PriceDrawRoom`) and the library horizon
(`DrawsKeepHorizon`, `library_horizon.go`) see them. `BaselineConfig()`
turns it off; `heuristic-krasisbody` seats today's heuristic without it.

### Valakut Exploration's exile is a card kept (#7367, S75)

Valakut Exploration's landfall row declares its exile as `mills: 1`
(#6790), a card the library loses, so under the library horizon
(`DrawsKeepHorizon`) every land drop was charged a lost card for it.
judged35's jund-landfall (seed 921507, rounds 14 and 16) then passed its
main phase with three and later seven lands in hand on 18 and 9 cards,
every land priced below nothing for that exile alone. The card may be
played, and one not played is damage to each opponent at the end step, so
the row now also declares `mills_playable`, and with
`Config.HorizonKeepsPlayableExile` (on, `library_horizon.go`) the horizon
counts it as a card kept, as it counts a card drawn into room in hand.
The deck-out guard (`LandfallKeepsLibrary`) still reads the `mills`, so
the land whose exile takes the last card is still held. `BaselineConfig()`
turns it off; `heuristic-exileplaysflat` seats today's heuristic without
it.

### An untap of target lands nets what it nets (#7134, S75)

Magus of the Candelabra's "{X}, {T}: Untap X target lands" declares no
purpose, so its opposing land picks were priced as removal: lands7's
audit (seed 143003, m3c precon table, round 7) had it pay six to untap
six lands that were already untapped, five of them the opponents', at
+8.24 over a castable Mana Reflection. With `Config.PriceLandUntaps` (on,
`untap_lands.go`) a row whose whole text untaps target lands is priced
like #2500's self-untap: the bot's tapped lands come back as their mana,
its untapped ones give back at most the row's own cost (they are chosen
before it is paid), and an opponent's tapped land is mana for that
opponent. A row that nets no mana scores below passing; one that nets
mana keeps the flat `ActivateBase`. `BaselineConfig()` turns it off;
`heuristic-landuntapsasremoval` seats today's heuristic without it.

### An untap of a permanent already untapped is idle (#7419, S75)

`Config.IdleUntapPicks` (on, `untap_permanents.go`) is the same rule for
any permanent. An own row whose whole text untaps one target permanent
("{T}: Untap another target permanent.", Kiora's Follower; "{3}, {T}:
Untap target creature.") is priced below passing when every pick is
already untapped. Such a pick gains only if it is tapped for the row's own
cost, and then it gives back at most that cost. A tapped pick keeps its
price. Rows that also do something else ("and remove it from combat", a
pump) are left alone, and `untap_lands.go` runs first for land-only
rows. judged39 saw Kiora's Follower untap an untapped Chasm Skulker over
cracking a Clue (`judged-fb7e8856-1889-s2`). `heuristic-untapuntapped`
seats today's heuristic without the rule.

### An undeclared bullet's player pick on a value row (#7421, S75)

`Config.UndeclaredModePicks` (on, `mode_player_pick.go`). Survivor's Med
Kit's row is declared `value`, and none of its three bullets declares
what it does. RadAway ("Target player loses all rad counters. Sacrifice
this artifact.") picks a player, and `targetsValue` prices any player pick
as damage at that player, so with no rad counter anywhere the bot
sacrificed the Med Kit at the leader (+2.30) over Stimpak's draw (+0.50)
(`judged-58d72452-925-s2`). On a modal row declared `value`, a pick of
another player by a bullet that declares nothing is now priced at
nothing, and such a bullet whose words sacrifice its own source
("Sacrifice this artifact.") pays for the source as a row with that cost
does. A pick of the bot itself keeps its penalty, a declared bullet or a
row entry keeps its own price, and a row with no purpose is not read.
`heuristic-modepickdamage` seats today's heuristic without the rule.

### Life priced by what it buys (#6713, S75)

Three ways the bot paid life for little in #3615's round 9 lost games,
all judged wrong blind. `Config.PriceLifeBuys` (on, `life_buys.go`)
prices each by what the life buys on this board:

- **An untap of its lands.** Beledros Witherbloom's "Pay 10 life: Untap
  all lands you control" declared only `value`, so it took the flat
  `LifePayoff` proxy (0.35 a point): ten life "bought" 3.5 whatever the
  mana then cast (Swiftfoot Boots at 27, Arcane Signet at 17). The row
  now declares `untaps_lands`, and the untap is worth the extra mana its
  hand spends this turn (`untapExtraSpend`: on its own turn, spells cast
  at sorcery speed, since a held instant has its mana once the lands
  untap anyway; on another's, instants and flash) at half of
  `SpellPerMana` a mana (the cards would be cast next turn, so it buys
  tempo), less the life at `LifeCostValue`.
- **A card kept for life.** Sylvan Library's "pay 4 life to keep it" was
  paid holding 8 and 10 cards, and cleanup discarded them. The confirm
  now says its yes keeps a card (`accept_keeps_card`), and with no room
  left in the hand through the next cleanup (`drawRoom` at 0 or less)
  the card is worth `drawOverflowShare` of the proxy, so the bot puts it
  back.
- **A spell's own life loss.** Feed the Swarm's "you lose life equal to
  that permanent's mana value" is in its resolution, not its cost, so it
  was free: cast at 6 life on a Sun Titan, it killed its caster. The card
  now declares `loses_life_target_mana_value`, and the cast pays
  `LifeCostValue` for its target's mana value and is refused below
  `LifeFloor`.

Descent into Avernus's upkeep damage is priced by its own switch, below.
`BaselineConfig()` turns the switch off; `heuristic-freelife` seats
today's heuristic without it.

### Life a spell's resolution takes (#7056, #7057, S75)

`Config.PriceResolutionLife` (`resolution_life.go`) widens the last item
above to two more shapes that lost games in #3615's data19, each charged
at `LifeCostValue` and refused below `LifeFloor`:

- **A reanimated card's mana value.** Reanimate, Grave Researcher's
  Reanimate and Command the Dreadhorde now declare
  `loses_life_target_mana_value`, and the target's mana value is read
  from the graveyard card the move names (it was read from the
  battlefield only). Reanimate on Goldspan Dragon at 9 left the bot on 4
  (56002 B, turn 16).
- **Fixed damage to the caster.** `damages_controller` on Ashes to Ashes
  (5), Notion Rain (2) and Sarkhan's Rage (2, charged even with a
  Dragon). Ashes to Ashes at 11 left the bot on 6 (55505 A, turn 40).
- **A gifted token's entering.** A removal pick whose declared `returns`
  hands an opponent creature tokens is charged, once per token, the
  damage that seat's creature-enters payoffs deal each opponent
  (`enterDamage`, #6923), the removed permanent's own aside. Rapid
  Hybridization under Purphoros at 4 (56709 A, turn 20).

`BaselineConfig()` turns it off; `heuristic-freeresolutionlife` seats
today's heuristic without it.

### A loyalty ability before a hold (#7060, S75)

`Config.FreeBeforeHold` (`free_before_hold.go`). Four rewrites keep mana
up in the bot's own main phase by passing: `holdUp`, the plan's held
remainder, the held flash creature or removal, and the held end-step
draw. None asked whether another move spends none of the held mana, so a
planeswalker's loyalty ability, which charges no mana and is sorcery
speed (CR 606.3), was thrown away for the turn: in #3615's judged16 round
Elspeth, Sun's Champion's +1 went unused on ten turns beside a held
Archivist of Oghma or Sphinx's Revelation, 23 abilities in 21 windows in
all. When the decision is one of those passes, the best loyalty ability
that charges no mana and is priced above `PassThreshold` is activated
first, and the next window decides the hold again. An activation with no
mana cost that sacrifices or taps a permanent (Commander's Sphere, a
Treasure) is left out, since what it spends may be the held mana.
`BaselineConfig()` turns it off; `heuristic-nofreebeforehold` seats
today's heuristic without it.

`Config.LoyaltyBeforeCast` (`loyalty_before_cast.go`, #7088) does the same
before a cast. Once #7088 priced Despark's exile at an indestructible
Purphoros as removal, the cast outranked Elspeth's +1 in
`free-before-hold-09be7838-1024-s1`. When the decision is an instant or
a sorcery that declares no sweep, the best plus loyalty ability with no mana cost above
`PassThreshold` goes first, and the next window offers the cast again. A
minus ability is left to the ranking, and so are a sweep, which would kill
a +1's tokens, and a permanent spell, which a +1 may want out first. `heuristic-loyaltyaftercast` turns it off.

### Which loyalty ability, and when (#7620, S75)

`Config.SpendDoomedLoyalty` (`doomed_loyalty.go`) gives a minus ability
whose effect the bot can read its loyalty cost back, by the share of the
opponents whose next swing alone kills the bot through its blockers and one
more. `Config.LifeLossDrawsAfterCombat` (`after_combat_rows.go`) prices a
row declared `draws_counted: opponents_lost_life` by the opponents the log
shows losing life this turn, and holds that planeswalker's activation for
the second main phase when an attacker nobody can block will add to them.
`Config.PriceStunRows` (`stun_rows.go`) prices a row declared
`stuns_target` at `tapAttackShare` of its removal price for each counter,
plus the blocker it takes away before blocks. Only Kaito, Bane of
Nightmares declares the last two so far. All three are off in
`BaselineConfig()`. Measured in
[7620-which-loyalty-ability.md](bot-measurements/7620-which-loyalty-ability.md).

### A graveyard card by what it does when it comes back (#6699, S75)

`Config.PriceReturnedCards` (`returned_card.go`). A graveyard card carried
no `purpose` and no `ability_rows`, so a pick of one was priced by its body
or its mana value: Metamorphosis Fanatic returned Massacre Wurm over the
Gray Merchant whose drain won the game, and Diluvian Primordial cast
Preordain over Fact or Fiction. Every face-up graveyard card now carries
both, for every seat, and the clause's target entry says where the pick
goes:

- `reanimates` (Sun Titan, Metamorphosis Fanatic, Bloodline Necromancer):
  the permanent it becomes, undiscounted, with its declared enters effect,
  its devotion drain and its engine's yield. A creature that enters as a
  0/0 (Mikaeus at X = 0) has no body.
- `to_hand` (Myr Retriever): a cast of it, times 0.6 for each turn the
  bot's mana is short of it after one more land.
- `returns_within_experience` (Meren): the first while its mana value is
  within the bot's experience counters, else the second.
- `casts_free` (Diluvian Primordial): what the spell does. A spell that
  targets only spells (`targets_spell`) is worth nothing, a removal the
  opponents' best creature (a damage spell the best its damage kills),
  and a wipe never less than nothing.
- `casts_this_turn` (Dire Fleet Daredevil): the same, when the bot's open
  mana pays for it.

A creature whose size is a count (`size_counts`: Lumra's lands, Master of
Etherium's artifacts, Old Stickfingers' creature cards in the graveyard,
Maro's hand) shows no power or toughness off the battlefield, so the bot counts
its own permanents, the creature cards left in its graveyard, or the other cards
in its hand. A row that declares no destination
keeps the old price. `BaselineConfig()` turns it off;
`heuristic-noreturnedcards` seats today's heuristic without it.

What the return does besides the card is priced too
(`return_aftermath.go`):

- `Config.DrainGainsLife`: a devotion drain (`devotion_drain`, Gray
  Merchant) gives the bot the life its opponents lose, priced over the
  bot's own life, on a cast and on a return. At 3 life that is worth more
  than a 5/3. `heuristic-nodraingain` counts only the opponents' loss.
- `Config.PriceReturnLifeLoss`: a trigger that declares
  `loses_life_target_mana_value` (Phyrexian Delver, Queen's Bay Paladin)
  is charged the pick's mana value in life, and a pick that would take the
  bot below `LifeFloor` is refused. `heuristic-freereturnlife` leaves the
  life free.
- `Config.KeepReanimationTarget`: a creature card returned to hand is
  charged what it was worth to a reanimation spell the bot already holds,
  if that spell can target it and the bot can pay for it after one more
  land. With Zombify in hand the bot takes Titania and leaves Sheoldred.
  `heuristic-takesreanimationtarget` ignores the spell.

`BaselineConfig()` turns all three off, and `heuristic-noreturnaftermath`
seats today's heuristic without any of them.

More switches read what is around the card. Each is off in `BaselineConfig()`,
and `heuristic-without:<Switch>` seats today's heuristic without it:

- `Config.LeaveForRecursion`: a creature card picked from the graveyard to
  hand is charged what leaving it is worth when a permanent of the bot's
  can return it within its experience (Meren). She takes one a turn, so it
  costs little beside a better creature. Deadly Dispute goes to hand and
  Carrion Feeder stays for her.
- `Config.ReturnBounceLand`: a bounce land put back beside a tapped land is
  worth the land it returns to hand too, unless one more untapped land
  would pay for a card in hand now.
- `Config.OutletFeedsPayoffs` (`outlet_payoffs.go`): the bot's first free
  sacrifice outlet (`sacrifice_outlet`) is worth the death payoffs it
  feeds: for each of its three cheapest creatures, the drains and edicts
  its death makes, less the creature. Carrion Feeder beside Dictate of
  Erebos and Syr Konrad. An outlet that makes mana (Ashnod's Altar) adds
  only what `PriceSacOutlets` has not paid it already.
- `Config.ReturnRemovalToHand`: a removal spell returned to hand is worth
  the best opposing creature it can target and kill, less what it gives
  back (Pongify's 3/3), instead of a flat price.
- `Config.PriceCastTriggerPicks`: a cast trigger's source is still on the
  stack (Artisan of Kozilek), so its declared row is read there.
- `size_counts: "all_graveyards_creature"` (Lhurgoyf, Mortivore) needs no
  switch: the body is the creature cards in all graveyards, where
  `"graveyard_creature"` (Old Stickfingers) reads its controller's alone.

### The bot's own death drains (#6699, S75)

- `Config.OwnSweepDrains` (`own_sweep_drains.go`): a sweep is also worth
  what the bot's own death drains make of the creatures it kills:
  `DamageToOpponent` a point, `LethalBonus` for a kill, and the life gained.
  Creatures an opponent saves for free do not count, and an opponent whose
  own drains gain it life is not called dead.
  With Syr Konrad out the bot casts Damnation before Gray Merchant, whose
  body the Damnation would kill next turn. When the mana pays for both,
  `PlanKeepsSweeps` already casts the sweep first.
- `Config.HeldSweepFeedsDrains` (same file): a death drain put down while
  the bot holds a sweep it wants and can pay for next turn is priced on
  that sweep's deaths, a saga's first chapter included (The Night of the
  Doctor).
- `Config.ShrinkTheFodder` (`shrink_picks.go`): with a sacrifice in reach,
  -1/-1 counters go on the creature the bot is about to sacrifice.

### Whose permanent to remove (#6699, S75)

- `Config.OpposingEntryCounters` (`opposing_yield.go`): an opposing
  permanent that puts a +1/+1 counter on each creature its controller
  casts (`creature_entry_counters`, Grumgully) is priced with those
  counters.
- `Config.ManaDenialByHand` (`mana_denial.go`): an opposing land or mana
  rock with no other ability counts half when its controller has more than
  `LandsWanted` mana sources and at most one card in hand. The leader's
  ninth land is worth less than a rock of a seat with cards to cast.

### A blocker that grows, and a blocker that keeps its counters (#7730, #7726, S75)

`Config.BlockPricesSizeGrowth` (`size_growth.go`, #7730). `blockerLoss`
priced Old Stickfingers at today's 1/1, so a double block on Satya
(3/5) spent it before a face-down Phyrexian Arena, a vanilla 2/2 for
good (`judged-7f2eb85e-772-s3`). A blocker whose size is a count
(`size_counts`) is now charged as the body it grows to over two turns,
one more of what it counts each turn. Old Stickfingers declares
`"graveyard_creature"`. A size that counts a hand is left as it is. `heuristic-without:BlockPricesSizeGrowth` seats
today's heuristic without it.

`Config.BlockChargesWither` (`size_growth.go`, #7726). A blocker that
survives cost nothing in `blockLossValue`, though a wither or infect
attacker's damage stays on it as -1/-1 counters (CR 702.80a, 702.90b),
so the bot blocked Village Pillagers (5/5 wither) with Valgavoth (8/6)
at 12 life when Harsh Mentor could chump it and Valgavoth block Kellogg
(`judged-6d3a0a0e-2449-s3`). The damage the attacker has left after the
kills goes on the survivor it costs most, short of lethal, and that
survivor is charged the share of its `blockerLoss` the counters take of
its toughness. A block needed to survive is still made.
`heuristic-without:BlockChargesWither` seats today's heuristic without
it.

### A trigger that exiles its own source is not aimed at it (#7577, S75)

`Config.SelfExilePickSkipsSource` (`self_exile_pick.go`). Greenwarden of
Murasa's dies trigger reads "you may exile it. If you do, return target
card from your graveyard to your hand". The Greenwarden is in the graveyard
when the trigger goes on the stack, so it is a legal pick, and as the
dearest card there it was the one the bot took. The exile then moves the
target out of the graveyard, so nothing came back (bot40: 4 of 11 dies
triggers, seed 7750011 turn 10 over Mulldrifter and Necrotic Ooze). The
row declares no purpose, so the shape is read from the trigger's label in
its shared target key: an "exile it" or "exile this" followed by a return.
For such a trigger of the bot's own, with its source in the bot's
graveyard, the source as a pick is worth nothing and the rest of the pick
keeps its price. `BaselineConfig()` turns it off;
`heuristic-without:SelfExilePickSkipsSource` seats today's heuristic
without it.

### A creature's enters removal (#7040, S75)

`Config.PriceEnterRemoval` (`enter_removal.go`). Ravenous Chupacabra's and
Lamentation's "When this creature enters, destroy target creature an
opponent controls" is a triggered row, so a cast, and since #7009 an
encore or unearth, was priced without the removal. The card declares
`enters_removes_creature` (1), and so does Lamentation's encore row,
since a graveyard card carried no purpose of its own then. Each
removal is priced as a removal spell's pick on that creature
(`targetsValue`), the best opposing creatures first, one each: a cast or
an unearth removes one, an encore one per opponent (one per token copy).
`BaselineConfig()` turns it off; `heuristic-noenterremoval` seats
today's heuristic without it.

`Config.PriceEnterDestroys` (`enter_destroy.go`, #7716) does the same for
an enters trigger that destroys one target artifact or enchantment
(Loran of the Third Path, Reclamation Sage, Manic Vandal). The card
declares `enters_destroys` with the types its target may be, and the
trigger is priced as a removal spell's pick on the best opposing
permanent of those types. A trigger with a condition (kicked, tribute)
or another effect declares nothing;
`TestEntersDestroysMatchesThePrintedCard` holds every declaration to the
printed text both ways. `BaselineConfig()` turns it off. Measured in
[7716-7718-enters-destroy-and-modal-holds.md](bot-measurements/7716-7718-enters-destroy-and-modal-holds.md).

`Config.PriceEnterReanimation` (`enter_reanimate.go`, #7900) prices an
enters trigger that returns a creature card from the bot's own graveyard
to the battlefield (Phyrexian Delver, Metamorphosis Fanatic, Karmic Guide,
Sister Hospitaller). The card declares `enters_reanimates` with the types
it returns, and the trigger is priced as a declared reanimation prices its
pick (`reanimationValue`): the best such card in the bot's graveyard.
Phyrexian Delver also declares `enters_reanimates_loses_life`, so the
return is charged its mana value in life (`LifeCostValue`), and a card
whose mana value would put the bot below `LifeFloor` is no pick.
`TestEntersReanimatesMatchesThePrintedCard` holds every declaration to the
printed text both ways. `BaselineConfig()` turns it off.

### A regrowth of a card castable from the graveyard (#7579, S75)

`Config.RegrowthSkipsCastable` (`castable_regrowth.go`). Greenwarden of
Murasa, Eternal Witness, Timeless Witness and Phyrexian Reclamation return
a graveyard card to the hand, and their rows declare no purpose, so every
card was priced by `cardValue`. The bot took back what it could already
cast from where it was: Woe Strider's escape over Cemetery Reaper and
Exhume (bot40, seed 7750006 turn 8), a creature under Muldrotha's
permission over Exhume and Mulch (7750005 turn 7), and Phyrexian
Reclamation's {1}{B} and 2 life for a Llanowar Elves Muldrotha could cast
(7750109 turn 8). The view says which cards the seat can cast from their
zone (`castable_here`, or an alternative-cost offer). Such a card of the
bot's own is already worth `FuelRecast` of a card in hand where it is
(fuel.go), so a return to the hand adds 1 − `FuelRecast` of its price.
That covers an undeclared pick of the bot's own graveyard card
(`cardTargetValue`) and a declared `to_hand` entry (`returnedToHandValue`).
`BaselineConfig()` turns it off; `heuristic-without:RegrowthSkipsCastable`
seats today's heuristic without it.

### A Class's level is worth what it adds (#7080, S75)

`Config.PriceClassLevels` (`class_level.go`). A Class's "{cost}: Level N"
row declares nothing of its own, and the abilities level N turns on are
not rows of the permanent until it is reached, so the level-up kept the
flat `ActivateBase` whatever it bought. The view now stamps the declared
purposes of the triggers gated at level N on the row (`level_adds`).
The level-up is priced as an engine's cast is (`firingRowYield`): what
one firing does, its creature tokens at their declared body, times the
firings expected over `engineTurns`, a `once_per_turn` row's capped at
one a turn. It never drops below `ActivateBase`. Gourmand's Talent's
level 2 declares its Raccoon; the other Classes keep the flat price
until their gated triggers declare a purpose. `BaselineConfig()` turns
it off; `heuristic-flatclasslevels` seats today's heuristic without it.

`Config.PriceClassLevelEffects` (the second slice) adds what that yield
leaves out. A "When this Class becomes level N" trigger fires once, as
the level-up resolves (`fires: becomes_level`), and is worth that one
firing, a search counted as a card: Wizard Class's level 2 (two draws),
Warlock Class's level 2, Artificer Class's level 2 and Cool but Rude's
level 3 declare it. A repeating row's `team_counters` (Gourmand's
Talent's level 3, a +1/+1 counter on each creature on each turn's first
life gain) are priced as `teamCountersPutValue` prices them, once per
expected firing. `Config.ClassLevelsNotSinks`: a level-up whose
`level_adds` declare what it buys is not a repeatable mana sink, since
each level is gained once, so `SinkManaLast` no longer holds it behind
every cast (as `OneShotCountersNotSinks` does for monstrosity). In game
120200 Wizard Class's level 2, priced 2.40 for its draws, waited behind
a 1.90 Ghirapur Orrery and a 0.50 Station activation. Both switches are
off in `heuristic-noclasseffects`.

`Config.PriceClassLevelCasts` (the third slice, `class_level_casts.go`).
A level whose trigger fires on each spell the bot casts (`fires:
you_cast`, narrowed by `cast_spells`, ADR 0241's amendment) is worth one
firing for each spell of that kind in the bot's hand, at most two a turn
over `engineTurns`. A firing is its tokens (at their declared body), its
damage, its `team_counters` and its `impulse` (half a card each, lost
unless played that turn). Stormchaser's Talent 3, Sorcerer Class 3,
Leader's Talent 3 and Bard Class 3 declare it. Off in
`heuristic-noclasscasts`.

`Config.PriceClassLevelBoard` (the fourth slice, `class_level_board.go`)
prices the levels whose worth is counted from the bot's board, hand and
graveyard. Each frequency is the low end, and a level that adds nothing now
keeps the flat price and waits as a sink.

| level | counted as |
|---|---|
| Alchemist's Talent 3 | the spells its Treasures will pay for over `engineTurns`, each at its mana value to each opponent. The auto-tapper cracks a Treasure only for mana the repeatable sources cannot make, so only spells past those count, with the Treasures left after the level is paid for |
| Alchemist's Talent 2 | one more Treasure for each Treasure |
| Wizard Class 3 | a counter for each draw step's card; no draw spell counted |
| Ranger Class 2 | a counter on half its turns, with a creature to attack with |
| Cleric Class 2 | a counter for each life gain the bot expects |
| Cool but Rude 2 | one discard on half its turns: its own level 1 rummages on an attack |
| Party Dude 2 | a card for each artifact token opponents can sacrifice, at most one a turn |
| Paladin Class 2, Caretaker's Talent 3, Ninja Teen 2 | what the anthem adds to the creatures it reaches now (`level_anthems`); Ninja Teen's menace is not counted |
| Druid Class 2 | an extra land play, as a cast that adds one is |
| Cleric Class 3, Builder's Talent 3, Stormchaser's Talent 2, Does Machines 2 | the best cards of that kind in the graveyard now |
| Caretaker's Talent 2 | the best token the bot controls |

The other levels keep the flat price;
`TestEveryClassLevelSaysWhatItAddsOrWhyNot` lists each with its reason. Off
in `heuristic-without:PriceClassLevelBoard`.

### A cast engine goes down before its fuel (#6696, S75)

`Config.PriceCastEngines` (`cast_engines.go`) reads the same `you_cast`
rows on permanents: Vedalken Archmage's card for each artifact spell,
Sai's Thopter, Beast Whisperer, the Enchantresses, Young Pyromancer. A
cast is worth one firing of each such row already on the bot's
battlefield that it sets off; an instant or a card with flash is not,
since it sets the row off whenever it is cast. In the turn plan a set
holding an engine and spells it fires on counts one firing for each of
them cast after it, and the engine goes first when the mana allows it.
Spells left for later turns count nothing: pricing the whole hand put
Monastery Mentor down over better plays in the strength suite. Off in
`heuristic-without:PriceCastEngines`;
[the measurement](bot-measurements/6696-search-and-cast-engines.md).

**A lock on the bot's life gain** (#7708, `LifeGainReadsLock`,
`life_gain_lock.go`): while the bot's seat can't gain life
(`PlayerView.CantGainLife`: The Lord of Pain, Erebos, Skullcrack), a
`Fires life_gain` row fires never, and a level whose every addition fires
on life gain is priced at half `ActivateBase`: under The Lord of Pain,
Gourmand's Talent's level 2 falls below a Clue's draw. Measurement:
[7708](bot-measurements/7708-life-gain-lock.md).

### A symmetric damage engine is a race (#6793, S75)

`Config.PriceSymmetricDamage` (`symmetric_damage.go`). Descent into
Avernus puts two counters on itself in its controller's upkeep, then
each player makes that many Treasures and takes that much damage. The
heuristic saw an enchantment that makes Treasures, so the group-hug seat
cast it at 27 life against 32, 30 and 38 (En-9043, judged wrong blind),
at 14 heads-up against 27 and at 10, and died to it. The card now
declares `upkeep_damage_each_player_grows` (2): the damage at the bot's
k-th upkeep is 2k, k(k+1) in all, the same for every player, so whoever
has the least life dies first. The cast is refused when the bot dies at
an upkeep no later than some live opponent (`upkeepsToDie`); at the
table's highest life it is priced as before. `BaselineConfig()` turns
it off; `heuristic-freedamage` seats today's heuristic without it.

`Config.AnswerSymmetricDamage` (`symmetric_damage.go`, #6793's second
slice) prices a Descent already on the table, the bot's own or an
opponent's. From the counters on it now, the damage at its controller's
k-th upkeep is counters + 2k. When that kills the bot no later than some
live opponent, removing it (a removal target, `cardTargetValue`, or a
sweep that takes it, `sweepValueFor`) is worth `LethalBonus`, the price
of a seat, while the bot dies within two of those upkeeps, falling off as
2/k past them. A Descent the bot outlasts keeps its old price.
`BaselineConfig()` turns it off; `heuristic-keepdescent` seats today's
heuristic without it.

### An engine priced with the board it grows (#6658, #6719, S75)

`Config.PriceEngineGrowth` (`engine_growth.go`). The wipe price and a
removal target's price see the board as it stands, so Avenger of
Zendikar and six 0/1 Plants were seven small bodies: Damnation priced
1.31 against Syr Konrad's 7.42 in `judged-d3615cc7-559-s3`, and the
Plants grew with every land. Avenger's landfall row now declares
`team_counters` 1 on each `Plant`. The growth a removal denies is those
counters, at `Power + Toughness` a counter, on the creatures that stop
growing, over `growthLands` (3) lands: a removal or a sweep that takes
the source stops all of them, a sweep that takes only the creatures
stops those. A sweep adds it to what it takes from that seat; a removal
target adds the same `ScoreEval` weight of it (`boardLossScore`), so a
spot removal of the Avenger and a Farewell that also takes the Plants
compare in one unit (`judged-41e22c68-1382-s2` still takes Farewell).
`BaselineConfig()` turns it off; `heuristic-nogrowth` seats today's
heuristic without it.

`Config.PriceOpposingYield` (`opposing_yield.go`, #6719) adds, to an
opposing permanent's price as a removal target, what its declared firing
rows (ADR 0241's `fires`) yield its controller over `engineTurns` turns,
counted from the controller's side without reading a hand: `your_upkeep`
once a turn, `opponent_draw` once a turn for each live opponent of its
controller, `creature_enters` once a turn, and `combat_damage_to_player`
or `you_attack` on half the turns when its controller has a creature. One
firing is `firingValue`, the unit `engineYieldValue` prices the bot's own
engines in; the sum is weighed by `opposingYieldShare` (0.5). Before, only
the bot's own casts read the yield, so an opponent's Smothering Tithe was
any utility permanent and Sheoldred, the Apocalypse a 4/5. Rows that fire
in combat on an attack are read into the attack the bot expects, a
`self_dies` row is what killing the source gives away, and `life_gain` is
not counted here. Exquisite Blood declares nothing yet, so it is still
priced as a bare enchantment. `heuristic-noopposingyield` turns it off;
`BaselineConfig()` leaves it off.

`Config.PriceDrawEngines` (`draw_engines.go`, #6719) counts the card-draw
engines those rows left out. The catalog declares Rhystic Study
`{fires: opponent_cast, draws: 1}` (ADR 0241's amendment of 2026-12-21: one
firing for each spell an opponent of its controller casts), Guardian
Project `{fires: creature_enters, draws: 1}` and Elemental Bond
`{fires: creature_enters, draws: 1, draws_at_power: 3}`. An `opponent_cast`
row yields one firing for each opponent of its controller on each of
`engineTurns` turns, times `opponentCastUnpaidShare` (0.5), the share of
casts whose caster does not pay; for the bot's own cast and as an
opponent's removal target. An opponent's `draws_at_power` row counts its
draw on `drawsAtPowerShare` (0.5) of its firings, since the bot cannot see
the creatures in that hand. Loran of the Third Path's destroy now takes an
opponent's Rhystic Study (2.64) over a 1/1 Thopter token (2.12,
`judged-e7bdc0fd-1834-s0`). `heuristic-nodrawengines` turns it off;
`BaselineConfig()` leaves it off.

### Protection is evasion (#6723, S75)

`Config.ProtectionEvasion` (`protection_evasion.go`). A creature with
protection from a colour can't be blocked by creatures of that colour
(CR 702.16f), but `couldBlock`, which the attack and kill checks ask for
the defender's blockers, read protection only as damage prevention. With
the switch on it leaves those blockers out; a grant of protection from
the colour of the bot's choice (Mother of Runes) is priced, against each
seat, with the colour every blocker there shares, in the
declare-attackers step too; a grant that opens an all-in kill there is
activated before the attack is chosen (`protectionOpensKill`), and when
it resolves the colour that opens the kill is named first
(`protectionKillColor`). The kill counts what the attack adds: Adeline,
Resplendent Cathar declares `power_counts_creatures`, so the Humans she
makes as she attacks grow her (`grownByAttackTokens`). In
`judged-8807cd3a-1321-s2` protection from green makes her unblockable at
the all-green seat she has dealt 8 commander damage to, and her 14 power
is lethal. `BaselineConfig()` turns it off;
`heuristic-noprotectionevasion` seats today's heuristic without it.

`Config.ProtectionReadsCombat` (`protection_combat_color.go`, #7641) names
the colour when no colour opens a kill and the protected creature is
attacking or blocking. It reads the opponent being fought: an item on the
stack aimed at that creature or combat damage that would kill it, then the
creatures that could still block it (or that it is in combat with), then
the open mana that could pay for removal, another opponent's at half and
an empty hand's at almost nothing. The colours that seat has shown break a
tie. Before it the biggest opposing permanent anywhere named the colour:
Mother of Runes on Adeline, attacking a mono-green seat with Forests open,
named blue for another player's tapped 6/6 (`judged-e073b258-1246-s1`). A
creature out of combat, and Story Circle, keep that rule.
`heuristic-without:ProtectionReadsCombat` turns it off; `BaselineConfig()`
leaves it off.

Edgar Markov's attack trigger now declares a self-attack `team_pump`
{+1/+1} with `team_pump_subtype` `Vampire` (#6723), which
`attackPumped` reads for the bot's own swing (#6724) and the crack-back
alike: the all-in at the tapped-out seat on 28 in
`judged-2470760f-1356-s2` is lethal with it.

### The library is a clock (#6790, S75)

`Config.PriceLibraryClock` (`library_clock.go`). In #3615's round 11 the
bot decked itself in eight lost games on the wide tables, ahead on life
in most: table E's group-hug seat draws for everyone (Howling Mine,
Rites of Flourishing, Temple Bell, Folio of Fancies), and the bot kept
drawing, dredging and exiling as if its library were full. Lord
Windgrace's +2 was used with no card left (En-9042, judged wrong
blind), Tezzeret's Gambit was cast at 0 cards, and Life from the Loam
dredged a library from 26 to 4 in a turn. Two rules on the bot's own
declared draws (`drawsValue`):

- A draw of more cards than the library holds is refused: the bot loses
  at the next state-based action check (CR 704.5b).
- The clock is the cards the library lost per turn of the bot's own
  over its last three turns (the table's draws, mills and its own
  choices alike; one a turn with no history). Two turns of it are kept:
  a card drawn under that floor is worth nothing, and the floors of a
  dredge, a mill cost and an exile-the-top cost (`DredgeLibraryFloor`,
  10) rise to it.

Tezzeret's Gambit now declares its two draws, and so do Teferi, Time
Raveler's −3 and Vraska, Betrayal's Sting's 0 (one each) and Garruk, Primal
Hunter's −3 (`draws_counted: greatest_power`, #6790). A "you may draw"
prompt the library can't cover is declined (`may_draw.go`). Greater Good's
draw (the sacrificed creature's power) is still undeclared. `BaselineConfig()` turns
the switch off; `heuristic-nolibraryclock` seats today's heuristic
without it. Not yet seen: an opponent's mill. (A trigger's exile per
land drop, Valakut Exploration's, is the land drop's, below.)

An attack trigger's draws are the same clock (#7563,
`Config.AttackDrawsCheckLibrary`, `attack_deck_out.go`). Ambling
Stormshell's "whenever this creature attacks, … draw three cards" declared
nothing, so the race plan sent it from a library of two and the bot lost to
the empty draw before combat damage, at 16 and at 32 life (judged49). The
row now declares `fires: self_attacks` and `draws: 3`, and an attacker whose
own mandatory attack triggers draw more cards than the library holds is not
declared: the bot picks again without it, or stops attacking. A "you may"
row is left alone. `BaselineConfig()` turns it off;
`heuristic-without:AttackDrawsCheckLibrary` seats today's heuristic without
it. Other attack triggers that draw and declare nothing are not read yet.

A land drop is priced the same way (#6696,
`Config.LandfallKeepsLibrary`, `landfall_library.go`): when the bot's own
declared landfall draws and mills for one land (`landfall_payoff`'s
`draws` and `mills`, times the triggers per land) reach the cards left in
its library, the drop is priced as a loss. In #3615's round 9
(`judged-9685ef5d-1999-s2`) the bot had two cards left, Tatyova's draw
and Icetill Explorer's mill, and played Reflecting Pool from its
graveyard. Icetill Explorer now declares its mill, and Valakut
Exploration declares its exile of the top card as `mills` 1 (#6790): not
a mill, but a card the library loses per land. Greater Good declares its
draw as `draws_counted: sacrificed_power` (#6790), which the activation
reads off its sacrifice pick (`countSacrificedDraws`), so the clock and
the draw price see the sacrificed creature's power in cards. Off (`BaselineConfig`
and the arena's `heuristic-landfalldecks`) the drop keeps its price.

A land search is priced the same way (#6696, `Config.SearchKeepsLibrary`,
`searchDecks`): a cast or activation that declares `lands` is refused when
the cards it takes from the library (its `lands`, `tutors` and
`self_mill_tutor`) plus the landfall draws and mills for each of its lands
reach the cards left. In the same window Kodama's Reach and Evolving Wilds
were the next picks once the land drop was refused. `lands` is read as
searched from the library, as nearly every row that declares it is; a
"from your hand" row is over-counted by its lands, which only matters a
card or two from empty. Off in `BaselineConfig` and the arena's
`heuristic-searchdecks`.

### A wipe kept for a board worth wiping (#6658, S75)

`Config.KeepWipeReserve` (`wipe_reserve.go`) charges a cast that
declares a sweep for the wipe it no longer holds: `KeepWipeReserve` (3.0)
times the live opponents' mean hand size over four, capped at one. With
full hands the threats are still to come, so a Day of Judgment on a 1/1
and a Plague Belcher (3.2 by `sweepValue`) waits; once the hands are
empty a wipe is worth what it removes. A sweep of attacking creatures
(Aetherize) is a combat answer and pays nothing. The round-7 judged games
had Day of Judgment on turn 3 into two small creatures, Austere Command
into three small boards, and Blasphemous Act into the spell engine the
bot led with. `heuristic-nowipereserve` turns it off in the arena;
`BaselineConfig` leaves it off.

### A wipe that would hit the bot's own board (#6636, S75)

A spell in hand is kept at `DiscardSpellPerMana` per mana, so a four-mana
Day of Judgment outranked a three-mana instant even while the bot led
the board: Teferi's loot discarded Withering Torment and kept two wraths
(`judged-9dcccd09-1411-s1`). With `Config.DeadWipeKeepShare` (0.25,
`card_choices.go` `deadWipeShare`) a card whose purpose declares a sweep
keeps that share of its keep value while the sweep's price on today's
board (`sweepValue`, [Board wipes](#board-wipes)) is negative. It orders
every discard of the bot's own cards, the cleanup discard included. A
wipe that helps today keeps its full value. `BaselineConfig()` sets it to
zero; `heuristic-keepwipes` seats today's heuristic without it. The
measurement is in
[the measurement](bot-measurements/6636-a-wipe-that-would-hit-the-bots-own-board.md).

### The mulligan checks for something to cast (#2693)

The heuristic keeps a hand of two to five lands (`KeepMinLands`,
`KeepMaxLands`) and digs at most `MaxMulligans` (2) times, never to five.
The engine's first mulligan is free (it redraws seven) and each one
after it draws a card fewer; nothing goes to the bottom. Counting lands
alone kept review game 2's Mountain, Exotic Orchard and five spells of
three to seven mana, and the bot missed its next two land drops.

With `KeepNeedsCast` a hand at the land floor is kept only if it holds
a spell it can cast soon: a nonland card whose mana value is at most
the lands in hand plus `KeepCastReach` (0), with its coloured pips made
by those lands. A land whose abilities name no colour (a fetch land,
Exotic Orchard) counts as any colour; a land that makes only {C} counts
as none. A hand without such a spell takes the free mulligan. When the
mulligan would cost a card the check does not apply, and the hand is
kept on its land count as before. `BaselineConfig` turns it off.

`KeepFloodNeedsCast` (#7480, on; off in `BaselineConfig` and the arena's
`heuristic-keepflood`) is the ceiling's side of it. A hand of five lands
(`KeepMaxLands`) is kept on the free mulligan only if it holds a nonland
spell of mana value four or less whose coloured pips its lands make:
something to cast by turn four. bot28's audit found five Forests, Old
Gnawbone {5}{G}{G} and Acidic Slime {3}{G}{G} kept (seed 7562003), with
no cast on the first three turns. The commander does not count (Goreclaw
costs four there). Four lands with the same spells, five lands with a
four-drop, and any mulligan that costs a card are kept as before.

`KeepNeedsColour` (#6653, on; off in `BaselineConfig` and the arena's
`heuristic-keepscrewed`) mulligans a hand whose lands cannot pay the
coloured pips of any spell in it, at any mana value, whatever the land
count in range and whether or not the mulligan is free, as long as it
leads to six cards or more (CR 103.5, 103.5c: the first mulligan of a
multiplayer game is free, and each later one puts a card on the
bottom). Two Plains and five black spells waits on a black source the
deck draws no faster than any land. A colourless spell (a Signet, Sol
Ring) counts as castable, as does any spell when a land names no colour
(a fetch land). Round 7's games kept 4 of the 6 such hands they were
dealt in 757 keep windows.

`KeepCountsManaLands` (#6702, on) counts, for the land floor and both
cast checks, only the lands that make mana by themselves
(`makesManaAlone`, `mulligan.go`): a land with a {T} mana ability that
costs no mana, or with no mana ability on the view (a fetch land).
Cabal Coffers ("{2}, {T}: Add {B} for each Swamp you control") and a
filter land make nothing until another source pays them, so Myriad
Landscape, Cabal Coffers and two rocks is a one-land hand. A land that
enters tapped still counts: its mana is there on the turn the hand
wants it. The ceiling (`KeepMaxLands`) still counts every land.
`KeepCountsFilterLands` (#7344, on; `filter_lands.go`) counts a filter
land after all once the hand holds a land that makes mana alone to pay
it: "{1}, {T}: Add {G}{W}" turns one mana into two, so Plains, Forest
and Sungrass Prairie are three lands' mana, not two. A land counts so
when a {T} mana ability puts out more mana than its cost takes in, so
Cabal Coffers still does not. Off is the arena's
`heuristic-filterlandsnone`.
`MulliganNoLandTo` (5) mulligans a hand with no such land while the
next hand holds at least five cards, past `MaxMulligans` and the stop
at six: seven spells and no land cast nothing. The arena's
`heuristic-oldkeeps` turns both off. `MulliganOneLandTo` (5) does the
same for a hand with exactly one such land, but only where those stops
would keep it (two mulligans taken, the first free, or the next hand at
five); before them the land floor already ships it. A one-land six waits
on its draws, and the judge shipped both kept in round 11's wide-table
losses (Forest and Llanowar Elves; a lone Swamp). Off is the arena's
`heuristic-keeponeland`. `KeepTwoLandsNeedRamp` (off;
`heuristic-shiptwolands`) ships a hand at the land floor with no rock,
dork or land search its lands can cast on the free mulligan; see
[the measurement](bot-measurements/6702-openings-and-mulligans-round-11.md)
for why it stays off. `KeepCountsFastMana` (#7479, on;
`mulligan_fast_mana.go`) counts, once the mulligan costs a card, one
land that makes mana, a rock of mana value one or less that nets two
(Sol Ring) and a second mana source those two cast by turn two as two
lands: that hand has four mana on turn two without a land drop. Seeds
7557000, 7560000 and 7556009 shipped Forest, Sol Ring and Arcane Signet
when keeping was still seven cards, and kept six or five. The free
mulligan is unchanged, and so are Sol Ring with no second source and a
lone Llanowar Elves. Off is the arena's `heuristic-shipfastmana`.

### Which cards a keep puts on the bottom (#3615)

After the free mulligan a keep puts a card on the bottom for each
further mulligan (CR 103.5, ADR 0168). The pick is a choose_cards over
the bot's own hand, and it went through the discard's per-card price
(`valueKeptInHand`). That price has no opening in it: with nothing on
the battlefield every land keeps `DiscardLandFloor`, and a mana rock
keeps `ManaSource` (1.00), below any creature or spell. So the bot put
its ramp on the bottom (Thought Vessel under Myr Battlesphere, a Simic
Signet, Commander's Sphere, Mind Stone, Three Visits), and a hand with
too many lands kept all of them.

`Config.OpeningBottom` (`opening_bottom.go`, on; off in
`BaselineConfig` and the arena's `heuristic-oldbottoms`) prices each
answer by the hand it keeps as a whole, while the mulligans are open:
the kept lands that make mana by themselves keep `DiscardLandFloor` up
to four in a six-card hand (three in a five, two below), the next one
half of it and the rest a surplus land's price; each colour the kept
spells need and the kept lands or ramp make is worth 0.5; the cheapest
rock, dork, Signet or land search the kept lands cast by the turn after
they run out keeps at least `DiscardLandFloor` (a second one half of
it); and every other spell keeps its discard price, discounted again for
the land drops the bottomed lands no longer give it. The measurement is
in [the measurement](bot-measurements/3615-opening-audit-mulligans-the-bottom-and-turns-13.md).

`Config.OpeningBottomSpells` (on; off in `BaselineConfig` and the
arena's `heuristic-floodbottoms`) changes two of those prices after
#3615's mull1 audit. A land past the wanted count keeps nothing while the
keep holds fewer than two spells, and a keep that already holds the
wanted lands takes no discount for the lands it bottoms: before it, a
spell's discount for being one mana further away outweighed half a land,
so six-card keeps came out as five lands and one spell (Kalonian Hydra
and Panharmonicon went under a fifth land). And a colour the kept spells
need that nothing kept makes now costs 0.5, where before each covered
colour earned 0.5: the bonus paid for the colour a spell added to the
need, so a Commander's Sphere hand kept Benthic Anomaly, a blue
seven-drop, over Talisman of Hierarchy beside two lands. The measurement
is in [the measurement](bot-measurements/3615-mulligan-audit-mull1-kept-hands-against-the-same-hands.md).

`Config.OpeningRampCoversLand` (on; off in `BaselineConfig` and the
arena's `heuristic-rampnocover`, #6768) is the opening's side of
`Config.RockCoversLand`: a keep of six or more that holds ramp its lands
cast early (the ramp `openingRamp` keeps at a land's floor) counts it as
the last of its four wanted lands, so the fourth land is a surplus land
and there is no half-price fifth. Before it, seed 123048 (boros-voltron,
one mulligan) kept four lands, Sol Ring and Sword of Vengeance and put
Swords to Plowshares, its only answer, on the bottom: Swords keeps its
mana value, 1, below a fourth land's 2.5. It now bottoms a Mountain. A
five-card keep's three lands are untouched.

`Config.OpeningRampByMana` (on; off in `BaselineConfig` and the arena's
`heuristic-rampflatfloor`, #7478) prices that ramp by the mana it makes:
a rock or dork keeps a land drop's floor for each mana it nets a turn,
at most two (`opening_ramp_mana.go`), and the piece that makes the most
is counted first, so it keeps the full floor and a second piece half.
Before it, Sol Ring and a Talisman kept the same floor and the tie went
to the answer offered first: seed 7561006 (simic-ramp, three mulligans)
put Sol Ring and Hour of Promise on the bottom and kept Talisman of
Curiosity beside Strip Mine, Forest and Field of the Dead. A land search
keeps one land drop's floor, as before.

### Which land a search takes (#2677)

A library search scores each answer by `cardValue`, and every land is
the same flat value, so before `LandColorNeed` the bot took the first
land offered. A land now adds `LandColorNeed` (0.30) times its fit
(`landColorFit`, `card_choices.go`): for each colour its repeatable mana
abilities make (`produced`), 1/(1 + the bot's sources of that colour) if
the hand or the commander has a pip of it, and 0.1 if nothing asks for
it. So a G-hungry hand with no G source fetches Breeding Pool over
Island, a dual beats a basic that meets the hand equally, and a
missing colour beats a fourth source of one the bot has. The same score
picks a land out of a `choose_cards` look at the library.

### How a searched land enters (#6634, S75)

`landColorFit` prices a searched land by its colours alone, so a fetch
with Infernal Grasp in hand and only a Mountain untapped took Raffine's
Tower (three colours, enters tapped) over Underground Sea, and the Grasp
could not be held up (`judged-7d148c25-702-s1`). A search prompt's
options now carry each card's `purpose`, as a hand card's do, so the
policy can read `land_entry`. With `Config.SearchUntappedLands` (on,
`search_entry.go`) a land that enters tapped by its own text costs the
gap between `Weights.ManaSource` and `Weights.TappedManaSource`, the
price `putGain` charges a land put onto the battlefield tapped, and one
that enters untapped and makes a card in hand castable earns the 0.25
bonus the land drop gives it ([Land-drop order](#land-drop-order-4317-s75)).
A land whose entry is conditional (a shock land) gets neither. The view
does not say where the search puts the card, so a search that puts every
land onto the battlefield tapped (Evolving Wilds) is priced the same
way. `BaselineConfig()` turns it off; `heuristic-tappedfetch` seats
today's heuristic without it. The measurement is in
[the measurement](bot-measurements/6634-how-a-searched-land-enters.md).

### A searched shockland pays for its life, and a basic counts next turn (#7184, S75)

Two judged20 searches still chose badly. A fetch took Watery Grave over
Underground Sea (`judged-6946637d-1115-s3`): the shockland's entry
(`land_entry` `pay_life`) got neither price above, so the two duals tied
and the first offered won. And an opponent's Path to Exile offered the
bot a basic while its lands were tapped (`judged-ab85b87b-617-s0`): the
Island "made castable" a one-mana blue spell that the bot's Hallowed
Fountain casts next turn anyway, and earned the unlock bonus over the
Forest that alone casts Kynaios and Tiro. With `Config.SearchLandFit`
(on, `search_entry.go`) a `pay_life` land costs the cheaper of 2 life
(at `LifeCostValue`) and the tapped gap while one more untapped mana
buys something this turn (`untappedManaBuysSomething`, the entry
prompt's own test), and 0.02 otherwise, when it would enter tapped for
free, so it still beats a basic of one of its colours. The unlock bonus
also counts what the land lets the bot cast at its next main phase,
every source it controls untapped and the commander at its tax included
(`nextTurnUnlock`); with both basics unlocking something, the colour
fit decides. `BaselineConfig()` turns it off; `heuristic-searchlandflat`
seats today's heuristic without it.

### A land search reads the commander out and the lands in hand (#7184, S75)

Two judged22 searches in a Lord Windgrace deck took the wrong basic.
Rampant Growth took a Swamp (`judged-4f508dcf-739-s2`): Windgrace was on
the battlefield, so its {B}{R}{G} no longer asked for anything, and
Assassin's Trophy's {B} made a third black source beat the Mountain the
deck's one red source (Cinder Glade) left it short of. Earthbender
Ascension took a Forest (`judged-54c718ea-736-s0`) with Forest, Forest,
Swamp and Dragonskull Summit already in hand. With
`Config.SearchColorsAhead` (on, `search_colors.go`) a land search counts
the pips of the bot's commander on the battlefield as it does from the
command zone, and counts each other land in hand as one more source of
the colours it makes. Only the search reads it: the land drop and a put
from hand keep `landColorFit`. `BaselineConfig()` turns it off;
`heuristic-searchcolorsnow` seats today's heuristic without it.

With `Config.SearchNextTurnAnyEntry` (on, `search_entry.go`) the
next-turn unlock bonus also goes to a searched land that enters tapped
(by its own text, or a shockland let in tapped), but only while one more
untapped mana buys nothing this turn, when entering tapped costs nothing.
A land audit game showed why: Three Visits took a basic Forest over
Overgrown Tomb, which also casts Tyvar next turn and adds black
(`heuristic` ×4, jund-landfall, simic-ramp, wubrg-dragons,
atraxa-superfriends, seed 187000, seat 3, turn 2). While the mana does
buy something, the land that enters untapped keeps its edge, so
`judged-7d148c25-702-s1` still takes Underground Sea for Infernal Grasp.
`heuristic-searchnextuntapped` seats today's heuristic without it.

### A land search fills the colour a card is short of (#7343, S75)

judged33 found three searches that ignored what the hand needed. Three
Visits took Canopy Vista, a third white source, over Overgrown Tomb, the
second black source Yawgmoth, Thran Physician's {B}{B} needs
(`judged-f89d3a49-881-s1`). Farseek took Raffine's Tower, three colours
the deck had, over Sacred Foundry, the dual for red, the colour it had
least of (`judged-9d38fcd0-1535-s1`). Rampant Growth took an Island
beside an Island in hand while Titania, Nature's Force made a 5/3 for
each Forest that entered (`judged-5cc7c03c-972-s3`). The colour fit
summed every colour a land makes, so a tri-land outscored a dual for the
colour the deck lacked, and nothing read a land-type payoff.

With `Config.SearchFillsShortColor` (on, `search_short_color.go`) a
searched land is priced by its best colour, plus `landColorUnneeded` for
each other colour it makes. Each colour it makes that one card the bot
needs (in hand, in the command zone, or its commander on the
battlefield) has more pips of than the bot has sources (battlefield and
lands in hand) adds 0.5, above the 0.45 between an untapped and a tapped
source: a tapped land costs one mana this turn, a missing colour keeps
the card uncastable. A landfall row that pays only for one land subtype
(`land_subtype`, Titania's Forest) adds its full payout for a land that
has it. The search alone reads it. `BaselineConfig()` turns it off;
`heuristic-searchcolorsum` seats today's heuristic without it.

With `Config.SearchReadsDest` (on, `search_entry.go`) a land search reads
where the land goes, from the prompt's `search_dest` and
`search_enters_tapped`. A land headed for the hand after the turn's land
drops are spent, or put onto the battlefield tapped by the search's own
text (Cultivate's first land), casts nothing this turn, so only its
next-turn unlock counts. Kodama's Reach's second basic showed why
(`judged-0ffa0b68-1280-s2`): the land drop was spent, yet a Swamp
"unlocked" Liliana, Dreadhorde General this turn and beat the Forest the
deck's only colour gap asked for. A land to hand while a land drop is
left, and one a fetch puts onto the battlefield untapped, keep their
this-turn unlock. `heuristic-searchdestblind` seats today's heuristic
without it.

With `Config.NextTurnHandLand` (on, `search_entry.go`) a searched land's
next-turn unlock also counts next turn's land drop: one land from the
hand that can enter untapped (or a shockland's for life) is played beside
the bot's permanents, with and without the searched land, and a card that
hand land casts anyway is no unlock. A land search headed for the hand is
itself next turn's drop, so no second land joins it. Kodama's Reach's
first basic showed why (`judged-4e4c3f58-458-s3`): a Plains "unlocked"
Atraxa ({G}{W}{U}{B}) next turn, though the Godless Shrine in hand casts
her too, and only a Forest gave Garruk his green.
`heuristic-searchnodrop` seats today's heuristic without it.

A mana row whose output is computed (the Tron lands, Gaea's Cradle,
Cabal Coffers) sends no `produced`, so the bot used to guess one mana of
no colour for it. With `Config.ReadComputedMana` (on,
`computed_mana.go`, #7249) the policy reads the row's `produces_now`
([protocol.md](protocol.md)) as its `produced`, on the battlefield and
on a search's options, so `repeatableMana`, `producedColors`, the turn
plan and `manaSources` see an assembled Tron as seven mana. A searched
land is also priced `Weights.ManaSource` for each mana its computed row
adds past the first (`searchComputedMana`): Sylvan Scrying takes Urza's
Tower beside a Mine and a Power-Plant (three mana) over Sunken Hollow,
and Urza's Mine beside a Tower and a Power-Plant over Command Tower. A
fixed `{C}{C}` (Ancient Tomb) prices as before. On a search option the
server stamps `produces_now` only for a row the catalog declares reads
the board alone (`ProducedReadsBoard`, the Tron lands today).
`heuristic-computedmanablind` seats today's heuristic without it.

A land the bot gives up is priced by the colours it makes as well as its
mana, with `Config.LandGiveUpColors` (on, `land_give_up.go`, #7258). That
covers a sacrifice for a payoff (Yuma, Proud Protector's draw), a pick
among its own permanents (Annihilator, a karoo's return) and, since #7496,
a sacrifice an effect asks for (`sacrifice_choice`, and an edict's
`choose_cards` pick): Custody Battle's "sacrifice a land", Fade Away's
"sacrifice a permanent". Before #7496 those priced every land alike, and in
data52's seed 7560102 A the bot gave up Brushland, its one green source,
over two Plains with Prosperous Innkeeper {G} in hand. Each colour the
land makes is worth `LandColorNeed / sources` when the hand or a
commander asks for it (the sources include the land itself and the lands
in hand, as `searchColorFit` counts them), or `landColorUnneeded` when
nothing does. The last red source goes after a fifth Forest. In a land
audit game Yuma sacrificed Rootbound Crag with four Forests out and
Cataclysmic Prospecting {X}{R}{R} in hand (otc, seed 250104, seat 1, turn
11). `heuristic-landgiveupflat` seats today's heuristic without it.

`Config.LandGiveUpKeepsEntry` (on, `land_give_up_entry.go`, #7911) adds
the entry a land given up gives a land in hand. For each land in hand
that would enter untapped now (`landEntry`: a battle land's basics, a
checkland's land types, a slowland's land count) and tapped once the land
is gone, it costs `landGiveUpEntryPrice` (0.45, the gap between an
untapped and a tapped source). judged61's Yuma sacrificed a Forest, one
of the two basics the Canopy Vista in hand needed, over Sunpetal Grove,
Spectator Seating and Command Tower (`judged-22173c63-1664-s3`).
`heuristic-without:LandGiveUpKeepsEntry` turns it off.

Both prices read a searched land's own `land_entry`. A battle land, check
land, slow land or fast land has an empty one and a condition, so Three
Visits with Drowned Catacomb and Overgrown Tomb out and no basic took
Canopy Vista, which enters tapped, over Temple Garden (data27, 3-seat
56209 A). With `Config.SearchEntryByBoard` (on, `search_entry_board.go`,
### One price for a land, wherever it is picked or given up (#7612, S75)

The bot could already read the colour a hand is short of, what a Tron
piece taps for and how a land enters off the board, but each prompt read
only some of it. With `Config.PriceLandWorth` (on, `land_worth.go`):

- **Need.** A commander's hybrid pips ask for both colours, since its
  colour identity is the deck's: beside Kaust, Eyes of the Glade
  ({R/W}{G}) Cultivate takes the Plains, not a fifth green source. {C}
  pips ask for colorless mana, which only a {C} source pays.
- **Mana.** A land picked from the top of the library or put from the
  hand counts what a Tron piece taps for beside the bot's lands, everything
  counters included, and what it adds to them. Restricted mana (Shrine of
  the Forsaken Gods) counts when a card in hand or the command zone may
  spend it and its condition holds. An unrestricted {C}{C} still counts as
  one: such a land nearly always pays for it in a way the prompt does not
  show.
- **Entry.** A land headed for the hand after the land drop is read as the
  board and the hand let it enter next turn. A reveal land reads
  `land_entry_reveals_land_types`. Off the bot's own turn a land unlocks
  only instants and flash, so an opponent's Path to Exile no longer takes
  a Forest for an elf.
- **Giving up.** A mana rock or a mana creature is priced by its colours
  as a land is, and a rock as the mana source it is while the hand needs
  mana: Korvold keeps Boros Signet, the one red and white source.
- **Hideaway.** Of the lands it looks at, the one whose colours the hand
  asks for is hidden. It stays under any spell.

`BaselineConfig()` turns it off. The numbers are in
[7612-one-price-for-a-land.md](bot-measurements/7612-one-price-for-a-land.md).

#7266) the search reads the entry with `landEntry`, the land drop's own
resolver, so such a land pays the tapped gap when its condition fails.
`heuristic-searchentryraw` seats today's heuristic without it.

**A searched land's second landfall** (#7224, `SearchLaterLandfall`,
`search_landfall.go`). Every land a search puts down is one landfall. A
fetch land is another when it is cracked: its purpose now says so
(`fetches_lands`, `fetch_life`), since a search's options carry no ability
rows. The search adds what the bot's landfall payoffs pay for that land,
less the life. A bounce land that returns a land for this turn's unused
drop is another too, so `SearchBounceLand`'s credit now has that landfall
as well as the mana source. With no payoff out neither price changes.
`heuristic-searchlandfallblind` seats today's heuristic without it.

### Putting a card onto the battlefield, and giving up a permanent (#2680)

A `choose_cards` prompt over the bot's own hand is scored as a discard:
an answer is worth what it leaves in hand. "You may put a land card from
your hand onto the battlefield" (Uro, Eureka Moment, Growth Spiral and
the other users of `PutFromHandOntoBattlefield`) is not a discard, so
that prompt says where the card goes: `choose_destination` is
`battlefield`, or `battlefield_tapped` for the "tapped" rider. With
`PricePutsFromHand` on (`puts.go`), each candidate is worth what keeping
it is worth, and the named one adds what it brings onto the
battlefield: a land is `ManaSource` (`TappedManaSource` when it enters
tapped) plus the ramp premium while the bot has fewer than `RampWantCap`
sources, 0.3 of that after, plus its colour fit; any other permanent is
what casting it would be worth. Every put is taken, and the land the
hand wants most is the one put.

With `Config.PutSeesZeroBody` (judged32), a creature card whose body is
all X counters (printed toughness 0 and an {X} in its cost: Walking
Ballista, Hangarback Walker) is worth minus what keeping it is worth when
put: it enters with X = 0, a 0/0 that dies at once (CR 704.5f), the same
test `exile_put.go` reads for Winter's put (`entersDeadWithoutX`).
Before, it was priced as its cast at X = 0, so Kodama of the East Tree
put a Walking Ballista (+6.30) over Prairie Stream (+5.18) and over
nothing (+4.05) (`judged-efde2bcc-1483-s0`). `heuristic-putzerobody`
turns it off; `BaselineConfig` leaves it off.

An `own_permanents` pick (a karoo's "return a land you control to its
owner's hand", Lotus Field's sacrifice, annihilator) had no rule at all:
every answer scored 0 and the enumerator's order chose. With
`PriceOwnPermanentPicks` on, a fixed-count pick gives up the permanents
worth least to keep: their `permanentValue`, with a land counted once
per mana it makes and its ability rows added. So a karoo returns a
tapped basic, not itself and not an untapped land. A pick whose count
is the chooser's ("sacrifice any number of lands", or Tragic
Arrogance's own leg, where what is named is kept) has no sign the rule
can read, and keeps the enumerator's order.

The engine queues every such leg without an `Of` as `own_permanents`,
whoever controls the candidates, so Benthic Anomaly's "choose one of
those creatures to copy" over the opponents' creatures was priced as
giving one up, and the bot copied the weakest (Anger over Omo, Queen of
Vesuva, precon 54501 B T5, #7085). With
`Config.PriceForeignPermanentPicks` (`foreign_picks.go`) a pick naming a
permanent the bot does not control never gets the give-up price; a
prompt that copies what it names is worth what the copy would be (the
named permanent untapped, unharmed and nobody's commander), so the best
is copied; any other such pick keeps the enumerator's order.
`heuristic-noforeignpicks` turns it off.

### An extra land drop (#2678)

`purpose.extra_land_drops` is declared on every card with the engine's
`AdditionalLandPlays` (Oracle of Mul Daya, Exploration, Dryad of the
Ilysian Grove, Azusa, …), and on Explore for its one-turn drop. With
`PriceExtraLandDrops` on, a cast adds one land this turn for each drop
the bot has a land in hand for and could not otherwise play (its turn,
lands in hand beyond the drops left), at `ManaSource` plus the ramp
premium, and, for a permanent, `ExtraLandDropRecurring` (0.50) per drop
while the bot has fewer than `RampWantCap` sources.

### Token payoffs (#3165)

A row that pays for each creature entering under its controller's
control declares a `creature_enter_payoff` (landfall's fields, per
creature): Purphoros's 2 damage, Impact Tremors', Warleader's Call's,
Witty Roastmaster's, Molten Gatekeeper's and Agate Instigator's 1, and
the lifegain creatures'. A token maker declares `creature_tokens` (how
many of its `tokens` are creatures, so a Treasure does not count), or
`tokens_per_controlled`, a creature subtype whose count the bot controls
is how many it makes (Krenko, Mob Boss: X Goblins, counted from the view
at decision time). With `PriceTokenPayoffs` on (`token_payoff.go`):

```
creature tokens × (what the bot's own creature-enter payoffs pay per creature)
+ TokenWeight × the Goblins counted, for a tokens_per_controlled row
```

is added to a declared purpose's value, so Hordeling Outburst with
Purphoros out is worth three Goblins × 2 damage × three opponents more,
and Krenko's activation is priced by its Goblins instead of the flat
`ActivateBase`.

A creature spell's own entry fires the same rows. With
`PriceCastEnterPayoffs` on (`cast_enter_payoff.go`, #7317), a creature
cast is also worth what the bot's battlefield declares for a creature
entering: each `creature_enter_payoff`, and each `fires: creature_enters`
row's one firing (Guardian Project's card, The Great Henge's counter and
card, Tribute to the World Tree's card at power 3 or two counters below
it). The cards are priced together by `drawsValue`, and `draws_at_power`
reads the power the creature enters with, its declared entry counters and
an announced X included. Marauding Raptor's damage to the creature cast is
not priced. A creature whose enter trigger makes creature tokens declares
them on the card (Siege-Gang Commander's three Goblins), so each fires
`creature_enter_payoff` through `PriceTokenPayoffs` as well. Off, as the
arena's `heuristic-castenterflat`, a creature spell fires none of these rows.

A payoff limited to a creature type names it (`creature_subtype`), and
`PriceTypedEnterTriggers` (`typed_enter_triggers.go`, #7317) prices it in
the same loop when the card's type line has the type, and never for a
face-down cast. When the row's target entry `threatens` (Coercive
Recruiter's "another Pirate you control enters: gain control of target
creature"), it is worth the best `threatenValue` among the four most
powerful opposing creatures it can take, leaving out hexproof, shroud, any
protection and a ward the bot could not pay after the cast; a second such
row adds no second steal. Every other reader of `creature_enter_payoff`
(tokens, the kill search, amplifiers, opposing payoffs) skips a typed one,
since it does not know the entering creature's types. In #3615 judged31
(`judged-7edad8b7-1886-s0`) the bot cast Deeproot Historian beside its own
Recruiter, where Gemcutter Buccaneer, a Pirate, takes a 17-power Necrogoyf
for the turn. `heuristic-without:PriceTypedEnterTriggers` seats it off.

A search reads the same rows. With `SearchEnterPayoffs` on
(`search_enter_payoff.go`, #7317), a card searched for is also worth what
its entry and its declared creature tokens fire, when it comes soon: the
search puts it onto the battlefield, or the bot can pay its printed cost
at its next main phase with everything untapped and a land from hand
(sacrificed Treasures not counted). So with Purphoros out and the mana for
it, Goblin Matron takes Siege-Gang Commander over Krenko, Mob Boss. The
tokens' own bodies are not added, so a search with no such row on the
board picks as before. A look that puts a card into the hand is not
repriced. Off: `heuristic-without:SearchEnterPayoffs`.

### Landfall payoffs (#3072)

A landfall row declares a `landfall_payoff`: what it pays for each land
that enters under its controller's control (Tatyova's card and life,
Lotus Cobra's mana, Tireless Tracker's Clue, Rampaging Baloths' Beast).
With `PriceLandfallPayoffs` on (`landfall.go`), every land the bot
prices putting onto the battlefield is also worth what its own
battlefield's payoffs pay for it, per land:

```
Weights.Hand × draws
+ MarginalLife(own life) × life_gain
+ TokenWeight × tokens
+ 0.5 × TokenWeight × mana
+ (Weights.Power + Weights.Toughness) × counters
+ Weights.Energy × energy
+ DamageToOpponent × damage_each_opponent × live opponents
```

That is added to a declared purpose's `lands` (Burnished Hart's and
Sakura-Tribe Elder's activations, Harrow, Cultivate, Solemn Simulacrum),
to the lands an extra land drop lets the bot play this turn, and to a
land put from hand. The ordinary land drop is not repriced: it is
already taken before any cast. So with Tatyova out, Burnished Hart's
activation on turn 8 with seven lands is +1.44 rather than −1.20, and
the bot cracks it; with only Courser of Kruphix's life, or with an
opponent's Tatyova, it keeps the Hart.

#3146 closed three gaps, each behind its own switch:

- **Doublers** (`PriceLandfallDoublers`). A card that makes landfall
  triggers fire again declares `landfall_extra_triggers` (Ancient
  Greenwarden 1, Elesh Norn, Mother of Machines 1). Each land then pays
  the bot's payoffs once, plus once more for each such doubler it
  controls.
- **A payoff's own cast** (`PriceLandfallCasts`). A permanent with a
  landfall row or a doubler adds what it adds per land, times the lands
  the bot expects to put down this turn and over its next two turns. Those
  are its land drops, filled from the lands in hand plus 0.4 of a land
  per draw. Tireless Tracker with two lands in hand is worth two Clues
  more. The commander is not repriced, because a command-zone card
  carries no ability rows on the wire.
- **Fetch lands** (`PriceFetchLandfall`). A fetch's activation declares
  `lands` (1, or Myriad Landscape's 2). It keeps the flat `ActivateBase`,
  and each land it puts down adds what the payoffs pay. A land beyond
  the one it sacrifices is ramp. So a fetch with no payoff out is
  cracked as before.

A landfall row that always makes the same creature token declares its body
(`token_power`, `token_toughness`, `token_keywords`). With
`PriceLandfallTokenBodies` (#7684, `token_body.go`) that token is worth what
a declared token is worth elsewhere (`tokenBodyValue`, never less than
`TokenWeight`), so Omnath, Locus of Rage's 5/5 counts 5.22 a land and not
0.50. Like any declared token, it is worth nothing when the bot's own
entering damage would kill it. A token that is not a creature (Tireless
Tracker's Clue), or whose body the board decides (Scute Swarm, The
Necrobloom, Springheart Nantuko), declares none and keeps `TokenWeight`. So
does Zimone, Mystery Unraveler, whose face-down 2/2 comes from the first land
each turn only. `BaselineConfig()` turns it off.

### A land search that sacrifices its source, by the turn (#5084)

Burnished Hart's "{3}, Sacrifice Burnished Hart: Search your library
for up to two basic land cards" was priced as two lands (`ManaSource`
each, 2.00) plus the ramp premium, which is the hand's deficit (the
largest mana value the bot holds above its sources), against the Hart's
board value (about 3.30), with the flat `tappedBlocker` (0.30) for an
untapped creature on top. A hand of cheap cards has no deficit, so the
bot cracked the Hart only while it held a card it could not yet cast.
The 0.30 was charged twice: the sacrifice already pays the creature's
whole board value, blocker and all.

With `PriceRampCurve` on (`ramp_curve.go`), the premium for an
activated row that sacrifices its own source and declares `lands`
(Burnished Hart, Sakura-Tribe Elder) is the larger of the hand's
deficit and the curve's:

```
curve = min(RampWantCap, round + RampCurveLead) − the bot's mana sources
        while round < RampWantCap, else 0
```

`RampCurveLead` is 2, so round 4 wants six mana. The two are not added
up. Such a row is also not charged `tappedBlocker` again. So on round 4
with four lands and a castable hand, the real Hart's activation is about
+0.70 rather than −1.60, and the bot cracks it once its cheaper casts
are made; on round 6 with six lands the curve adds one mana, not two;
from round 7 the curve has closed, and a Hart on a stalled board is kept
unless the hand asks for the mana. The casts of ramp spells (Cultivate,
Harrow), mana rocks and fetch lands keep their prices.

The switch **ships off**, and the double charge stays with it. In
thopter-battle the curve changed few decisions: the Hart is mostly on
the battlefield from round 7, when the curve has closed, and early its
{3} competes with casts the turn plan prices higher. The seats with the
curve won no more than the seats without
([the measurement](bot-measurements/5084-burnished-harts-land-search-by-the-turn.md)).
`heuristic-rampcurve` turns it on in the arena; `BaselineConfig` leaves
it off too.

### An activation that only costs the bot (#7183, S75)

Two judged20 activations bought nothing. Hourglass of the Lost had just
entered with no time counters, and the bot activated "{T}, remove X time
counters and exile it" at X = 0 (`judged-9d3d033c-616-s0`): the row
declares no purpose, so it took the flat `ActivateBase`. And Glass-Cast
Heart made a 1/1 Vampire while the bot's own Marauding Raptor deals 2
damage to each other creature entering under its control
(`judged-9dc5766f-1253-s0`). With `Config.RefuseEmptyActivations` (on,
`empty_activations.go`) an undeclared row of the bot's own that gives up
its source (`exile_self` or `sacrifice_self`) and removes a variable
number of counters of a kind the source holds none of is priced below
the pass; with counters on the source it keeps `ActivateBase`. Marauding
Raptor's row now declares `entering_damage` 2 on its `creature_enters`
row (protocol.md), Glass-Cast Heart's Vampire row its 1/1 lifelink body,
and a creature token whose declared toughness the bot's own entering
damage reaches (summed over its permanents) is worth nothing in
`tokensValue`; its creature-enter payoffs keep their price.
`BaselineConfig()` turns it off; `heuristic-emptyactivations` seats
today's heuristic without it.

judged42 (#7439) found a third: Mimic Vat paid {3} and tapped with no
card exiled with it, over a castable Arcane Signet
(`judged-ea036c30-2047-s1`). The row declares its token, so it was priced
as one, and with nothing linked to the Vat (CR 607.2a) it made nothing.
With `Config.RefuseEmptyCopyRows` (on, `empty_copy_rows.go`) a row of the
bot's own whose effect, the text after its cost, makes a copy of "a card
exiled with this", "a card exiled with" its own name or "the exiled card",
and whose cost exiles nothing, is priced below the pass while no card in
exile has `exiled_with` naming its source. A cost that exiles a card
(Dollhouse of Horrors) brings its own card and keeps its price.
#7459: so is a row that declares it only moves cards exiled with its
source (`needs_exiled_card`: Currency Converter's Treasure-or-Rogue tap,
Synod Sanctum's return).
`BaselineConfig()` turns it off; `heuristic-copyemptyvat` seats today's
heuristic without it.

### An activation that does nothing on this board (#7613, S75)

A row can declare the board on which it does nothing: `empty_when`
(`Purpose.EmptyWhen`). `Config.RefuseEmptyWhen` (on, `empty_when.go`)
prices such a row below the pass there:

- `without_combat`: it only makes its own source a creature until end of
  turn (Cactus Preserve, Mutavault, the Restless lands, Raging Ravine and
  its cycle, the Keyrunes; #7802 added six manlands). It is
  refused when the source is tapped, when no declare-attackers step (the
  bot's turn) or declare-blockers step (an opponent's) is left, when it
  entered this turn without haste, or when it is a creature already. A
  larger {X} on a creature keeps its price.
- `under_own_copy`: it makes its own source a copy (Lazav, the
  Multifarious). It is refused while the bot's activation of the same row of
  that source is on the stack: the older one resolves last and takes over.
- `on_noncreature`: it only puts +1/+1 counters on its target (Ozolith, the
  Shattered Spire). It is refused at a permanent that is no creature, no
  Vehicle and has no row that animates it.
- `without_hand`: it only draws, then discards as many (Geier Reach
  Sanitarium). It is refused with an empty hand, unless the bot's cards read
  its graveyard or pay for a discard.

`Config.MillNeedsPlan` (on, `mill_plan.go`) does the same for mana spent
milling an opponent. A row whose whole effect is "target player mills N"
declares `target_mills` (Nephalia Drownyard 3). At an opponent it keeps its
price when a card of the bot's own, in play, in hand, in the command zone or
in its graveyard, declares `mill_plan`; when two of those cards have a mill
row; or when the bot's repeatable mills and the opponent's own draws empty
that library within eight turns. A mill that costs no mana and a mill of the
bot's own library are left alone. `BaselineConfig()` turns both off.

### A card exiled with its source, traded for a token (#6665, S75)

Currency Converter's "{T}: Put a card exiled with this artifact into its
owner's graveyard. If it's a land card, create a Treasure token. If it's a
nonland card, create a 2/2 black Rogue creature token." was the flat
`ActivateBase`, the same as its {2} loot, so the bot looted with its last
two lands over a free 2/2 (`judged-8dc05ac1-1055-s1`). The row now declares
the trade (`exiled_card_for_token`), and with `Config.PriceExiledCardTokens`
(on, `exiled_card_tokens.go`) it is worth the best token its exiled cards
make, the price its prompt's pick already had (`convert_pick.go`). The loot
declares its draw and its discard. `BaselineConfig()` turns the switch off.

### A row that exiles its own source pays for it (#7458, S75)

`moves.go` charged a row that sacrifices its source (`selfSacrificeCost`)
and one that returns it to hand or puts it on the bottom of its library
(`selfReturnCost`, #2028). A row whose cost exiles its own source from the
battlefield ("Exile this enchantment: …", `exile_self` on a permanent) was
charged nothing. Enhanced Surveillance's "Exile this enchantment: Shuffle
your graveyard into your library." declares only `value`, so it priced the
flat `ActivateBase` (+0.50) with the enchantment free. In judged44 the bot
exiled it to shuffle two lands and Pile On into an 82-card library
(`judged-c371cfdd-1103-s2`). With `Config.ChargeExileSelf` (on,
`exile_self_cost.go`) such a row of the bot's own pays `selfSacrificeCost`
for the source, as a sacrifice of it does: its value, scaled by the chance
it is dying anyway, and nothing for a one-shot cracked with mana that would
go unused. As #4318, #7079 and #7438 did for a sacrifice, the charge needs
a source with another job: a creature, or a permanent with a static
ability row. Hourglass of the Lost's undeclared exile row is that card's
job and keeps its proxy (`TestHourglassWithCountersKeepsItsPrice`). A row
that also sacrifices its source is left to the sacrifice rule, and a card
exiled from a graveyard or a hand pays nothing here.
`BaselineConfig()` turns it off, and `heuristic-freeexileself` seats
today's heuristic without it.

### One more loyalty activation (#4191)

The Chain Veil's "{4}, {T}: For each planeswalker you control, you may
activate one of its loyalty abilities once this turn as though none of
its loyalty abilities have been activated this turn" declares
`extra_loyalty_activations: 1` on the row. `loyalty_grant.go` prices it
at `ActivateBase` per grant for each of the bot's planeswalkers with a
loyalty row, in its own main phase with an empty stack, and below
passing anywhere else (another player's turn, its own combat, no
walker), where the grant cannot be used before the turn ends. After it
resolves, the enumerator offers the walkers' loyalty rows again and they
are priced as usual.

### A counter on its own source (#5083)

Hangarback Walker's "{1}, {T}: Put a +1/+1 counter on this creature."
declares `source_counters: 1` on the row. With `PriceSourceCounters` on
(`source_counter.go`; off by default, see below), each such counter is worth `Weights.Power` plus
`Weights.Toughness` (1.45), the price a landfall or discard payoff's
counter on its source already has, in place of the flat `ActivateBase`.
The tap is priced as before: the blocker (0.30), and before combat on
the bot's own turn the attack it gives up. So the Walker grows in the
bot's own main phase with spare mana (1.15 against `PassThreshold`
0.25), where the flat price (0.20) left it for the end step before the
bot's untap. A spell that wants the mana, or an attack worth more than
the counter, comes first. On an opponent's turn before blockers are
declared the counter is not priced, since the tap takes a blocker out of
the coming combat. The Thopters the counter becomes when the Walker dies
are not priced, so the price is a floor.

The switch ships off: in the arena the seats that grew the Walker on
their own turn lost to the seats that grew it in the end step before
their untap ([the measurement](bot-measurements/5083-a-counter-on-its-own-source.md)).
Grown before combat, the Walker stays tapped through every opponent's
turn, and the flat blocker price undercounts that against a counter the
bot gets for nothing one window later. So the row keeps `ActivateBase`
in `DefaultConfig` and `BaselineConfig`, and the Walker grows in the end
step before the bot's untap, as before. `heuristic-sourcecounters` turns
the price on in the arena.

`PriceUntappedSourceCounters` (#6809, on by default) prices the counter
anyway for a row whose cost does not tap its source, and charges such a
row no flat blocker: it gives up no blocker, which is the whole of the
case against the switch above. Bristling Hydra's "Pay {E}{E}{E}: Put a
+1/+1 counter on this creature. It gains hexproof until end of turn."
declared only `pump` and `protect`, so it priced the flat 0.50 less three
energy (0.90) and the blocker (0.30), −0.70, and was offered 598 times in
320 games and never taken. It now declares its counter
(`source_counters: 1`) and prices 0.55 in the bot's own main phase: the
energy buys a lasting +1/+1. On an opponent's turn it stays under
`InstantThreshold`, so the energy is kept for hexproof against removal.
`BaselineConfig()` turns it off; `heuristic-nofreecounters` seats today's
heuristic without it.

`PurposedRowsKeepBlocker` (#7008, on by default) extends the same reading
to every row of a creature's own that has a priced purpose and whose cost
does not tap it: in the bot's own main phase it is charged no flat
blocker, because the creature stays untapped and still blocks. Ant
Queen's "{1}{G}: Create a 1/1 green Insect creature token." priced 0.50
for the token less 0.30, under the 0.25 pass bar, and was offered 88
times in 228 precon games without a use. A row with no priced purpose
keeps the charge (owner decision 6), and so does every row outside a
sorcery-speed window, where it sits beside `InstantThreshold`: without
it, Lion Sash's graveyard exile crossed that bar by 0.02 in a judged
position whose answer is to hold the mana. `BaselineConfig()` turns it
off; `heuristic-rowblocker` seats today's heuristic without it.

Monstrosity (#7010) declares its counters too: `effects.Monstrosity`
gives every "Monstrosity N." row `source_counters: N`, so Giggling
Skitterspike's "{5}: Monstrosity 5." prices five counters in the bot's
own main phase where it priced the flat 0.50 and was never used. A
monstrosity row puts its counters once (CR 701.37a): on a creature the
view marks `monstrous` it prices `idleAdapt`, under passing. Monstrosity
X keeps the flat price (its counters are the announced X). Bloodtracker's
"{B}, Pay 2 life: Put a +1/+1 counter on this creature." declares
`source_counters: 1`, and Olivia, Opulent Outlaw's "{3}, Sacrifice two
Treasures: Put two +1/+1 counters on each creature you control."
declares `team_counters: 2`, priced by `teamCountersPutValue` (where it
priced −0.50, and was offered 85 times in 12 seat-games without a use).

`PriceTokenBodies` (#7011, on by default, `token_body.go`) prices each
creature token a purpose declares with its body
(`creature_token_power`, `creature_token_toughness` and the new
`creature_token_keywords`) as the board prices a creature of that body,
summoning-sick, times `TokenBodyShare` (0.80: it has no card behind it
and a bounce ends it), never below `TokenWeight`. A token with no
declared body keeps the flat `TokenWeight` (0.50). Migratory Route's four
1/1 fliers priced 0.80 against the 2–8 a five-mana creature prices, and
were never cast in 5 precon seat-games; Migratory Route, Wolfwillow
Haven's Wolf and Ant Queen's Insect now declare their bodies.
`BaselineConfig()` turns it off; `heuristic-flattokens` seats today's
heuristic without it.

`PriceSorcerySourceCounters` (#6665, on by default) prices it too for a
row that may be activated only as a sorcery, tap or not: outlast (Abzan
Falconer's "Outlast {W}"), whose 0.20 left it unused in every seat-game
it was offered in. A sorcery-speed row has no end step to wait for, so
the case against the switch does not apply; its tap is still charged by
`tapCreatureCost` (the attack before combat, the blocker after).
`RprB04Outlast` declares `source_counters: 1` for every outlast card.

`PriceAdapt` (#6665, on by default, `adapt.go`) prices an adapt row of
the bot's own creature by its counters, read off its "Adapt N" label (the
catalog's nineteen adapt rows declare only `answers: [pump]`): N counters
at the source-counter price, and less than passing once the creature has
a +1/+1 counter, when adapt puts none (CR 701.46a). Incubation Druid's
"{3}{G}{G}: Adapt 3" was offered in 249 windows of #3615's round 13
judged study and taken in none. `heuristic-noadapt` seats today's
heuristic without it.

Two more activated rows that declared only what they answer are priced
by what they put (#6665, #6809). Leyline of Abundance's "{6}{G}{G}: Put
a +1/+1 counter on each creature you control" declares `team_counters:
1` and, under `PriceTeamCounters` (`team_counters.go`), is worth a
counter on each of the bot's creatures that can have one, times its
counter doublers, and less than passing with no creature. Aftermath
Analyst's "{3}{G}, Sacrifice this creature: Return all land cards from
your graveyard to the battlefield tapped" declares
`lands_from_graveyard`, and under `PriceGraveyardLands`
(`graveyard_lands.go`) is priced as that many tapped lands, counted in
the bot's graveyard, less its sacrificed source, and less than passing
with none. Chivalric Alliance's Knight (`tokens: 1`) and Staff of the
Storyteller's draw (`draws: 1`) are declared amounts the existing
purpose price reads. `heuristic-noengines7` seats today's heuristic
with the outlast and graveyard-land switches off.

Tinybones, Bauble Burglar's "{3}{B}, {T}: Each opponent discards a card"
declares `each_opponent_discards: 1` (#6665), and under
`PriceOpponentDiscards` (`opponent_discard.go`) is priced as a targeted
discard's entry is (`giftsValue`): each opponent with a card in hand
loses `DiscardWeight`, at the opposition weights' share; with every
opponent's hand empty it is below passing. `heuristic-noengines8` seats
today's heuristic without it. Twitching Doll's Spider per counter is
left out: declared creature tokens are priced at the flat `TokenWeight`,
which knows no power or toughness, so three 2/2 Spiders priced below the
2/2 Doll they replace.

A loyalty ability that always draws its controller a fixed number of
cards declares them. Twelve did not (#6665), The Aetherspark's −5 and
Ugin, the Spirit Dragon's −10 among them, and were worth the flat
activation price less their loyalty.

**Two ultimates the heuristic can read** (#7912). Ultimates that declare
nothing are priced at the flat activation less their loyalty and never
fired. Garruk, Primal Hunter's −6 ("a 6/6 green Wurm for each land you
control") now declares `tokens_counted: lands_you_control`, 6/6, and under
`PriceLandCountedTokens` (`land_counted_tokens.go`) each Wurm is priced at
a 6/6 token's `CreatureValue`, counted by the lands the bot controls, as
Twitching Doll's Spiders are. `heuristic-without:PriceLandCountedTokens`
leaves the row at the flat price. Liliana, Death's Majesty's −7 ("destroy
all non-Zombie creatures") declares `spares_subtype: Zombie` in place of
`partial`, so the sweep no longer counts Liliana's own Zombie tokens as
lost. Emblems (Elspeth, Sun's Champion, Tezzeret, Cruel Captain, Liliana
of the Dark Realms), free casts (Ugin, Eye of the Storms) and loyalty mana
(The Aetherspark's −10) have no purpose field and stay unfired.

Loyalty a planeswalker cannot use is cheaper (#6665,
`spare_loyalty.go`). A counter is worth `Weights.Loyalty` (0.40) up to
the planeswalker's dearest fixed minus ability and one more, the counter
that keeps it on the battlefield afterwards, and never fewer than the
loyalty it enters with. Each one past that is worth
`Weights.SpareLoyalty` (0.20): it still absorbs a point of damage. A
planeswalker with a −X ability, or with no minus ability, keeps the full
price throughout. The board evaluation, a loyalty ability's cost, loyalty
paid for another cost and a proliferate share the one price, so a counter
costs what the evaluation says it is worth. The price a landing removal
charges (`landing_ability.go`) needs no change, since a planeswalker
enters with no spare loyalty. At 31 loyalty The Aetherspark's −5 is 1.40
against the +1's 1.10, where it was 0.40 against 1.30
(`judged-cb835e6b-1380-s3`). `BaselineConfig()` zeroes `SpareLoyalty`,
which prices every counter the same; `heuristic-loyaltyflat` seats
today's heuristic so.

A minus ability that leaves its planeswalker within an attacker's reach
is charged for it (#7720, `Config.PriceExposedLoyalty`,
`exposed_loyalty.go`). An opponent is in reach when one of their
creatures that can attack (no defender) has power at least the loyalty
left; the creatures the ability targets are left out. Each opponent in
reach is given `exposedChance` (0.5) of taking the walker, and the
charge is the walker's worth after the ability times the chance the
ability adds: the chance some opponent takes it afterwards less the
chance one does now. A walker already in reach, one with loyalty to
spare, and a −3 that kills the one attacker that could hit it are not
charged. Grist's −2 from 3 and Ugin, the Ineffable's −3 from 4 at a 1/3
now lose to their +1 (`judged-4781eba2-1292-s1`,
`judged-3c0bc43a-729-s1`). `BaselineConfig()` turns it off. Measured in
[7720-a-walker-out-of-reach.md](bot-measurements/7720-a-walker-out-of-reach.md).

Marshland Bloodcaster's "{1}{B}, {T}: Rather than pay the mana cost of
the next spell you cast this turn, you may pay life equal to that
spell's mana value" declares `next_spell_for_life` (#6665). Under
`PriceNextSpellLife` (`next_spell_life.go`) it is worth the best card
in hand the bot can cast in this window and could not pay for with the
mana left after the row: `NextSpellLifeShare` (0.5) of that card's worth
(a permanent's board value, a spell's `SpellPerMana` per mana value),
less the life, and never past `LifeFloor`. With no such card it is below
passing. `heuristic-nonextlife` seats today's heuristic without it. On
the OTC precon table (12 games, seeds 148100–148111) the row was taken
twice in 1 of 4 seat-games, each time followed by a cast paid in life
(Olivia, Opulent Outlaw for 4, Orochi Soul-Reaver for 6), against 0 of
85 windows with the switch off.

**A next spell made cheaper (#7896).** Kaza, Roil Chaser's "{T}: The next
instant or sorcery spell you cast this turn costs {X} less to cast, where X
is the number of Wizards you control" declared only that it answers. The
move list offers only the spells the open mana pays for now, so the spell
the reduction would make castable was never on offer, and nothing saw the
tap as the step that unlocks it: with two Mountains, Kaza untapped and
Embrace the Unknown ({2}{R}) in hand the bot equipped Winged Boots and
passed (`judged-72fab4cc-495-s2`, judged60's `judged-53bb5a74-495-s2`
replayed). The row now declares `next_spell_reduces_per: "Wizard"` and
`next_spell_reduces_instant_sorcery` (`Purpose.NextSpellReduces`, a fixed
amount, is there for a row that takes off a number). Under
`PriceNextSpellReductions` (`next_spell_cheaper.go`) it is worth the best
card in hand the bot can cast in this window only with the reduction, off
generic mana (CR 118.7a), with the mana open after the row: that card's
whole worth (`nextSpellCheaperShare`), since without the row it is not cast
this turn at all; the tapped creature is charged as any is. With no such
card the row is below passing. `BaselineConfig()` turns it off;
`heuristic-without:PriceNextSpellReductions` seats today's heuristic
without it. Measured in
[7896-a-next-spell-made-cheaper.md](bot-measurements/7896-a-next-spell-made-cheaper.md).

Kuldotha Forgemaster's "{T}, Sacrifice three artifacts: Search your
library for an artifact card, put it onto the battlefield" declares
`tutors: 1, tutors_onto_battlefield: 1` (#6665). A tutor to hand (1.8)
did not pay for the tapped 3/5 and three Treasures. Under
`PriceBattlefieldTutors` each card searched out onto the battlefield is
worth `BattlefieldTutorWeight` (1.0) more hands than one to hand, the
cast it skips, so three spare Treasures buy the search and three 4/4
artifact creatures do not. Only the Forgemaster declares it so far; the
other onto-the-battlefield searches (Soul of Mirrodin, Yisan, Sisay)
still declare a plain `tutors`. `heuristic-nofieldtutors` seats today's
heuristic without it.

Ghostly Pilferer's "Discard a card: This creature can't be blocked this
turn" also declares what it gives its source (`pump` with
`cant_be_blocked`), and under `PriceSelfEvasion` (`self_evasion.go`,
#6809) an untargeted row that makes its own source unblockable is worth
the attack it opens (`pumpAttackGain`), less the card it discards, in
place of the answer price of a combat grant with nothing to answer (which
kept it at −0.1 to −2.3 in every window). A creature that cannot attack
or is already unblockable gains nothing. Chatterfang, Squirrel General's
"{B}, Sacrifice X Squirrels: Target creature gets +X/-X until end of
turn" declares its pick a benefit with no amount, which read an opposing
pick as a gift; under `PricePlusMinusX` (`plus_minus_x.go`, #6809) a row
whose label gives its target "+X/-X until end of turn" is priced pick by
pick at the announced X, as `dropUnkilledShrinks` reads "+X/+X or -X/-X":
an opposing creature of toughness X or less dies (CR 704.5f) and is worth
its removal price, the bot's own that dies costs its worth, and a
survivor is worth nothing; the Squirrels are charged as sacrifices.
`heuristic-noengines9` seats today's heuristic with
`SacrificeSurplusLands`, `PriceSelfEvasion` and `PricePlusMinusX` off.

Llanowar Loamspeaker's "{T}: Target land you control becomes a 3/3
Elemental creature with haste until end of turn" declared only a benefit
to its pick, so it kept `ActivateBase` less the tapped Loamspeaker and was
never used. Its target entry now declares `animates` with the new
creature's size and keywords in its `pump` (#6665), and under
`PriceAnimateAttacks` (`animate_attack.go`) the row is worth, in the bot's
own precombat main phase or beginning of combat, the animated
permanent's best attack this turn (`attackGivenUp`, the number a crewed
Vehicle is priced by), in place of `ActivateBase`. The tapped Loamspeaker
is still charged (`tapCreatureCost`). A tapped land cannot attack and an
untapped one that entered this turn without haste is summoning-sick, so
either is worth nothing; a pick that is already a creature keeps the
row's other prices. `heuristic-noanimateattacks` seats today's heuristic
without it.

### Mana on a counted resolution (#4980)

Soulbright Seeker's "{R}: Target creature you control gains trample
until end of turn. If this is the third time this ability has resolved
this turn, add {R}{R}{R}{R}." declares the trample as a benefit on its
target and `resolution_mana: {resolution: 3, mana: "{R}{R}{R}{R}"}` on
the row, and the view stamps that row with `resolved_this_turn`, the
engine's own count (`Game.ResolvedThisTurn`, the one the card reads, per
object). The policy adds the row's activations still on the stack, which
have not resolved yet, so the move on offer is resolution
resolved + pending + 1.

With `PriceResolutionMana` on (`resolution_mana.go`; on by default), an
activation on the way to that resolution, or the one that makes it, is
priced in the bot's own main phase when the rest of the run can be paid
from its untapped mana and pool, the mana added is more than the run
still costs, and the hand and command zone can spend more mana after the
run than without it (a subset sum of their mana values, colours not
counted). It is then worth `SpellPerMana` (0.60) for each mana they can
spend after it, in place of the trample's price, and it is not a mana
sink (`SinkManaLast`): the run only adds mana, so the casts follow it.
With three Mountains and a four-drop in hand the bot activates the Seeker
three times and casts the four-drop. Anywhere else (another player's
turn, a run it cannot pay for, mana the hand cannot spend, an activation
past the third) the row is the trample grant it is for every other card,
and a repeat on a creature that has trample is below a pass. An instant
the mana could pay for outside a main phase is not priced.

It ships on because the position tests show it adds value only where
the mana comes back and is spent. No arena deck holds the Seeker, so no
arena run measured it. `heuristic-noresolutionmana` turns the price off
in the arena.

### An opponent's tax against the turn plan (ADR 0136, 2026-10-09)

An opponent's Rhystic Study asks "pay {1}?" when the bot casts a spell,
and Smothering Tithe asks "pay {2}?" when it draws. Both prompts arrive
between two casts of the bot's turn plan, after the first cast and
before the next. With `PlanWeighTaxes` on (`tax.go`), the bot checks two
things when one of these taxes would leave the plan's next cast
unpayable this turn, and when declining would leave it payable:

- **What declining gives the opponent.** This is read from the triggered
  ability rows that the prompt's source declares
  (`purpose.draws` or `purpose.tokens` on the row). It is priced like any
  gift to an opponent (`giftsValue`): `Hand` for each card and
  `TokenWeight` for each token, a Treasure included, weighed by the
  opposition weights. In the arena a card for one opponent cost the bot
  0.40 to 1.80: more when that opponent is the strongest seat, or one of
  fewer opponents.
- **What the next cast is worth.** This is its price in the window that
  chose the plan.

If the cast is worth more, the bot declines the tax. Otherwise it pays,
as it did before. The bot also pays as before when paying still leaves
the cast payable, when the source declares no gift, and when no plan
was chosen this phase. Rhystic Study, Mystic Remora, Esper Sentinel,
Smothering Tithe and Kazuul declare their gift. A ward prompt is never
weighed this way, because its decline counters the bot's own spell.

The tax prompt offers only "pay" and "decline", so the window that
answers it cannot rebuild the plan. The policy therefore remembers the
plan's members from the window that chose it, until the phase ends.
This is the only part of the plan the policy keeps between decisions.
Replaying a tax window offline from the decision log answers it as if
no plan was chosen, unless the plan window before it is replayed first
on the same policy.

### A ward's life paid to stay alive (#7168, S75)

A ward that asks for life (Valgavoth, Harrower of Souls: "Ward—Pay 2
life") is a `confirm` whose accept branch costs that life, and
`costValue` prices life steeply near death, so below about ten life the
bot let the ward counter its own spell. In survive1's seed 153001
(round 10) m3c-tricky-terrain, on 9 life, cast Beast Within at an
attacking Valgavoth (9/9) with Pitiless Plunderer (1/4) beside it,
declined the 2 life and took 10. Paying left 7 life and 1 to take.

`Config.WardPaysToSurvive` (on, `ward_survive.go`): in an opponent's
combat, when the ward's source attacks the bot, the bot's own spell or
ability on the stack targets it and declares `remove`, the combat damage
coming at the bot kills it with that creature (`combatKills`, from
`attacker_save.go`) and does not without it after the life is paid, the
accept branch is worth `shieldLethalSave` over the decline. Before
blockers every attacker at the bot counts as unblocked, so it pays only
when it lives even blocking nothing. `BaselineConfig()` turns it off;
`heuristic-wardfloor` seats today's heuristic without it.

`Config.WardPaysForRemoval` (on, `ward_own_removal.go`, #7830) is the wider
case. When the ward's source is an opponent's permanent that the bot's own
spell or ability on the stack targets and declares `remove`, accepting is
worth 1 + the cost's price + what removing that permanent is worth
(`cardTargetValue`, read with `PriceStackDoom` off, since the removal on the
stack is the one the ward would counter). Declining stays 0.5, and the last
life is still refused. The cast had already read the ward as payable, so
before it one decision paid for the spell and the next threw it away. In
data68's seed 680408, lcc-explorers-of-the-deep at 6 life cast Commit at
Valgavoth and then declined the 2 life. In seed 680412,
m3c-graveyard-overdrive did the same with Infernal Grasp at 8.
`WardPaysToSurvive` is asked first. `BaselineConfig()` turns it off;
`heuristic-without:WardPaysForRemoval` seats today's heuristic without it.

### The bot's own upkeep cost (#6635, S75)

A mana "unless you pay" was paid whenever it could be, which is right for
an opponent's tax nothing weighs and wrong for the bot's own upkeep: a
Mystic Remora on four age counters (cumulative upkeep, CR 702.24a)
tapped every land and left one mana with seven cards in hand
(`judged-6a5b4daa-711-s1`). With `Config.PriceOwnUpkeep` (on,
`upkeep_cost.go`) a mana "unless you pay" that the bot's own permanent
asks in the bot's own upkeep is weighed as an opponent's draw-step tax
is (`tax_before_main.go`): the mana it can make now, plus a land drop,
is filled with the casts in its hand, worth most first, once with the
cost paid and once without. The decline loses the permanent, at what
sacrificing it costs (`sacrificeLoss`); when paying costs the turn's
casts more, the bot declines. `BaselineConfig()` turns it off;
`heuristic-paysupkeep` seats today's heuristic without it. The
measurement is in
[the measurement](bot-measurements/6635-the-bots-own-upkeep-cost.md).

### A yes is priced by what it costs the bot (#7617, S75)

Four prompts were a flat yes whatever they took. Each now has a
switch (on; off in `BaselineConfig()`, and `heuristic-without:<Switch>` seats
today's heuristic without it):

- **`DeclineOwnLoss`** (`own_loss_prompt.go`). A "you may destroy target …"
  whose only targets are the bot's own permanents is declined when they are
  worth more than their toughness in life, which Noxious Gearhulk gains: it no
  longer destroys the bot's own 12/12. The target is read off the stack item,
  since the prompt names none.
- **`PriceTapOffers`** (`tap_offer.go`). Charismatic Conqueror's "tap it, or I
  create a Vampire" weighs what the tap costs (the blocker, the attack, the
  crack-back with it tapped, a mana source's mana) against the token. The
  prompt declares both (`accept_taps`, `decline_tokens`). A creature that could
  not block anything and live or kill it is still tapped.
- **`PriceUpkeepDraws`** (`may_pay_draw.go`). "Pay {2} to draw a card?" before
  the first main phase (`accept_draws` on a `pay_unless`) loses a card when
  refused, not the permanent asking, so it is no longer read as an upkeep cost.
  It is paid when the draw is worth more than the casts the mana makes, the
  commander included.
- **`TaxKeepsRemoval`** (`tax_held_removal.go`). On its own turn the bot does
  not pay an opponent's card or token tax (Rhystic Study) with the mana that
  keeps its instant removal castable on the opponents' turns, when the removal,
  at the share `holdUp` gives held removal, is worth more than the tax's gift.
Temple Bell's shared card (`judged-eb525546-2089-s0`) is `PriceFixedSymmetricDraws`' (#7764),
and Mikokoro now declares `each_player_draws` for it too.

Three more switches read what a card declares about the board it meets:

- **`GiftDrawPayoffs`** (`gift_draw_payoffs.go`). A card given to an opponent
  is priced with what that opponent's board makes of it: its `you_draw` rows
  (Psychosis Crawler's life from each opponent, The Locust God's Insect,
  Niv-Mizzet's damage, Horizon Chimera's life) and a point of power and
  toughness for a creature whose size counts its hand (`size_counts: "hand"`).
  Every gift `giftsValue` prices reads it, a card tax and a shared draw too.
- **`UnsupportedCasts`** (`doomed_creatures.go`). A permanent whose own "when you
  control no artifacts, sacrifice this" would take it as it lands
  (`sacrificed_without`) is priced without its body, as a creature the bot's own
  entering damage kills is. An artifact still in hand doesn't count.
- **`PriceUpkeepEdicts`** (`doomed_creatures.go`). A creature cast is charged
  what the next upkeep's edicts (`player_sacrifices`: Sheoldred, Whispering
  One) take with it out less what they take without it: its whole body when it
  comes alone, nothing when a cheaper creature is there to give up. A token the
  cast makes, and a cheaper creature the mana left would also cast, count as
  there. A cast is never credited for feeding an edict.

The declarations are newer than the frozen strength views, so seven of the
judged windows stay in `known-misses.txt`; `costly_yes_test.go` adds the
declared fields to each and checks the answer.

Not read: an opponent's edict on a narrower class ("a non-Elf creature") and
Sorin, Solemn Visitor's emblem, which declare nothing, a "whenever you draw"
that puts counters on its own source, and Sheoldred, the Apocalypse's "you gain
2 life".

### An untap paid for a permanent already untapped (#7425, S75)

`Config.IdleUntapPayments` (on, `untap_payment.go`) declines a "you may
pay … to untap it?" of the bot's own permanent while that permanent is
already untapped: Mana Vault's upkeep {4}, Brass Man's {1}, Jasconian
Isle's and Island Fish Jasconius's. The payment buys nothing, and
tapaudit18 saw the bot pay the Vault's {4} with the Vault untapped in 6
upkeeps of 64 games, tapping four lands or rocks before its main phase.
A tapped source is answered as before, and players keep the prompt.
`heuristic-payuntapped` seats today's heuristic without the rule.

### A clash's top or bottom (#7481, S75)

`Config.PriceClashKeep` (on, `clash_value.go`) answers the bot's own clash
question, "Clash — you revealed X. Where do you put it?" (CR 701.30a), as a
scry of the revealed card, read from the view's reveals as explore's
confirm is: leaving it on top is 0, the bottom is `ScryKeep` less the
card's `drawValue`. Who won is settled by the reveal (CR 701.30d), so only
the next draw is at stake. Before, both answers were unrecognised and the
card always stayed on top: data51 saw Sunken Ruins kept on a ten-land board
with seven cards in hand. `heuristic-clashtop` seats today's heuristic
without it.

### A hand traded for a draw (#7530, S75)

`Config.PriceHandSwaps` (on, `hand_swap.go`) answers "you may exile your
hand and draw N" (Wheel of Potential asks every player, Herigast, Erupting
Nullkite its caster) by what the hand is worth against the draw: each card
in hand at `cardValue`, each card drawn at `drawValue`, less an opponent's
per-draw punisher. The prompt says what a yes does (`accept_exiles_hand`
and `accept_draws`, from `MayChoice.ExilesHand` and `HandDraws`); the
answer itself is unchanged. Before it the accept branch won at its flat
price, and data54 saw 16 of 16 players say yes, 12 of them giving up four
to six cards for three. `heuristic-handswapblind` seats today's heuristic
without the rule.

### Sacrifices

With `SacrificeDyingAnyway` on, a permanent sacrificed to pay a cost
costs its value times the chance the bot would have kept it
(`sacrifice.go`):

- A target of an opponent's spell or ability on the stack is kept with
  a chance of 1 − `RemovalConfidence` (0.80).
- A permanent that a declared sweep on the stack would remove is not
  kept.
- After blockers are declared, a creature in a combat it loses without
  taking anything with it is not kept.

A move whose only non-mana cost is sacrificing such permanents clears
`LeftoverThreshold` in any window, so "sacrifice it in response" is the
bot's play.

With `DoomedLifeOutlets` on (#6961, `doomed_life_outlet.go`), a little
life in the cost does not keep such a move off that bar: at most 2 life,
none of it for a Phyrexian symbol or a target tax, and at least 10 life
left after paying. The life is still priced. Warren Soultrader's "Pay 1
life, Sacrifice another creature" used to leave a chump blocker to die
for nothing where Viscera Seer sacrificed it. `BaselineConfig()` turns
it off; `heuristic-nodoomedlife` seats today's heuristic without it.

With `DoomedAtFirstSight` on (#7372, `doomed_first_sight.go`), only a
permanent the bot already controlled when the item that dooms it was
first seen on the stack takes that bar. A token made in response was
never something the bot was about to lose, and when each sacrifice makes
the next one nothing else bounds it: under Calamity of Cinders, every
Squirrel sacrificed to Woe Strider made a Treasure (Pitiless Plunderer)
and a new Squirrel (Chatterfang), and the bot activated Woe Strider 118
times in one window until the table's wall clock ran out. Now it
sacrifices the Squirrels that were there when the sweep was cast and
stops. The sacrifice keeps its price; only the bar is withheld.
`BaselineConfig()` turns it off; `heuristic-doomedreborn` seats today's
heuristic without it.

With `OutletSacrificesLast` on (#7853, `outlet_last.go`, judged59), an
outlet whose cost is "Sacrifice a creature" sacrifices itself last. In a
dying-anyway window where the same row offers other doomed sacrifices,
the outlet's pick of itself is priced just under the cheapest of them. That
pick ends the window, and the other creatures die for nothing. With equal
prices the enumerator's order broke the tie: under its own The Night of the
Doctor, Viscera Seer scried off itself while Skeleton Pirate and Cordial
Vampire were still on offer. `BaselineConfig()` turns it off;
`heuristic-without:OutletSacrificesLast` seats today's heuristic without it.

With `DoomedCounters` on (#6682, `doomed_counters.go`), counters a cost
removes from such a permanent cost their price times the same chance of
keeping it, and a move whose only non-mana costs are such counters (and
such sacrifices) is "dying anyway" too. Walking Ballista with removal at
it used to pass at −2.52: each counter was charged the creature's power
and toughness, the last one the whole creature. A row that fires counters
off its own doomed source at nothing of the bot's own (no target is the
bot or its permanent) clears `DoomedCounterBar` (−1.00), below the
dying-anyway bar: the counters are otherwise lost for nothing, and a ping
at an opponent on 40 life prices about −0.05 (the evaluation reads one
opponent's damage as a small gift to the other two). The best of the
pings still wins, so a ping that kills a creature beats one at a player.
`BaselineConfig()` turns it off; `heuristic-keepdoomedcounters` seats
today's heuristic without it.

With `DoomedTapRows` on (#7303, `doomed_tap.go`), a row whose only costs
are mana and tapping its own source is used in response when that source
is dying anyway: `dyingAnyway` above zero, or an activated ability on the
stack whose row declares a sweep that takes it (Nevinyrral's Disk, which
`dyingAnyway` does not read). The row no longer waits for the stack under
ADR 0142's declared `value` rule, and it clears the leftover bar as a
sacrifice of a doomed permanent does: the tap spends nothing the bot
keeps. judged30 saw the bot pass with its own Disk on the stack and
Leyline Dowser's dig on offer, and the Disk took the Dowser unused.
`BaselineConfig()` turns it off; `heuristic-doomedtapwaits` seats today's
heuristic without it.

A blocker that dies in combat is dying anyway, but sacrificing it before
combat damage moves its death ahead of the damage. With
`EarlyDeathGrowth` on (#6700, `early_death_growth.go`), a sacrifice of
one of the bot's blockers in the declare attackers or declare blockers
step is not dying anyway when an opposing `death_payoff` row that sees
any creature die declares `team_counters` (Cordial Vampire) and its
controller has a matching attacker at the bot that nothing blocks (or
that tramples): the counters would land before the damage, not after.
In `judged-babdf269-1398-s1` Umbral Collar Zealot sacrificed a blocking
Meren for a surveil and put a counter on each of five unblocked Vampires
first. `BaselineConfig()` turns it off; `heuristic-earlydeaths` seats
today's heuristic without it. Yahenni's own counter (it grows when an
opponent's creature dies) is not declared, so it is not counted.

Each `death_payoff` row on a permanent the bot controls (Blood Artist,
Zulaport Cutthroat, Bastion of Remembrance) takes `DeathPayoff` (0.60)
off the cost of every creature it sacrifices. A payoff's own row does
not count towards its own sacrifice. Sacrificing a commander or a big
creature for the payoffs is still not worth it.

With `CastDeathDrainByLife` on (#7634, `cast_death_drain.go`), a cast whose
cost sacrifices a creature (Deadly Dispute, Altar's Reap) is credited with
what the declared drains take at the life each seat is on, by `giftsValue`,
when that is more than the flat `DeathPayoff`: Cauldron of Essence's 1 life
counts 3.60 with the last opponent at 5 and the flat 0.60 while nobody is in
the danger zone. An activated outlet keeps the flat credit, since it can wait
until the drains kill, and so does the bot's commander. A Treasure the spell
makes stays at `TokenWeight` (0.50). `heuristic-without:CastDeathDrainByLife`
([the measurement](bot-measurements/7634-a-casts-sacrifice-drains-by-life.md)).

With `OneShotManaAsToken` on (#2480), a token whose every mana ability
sacrifices it (a Treasure) costs `TokenWeight` (0.50) when it is given
up to pay a cost, rather than its board value as a mana source (1.00).
It makes its mana once, and 0.50 is what the bot prices making one at.

With `PriceSpareTokens` on (#4991, `spare_token.go`; off by default,
see below), a creature token
given up to pay a cost is *spare* when, after the payment, the bot still
controls `SpareTokenKeep` (2) other creature tokens with the same body:
the same name, power, toughness and keywords. A spare token costs what
tapping it would (`tapCreatureCost`: a blocker, 0.30, and before combat
on the bot's own turn the attack it gives up), never less than the
blocker, rather than its board value (2.95 for a 1/1 flying Thopter).
So Sai, Master Thopterist, whose row declares its draw, trades two of
four Thopters for a card after combat (1.20 less 0.30 for Sai and 0.30
for each Thopter, against `PassThreshold` 0.25) and keeps two. With
three Thopters, or before the Thopters attack, it passes. A nontoken
creature, a commander, a token in combat, one with counters and one with
something attached are never spare. The switch ships off: in the arena
the seats that made this trade lost to the seats that kept their
Thopters on the synthetic deck, and did no better on the curated
`mono-blue-artifacts` deck ([the measurement](bot-measurements/4991-spare-tokens-for-sais-draw.md)),
so the board price stands and Sai's draw is still made only with
Thopters that are dying anyway. `heuristic-sparetokens` turns it on in
the arena; `BaselineConfig` leaves it off too. Sai's row now declares
its draw (`draws: 1`), so it is priced by the card rather than the flat
`ActivateBase`.

With `PriceSpareManaSources` on (#5085, `spare_mana.go`; on by
default), a mana rock given up to pay a cost, its own row's or another's,
is *spare* when the mana the bot's other sources make, leaving out every
permanent the cost gives up, still covers what its hand and commander
want (the ramp deficit's `want`, capped at `RampWantCap`) and
`SpareManaKeep` (5). A spare rock costs `SpareManaSourceCost` (0.50)
rather than its board value as a mana source (1.00 untapped). So Mind
Stone's "{1}, {T}, Sacrifice: Draw a card", whose row declares its draw,
nets 0.70 against `PassThreshold` (0.25) once the bot has five other
sources and nothing in hand it cannot already cast, and Commander's
Sphere's the same; early, or while a card in hand still wants the
stone's mana, it costs 1.00 and the draw (1.20) does not clear the bar.
A rock is a noncreature, nonland permanent with a repeatable mana
ability: a land and a mana creature are never spare, nor a commander.
`heuristic-nosparemana` turns it off in the arena; `BaselineConfig`
leaves it off ([the measurement](bot-measurements/5085-spare-mana-rocks-for-mind-stones-draw.md)).

With `SpareRockFullWant` on (#7265, `spare_rock_want.go`; on by
default), the spare test reads what the dearest card in the bot's hand
or command zone costs (commander tax included), without
`RampWantCap`. The cap is ramp's target: past seven mana one more source
is not what stands between a deck and its hand. It is not a reason to
give up a rock a nine-drop still needs. With seven lands, a tapped
Commander's Sphere and Zacama, Primal Calamity in hand, the bot cashed
the Sphere in for a card. Zacama then came a turn late. Ramp's own
deficit keeps the cap. `heuristic-sparerockcapped` turns it off.

With `SpareRockHandNeed` on (#7276, `spare_rock_hand.go`; on by
default), the other sources must cover the two dearest cards in hand or
the command zone together, this turn's play and next turn's, and a rock
is never spare while a mana permanent in hand can be cast in this
window: that rock comes first, and the old one may be spare in the next
window. #3615 judged27 found Mind Stone cashed in beside five lands and
three four-drops in hand, Commander's Sphere beside Izoni ({2}{B}{B}{G}{G})
and a four-drop, and a Sphere drawn with over a castable Talisman.
`heuristic-sparerockdearest` turns it off.

With `HandRockMatchesMana` on (#7412, `spare_rock_hand.go`; on by
default), that castable rock holds the draw only when it makes at least
as much mana a turn as the rock the cost gives up, since the point is
for it to take that rock's place. Without it, on the precon M3C table,
m3c-creative-energy held Dreamstone Hedron's "draw three cards" ({C}{C}{C})
for a castable Commander's Sphere ({C}). It had nine other sources and
never cast the Sphere, so it drew a turn late and a land drop short. A
Talisman or Thought Vessel against Mind Stone or a Sphere still comes
first. `heuristic-handrockanycast` turns it off.

Three more switches (#7276, on by default) cover the windows those left:

- `HandRockNextTurn` (`hand_rock_next.go`): a rock in hand that the other
  sources could cast next turn holds the draw too, since most of these
  windows come after the turn's mana is spent. Commander's Sphere was cashed
  in with Mind Stone and two lands in hand. The rock the draw waits for is
  also cast: `idleRock` no longer keeps mana from it for a row that gives
  every player cards and prices below passing (Folio of Fancies).
  `heuristic-without:HandRockNextTurn` turns it off.
- `SpareRockHoldsInstants` (`spare_rock_instants.go`): an untapped rock is
  not spare while the open mana pays for the hand's instants together only
  with it. At 7 life Mind Stone was cashed in with Heroic Intervention, Fog
  and exactly three open mana. The end step before the bot's turn is read as
  before. `heuristic-without:SpareRockHoldsInstants` turns it off.
- `LandfallTeamCounters` (`landfall_team.go`): the bot's own landfall row
  that puts +1/+1 counters on a team (Avenger of Zendikar's Plants) pays a
  counter per creature it reaches, so Rampant Growth beats Swiftfoot Boots.
  `heuristic-without:LandfallTeamCounters` turns it off.

A hand the other sources cover, with no rock in it and no instant that needs
this one's mana, still gives the rock up for a card, once the bot can use the
card (`ManaSourceWaitsForUse`, below).

With `SacrificedRockUntaps` on (#7149, `sacrificed_rock.go`; on by
default), a rock that is not spare costs its *untapped* value even when
it has been tapped for mana this turn: being tapped is a discount for
this turn only, and a sacrificed rock is gone for every turn after.
Before, a tapped Commander's Sphere cost 0.55, so its draw netted +0.65
and the bot gave up its only green source on turn 4, and its seventh
mana with a seven-drop in hand. A rock that will not untap keeps its
tapped value. `heuristic-tappedrocksac` turns it off in the arena;
`BaselineConfig` leaves it off.

With `WantedRockCostsMana` on (#7872, `wanted_rock.go`; on by default), a
rock also costs `RampPerMana` for each mana it makes that
the other sources are short of the spare test's bar (the hand's two dearest
cards, or `SpareManaKeep`), whatever the cost is paid to: its own row, another
permanent's outlet or a spell. It is the ramp premium that casting the rock
earns, charged to give it up. Its untapped value counts there too, which
`SacrificedRockUntaps` alone read only for the rock's own row. Before, a
+1/+1 counter (1.45) beat any rock, and Bartolomé del Presidio ate two
Talismans on turn 3 with Edgar Markov uncast. A spare rock, one held only for
a rock in hand or an instant, a mana creature, a rock that won't untap and one that is dying anyway are priced as before.
`heuristic-without:WantedRockCostsMana` turns it off; `BaselineConfig` leaves
it off.

**Player picks by who gains** (`Config.PricePlayerPickGains`,
`player_picks.go`, #7148). Oblivion Sower's "target opponent" goes to the
seat with the most land cards already in exile, which the bot takes too.
A "target player mills N cards" pick goes to the bot itself when its own
permanents or commander read its graveyard and its library keeps 30
cards past the mill. `heuristic-playerpickharm` turns it off in the
arena; `BaselineConfig` leaves it off.

**A "target player draws" pick is the bot's own draw**
(`Config.PricePlayerDrawPicks`, `draw_pick.go`, #7472). Dire
Undercurrents' "you may have target player draw a card" declares no
Beneficial, so its pick was priced as harm and the card went to the
opponent the bot feared most (9 of 9 picks in judged45's games). An
undeclared "target player draws N cards" pick is now worth a card each
at the bot itself, less the life the clause costs it (Bloodgift Demon),
and a little below nothing at an opponent. An opponent the draw decks or
the clause's life loss kills is the pick (CR 704.5b, 704.5a), and the bot
never draws itself out or loses its last life. A clause that also deals
damage to the player it picks (Cerebral Vortex) keeps its price.
`heuristic-drawpickharm` turns it off in the arena; `BaselineConfig`
leaves it off.

**An enters trigger with nothing to return** (`Config.ChargeIdleReturns`,
`idle_return.go`, #6655). Eternal Witness's "return target card from your
graveyard to your hand" was priced as a live row with an empty graveyard,
so the bot cast it for a 2/1 body over Three Visits. Such a card declares
what its trigger returns (`enters_returns_to_hand`: `"card"`,
`"creature"`, `"instant,sorcery"`). With no card of that kind in the
bot's graveyard the trigger is removed from the stack (CR 603.3d), and
the cast is charged the row's own value and the card the trigger would
return on a later turn, discounted one turn. A body worth playing is
still cast when nothing better is on offer, and a commander is never
charged. A clause narrower than its card types (Leonin Squire's mana
value, Barrow Witches' Knights) declares nothing and keeps its price.
`heuristic-without:ChargeIdleReturns` turns it off in the arena; `BaselineConfig`
leaves it off.

**An enters effect that does nothing yet** (`Config.ChargeIdleEnters`,
`idle_enters.go`, #6655). The same charge as above, for two more kinds of
card. Garruk's Uprising declares what its "if you control ..., draw a
card" needs (`enters_draws_with`: `"creature_power_4"` or `"artifact"`);
without it nothing triggers (CR 603.4), and the cast is charged the row
and a card discounted one turn. Any permanent with {X} in its cost, cast
from hand at X=0 (The Master of Keys), is charged the row and the X next
turn's mana would pay for. A commander is never charged, and a body worth
playing is still cast when nothing better is on offer. A mana rock on
offer goes before such a cast, even with no open ramp deficit: the rock
is as good now as later, and the other card gets better by waiting.

**Treasures counted on the table** (`Config.PriceCountedTreasures`,
`counted_treasures.go`, #6655). Dockside Extortionist and Smaug, Wicked
Worm declare what their enters trigger counts (`enters_treasures_per`).
Each Treasure is worth `TokenWeight`; with nothing to count the trigger's
row is worth nothing. A small creature that would make one is not put
behind ramp on turns 2 and 3.

**Ramp before what is less than a small creature**
(`Config.RampFirstMinor`, `ramp_first_minor.go`, #6655). `RampFirstEarly`
puts ramp ahead of a small creature, or removal at one, on turns 2 and 3.
This applies it to two weaker plays: a Vehicle with no creature of the
bot's to crew it, and removal at a trinket, a noncreature permanent whose
every ability is an activated or mana ability that sacrifices it (a Clue,
a Food). Removal at a mana rock or at a permanent with a static or
triggered ability still goes first. Cracking a
noncreature permanent that sacrifices itself for a land (Wayfarer's
Bauble) now counts as a ramp cast. `BaselineConfig` leaves all three
switches off.

**A Food's life after the next swing** (`Config.FoodReadsThreat`,
`food_treasure.go`, #7475). #6901's `FoodByLife` priced Tireless
Provisioner's Food at the 3 life it gains at the bot's life now, so above
the danger line a spare Treasure won whatever sat across the table: at 12
life against a 28-power board the bot took one it had nothing to spend
on. The Food's life is now priced at the life the bot would be on after
the biggest opposing board's next swing (every creature an opponent still
in the game controls with power above 0 and no defender), never below 1.
`heuristic-foodlifenow` turns it off in the arena; `BaselineConfig`
leaves it off.

**Gifts to a chosen opponent** (`Config.PriceOpponentGifts`,
`opponent_gifts.go`, #7148). A "target opponent" pick of the bot's own
trigger that gives that opponent cards, tokens or life (Ms. Bumbleflower,
Generous Plunderer) is priced as a gift by `giftsValue`, which weighs the
strongest opponent twice, so it goes to the seat it helps least and not
to the biggest threat. A card given to the player whose turn it is costs
half a card more, and one an opponent draws outside their turn is worth a
token beside Tataru Taru. A label that also takes something (a discard, a
loss of life) keeps its price. `heuristic-giftatthreat` turns it off in
the arena; `BaselineConfig` leaves it off.

**Sylvan Library's pick** (`Config.PriceSylvanPick`, `sylvan_pick.go`,
#7302). The two cards named are put back on top or bought at 4 life each,
so the pick is priced by the cards it keeps for nothing. A land past this
turn's land drops counts at half its price, since a card put back is the
next one drawn, and a rock that makes more mana than it costs (Sol Ring)
is not cut below a land. "Pay 4 life to keep it" is declined for a land
while the other lands in hand fill the turn's land drops.
`heuristic-sylvanflat` turns it off in the arena; `BaselineConfig` leaves
it off.

The Altars' mana abilities sacrifice a creature, so the bot does not
activate them for floating mana. The auto-tapper uses them when a cast
needs the mana, as it always did.

**A sacrifice in response to an exile** (`Config.SacrificeExiledAnyway`,
`sacrifice_exiled.go`, #6850). A creature an opponent's item on the stack
is about to exile never reaches the graveyard, so its own death triggers and the outlet's payoff are lost
with it. The catalog's `Purpose.RemovesByExile` (#6789) says which spells
exile: this change declares it on the instants and sorceries whose Oracle
text opens by exiling their target (Path to Exile, Anguished Unmaking,
Despark, Reality Shift and 93 more, found from the oracle fixtures).
Such a creature costs nothing to sacrifice, and each of its own `death_payoff` or `self_dies` rows is
credited at `DeathPayoff`. The Altars are mana abilities: Layer A's
`mana-only` rule passed them, so with the switch on the heuristic tier
sets `rules.Options.ManaSacrificeAnswers` and Layer A escalates a window
where a mana ability sacrifices a permanent an opponent's item targets,
and the scorer prices that mana move as the sacrifice. A destroy keeps
the dying-anyway price: the death triggers happen either way. Removal
that takes a creature without it dying in another way declares
`RemovesByExile` too, for the same reasons: Chaos Warp's shuffle into a
library, and the row of Vraska, Betrayal's Sting's −2, which turns the
creature into a Treasure (M3 30305 had Sun Titan under it).
`heuristic-noexiledsacrifice` turns it off; `BaselineConfig` leaves it
off. Two strength-suite positions pin it, both mined from a fresh M1
table run (24 all-heuristic games, seeds 64100–64123, develop
`2908e671d`; the binary also carried #6724's `DevelopAfterKill`,
which never acts in a stack response): `sacrifice-exiled-1da23e27-549-s1` (Path to Exile at
Wurmcoil Engine, Carrion Feeder on offer) and
`sacrifice-exiled-4349de2a-1480-s3` (Utter End at Syr Konrad, Phyrexian
Tower the only outlet). Both pass, and both fail with the switch off
(`TestSacrificeUnderExilePositions`). In those 24 games every one of the
5 windows with an exile on the stack and the doomed creature offered as
a sacrifice was sacrificed; round 12 counted 3 of 34.

A steal takes the creature without it dying too. An Aura spell that
takes control of what it enchants (Mind Control, Control Magic,
Treachery: any spec with an enchant target and
`ControlAttachedBySource` among its statics, `effects.StealsEnchanted`)
declares `RemovesByExile` at registration, and so does Agent of
Treachery's steal trigger. A steal that ends at end of turn (Act of
Treason) declares nothing: the creature comes back. With
`Config.SacrificeExiledTriggers` (on) a triggered item on the stack is
read by its source's row (`stackItemTrigger`), so Oblivion Ring's exile
and Agent of Treachery's steal count as a spell's exile does; before, a
trigger was read as any removal. `heuristic-noexiledtriggers` turns that
part off.

### Removal the stack already makes (#3615, S75)

With `Config.PriceStackDoom` (`stack_doom.go`), a removal pick is priced
against what is already on the stack. Items that target the permanent
from a seat other than its controller are summed: declared damage that
kills it, or an exile, dooms it, and removal at a doomed permanent is
worth nothing. Damage already on its way counts toward a damage pick's
kill, so a Bolt at a 4/4 another Bolt is already hitting is priced as
the kill. Before it, every seat holding removal was offered the creature
another seat had just Bolted at the full price, and fired at it. The
bet is that the stack resolves: nothing on the wire says a counter is
coming. `heuristic-nostackdoom` turns it off in the arena;
`BaselineConfig` leaves it off.

Two destroys that declare themselves outside a spell's purpose are read
too (#7831, `Config.StackDestroyRows`, `stack_destroy_rows.go`): an
activated item whose row declares `destroys_target` (a loyalty ability,
Ugin, the Ineffable's −3), found among the source's activations or, once
the planeswalker has died paying for it, among its graveyard rows; and an
enters trigger whose source declares `enters_removes_creature` or
`enters_destroys` (Lamentation's "destroy target creature an opponent
controls", a row with no purpose of its own). An indestructible pick is
not counted. In bot60's audit the bot cast Pongify at Atsushi while
Lamentation's trigger was destroying it (seed 600062), and Terminate and
Pongify at the picks of an Ugin −3 (seed 600044). It needs
`PriceStackRemoval` and `AbilitiesOnStack`;
`heuristic-without:StackDestroyRows` turns it off, and `BaselineConfig`
leaves it off.

So is a permanent's own trigger that sacrifices it because its controller
can't pay (#7963, `Config.StackSelfSacrifice`, `self_sacrifice_doom.go`).
The trigger targets nothing and declares nothing, so only its text is
read: "if you can't, sacrifice" after "sacrifice a creature" with no
creature but the source on its controller's side (Eldrazi Monument), or
after "remove a … counter from it" with none of that counter left
(Fading, Temp of the Damned). In judged63 the bot cast Assassin's Trophy
at an Eldrazi Monument in its controller's upkeep, with the Monument's
trigger on the stack and no creature on that side (seed 6300001). It
needs `PriceStackRemoval` and `AbilitiesOnStack`;
`heuristic-without:StackSelfSacrifice` turns it off, and `BaselineConfig`
leaves it off.

The same read turns a salvage around (#7206, `Config.SalvageDoomedOwn`,
`net_removal.go`). Removal with a declared return (Pongify's 3/3, Beast
Within's, Generous Gift's) at the bot's own permanent is priced as the
return less the permanent lost, so it is held. When an opponent's item
on the stack already removes that permanent (`doomedOnStack`), it is
lost either way: the cast is priced at the return alone, creature tokens
counted for a commander too, and it resolves first and leaves the
opponent's spell without its target. In the instant10 audit (seed
170010, table A) simic-ramp at 5 life passed with Pongify, priced at
−5.05, while esper-control's Mortify destroyed its commander Tatyova.
`heuristic-nosalvage` turns it off in the arena; `BaselineConfig` leaves
it off.

A salvage of the bot's own commander waits while the bot can keep it
(`Config.SalvageYieldsToOwnAnswer`, `salvage_answer.go`, #7324): when a
cast on offer in the window targets the removal's spell and nothing
else, as `keepsCounter` reads a counter, `salvagesDoomed` says no, so
Pongify at the commander goes back to the loss it is and the counter is
priced as a counter. In #3615 data31's wide 53101 B (turn 4)
dimir-ninjas held Arcane Denial and Counterspell (+2.51 each) under an
Assassin's Trophy at its Yuriko and cast Pongify at its own Yuriko
(+3.15). It is the commander only: a salvaged commander costs a tax
step, and its loss price is capped at the tax and its power. For an
ordinary creature the two prices still compete; a first cut that
yielded for every permanent took Swan Song over Rapid Hybridization at
its own Prosperous Thief and lost that deal in both seatings.
`heuristic-salvageoveranswer` turns it off in the arena;
`BaselineConfig` leaves it off.

### A counter for a spell that touches the bot (#3615, S75)

A counter's target, an opponent's spell on the stack, is priced at the
flat `CounterValue`. With `Config.PriceCounterRelevance`
(`counter_relevance.go`) two spells are worth nothing to counter: one
that a pending item from another seat already targets (the counter
already on the stack takes it), and one whose every target is a
permanent or a player of a seat that is neither the bot nor the
spell's caster, which is one opponent's removal at another. A spell
with a target of the bot's, or of its caster's own (a pump, a
reanimation), or with no target (a creature, a wipe, a draw), keeps
the flat price. Before it, the curated decks spent half their counters
protecting a third seat, and once Counterspell went on top of the
bot's own Mana Drain. `heuristic-nocounterrelevance` turns it off in
the arena; `BaselineConfig` leaves it off.

### A counter priced by what the spell would do (#6657, S75)

`Config.PriceCounterThreat` (`counter_threat.go`) replaces the flat
`CounterValue` for an opponent's spell with what the spell would do to
the bot. A declared sweep costs what it removes from each seat, as the
fall in ScoreEval (an opponents-only sweep spares its caster), so a wipe
that takes the bot's board is worth countering and one that takes the
table leader's army is let through. A spell aimed at the bot's
permanents costs what it removes; one aimed at a spell of the bot's (a
counter war) or at the bot itself keeps `CounterValue`. A permanent
spell costs the body it puts on the table, times `LeaderBoost` for the
table's leader. Anything else costs half of `SpellPerMana` a mana of its
mana value, X included. An overloaded spell is read through the stack
card's `alternative_costs` (the protocol carries each one's purpose on
the stack since #6657) and the item's `alt_cost`.

And a counter is kept, as #6626 keeps an instant answer: while an
opponent still holds a card, a counter whose target is priced below
`KeepCounterThreat` (4.0) for each card the cast spends, shared among
the counters the bot can point at that spell and scaled by the live
opponents' mean hand over four (capped at one), is held like instant
removal (`keepsCounter`, read by `holdsRemoval`). Force of Negation's
pitched card is a second card, so it needs twice the threat. A counter
war is never held. Before it, the round-7 judged games had Mana Drain on
a Preordain, Counterspell on a Faithless Looting, An Offer You Can't
Refuse on an Arcane Signet and Force of Negation on a Night's Whisper.
`heuristic-nocounterthreat` turns it off in the arena; `BaselineConfig`
leaves it off.

Round 9 added three pieces under the same switch. Mana Drain declares
`counter_refunds_mana`, and a counter that refunds is worth half of
`SpellPerMana` a mana of the countered spell's mana value besides the
counter (`counterRefundValue`), so with Counterspell, Absorb and Mana
Drain in hand a Wurmcoil Engine gets Mana Drain. A sweep that takes the
bot's own commander charges it two `CommanderTax` beside its body (CR
903.8: it comes back two mana dearer), and a counter is never kept off a
spell that would remove the bot's commander (`takesMyCommander`).

Round 12 lowers the bar for one kind of counter (`Config.CounterBarAtMe`,
`counter_bar.go`). A counter whose every target is an opponent's spell
aimed at the bot (a declared sweep that costs it, or a spell at the bot,
its permanents or its spells) clears `PassThreshold` instead of
`InstantThreshold`. The instant bar is there because an instant held is
still on offer next turn, but the spell on the stack is not, and what
holding the counter for a later threat is worth is `keepsCounter`'s
reserve, read before any bar. Charging both counted the wait twice: in
`judged-b1ff2c1d-1510-s3` Force of Negation, pitching Counterspell,
priced 1.35 at a Damnation that took the bot's commander Y'shtola and
Baleful Strix, and the bot passed under the 1.50 bar. A counter at a
permanent spell, a draw or a ramp spell keeps the instant bar.
`heuristic-instantcounterbar` turns it off in the arena;
`BaselineConfig` leaves it off.

An opponent's edict engine is priced by what it takes
(`Config.PriceEdictEngines`, `edict_engine.go`, #6696). A permanent spell
whose triggered rows declare a death payoff with an untargeted `remove`
(Grave Pact, Dictate of Erebos: each other player sacrifices a creature
whenever one of its caster's creatures dies) costs, besides its body, the
bot's cheapest creatures, one for each edict it makes over a turn or two:
each such row, times the caster's creatures up to `edictDeathCap` (3),
times one more trigger for each `death_extra_triggers` its caster
controls (Teysa Karlov). The stack carries a card's `ability_rows` since
this change, so the counter can read them. Before it, Grave Pact cast
beside Dictate of Erebos and Teysa with twenty tokens to feed them was a
1.2 enchantment, under a pitched Force of Negation's two-card reserve, and
the bot passed (`judged-048b60bb-2057-s2`). `heuristic-noedictengines`
turns it off in the arena; `BaselineConfig` leaves it off.

The bot's own answer to an edict is "sacrifice the least" (#3664): a
`choose_cards` pick tagged `choose_destination: "sacrifice"` gives up the
permanents worth least to keep (`sacrificeLoss`, less #7498's lost grants,
plus #7241's death payoffs). Since #7551 the engine tags every
`effects.SacrificeChoice` that way, not only an "each player sacrifices"
leg, so Rootcast Apprenticeship's "target opponent sacrifices a nontoken
artifact of their choice" gives up Mind Stone, not Aetherworks Marvel
(data53, 7573501 turn 9). `Config.PriceEdictPicks` switches the rule; off
(`heuristic-edictpickflat`) takes the first listed permanent. It is on in
`BaselineConfig`, which had #3664's price before the switch existed.

Two kinds of spell that are not permanents put power on the table, and
the mana-value share priced them as a draw (#7203, `counter_puts.go`).
With `Config.CounterTeamPumps`, a team pump (Overrun, Craterhoof
Behemoth's enters pump) cast by the active player before its attack is
priced by what it adds to that player's swing at the bot: every creature
of the caster's that can attack this turn, pumped and not, against the
bot's untapped creatures (`unblockedPower`). The added damage is priced
on the life curve and shared among the caster's opponents, unless the
pumped swing kills the bot and the unpumped one does not: then it is the
whole loss and `CrackBackDeath`. With `Config.CounterReanimations`, a
spell with a declared reanimation (Dread Return, Reanimate) is priced at
no less than the body it returns, times the leader boost. In the
instant10 audit esper-control passed Counterspell on an Overrun at 23
life and took 27 (seed 170012, table A), and held Mana Drain off a Dread
Return on Sheoldred, the Apocalypse, whose caster won (170013).
`heuristic-pumpcountersflat` turns both off in the arena;
`BaselineConfig` leaves them off.

### A counter priced by what it saves (#6717, S75)

`Config.PriceCounterSaves` (`counter_saves.go`) prices a counter by what
it saves. The round-9 lost games had three counters a blind judge called
wrong, two of them the decisive decision of a lost game:

- **Removal already aimed at the same permanent.** Counterspell on
  Withering Torment, one of three removal spells an opponent aimed at the
  bot's Tatyova: Swords to Plowshares and Path to Exile still took it.
  A target of the bot's that the other pending removal takes anyway
  (stack_doom.go's read, with the countered spell left out,
  `savedByNothing`) adds nothing to the counter's price, and does not
  count as a spell that takes the bot's commander.
- **A late mana rock at an empty-handed table.** Force of Negation, hard
  cast, on Thought Vessel for a seat with eight lands and no cards. A
  rock for a caster with `LandsWanted` mana sources is priced at 0.3 of
  its board value (`lateRock`, cardValue's late land), and the kept
  counter's reserve still applies when every opponent's hand is empty, at
  the share one draw each is (a quarter), where before it did not apply.
- **A pay-unless counter while the caster cannot pay.** Spell Pierce
  passed over Doubling Season while its caster had one mana open. Twelve
  pay-unless counters declare `counter_unless_pays` (Spell Pierce 2, Mana
  Leak 3, Force Spike 1, ...). One aimed at a permanent spell, a sweep or
  a spell at the bot's side whose caster has fewer untapped mana sources
  than the tax (`openManaOf`) is not kept: later spells come with the
  mana to pay.

`heuristic-flatcounters` turns it off in the arena; `BaselineConfig`
leaves it off. Measurements are in
[the measurement](bot-measurements/6717-a-counter-priced-by-what-it-saves.md).

### Aetherize answers an attack (#3615, S75)

Aetherize returns the creatures attacking as it resolves. The catalog
declared it as a partial bounce of every opposing creature, which priced
it as a wipe of the table's boards, so the bot cast it in its own main
phase, where nothing attacks and it does nothing. Its sweep now matches
`attacking_creatures` (`game.SweepAttackingCreatures`, every seat's
attackers, none outside combat), and `sweepMatches` reads that as a
creature with an `attacking_target`. Outside combat it is worth nothing
and the bot holds it; with opponents' creatures attacking it is priced
like any bounce sweep of them. `Config.PriceAttackerSweeps` is the
switch: off, `legacyAttackerSweeps` reads the class as the old
declaration, which is what `heuristic-noattackersweeps` seats in the
arena and `BaselineConfig` keeps. Smart auto-pass reads the class too
(`legal.sweepReaches`).

### Elspeth's −3 destroys only power 4 or more (#6788, S75)

Elspeth, Sun's Champion's −3 ("Destroy all creatures with power 4 or
greater") and Retribution of the Meek declared a destroy sweep of every
creature, `partial`, so `sweepShare` priced them at half of every creature
on the board (`partialShare`) whatever its power. On wide table D (seed
9021, turn 6) the bot took the −3 at +1.62 with nothing of power 4 on the
board, fell to 1 loyalty and lost Elspeth the next turn. Their sweep now
matches `creatures_power_4_or_greater` (`game.SweepCreaturesPower4OrMore`,
power as it resolves), Austere Command's mana-value split's sibling:
`sweepMatches` reads it as a creature of power 4 or more, and
`legal.sweepReaches` the same. With nothing in range the −3 is worth
nothing and the +1 is taken. `Config.PricePowerSweeps` is the switch: off,
`legacyPowerSweeps` reads the class as the old declaration, which is what
`heuristic-nopowersweeps` seats in the arena and `BaselineConfig` keeps.
The pinned heuristic does not know the class and reads it as no sweep.

Ugin, the Spirit Dragon's −X ("Exile each permanent with mana value X or
less that's one or more colors") declared nothing, so every X kept the
flat activate price, which grows with X, and the bot took the largest
(#7789, judged55, seed 7855502, round 13): X=9 at +2.30 exiled its own
Atraxa, both Lilianas and Tyvar for a smaller opposing board. It now
declares an exile sweep of `colored_mana_value_x_or_less`
(`game.SweepColoredManaValueXOrLess`), which `sweepShare` reads with the
X the move names (`colored_sweep.go`): one or more colors and mana value
X or less, a token's being 0. `legal.sweepReaches` has no X and takes
every colored permanent. X=0 is priced the same way, since it takes the
colored tokens, where every other `{X}` row announced at 0 stays below
passing, and an opponent's −X on the stack is read as taking the bot's own
colored permanents (#6665). `Config.PriceColoredSweeps` is the switch; off
(`heuristic-without:PriceColoredSweeps`, and `BaselineConfig`) the class
is read as no sweep.

### A loot after the cast, and a phase-out is not removal (#6788, S75)

Two more planeswalker misuses from the same lost games.

**Cast before a loot.** Lord Windgrace's +2 ("Discard a card, then draw a
card") declares `draws: 1, discards: 1`, and the discard was the flat
`DiscardWeight` whatever it hit. On wide table E (seed 9025, turn 7) the
bot's only card was Mossborn Hydra, with the mana to cast it; the +2 (1.40)
beat the cast (1.14) and the discard took the Hydra. With
`Config.CastBeforeLoot` (`cast_before_loot.go`) a row that discards on
resolution is also charged, for each card it is forced to take that the
window offers to cast, that card's `handKeepValue` less `DiscardWeight`.
The discards come out of the cards with no cast first, so a loot with a
dead land beside the Hydra is priced as before. A card drawn before the
discard is not counted as fodder: casting first is still the better order,
since the row is there afterwards.

**A phase-out.** Teferi, Master of Time's −3 ("Target creature you don't
control phases out") declared no purpose, so its pick of an opposing
creature was priced as removed for good. On table E (seed 9014, turn 6)
Teferi on 3 loyalty took the −3 at a 6/6: the "removal" outbid the
planeswalker its last counters cost (`costValue`), Teferi died, and the
creature phased back in on its controller's next untap step (CR 702.26a).
The row now declares `TargetPurpose.PhasesOut` (`phases_out` on the wire,
`effects.PhasesOutTarget`), and with `Config.PricePhaseOut`
(`phase_out.go`) an opposing pick is worth `phaseOutShare` (a quarter) of
its removal price, the turns of one round it is gone for, plus
`CombatGrant` while it is in combat with damage to come, since a permanent
that phases out leaves combat (CR 702.26b). The bot's own pick keeps its
ordinary price. Both switches are off in `BaselineConfig` and in the
arena's `heuristic-walkermisuse`.

**A flicker that returns later (#7877).** The Eternal Wanderer's +1
("Exile up to one target artifact or creature. Return that card to the
battlefield under its owner's control at the beginning of that player's
next end step") declared no purpose, so an opposing pick was priced as
removed for good: on seed 9112 turn 9 the +1 on Elesh Norn, Grand
Cenobite was +45.69, above the Wanderer's own −4 against thirteen
creatures, and Elesh Norn came back that player's end step. The row now
declares `TargetPurpose.FlickersLater` (`flickers_later` on the wire,
`effects.FlickersLaterTarget`), apart from `Flickers`, whose card comes
back at once. With `Config.PriceDelayedFlickers` (`flicker_later.go`) an
opposing token keeps the removal price, since it never comes back
(CR 111.7), and any other opposing pick is priced as a phase-out:
`phaseOutShare` of removal, plus `CombatGrant` while it is in combat. The
bot's own pick keeps its ordinary price. Off in `BaselineConfig`;
`heuristic-without:PriceDelayedFlickers` seats today's heuristic without
it. Other delayed flickers (Flickerwisp, Glimmerpoint Stag, Galepowder
Mage, Voidwalk and the rest listed on #7877) still declare nothing.

### A copy of a spell or an ability (#6758, #6667, S75)

Rows that copy a spell or an ability on the stack were never used: Stella
Lee, Wild Card's "{T}: Copy target instant or sorcery spell you control"
in 0 of 26 seat-games (`otc-quick-draw`), Strionic Resonator's "{2}, {T}:
Copy target triggered ability you control" in 0 of 18. Nothing on the
wire said the row copied its pick, so the bot's own spell was priced as
countered (`cardTargetValue`, −2 × `CounterValue`, about −6.4) and an
ability on the stack at nothing. The rows now declare
`TargetPurpose.Copies` (`copies` on the wire, `effects.CopiesTarget`):
Stella Lee, Twincast, Reverberate, Strionic Resonator, Peter Parker's
Camera, Rootha, Kitsa, Overloaded Mage-Ring, Slick Imitator, Geistblast's
graveyard row, Errant, Uyo, Twinning Staff, Resonance Technician and
Drafna. With `Config.PriceCopies` (`copy_value.go`) a copied pick is
worth:

- a spell: what it is worth once it resolves (`resolvedValueFor`, the
  price a cast of it reads), at the X and modes it was cast with, never
  below zero. The copy is the row's controller's, so the same price
  whoever controls the original. The original's picks are not priced
  again;
- an ability: what its source row's declared purpose does
  (`purposeValue`), the row found by the stack item's label (an activated
  row's label, or a triggered row's with the source's name dropped from
  the front, as `ability_rows` spells it). A row that declares no purpose
  (Pantlaza's "discover X", `judged-0b77ff66-863-s1`) keeps the old
  price.

Such a copy is made while its pick is on the stack or not at all, so it
clears `LeftoverThreshold` rather than the instant-speed bar
(`copyUseOrLose`), as a turn's loyalty activation does. Off in
`BaselineConfig` and in the arena's `heuristic-nocopies`.

**A copy of a team-counter trigger (#6809).** Hakbal of the Surging
Soul's combat trigger ("each Merfolk creature you control explores")
declared nothing, so Strionic Resonator never copied it
(`judged-5316555a-1023-s1`). The row now declares `{fires: your_combat,
team_counters: 1, team_subtype: Merfolk}` (ADR 0241's amendment of
2026-12-21: a land revealed goes to hand instead, a card worth at least
the counter). With `Config.PriceCopiedTeamCounters`
(`copiedTeamCountersValue`) a copy of the bot's own triggered row that
declares team counters is worth one counter per creature of the subtype
it controls, times its counter doublers, at the weights Leyline of
Abundance's row is priced at; a copy that reaches no creature is worth
nothing. The 18 frozen strength views that hold Hakbal carry the
declaration, as a live view sends. `heuristic-noengines10` seats today's
heuristic with the switch off.

### Who leads the table: the threat model (#3615, S75)

`table_threat.go` is one shared read of who is winning a four-player
table, for any decision that has to choose between opponents. A
decision calls `st.table()`, which builds it once per decision from the
view and the `SeatEval`s, and gets a `TableThreat`:

| Read | What it is |
|---|---|
| `Of(seat)` | A live seat's `SeatThreat`: life, cards in hand, untapped mana, total combat `Power`, the `EvasivePower` part of it (flying, menace, trample, shadow, horsemanship, can't be blocked), the most `CommanderDamage` one of its commanders has dealt one live opponent, `Board`, its `Clock` (how many swings the weakest other seat survives), and `Score` |
| `Ranked`, `Leader()` | The live opponents by `Score`, seat order breaking ties |
| `Margin(seat)` | A seat's `Score` less the best other seat's, the bot's own included |
| `Share(seat)` | Its part of the table's total `Score` |
| `Archenemy()` | The bot itself leads every opponent by `TableWeights.ArchenemyMargin`, with two or more opponents left (in a duel, never) |

`Score` is the seat's `Board` plus, per `TableWeights`, its cards in
hand, its power, its evasive power again, its commander damage and its
life. Life counts for a seat, as staying power. That is the difference
from `Weights.Threat`, which ranks a seat as a place to point damage
and adds a premium for life already lost: a seat on 8 with nothing on
the battlefield ranks above a seat on 40 with a flier there, and last
here. Eliminated seats have no read. Nothing outside the view reaches
it.

### Removal at what it cannot remove (#3615, S75)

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
switch off. [Measurement](bot-measurements/7973-a-gift-pick-stops-no-attacker.md).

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
([measurement](bot-measurements/7756-kindred-dominances-creature-type.md)).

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
([measurement](bot-measurements/7777-mob-verdict-votes.md)).

Three readings narrow it (#7088, #7086, S75). With
`Config.ExileIgnoresIndestructible` a cast whose purpose (card, modes or
kicker) declares `RemovesByExile` keeps the whole price at an
indestructible permanent: Anguished Unmaking at Purphoros removes it,
where Withering Torment does not. `Config.BounceIgnoresIndestructible`
does the same for a cast that declares `RemovesByBounce` (Into the
Roil, Repulse: 36 single-target bounce instants and sorceries declare
it), kept apart from `RemovesByExile` so the bot does not sacrifice its
own target in response to a bounce that only returns it to hand;
`heuristic-nobounceindestructible` turns it off. 22 bounce spells with
their own resolution (Snap, Vapor Snag, Geistwave, …) declare it too.
`Config.BounceModesIgnoreIndestructible` reads it on a chosen mode: the
bounce bullet of 13 modal spells (Cryptic Command, Mystic Confluence,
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
`pick_target.beneficial`, [protocol.md](protocol.md)) goes to the bot's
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

### Pending-choice answers (#3615, S75)

A pass over the prompts the engine asks a seat besides casting and
combat found seven answers that fell to the enumerator's first offer or
priced the wrong thing. Each is a `Config` switch, on in
`DefaultConfig` and off in `BaselineConfig`, with an arena name that
turns it off alone; `heuristic-nochoicepicks` turns off the first five
together.

- **An opponent's library top** (`OpponentTopWorst`,
  `opp_library_top.go`, #3615 judged38). An ordered placement on top
  of an opponent's library (Portent) priced only the card left on top
  of the bot's own library, so every order tied and "leave the order
  alone" won: Portent left Flaming Tyrannosaurus on heuristic1's
  library over a Mountain. Now the card an answer leaves on top of an
  opponent's library is charged a tenth of its `cardValue` to that
  player, a land read against that player's own lands (worth a draw
  below `LandsWanted`, little after). The "have that player
  shuffle?" that follows is `KeepOrderedTop`'s, next.
  `heuristic-opptopflat`.
- **Look at the top, put back in any order** (`PriceLookAtTop`,
  `look_at_top.go`, #7494). Ponder, Index, Sensei's Divining Top, Spy
  Network and the other `LookAtTop` rows ask a `look_at_top` prompt,
  which no branch priced: every answer tied and "leave the order alone"
  won (29 of 29 in data52's games). Each answer is now priced by the
  card it leaves on top, a tenth of its `drawValue`, as an ordered
  `put_in_library` prices the bot's own top card.
  `heuristic-lookattopflat`.
- **The shuffle after an order** (`KeepOrderedTop`,
  `ordered_top_shuffle.go`, #7410). "You may shuffle" after Ponder,
  Omen or Pondering Mage, and "you may have that player shuffle" after
  Portent or Natural Selection, was taken like any other offer, so the
  order just set was lost. The prompt now carries
  `accept_shuffles_ordered_top`, and the bot compares the card it left on
  top (remembered from the order prompt, where it was shown it) with a
  random card of that library: the mean of the cards already seen out of
  it, shrunk toward `ScryKeep` (`libraryMean`, `Policy.drawValue`'s
  estimate for any seat). Its own top is kept when it is worth at least
  that, an opponent's when it is worth no more than that to them. No
  library card is read. `heuristic-without:KeepOrderedTop`.
- **Untap picks** (`PriceUntapPicks`, `untap_pick.go`). "Untap up to
  five lands" (Peregrine Drake, Frantic Search, Time Spiral, Finale of
  Revelation, Teferi, Hero of Dominaria) is a choose_cards prompt over
  every tapped land at the table, "choose nothing" first. It now
  declares the `untap` destination (`game.ChooseUntap`), and the bot
  names its own lands and none of an opponent's. Before, it untapped
  nothing. `heuristic-nountappicks`. With `UntapForHand`
  (`untap_for_hand.go`, #7634) it names the lands whose colours its hand
  needs, and `aiseat.UntapPricer` puts those first in the enumerator's pool.
- **Piles** (`PricePiles`, `piles.go`). Fact or Fiction's split is a
  reveal_pick with no floor and a ceiling of every card, and the pick
  of a pile is an option_pick whose two options carry the piles. Both
  had no rule: the splitting opponent put nothing in pile 1, and the
  caster took pile 1. Now a pile is worth its cards' `cardValue` plus
  `pileCardBase` each to whoever gets it; the pick takes the pile worth
  most when the cards are the bot's, and the split makes the bigger
  pile as small as it can (or, splitting its own cards for an opponent
  to pick, the smaller as big as it can). Only piles of cards off the
  battlefield are priced; a split of permanents (Do or Die, Liliana of
  the Veil) loses the pile it names and keeps its old answer.
  `heuristic-nopiles`.
- **Sacrifice payoffs** (`PriceSacrificePayoffs`, `sacrifice_payoff.go`,
  #6984). An optional "you may sacrifice X. When you do, <payoff>"
  prompt (an own_permanents pick of zero or one) scored every answer 0,
  so "choose nothing" won: Ziatora, Skyfisher Spider, Chitterspitter and
  Promise of Aclazotz were never taken in 240 games. The trigger row
  declares what one sacrifice buys (`sacrifice_payoff`), and each answer
  is priced as that payoff less the permanent's sacrifice cost
  (`sacrificeCost`): damage equal to the creature's power at its best
  home (an opponent, or a creature or planeswalker it prices), the best
  opposing nonland permanent "destroy" removes, tokens at `TokenWeight`,
  a populate at the best creature token kept, a draw at a card, and an
  anthem counter at a point of power and toughness on each creature of
  its subtype. "Choose nothing" stays 0. `heuristic-nosacrificepayoffs`.
  `PriceNamedSacrificePayoffs` (`named_sacrifice_payoff.go`, #7668) adds
  fixed damage, damage only a creature (Bolg of the North) or only an
  opponent or planeswalker can take, "destroy target creature" (Cavalier
  of Night) and +1/+1 counters on the source (Harvester Troll), and
  leaves a permanent that can't be targeted (hexproof, shroud,
  protection) out of every payoff here.
  `heuristic-without:PriceNamedSacrificePayoffs`.
  Yuma, Proud Protector's "you may sacrifice a land. If you do, draw a
  card" declares `draws: 1`; with `SacrificeSurplusLands` a land given up
  for a payoff costs a surplus land's keep value (`landWantedValue`,
  #6816) once the bot's other mana sources and the lands in its hand
  reach `RampWantCap` and nothing it holds needs more mana, so Yuma trades
  an eighth basic for a card and keeps a land it needs. A land with an
  ability row (a Desert) or one making more than one mana keeps its full
  price.
  Spirit-Sister's Call's "you may sacrifice a permanent that shares a
  card type with the chosen card. If you do, return the chosen card"
  declares `returns_target` (#7470): with `SacrificeReturnsTarget` the
  payoff is the trigger's graveyard target as a permanent on the bot's
  side (a creature's value, as a declared reanimation's pick), read off
  its stack item, so a token goes for Ondu Spiritdancer and a commander
  stays for a 1/1. `heuristic-sisterreturnfree`.
  #7482 declares the earlier payoffs on seven more cards: Ruthless
  Lawbringer's `destroys_nonland` (Skyfisher Spider's text), Heart-Piercer
  Manticore's and Surtland Flinger's `damage_at_power` (the Flinger's
  doubling for a Giant is not counted), and `draws: 1` on Benthic
  Criminologists, Buzzard-Wasp Colony, Swarm Culler and Wilhelt, the
  Rotcleaver.
  Altar of the Wretched asks "you may sacrifice a nontoken creature" as a
  yes/no and then which creature as a plain `sacrifice_choice`, and draws
  and mills as many cards as that creature's power. Its row declares
  `draws_at_power` and `mills_at_power` (#7804). With
  `SacrificePickReadsPayoff` each answer of a `sacrifice_choice` that the
  bot's own triggered row asks adds that row's declared payoff for the
  creature named, and the draw is counted in cards kept under the library
  clock (none, and a loss, when the draw and its mill would empty the
  library). The empty-handed bot gives up a 2-power creature for two cards,
  not its 0-power Francisco for none. Off: `heuristic-without:SacrificePickReadsPayoff`.
- **Free value** (`PriceFreeChoiceValue`, `free_value.go`, #6764).
  Three prompts were answered against the bot. "You may put two +1/+1
  counters on a creature you control" (Agitator Ant, an own_permanents
  pick of zero or one) scored every answer 0, so the bot chose nothing;
  the counters on its own creature are now priced as `engine_yield.go`
  prices a +1/+1 counter. Explore's "put <card> into your graveyard?"
  took every accept; it is now a scry of the revealed card (read from
  the view's reveals, a creature at its mana value in power and
  toughness), so a card worth drawing stays on top. And the card a
  put-back (Brainstorm) leaves on top is priced by `drawValue`, as a
  scry's is, so Ponder goes back over a tenth land.
  `heuristic-nofreechoicevalue`.
- **A reveal that drains** (`TopCardsFeedRevealDrain`,
  `reveal_drain_top.go`, #7953). A triggered row that reveals the top
  card of its controller's library and drains each opponent by its mana
  value declares `reveals_top_drains` (Yuriko, the Tiger's Shadow). When
  a Ninja of the bot's has a live opponent with no creature that could
  block it, a put-back of two or more cards from the hand (Brainstorm) is
  credited the most expensive named card's mana value, at
  `DamageToOpponent` for each live opponent, and the order puts that card
  second, where the reveal takes it after the next draw.
  `heuristic-without:TopCardsFeedRevealDrain`.
- **Rummages** (`PriceRummageDraws`, `rummage.go`, #7074). A discard of
  the bot's own cards is scored by what it keeps, so an optional "you may
  discard two cards. If you do, draw three cards" (Thrilling Discovery)
  always answered nothing. When the prompt names a draw after its
  discard ("discard two cards to draw three?", "discard up to two cards,
  then draw that many"), the answer that discards is credited the cards
  it draws at `Weights.Unknown` each, under the library clock. Two late
  lands go for three cards; a hand of strong cards is kept. A loot that
  draws first names no draw after its discard and is unchanged.
  `heuristic-norummagedraws`.
- **Surveil** (`PriceSurveil`, `surveil.go`). A surveil had no rule and
  kept every card on top. It is priced as a scry into the graveyard.
  `heuristic-nosurveil`.
- **Sacrifices** (`PriceSacrificeLoss`, `sacrifice_loss.go`). An edict's
  pick and a sacrifice_choice read the board value, which discounts a
  tapped or summoning-sick creature for this turn and prices a token
  like a card. A sacrificed permanent is gone for good: it is now
  priced untapped and unsick, a card costs `sacrificeCardCost` more
  than a token, and the bot's own commander adds `CommanderBonus` and
  `CommanderTax` for the recast. Before, the bot gave up a Sai it had
  just cast to keep its Thopter token, and its commander to keep a
  vanilla 3/3. A creature's dies trigger is not on the wire as one, so
  Solemn Simulacrum is still priced as a 2/2 card.
  `heuristic-nosacrificeloss`.
- **Sacrifice picks keep the payoffs** (`SacrificePickPayoffs`,
  `sacrifice_pick.go`, #7241). A sacrifice paid as a cost already
  counted `DeathPayoff` for each `death_payoff` row the bot keeps
  (`sacrificeCost`); an edict's pick and a sacrifice_choice did not, so
  a payoff with a small body went first. The bot's own Fleshbag Marauder
  took Vindictive Vampire over the spent Marauder, whose death the
  Vampire and Syr Konrad would both have paid for. A pick of the bot's
  own creatures is now credited `DeathPayoff` per creature for each row
  that stays. `heuristic-sacpickflat`.
- **Keep picks and engines** (`SacrificeKeepsEngines`,
  `sacrifice_engine.go`, #7401). Promise of Loyalty's "choose a creature
  you control to keep; you sacrifice the rest" is an own_permanents pick,
  which the policy priced as what it gives up, so the bot kept a 1/1 Bird
  token and sacrificed Emeria Angel. A question carrying `KeepPickMarker`
  (" to keep; ": Promise of Loyalty, Cataclysm, Cataclysmic Gearhulk) is
  now priced by the candidates it does not name. A sacrifice of the bot's
  own permanent also costs what its declared anthems give the creatures
  that stay, what its landfall rows pay over the lands it expects, and its
  declared yield, so The Eldest Reborn takes the Thopter token over
  Stridehangar Automaton, which pumps it. `heuristic-sacengineflat`.
- **An edict reads the battlefield** (`SacrificePicksReadBoard`,
  `sacrifice_board.go`, #7615). "Each player sacrifices a creature" is a
  `choose_cards` prompt, and its candidates are bare cards with no ability
  rows, anthems or keyword grants. The pick priced those, so on a real edict
  the two charges above and #7498's were zero: The Eldest Reborn still took
  Stridehangar Automaton, and Plaguecrafter took Omnath, Locus of Rage over
  a commander at 3 loyalty. The pick now prices the battlefield's copy, with
  its landfall payoffs and yield. `heuristic-without:SacrificePicksReadBoard`.
- **A dies trigger that returns a card reads the graveyard**
  (`DeathsReadReturns`, `dies_returns.go`, #7615). Undead Butler's "return
  target creature card from your graveyard to your hand" was credited
  `DeathPayoff` whatever the graveyard held, so the bot gave the Butler to its
  own Plaguecrafter with nothing to return (`judged-bac0c0dc-495-s3`). The row
  now declares `graveyard_return` with `fires: self_dies`, and a death is
  credited with what it would return: a card, or nothing. While such a
  creature stays behind a graveyard with nothing for it, a pick that puts its
  first card there is credited one `DeathPayoff`. Undead Butler, Doombot
  Harbinger, Dutiful Attendant and Sylvan Hierophant declare it.
  `heuristic-without:DeathsReadReturns`.
- **Destroy the rest** (`DestroyRestKeepsBest`, `destroy_rest.go`, #7485).
  Duneblast's "choose up to one creature; destroy the rest" is an
  own_permanents pick of zero or one over every creature on the
  battlefield, and no reader priced it, so "choose nothing" won and the
  caster destroyed its whole board, though the cast was priced as a sweep
  that spares part of it. A creature of the bot's own is now priced at its
  `sacrificeLoss`, an opponent's below nothing, an indestructible one at
  nothing. `heuristic-destroyrestnone`.
- **Each player's keep** (`PriceKeepLegs`, `keep_leg.go`, #7768,
  judged54). The Eternal Wanderer's −4 asks its controller, one player at
  a time, "choose the creature that player keeps": a their_permanents leg
  per opponent and an own_permanents leg for the bot. No reader priced it,
  so the first listed was kept, and seed 7854301 left one opponent Mondrak,
  Glory Dominus and another Purphoros where a 1/1 token was on offer in
  each leg. An opponent's kept creature now costs its board value, and the
  bot's own is worth its `sacrificeLoss`. Benthic Anomaly's copy legs
  (#7700) carry a copy destination and are unchanged.
  `heuristic-without:PriceKeepLegs`
  ([measurement](bot-measurements/7768-the-eternal-wanderers-keep-legs.md)).
- **The legend rule's keep** (`PriceLegendKeep`, `legend_keep.go`,
  #7594). The "keep one" prompt (CR 704.5j) had no reader, so the first
  listed stayed: an Azlask token over Azlask the card, a tapped Omo over
  an untapped one. Keeping one now costs the `sacrificeLoss` of every
  other candidate, so the card stays over a token and the bigger or
  countered copy over the smaller, with a small tiebreak for a copy that
  is untapped and not summoning sick. `heuristic-without:PriceLegendKeep`.
- **Scry by sources** (`ScryBySources`, `scry_value.go`). `cardValue`
  discounts a card by the bot's untapped mana, and a scry mostly comes
  after the bot has tapped its lands, so it bottomed two-mana removal
  and kept every land. A scried or surveilled card is the next draw,
  so `drawValue` reads the bot's mana sources, tapped or not, and wants
  a land while the sources are short of `LandsWanted` or a card in hand
  cannot yet be cast. `heuristic-noscrysources`.
- **A next draw that fits the mana** (`DrawFitsMana`, `draw_fit.go`,
  #7331). `drawValue` still kept three weak draws on top. A land was
  wanted for any card in hand the bot couldn't cast, however far off
  (Ancient Stone Idol's {10} on seven sources), whatever lands it held;
  a card far out of reach kept 0.6 of its board price; and a mana rock
  kept its price on ten sources. Now the lands in hand count toward
  `LandsWanted`, and past it only a hand card within `drawReach` (two)
  mana makes a land or a plain rock wanted. A land or rock the bot
  doesn't want, and a card more than `drawReach` mana away that doesn't
  cycle, are worth a late land (0.3). A split card, an adventure, a
  prototype or a modal card is as far away as its cheapest face; a
  discount the card gives itself isn't on the wire, so it isn't read. A wanted
  rock is worth 1.2, just over an unknown card. Scry, surveil, explore
  and the card left on top of the bot's library all read it.
  `heuristic-drawfitflat`.
- **An instant as the next draw** (`DrawKeepsInstants`, `scry_value.go`,
  #7331). `drawValue` priced a spell by its mana value, so a one-mana
  Swords to Plowshares was worth 0.6, less than an unknown card, and a
  surveil binned it. An instant the bot can cast is now worth at least a
  card (`Weights.Hand`), as a look that puts it into hand already had it
  (`libraryPickValue`). `heuristic-without:DrawKeepsInstants`.
- **A binned creature a free return brings back** (`BinnedCardsReturn`,
  `binned_returns.go`, #7331). A surveil and an explore priced the
  graveyard as the bottom of the library. A creature card they put there
  is now also worth its body on the battlefield, less the best creature
  already there, when a return the bot has will bring it back for no card
  and no mana: a row on its battlefield with `fires: your_end_step` that
  reanimates, within the row's limit (Mirko's `lesser_power`, Meren's
  experience), or the surveilling spell's own next clause
  (`surveils_then_returns_creature`: Charnel Serenade, Concoct). Other
  end-step returns with a limit the wire can't say (Battle of Hoover Dam,
  Celestine) declare nothing yet, and a reanimation spell in hand isn't
  counted: it costs its card. `heuristic-without:BinnedCardsReturn`.
- **A binned card that returns itself** (`BinnedCardReturnsItself`,
  `binned_self_return.go`, #7331). A nonland card that returns itself from
  the graveyard (`self_return`), for mana and life the bot will have, keeps
  `FuelRecast` (0.55) of its worth as the next draw when a surveil puts it
  there, as it does in a discard (`DiscardSeesReturn`). That share stands
  for the cost and the window the return needs. The bot must have the
  amount and the colour in its sources and the lands in its hand, after the
  self-returns already in its graveyard have had their mana. A permanent
  that exiles what would go to its graveyard (`stops_deaths`: Rest in Peace)
  takes the credit away. A card that Mirko would return as well gets the
  larger of the two credits, not both. A surveil's options carry
  `ability_rows` for this; the next draw's own price doesn't read them.
  Explore isn't covered, because its reveal carries no rows, and neither is
  a flashback, whose cost is sent on a hand card only.
  `heuristic-without:BinnedCardReturnsItself`.
- **A tax before the main phase** (`PriceTaxBeforeMain`,
  `tax_before_main.go`). Smothering Tithe asks "pay {2}?" in the bot's
  draw step, before the turn plan that [an opponent's tax against the
  turn plan](#an-opponents-tax-against-the-turn-plan-adr-0136-2026-10-09)
  weighs, so it was always paid. The bot now fills the mana it can
  make, plus a land drop, with the casts in its hand, worth most first,
  with and without the tax, and declines when the casts lost are worth
  more than the decline gives the tax's owner (`giftsValue`).
  `heuristic-notaxbeforemain`.
  With `TaxReadsMainPhase` (#7501, `tax_main_phase.go`) both sides are
  read as the main phase will have them. The tax is paid from the mana
  the bot can make now; the land drop and Carpet of Flowers' mana (the
  most Islands an opponent controls) are added after it. A card is
  credited at the price of its best cast, target and discard included,
  in the best set the turn plan's search finds, so a cast worth nothing
  is no reason to decline; the commander is not counted. An instant, a
  flash card and a cast the view cannot rebuild (modes, an {X}) keep the
  card price. Judged47's `judged-b0b81a40-684-s1` declined a Tithe for a
  Seize the Spoils it then did not cast. Other main-phase mana (Hulking
  Raptor) is not counted: the view does not say when a triggered row
  fires. `heuristic-taxflat`.
- **A discard by sources** (`DiscardBySources`, `card_choices.go`). A
  land the bot might discard (the cleanup discard, a loot) was wanted
  while its untapped mana was short of `LandsWanted`, the same misread
  as the scry's, so tapped out at the end of its turn with 25 lands it
  discarded Swan Song to keep an Island. A land is now wanted by the
  bot's mana sources. `heuristic-nodiscardsources`.

### Attack damage by what it does to the table (#3615, S75)

`Config.ThreatWeightedAttacks` prices an ordinary attack's damage by the
defender's part of the opponents' total threat (`threatDamageScale` in
`table_threat.go`): the number of opponents times the defender's share
of their `Score`, from 0.5 to 1.5. Three level opponents are 1 each. A
point at a leader holding half the threat is worth 1.5 of
`DamageToOpponent`, and a point at a seat with a tenth of it 0.5. Before
it, free damage at the seat with the emptiest board outbid an attack on
the seat running away with the game, and the eventual winner took a
small part of the other seats' damage. An all-in kill and an
unblockable lethal attack are not scaled, and races and attrition plans
keep their own pricing. The reason shows `(threat ×1.50)`.
`heuristic-nothreatdamage` turns it off in the arena; `BaselineConfig`
leaves it off.

### The commander's first cast (#3615, S75)

Every cast of the commander adds `CommanderBonus` (1.50) to its price:
it is the deck's best card and it comes back when it dies. While the
bot's own commander has never been cast,
`Config.CommanderFirstCastBonus` (1.50) is added on top (`fuel.go`,
`firstCommanderCast`, read off the seat's `CommanderCasts`). A recast
pays tax and keeps `CommanderBonus` alone, so the plan's "two spells
over the taxed commander" is unchanged. Before it, the curated decks'
commanders went uncast in a fifth of seat-games and waited a turn or
more in another third, outbid every main phase by a card of the same
cost with a bigger body. `heuristic-nocommanderfirst` turns it off in
the arena; `BaselineConfig` leaves it off.

### A promised gift (#3615, S75)

A gift card (CR 702.174, ADR 0089) is offered once unpromised and once
per opponent who could receive the gift. `Config.PriceGifts`
(`gift_price.go`) charges a promised cast what the gift gives its
recipient, through `giftsValue`, the price `tax.go` puts on what an
opponent's tax gives them. The printed keyword decides the amount:

- a card is a draw (`Hand`);
- Food and a Treasure are a token (`TokenWeight`);
- a Fish or an Octopus is a creature of its size;
- an extra turn is a turn (`Turn`).

`ScoreEval` weighs the strongest opponent twice, so a gift to the leader
costs most, and the threat model breaks ties towards the weakest seat.
Before it, a gift was free: the bot promised every gift whose promised
cast scored no worse (Wear Down's second target), and gave it to the
first opponent listed, whoever was winning. `heuristic-nogiftprice`
turns it off in the arena; `BaselineConfig` leaves it off.

### Choosing a player (#3615, S75)

`Config.PricePlayerChoices` answers a "choose a player / an opponent"
option pick by what the card says the rest of it does to the seat
chosen (`choose_player.go`, the prompt's `control_purpose`, set from
`effects.ChoosePlayer.Purpose`):

- a **harm** (Myrkul's Edict, The Mighty Will Fall, Triarch Stalker's
  menace against the chosen opponent) goes to the opponent the threat
  model reads as closest to winning, and never to the bot;
- a **benefit** (Wishclaw Talisman, the Masteries' "an opponent", the
  Offerings, Stadium Vendors) goes to the bot when the card lets it
  choose itself, otherwise to the opponent furthest from winning.

Before it, every seat scored the same and the bot took the enumerator's
first, the opponent with the most life, whoever was winning. A prompt
with no purpose (an opponent who separates piles), a ballot (`vote.go`)
and a choice made for another player's effect keep their old answers.
`heuristic-noplayerchoices` turns it off in the arena; `BaselineConfig`
leaves it off.

A ballot over players gets the same read with `Config.VotePlayersByThreat`
(`vote_players.go`, #7774). Mob Verdict's hints rate every opponent of
the caster alike, and an opponent's every option except the caster, so
the vote went to the first seat offered. Every bot at the table piled
onto the lowest seat it could, whoever led (seed 7951204 round 11: the
caster voted its damage onto a 32-power board beside a 52-power one).
Now a tie between options leans towards the opponent the threat model
reads as closest to winning. The lean is ranked and stays under half a
hint step, so an opponent still never votes for the caster.
`heuristic-without:VotePlayersByThreat`; `BaselineConfig` leaves it off.

The as-enters form (CR 614.12, `effects.ChoosePlayerAsEnters`) asked
with no purpose until #7471, and its seat list is in life order with the
controller on it, so the bot named itself for Sawhorn Nemesis whenever
it led on life. The five cards whose pool is every player (Sawhorn
Nemesis, Stuffy Doll, Saskia the Unyielding, True-Name Nemesis, Sewer
Nemesis) now ask through `effects.ChoosePlayerAsEntersFor` with
`game.ControlForHarm`, so the same switch prices them.

### Declared answers (ADR 0142)

Every catalog activated row in scope declares what it can do in
response (`activated_abilities[].purpose.answers`,
[ADR 0142](decisions/0142-declared-answers-on-catalog-abilities.md)).
With `PriceAnswers` on (`answers.go`), the bot reads it while anything
is on the stack. With `PriceAnswerOnlyRows` also on (#4318), an
untargeted row that declares only `survive`, `protect`, `prevent`,
`restrict` or `graveyard` is held when the stack is empty. In response it pays for
sacrificing its source even when its benefit has no declared amount.
A draw, pump, target entry or other declared payoff keeps its existing
price, as do fetch lands. This stops Selfless Spirit and Ranger-Captain
of Eos sacrificing themselves in an idle main phase. Proactive uses of
these defensive effects in combat or to stop future spells are not yet
valued. `heuristic-noidleanswers` turns off only this change in the arena;
`BaselineConfig` leaves it off too.

A self pump that only adds toughness and declares only `pump` (Basalt
Gargoyle's "{R}: +0/+1 until end of turn") is held the same way with
`PriceIdlePumps` (#3615, `idle_pump.go`): outside combat, or in combat
with no damage to come, and with nothing on the stack threatening its
source, it is worth `valueInResponse`. In combat before damage, or
against a threat, it keeps its price, and the save below is what the
held mana is for. A pump that adds power or a keyword is an attack and
is not held. `heuristic-noidlepumps` turns it off in the arena.

A creature whose worth is in its abilities rather than its body is
priced with `PriceUtilityBodies` (#3615, `utility_body.go`): casting a
creature with ability rows is worth no less than the same card would be
as a noncreature permanent of its cost and rows
(`utilityPermanentValue`). Priced by its 0/1 body, Blood Artist came to
less than holding the card, and the curated decks never cast it,
Thermo-Alchemist, Master of Etherium, Electrostatic Field or Phyrexian
Metamorph. A vanilla creature, and one whose body is already worth
more, keep their price. `heuristic-noutilitybodies` turns it off in the
arena.

- **Saving a creature.** When an opponent's item on the stack targets
  one of the bot's creatures, or a declared sweep would remove it, an
  untargeted row on that creature is priced by what it saves: the
  creature's value times the chance the bot loses it
  (`RemovalConfidence` for a target, the sweep's share for a sweep).
  - `survive` (regenerate, indestructible, a blink, phasing out, …)
    saves it from anything, a sweep included.
  - `protect` (hexproof, shroud, protection) saves it only from what
    targets it. A declared sweep names no target, so against one (alone
    or beside a targeted item) a `protect` row is not an answer and the
    bot passes. A row that declares both is a `survive` row.
  - `prevent` saves it only when every threat is declared damage that
    can be prevented: a target entry's `damage`, or a damage sweep.
  - `pump` saves it only when its declared `pump` keeps it alive against
    the declared damage and −N/−N. With `PriceRepeatedPumps` on (#2939),
    that may take several activations: the bot finds the fewest that
    cover the damage, counts the pumps it already has on the stack above
    the threat and the ones its mana can still pay for (a row that costs
    anything but mana counts once), and activates when they add up. Each
    activation is priced by what the creature is worth, less a flat
    `ActivateBase` for every activation still to come after it, so a
    pump that takes four is cheaper to start than one that takes two.
    With the switch off, only a pump that one activation completes is
    priced. A plain self pump that adds toughness (Evernight Shade,
    Basalt Gargoyle, Restless Apparition) declares its amounts in the
    catalog; `TestSelfPumpRowsDeclareTheirPump` holds the rest to it.

  Any other row already activated from that creature, above the threats
  on the stack, has answered them, so the bot does not stack a second
  shield.
- **A `value` row waits.** A row declared `value` is priced below a pass
  while anything is on the stack: what it buys is the same once the
  stack resolves. The exception is a row whose cost spends a permanent
  the bot is about to lose (above).
- **Outlets the cost does not name.** A purpose-priced row that
  sacrifices its own source (Sakura-Tribe Elder) pays for the source at
  the dying-anyway price, and so does the creature a `sac_outlet` row
  exiles (The Soul Stone). A self-sacrifice row with no priced purpose
  still keeps its proxy unless it declares only a defensive answer
  under `PriceAnswerOnlyRows`, or, under `ChargeGrantedSacrifice`
  (#7079, `granted_sacrifice.go`), another permanent grants it and its
  source is not a token: Gourmand's Talent's Food row ("{2}, {T},
  Sacrifice this artifact: You gain 3 life.") pays for the Sol Ring it
  is on, so the bot no longer trades Sol Ring or Lightning Greaves for 3
  life, and a Treasure or Food token still cracks it at the flat price.
  Off in `BaselineConfig` and the arena's
  `heuristic-freegrantedsacrifice`. Under `ChargeCreatureSelfSacrifice`
  (#7438, `creature_self_sacrifice.go`) a nontoken creature's own such
  row pays for the creature too, at the dying-anyway price: Whisperwood
  Elemental's "Sacrifice this creature: …" had been taken at the flat
  +0.50 with nothing threatening it, and into a Wrath it dies to it
  still is. Off in `BaselineConfig` and the arena's
  `heuristic-freecreaturesac`. Mind Stone declares its draw amount and
  is priced by that amount less the source it spends. Each clears
  `LeftoverThreshold` when that is all it costs besides mana and taps. So a targeted Elder is sacrificed
  for its land in response, and an untargeted one is not.

Layer A has a matching rule, `value-only`: a window with something on
the stack whose only alternatives to passing are rows declared `value`
(and floating mana) is a pass, with no model call. It escalates whenever
the heuristic might spend a permanent there: a move's source or cost is
a target on the stack or is in combat, a spell on the stack declares a
sweep, or the move is marked `interacts`. The heuristic tier turns the
rule off when its Config has `PriceAnswers` off, so
`heuristic-baseline` plays as before.

A second one, `hold-burn` (#7533), passes a quiet window of another
player's turn whose only alternatives to passing are plain burn instants
from hand (and floating mana). Quiet means an empty stack, no creature in
combat, and not the end step before the bot's own turn. Plain means a
fixed amount of damage to one target, for mana alone. It escalates when
the heuristic might cast: a creature with marked damage, a planeswalker,
an opponent the burn would leave at 10 life or less, more than 5 damage,
or a permanent that pays when a creature enters. The heuristic tier turns
it off when its Config does not hold instant removal or prices burn at a
face above its instant bar (`holdsIdleBurn`, `aiseat/tiers`). The MCP
seat does not absorb it: holding a burn spell is the agent's own choice.

The model tiers' prompt and the MCP seat's move list show a row's
answers after its label, "(answers: protect)".

With `PriceSaveOthers` on (#2939 gap 3), a `survive` or `protect` row
that declares `saves` (Selfless Spirit, Dauntless Escort, Boromir; Ainok
Strike Leader, Bulwark Ox and Dusk Legion Sergeant for part of the
class) is priced by the permanents of the bot's in that class that the
stack would remove: each at the creature's value times the chance it is
lost, halved for a partial class, less the dying-anyway price of the row's
own source when it is sacrificed. Only a spell counts as removal here
(declared damage, a declared sweep, or a spell that targets the
permanent): a targeted ability is not taken for one, since a row that
costs a card should not be spent on a planeswalker's "can't be blocked".
A sacrificed source's ability already above the threats on the stack
counts as having answered them, so a second Spirit is not sacrificed for
the same Wrath. `survive` is still read as saving from every kind of
removal (an exile spell is a false positive), as it is for a single
creature.

With `SurviveSavesByThreat` on (#6789, `survive_save.go`), a `survive`
row on the bot's own creature saves nothing in two cases it used to price
at the whole creature: a keyword counter the creature already has the
keyword for (`redundantKeywordCounter`, CR 122.1b), and a declared sweep
that exiles, sacrifices, bounces or shrinks it (`beyondDestroy`, the rule
`answerSaveOthers` already had). On wide table D (seed 9062, turn 6)
Mondrak, Glory Dominus answered Deadly Rollick with an indestructible
counter for a Cat and a Human, then took a second one for two Myr and 4
life (+2.16, "redundant counter": the save outweighed the penalty), and
was exiled anyway. A targeted removal with no declared damage still saves
the whole creature, so an Albino Troll still regenerates against a Murder
(ADR 0142's labelled position). A targeted spell that declares
`removes_by_exile` does not: Deadly Rollick, Swords to Plowshares, Path to
Exile, Anguished Unmaking, Despark, Utter End, Baleful Mastery, Reality
Shift and Resculpt declare it, and against one the threat is
`beyondDestroy`, for `answerSave`, `answerSaveOthers` and the grant saves
alike. A shield spell whose `survive` needs its gift (`survive_needs_gift`,
Dawn's Truce: indestructible only when the gift was promised) saves from a
wipe only on the cast that promises it; after its own Supreme Verdict the
bot cast Dawn's Truce without the gift and lost Dragonlord Ojutai and
Welcoming Vampire to it (Ds-9060, judged wrong blind). Off
(`BaselineConfig` and the arena's `heuristic-fullsurvive`) each is priced
as before.

**Ninjutsu (#6808, `ninjutsu.go`).** With `PriceNinjutsu` on, a ninjutsu or
commander ninjutsu row (CR 702.49a, 702.49c) is priced by the swap it
makes, in place of the flat `ActivateBase` that no combat window's bar
cleared (dimir-ninjas used none of 222 offers in 40 games). In the
declare-blockers step it is worth the Ninja's body as casting it would be
(`resolvedValueFor`, less the card from hand), its damage over the
returned attacker's at `DamageToOpponent` a point, and one card
(`Weights.Hand`) for each hit trigger it gains over the returned attacker
(`hitTriggers`: the triggered rows of a Ninja with power, none for any
other creature, so Yuriko sent back for a 1/1 Mistblade Shinobi gives up
her reveal), less the returned attacker
(`selfReturnCost`: half of it, all of a token), plus the mana the
ninjutsu cost saves over the Ninja's mana cost and, from the command
zone, the commander tax, at `SpellPerMana` a mana. After combat damage
the hit and the triggers are gone and the Ninja can still be cast in the
main phase, so only the mana saved and the returned attacker count. A
swap that turns a lethal unblocked attack at that player into a
non-lethal one is declined. Off (`BaselineConfig` and the arena's
`heuristic-noninjutsu`) the row keeps `ActivateBase`. Not covered:
another permanent's "whenever a Ninja deals combat damage" trigger.

**Graveyard rows that return their card (#7009, `graveyard_return.go`).**
Encore, unearth and Skeleton Crew's "{5}{B}: Return this card from your
graveyard to the battlefield tapped." declared no purpose and kept the
flat `ActivateBase` (0.50) whatever the creature was; in 228 precon games
none was used (0 of 84 offers). The row now declares `returns_source`
(`effects.Encore` and `effects.Unearth` set it for every encore and
unearth card), and with `PriceGraveyardReturns` on it is priced by the
creature it gets back: `battlefield` as a cast of the card is priced
(`resolvedValueFor`: its summoning-sick body and its enters effect);
`unearth` as a dash or blitz body is (its enters effect and the attack its
haste makes this turn, `hasteAttackValue`); `encore` as one hasty copy per
opponent, each its enters effect plus its attack at that opponent, and the
attacks only while they are still ahead in the bot's own turn. With
`ReturnsPayEnters` (#7150) each creature that enters also pays the bot's own
creature-enter payoffs (`creatureEnterPayoff`): Molten Gatekeeper's unearth is
3 damage to each opponent with Purphoros and Impact Tremors out. No card
leaves the hand; mana and energy are charged as for any activation. Off
(`BaselineConfig` and the arena's `heuristic-flatgraveyard`) the row keeps
`ActivateBase`.

**Monstrosity X, one-shot counter rows and an edict row (#7010, #3615;
`source_counter.go`, `mana_sink.go`, `edict_row.go`).** Two activated rows the precon sweeps found priced at
the flat `ActivateBase` and never used. Hydra Broodmaster's "{X}{X}{G}:
Monstrosity X." declares no counters, since X is announced: with
`PriceMonstrosityX` on it is priced as a declared Monstrosity N is, by the
X counters the move announces (`Weights.Power + Weights.Toughness` each),
and below passing once the creature is monstrous. Its becomes-monstrous
tokens are left out, so the price is a floor. With
`OneShotCountersNotSinks` on, a monstrosity or adapt row is not one of the
mana sinks `SinkManaLast` takes after every cast (`mana_sink.go`): it puts
its counters once, so it competes with the turn's casts on its price.
Taken last, Hydra Broodmaster's X=4 (5.80) lost its main phase to a 1.69
cast, and Zegana, Utopian Speaker's Adapt 4 (5.80) was never used in 4
seat-games. Professor Onyx's "−3: Each
opponent sacrifices a creature with the greatest power among creatures
that player controls." declares nothing (ADR 0142 refuses an answer on a
loyalty row): with `PriceEdictRows` on, an activated row of the bot's own
permanent whose effect, read off its label, is "Each opponent sacrifices a
creature" is priced by `edictValue`, each live opponent's least valuable
creature. Onyx's victim is the greatest power, so that is a floor too.
Off (`BaselineConfig` and the arena's `heuristic-flatprecons3`, all three
switches) the rows keep `ActivateBase` and both counter rows are sinks.

**An activated row's optional sacrifice (#7081, `row_sacrifice_payoff.go`).**
Grist, the Hunger Tide's "−2: You may sacrifice a creature. When you do,
destroy target creature or planeswalker." declares
`SacrificePayoff{DestroysCreatureOrPlaneswalker}`, the field #6984's
triggered rows use (`sacrifice_payoff.go`). With `PriceRowSacrificePayoffs`
on, an activated row of the bot's own that declares one is priced at the
best creature to give up for it, the payoff less that creature's
sacrifice cost, never below nothing (the sacrifice is a "may"), and the
"you may sacrifice" prompt it asks as it resolves is answered the same
way as a triggered row's. Before, the −2 kept `ActivateBase` less two
loyalty (−0.30, 0 of 251 windows in the precons4 sweep), and the prompt
scored "unrecognised choice", so "choose nothing" won. Off
(`BaselineConfig` and the arena's `heuristic-norowsacpayoffs`) both are as
before.

**The prompt after its source has gone (#7771, `left_source_payoff.go`).**
Grist's −2 from 2 loyalty takes Grist to 0 and puts it into the graveyard
(CR 704.5i) before the ability resolves, and the ability resolves anyway
(CR 113.7a). Both sacrifice-payoff readers looked the prompt's source up on
the battlefield, so in data63's seed 7950500 the bot paid the −2 to destroy
Gisela, Blade of Goldnight and then answered "choose nothing". With
`SacrificePayoffReadsLeftSource` on, a prompt whose source has left the
battlefield is read from its last known information (CR 608.2h): the bot's
own graveyard or exile view of the card, whose ability rows keep their
declarations, while an ability the bot controls from that card is on the
stack. Off (`BaselineConfig`, `heuristic-without:SacrificePayoffReadsLeftSource`)
every answer is "unrecognised choice", as before.

**A Ninja waits in hand for ninjutsu (#6879, `ninja_hold.go`).** With
`HoldNinjas` on, the bot does not cast a Ninja in its first main phase
(or beginning of combat) when this turn's attack can bring it in by
ninjutsu for less. Cast precombat, the Ninja is summoning sick and misses
this turn's hit; kept, it can come in through an unblocked attacker for
its ninjutsu cost, and if no attacker gets through the second main phase
still casts it. The cast is held (no candidate and no turn-plan member;
the pass reads `hold for ninjutsu this combat: <cast>`) when the card has
a ninjutsu row cheaper than its mana cost, the bot has the mana for that
row now, and it controls a creature that can attack this turn (untapped,
not summoning sick unless it has haste, no defender) that some live
opponent has no untapped creature able to block (`couldBlock`: flying,
"can't be blocked", landwalk, shadow, or an empty board). The second main
phase is never held. Off (`BaselineConfig` and the arena's
`heuristic-castninjas`) the Ninja is cast whenever it clears the bar, as
before.

With `HoldNinjasPastBlockers` (#7352) the attacker that gets through may
also be one that every untapped creature of some live opponent able to
block it would die blocking alone, without killing it (strike order
read): no block profits the defender. judged34's dimir-ninjas hard-cast
Ingenious Infiltrator for {2}{U}{B} beside Yuriko, Solemn Simulacrum and
Ink-Eyes, where ninjutsu {U}{B} off an unblocked attacker would have left
{1}{U} for Sakashima's Student or Negate. A gang block is not read.
`heuristic-ninjaholdopen` seats the switch off.

With `NinjutsuPassBar` (#6879, `ninjutsu.go`), a ninjutsu in the
declare-blockers step clears `PassThreshold`, not `InstantThreshold`: the
swap is offered once, before combat damage, so the instant bar's premium
for holding mana counted a wait that does not exist (Mistblade Shinobi's
`{U}` swap, about +1, was taken 0 of 77 times on table E). The lower bar
is only for a swap that gains a hit: the Ninja brings more hit triggers
than the attacker it returns, or enters as a copy. A swap of one Ninja's
hit for another's (Yuriko sent back for Mistblade Shinobi) gains only the
mana it saves and keeps the instant bar.

A Ninja that enters as a copy (Sakashima's Student, whose static row reads
"May enter as a copy of another permanent.") is priced as the best
creature on the battlefield it could copy, by `copyTargetValue`'s measure,
and its damage is that creature's power. It is declined when there is
nothing to copy.

Off (`BaselineConfig` and the arena's `heuristic-ninjutsubar`) the swap
keeps the instant bar and the old price.

With `BenefitsNoThreat` on (#6757, `answers.go`), an opponent's spell or
ability aimed at the bot's creature is not presumed removal when its
declared entry for that target is a benefit, until end of turn
(`until_end_of_turn: "benefit"`, a pump or a grant) or lasting
(`lasting: "benefit"`, a counter or a type change, ADR 0126's amendment of
2026-12-18), with no damage, exile or gift beside it. A triggered item's
entry is read off the source's `ability_rows` row whose label is the
stack's label less the card's name. In seed 32022 (`m3c`) Omo, Queen of
Vesuva's everything-counter trigger at Mortivore was read as removal and
answered with a regeneration shield. An item that declares nothing is
still presumed removal. Off (`BaselineConfig` and the arena's
`heuristic-benefitthreats`) every such item is a threat, as before.

With `GoadEndsNoThreat` on (#7535, `goad_ends.go`), an opponent's legacy
"goad — the goad ends" delayed trigger is no threat to the creatures it
lists. It ends nothing (every goad it names ended as the goader's turn
began, `game.StackItem.EndsOnlyExpiredGoads`) and its payload rides as
targets without being one (CR 115.1), as smart auto-pass already reads it
(#7228). The view carries no marker, so the item is a triggered one with
no ability text whose label ends "the goad ends". `targetedByAnOpponent`,
`itemDooms` and `threatsTo` skip it, so a Walking Ballista Agitator Ant
grew no longer fires its last counter as "counters dying anyway". Off
(`BaselineConfig`, `heuristic-without:GoadEndsNoThreat`) it is removal, as
before.

With `PriceBites` on (#6700, `bites.go`), a cast whose target entry
declares a biter (`bites: true`, ADR 0126's amendment of 2026-12-18 for
#6700; Bite Down and every other one-sided bite that declares
`effects.BitePurpose`, #7099) is priced by
the biter's damage. The biter's own pick costs nothing, and the other
pick is priced as damage equal to the biter's power from the biter:
removal if it kills, a chip if it does not, and nothing when the
recipient has protection from the biter (CR 702.16e). In #3615's round 9
the bot cast Bite Down with Elvish Mystic at Aurelia, the Law Above, who
has protection from creatures (`judged-a8d07aa9-807-s2`). Off
(`BaselineConfig` and the arena's `heuristic-nobites`) both picks keep the
removal price. A copied bite's own creature is picked by its power. Not
covered: two-sided fights cast as spells, a bite that grows its creature
first or deals twice its power, and a bite inside a mode, which declare
no biter.

With `DamageFeedsPayoffs` on (#7099, `damaged_payoff.go`), declared damage
that does not kill an opposing creature costs 0.6, one payoff, when that
creature has a row marked `damaged_payoff` (Boros Reckoner, an enrage
creature: its controller is paid whenever it is dealt damage). It covers a
trigger's or a spell's damage, a bite and a fight. Damage that kills, or
that protection prevents, is priced as before. A payoff on another
permanent (Wrathful Raptors) and a copied or divided damage spell are not
read. Off (`BaselineConfig` and the arena's `heuristic-without:DamageFeedsPayoffs`)
such damage is worth nothing.

Not covered: a combat grant (the combat planner's business), a `sac_outlet`
whose sacrifice is chosen at resolution (no catalog row has one), and
spells, which declare no answers yet. A targeted grant on the threatened
creature, row or spell, is priced from its target entry instead (#4312,
`grant_save.go`, above).

### The old prices, kept runnable

Every term above is a `Config` or `Weights` field whose zero value is
the heuristic as it was before S66. `heuristic.BaselineConfig()` zeroes
all of them, and the arena's `heuristic-baseline` contestant plays it.
So two `heuristic` seats against two `heuristic-baseline` seats measure
exactly what S66 changed. `TestBaselineConfigRanksTheSuiteAsBefore`
holds the baseline to the rankings the policy gave every suite position
before S66. The measured effect is in ADR 0126's
[Measurements](decisions/0126-bots-that-play-their-decks.md#measurements).

## How the heuristic plans a turn

[ADR 0136](decisions/0136-planning-the-turns-mana.md) (S67,
[#2458](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2458)). The
prices above are for one move at a time. In its own main phase with an
empty stack, the heuristic also asks what the rest of this turn's mana
buys. So it casts the Signet before the two-drop, and it casts two
spells where one would leave mana unused. This section explains what
you see in its reasons and trace. The rules themselves are in the ADR,
and its [Measurements](decisions/0136-planning-the-turns-mana.md#measurements)
section has the arena numbers.

### When it plans

It plans only in its own first or second main phase, with an empty stack
(§1). A land drop on offer comes first. While a land is the best move,
the bot plays it and plans the rest in the next window. Every other
window is decided one move at a time, as before.

A plan is rebuilt in every window from what the bot can see. After the
Signet resolves, the next window plans again with the Signet on the
battlefield. If a draw finds something better, the new plan uses it.
The bot keeps only two pieces of plan state between windows, both
described below: the plan it chose this phase, for an opponent's tax,
and the instants it held this turn.

### The mana model

The bot counts its own mana from the view (§2, `plan.go`):

- **Its mana:** the floating pool, plus one source for each untapped
  permanent it controls whose repeatable mana ability it can use now.
  A summoning-sick creature without haste is left out, and so is a land
  with no mana ability of its own (a fetchland). Mana that may be spent
  only on some spells (Delighted Halfling's colour, Cavern of Souls'
  chosen type) counts only for the spells its restriction admits, and
  is spent first on them, as auto-pay does (the amendment of
  2026-10-16, `PlanRestrictedMana`).
- **Each spell's cost:** the total mana the cast move charges,
  including X, the commander tax and any cost reduction. The enumerator
  stamps this on the move as `cost.mana`.
- **Mana added during the turn:** a rock, a hasty dork, or a ramp spell
  whose lands enter untapped (`purpose.lands_untapped`) adds its mana
  for the spells after it.
- **Lands a spell untaps** (`PlanLandRefunds`, `plan_land_refunds.go`,
  #6767): Frantic Search's "untap up to three lands"
  (`purpose.refunds_lands`) is mana back for the spells after it. The
  same field covers an enters trigger (Peregrine Drake). Only the bot's
  own lands that are tapped by then count, the ones the plan taps
  included, at one mana each of what they make. When more are tapped
  than may untap, a colour counts only as often as the worst choice
  leaves it. `ManaKeep` keeps rocks and mana creatures out of such a
  spell's payment when lands can pay it, since a rock would stay tapped;
  when they cannot, the plan takes the rocks to have paid first. A set
  of casts payable without the untap is planned as before; in one only
  the untap pays for, the spell goes as late as the set can be paid.
  `BaselineConfig()` turns it off, and `heuristic-nolandrefunds` seats
  today's heuristic without it.
  With `PlanOneShotRefunds` (`plan_oneshot_refunds.go`, #7628), when no
  other mana pays for the set, a Treasure or other one-shot source may
  pay for such a spell, cast first, if the lands sure to come back are at
  least its whole cost
  ([the measurement](bot-measurements/7628-a-treasure-starts-a-land-refund.md)).
- **Treasures a permanent makes as it enters** (`PlanEnterTreasures`,
  `plan_treasures.go`, #7871): Prosperous Innkeeper's Treasure
  (`ability_rows[i].enters_treasures`) is one mana of any colour for the
  casts after it. With six lands the bot casts the Innkeeper, then
  Twinblade Assassins for {3}{B}{G}. It is counted only for a set nothing
  else pays for. In such a set the Innkeeper goes as late as the set can
  still be paid, and never ahead of a sweep. The server declares only
  Treasures the row is sure to make untapped, and none is counted while a
  permanent makes the bot's artifacts enter tapped (`taps_artifacts`:
  Kismet, Root Maze). Torpor Orb and Null Rod are not read. A Treasure
  already on the battlefield still counts for nothing in the plan, beyond
  `PlanOneShotRefunds`
  ([the measurement](bot-measurements/7871-a-treasure-made-on-entry-pays-for-the-next-cast.md)).
- **Filter lands:** a filter land such as Flooded Grove counts as a
  filter, paid with one of the colours its cost names. When nothing can
  pay that cost, it counts as its plain {C} ability.
- **Triggered mana (off by default):** with `PlanTriggerMana` a source
  also makes the mana its row's `trigger_adds` names
  ([protocol.md](protocol.md)): what triggered mana abilities add when
  it is tapped, judged by the auto-tap planner's own judge, so a Swamp
  under Crypt Ghast counts as {B}{B}. Without it the model reads only
  `produced`, which CR 106.7 keeps that mana out of, and under-plans a
  turn with two spells; the bot still casts them one at a time, because
  the engine's payer counts the trigger mana ([ADR 0074](decisions/0074-triggered-mana-abilities.md)'s
  amendment of 2026-10-30). Two rows of one land whose trigger mana
  differs are not merged, since a tap makes one row's mana and its
  trigger's, never a mix. The field is left out where the extra mana
  depends on the colour picked (Mirari's Wake on a dual land), so such a
  land counts as its own mana. The switch ships off until the arena shows
  it helps ([the measurement](bot-measurements/4770-triggered-mana-in-the-turn-plan.md));
  `heuristic-triggermana` seats it on.

The bot pays in the same order as the engine's auto-tapper: painless
sources before painful ones, then the source with the fewest colours.
Where the auto-tapper could break a tie either way, the model assumes
the worse case. The model is advisory. When it is wrong, the next spell
is not offered in the next window, the bot plans again, and the worst
case is a one-spell turn. The arena counts these windows as plan
misses ([Reading the report](#reading-the-report)).

The bot never pays on paper. Every cast and activation it is offered
is strict and auto-tapped, so it never uses Cast anyway, never has a
payment waived, and never meets the "what did you pay?" question a
human player is asked when a waived payment is read by something on
the table ([#3855](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3855),
pinned by `legal`'s `TestBotMovesNeverWaiveAPaymentSomethingReads`).

### Which sets it compares

A plan holds only casts whose sole costs are mana and the card itself
(§1). A cast with a sacrifice, a discard or another extra cost still
competes, but on its own. One exception is a land swap that nets a land
(Harrow), described under held instants below. Each card contributes at
most one of its cast moves. The candidates are the `PlanMaxCards` (10)
cards whose best single cast is priced highest, so the bot searches at
most 1,024 sets. It skips any set its mana cannot pay for.

A set is worth the sum of its spells' prices, with the ramp premium
shared (§3). Two rocks cast in one turn do not each claim the whole
mana deficit. The bot takes the most valuable set it can pay for, and a
smaller set wins a tie. It follows the plan only when the plan has two
or more spells, is worth more than the best single move, and clears the
window's bar (`PassThreshold`, or `LeftoverThreshold` in a leftover
window). Otherwise it makes the single move it would have made anyway.

The commander tax is part of the cast's mana (§6). So a commander
recast for {2} or {4} more competes with whatever else that mana could
buy. In the review game that showed the problem, Oracle of Mul Daya and
Harmonize beat recasting Tatyova with tax at 8 and at 9 mana.

### The order: rocks first, then draws, then the rest

The plan decides which spells to cast. The order decides which one to
cast now (§4):

1. **Mana first:** a rock, a hasty dork, or a ramp spell whose lands
   enter untapped, so its mana is there for the rest. A permanent that
   grants extra land drops (Oracle of Mul Daya, Exploration) counts as
   mana here, so a land that a later draw finds can still be played.
   Among these, the cheapest goes first.
2. **Then draws and tutors, cheapest first.** The card drawn is in hand
   when the next window plans the rest, so it can still change the
   plan. This is "draw before deploying": with five Swamps, Night's
   Whisper and Bastion of Remembrance, the bot casts Night's Whisper
   first.
3. **Then the rest, highest value first.**

The order does not change any price. A board wipe the plan casts goes
before the other spells, because its price assumes the board as it is
now.

**A cast payoff goes before the spells it pays on** (#7622, #7654,
`Config.PlanCastPayoffsFirst`, on). `plan_cast_payoff.go` gives it the
earlier place: Guttersnipe before Faithless Looting, which would otherwise
set off nothing (`judged-0cb874c7-1535-s2`). When the plan's worst-case
payment refuses that order, `plan_payoff_payment.go` tries it once more with
the later spells' colours set aside first, as `KeepManaSources` keeps them.
The set and its value stay the same. That second try is skipped for a plan
with a sweep, or with a spell that untaps lands.

**Arcane Bombardment's free copy is priced into the cast that sets it
off** (#7895, `Config.PriceGraveyardCopyCasts`, on,
`graveyard_copy_payoff.go`, judged60). Its trigger declares
`cast_payoff: {spells: instant_or_sorcery, first_each_turn, graveyard_copy}`.
The turn's first instant or sorcery adds the mean free-cast price
(`castFromGraveyardValue`) of the instant and sorcery cards in the bot's
graveyard, since the pick is random. The cards exiled with Bombardment on
earlier turns are copied as well but left out, so that is a floor. A payoff
whose source the log shows triggering this turn, or with an instant or
sorcery of the bot's already cast this turn, adds nothing. In
`judged-de7e1a83-1994-s3` the bot was at 9 life with Bombardment out and
six instants and sorceries in its graveyard, Chain Reaction among them, and
it never cast the Ponder in its hand. `heuristic-without:PriceGraveyardCopyCasts`
turns it off; `BaselineConfig` leaves it off.

**A draw for the land drop goes before a cast it can pay for** (#7654,
`Config.DrawForLandFirst`, on, `draw_for_land.go`). With a land drop left
and no land in hand, the bot may have a draw spell and another cast that
its mana can't pay for together. The draw goes first when a land it finds
would pay for the cast and the draw's price, plus the chance of that land
times the cast's price, beats the cast alone. The library is hidden, so
each card drawn is taken as a land 36% of the time, and three quarters of
those as untapped when the cast needs the land's own mana and not only
the board's landfall mana. Night's Whisper now goes before Bristly Bill,
Spine Sower with three lands open and Nissa, Resurgent Animist out
(`judged-2feafcdf-1095-s1`). A cast that makes mana, finds lands or draws
keeps its place, and a draw that also discards is not used.

`BaselineConfig()` turns both off.

### A wipe in the plan (#6710, S75)

With `Config.PlanKeepsSweeps` (on, `plan_sweep.go`) the plan keeps a
declared sweep whole, in two ways:

- **Order.** A permanent that the plan's sweep would remove from the
  bot's own board, and that makes no mana, goes after the sweep, even
  when its entry draws. Before this, Mulldrifter counted as a draw and
  was cast first, and then the bot's own Damnation killed it (lost game
  A 5015, #3615 round 9).
- **No deferral.** The two-turn comparison
  ([below](#a-rock-now-or-the-spell-now-two-turns)) leaves alone a line
  that casts a sweep. A wipe is priced by the board as it stands, and
  next turn's board will already have attacked. "Solemn Simulacrum now,
  Syr Konrad next turn" had outscored Damnation against six Goblins and
  Purphoros (lost game A 5020).

`BaselineConfig()` turns it off. `heuristic-nosweepplan` seats today's
heuristic without it. The measurement is in
[the measurement](bot-measurements/6710-a-wipe-in-the-plan.md).

**A ramp body after the sweep (#6722).** The order above left a body
that adds mana in its place, since the sweep might need that mana. With
`Config.PlanSweepsPaidFirst` (on) that holds only when the mana on hand
cannot pay every sweep in the window by itself. Kynaios and Tiro of
Meletis reads as ramp (its end-step land), so the plan cast it before
Blasphemous Act and the Act then killed it (`judged-f855b256-1803-s3`,
from #3615's round-9 lost games). `heuristic-rampbeforesweep` seats today's
heuristic without the switch; the measurement is in
[the measurement](bot-measurements/6722-the-wipe-that-saves-it.md).

### Two spells over one

Because the plan compares sets, two cheaper spells beat one expensive
spell when together they are worth more for the same mana. The ADR's
[worked table](decisions/0136-planning-the-turns-mana.md#worked-the-evidence-windows-under-the-plan)
shows this on the review game's turns. For example, Arcane Signet then
Ornithopter of Paradise beats Ornithopter alone on three lands, and
Oracle of Mul Daya plus Harmonize beats a taxed Tatyova.

### A rock now or the spell now: two turns

Sometimes this turn's mana pays for a rock or for the spell the plan
wants, but not both. Arcane Signet (+0.80) against a two-drop (+1.59)
on two lands is the usual case. When the mana deficit is open, the bot
then compares two lines over this turn and the next
([amendment of 2026-10-09](decisions/0136-planning-the-turns-mana.md#amendment-2026-10-09-a-rock-against-a-spell-over-two-turns)):

- the rock now, then the best set next turn's mana buys with the rock on
  the battlefield;
- the spell now, then the best set next turn's mana buys without the
  rock.

Next turn counts at `PlanNextTurnDiscount` (0.75) of this turn. Next
turn's mana is every mana source the bot controls, plus one land if it
holds one, plus whatever this turn's casts leave behind. If both lines
cast the same cards over the two turns, the spell goes first. The rock
goes first only when its mana lets next turn buy more, such as a
four-drop a turn early. Only the bot's hand, command zone and its mana
are read. Nothing about the opponents is simulated.

### An idle rock late in the turn

A rock cast with no deficit open is priced below zero (−0.20 for a
Signet; see [Mana sources](#mana-sources)). In the turn's last
main-phase window, a rock with no deficit open is priced at
`LeftoverThreshold` instead. It is cast when no other move is priced
above that bar, so its mana is not wasted
([ADR 0126 §2's amendment of 2026-10-09](decisions/0126-bots-that-play-their-decks.md#amendment-2026-10-09-an-idle-late-rock)).
This is a price, not part of the plan, so `heuristic-noplan` uses it as
well.

### Opponents' taxes

An opponent's Rhystic Study or Smothering Tithe can ask the bot to pay
between two spells of its plan. When paying would leave the next spell
unaffordable, the bot weighs the tax against that spell. See
[An opponent's tax against the turn plan](#an-opponents-tax-against-the-turn-plan-adr-0136-2026-10-09)
above, and the ADR's
[amendment](decisions/0136-planning-the-turns-mana.md#amendment-2026-10-09-an-opponents-tax-against-the-plan).
To do this, the policy remembers the plan it chose until the phase
ends.

### Held ramp and draw instants

An instant-speed ramp or draw spell in the plan, such as Harrow, an
instant cantrip or an instant tutor, is held for the end step before
the bot's turn (§5 and the
[held-instants amendment](decisions/0136-planning-the-turns-mana.md#amendment-2026-10-09-held-instants)).
It is cast now instead only in two cases:

- a later spell in the plan needs its mana; or
- it draws, and there is mana left after it to cast what it finds.

A held spell keeps its mana set aside, and no other spell in the plan
may spend it. When every spell left in the plan is held, the bot passes.
ADR 0126 §5's end-step window then casts the held spell
([The two leftover windows](#the-two-leftover-windows)). Removal, burn
and flash creatures are never held by the plan. Instant creature removal
has its own hold since #6596 ([Instant removal waits for an opponent's
turn](#instant-removal-waits-for-an-opponents-turn-6596-s75)): while it
applies, the removal is no plan member at all.

The policy remembers the cards a plan held until the turn ends. In a
later main-phase window, a lone instant that a plan held earlier this
turn is held again. Any other lone instant is cast as before. A Harrow
alone in the first main phase, with no plan made that turn, is cast.

Harrow is a plan member even though it sacrifices a land, because the
lands it puts onto the battlefield more than replace it. The plan
counts its lands net of the one it sacrifices.

In practice the end-step cast is rare. Most Harrows go into a
first-main-phase plan, because the spell after Harrow uses Harrow's
lands. The ADR's PR 5 measurements give the breakdown.

### Instant removal waits for an opponent's turn (#6596, S75)

In 30 all-heuristic games on the curated tables the bot cast 87 of its
157 instant creature-removal spells in its own first main phase with an
empty stack, and only 18 on an opponent's turn: Cyclonic Rift, Chaos
Warp and Swords to Plowshares at whatever priced highest, mostly with no
attack after them. With `Config.HoldInstantRemoval` (on), an instant
whose every pick is an opposing creature it removes (its statement
declares `remove`, or its entry deals damage or exiles) waits, and the
bot passes when nothing else clears the bar, with the reason `hold for
an opponent's turn: <move> (+x.xx)`. It is cast when one of these holds
(`hold_removal.go`):

- the window is the end step before the bot's turn, where the mana
  untaps next (ADR 0126 §5's leftover window);
- a pick attacks the bot or one of its permanents, or blocks;
- an opponent's spell or ability is on the stack (the bot's own trigger
  is no reason; since #6691, only an item that targets the pick, see
  [Held removal and the stack](#held-removal-and-the-stack-6691-s75));
- it is the bot's own turn before its attack, and removing the pick
  opens that attack: the swing `cant_block.go` prices (`swingAt`, plus
  `LethalBonus` when it turns into a kill) gains more than
  `PassThreshold` at the pick's controller. Since #6767
  (`Config.OpensAttackOnEmptyStack`, on) only with the stack empty: with
  anything on it, the bot's own spell included, priority comes back in
  the same main phase once it resolves (CR 117.3b, CR 500.2), and the
  attack is weighed on the board it leaves. judged17's
  `judged-4871e3e6-1443-s2` cast Abrade at a 3/3 Cazur in response to the
  bot's own Chaos Warp on Baneslayer Angel; the judge let the Warp
  resolve and kept Abrade. `heuristic-opensonstack` turns it off; the
  measurement is in
  [the measurement](bot-measurements/6767-an-opened-attack-waits-for-the-stack.md).

A held cast is neither the window's best move nor a member of the turn
plan, so the mana goes to what the bot develops and the card waits with
whatever is left. The bot's upkeep and draw step keep `WaitForMain`. A
flash creature, a sweep, burn at a face and removal at a noncreature
permanent are not held. `BaselineConfig()` turns it off;
`heuristic-noholdremoval` seats today's heuristic without it. This
narrows the [held-instants
amendment](decisions/0136-planning-the-turns-mana.md#amendment-2026-10-09-held-instants)'s
"removal is cast as a member like any other" for this one case, as
#6596 asked. The measurement is in
[the measurement](bot-measurements/6596-instant-speed-interaction.md).

With `Config.ReleaseBeforeCleanup` (`cleanup_release.go`, #6969), in the
bot's own end step with an empty stack and more cards in hand than its
maximum hand size, a held instant (removal or a flash creature) that the
cleanup's discard would take, by the same `discardKeepPrice` order the
discard uses, is not held and clears `LeftoverThreshold`: the card is
spent either way. A draw instant is not released, since it puts as many
cards back. Before, Infernal Grasp was held at Goldspan Dragon (+9.08)
through the end step and then discarded. `heuristic-holdthroughcleanup`
turns it off; `BaselineConfig` leaves it off.

With `Config.CleanupKeepsAnswer` (`cleanup_keeps_answer.go`, #7608), when
the hand is exactly one card over and the next cheapest card is no instant
answer and keeps for less than `InstantThreshold`, instant removal of an opposing permanent is held after
all and the cleanup discards that other card. The mana stays open through
the opponents' turns, so waiting costs that card and nothing else. The bot
remembers the held card for this turn's discard, which prices it at
`InstantThreshold` or more. Before, Swords to Plowshares went at a
summoning-sick Noxious Gearhulk to save a Fumigate the bot did not want to
cast. `heuristic-without:CleanupKeepsAnswer` turns it off; so does
`BaselineConfig`.

With `Config.ActBeforeLockedTurn` (`locked_turn.go`, #6696) removal is
not held for a turn the bot can't cast in. "Your opponents can't cast
spells during your turn" (Dragonlord Dromoka, Grand Abolisher, Voice of
Victory) is marked on its ability row as `locks_opponents_on_your_turn`.
When an opponent has one, and its next all-in swing kills the bot through
the bot's blockers with a creature and falls short without it, instant
removal at that creature is cast in any window, and its removal is priced
at `LethalClockFloor` or more, as a lethal commander's is. Removal that
leaves the swing lethal, or at that seat's other creatures, is held as
before. `heuristic-without:ActBeforeLockedTurn` turns it off; `BaselineConfig` leaves
it off. The measurement is in
[bot-testing.md](bot-testing.md#removal-before-a-turn-the-bot-cant-cast-in-6696).

With `Config.HoldKeepsColours` (`hold_keeps_colours.go`, #7061), the
check that this turn's line leaves a held card payable is read the way
the cast is paid: when the worst-case walk refuses it, the held card's
coloured symbols are set aside first (`KeepManaSources` locks them, and
the auto-tapper keeps colours the hand asks for), the line is paid from
the rest with each rock's mana added as it resolves, and the held card's
generic mana is paid last. And when a hold passes the turn's last main
phase with more cards in hand than the maximum hand size, a late mana
rock the cleanup would discard is cast first if the untapped mana less
its cost, plus what it makes at once, still pays the dearest held card
and holdUp's reserve. Before, Sol Ring was held in hand beside Mortify
and Thought Vessel beside Archivist of Oghma, and the cleanup discarded
each. `heuristic-holdspendscolours` turns it off; `BaselineConfig`
leaves it off.

`Config.RockBeforeAnyHold` drops the cleanup condition for a pass a
hold rewrite made (`hold up: …`, `plan: held …`, `hold for an
opponent's turn: …`), in either main phase: a late rock whose own mana
keeps the held card payable costs the hold nothing and makes mana from
the next turn on. judged17's `judged-306ddbea-988-s0` passed with
Ulamog's Nullifier held and Talisman of Indulgence in a hand under its
maximum size; the Talisman costs two and adds one back, and the six
sources left still pay the Nullifier. `heuristic-rockwaitsforhold`
turns it off; `BaselineConfig` leaves it off.

`Config.RockKeepsHoldColours` (data25, #3615 round 11) makes that check
read colours for a rock the cleanup would not discard. The count alone
cast Azorius Signet in place of the pass that held Go for the Throat on
Swamp, Mountain and Tropical Island (52106 B, turn 4): three lands less
two plus the Signet's net one is two, but the land left either feeds
the Signet for {W}{U} or makes its own one mana, so {1}{B} is never
there. With the switch on the rock is paid from the untapped mana, its
own mana is added as the plan adds it (a Signet's {1} input included),
and every held card payable before must still be payable
(`rock_hold_colours.go`). A rock the cleanup would discard keeps the
count, since it is spent either way. `heuristic-rockholdcount` turns it
off; `BaselineConfig` leaves it off.

### Burn at a duel opponent's face waits for reach (#7186, S75)

In 120 Standard 1v1 games (the two curated Standard decks, 20 life) the
bot sent Burst Lightning at the opponent's face 48 times, 39 of them at
18–20 life and 45 on turns 1–3: over casting its own Fanatical
Firebrand with its one Mountain, over killing a Llanowar Elves, and over
the opposing one-drop the hold above kept back (the face was within
`HeldPickMargin` of it). An undeclared face pick is priced
`DamageToPlayer` (1.20) however far the opponent is from dead. With
`Config.DuelFaceBurnReach` (on, `duel_burn.go`), when one opponent is
left, a cast of a spell that could hit a creature (`target_mode` "any")
whose every pick is that opponent's face keeps none of its picks' price
while the opponent stays out of reach: above `DangerLife`, and above the
combat power of the bot's creatures once the burn's declared damage is
dealt. So the card waits for a creature or for reach, and the mana goes
to what the bot develops. A player-only spell (Boltwave), a trigger's or
an activation's pick, an X spell, and every table with two or more
opponents left are priced as before. `BaselineConfig()` turns it off;
`heuristic-earlyfaceburn` seats today's heuristic without it. The
measurement is in
[the measurement](bot-measurements/7186-burn-at-a-duel-opponents-face.md).

### Held removal and the attack it opens (#6719, S75)

Held instant removal (#6596) was released in the bot's own main phase
whenever the attack its pick opened gained more than `PassThreshold`
(0.25). In #3615 round 9 two 1/1 Pests into a seat on 47 (0.60) released
Cyclonic Rift at Lyra Dawnbringer, and a 2/2 commander into a seat on 41
released it at a Benevolent Hydra in answer to the bot's own Vandalblast;
the blind judge kept the Rift both times. `Config.HoldOpensAttackMin`
(1.50: five damage at `DamageToOpponent`, and any kill through
`LethalBonus`) is now that bar (`hold_removal.go`). `BaselineConfig()`
turns it off; `heuristic-chipopenings` seats today's heuristic without
it.

### Held removal and the stack (#6691, S75)

The hold above released the removal for anything of an opponent's on the
stack. Killing a creature does not counter a spell or an ability already on
the stack (CR 113.7a), and in 48 decision-logged games most of those casts
answered nothing there: Go for the Throat in response to a fetch land's
search, Swords to Plowshares at Mulldrifter in response to its own draw
trigger, Chaos Warp at Emeria Angel in response to Dragonlord Atarka's cast,
which left nothing for the Atarka. With `Config.HoldRemovalThroughStack`
(on, `stack_hold.go`) an opponent's item releases it only when the item
targets one of the removal's picks (an Aura, a pump or a protection spell
on it, a fight, or an equip that `Config.HoldThroughEquip`, #6719, does not
leave out), since removing the pick then leaves the
item without its target. Every other release is #6596's. An opponent's
creature spell is a reason to wait: it may be the better target once it
resolves. `BaselineConfig()` turns it off; `heuristic-removalonstack` seats
today's heuristic without it. The measurement is in
[the measurement](bot-measurements/6691-held-removal-and-the-stack.md).

### One removal card, its best pick held (#6767, S75)

The hold rules decide pick by pick, so one card could be held at its best
pick and cast now at a weaker one: a noncreature permanent, which no hold
covers, or a creature whose removal opens an attack. The bot then spent
Path to Exile at Gray Merchant (1.77) with Hydroid Krasis on offer (10.75),
and Utter End at Sol Ring (3.60) over Woe Strider (9.16). With
`Config.KeepBestPick` (on, `held_pick.go`), when the window's decision (the
single move, or the plan's first) casts a card at a pick priced more than
`HeldPickMargin` (1.0) below the card's best held pick, it casts the card
at that pick instead. The card is spent now either way. Holding it for the
better pick instead was measured first and lost games: a held answer often
never fires (#6770). A pick in combat against the bot was left alone:
removing an attacker now saves this combat's damage, which its price does
not count. `BaselineConfig()` turns it off; `heuristic-nobestpick` seats
today's heuristic without it.

That left the same split on the opponents' turns, where the hold releases
an attacker: #3615's judged16 round found 63 windows in 52 games, nearly
all in an opponent's declare-attackers step (Deadly Rollick at a 1/1 Plant
at +2.68 with Avenger of Zendikar at home at +51.50; Swords to Plowshares
at a 2/4 at +4.52 over a 12/12 Ghalta at +18.19). With
`Config.BestPickInCombat` (on, `held_pick.go`'s `attackerSaved`), a pick
attacking the bot is weighed too: its price plus what its combat damage
costs the bot (the life curve at everything attacking the bot, or its
commander-damage track when that costs more). The card moves to its best
held pick only when that pick is worth more than `HeldPickMargin` above
that sum and at least `InCombatPickRatio` (2) times it. A lethal attack and
a blocker are answered as before. An attacker at the bot's planeswalker is
weighed the same way with `Config.BestPickAtWalkers` (on,
`walkerAttackerSaved`), its price plus the planeswalker it would kill or the
share of loyalty it would take, unless it is already blocked: bot60 cast
Pongify at Yuma (+3.12), attacking a Jace on 2, with Avenger of Zendikar held
(+81.61). `heuristic-attackerpick` turns it off. Position:
`held-pick-7902cea1-883-s0`. The measurement is in
[the measurement](bot-measurements/3615-lost-games-on-the-standard-tables.md).

A blocker was still answered whatever it cost: judged16's `99f7bbe5-587`
(table T3, seed 81307) cast Mortify at a 0/2 Ornithopter blocking the bot's
Dragon (+2.52) in its own declare blockers step, with Lyra Dawnbringer held
(+12.58). Removing a blocker leaves the attacker blocked (CR 509.1h), so it
saves only what the blocker would do. With `Config.BestPickBlockers` (on,
`held_pick.go`'s `blockerSaved`), a pick blocking one of the bot's
attackers is priced with what removing it saves: each attacker its
blockers kill with it and not without it, at that attacker's body, and the
damage a trampler it blocks would put through in its place (all of it when
it blocks alone, CR 702.19e). The same margin and ratio as an attacker's
then decide. A trampler's blocker whose removal lets lethal damage through
is answered as before. A 0/2 blocker the attacker kills is already priced
at nothing by `PriceCombatDoom` above, so this decides a blocker that
survives the combat (a 0/5 Wall). `heuristic-blockerpick` turns it off. The
measurement is in
[the measurement](bot-measurements/6767-a-blockers-release-weighed-against-the-cards-best-pick.md).

### Removal priced by the threat to the bot (#6719, #6660, S75)

A removal pick is priced at the permanent it takes, times
`RemovalConfidence`, times `LeaderBoost` (1.5) when the pick's controller
leads. That leader was `Weights.Threat`'s, the seat to point damage at,
which counts the life a seat has lost, so a hurt seat's small board could
outrank the engine of the seat that goes on to win (#6719, 14 decisive
lost games in each of rounds 9 and 11). And #2679's cap priced an opposing
commander at its tax and one turn of its body even when its next hit was
the bot's 21st point of commander damage (#6660). With
`Config.RemovalByThreat` (on, `removal_threat.go`):

- `LeaderBoost` on a removal pick goes to the table threat model's leader
  (`table_threat.go`): the opponent closest to winning, by its board, its
  hand, the power and evasion it swings with and the commander damage it
  has dealt. `Weights.Threat` still picks where damage goes.
- An opposing commander whose next hit kills the bot by commander damage
  (what it has dealt the bot plus its combat power reaching the table's
  limit, 21 by CR 903.10a, checked by CR 704.6c) loses the cap and is
  worth at least `LethalClockFloor` (10, about Sheoldred).

`BaselineConfig()` turns it off; `heuristic-noremovalthreat` seats today's
heuristic without it. The measurement is in
[the measurement](bot-measurements/6719-removal-priced-by-the-threat-to-the-bot.md).

**The commander that makes its seat's swing lethal (#6660).** With
`Config.CommanderSwingLethal` (on) an opposing commander also loses the
cap, and is worth at least `LethalClockFloor`, when its controller's next
all-in swing at the bot kills it by life with the commander and not
without (`commanderMakesSwingLethal`). The swing is every creature that
seat controls (no defender) against every creature the bot controls as a
blocker, through `crackBackPower`, plus the seat's declared "whenever you
attack" creature tokens as 1/1s (`attackTokensOf`, #6723's seam read from
the other side; the commander's own leave with her). In
`judged-c3ad5edc-1189-s2` the bot, on 32 with three blockers, cast
Verdurous Gearhulk while the last opponent's 19/4 Adeline stood beside
fifteen Humans: 29 goes through without her, 32 with her and her Human,
so Bite Down kills her now. The margin there is the one token, and the
pin also kills her. `BaselineConfig()` turns it off;
`heuristic-noswinglethal` seats today's heuristic without it.

**The commander her seat grows into lethal (#7546).** With
`Config.CommanderReadsTeamGrowth` (on, `team_growth_lethal.go`) the
"next hit is lethal" read adds, to an opposing commander's power, the
best growth its controller's own activated team rows can pay for on its
next turn: a declared `team_counters` (narrowed by `team_subtype`) or a
`team_pump`'s power (narrowed by its subtype and minimum-power fields; a
per-creature pump is left out), times how many times the seat's mana
sources, tapped or not, pay the row's mana. A row that taps or
sacrifices its source counts once, and a row with X or no mana is left
out. Other costs aren't on the wire (Olivia's two Treasures), so the
count errs toward lethal, as `crackBackPower` does. In deal 7605006
Olivia, Opulent Outlaw had dealt heuristic0 10 commander damage as a 7/7
flier beside five Treasures. Three activations made her 13/13 and killed
the bot from 22 life, while its removal went elsewhere.
`BaselineConfig()` turns it off; `heuristic-noteamgrowth` seats today's
heuristic without it.

**A runaway leader (#7213).** `LeaderBoost` was all or nothing: 1.5
for a leader 3% ahead and the same 1.5 for golgari-reanimator at 103
against the other seat's 28 (`882969c9-2515`, 190605 W1 T13), whose
Sheoldred stayed while Generous Gift went at a Nighthawk. With
`Config.GradeLeaderBoost` (on, `gradedLeaderBoost`) the leader's removal
boost follows its Score over the second opponent's: from
`LeaderRunawayRatio` (2) it climbs to `LeaderBoostMax` (2), reached at
twice that ratio; below it the leader keeps 1.5, and a duel keeps 1.5.
`LeaderTieRatio` would also take the boost toward 1 for a near-tied
leader; it ships at 1 (off), because it lost
`judged-7ddfb4db-1436-s1` (Kaervek's 3 at Veyran, whose seat leads by
1%). `BaselineConfig()` turns it off; `heuristic-flatleaderboost` seats
today's heuristic without it.

**A lord's anthem (#7214).** A lord's static anthem was a label, so
removal priced Chief of the Foundry as its 2/3 body and each Thopter it
pumps at 2/2, and Lightning Bolt went at a Thopter. The view now lists
each declared anthem with the creatures it reaches (`CardView.anthems`,
[ADR 0242](decisions/0242-what-a-lords-anthem-reaches.md)). With
`Config.PriceLordAnthems` (on, `lord_anthem.go`) removal at an opposing
permanent adds what each creature its anthems reach, other than itself,
loses: its value less its value without the pump, or all of it when the
pump keeps it alive, in both the removal price and a declared damage
pick's kill (Lightning Bolt). A creature of the bot's own under the anthem
counts against. `BaselineConfig()` turns it off; `heuristic-nolordanthems` seats
today's heuristic without it.

**The near-tie half, and Kaervek's damage (#7213).** That loss was not
the boost's: Kaervek the Merciless's trigger declared no damage, so its
pick took the generic target price, which prices every creature as
removed. Orzhov Advokist's 3 was worth 3.02 at Selvala (2/4), 2.32 at
Kynaios and Tiro (3/7) and 1.84 at Sai (1/4), none of which it kills,
beside 3.12 at Veyran (2/2), and only the 1.5 kept Veyran first. The
trigger now declares `TargetPurpose.DamageIsCastMV` (wire
`damage_is_cast_mv`), and with `Config.PriceCastMVDamage`
(`cast_mv_damage.go`) its entry is priced as damage of the newest stack
spell's mana value, so only Veyran is worth anything to it. With the
damage read, `judged-c43c79b5-1427-s0` sent the 3 at Bello, whose next
hit would take the bot's last 2 life, though Goblin Matron on the stack
under Purphoros kills the bot first; `Config.EnterDoomSkipsClock` drops
the commander floor (`commanderLethalNext`) while an opponent's creature
spell on the stack sets off creature-enter damage of at least the bot's
life. `LeaderTieRatio` now ships at 1.1: a leader less than 10% ahead of
the second opponent gets a boost between 1 and 1.5 by its lead.
`BaselineConfig()` turns the two switches off; `heuristic-castmvflat`
seats today's heuristic with all three off, `heuristic-notieboost` with
only the tie half off.

### A kill that needs this turn's marked damage (#6771, S75)

Held instant removal waits for an opponent's turn (above), and the kill
test reads the damage marked on a creature. Marked damage is removed in
the cleanup step (CR 514.2), so the kill a held Lightning Bolt was priced
for is gone before the hold lets it go: Bite Down put 3 on Sun Titan, the
bot held Bolt (priced 9.49 at the Titan) and cast Evolution Witness. With
`Config.ReleaseMarkedKills` (on, `marked_damage.go`) a declared damage
pick that kills its creature only with the damage already marked is not
held. `BaselineConfig()` turns it off; `heuristic-holdmarked` seats
today's heuristic without it.

### Held removal keeps its mana (#6770, S75)

Instant removal held for an opponent's turn was no hold card for
`HoldUpMana` (below; #6599 left it out, because beside another removal of
the same creature it was counted twice), so the turn plan spent its mana
and the held answer never fired: Infernal Grasp held for Torbran while the
bot tapped out for Falkenrath Noble, and Torbran doubled Purphoros for two
rounds. With `Config.HoldRemovalMana` (on) held removal is a sure hold card:
the end step before the bot's turn casts it at the latest. Its value is
`holdRemovalShare` (0.5) of its best pick's price, since spending the mana
loses only the chance to cast it before the bot's next turn, not the card.
The set that keeps its mana leaves out every other cast at the same pick.
A damage pick is not held this way (early burn is not worth a turn's
development), and the window's line is moved to the card's best pick
(`held_pick.go`) before the hold weighs it. `BaselineConfig()` turns it
off; `heuristic-noremovalmana` seats today's heuristic without it.

### Mana held up for an instant (#6596, S75)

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

`BaselineConfig()` turns both off; `heuristic-noholdup` seats today's
heuristic without them. The measurement is in
[the measurement](bot-measurements/6596-mana-held-up-for-an-instant.md).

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

### Which sources pay for a cast (#6677, #6678, S75)

A cast move is sent with `auto_tap`, so the engine's auto-tapper picks the
sources. It ranks them by its own thrift: colourless mana for generic
first, then the fewest colours, with a Treasure and a card in hand last.
It does not know what the bot holds next. In 12 logged games
(652 casts on tables A and C), it spent the colour a held instant needed
5 times. In 82 of 895 casts on the three curated tables, it tapped a land
with an ability of its own (Strip Mine, Kessig Wolf Run, Rogue's Passage)
or a mana creature when a plain land would have paid.

Since #6690 the auto-tapper itself pays with a plain source before a
utility land or rock, and with either before a mana creature, for every
player ([ADR 0136, amendment of 2026-12-17](decisions/0136-planning-the-turns-mana.md#amendment-2026-12-17-a-plain-source-pays-before-a-utility-source-or-a-mana-creature-6690)).
Since #6777 the engine keeps a colour back only for a card the mana
left after the payment could still pay, and reads a permanent's colours
across all of its mana abilities.
Since #6856 a permanent the cast sacrifices as a cost (Harrow's land,
Deadly Dispute's artifact) is tapped for its mana first, since it is
leaving anyway ([ADR 0135, amendment of 2026-12-18](decisions/0135-alternative-costs-that-tap-discard-awaken-and-emerge.md#amendment-2026-12-18-6856-the-permanent-being-sacrificed-pays-first)).
Since #6931 a payment that would tap the last lands and leave a Signet
with nothing to pay its {1} taps a land into the Signet instead, so a land
stays untapped ([ADR 0136, amendment of 2026-12-18](decisions/0136-planning-the-turns-mana.md#amendment-2026-12-18-a-payment-does-not-strand-a-signet-6931)).
Since #6953 it also funds a Signet when that keeps the lands a held card
needs, such as Counterspell's Islands.
Since #6933 it does not tap a source that makes more than the cost needs
(Sol Ring for a lone {1}) when another payment uses its mana in full and
leaves the held cards no worse ([ADR 0136, amendment of 2026-12-18](decisions/0136-planning-the-turns-mana.md#amendment-2026-12-18-a-payment-uses-the-mana-it-makes-6933)).
Since #6988 and #6989 the same checks run when only a Signet plan pays (a
second Signet in the chain spares a mana creature or a held card's land),
and a payment leaves two utility lands at once, or a land enchanted with
Weirding Wood, untapped when plain lands pay.
Since #6993 a symbol a spend grant widened (a spell cast from exile under
"mana of any type") is paid by a land of any colour before a Treasure or
a painland that makes its printed colour; since #6994 City of Brass is
ranked with the painlands (its tap trigger deals the damage), and a
Treasure under Goldspan Dragon pays alone with its two mana rather than
beside a painland.
Since #7919 a permanent booked for a colour that costs life (a painland,
a Talisman, Grand Coliseum, Tarnished Citadel) pays with its painless {C}
instead when another source the plan taps anyway makes that colour, so
Talisman of Impulse and City of Brass pay {1}{G} for 1 life, not 2.
Since #7920 a colour a permanent makes only with life does not count as
a spare for a held card, so a Mountain beside Grand Coliseum stays for a
held Lightning Bolt and the Coliseum's {C} pays the generic.
Since #6995 and #6996 a payment also tries the plans one swap away (a
Forest for Arch of Orazca, Shattered Sanctum for Shipwreck Marsh), funds a
stranded Signet from the land a held card does not need, and treats a
cycling land on the battlefield as a plain land.
The locks below still decide what the engine's order cannot: a held
card's reserve, and a creature or utility source that the hand's colours
would otherwise have the engine tap.

`aiseat.ManaKeeper`, threaded in as `legal.Options.KeepManaSources`,
lets the policy price its untapped sources by what keeping each one
untapped is worth for a given cast. The enumerator names the sources
worth keeping in the cast's `locked_sources`, the list a player's
lock-tap sends, so the engine's payment rules are unchanged
(`legal/keep_mana.go`). It tries them dearest first and keeps a lock only
while the cast is still affordable without it, asking the same
affordability probe the move was offered by. Sources priced exactly the
same are one group, locked whole or not at all, because half a reserve
pays nothing. A lock therefore never makes an offered cast one the
engine refuses. Nor does it make the payment dearer: a lock is kept only
when the engine's plan for the payment spends no more Treasures, energy,
cards out of hand or once-a-turn abilities than it did without it (a
painland's point of life for a held answer is allowed)
(`game.AutoTapPlanToppingUpForEffect`, the preview's planner, read-only).

The heuristic's prices (`heuristic/keep_mana.go`, `Config.KeepManaSources`,
off in the arena's `heuristic-nokeepmana`) come in this order:

1. **A held instant's or flash card's reserve:** the sources that pay it,
   its scarcest colour first, each from the source that makes the fewest
   colours. Between two equally flexible sources, it takes one that makes
   none of the cast's colours. Cheaper held cards are reserved first.
   A card is reserved for only if the sources left still pay the cast,
   and a spell is never reserved for itself.
2. **In the bot's own main phase, the next spells in hand,** the same way.
   This puts the spell that needs the scarce colour ahead of the one cast
   before it.
3. **A mana creature,** which, once tapped for mana, cannot block until the
   bot untaps. A creature with a restricted row (Delighted Halfling) is
   left to the engine, which spends restricted mana first where it may.
4. **A land or rock with a non-mana activated ability.**

Inside a reserve, a creature or a utility land is taken before a plain
source that is just as flexible, so the reserve keeps it untapped too. If
that starves the cast, the reserve is tried again preferring the plain
source. Treasures and other sources a cost eats are already the
auto-tapper's last resort, and a filter (a Signet) is never priced.

Since #6857 and #6858 the auto-tapper also weighs each payment as a whole,
for every player: of the plans that spend nothing more, it takes one that
leaves more held cards payable (a land still to be played counts), then
one that taps fewer utility sources and mana creatures
([ADR 0136, amendment of 2026-12-18](decisions/0136-planning-the-turns-mana.md#amendment-2026-12-18-the-payment-is-weighed-whole-against-the-held-cards-6857-6858)).
Since #6954 a spend rider that would fire (Path of Ancestry's scry) gives
way to a plan that leaves more held cards payable, and a Signet left
untapped counts as a source for a held card (#6858).
The locks above still win: the engine never taps a locked source.

### Draw instants in the end step before the bot's turn (#6593, S75)

On develop every cast of Fact or Fiction, Pull from Tomorrow and Mystic
Confluence's draws was made in the bot's own main phase, and Fact or
Fiction was never once offered on an opponent's turn. The turn plan holds
a draw instant that is one member of several (ADR 0136 §5), and the
hold-up above holds one when its mana is worth more open. Neither held a
draw that was the turn's only cast: held or cast, it priced the same, so
the cast stood and the bot tapped out at sorcery speed.

With `Config.HoldDrawsForEndStep` (on, `eot_draws.go`) an instant that
draws, targets nothing and costs only mana and the card is cast in the
end step before the bot's turn. Mana left untapped is still there then
(CR 502.3), so the cards arrive in time for the bot's next turn either
way, and meanwhile the mana stays open for a counterspell, held removal
or a shield, and the cards drawn are not discarded in the bot's own
cleanup.

- **Its own main phase.** When the decision's only cast this turn is such
  a draw, the bot passes instead, with the reason `hold for the end step
  before my turn: <cast> (<the decision it replaced>)`. It casts the draw
  now when the cards could still be played this turn: the land drop is
  open with no land in hand, or the draw leaves two mana or more.
- **Every other instant-speed window** but the end step before its turn,
  with nothing of an opponent's on the stack, holds the draw like held
  removal (above). With an opponent's spell on the stack the mana may go
  to an answer instead. ADR 0126 §5's leftover window casts the draw in
  the end step before the bot's turn.

A draw with another cost (Unexpected Windfall's discard) or that puts
lands onto the battlefield is not held. `BaselineConfig()` turns it off;
`heuristic-noeotdraws` seats today's heuristic without it. The
measurement is in
[the measurement](bot-measurements/6593-draw-instants-in-the-end-step.md).

`Config.HoldModalInstants` (`modal_hold.go`, #7718) holds a modal instant
the same way in the bot's own main phase, when it is the line's only
cast, it is cast from hand for its mana alone, it chooses fewer modes
than it prints, every target is a player and its modes neither draw nor
put lands onto the battlefield: Kolaghan's Command for a discard and 2
damage to a player. The reason is `hold the modal instant for a better
pair of modes: <cast> (<the decision it replaced>)`. A cast that picks a
permanent or a card is not held, and in the opponents' turns the
ordinary price decides. `BaselineConfig()` turns it off. Measured in
[7716-7718-enters-destroy-and-modal-holds.md](bot-measurements/7716-7718-enters-destroy-and-modal-holds.md).

**A draw that may find the land drop (#7598).** The hold-up above did not
read the land drop, so with the drop open and no land in hand it held
Intellectual Offering for the end step, and the land it drew came a turn
late. With `Config.DrawFindsLandDrop` (on, `land_draw.go`), in the bot's own
first main phase, the draw is then cast before another single cast priced no
higher, and `HoldUpMana` does not hold a draw instead. When another cast is
worth more, the held draw is weighed against it as before: spending the
draw's mana elsewhere would not find the land. A draw that is also an answer
(a counterspell, removal, a shield, or a modal card with such a mode) is held
as before. `BaselineConfig()` turns it off;
`heuristic-without:DrawFindsLandDrop` seats today's heuristic without it.

**Card selection, and what Fact or Fiction keeps (#6593, round 13).** Two
more switches, both on in `DefaultConfig`, off in `BaselineConfig()` and
together off in `heuristic-noselection`:

- `Config.HoldSelectionForEndStep` holds card selection the same way. An
  instant that puts chosen cards into the bot's hand declares `Tutors`,
  not draws (Dig Through Time takes two of seven, Mystical Teachings and
  the other instant tutors find one), so the hold above never saw it, and
  Dig Through Time was cast in the bot's own main phase 8 times in 24
  games on develop. A delve cast is held too: delve pays from the
  graveyard, which is still there in the end step.
- `Config.PricePileHalf` prices Fact or Fiction's kept pile at half the
  cards revealed, 2.5 of 5, where it was (n−1)/2 = 2. The bot takes the
  pile worth more, so whatever the split it keeps at least half of what
  the five are worth; 2 is the smaller pile of a near-even split, which it
  never takes.

**The end step's cast is worth more (#6593, last slice).**
`Config.EndStepDrawEdge` (1.0 in `DefaultConfig`, 0 in `BaselineConfig()`
and the arena's `heuristic-noeotedge`) is the share of a draw instant's
cast price that HoldUpMana (`holdup.go`) adds when it weighs keeping the
draw's mana open against this turn's other casts. Cast in the end step
before the bot's turn, the draw chooses with the opponents' turns seen,
and the open mana threatens an answer through them. Priced at exactly its
main-phase cast, the hold never won: Fact or Fiction (+1.80) lost every
turn to a 3/3 for four (+2.71), and was cast in under half the games it
was offered in. With the edge it is held over that 3/3, not over a 4/4
(+4.02). A line that casts the draw itself keeps the plain price; whether
to hold that one is `endStepDraw`'s call, above.

**A held draw's room, and Aetherize held (#6770).** `Config.EndStepDrawRoom`
prices a draw held for the end step before the bot's turn by the room its
hand has through that next turn (one play per three mana sources, never
fewer than two), not by this turn's cleanup, and HoldUpMana's draw hold also
weighs the smaller X values `drawLadder` prices. The room and the edge
above are one reason, so the hold takes the larger of the two, not their
sum (`endStepEdge`): summed, they held Pull from Tomorrow for 5 of 8 mana
over Read the Bones and Mana Drain (`judged-0dcc07de-1350-s3`).
`Config.HoldAttackBounce` makes an attackers-only sweep (Aetherize) a hold
card while an opponent can attack for the bot's life, at the shield's
lethal chance. `heuristic-noeotdrawroom` and `heuristic-noattackbouncehold`
turn them off. `Config.AttackBounceSweepsBoard` also holds it, with no
lethal attack, for the creature tokens of one opponent that can attack in
its next turn, priced as a bounce sweep takes them (a returned token is
gone, whoever the attack was at), at a 0.5 chance that opponent attacks:
Aetherize kept up over a sorcery-speed Fact or Fiction against twenty
tokens (`judged-ff35719f-804-s2`). A nontoken creature comes back from the
hand, so it is not counted. `heuristic-attackbouncelethal` turns it off. `Config.CounterGuardsKill` (`kill_guard.go`) holds a
counterspell at `KillGuardValue` (8.0), at the chance an opponent facing
its death casts an answer (0.7 per live opponent with cards), while the
bot's next swing already kills the one opponent left: Swan Song kept up
over Courser of Kruphix. `heuristic-nokillguard` turns it off.
`Config.CounterGuardsLife` (`life_guard.go`) is its other side: while an
opponent with cards in hand has declared creature-enter payoffs (Impact
Tremors, Purphoros) that deal at least the bot's life, so that one
creature entering under that opponent kills it, each counterspell is held
at `KillGuardValue`, at 0.7 per such opponent. The damage is that
opponent's alone, not shared, so it holds at any table size. Arcane Denial
kept up over equipping Sword of the Squeak at 1 life
(`judged-6bb72890-1725-s0`). `heuristic-nolifeguard` turns it off.

### Flash creatures wait for the opponents' turns (#6680, S75)

In 48 decision-logged games the bot cast 34 of its 37 flash permanents in
its own turn, 30 of them in an empty main phase (Archivist of Oghma,
Cathar Commando, Valley Floodcaller, Wan Shi Tong, Hullbreaker Horror),
and never flashed a creature in to block. The turn plan holds only ramp
and draw instants, so a lone flash creature was cast whenever it cleared
the bar.

A creature cast in the bot's own main phase is summoning sick. One cast in
the end step before its turn, with the mana it left untapped (CR 502.3),
has been under its control since that turn began, so it attacks just as
soon (CR 302.6). Waiting keeps the mana open for a counterspell, held
removal or a shield, dodges a sorcery-speed wipe, and can ambush an
attacker. With `Config.HoldFlashCreatures` (on, `flash_hold.go`), a
creature with flash, or an instant whose only purpose is creature tokens
(Secure the Wastes, Raise the Alarm), that costs only mana and picks no
target:

- **in the bot's own main phase** is a held member of the turn plan (its
  mana kept, ADR 0136 §5), and a decision whose only cast is such a card
  passes instead, with the reason `hold for an opponent's turn: <cast>`;
- **in every other instant-speed window** is held like held removal,
  except the end step before the bot's turn (ADR 0126 §5's leftover
  window), where it is cast, and a declare attackers step in which an
  opponent attacks the bot or one of its permanents, where it is cast to
  block. An opponent's spell on the stack is no reason to cast it.

A creature with haste is not held before the bot's attack. A card with
"flash, but sacrificed at cleanup" keeps its own rule (#3712,
`flash_sacrifice.go`). This narrows the [held-instants
amendment](decisions/0136-planning-the-turns-mana.md#amendment-2026-10-09-held-instants)'s
"flash creatures are never held" for this one case, as #6680 asked.
`BaselineConfig()` turns it off; `heuristic-noflashhold` seats today's
heuristic without it. The measurement is in
[the measurement](bot-measurements/6680-flash-creatures-held-for-the-opponents-turns.md).

**Not held against a search it would see** (#6696, `FlashBeforeSearch`,
`flash_before_search.go`). Archivist of Oghma gains a life and draws a
card "whenever an opponent searches their library" (`fires:
"opponent_search"`). Cast with an opponent's search on the stack, it
resolves first and sees it. For each stack item an opponent controls that
searches its controller's library, the cast is worth one firing of that
row and is not held. A spell says so with `searches_library`; an ability
when it declares `lands` and `searchesForLand` (`cast_own_stack.go`) reads
that it searches for them. An ability that tutors to hand is not read, so
the card stays held against one. Off in
`heuristic-without:FlashBeforeSearch`.

**The hold's pass keeps the sorcery-speed casts** (#7733,
`Config.FlashHoldCastsTheRest`, `flash_hold_rest.go`). The held card
keeps, but what the pass left in hand that can only be cast at sorcery
speed waited a whole turn round. In data60's games Ancient Stone Idol was
held three turns on 1 life beside six castable permanents, and the mana
the hold kept went on other instants in the opponents' turns, so 19 of
36 held cards were still in hand at the bot's next turn. When the
decision is the hold's pass, the best other cast on offer that is not an
instant and has no flash, priced above `PassThreshold`, is made first
(reason `cast before the flash hold (+v), hold for an opponent's turn: …`).
The next window decides the hold again. Off in `BaselineConfig()`, and
`heuristic-without:FlashHoldCastsTheRest` in the arena; the measurement
is in [its file](bot-measurements/7733-the-flash-hold-casts-the-rest.md).

**The land drop is not held** (#6787, `LandBeforeHold`, `land_hold.go`).
A hold for the end step turns the decision into a pass: `flashToEndStep`
holds a flash creature, and the turn plan holds members it would rather
cast at instant speed. The land drop was never that decision and was
dropped with it, so in main phase 2 the bot passed its turn with a land in
hand (Ancient Stone Idol held six times on the mkc precon table, a
Mountain at +8.01 unplayed). In the turn's last main phase a pass now
plays the land drop priced highest first, when it clears the pass
threshold; the hold is decided again with the land's mana.
`BaselineConfig()` turns it off; `heuristic-holdland` seats today's
heuristic without it.

**Casts a hold put off for nothing** (#7616, `main_phase_casts.go`). Each
hold rests on a premise. Four switches, all on, are the cases where it is
false:

- `HoldOnLastingMana`: held mana must still be there on an opponent's turn.
  The mana pool empties as the step ends (CR 500.5), so a flash creature, an
  end-step draw or a `HoldUpMana` reserve that needs pool mana is not held.
  A hold's pass that would empty the pool plays the land drop first, in
  either main phase. The turn plan's own held members are not checked.
- `RemovalPastCounter`: held removal loses by waiting when its best pick's
  controller has a counter ability on the battlefield (Siren Stormtamer) that
  it can't pay for now. When nothing else is worth casting, the removal is
  cast.
- `FreeCastFirst`: a permanent spell that costs no mana, priced above
  `LeftoverThreshold`, is cast before an activation or a pass. It keeps its
  place behind another cast, which may be its payoff, and behind an
  activation that sweeps.
- `DelveIsLeftover`: a delve cast takes the leftover window's bar. Its exiles
  are already in its price (`fuelValue`), but they read as a cost beyond
  mana, so Dig Through Time at +0.85 needed the instant bar, 1.50, in the end
  step before the bot's turn.

`BaselineConfig()` turns them off. The measurement is in
[the measurement](bot-measurements/7616-casts-a-hold-put-off-for-nothing.md).

**An X spell waits for the land drop, unless its bigger X is worse** (#6902,
`LandBeforeX`; #7684, `LandBeforeXPricesX`; both `land_hold.go`). A cast with
X is offered at the most X the mana pays, so an untapped land drop priced
above the pass threshold is played before it. With `LandBeforeXPricesX` the
bot first prices the cast at the X the land's mana would pay for, and keeps
the cast first when that is worth less: with the land down, the smaller X is
no longer on offer. In `judged-94fcbfcd-892-s2` a Forest would have taken
Cataclysmic Prospecting from X=5 (+8.26) to X=6 (−1.54), which kills the
bot's own Moraug, Fury of Akoum. The bigger X counts the land's own mana,
not the board's landfall mana. `BaselineConfig()` turns both off.

**Landfall rows that pay by a count, a cost or a land type** (#7135,
`LandfallPayoffKinds`, `landfall_kinds.go`). lands7's audit found the land
played before Mossborn Hydra, Seer's Sundial and Titania, Nature's Force,
whose rows declared no payoff. Each now declares one with a field no
printed amount can stand in for: `doubles_counters` (the Hydra's land pays
as many +1/+1 counters as it has, one before it is cast), `cost` (the
Sundial's optional {2}, taken off its draw's price at half a token a mana)
and `land_subtype` (Titania's Forest; where the land isn't known, priced
at the share of the bot's lands that are Forests). Before the land drop
the payoff goes first only when that land has the subtype and the mana
left after the cast pays the cost. `BaselineConfig()` turns it off;
`heuristic-landfallplain` reads those three rows as no landfall row.

**A landfall payoff is cast before the land drop** (#6765,
`LandfallPayoffFirst`, `landfall_first.go`). The land drop is priced far
above most casts, so the bot played the land and cast the payoff after,
and that land paid the payoff nothing. In the bot's own main phase with
the stack empty, a decision that plays a land is replaced by the cast of a
permanent with a declared landfall row (none priced below nothing) that
is on offer above the pass threshold, when the mana left after it, with
the land's mana if it enters untapped and the board's landfall mana,
still pays for the biggest other card in hand or the command zone. The
judged17 window that found it (`judged-fcb9299d-1260-s3`, Valakut
Exploration before Blood Crypt) stays a known miss: Exploration first
leaves six mana and Lord Windgrace costs seven with its tax.
`BaselineConfig()` turns it off; `heuristic-landbeforepayoff` seats
today's heuristic without it.

With `LandfallPayoffBySpend` that last condition is the land drop's
spend search (`land_spend.go`) instead: the payoff goes first when the
turn still casts as much mana value after it, the payoff paid without the
land's mana and the land's mana added to what is left, with the board's
landfall mana both ways and the payoff's own (Lotus Cobra) when it goes
first. The biggest other card in hand is no reason to wait when the bot
would not cast it: on curated A (seed 142006, round 6) Titania's Command at six kept Tatyova,
Benthic Druid behind Rejuvenating Springs, and the bot then cast Tatyova
and Courser of Kruphix, which Tatyova first also pays for. A payoff the
search cannot price (X, an additional cost) keeps the old condition.

With `LandfallPayoffBestCast` (#7379, on; off in `BaselineConfig` and the
arena's `heuristic-landbeforebestpayoff`) neither condition holds back a
payoff that is the best-priced cast on offer, when the land makes no
hand card payable that is not payable now. The bot casts it this turn
whichever goes first, and the land's mana joins what is left. On
dsc-jump-scare's round 4 (`judged-2f651eeb-520-s0`, judged36's seed
951908) the spend search kept Island first for Fight Rigging and
Experimental Lab (+1.50, +2.30), which the bot was not going to cast
over Zimone, Mystery Unraveler (+6.65). The Island then went in before
Zimone, and its manifest dread was lost. Zimone's landfall row now
declares its body as `LandfallPayoff` `tokens: 1`. The face-down 2/2 is
not a token, but it is the creature the turn's first land makes.

**A landfall payoff is cast before a land spell** (#6765,
`LandfallPayoffBeforeRamp`, `landfall_first.go`). The turn plan cast
Three Visits and then Tatyova, so Three Visits' Forest drew nothing
(`judged-af32aa6c-300-s1`), and Nature's Lore went before Tatyova the
same way (`judged-7b89f72a-1106-s0`). In the bot's own main phase with
the stack empty, a decision that casts the bot's own spell that puts
lands onto the battlefield is replaced by the cast of a permanent with a
declared landfall row above the pass threshold, when the plan's mana
model, plus one for an untapped land drop on offer, the board's landfall
mana and the payoff's own, still pays for the land spell after the
payoff. Both orders then cast the same two cards and leave the same mana.
A small creature payoff on the bot's turns 2 and 3 never goes ahead of
ramp (`RampFirstEarly`). `BaselineConfig()` turns both switches off;
`heuristic-oldpayofforder` seats today's heuristic without them.

**A spare land is looted before the land drop** (#7652,
`LandLootBeforeDrop`, `land_loot.go`). Lord Windgrace's +2 draws one more
card when the card discarded is a land. The bot played its last land first,
at +8 beside the loot's +1.4, and then had no land to throw
(`judged-21e40024-1483-s0` and three more). When the decision is a land drop,
a loot with that clause on its label and no mana cost goes first, if the
bot's sources (with the other lands in hand) already reach `RampWantCap`, no
spell in hand waits for the land, no landfall payoff is out, and the discard
would take the land. The land drop stays, for a land the loot draws.
`CreditLandLoot` prices the extra card in the discard prompt itself, at
`Weights.Unknown`. `BaselineConfig()` turns both off.

**Cultivate goes before the land loot** (#7888, `LandLootAwaitsFetch`,
`land_fetch_loot.go`). With no land in hand, the bot used Windgrace's +2
first and threw Commander's Sphere for one card, then cast Cultivate, whose
Mountain would have been the discard for two (`judged-c4cb93d7-1218-s0`,
judged54). The two rules above read only a land already in hand. Now, in
the bot's own main phase, when the decision is such a loot that costs no
mana and the hand holds no land it would throw, a cast that searches a land
into the hand (`tutors` beside `lands` in its purpose, more tutors than
`tutors_onto_battlefield`: Cultivate, Kodama's Reach) and clears
`PassThreshold` goes first, and `loyaltyBeforeCast` (#7088) no longer puts
the loot back in front of it. Once the land is in hand, the two rules above
decide. A landfall payoff changes nothing here: the spell's land enters in
either order. `BaselineConfig()` turns it off;
`heuristic-without:LandLootAwaitsFetch` seats today's heuristic without it.
Measured in
[7888-cultivate-before-the-land-loot.md](bot-measurements/7888-cultivate-before-the-land-loot.md).

**A fetch is cracked before the casts** (#6903, `FetchBeforeCasts`,
`fetch_first.go`). The turn plan counts the mana the untapped sources
make now and the casts on offer now. A fetch land makes no mana itself,
so the untapped land it would put down was not in that mana, and a card
that one more mana makes castable was not on offer: Jegantha was cast with
Flooded Strand uncracked, one mana short of Tiamat under The Ur-Dragon's
discount, which only the engine knows (`judged-62464427-713-s2`). In the
bot's own main phase with the stack empty, a decision that casts a spell
now first cracks a fetch of its own that costs no mana, names no target,
puts a land onto the battlefield untapped and is priced above the pass
threshold (so it is cracked this turn anyway); the next window offers
what the land's mana unlocks. The cast stays first when every nonland
card in hand and in the command zone is already on offer (the mana
unlocks nothing) and when a landfall payoff is on offer (the fetch waits
to set it off). `BaselineConfig()` turns it off;
`heuristic-castbeforefetch` seats today's heuristic without it. The same
issue's other window, The Great Henge under Kalonian Hydra, was not the
plan: the Henge's discount is in its move's cost, but its trigger
declared no `fires`, so the cast was priced as a bare artifact (0.80).
It now declares #6595's `creature_enters` yield (a +1/+1 counter and a
card). Measured in
[the measurement](bot-measurements/6903-a-fetch-before-the-casts-and-the-great-henges-yield.md).

**A rock before the activation it pays for** (#7622,
`RockFundsActivation`, `rock_funds_activation.go`). The turn plan holds
only casts, so Ransom Note's {2} was paid from Sol Ring and a Mountain
and stranded Arcane Signet. When the decision is an activation that costs
mana, and the mana model pays for a rock and then the activation but not
the other way round, the rock is cast first. Measured in
[the measurement](bot-measurements/7622-a-rock-before-an-activation-and-a-cast-payoff-first.md).

**An idle rock in the first main phase** (#6835, `IdleRockFirstMain`,
`idle_rock_first_main.go`). `IdleLateRocks` casts a late mana rock with
mana nothing else wants only in the turn's last main phase, so in the
first one Fellwar Stone was passed with seven mana open, Aetherize and
Swan Song in hand and Sai, Master Thopterist out
(`judged-9aa47bd8-1220-s1`). The first main phase is now an idle-rock
window too, under the same vetoes, when the rock leaves untapped mana
(net of what it makes at once) for every instant and flash card in hand
together plus the dearest activation on offer that needs no sorcery
timing and costs only mana and taps: combat's share of the mana. This
amends [ADR 0126](decisions/0126-bots-that-play-their-decks.md#amendment-2026-12-18-an-idle-rock-in-the-first-main-phase).
`BaselineConfig()` turns it off; `heuristic-lateidlerock` seats today's
heuristic without it. Measured in
[the measurement](bot-measurements/6835-an-idle-rock-in-the-first-main-phase.md).

**Ramp is not held for mana the turn can't use** (#7632). Five switches:

- `IdleRockKeepsPayable` (`idle_rock_payable.go`): that rock keeps mana only
  for a held instant this turn's mana, with a land still to play, could pay
  for, or whose cast is on offer. Two open Swamps no longer wait for a
  three-mana instant.
- `IdleRockSurvivesEntry` (`idle_rock_doomed.go`): a mana creature that dies
  as it enters (Llanowar Elves under an opponent's Elesh Norn, Grand Cenobite)
  is no idle rock.
- `AnimateNeedsUntapped` (`animate_self_paid.go`): an ability that makes its
  own mana source a creature until end of turn is declined when the source is
  tapped or has to tap to pay for it, since a tapped creature neither attacks
  nor blocks.
- `PriceSearchedLandDrop` (`searched_land_drop.go`): with no land to play, the
  land Cultivate or Sylvan Scrying puts into the hand is this turn's land
  drop. `purpose.tutors_land_to_hand` says the search finds only lands, on a
  cast or an activated row (a landcycling). A cast that declares `lands` and
  `tutors` without it is still read as Cultivate was.
- `PlanSearchedLandMana` (`searched_land_drop.go`): the turn plan also counts
  that land's mana, one of any colour, for the casts after the search. Two
  searches in one plan fill one drop. Only the declared field is read, and the
  land is taken to enter untapped.

`BaselineConfig()` turns them all off, and `heuristic-without:<Switch>` seats
today's heuristic without one. Measured in
[the measurement](bot-measurements/7632-ramp-the-bot-can-cast.md).

**A one-shot permanent is cracked with mana that would go unused**
(#6759, `CrackOneShots`, `one_shot.go`). Wayfarer's Bauble ("{2}, {T},
Sacrifice: search for a basic land, put it onto the battlefield tapped")
paid its own board value (1.20) to its row, and one land is 1.00 once the
hand's deficit is closed, so the row priced −0.20 in every window and the
Bauble was activated in 21 of the 94 seat-games it was cast in. A
permanent that does nothing but sacrifice itself (noncreature, nonland,
not a commander, attached to nothing, no mana ability, no triggered or
static row, every activated row sacrificing it) is worth no more than
that activation; waiting keeps only the mana. In ADR 0126 §5's leftover
windows (the end step before the bot's turn, its own last main phase)
its sacrifice now costs nothing, the row gets the leftover bar, and it is
taken like a mana sink: only when nothing else clears its bar, so a
Thrill of Possibility in the same window goes first. Elsewhere it keeps
its board value. Burnished Hart is a creature and keeps `PriceRampCurve`'s
rules. `BaselineConfig()` turns it off; `heuristic-keeponeshots` seats
today's heuristic without it.

**A spare land that draws** (#6765, `Config.CashSpareDrawLands`,
`cash_draw_land.go`, on; off in `BaselineConfig`). Silent Clearing's "{1}, {T},
Sacrifice this land: Draw a card" paid for a whole land (1.00) out of a
card (1.20), so it priced 0.20 in every window and was never made, as
#5085 found of Mind Stone. A land whose only use besides its mana is a row
that sacrifices it to draw now costs a surplus land's keep value plus what
its colours are worth, when the bot's other sources and one land from its
hand reach `RampWantCap`, those sources pay for the two dearest cards it
holds, and no card in hand has {X} or lacks a colour. It is made only in a
leftover window and after every other move, as a one-shot permanent is. Of
two land drops otherwise alike, the land that would be spare once played
goes first (+0.10, under every sequencing price): with six lands out and
only Silent Clearing and a Plains in hand, the Clearing is a card this turn
and the Plains is next turn's drop (`judged-de3d513d-1016-s1`).

**Not at itself (#7182).** Targets are chosen before costs are paid, so
Seal of Cleansing's "Sacrifice this enchantment: Destroy target artifact
or enchantment" is offered with the Seal as its pick. Once the cost is
paid that pick is gone, and the ability does not resolve (CR 608.2b).
With `Config.VoidSelfTargetSacrifice` (on, `self_target_sacrifice.go`) a
sacrifice-this activation whose only pick is its own source is priced at
minus the source, never above a pass. `heuristic-selftargetsac` seats
today's heuristic with it off.

**Not paid with its own target (#7264).** The mana payment can do the
same. The auto-tapper pays with whatever is untapped, a creature that
makes mana by sacrificing itself (an Eldrazi Spawn) included, so a move
aimed at that creature can lose its target to its own payment.
With every land tapped and one Eldrazi Spawn, the bot equipped Skullclamp
({1}) to the Spawn. It paid by sacrificing the Spawn, and the equip was
countered for want of a target. With `Config.PaymentKeepsTarget` (on,
`payment_target.go`), a cast or activation whose every target is such a
creature of the bot's, and whose mana only those targets can pay
(after the pool, the untapped repeatable sources and the noncreature
Treasures), is priced below a pass. A payment that must crack such a
creature is also charged for it: its sacrifice loss, or the cards a
Skullclamp of the bot's would draw from it, whichever is more. So the
same bot passes rather than equip Omo, Queen of Vesuva by cracking the
Spawn, and clamps the Spawn next turn. `heuristic-paysfromtarget` seats
today's heuristic with it off.

**A one-shot answer waits for its threat** (#6719, `OneShotAnswersWait`,
`one_shot.go`). Seal of Cleansing ("Sacrifice this enchantment: Destroy
target artifact or enchantment") is a one-shot permanent too, so the rule
above cracked it free in the bot's turn-2 postcombat main phase at an
opponent's Talisman of Curiosity (`judged-c5463711-258-s0`; the pin holds
it). A Bauble's land is the same whenever it is fetched, but an answer's
worth is its target, and keeping it is the option on a better one. A
one-shot permanent whose sacrifice-itself row targets a permanent an
opponent controls, with no Beneficial pick, now pays its board value
(`selfSacrificeCost`) in every window, so it is taken only when the pick
is worth more than the Seal. `BaselineConfig()` turns it off;
`heuristic-crackanswers` seats today's heuristic without it.

### A plus loyalty ability in the end step (#6681, S75)

A loyalty ability may be activated once per turn (CR 606.3), so the
activation a turn offers is gone when the turn ends. Teferi, Master of
Time may activate his on any player's turn, and in 48 decision-logged
games the bot used one on an opponent's turn only in an upkeep (4 times)
and in 0 of 18 opponents' end steps: his +1 loot is priced at 1.00, under
`InstantThreshold`, and ADR 0126 §5's leftover bar is for moves that cost
only mana and taps. With `Config.LoyaltyInEndStep` (on,
`loyalty_eot.go`), a loyalty ability that adds loyalty and costs nothing
else needs only `LeftoverThreshold` in an end step with an empty stack,
the last window in which the turn's activation is still there; the
reason says `loyalty activation this turn`. A minus ability keeps the
normal bar. `BaselineConfig()` turns it off; `heuristic-noloyaltyeot`
seats today's heuristic without it.

### Mirror Entity's team X/X (#6693, S75)

Mirror Entity's "{X}: Until end of turn, creatures you control have base
power and toughness X/X" declared only the `pump` answer, so it was priced
by the {X} proxy (`ActivateBase + SpellPerMana × X`) as a mana sink. In 48
decision-logged games it was activated before blockers in every game it
was out, and once for X=1 on a team an earlier activation had made 9/9,
which turned Baneslayer Angel and the rest into 1/1s for the attack (the
later effect wins, CR 613.7). The row now declares `TeamBaseX`, and with
`Config.PriceTeamBaseX` (on, `team_base_x.go`) it is priced by the combat it
changes once blocks are made, the way #6598 prices a team pump: each of
the bot's creatures in combat becomes X/X, so an attacker's damage through,
the blockers it now kills or no longer kills, its own death or survival, a
blocker's kill and its survival, and `LethalBonus` when the damage now
reaches a defender's life. A creature bigger than X shrinks, priced as a
loss. In the bot's declare attackers step with no attacker its defender
can block it is priced the same; anywhere else it is worth nothing, and
X=0 is every creature of the bot's. X/X is read as the power and
toughness, so an anthem or a counter on top is not counted.
`BaselineConfig()` turns it off; `heuristic-nobasex` seats today's
heuristic without it.

Jolrael, Mwonvuli Recluse's "{4}{G}{G}: Until end of turn, creatures you
control have base power and toughness X/X, where X is the number of cards
in your hand" was offered in 52 windows of #3615's judged13 games and
taken in none (#6665): it declared only the `pump` answer, so it kept the
flat activation price less its six mana. It now declares `team_base_x`
with `team_base_x_hand`, and with `Config.PriceTeamBaseXHand` it is
priced as Mirror Entity's row, X the cards in the bot's hand (the
activation moves no card). Off, the row keeps the flat price;
`BaselineConfig()` and `heuristic-nohandx` turn it off.

### A kill this turn across several cards (#6610, S75)

Judged positions (#3615) showed the bot missing kills that no single
card makes and casting a value spell instead: Exsanguinate for 8 with
Y'shtola's cast trigger, then 12 power into an empty board; Kessig
Flamebreather and Firebrand Archer, then Lightning Strike doubled by
Veyran; Akroma's Will making three angels lethal through the one
blocker. With `Config.SearchLethal` (on), in the bot's own main phase
with an empty stack, `lethal_search.go` looks for a set of the casts on
offer (mana-only costs, `planEligible`) that kills an opponent this
turn, and casts its first piece with the reason `lethal line: <cards>
kills <seat> (<n> to spare)`:

- burn and life loss a target entry deals an opponent, `damage_each_opponent`
  and an X drain (`lose_life_each_opponent_x`);
- the bot's cast payoffs (`purpose.cast_payoff` on a "whenever you cast"
  row: Kessig Flamebreather, Firebrand Archer, Guttersnipe, Y'shtola),
  on the battlefield or cast first in the line, once per spell of their
  kind and once more per `instant_sorcery_extra_triggers` (Veyran) for
  an instant or sorcery; a creature cast pays the bot's
  `creature_enter_payoff` rows (Purphoros);
- before combat, an all-in swing of the whole team at the seat, pumped by
  the set's team pumps (`team_pump`, now also on a spell's mode: Akroma's
  Will) and target pumps, with hasty creatures it casts, against the
  seat's best blocks. That swing counts double strike twice and lets no
  blocker stop an attacker with protection from one of its colours
  (`lethalCombat`), which `lethalPush` and the finisher price
  (`teamLethal`) now also use.

The set must be payable from the bot's sources in the turn plan's mana
model; a line that needs a mana creature's mana counts that creature
tapped, not attacking. A sweep of the bot's own creatures in a line
leaves it no attack, a move aimed at the bot's own permanent (other
than a pump) is no piece, nor is any move the scorer prices below
nothing unless it is the damage itself, and infect counts no life. Among the sets that kill, the one that kills the most seats wins,
then the one with the most damage to spare (Akroma's Will with both
modes over Boros Charm's 4 to the face), then the fewest cards. A seat
the attack alone kills is left to the attack. The search is bounded: it
runs only when every piece together could kill some seat, over at most
8 cards, 4 moves a card and sets of 4 cards.

In the declare-attackers step, when the attackers already declared kill
every opponent still in the game (`TrimLethalPush` has secured them all),
the swing wins the game, and each spare attacker that adds damage
through the seat's best blocks joins it at the seat with the least to
spare, with the reason `attack: the swing wins the game, margin at the
thinnest kill`. `BaselineConfig()` turns both off;
`heuristic-nolethalsearch` seats today's heuristic without them. The
measurement is in
[the measurement](bot-measurements/6610-a-kill-this-turn-across-several-cards.md).

With `Config.MarginAtAnswerableKill` (#6970), when no seat is left in
the push and the attackers already declared kill a seat whose defender
has an untapped mana source and a card in hand (a flash blocker, removal,
a fog), with less damage to spare than the most one of those attackers
puts through, each spare attacker that adds damage through the seat's
best blocks joins that kill (`marginAttack`) before any goes elsewhere,
with the reason `attack: margin at a kill its defender can still
answer`. The reserve kept home at low life still stays home. Before, two
Human tokens went at another seat for chip damage, and a flashed-in
Shimmer Myr left the target on exactly 2. `heuristic-nokillmargin` turns
it off; `BaselineConfig` leaves it off.

### A creature that changes hands each upkeep (#6924, S75)

Alexios, Deimos of Kosmos passes to the player whose upkeep begins, every
upkeep, and attacks each combat. It now declares
`control_passes_each_upkeep`. With `Config.PricePassingControl` (on,
`passing_control.go`) a removal pick of such a permanent the bot controls
is priced as a pick of the opponent's it becomes: it gets the removal
price, a harmful pick of it is not charged as the loss of the bot's own
permanent, and the token Beast Within gives its controller is the bot's.
Attacks, blocks and the board's strength still read it as the bot's
while it holds it. Before this, the bot held Alexios with Beast Within in
hand, passed, and died to it the next turn as an opponent's 8/8 trampler
(lost game E 13001 sw, #3615 round 13). `BaselineConfig()` turns it off;
`heuristic-nopassingcontrol` seats today's heuristic without it.

With `Config.SweepPassingControl` (on, needs `PricePassingControl`), a
sweep's removal of such a permanent the bot holds is charged to the next
opponent in seat order, who takes it at the next upkeep, not to the bot.
The sweep's price is what the cast and the keep value of a wipe in hand
read (`deadWipeShare`), so the bot no longer discards the wipe that kills
Alexios as a dead card: Lord Windgrace's +2 had discarded Kindred
Dominance while the bot held a 12/10 Alexios (lost game E 13026 ns).
`heuristic-nosweeppassing` seats today's heuristic without it.

With `Config.PassingControlSparesOwner` (on, #7840), an Alexios the bot
owns is the bot's own creature to all three. Alexios can't attack its
owner, so one of the bot's own goes round the table attacking the
opponents and comes back to the bot at its upkeep. While the bot holds
it, `passesAway` is false. While an opponent holds it, `ownPasser` and
`countsAsMine` price removal at it as removal at the bot's own. In data69
(seed 9969407) group-hug cast its own Alexios and then Path to Exile at
it. A turn later it answered an opponent's Path at its Alexios with its
own. The Layer A burn hold (`rules/hold_burn.go`) waits at an owned
Alexios as at any creature of the bot's. `heuristic-without:PassingControlSparesOwner`
seats today's heuristic without it.

### A drain by devotion (#6724, S75)

Gray Merchant of Asphodel's enters drain ("each opponent loses X life,
where X is your devotion to black") declared nothing, so the kill search
(`lethal_search.go`) and the finisher price (`finisher.go`) never saw
it: with the last opponent on 3 and four black pips on the board, the
bot recast Syr Konrad and lost (#3615 round 9, A 5008 sw). The card now
declares `Purpose.DevotionDrain` (`"B"`, refused off the
card or outside WUBRG), and with `Config.DevotionDrains` (on,
`devotion_drain.go`) the bot counts it as CR 700.5 does once the card is
on the battlefield: the colour's symbols in the mana costs of its
permanents, the card's own included. The count is each opponent's loss
in the kill search, and the drain's price is Exsanguinate's
(`xDrainCastValue`). `BaselineConfig()` turns it off;
`heuristic-nodevotiondrains` seats today's heuristic without it.

### A damage amplifier (#6638, S75)

Torbran, Thane of Red Fell ("a red source you control deals that much
damage plus 2" to an opponent or their permanents) was priced as its
2/4 body: its text is a replacement on damage, and nothing on the wire
said what it adds. With Purphoros and two Goblins on the battlefield the
bot cast Hellrider over Torbran then Fable of the Mirror-Breaker
(judged-57d52b68-1157-s2). The catalog now declares the bonus,
`Purpose.DamageBonus` (`plus`, `times`, `colors`; refused off the card,
adding nothing, or outside WUBRG): Torbran +2 for a red source, Fiery
Emancipation and City on Fire ×3, Twinflame Tyrant, Angrath's Marauders
and Gisela, Blade of Goldnight ×2. Gisela also declares `halves_taken`
(#7141): half of each damage event to her controller or its permanents
is prevented, read by a block (`Config.BlockOwnDamageBonus`). With
`Config.DamageAmplifiers` (on, `damage_bonus.go`) the bot reads it in
three places:

- **Combat.** `lethalCombat` applies each attacker's controller's
  amplifiers to its power, so a swing that kills only under Torbran is
  a kill to the attack, the push and the kill search.
- **The kill search.** An amplifier in hand is a piece, cast first in
  its line, and each damage event after it (burn, a cast or enter
  trigger's damage, the swing) counts its bonus. Life loss is not
  damage and gets none; pings and death drains are not amplified yet.
- **The cast price.** `amplifierYield` adds the extra damage the bonus
  makes over engine_yield.go's window, at `DamageToOpponent` a point:
  the bot's attackers (on half its turns), its creature-enter, upkeep
  and cast payoffs' damage as often as the engine yield expects them,
  and the burn in its hand once.

Several amplifiers apply in the order the damaged player chooses (CR
616.1), so each event is counted at the smaller order: the multipliers,
then the additions. `BaselineConfig()` turns it off;
`heuristic-noamplifiers` seats today's heuristic without it.

### A spell that leaves no blockers (#6610, S75)

Taunt from the Rampart ("goad all creatures your opponents control;
until your next turn, those creatures can't block") declared nothing, so
the kill search never counted the attack it opens: a 10/10 flying Anya
into a seat at 9 behind three flying chump blockers, and the bot cast
Havoc Eater (judged-c8901cf4-1735-s0). The card now declares
`Purpose.OpponentsCantBlock` (refused off the card), and with
`Config.CantBlockSpells` (on) such a spell is a piece of the kill search
whose line's attack meets no blockers. `BaselineConfig()` turns it off;
`heuristic-nocantblock` seats today's heuristic without it. Spells that
stop only some blockers (Falter's "creatures without flying") declare
nothing yet.

### Removing a blocker opens the kill (#6699, S75)

The kill search counted a line's spells toward the swing (pumps, hasty
bodies, Taunt) but never a removal spell that takes a blocker out of
its way. In `judged-848aa8f2-1122-s2` heuristic0 was at 4 with two
untapped blockers, Trostani and a summoning-sick Wurmcoil Engine,
against Meren, Warren Soultrader and a Human, and the bot cast Damnation.
With `Config.KillRemovesBlockers` (on, `lethal_search.go`), a cast whose
pick `removalPick` reads as removal of an opposing untapped creature is
a piece of the kill search before combat, and its line's attack meets
the defender's blockers without that creature. Damage counts only when
it reaches the creature's toughness left. An indestructible creature is
never counted, because an exile is not told apart from a destroy. A
removal that hands its controller a creature (Pongify's Ape) is not
counted, and neither is a creature whose trigger makes creature tokens.
The bot now exiles Wurmcoil with Withering Torment, which is lethal: if
Wurmcoil were left to block, its lifelink would gain 7 during the
swing's damage. The judged label (Trostani) was written without that, so
the position accepts both picks. `BaselineConfig()` turns it off;
`heuristic-noblockerremoval` seats today's heuristic without it.

**A manifest blocks too (#6724, S75).** Reality Shift exiles a creature
and its controller manifests the top card of their library: a face-down
2/2 that can block. The kill search counted the exiled blocker gone, so
in judged17's `judged-554ab998-1244-s0` it cast Reality Shift on Ms.
Bumbleflower, the only blocker of a seat on 2, and the manifest blocked
Stella. A removal's `returns` now declares `face_down`, the face-down
2/2 creatures the target's controller gets (Reality Shift's manifest,
Unwanted Remake's manifest dread), and with `Config.KillCountsFaceDown`
such a blocker stays in the count, as Pongify's Ape does. The bot then
casts Finale of Promise for X=5 recasting Mass Mutiny, the judge's line.
The frozen views that hold either card carry the declaration, as a live
view does. `BaselineConfig()` turns it off;
`heuristic-nofacedownblocker` seats today's heuristic without it.

### Standing grants, menace and poison in the kill search (#6724, S75)

Three gaps in the kill search, each its own switch, on in `DefaultConfig`
and off in `BaselineConfig()`:

- `Config.KillCountsStandingGrants` (`standing_grants.go`). A team pump was
  read only from a declared purpose (Overrun). Now a permanent whose static
  row gives the bot's creatures or creature tokens a pump or keywords is a
  piece too: Echoing Assault's "Creature tokens you control have menace"
  (`judged-6f25a146-1963-s3`), Archetype of Imagination, which also takes
  flying from the opponents' blockers (`judged-1dffd6a4-1826-s2`). The card
  declares it as `Purpose.StandingGrant` (`standing_grant`); Garruk's
  Uprising and Marshal's Anthem do too. A static with a condition, a count
  or another subset of creatures declares nothing.
- `Config.MenaceNeedsTwo` (`menace_two.go`). One blocker was counted as
  stopping a menace attacker whenever two could block it. Each now takes two
  (CR 702.111b), as a bound that never counts more damage than connects, and
  only with `MenaceBlocks` on. It
  also fixes `judged-7cf76a49-2062-s3`, an attack.
- `Config.KillLineTracks` (`kill_line_tracks.go`). A line that makes ten
  poison or lethal commander damage is a kill, as `KillTracksNow` has it for
  the attack: Overrun on an infect Phyrexian Hydra
  (`judged-3d14927d-942-s1`).

Resculpt, Angelic Ascension, Ravenform, Secure the Scene and Gallows at
Willow Hill now declare the creature token they give the target's
controller, so none of them counts as clearing a blocker. The measurement is
in [the measurement](bot-measurements/6724-standing-grants-menace-poison-and-sturdy-races.md).

**Haste from an Equipment (#7736).** With `Config.KillEquipsHaste` (on,
`lethal_equip_haste.go`) a haste Equipment is a piece of the kill: cast
from hand it costs its cast and one equip (the card's `equip_cost`,
projected from its equip ability) and hastes the biggest creature the line
casts or the bot already has that cannot attack yet; an equip on offer onto
such a creature is a piece too. A creature the line casts joins at the size
its entry counters make it: the board's `creature_entry_counters`, then each
`creature_enters` row's `entering_counters`, each placement made bigger by
the board's new `extra_plus_one_counters` (Kami of Whispered Hopes' 1).
Doublers are left out. In judged-bbcc57bb-1742-s3 the bot now casts Kami,
then Swiftfoot Boots, and equips the 5/5 beside Grumgully for exactly 9.
`BaselineConfig()` turns it off.

### The swing that kills goes before a sweep (#6724, S75)

In two games the heuristic lost to the pin, its all-in swing already
killed a seat and it cast a sweep in its first main phase instead: Wrath
of God with three attackers facing a seat at 4 and no blockers. A sweep
cast after combat does what it would have done before it. With
`Config.SweepAfterKill` (on, `sweep_after_kill.go`), in the first main
phase, when the swing kills a seat (the kill search's count) and the
bot's pick is a sweep after which the swing kills fewer seats (the
creatures it removes neither attack nor block), and whose kill line
kills no more, the bot plays its best land drop or goes to combat
instead. A sweep that leaves the kill as it is (Olivia's Wrath clearing
every blocker and sparing the Vampires, Austere Command's artifacts and
enchantments) is cast as before. `BaselineConfig()` turns it off;
`heuristic-sweepfirst` seats today's heuristic without it.

### The swing that kills goes before development (#6724, S75)

In A 5022 sw (#3615 round 9) Craterhoof had resolved and 30-power
tramplers faced a seat on 12, and the bot cast Dryad of the Ilysian
Grove, Oracle of Mul Daya and Circuitous Route first; the game ended
before combat. With `Config.DevelopAfterKill` (on,
`develop_after_kill.go`), in the first main phase, when the swing kills
a seat and the bot's pick is a cast that does nothing for this combat,
the bot plays its best land drop or goes to combat, and casts it in the
second main phase. "Does nothing for this combat" is the kill search's
own test, `killPieceOf` nil (no burn, drain, cast-payoff fodder, pump,
haste body, can't-block, blocker removal or amplifier), and also: no
sweep (that is `SweepAfterKill`), no Aura, no pick of a creature or an
opponent's permanent, no triggered or activated row and no static row
that reads as a pump, a keyword grant or a rule on attacks, blocks,
damage or life (`onlyDevelops`), and, for a permanent, cast from the
hand (the view shows no rows on a card in the command zone or the
graveyard: The Ur-Dragon with Miirym out is cast first). A first
version that deferred every cast lost six judged positions (Olivia's
Wrath, Malakir Bloodwitch, Viscera Seer); this one loses none. With a
death payoff and a sacrifice outlet on the board, or a drain or ping
line in reach, the swing is not the turn's only kill, so nothing is
deferred (`do-not-sacrifice-the-commander`: Night's Whisper before
Viscera Seer drains the seat at 3). `judged-1e740b5f-1581-s0` (Alexios
into a seat at 1, Faithless Looting's flashback first) passes with it.

**A kill piece on offer still goes first (#7576).** `developAfterKill`
judges only the window's own pick, so once that cast was deferred every
other cast waited with it: on seed 7740207 Disrupt Decorum was deferred,
and Thundermaw Hellkite (haste) was cast after combat with a second seat
on 12 open to its 5 flying damage. With `Config.DeferCastsKillPiece` (on,
`kill_piece_first.go`), the bot makes the best other cast on offer above
the bar that `killPieceOf` reads as a piece of a kill line (a haste body,
burn, a pump, blocker removal), when the deferred card can still be paid
for after it; otherwise it plays the land or goes to combat as before.
With `Config.KillCountsEnterTokens` (on), a cast's creature tokens count
the bot's creature-enter damage payoffs in the kill search, one trigger
per token as a creature cast's body counts one, and such a cast is a
kill piece: Krenko's Command under Purphoros is 4 damage to each
opponent, not development (seed 7740607). `heuristic-without:DeferCastsKillPiece`
and `heuristic-without:KillCountsEnterTokens` turn them off.

**Nor does a spend that leaves the attack tax unpaid (#7210).** In seed
211001 otc-most-wanted went four turns heads-up against group hug behind
Sphere of Safety with 24 to 60 power and no attack: every first main
phase spent the mana on Sunhome's double strike, Olivia's counters and
new creatures, and combat came with nothing left for the {2} a creature.
With `Config.HoldTaxedKillMana` (on, `taxed_kill_hold.go`; needs
`KillPaysAttackTax`), in the first main phase, when the swing the
untapped mana pays for kills a seat that charges an attack tax (#7121's
count) and the pick is a cast or an activation whose mana would leave
too little for that swing to kill it, the bot plays its best land drop
or goes to combat instead. A kill line's own cast is the kill search's
to order, a board with a drain or ping kill in reach is left alone as
`DevelopAfterKill` leaves it, and a spend the swing can spare is made.
`BaselineConfig()` turns it off; `heuristic-spendsbeforetax` seats
today's heuristic without it.

**Heads-up, a taxed attack that does not kill is weighed against the
spend (#7210).** The owner's decision of 2026-12-23 is that this applies
only when the taxed seat is the last opponent. With
`Config.HoldTaxedSwingMana` (on, `taxed_swing_hold.go`; needs
`KillPaysAttackTax`) the bot compares two turns in its first main phase.
Spending first is the plan (or the one move) at its price, plus the attack
the mana left pays for. Attacking first is the attack all the untapped
mana pays for. Each side then adds the best casts, or the best activation,
its leftover mana still pays for after the tax. The attack is the one
`decideAttack` would declare (`dryRunAttack`), each attacker at its usual
price without the tax penalty, since the mana is counted itself, and
without the lethal bonus. When attacking first is worth more by
`PassThreshold`, the bot plays its best land drop or goes to combat, and
casts what it still can in the second main phase. A spend that fits beside
the tax changes no attack, so it is made. So is a spend that helps the
swing in a way its price does not show: a pump, an anthem, an Aura, a
removed blocker, a sweep, a pick of the opponent's permanent (the tax
itself), or a permanent that untaps lands. A hasty creature is counted in
the spend-first attack. `BaselineConfig()` turns it off;
`heuristic-spendsbeforeswing` seats today's heuristic without it.

`Config.LandBeforeKill` (on, same file) plays the turn's untapped land
drop before a kill line's cast. The kill search makes its line's first
move before any land-drop rule runs, so in `judged-3472ab9b-1034-s0` the
bot cast Craterhoof Behemoth from five Forests and a mana creature with
a Forest in hand; with the Forest first, six Forests pay for it, and
Llanowar Elves and Boreal Druid can attack under the +8/+8. (The judge's line,
Birds and Arbor Elf before Hoof for X=10, taps both creatures for the
mana and swings with six attackers instead of eight: 93 trample damage
against 101.) `judged-d76071dc-1665-s3` passes too, on its accepted land
drop. `BaselineConfig()` turns both off; `heuristic-nokillorder` seats
today's heuristic without either.

### Dead to the crack-back anyway: the swing is the only out (#6724, #6791, S75)

With one opponent left, the attack price weighs what each attacker is
worth at home (`keepValue`) and what a block costs it, and both assume
the bot lives to use what it keeps. `Config.DeadAnywayAttacks` (on,
`dead_anyway.go`) drops that assumption when it is false: when the
crack-back with every creature the bot can still keep home kills it
(`crackBackThreat`'s killers: the opponent swings everything, each
blocker stops one attacker), and the swing's unblocked power reaches the
opponent's life, every attacker with power goes at that opponent, the
biggest first. A misblock is then the bot's only way to win. A seat that
can't lose life or take damage is left alone, as is an attack that pays
a tax. `judged-127a9d40-2445-s0` (Kynaios and Tiro at 7 against Atraxa, a
7/7 land and a 3/2) and `judged-74ce2d84-1903-s1` (Hakbal at 11 against
14 flying power) pass with it. `BaselineConfig()` turns it off;
`heuristic-nodeadanyway` seats today's heuristic without it.

### Menace past a single blocker (#6610, S75)

The combat block model (`matchBlocks`, behind every "does the swing
kill" check: the push, the kill search, the race and the crack-back)
let any one blocker stop any one attacker, menace included. A menace
attacker at a seat with one untapped blocker was not a kill, so in
`judged-2f7be6bc-1300-s2` the bot, all-in at a seat on 4, opened with a
0/1 Plant and not the menace 5/4 that kills past the lone 2/2. With
`Config.MenaceBlocks` (on), a menace attacker that fewer than two of the
defender's blockers could block goes through (CR 702.111b). Two
blockers on one menace attacker are still not charged, so the model
keeps erring toward "not lethal". `BaselineConfig()` turns it off;
`heuristic-nomenaceblocks` seats today's heuristic without it.

### A mana engine is dear fodder for a sacrifice payoff (#6724, S75)

#6984 prices an optional "you may sacrifice X. When you do, <payoff>"
prompt as the payoff less X (`sacrifice_payoff.go`), which is what
flings Ziatora, the Incinerator's end-step sacrifice into a seat it
kills. Its cost of X is the board value plus what losing the card adds,
and the board value counts a mana creature as one source. In
`judged-2a7bade5-1417-s0`, with a seat at 2, the tapped Jegantha, the
Wellspring (five mana a turn) read as cheaper fodder than Lurking Green
Dragon, a 4/4 that could not attack. With `Config.PayoffManaEngines`
(on), the fodder is also charged a mana source for each mana past the
first its tap makes, as `ownPermanentKeep` counts a karoo, scaled like the rest
of the loss when it is dying or exiled anyway. `BaselineConfig()` turns
it off; `heuristic-nopayoffmana` seats today's heuristic without it.

### The bot's own attack pumps in its swing (#6724, S75)

#6608 taught the crack-back that an opponent's Goreclaw, Terror of Qal
Sisma pumps its team as it attacks. The bot's own swing did not know it:
in `judged-88b1c169-1161-s3` it held Goreclaw, Polukranos and a
Bristling Hydra back from a tapped-out seat at 10 behind Thalia and a
pro-creatures Aurelia. Unpumped, the two blockers stop 9 of 16; with
Goreclaw's +1/+1 and trample the swing connects for 12. With
`Config.OwnAttackPumps` (on, `own_attack_pumps.go`), every check that
asks what the bot's swing deals (`lethalCombatWith`: the all-in push,
the kill search, a finisher's kill, the sweep-after-kill test) first
adds the team pumps of the triggered rows that fire as their source
attacks (Fires `self_attacks` with a TeamPump), from attackers in the
swing only, in order, as `attackPumped` does for the crack-back. It
counts only while the attack is still to come: before combat, or in the
declare-attackers step while an attack or undeclare move is on offer.
After that the trigger has resolved and the view's numbers carry it.
`BaselineConfig()` turns it off; `heuristic-noownattackpumps` seats
today's heuristic without it. Goreclaw is the one card declaring such a
row today. Other attack triggers (Hellrider's damage, Edgar Markov's
counters on Vampires, Tectonic Giant's 3 to each opponent) declare
nothing yet. (Since then Hellrider's pings and Tectonic Giant's damage
are counted; see the two sections below.)

### Hellrider's pings in the bot's own swing (#6724, S75)

Hellrider deals 1 damage to the player each of its controller's
attacking creatures attacks, as the attack is declared and before any
block; with Torbran, Thane of Red Fell each ping is 3. The bot's swing
counted none of it. The card now declares
`{fires: creature_attacks, damage_defender: 1}` (ADR 0241's fourth
amendment), and with `Config.AttackPings` (on, `attack_pings.go`)
`lethalCombatWith` adds, for each such row the bot controls,
`damage_defender` for each attacker it declares, amplified as damage
from the row's source. The source need not attack, and a token put
onto the battlefield attacking fires nothing. As with the attack pumps,
it counts only while the attack is still to come. `firingRowYield` and
`Priced` read nothing from the row, so Hellrider's cast is priced as
before. `BaselineConfig()` turns it off; `heuristic-noattackpings`
seats today's heuristic without it.

### Tectonic Giant's attack damage in the bot's own swing (#6610, S75)

Tectonic Giant's "whenever this creature attacks … choose one" trigger
has a bullet that deals 3 damage to each opponent. The kill search never
counted it, so in `judged-1689e581-1531-s3` the bot cast Boros Reckoner
where Taunt from the Rampart, then the Giant's 3 and 9 power, killed a
seat on 11. The trigger now declares `{fires: self_attacks,
damage_each_opponent: 3}` and its damage bullet declares the 3 (the
exile bullet declares nothing, so the mode pick takes the damage). With
`Config.SelfAttackDamage` (on, `attack_pings.go`) `lethalCombatWith`
adds, for each attacker the bot declares, its own `self_attacks` rows'
`damage_each_opponent`, amplified as that attacker's damage. A token put
onto the battlefield attacking fires nothing, and the damage counts
only while the attack is still to come. The judged position's frozen
view was re-applied additively with the Giant's row and Taunt's
`opponents_cant_block`, as a live view has them; it passes, and
`TestTauntThenTectonicGiant` fails with the switch off.
`BaselineConfig()` turns it off; `heuristic-noselfattackdamage` seats
today's heuristic without it.

### Beastmaster Ascension's anthem in the bot's own swing (#6724, S75)

Beastmaster Ascension puts a quest counter on itself for each creature
its controller attacks with, and with seven or more its controller's
creatures get +5/+5. In `judged-1aa7416f-1626-s3` the Ascension had six
counters and the bot five untapped creatures against a seat on 7 with
three blockers: the attack makes every attacker at least 6/7 and kills,
but the bot read its 1/2 Spiders as they stood and cast Austere Command
on its own board. The trigger now declares
`{fires: creature_attacks, counter_anthem: {kind: quest, threshold: 7,
pump: {power: 5, toughness: 5}}}` (ADR 0241's amendment of 2026-12-21),
and with `Config.CounterAnthems` (on, `counter_anthem.go`)
`lethalCombatWith` adds the pump to the bot's attackers when the
source's counters are below the threshold and the creatures it declares
bring them to it. It is applied before the attack pumps, as its
controller would order the triggers so Goreclaw reads the bigger power.
A token put onto the battlefield attacking adds no counter but gets the
pump; an Ascension already at seven adds nothing, since the view's power
shows it; and, as with the attack pumps, it counts only while the attack
is still to come. With the kill seen, `SweepAfterKill` holds the wrath
and the bot plays its land. `BaselineConfig()` turns it off;
`heuristic-nocounteranthems` seats today's heuristic without it.

### Pings toward a kill (#6610, S75)

Walking Ballista's "Remove a +1/+1 counter from this creature: It deals
1 damage to any target" was never used in 99 windows of 24 logged games:
aimed at a player, a ping is priced at the counter it spends, and the
kill search counted casts only. A ping row is an activated row of the
bot's own whose declared target entry deals damage (or life loss), that
costs no mana, life or energy, and is paid with counters from its own
source (once per counter) or a tap of an untapped source that may tap
(once). With `Config.PingKills` (on), `pinger.go`:

- pings an opponent whose life its pings reach, in any window it holds
  priority, with the reason `ping kill: …`; in its own combat after
  blockers are declared it adds what its unblocked attackers will deal,
  so a blocked Ballista pings before it dies;
- in the kill search, counts the pings for the one seat closest to dead,
  with the creatures that pay for them with counters kept out of the
  attack;
- in a drain line, counts a free sacrifice outlet that pings (Goblin
  Bombardment) for its damage once per creature sacrificed, and aims the
  outlet at the seat the drain kills first.

Mystic Confluence's bounce mode now declares that it answers a creature
(as Unsummon does), so returning the bot's own creature is priced as the
loss it is: returning its own Sun Titan three times was the mode proxy,
3.00, above drawing three (2.40), outside any kill line.

Outside a kill, each counter was still priced on its own: the damage at
the player against one counter's power and toughness. Close to death a
seat's life is dear, so a 7/7 Ballista fired all seven counters at a
seat on 8 and left it on 1, with no creature left (#7362). With
`Config.PingsKeepTheBody` (on, `ping_body.go`), a ping at a player paid
with the +1/+1 counters of the bot's own creature is held unless it is
the `ping kill` above or the creature is dying anyway (#6682's
`DoomedCounters`). A ping at a creature or a planeswalker keeps its
price. Off is the arena's `heuristic-pingsspendbody`.

`BaselineConfig()` turns the pings off; `heuristic-nopings` seats today's
heuristic without them. The measurement is in
[the measurement](bot-measurements/6610-pings-toward-a-kill.md).

### A wipe that sets off the opponents' death drains (#6712, S75)

A sweep was priced by what it removes and by the wipe it no longer holds
([#6658](#a-wipe-kept-for-a-board-worth-wiping-6658-s75)). It was never
priced by what its deaths set off. With `Config.PriceSweepDrains` (on,
`sweep_drains.go`), a declared sweep that kills creatures (destroy,
damage, −N/−N or sacrifice; an exile or a bounce is no death) pays for
the life the opponents' declared death drains
([below](#death-drains-6610-6595-s75)) take from the bot. That is each
row's each-opponent loss and damage, times the deaths it sees (every
creature's for Syr Konrad and Blood Artist, its controller's own
otherwise), times one plus that controller's `death_extra_triggers`. A
target drain counts when the bot is the opponent closest to dead. The
triggers look back (CR 603.10a), so a payoff the sweep kills still
counts. The cast pays `LifeCostValue` of that loss and is refused when
the loss is the bot's whole life. Before this, the bot cast Wrath of God
at 8 life into an opponent's Syr Konrad and seven other creatures and
fell to 1 (lost game A 5018, #3615 round 9). Vengeful Bloodwitch
declares its target drain as Blood Artist does. A creature's own "when
this dies" drain declares `fires` `self_dies` (Kokusho, the Evening
Star's 5), and the sweep counts it for each opposing creature it kills.
A card in exile now carries its `purpose` in the view, as a hand card
does, so a cast from exile (Arcane Bombardment's copies, an adventure,
an impulse draw) is priced by what it does: before this, Bombardment's
free Blasphemous Act read as an undeclared spell and killed the bot at 1
life into Kokusho (`judged-6308e646-2362-s1`). `BaselineConfig()` turns it off. `heuristic-nosweepdrains` seats
today's heuristic without it.

Two more parts (#7090). With `Config.PriceActivatedSweepDrains` an
activated sweep, a planeswalker's minus, pays the same charge and the
same refusal, where before only a cast one did. With
`Config.PriceSweepAftermath` (`sweep_aftermath.go`) the sweep's price
gives each dying creature's own `self_dies` creature tokens back to its
controller's board (Wurmcoil Engine's two 3/3s), and each death_payoff
edict of a dying creature's controller (Dictate of Erebos, Grave Pact)
makes every other live seat sacrifice its cheapest creatures the sweep
leaves, both times one plus that controller's `death_extra_triggers`.
Before it, the bot used Elspeth, Sun's Champion's −3 at 21 life into
Teysa Karlov, Wurmcoil, Kokusho and Dictate (mixed 55205 B T16): it took
10 from Kokusho, its three Soldiers went to Dictate and four Wurms
killed it that round. `heuristic-noactivatedsweepdrains`,
`heuristic-nosweepaftermath` and, for both and #7085's price,
`heuristic-nocopysweeps` turn them off.

### A kill that sets off the opponents' death drains (#6917, S75)

#6712's price, for one death. With `Config.PriceKillDrains` (on,
`kill_drains.go`), a pick that kills an opposing creature (a removal pick
with no damage entry or one whose only entry is the token its controller
gets back, declared damage that is lethal, a fight it wins, a trigger's
ping) pays `LifeCostValue` of what the opponents' declared death drains
take from the bot when it dies: each death_payoff row that sees the death
(its controller's creature, or any creature's for Blood Artist and
Falkenrath Noble) adds its each-opponent loss and damage, and its target
drain when the bot is the opponent closest to dead, times one plus that
controller's `death_extra_triggers`; the victim's own `self_dies` drain
(Kokusho) counts too. A loss that is the bot's life refuses the pick.
Swords to Plowshares' life and Path to Exile's land mark an exile, which
is no death. Before this, Niv-Mizzet, Parun pinged creatures into
Falkenrath Noble under Teysa Karlov until the bot was dead (lost game
C 13011 sw, #3615 round 13). `BaselineConfig()` turns it off;
`heuristic-nokilldrains` seats today's heuristic without it.

### A kill priced less what the victim's own death makes (#6917, S75)

With `Config.PriceVictimDies` (on, `victim_dies.go`), the same kills are
worth less by the creature tokens the victim's own `self_dies` rows
declare for its controller: a printed number (Wurmcoil Engine's two 3/3s)
or a count its state gives (`tokens_counted`: Hangarback Walker's +1/+1
counters, Elenda, the Dusk Rose's power), each at the `CreatureValue` of a
token of the declared size, on the removal's scale (`RemovalConfidence`
× `removalBoost`), as a declared gift is (`net_removal.go`). An exile is
no death and keeps its full price. Before this, Feed the Swarm went at
Elenda at 24 power and made 24 lifelink Vampires (D 13005 ns), Generous
Gift went at a five-counter Hangarback Walker over a Mycoloth (C 13017
ns), and Wurmcoil Engine was the top pick of one-for-one destroy removal
in six games of six (#3615 round 12). Reveillark's returns are not
declared, so they are not counted.

`Config.PriceVictimSteals` (on, `victim_steals.go`, #7810) takes off the
same kills what a `self_dies` row that declares `steals` takes for the
victim's controller: the best creature on the battlefield that seat
doesn't control, at its board value, on the removal's scale. Keiga, the
Tide Star ("When Keiga dies, gain control of target creature") declares
it. Before this, bot58's games (#7810) killed Keiga twice with destroy
removal and its controller took a creature both times. In seed 580013
that was the bot's own Demolisher Spawn, and Keiga's seat won. An exile
keeps its full price. `heuristic-without:PriceVictimSteals` seats today's
heuristic without it.

`Config.PriceCountedTokens` (on) prices an activated row of the bot's own
whose tokens its source counts by the same token value: Twitching Doll's
"{T}, Sacrifice: a 2/2 Spider for each counter" was priced at a flat token
weight that knows no size, below the Doll, and never used (#6665). It now
pays for the sacrificed Doll and the tap like any purpose-priced row.
`BaselineConfig()` turns both off; `heuristic-novictimdies` seats today's
heuristic without either.

### A creature a -N/-N kills has died (#7086, S75)

With `Config.ShrinksAreDeaths` (on, `killedPicks` in `kill_drains.go`), a
pick whose declared -N/-N until end of turn kills an opposing creature is
one of those kills. Before, no pick with a pump was, so a -5/-5 on
Wurmcoil Engine was priced as if it left nothing, and one into Blood
Artist's drains as if it cost nothing. It dies when the shrink takes its
toughness (counters included) to 0 or less, which indestructible does not
stop (CR 704.5f), or down to the damage already marked on it, which
indestructible does stop (CR 704.5g, 702.12b). Several shrinks of one
creature add up (`StackShrinkPicks`), and a creature several picks kill is
charged once, since it dies once. A kill of an unblocked attacker gets
`CreditAttackerRemoval`'s credit too. A benefit is never a kill, nor is a
shrink with no declared amount (a -X/-X), nor one of the bot's own
creatures. `BaselineConfig()` turns it off; `heuristic-noshrinkdeaths`
seats today's heuristic without it.

### Living Death, by whose creatures come back (#6923, S75)

Living Death had no declared purpose and was cast at a flat 1.80. It now
declares a Sweep that sacrifices every creature (priced as any sweep,
with [#6712's drains](#a-wipe-that-sets-off-the-opponents-death-drains-6712-s75))
and `returns_graveyard_creatures`. With `Config.PriceMassReturns` (on,
`mass_return.go`) the cast adds each seat's returned board (its
graveyard's creature cards, as `ScoreEval` reads the change), and pays
`LifeCostValue` of the damage the opponents' declared `creature_enter_payoff`
rows deal the bot as those creatures enter: a payoff that survives the
sacrifice (Purphoros while it is not a creature) sees each of its
controller's returns, and a returning payoff (Witty Roastmaster) each of
the others, since they enter together (CR 603.6a), when its view carries its rows. A loss that is the
bot's life refuses the cast. Before this, the bot cast it right after
Day of Judgment had filled an opponent's graveyard, and six returns into
Purphoros and Witty Roastmaster killed two seats (lost game A 13012 sw,
#3615 round 13). `BaselineConfig()` turns it off;
`heuristic-nomassreturns` seats today's heuristic with the returns
priced at nothing.

A graveyard card's view carried no ability rows until #6699 (a face-up
one now does, and its own rows are read first), so a returning payoff
counted nothing at first. With `Config.RememberEnterPayoffs` (on,
`mass_return.go`) the policy keeps, for the game and seat, the
`creature_enter_payoff` damage each card name declared when it last saw
the card's rows (on the battlefield, in its hand or on the stack), and a
returning graveyard card with no rows of its own is read by its name: a
Witty Roastmaster that died to the Day of Judgment counts. A card never
seen with its rows (milled, or discarded from an unseen hand) still
counts nothing. The map is replaced on write, so a decision's state never
sees it change. `heuristic-noenterseen` seats today's heuristic with the
switch off.

**A return of the bot's own graveyard with nothing in it** (#7709,
`OwnReturnReadsGraveyard`, `own_graveyard_return.go`): a spell that
declares `ReturnsOwnGraveyard` (the sweep class it returns from its
controller's graveyard: Redress Fate's `artifacts_and_enchantments`) is
priced below passing when the bot's graveyard holds no such card, and its
miracle reveal ("Reveal Redress Fate for its miracle cost {3}{W}?") is
declined. With a card to return it is priced as before. Measurement:
[7709](bot-measurements/7709-own-graveyard-return.md).

### Death drains (#6610, #6595, S75)

An aristocrats deck kills by sacrificing creatures to its death
triggers. A judged window (`judged-ebe19919-1539-s0`) had Teysa Karlov on
the battlefield and Zulaport Cutthroat, Blood Artist and Carrion Feeder
in hand: cast all three and every sacrifice drains a seat for 4. The bot
cast Sorin. The catalog now says what one death does on twelve drains
(`lose_life_each_opponent`, `damage_each_opponent`, `life_gain`, a target
entry's `life_loss`), Teysa declares `death_extra_triggers` 1, and the
engine marks a "Sacrifice a creature:" row with no other cost
`sacrifice_outlet` ([ADR 0241's amendment](decisions/0241-how-often-a-trigger-fires.md#amendment-2026-12-15-what-one-death-does)).
With `Config.DeathDrains` (on), `death_drain.go`:

- adds a drain to the kill search: with a free outlet on the battlefield
  or among a line's casts, every creature the bot has after the line dies
  (fodder first, then payoffs, then doublers and the commander; the
  outlet never), each death draining through every payoff on the
  battlefield as it dies, times one plus the doublers. Each opponent
  loses the each-opponent drains, and the target drains finish the seats
  closest to dead first. The drain is the other way a line goes: its
  creatures die instead of attacking, so it is a kill when it ends more
  seats than the attack alone would;
- once the battlefield alone drains out more seats than the attack
  would, sacrifices to the outlet, the cheapest fodder first, with the
  reason `drain kill: sacrifice for the death triggers …`;
- aims a drain trigger's target player (Blood Artist) at the opponent
  closest to dead;
- prices a drain permanent's cast by one death's drain and life times
  the deaths it expects over its next two turns (one a turn while it has
  a creature, plus up to three tokens when it has an outlet), times its
  doublers, and adds the life those drains gain to Sanguine Bond's
  `life_gain` firings (`engine_yield.go`).

`BaselineConfig()` turns it off; `heuristic-nodeathdrains` seats today's
heuristic without it. The measurement is in
[the measurement](bot-measurements/6610-death-drains.md).

**"Another creature" payoffs (#6918).** Syr Konrad, the Grim, Pitiless
Plunderer and sixteen other payoffs fire only when *another* creature
dies, so their own death drains nothing. Their death_payoff row declares
`death_payoff_others_only`. With `Config.DrainOthersOnly` (on) the kill
search does not count such a row on its own source's death, sacrifices
those payoffs last among the payoffs, never sacrifices the last body that
still drains (`drainsWithout`), and a sweep's drain loss leaves the dying
payoff's own death out. Before this, the bot fed Konrad to Woe Strider
for a "1 each" drain he no longer made and left the target at 1 (lost
game A 13016 sw, #3615 round 13). `BaselineConfig()` turns it off;
`heuristic-noothersonly` seats today's heuristic without it.

**Life an opponent gains back per sacrifice (#6724).** Carmen, Cruel
Skymarcher gains her controller 1 life whenever a player sacrifices a
permanent. Her row declares `fires: opponent_sacrifice`, `life_gain: 1`
(the frequency #7023 added for Bloodroot Apothecary; her controller's
own sacrifices are left out, so it is a lower bound). In judged21's
`judged-521bde34-1496-s3` the bot, with Teysa, Bastion of Remembrance and
Spawning Pit out and Carrion Feeder in hand, sacrificed Teysa for a "2
each" drain kill at a seat on 2 with Carmen: the seat went to 1 and every
later sacrifice netted nothing. With `Config.DrainCountsSacrificeGain`
(on, `sacrifice_gain.go`) the drain count takes back from each opponent
its `opponent_sacrifice` life gain for every creature the count
sacrifices, and a creature outlet (Carrion Feeder) can die to another
outlet that stays (`spareOutlets`; one outlet is always kept). The bot now
casts the Feeder ("lethal line: Carrion Feeder kills heuristic1") and
sacrifices it before Teysa. `BaselineConfig()` turns it off;
`heuristic-blindsacgain` seats today's heuristic without it.

**A leave trigger's returns drain too (#7737).** Reveillark's leave
trigger declares `fires` `self_leaves` and a `graveyard_return` of two
creature cards with `max_power` 2. With `Config.DrainCountsReturns` (on,
`drain_returns.go`) the death count brings the bot's graveyard creature
cards the return can take into the count as pending bodies, each card
once, drain payoffs first: they join when their returner dies, as many as
its returns times its death multiplier (Teysa's extra trigger), and die
after it. A returned body's own return is not counted, so the count ends,
and a returner dies first of its rank. In judged-ef0fdf40-1387-s3 the bot
now sacrifices Reveillark to Carrion Feeder under Teysa: Blood Artist,
Cruel Celebrant and Elas il-Kor come back and drain heuristic0 out from 12.
`BaselineConfig()` turns it off.

**The outlet's own death (#6724).** Carrion Feeder's "Sacrifice a
creature" can sacrifice the Feeder itself. The count above keeps one
outlet back, so in judged34's `judged-298702df-1662-s0` the bot passed
with the last opponent on 2: Typhoid Rats, then the Feeder, are two
Vindictive Vampire triggers. With `Config.DrainCountsOutletDeath` (on,
`outlet_last_death.go`), when the ordinary count finds no kill, a second
count ends with the outlet sacrificed to itself. It takes only as many
deaths as the kill needs, so an "another creature" payoff is still there
for the last one, and it needs the self-sacrifice to be a legal move, so
"sacrifice another creature" outlets are left out. It reads the
battlefield only, not a line that casts a piece first. `BaselineConfig()`
turns it off; `heuristic-without:DrainCountsOutletDeath` seats today's heuristic without
it.

**What a drain kill counts and refuses (#6610).** With
`Config.SacrificeKills` (on, `sac_kill.go`), the drain kill above:

- counts the creature tokens a creature's own death makes (Elenda, the Dusk
  Rose, Hangarback Walker) as fodder, at most 100. The counters the other
  deaths put on Elenda are added first, so she is sacrificed last of the
  fodder. A body whose own death row pays (Pitiless Plunderer) goes after
  the plain ones;
- neither counts nor sacrifices a creature that would be exiled instead of
  dying, or whose death triggers nothing (Rest in Peace, Kalitas,
  Hushbringer, read off the rows' `stops_deaths`). Leyline of the Void
  exiles cards only, so tokens still count;
- leaves out a seat that can't lose life or be damaged, one whose own Blood
  Artist gains it life on each death, and one with hexproof unless the
  each-opponent drains alone kill it;
- is refused when the deaths would kill the bot first: the outlet's life
  cost, an opposing Syr Konrad, or a payoff of its own that must draw (each
  draw is counted as a life too, for Midnight Reaper).

`BaselineConfig()` turns it off; `heuristic-nosacrificekills` seats today's
heuristic without it. The measurement is in
[bot-measurements](bot-measurements/6610-what-a-drain-kill-counts.md).

**A drain that wins the game, at any window (#6610).** The drain kill
above starts only in the bot's main phase with an empty stack, and counts
the creatures on the battlefield. With `Config.DrainWinsNow` (on,
`drain_win.go`), whenever the bot has priority and a free outlet's
sacrifice is on offer, it plays the sacrifices through once: fodder
(tokens first), then each creature whose `self_dies` row makes creature
tokens and those tokens, the ones that grow with each death
(`source_counters`: Elenda, the Dusk Rose) last, then the payoffs, then
the doublers and the commander. When every opponent left is dead before
the bodies run out it makes the first sacrifice, with the reason `drain
win: …`. It spends the whole board, so a kill that leaves an opponent is
not one; that stays with the drain kill.

The count errs toward "not a win". Triggers on the stack count nothing,
one death's targeted drains all go to one opponent, what the opponents
gain per sacrifice, death or entering creature comes first, and the
outlet's life, the opponents' drains and the bot's own death draws must
leave it alive with a library. A payoff with no declared amount and an
outlet's ping count nothing. A creature whose death a declared row stops is
left out, and so is a seat with hexproof from the targeted drains. For a
board the wire doesn't show, after a sacrifice that left no drain on the
stack and no opponent lower the bot makes no other that turn: such a board
costs it one creature. The count is one pass of at most 200
deaths, not a search. `BaselineConfig()` turns it off;
`heuristic-without:DrainWinsNow` seats today's heuristic without it. It is
measured in [6610-drain-that-wins.md](bot-measurements/6610-drain-that-wins.md).

### Kills that need another card's trigger (#6610, S75)

Three kills the bot missed because the damage came from a trigger. Each
switch is on in `DefaultConfig()` and off in `BaselineConfig()`; the
measurement is in
[the measurement](bot-measurements/6610-kills-through-another-cards-trigger.md).

- `Config.ForcedDrawKills` (`forced_draw_kill.go`): a cast that makes an
  opponent draw counts, in the kill search, what the draw punishers on the
  battlefield take from it (Blood Pact at a Spiteful Visions player). It
  counts no draw past the seat's library or draw limit, and does not see a
  draw the opponent replaces. `Config.SpellKillFirst` ranks a line whose
  cards kill without the attack above one that needs it.
- `Config.ReflectedDamageKills` (`reflected_damage.go`): with Wrathful
  Raptors or Wrathful Red Dragon out, the swing's damage is at least its
  Dinosaurs' or Dragons' power less the most each blocker can save, its
  toughness less the power it hands back. It is not counted against a
  blocker with first strike or a player with hexproof, shroud or
  protection. The triggers then aim at the attacked seat they can finish.
- `Config.PunisherKillsSeat` (`attack_punisher_seat.go`): a seat that an
  opponent's attack-count trigger kills (Aurelia, the Law Above's 3 at the
  fifth attacker) is sent no attacker when the attack reaches the count
  without it. Never when the damage would kill the bot too.

### Every creature's death, and a counter doubling (#6595, S75)

Blood Artist, Falkenrath Noble and Syr Konrad fire on every creature's
death, not only the bot's, and now say so (`death_payoff_any_creature`).
With `Config.DeathsAnyCreature` such a drain's yield, and the life it
gains for Sanguine Bond's `life_gain` firings, also count the opponents'
creatures the bot expects to die: one a turn over its next two turns
while they have one. Bristly Bill, Spine Sower's "{3}{G}{G}: Double the
number of +1/+1 counters on each creature you control" declares
`doubles_team_counters`, and with `Config.PriceTeamCounters`
(`team_counters.go`) it is worth the counters it puts, each at a
creature's Power and Toughness weights, times the counter doublers the
bot controls, and less than passing with no counter to double
([ADR 0241's second amendment](decisions/0241-how-often-a-trigger-fires.md#amendment-2026-12-16-every-creatures-death-and-a-counter-doubling)).
`heuristic-noengines6` seats today's heuristic with both off. The
measurement is in
[the measurement](bot-measurements/6595-every-creatures-death-and-a-counter-doubling.md).

### Lifelink blockers in a kill (#6727, S75)

Every check that asks whether a swing kills a seat (`lethalPush`, the
trim's `committedKill`, the kill search's `lethalCombat`, the finisher)
compared the damage past the seat's best blocks with its life. A
blocker with lifelink gains its controller the damage it deals, whatever
it blocks (CR 702.15b), so the seat's best defence always includes it.
With `Config.LifelinkBlocks` (on, `lifelink_blocks.go`), `unblockedPower`
and `lethalCombat` report the seat's net loss: the damage through, less
the combat damage (twice with double strike) of each untapped lifelink
creature of the seat that could block one of the attackers and is not
kept off by that attacker's protection. It only makes a kill rarer.
`BaselineConfig()` turns it off; `heuristic-nolifelinkblocks` seats
today's heuristic without it. The measurement is in
[the measurement](bot-measurements/6727-lifelink-blockers-in-a-kill.md).

### The all-in push: priced by the kill, and kills by commander damage or poison (#6726, #6728, S75)

When `lethalPush` says the whole swing kills a seat, each attacker at
that seat got `LethalBonus` on top of its ordinary `attackValue`. That
price still charged what a block saves the defender, the attacker's
power at `MarginalLife(def.Life)`, and near zero life that is more than
the bonus. With eleven 6/6s against a seat on 2 with two blockers, every
attack priced about −2 and the bot passed. Under an attack tax, the
bigger the attacker the worse it priced, so the bot paid for a 1/1 and a
3/3 over a 49/47 trampler. With `Config.PushByKill` (on,
`push_value.go`), an attack at a seat in the push is worth
`LethalBonus` plus what it adds past the seat's best blocks to the
attackers already declared there (`lethalCombat` with and without it),
less the attack tax.

The trim keeps the seat that needs the least so that the rest can make a
second kill, but that price credited each attacker with all the damage
it adds, and the focus bonus grows with power, so the biggest attacker
went first: Yahenni (15) alone at a seat on 2, while one 2/2 killed it
and the other 25 power killed an open seat on 24. With
`Config.PushLeastPower` (on, `push_least.go`, #6773), an attacker at
the push seat is credited only with the damage the seat still needs,
less `PushOverkill` (0.05) per point past it, and gets no focus bonus,
so the attacker that just makes the kill goes and `lethalPush` finds
the second kill in what is left. A kill by commander damage or poison
keeps the old price. `heuristic-pushbiggest` seats today's heuristic
without it.

That charge had no ceiling, so a huge attacker that was the only one
able to make the kill was priced below passing. In judged38's seed
1380101 (#3615) a 1535/1535 trample, menace Mossborn Hydra was the one
attacker that got past a seat's four untapped blockers to its 26 life:
charged 1509 × 0.05, it came to −42, and the bot sent three attackers
without trample into the blockers and kept the Hydra home.
`Config.PushOverkillCapped` (on, `push_value.go`'s `overkillCharge`)
caps the charge at half of `LethalBonus`, so the smallest attacker that
makes the kill still goes first and any attacker that makes it is priced
well above a pass. `heuristic-overkilluncapped` seats today's heuristic
without the cap.

`lethalPush`, the trim and the winning swing counted only life. With
`Config.KillTracksNow` (on, `kill_tracks.go`), a seat also dies to the
swing when one of the bot's commanders gets enough damage past all of
the seat's blockers to reach the commander-damage limit (CR 704.6c,
903.10a), or when its infect and toxic attackers put enough poison past
them (CR 704.5c). A seat whose life can't make it lose can still die
this way. `BaselineConfig()` turns both off. In the arena,
`heuristic-nopushbykill`, `heuristic-nokilltracks` and
`heuristic-nopushfixes` (both off) seat today's heuristic without them.
The measurement is in
[the measurement](bot-measurements/6726-the-all-in-push-priced-by-the-kill-and-kills-by-commander.md).

### First strikers in the trample bound (#6729, S75)

`trampleBound`, the lower bound on what a swing with tramplers puts
through a seat's best blocks, credited every first-strike blocker facing
a trampler without first strike with the trampler's whole power,
because first strikers can kill it before it deals damage. It did so
even when they could not: Danitha and Thalia, 2 first-strike damage
each, were each credited with a 7/7, and a swing that put 19 through a
seat on 12 read as 9. With `Config.FirstStrikeTeam` (on, `trample.go`),
a first striker holds a trampler in full only when the first strikers
able to block it can kill it together (their power reaches its
toughness, or one has deathtouch, and it is not indestructible).
Otherwise each absorbs its toughness like any blocker (CR 510.1c-d,
702.19b). The race's free-block bound keeps the old rule.
`BaselineConfig()` turns it off; `heuristic-nofirststriketeam` seats
today's heuristic without it. The measurement is in
[the measurement](bot-measurements/6729-first-strikers-in-the-trample-bound.md).

### What you see in the reasons and the trace

The decision's reason names what the plan did:

| Reason | Meaning |
|---|---|
| `plan: Arcane Signet → Ornithopter of Paradise (+2.76)` | The plan, in cast order, and its value. The first name is the move made now. |
| `plan: Harmonize → Harrow at the end step (+…)` | A held member is named "at the end step". Held members come last, so if the first name is held, every member is, and the bot passes. |
| `plan: held for the end step before my turn: Harrow (+…)` | A lone instant that a plan held earlier this turn, held again. The bot passes. |
| `two turns: Explosive Vegetation now, then Arcane Signet → Tatyova, Benthic Druid (+6.19) over Oracle of Mul Daya now, then Explosive Vegetation (+5.36)` | The two-turn comparison: the line taken, then the line it beat. Each total counts next turn at the discount. |
| `cast idle mana source, leftover mana (+0.00)` | The idle late rock. |
| `tax: keep the mana for Ornithopter of Paradise (+1.96) over a card for its owner (−0.90)` | A tax declined to keep the plan's next spell ("a token" for a Smothering Tithe). `tax: pay it; …` is the other way round. |
| `hold up: 3 mana for Teferi's Protection (+9.70) over plan: Puresteel Paladin → Hammer of Nazahn (+4.80), Puresteel Paladin first` | Mana kept open for an instant ([Mana held up for an instant](#mana-held-up-for-an-instant-6596-s75)): the reserve and its value, the decision it replaced, and the cast made first with what is left. With no cast named the bot passes. |

Each move's own price in `Rank` is unchanged, so the candidate list in
[Show bot reasoning](#show-bot-reasoning) and the decision log reads as
it always did. A window that chose a plan also has `trace.plan`: the
members in cast order, each with `index` and `label`, and `held: true`
on a held instant ([Decision log](#decision-log)).

### The knobs, and measuring the plan

Each rule is a `heuristic.Config` field. Each is on in `DefaultConfig()`
and off in `BaselineConfig()`:

| Field | Default | What it turns on |
|---|---|---|
| `PlanTurnMana` | on | The plan itself (§1–§4, §6, §7). |
| `PlanMaxCards` | 10 | How many cards the search considers. |
| `PlanLandDropsAsRamp` | on | Extra land drops order with the mana (§4, 2026-10-08). |
| `PlanFilterLands` | on | Filter lands modelled as filters (§2). |
| `PlanRestrictedMana` | on | Restricted mana counted for the casts it admits (§2, 2026-10-16). |
| `PlanLandRefunds` | on | Lands a spell untaps counted as mana back, and such a spell paid with lands (#6767). |
| `PlanOneShotRefunds` | on | A Treasure may pay for a spell that untaps lands worth its whole cost (#7628). |
| `PlanSweepBeforeLoot` | on | In a set the mana pays for either way, a declared sweep goes before the draw whose discard may take it (#6767, `plan_sweep.go`): Damnation, then Faithless Looting. |
| `PlanEnterTreasures` | on | The Treasures a permanent makes as it enters may pay for the casts after it, in a set nothing else pays for (#7871). |
| `PlanTriggerMana` | **off** (off in both) | Triggered mana (`trigger_adds`) counted on each source (#4770). |
| `PlanRockTwoTurns`, `PlanNextTurnDiscount` | on, 0.75 | The two-turn comparison. |
| `PlanCommanderEngine` | 0.50 | In the two-turn comparison, the commander's cast counts its price again at this share, in whichever turn a line casts it (#6655, `rocknow.go`). The commander is the deck's engine, so landing it a turn earlier is worth more than a body's turn: the commander on curve beats a rock and a two-drop, and a rock that puts it out a turn early beats a two-drop. The arena's `heuristic-nocommanderengine` turns it off. |
| `PlanRockFundsSet` | true | A late mana rock (priced below zero, no open deficit) in a pair with one other cast, not a sweep, that the bot can pay for only with the rock first counts at 0.10 instead of its own price (#7484, `plan_rock_funds.go`): Arcane Signet off two Swamps, then Vihaan, Goldwaker off the Mountain, Commander's Sphere and the Signet, beats Vihaan alone with the Signet stranded. A pair the bot can pay either way, and any set of three or more, keeps the rock's price. The arena's `heuristic-rockfundsnothing` turns it off. |
| `PlanCastPayoffsFirst` | true | A turn-plan permanent with a triggered row that pays on each spell the bot casts (`cast_payoff`, or `fires: you_cast`) goes before the members it pays on, unless a sweep in the window would remove it (#7622, `plan_cast_payoff.go`): Guttersnipe before a burn spell, Sunbird's Invocation before Karn and Jace. A set that order can't pay for is tried in §4's order. |
| `PlanCostCuts` | true | A turn-plan set the bot can't pay for at today's prices is tried again with its cost reducers first and the later members at the price they leave (#7614, `plan_cost_cuts.go`): Goreclaw, Terror of Qal Sisma, then Polukranos for {G}{G}. It reads the reducer's `ability_rows[i].discounts` and the spell's `purpose.affinity_for`. A set the bot can pay for today keeps its order, and a token the reducer makes is not counted. `heuristic-without:PlanCostCuts` turns it off. |
| `PlanDiscountTwoTurns` | true | The two-turn comparison weighs a permanent that makes a card the bot holds cheaper, next turn's casts charged less under it (#6659, `plan_early.go`): Goreclaw, Terror of Qal Sisma now, and Phyrexian Hydra for {2} less next turn. It never puts off a spell that targets or removes something. |
| `PlanLandfallTwoTurns` | true | While a land drop is left, the two-turn comparison weighs a permanent with a landfall payoff against the turn's line, less this turn's trigger when it waits (#6659, `plan_early.go`): Tatyova, Benthic Druid before Wurmcoil Engine and before the land. |
| `PlanCountedDrawsLast` | true | A turn-plan member whose draw is counted over the bot's creatures goes after the creature members that add to the count (#6655, `plan_counted_draw.go`): Armorcraft Judge after the dorks Grumgully, the Generous puts a counter on, Shamanic Revelation after the creatures. A creature whose counted draw reads its own +1/+1 counter counts itself. The arena's `heuristic-nocounteddrawslast` turns it off. |
| `PlanHandDiscardsLast` | true | A turn-plan member that discards the bot's whole hand (`discards_hand`: Windfall, Wheel of Fortune) goes after every other member (#7634, `plan_hand_discard.go`): two mana rocks and Lightning Greaves, then Windfall. Only the order moves, not a price, and a spell that also sweeps the board (Apocalypse) keeps a sweep's place. `heuristic-without:PlanHandDiscardsLast` turns it off. |
| `PlanEnterPayoffsFirst` | true | A turn-plan member whose triggered row is a declared creature-enter payoff (Impact Tremors, Purphoros) goes before the creature and creature-token members it pays on, and moves up to the earliest class of such a member that adds no mana (#7589, `plan_enter_payoff.go`): Impact Tremors, then Goblin Rabblemaster, so the Tremors deal 1 to each opponent for it (seed 7740606). A set the new order can't pay for keeps §4's order. `heuristic-without:PlanEnterPayoffsFirst` turns it off. |
| `PriceCastEngines` | true | A cast is credited with the bot's own "whenever you cast a <kind> spell" rows it sets off, and the turn plan casts a permanent with such a row before the spells it fires on (#6696, `cast_engines.go`). |
| `LandSpendRocks` | true | The land drop's spend search (`land_spend.go`, `land_two_turns.go`) pays for a mana permanent cast this turn first and counts its mana for the spells after it (`castAddsMana`: a Signet, a Talisman, Arcane Signet), and reads a land's `trigger_adds` mana (Wolfwillow Haven), #7050. Forest, Gruul Signet and Bello off the Signet now beats Temple of Abandon on turn 3. Next turn's set in the two-turn rule still reads a rock as a spell. The arena's `heuristic-nolandspendrocks` turns it off. |
| `IdleLateRocks` | on | The idle late rock (ADR 0126 §2). |
| `IdleRockPastWaits` | on | A move the window does not make (an instant or an instant-speed activation, which waits for the end step) no longer vetoes the idle late rock; it keeps its mana (#6754, `idle_rock_waits.go`). |
| `PlanWeighTaxes` | on | An opponent's tax weighed against the plan. |
| `PlanHoldInstants` | on | Held ramp and draw instants, and Harrow as a member (§5). |

Two [arena](#arena) contestants measure the plan:

- `heuristic-noplan` is `DefaultConfig()` with `PlanTurnMana` off. It
  measures the plan alone, and every plan rule above except the idle
  late rock is off with it.
- `heuristic-baseline` is the heuristic as it priced cards before S66,
  with every rule above off ([The old prices, kept runnable](#the-old-prices-kept-runnable)).

The arena's Turn mana section reports stranded mana and plan misses for
each contestant ([Reading the report](#reading-the-report)). The
acceptance bars P1 to P7, and how the final run met them, are in the
ADR's [Measurements](decisions/0136-planning-the-turns-mana.md#measurements).

## An attached permanent is priced once, by its role (#727)

An Equipment's +2/+2 arrives on the wire as its host's `power` and
`toughness` — the projection is post-layer — so a board evaluation that
also charges `w.Permanent` for the Equipment has paid for the same
+2/+2 twice. [ADR 0036](decisions/0036-attachments.md) named that
double count when attachments shipped and asked for "score it zero",
and zero is too broad: a Pacifism scored at zero is a removal spell the
bot can see no reason to cast.

So an attached permanent is classified ONCE, by **what it is doing**,
and priced by that role. The classification is
`heuristic.AttachmentRole`, and it reads the HOST rather than the card:
a policy may not hold a `*game.Game` ([ADR 0033
§3](decisions/0033-ai-bot-seat.md)) and so cannot open a `CardDef` and
inspect its `StaticAbility` list — but it does not need to, because
every one of those statics has already run and left its mark on the
host's projection. No card name appears anywhere in the split, which is
what makes it work for the next Aura nobody has written yet.

| Role | How it is recognised | What it is worth on its own line |
|---|---|---|
| **buff** — Equipment, `+N/+N` Aura | the default: attached to a permanent, no control change, no restriction | `AttachedEquipment` (0.60) for an Equipment or Fortification, which survives its host and can be moved; `AttachedAura` (0.10) for an Aura, which cannot. **The boost itself is on the host.** |
| **restriction** — Pacifism, Arrest, Faith's Fetters | the host carries a neutralising `restrictions` token (`cant_attack`, `cant_block`, `cant_activate`, `cant_activate_mana`) and is controlled by somebody else | **the host's neutralised value** — exactly what `CreatureValue`'s restriction discount took off the host's controller, credited back to the seat that cast the Aura |
| **control** — Control Magic, Mind Control | the host's `controller` is the attachment's controller while its `owner` is somebody else | **nothing.** Layer 2 has already moved the creature onto this seat's ledger; the ordinary creature pass counts it there |
| **curse** — Curse of Opulence | `attached_to.kind` is `player` | its own permanent, unchanged — there is no host permanent for the value to ride |

`cant_be_blocked` is deliberately not a neutralising restriction. It is
carried on the attacker but restricts the DEFENDER, so a Whispersilk
Cloak or an Aether Tunnel makes its host *better*, and discounting the
host for it would have the sign backwards. The combat planner already
reads it where it belongs — `couldBlock` in `combat.go` will not pair a
blocker against it — so the attack and block plans see it even though
the board evaluation charges nothing for it either way.

**The restriction discount is the other half, and it is what makes
removal Auras castable.** `CreatureValue` used to ignore
`CardView.Restrictions` entirely, so a pacified 5/5 was worth exactly
what it was worth the turn before and the only thing Pacifism changed
about the bot's score was the 1.20 the Aura cost it as a permanent —
casting removal made the bot's own evaluation go *down*. Each
restriction is now a multiplier (`CantAttack` 0.45, `CantBlock` 0.70,
`CantActivate` 0.80) and they compose, so Pacifism leaves about 31% of
a creature and Arrest about 25%. The debit lands on the host's
controller and the matching credit on the Aura's, so the ledger
balances: a removal Aura is worth exactly the creature it is holding
down, no more.

The two soft edges are deliberate and both are cheap. A buff Aura on a
creature this seat stole with something *else* reads as control and is
priced at 0 rather than 0.10. A second restriction Aura on an
already-pacified creature claims the same neutralised value as the
first — a board where two seats have spent two cards answering one
creature, and over-rating their answers is not a decision anyone is
worried about.

## The curated decks

Curated, not generated, and **every card in them is covered by a
build-failing test**: a card whose oracle ID has no registered effect
spec fails the build, with the back-face keys of double-faced cards
explicitly rejected so a card does not count as covered because its
back face registered. Without that test "curated" would rot the first
time a spec was refactored.

| ID | Name | Commander | Archetype |
|---|---|---|---|
| `mono-red-aggro` | Forge and Fury | Purphoros, God of the Forge | Aggro (R) — Goblins and tokens: every creature that enters is 2 damage to each opponent from Purphoros, and more from the pingers behind it. It was `izzet-aggro` (Raid and Ransack) until [#3071](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3071); the old ID still resolves to it |
| `simic-ramp` | Deep Roots | Tatyova, Benthic Druid | Ramp-stompy (UG) — landfall: extra land drops every turn, a card off each with Tatyova, and landfall payoffs that turn the lands into mana, tokens and threats |
| `esper-control` | The Long Answer | Y'shtola, Night's Blessed | Control (WUB) — big spells: every noncreature spell of mana value 3 or more drains each opponent, so the answers also win the game |
| `mono-black-aristocrats` | Body Count | Syr Konrad, the Grim | Aristocrats (B) — death triggers: sacrifice creatures for value, drain the table each time one dies, then reanimate the best of them |
| `mono-green-stompy` | Stampede | Goreclaw, Terror of Qal Sisma | Stompy (G) — ramp into oversized creatures a turn early; Goreclaw makes every big spell cheaper and every big attacker hit harder |
| `mono-white-weenie` | Strength in Numbers | Adeline, Resplendent Cathar | Weenie (W) — cheap white creatures and tokens; Adeline makes a Human every time you attack, and anthems turn the swarm lethal |
| `boros-voltron` | Armed and Dangerous | Aurelia, the Law Above | Voltron (RW) — twenty-one Equipment and four Auras on one big flier, protected by instant-speed answers |
| `wubrg-dragons` | Dragon Hoard | The Ur-Dragon | Tribal (WUBRG) — nineteen Dragons that The Ur-Dragon makes cheaper and turns into cards and free permanents. The one built-in deck with a companion: Jegantha, the Wellspring waits outside the game ([ADR 0172](decisions/0172-companion-a-card-outside-the-game.md) decision 8) |
| `mono-blue-artifacts` | Thopter Swarm | Sai, Master Thopterist | Artifacts (U) — cheap artifacts and mana rocks; every artifact spell is a flying Thopter from Sai, and spare Thopters become cards |
| `izzet-spellslinger` | Spell Echo | Veyran, Voice of Duality | Spellslinger (UR) — burn, card draw and counterspells behind creatures that reward each spell; Veyran makes every one of those rewards trigger twice |
| `orzhov-aristocrats` | Grave Dividends | Teysa Karlov | Aristocrats (WB) — tokens to sacrifice and drains on every death; Teysa makes each death trigger fire twice and gives the tokens lifelink |
| `gruul-counters` | Growing Pains | Grumgully, the Generous | Counters (RG) — +1/+1 counters: Grumgully and the counter doublers make every creature enter bigger, and the Hydras keep growing |

The decks are "upgraded precons" ([#2436](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2436)):
fetchlands and dual lands, but few tutors and little fast mana (Sol
Ring everywhere, Ancient Tomb only in mono-black), and each one
teaches the single mechanic in its row above.
Every non-basic card is graded `full` in the catalog, apart from any
minor caveats named in `internal/decks/full_test.go` (none since
[#3844](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3844) made
Path of Ancestry and Delighted Halfling, the last two, full), and that
test fails the build when a card falls below it. A saved table setup
names a deck by ID, so it seats the current list.

The three added by [#554](https://github.com/krakenhavoc/cmd_and_ctrl/issues/554)
(Stampede, Strength in Numbers, Armed and Dangerous) are held to a
stricter bar than the four above: every non-basic card in them is graded
`full`, with no entry on the minor-caveats list.

Dragon Hoard (`wubrg-dragons`, added for ADR 0172 decision 8) is held to
the same bar: all ninety non-basic cards, and Jegantha, are graded
`full`. It is the only deck whose commander is five-colour, which is
what lets it carry Jegantha as its companion: the companion must fit
the commander's colour identity. Jegantha's condition (no card in the
starting deck has more than one of the same mana symbol in its mana
cost) shaped the list, so there is no Wrath of God or Sun Titan in it.
`Deck.Companion` is written as a `Companion:` section by
`Deck.Decklist`, so the bot seat and a human picking the deck both seat
it through the same pipeline a pasted list runs, and the heuristic is
offered the `companion` special action like any seat with one.

The last four (Thopter Swarm, Spell Echo, Grave Dividends, Growing
Pains) are #554's second round, for the gaps it still listed: no
mono-blue deck, no second aristocrats or control option, and no
precon-style theme such as spellslinger. Each is in a colour or colour
pair no other deck uses, and each is held to the same bar: every
non-basic card graded `full` (72, 79, 78 and 80 cards), and every
instant declaring what it answers.

Each is exactly 100 cards: one commander and ninety-nine mainboard.
Deck IDs are wire values and will not be renamed.

All twelve are in the picker. The `placeholder-mono-red` stand-in that
sub-PR 4 shipped — a commander and ninety-nine Mountains — is gone
from it.

**A bot deck runs the identical pipeline your upload runs.** The
server holds the decklist as plain text — the same bytes you could
paste into the upload box — and then parses, resolves and validates it
against the same Scryfall index, so there is no second legality path
to keep in sync.

Not built: **combo**, which is out on principle — a bot
executing a combo line is a bad experience for the table regardless of
how well the catalog supports it.

---


### The Standard decks

[ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md)
slice 1 added two curated **Standard** decks (`server/internal/decks/standard.go`),
so a person can sit down at a Standard table against a bot. They are sixty
cards with no commander, mono-coloured, and built from Foundations cards only.
They are kept apart from the Commander catalog: `decks.All()` and `decks.IDs()`
are still the Commander decks, `decks.In(format)` is one format's, and
`decks.Every()` is what the pickers serve, each row naming its format. A deck
is offered only at tables of its format.

| ID | Name | Archetype |
|---|---|---|
| `standard-goblin-rush` | Goblin Rush | Aggro (R): cheap Goblins from turn one, Krenko to double them, and burn for the last points of damage |
| `standard-overgrowth` | Overgrowth | Stompy (G): mana Elves into creatures bigger than the other side's, with pump spells and Overrun to end it |

Every non-basic card in them is in the catalog and graded full, with no
minor-caveats list (`standard_test.go`), and the lists are legal by the numbers
offline (sixty cards, at most four of a name). **The card pool is not checked
in CI**: `deck.Validate` reads `legalities.standard` from the Scryfall dump,
which CI does not have. Run
`CMDCTRL_SCRYFALL_DUMP=… go test ./internal/decks/ -run RealDumpStandard -v`
after touching a list, and after a rotation or a ban. A deck that rots fails
at `Load`, where a player's upload would, and the fix is a new list.

The model tiers' primer names the game: a Standard deck's says two players,
sixty cards, twenty life and no commander (`model.DeckProfile.Format`). A
Commander deck's primer is unchanged.

### The draft bot

The booster-draft bot lives in `server/internal/draft`, not in `aiseat/`:
`rating.go`, `picker.go` (`BotPicker`) and `botdeck.go` (`BuildDeck`). What it
does and its measure (`TestTheDraftBotMeasure`, at least 19 of 20 seeded
drafts sane) are in ADR 0222, §7 and "Draft bots as built". Two build rules
were added when the packs took the published play-booster shape (#5916),
which has fewer commons and so fewer creatures to draft. Both follow from the
deck shape the ADR already gives the build (at least `MinDeckCreatures`, 13,
and at most `MaxTopEnd`, six cards of five mana or more):

- **The top end is kept for creatures.** If the deck can reach 13 creatures
  only by playing dear ones, the top-end slots those creatures need are not
  given to dear noncreature spells. A five-mana Aura no longer takes the slot
  a six-mana creature needs. A deck that needs more than six dear creatures
  still plays them, because the creature count comes first, as it did before.
- **A splash can supply creatures.** If the two colours have fewer than 13
  creatures, the build tries a splash for them before the creature slots give
  way. It takes the third colour with the most creatures it could splash, up
  to the shortfall and at most `SplashCards` (three). Each creature has one
  symbol of that colour and is rated playable, and the deck gets
  `SplashLands`. The splash is kept only when it adds creatures and leaves
  the deck no shorter. A deck the two colours do not fill still splashes as
  before, in the same colour.

The picks did not change. Changing the creature-need weights only moved the
measure within noise. The drafts that came up short of creatures were short
because of what the packs held, not because the weights were wrong.

On the fixture set, 100 drafts of other seeds (`-draft-wide=100`), sane drafts
of 100:

| Mode, bots | Before (#5916 packs) | After |
|---|---|---|
| pick one, 8 | 97 | 97 |
| pick one, 4 | 95 | 97 |
| pick one, 2 | 94 | 99 |
| pick two, 8 | 95 | 98 |
| pick two, 4 | 93 | 96 |
| pick two, 2 | 86 | 97 |

The fixed seeds of the CI gate pass 20 of 20 in both modes. The bots' mean
deck rating is unchanged in every shape. The random-pick baseline is built by
the same `BuildDeck`, so its decks splash for creatures too. That costs them
a little rating, which is part of why the "out-rates the random-pick deck"
counts rose.

## Improvisation, and why an undo is free

> **Which tiers.** `assisted` and `strong` only. `random` and
> `heuristic` never improvise — neither has a model, and reading a
> card's oracle text is the whole job — and a model tier with no
> endpoint configured does not either. Turn it off everywhere with
> `CMDCTRL_BOT_IMPROVISE=0`; a bot then casts an uncatalogued card,
> the card does nothing, and it is yours to apply by hand, which is
> what every tier did before
> [#686](https://github.com/krakenhavoc/cmd_and_ctrl/issues/686).

The catalog is several thousand cards, and a bot's deck is drawn entirely
from it — but a card can be registered without every clause of it
being implemented. When a bot casts a card the engine cannot run,
**the bot applies the text by hand**, with the same four sandbox verbs
you have: `move_card`, `change_life`, `add_counter`, `mark_damage`.

### When it happens, exactly

**After the spell resolves, never instead of casting it.** The bot
casts the card through the ordinary move list, the engine charges the
mana, the spell resolves and does nothing, and *then* the bot applies
the text. That order is the point: the four sandbox verbs cannot tap a
land, so a bot that moved the card out of its own hand and applied the
effect would have cast it for free.

It fires **once per card**, at the moment that card leaves the stack,
and only when all of these hold:

- the bot cast it itself,
- it was a *spell* on the stack, not an ability,
- the card is one the engine will not run (the same `manual` mark the
  deck-upload summary and the stack overlay show you),
- the bot's own decklist has the card's oracle text, and
- the bot does not owe a prompt — a bot answering "pay {2} or
  sacrifice" answers it, it does not wander off.

Nothing else triggers it. In particular an **unimplemented permanent's
triggered or activated abilities are never improvised**: there is no
way to tell from the board that a trigger should have fired, and the
condition would recur every turn. A bot also never improvises somebody
*else's* card.

**It is capped.** At most **8 improvisation model calls per bot seat
per game**, and at most one per card. A bot that hits the cap says so
in the server log and leaves the rest of its uncatalogued cards alone.
Between the two limits, the worst case is a known number rather than
"however many cards it draws".

**It can decline, and often will.** The model is told that answering
with nothing is a correct answer, and it is the right one whenever the
card cannot be done faithfully with four verbs. "Search your library"
is the common case: a bot cannot see any library's contents, so it
cannot pick a card out of one, and the honest answer is to leave that
clause out and say so.

**If the attempt is refused, the table is told that too.** A bundle
the server will not apply — a verb outside the four, a card that does
not exist, anything that fails validation — is dropped whole, and a
chat line names the card and says nothing was changed. That line is
the useful half: the card is sitting in a graveyard having done
nothing, and now you know to do it by hand yourself.

### What makes it safe

Three things, and all three are enforced in code rather than left to
the policy — which matters more here than anywhere else in the bot,
because the thing writing the bundle is a language model:

**It is one bundle, all or nothing.** Every verb in an improvisation
runs under a single hold of the room lock and commits as one `seq`,
one replay line and one undo entry — or, if any step fails, none of
them do. There is no reachable state where half an improvisation is
applied. The verb list is a closed allow-list: a bundle carrying
`concede` or `discard_selection` is refused outright.

**It must announce itself, before it happens.** The bot posts a chat
line naming the card, the intended effect, and the fact that it was
improvised, and the announcement is built and validated **ahead of**
the commit — a bundle that cannot name its card and its effect is
refused before anything is dispatched. The line is always the same
shape — the card, the effect, and a fixed suffix:

> *&lt;card&gt;*: *&lt;what it was meant to do&gt;* (improvised — the rules
> engine can't run this card, so I applied it by hand; any player can
> undo it)

This is **mandatory disclosure**. An unannounced improvisation is a
bot cheating, and a client that hid the announcement is what would
make it one. The same commit writes a `bot_improvisation` tag into the
replay log, so improvisations are greppable when a game goes wrong.

**Any player can undo it, and it costs them nothing.** This is the
part that will otherwise look like a bug, so it is worth stating
plainly:

- An improvisation is stamped with a nil caller rather than the bot's
  seat, so **any seated player can undo it** — not just an admin, and
  not just the bot.
- The undo is **free**. It does not spend your `UndosRemaining`, and
  it works even when you have already spent your take-backs this turn.

The budget exists to police the social cost of taking back *your own*
move. An improvisation is a bot asserting a rules interpretation the
engine could not execute; a human correcting it is doing maintenance
on a catalog gap. Charging for that would make the careful response —
read the announcement, check the card, put it back — cost more than
the lazy one, in a feature whose entire safety argument is that it is
reversible.

**The recourse is shallow, and the announcement matters more than the
undo.** Undo pops only the top entry of one room-wide stack, so an
improvisation followed by anything else is out of reach. That is a
known limit, and it is why the bundle is one entry and why the
disclosure is not optional.

One consequence worth knowing: the nil caller is a genuine power
grant. It bypasses the "you may only touch your own cards" gate — it
has to, since improvised removal reaches an opponent's board and an
improvised drain reaches their life total. Improvisation is the one
path on which a bot acts with admin authority, which is exactly why
the verb list is closed and the announcement is validated first.

### What it cannot see, and the one case to watch

The model writing the bundle is handed **the seat's own filtered view
and nothing else** — the same bytes a human in that seat receives —
plus the card's oracle text out of the bot's own decklist. It cannot
see your hand, it cannot see any library, and it has no handle that
could reach either.

The case worth knowing about: **a countered spell also leaves the
stack**, and from a filtered view that looks much like one that
resolved. The model is shown the board and told to answer with nothing
if the spell did not really resolve, which catches the obvious cases —
but if a bot ever improvises a card you countered, that is the
mechanism, and the recourse is the one every improvisation has: read
the line, undo it, free.

---

## Show bot reasoning

**Settings → Gameplay → Advanced → Show bot reasoning** (`settings.gameplay.showBotReasoning`,
off by default) surfaces the policy's own one-line justification for
each move it makes, in the bot feed on the board.

It is debug output, and it is honest debug output: a bot's reasoning
can name cards in **its own hand**. That is a disadvantage the bot
accepts, not a leak of yours — a policy is handed the same filtered
view a human at that seat receives and has no handle that could reach
another seat's hidden state.

The setting does **not** gate improvisation announcements. Those are
mandatory disclosure and are shown at every setting, to everyone.

---

## Decision log

**Off by default. Operator-only. Never served, never attached to a bug
report.** Rationale: [ADR 0052](decisions/0052-bot-decision-harness-and-eval.md).

`CMDCTRL_BOT_DECISION_LOG=<dir>` makes the server write one JSONL file
per game — `<dir>/<game-id>.decisions.jsonl` — with one line per
decision window per bot seat. A line records the turn and step, which
seat, which layer of the funnel answered, the Layer A rule or the
heuristic's whole ranking, the exact prompt the model was shown and
its raw reply, the index and label parsed out of it and the move they
resolved to (`parsed_index`, `parsed_move`, `model_index`, `pick`), why the server
says the reply ended (`stop_reason`; `length` is a reply cut off at the
budget), a sign that the server cut the prompt short
(`prompt_truncation`), what the context guard left out of the prompt
(`prompt_dropped`), the runner's own fallback
cause when it overruled the policy, whether the engine accepted the
move, and how long the decision took. A window in which the heuristic
chose a turn plan of two or more casts ([ADR 0136](decisions/0136-planning-the-turns-mana.md)
§7, from its PR 4) also carries `trace.plan`: the plan's members in
the order it will cast them, each as `index` into the window's moves
and `label`, with `held: true` on an instant kept for the end step
before the seat's turn. The field is absent otherwise, so older
readers see the records they always did.

Two facts are recorded separately on purpose: why the runner did not
use the answer the policy returned (a timeout, an error, an
out-of-range index) and what it did *instead* (forced a pass, took the
enumerator's unconditional answer, ran out of answers, or was
cancelled mid-window). A window can be both, and collapsing them loses
the half that says the model is too slow.

It exists because nothing else can measure the bot. Play strength,
the funnel's absorption rate, whether the model is being truncated,
whether a blunder was the heuristic's fault or the model's — all of
those need the evidence of individual windows, and until now that
evidence lived for a microsecond inside one function call. Because a
record carries the seat's whole `Input`, a window can be **replayed
offline**: the rules filter and the heuristic are pure functions of
it, so a recorded decision can be re-taken years later by a tool that
never touched a game.

`CMDCTRL_BOT_DECISION_LOG_MODE` sets how much is kept:

| Mode | What it writes |
|---|---|
| `escalated` (default) | Every window. The full board view only for windows that left Layer A; the rest keep their move list and trace. On the `heuristic` tier that is about 85% of windows compacted; a policy that never runs Layer A saves nothing. |
| `all` | Every window, with the full board view. Roughly 38 KiB per window at two seats, 59 KiB at four — a 12-turn two-seat game is ~23 MiB, and a four-seat game to a winner is 100–250 MiB. |
| `model` | Only the windows that actually reached a model, with the full view. The mode for reviewing a model tier's play. |

Writing happens on one background goroutine per game, fed by a bounded
queue; a bot seat hands over its record and returns. The log never
slows the table down, and the cost of that is that it can lose lines:
if the seats outrun the disk the record is dropped and counted, the
same way the byte cap does. `Stats` says which cause.

The static half of a model prompt — the rules primer and the deck
list, several KiB, identical on every window — is written **once per
file** and carried by a `system_hash` on every later record. A reader
walking the file in order keeps the blocks it has seen by hash; the
per-decision half of the prompt is always present.

One game's file is capped at 256 MiB; past the cap records are dropped
and counted, with a single WARN. A long four-seat game can reach that
cap, so this is a real limit, not a theoretical one. Nothing rotates
these files — the operator who turns them on cleans them up. The
directory is created `0700` and each file `0600`.

**Why operator-only.** Each individual record is the seat's *own*
filtered view — the same bytes a human in that chair receives — so no
record leaks anything its seat could not see. The *file* is the
problem: it aggregates every bot seat at the table, so reading it end
to end shows several hands at once. That is fine for an operator
debugging their own server and is not something to serve over HTTP,
paste into an issue, or leave on a shared box. It is off unless you
turn it on.

Whole-game tests have the same knob under `AISEAT_DECISION_LOG=<dir>`,
which is how the position corpus gets harvested.

A decision log also carries **one extra line at the end of each
game**: the spend record, `{"kind":"spend", ...}`. Every other line is
a decision window and has no `kind` at all. `decisionlog.Scan` hands
out the windows and skips the rest, so a reader that was counting
decisions counts the same number it always did; `decisionlog.ScanAll`
is the way in when you want the spend line.

---

## Per-game model spend (#735)

**Where to read it:** the server logs one line per bot game, at INFO,
when the table's last bot seat exits.

```
bot model spend for the game game=6a1f… seats=4 tiers="assisted x2, heuristic x2"
  calls=228 decision_calls=226 improv_calls=2
  input_tokens=87743 output_tokens=2736 cache_read_tokens=0 cache_write_tokens=0
  cached_prompt_tokens=0 model_time=41.2s
  per_seat="assisted 113c/1i 43811in/1368out; assisted 113c/1i 43932in/1368out; heuristic 0c/0i 0in/0out; heuristic 0c/0i 0in/0out"
```

It is emitted for **every** bot game, including the ones that spent
nothing. "This table cost nothing" is a measurement, and a line that
appeared only when there was a bill could not be told from a line that
failed to be written.

Three surfaces, same numbers:

| Surface | What it is for |
|---|---|
| The log line above | The operator's answer to "what did last night cost". One line per game, no configuration. |
| `aiseat.Runner.Stats().Spend` | One seat, live, while it plays. It is in `summary.json` for every `boteval arena` run, and in the arena's per-policy totals. |
| The decision log's `kind:"spend"` record | The machine-readable per-game copy: every seat, split by purpose, written just before the file closes. Needs `CMDCTRL_BOT_DECISION_LOG`. |

**Deciding and improvising are counted apart and never averaged
together.** They are two different calls with two different caps: a
decision asks for one integer against a prompt-cached prefix, and
[improvisation](#improvisation-and-why-an-undo-is-free) asks for a
whole bundle written from oracle text, with `MaxTokens` an order of
magnitude larger and a hard cap of eight calls per seat per game. A
single tokens-per-call number over the two would describe neither.
`Spend.Total()` adds them when what you want is the bill.

**A call that failed is still spend.** Timeouts, malformed replies and
out-of-range answers are all counted, because they were all billed.
That is the number that makes a too-slow self-hosted model visible:
read it next to `ModelTimeouts` in the funnel stats.

**What the tokens are.** `input_tokens` / `output_tokens` are the
provider's own usage fields as the transport reported them, not an
estimate — a provider that reports none leaves them at zero, which is
a measurement that could not be taken rather than a call that was
free. `cache_read_tokens` and `cache_write_tokens` are Anthropic's
explicit prompt-cache breakpoints; `cached_prompt_tokens` is a local
server's own prefix-cache hit count (Ollama's
`prompt_tokens_details.cached_tokens`), which is an optimisation
nobody is charged for and is deliberately not added to the other two.

### S31 exit criterion 4

> "Per-game model spend is measured and recorded, not estimated."

**The measurement path is built and proven end to end against the fake
client; the NUMBER is pending a keyed run.** Every deployment so far
has run a local model (Ollama), which reports tokens but has no bill,
and there is no API key in CI — so the figure that belongs in [ADR
0033](decisions/0033-ai-bot-seat.md) §5 in place of its
order-of-magnitude estimate cannot be taken here. What is settled is
that there is now one place to read it from, for any game, with no
extra flags.

To take it, point a seat at a keyed endpoint and play:

```bash
CMDCTRL_ANTHROPIC_API_KEY=sk-… \
  ./server/bin/boteval arena --seats assisted,heuristic,heuristic,heuristic \
    --decks mono-red-aggro,simic-ramp,esper-control,mono-black-aristocrats \
    --games 4 --seed 1 --rotate --out ./arena-out
```

and read `spend` off each seat in `summary.json`, or run a server with
`CMDCTRL_BOT_DECISION_LOG` set and read the `kind:"spend"` line of
each game file. Record the model ids with the numbers: a spend figure
without the model that produced it is not a measurement of anything.
Four-bot and one-human-plus-three-bots tables are both wanted — a
human at the table changes how many windows a bot sees.

The reference point to check the result against is ADR 0033 §5's
estimate of "cents per game", and the two facts that are already
measured: Layer A absorbs ~82% of windows (#7533, 2026-12-23; ~90% when
the ADR's update was written), and ~60–70% of the
survivors escalate to the frontier model rather than the ~20% the ADR
guessed.

---

## Measuring the bot

Nothing in the product measures play strength, and nothing can: a
table is one game, and one game of Commander tells you almost nothing
about a policy. The measurement lives in a separate local binary,
`boteval` (`make -C server build-boteval`), because the runs that
matter need a model endpoint, a Scryfall dump and minutes of wall
clock, none of which CI has.

### Arena

`boteval arena` plays N headless bot-vs-bot games and prints the
report block [ADR 0052](decisions/0052-bot-decision-harness-and-eval.md)
asks every bot PR to carry.

```
boteval arena --seats assisted,heuristic,heuristic,heuristic \
              --decks mono-red-aggro,simic-ramp,esper-control,mono-black-aristocrats \
              --games 10 --seed 1 --rotate \
              --model qwen3:14b --endpoint http://192.168.1.18:11434/v1 \
              --max-think 20s --dump ../data/scryfall/default-cards.json \
              --out ./arena-out --decision-log
```

There is no server, no websocket and no client: the arena builds a
`game.Game`, wraps it in the same `ws.Room` the server uses, and
starts one ordinary `aiseat.Runner` per chair — one goroutine each,
unless `--lockstep` asks for one goroutine in all (below). Every seat
sees exactly the filtered `aiseat.Input` it would see at a real table.

| Flag | What it does |
|---|---|
| `--seats` | one contestant per chair, comma-separated. 2–4 chairs. A contestant is a tier, `heuristic-baseline`, `heuristic-nohastetap`, `heuristic-blockbarsblind`, `heuristic-lowlifepickblind`, `heuristic-keepflood`, `heuristic-taxflat`, `heuristic-attackersweepblind`, `heuristic-sacgrantblind`, `heuristic-chumpovertrade`, `heuristic-searchlandfallblind`, `heuristic-spendsbeforeswing`, `heuristic-delveflat`, `heuristic-doomedreborn`, `heuristic-loyaltyflat`, `heuristic-sylvanflat`, `heuristic-discardmissesgraveyard`, `heuristic-noreturnedcards`, `heuristic-nomassgoad`, `heuristic-stealsdoomed`, `heuristic-owncastlifefree`, `heuristic-preconrowsflat`, `heuristic-blindpicks`, `heuristic-unusedrows`, `heuristic-rampcurve`, `heuristic-sourcecounters`, `heuristic-noexert`, `heuristic-noplan`, `heuristic-notemporary`, `heuristic-noidleanswers`, `heuristic-noreconfigure`, `heuristic-nooutnumber`, `heuristic-nolandorder`, `heuristic-nogrants`, `heuristic-nomanasink`, `heuristic-sparetokens`, `heuristic-noriders` or `heuristic-noteampumps`. `heuristic-noteampumps` disables only #4320's team-pump price (`PriceTeamPumps`). `heuristic-noriders` disables only #4978's rider prices (`PriceRiders`: scry, learn, discover, amass and the Ring). `heuristic-cantblock` turns ON #4977's price of "can't block" by the attack it opens (`PriceCantBlock`), which today's heuristic ships with off. `heuristic-noresolutionmana` disables only #4980's price of the mana a row adds on a counted resolution (`PriceResolutionMana`, Soulbright Seeker's third). `heuristic-sparetokens` turns ON #4991's spare-token sacrifice price (`PriceSpareTokens`), which today's heuristic ships with off. `heuristic-rampcurve` turns ON #5084's ramp curve for a land search that sacrifices its source (`PriceRampCurve`), which today's heuristic ships with off. `heuristic-sourcecounters` turns ON #5083's price of a row's +1/+1 counter on its own source (`PriceSourceCounters`), which today's heuristic ships with off. `heuristic-triggermana` turns ON #4770's count of triggered mana in the turn plan's mana model (`PlanTriggerMana`, [The mana model](#the-mana-model)), which today's heuristic ships with off. `heuristic-nosparemana` disables only #5085's spare mana-rock sacrifice price (`PriceSpareManaSources`). `heuristic-nomanasink` disables #4559's mana-sink ordering and graveyard-exile pricing (`SinkManaLast`, `PriceGraveyardExile`). `heuristic-nolandorder` disables only #4317's land-drop ordering (`OrderLandDrops`). `heuristic-nooutnumber` disables only #4316's late-attacker loss pricing (`PriceOutnumberLoss`). `heuristic-noreconfigure` disables only #4321's reconfigure pricing (`PriceReconfigure`). `heuristic-noidleanswers` disables only #4318's defensive-row pricing (`PriceAnswerOnlyRows`). `heuristic-baseline` is the heuristic frozen as it priced cards before S66 ([ADR 0126](decisions/0126-bots-that-play-their-decks.md) §1, `heuristic.BaselineConfig`). `heuristic-noexert` is today's heuristic with [ADR 0130](decisions/0130-exert.md) §9's exert pricing off, to measure that pricing alone. `heuristic-noplan` is today's heuristic with [ADR 0136](decisions/0136-planning-the-turns-mana.md)'s turn plan off (`PlanTurnMana`), to measure the plan alone. `heuristic-notemporary` is today's heuristic with #4302's pricing of a change until end of turn off (`PriceTemporaryEffects`). `heuristic-nogrants` is today's heuristic with #4312's grant saves and evasion grants off (`PriceGrantSaves`, `PriceEvasionGrants`). `heuristic-xpumps` turns ON #4976's price of a pump of the announced X (`PriceXPumps`), which today's heuristic ships with off. `heuristic-nohastetap` disables only #4324's price of haste by the {T} ability it unlocks (`PriceHasteTapRows`). `heuristic-nostackdoom` disables only #3615's price of removal at a permanent the stack already removes (`PriceStackDoom`), and `heuristic-noidlepumps` only #3615's hold on a toughness-only self pump with nothing to stop (`PriceIdlePumps`). `heuristic-noutilitybodies` disables only #3615's floor under a creature cast with ability rows (`PriceUtilityBodies`). `heuristic-nolethaltrim` disables only #3615's trim of an all-in swing to one seat and no overkill (`TrimLethalPush`). `heuristic-nocounterrelevance` disables only #3615's price of a counter by what the countered spell does to the bot (`PriceCounterRelevance`). `heuristic-noattackersweeps` reads Aetherize's attacking-creatures sweep as every opposing creature, as before #3615 (`PriceAttackerSweeps`). `heuristic-nowastedtargets` disables only #3615's price of an instant's or a sorcery's pick that removes nothing, an indestructible permanent or one picked twice (`PriceWastedTargets`), and `heuristic-nostackremoval` only its reading of undeclared removal on the stack (`PriceStackRemoval`). `heuristic-noownremoval` prices removal at the seat's own permanent as a pump again, as before #6566 (`PriceOwnRemoval`), and `heuristic-notokenremoval` one-for-one removal at an opposing token as at any permanent, as before #6568 (`TokenRemovalShare` 1). `heuristic-nobeneficialpicks` prices a trigger's beneficial pick as any other pick, as before #6572's flag (`PriceBeneficialPicks`). `heuristic-nodestroyindestructible` prices a destroy trigger's or row's pick of an indestructible permanent as removal, as before #6699 (`PriceDestroyIndestructible`). `heuristic-nobeneficialrows` prices an activation's beneficial pick and Liliana of the Dark Realms' sign as before #6715 (`PriceBeneficialRows`). `heuristic-nofreechoicevalue` answers Agitator Ant's counters, explore's graveyard confirm and Brainstorm's put-back order as before #6764 (`PriceFreeChoiceValue`). `heuristic-notargetoutcomes` prices a trigger's fight, undeclared ping, Terastodon, Druid Class and Bojuka Bog picks, and declared damage at a seat in danger, as before #6763 (`PriceTargetOutcomes`). `heuristic-nolifelinkdrain` prices a team lifelink grant after blocks by the power it adds, as before #6919 (`LifelinkTeamDrain`). `heuristic-nodrawpunishers` prices a draw under an opponent's Sheoldred by its cards alone, as before #6920 (`PriceDrawPunishers`). `heuristic-nosacpunishers` prices a sacrifice under an opponent's Bloodroot Apothecary by the permanent alone, as before #7023 (`PriceSacrificePunishers`). `heuristic-nospreadtriggers` aims each of its own triggers at the best pick even when a batch-mate already takes it, as before #7025 (`SpreadTriggerPicks`). `heuristic-noattackpunishers` reads Aurelia, the Law Above as a body, as before #6922 (`AttackPunishers`). `heuristic-nopunisherkill` declares an all-in kill's attackers in the push's own order past an opponent's Aurelia threshold, as before #6922's second item (`PunisherKill`). `heuristic-nopickedremoval` leaves Council's Judgment at the cast floor, votes by board value and prices Kalonian Hydra at its size now, as before #6921 (`PricePickedRemoval`, `RemovalSeesAttackGrowth`). `heuristic-nopressleader` chooses an attack's seat without pressing a runaway leader, as before #6985 (`PressRunawayLeader`). `heuristic-noblockdrains` calls a combat survivable without the life the attackers' lifelink drains (Marauding Blight-Priest) take, as before #6791's drain slice (`BlockLifeGainDrains`). `heuristic-nosacrificepayoffs` answers every optional "you may sacrifice X. When you do, …" prompt with nothing, as before #6984 (`PriceSacrificePayoffs`). `heuristic-noengines9` charges a land given up for Yuma's draw its board value, prices Ghostly Pilferer's "can't be blocked" as an answer and Chatterfang's "+X/-X" as a benefit, as before #6984 and #6809 (`SacrificeSurplusLands`, `PriceSelfEvasion`, `PricePlusMinusX`). `heuristic-noengines10` prices a copy of Hakbal of the Surging Soul's combat explore at nothing, as before #6809's last Strionic Resonator window (`PriceCopiedTeamCounters`). `heuristic-noanimateattacks` prices Llanowar Loamspeaker's animated land at the flat activation price, as before #6665's animate slice (`PriceAnimateAttacks`). `heuristic-noshrinkpicks` gives up the cheapest creature to Plague Belcher's -1/-1 counters, as before #6699 (`PriceShrinkPicks`). `heuristic-notappicks` prices a tap-only ability's pick of an opposing creature as removal, already tapped or not, as before #6968 (`PriceTapPicks`). `heuristic-holdthroughcleanup` holds an instant through the bot's own end step into the cleanup's discard, as before #6969 (`ReleaseBeforeCleanup`), and `heuristic-nokillmargin` prices a secured kill's spare attackers on their own, as before #6970 (`MarginAtAnswerableKill`). `heuristic-tutorweight1` prices a tutored card at one card drawn (`TutorWeight` 1.00), as before #3615's pass 5. `heuristic-nountappicks`, `heuristic-nopiles`, `heuristic-nosurveil`, `heuristic-nosacrificeloss`, `heuristic-noscrysources`, `heuristic-notaxbeforemain` and `heuristic-nodiscardsources` each disable one of #3615's [pending-choice answers](#pending-choice-answers-3615-s75), and `heuristic-nochoicepicks` the first five together. `heuristic-nocommanderfirst` prices the commander's first cast like a recast, as before #3615 (`CommanderFirstCastBonus`). `heuristic-nostrikeorder` disables only #3615's damage-step reading of an attack's blockers (`AttackStrikeOrder`). `heuristic-nodoomedlife` keeps a sacrifice outlet whose cost includes life off the dying-anyway bar, as before #6961 (`DoomedLifeOutlets`). `heuristic-noblockerremoval` leaves a removal spell's blocker out of the kill search, as before #6699 (`KillRemovesBlockers`). `heuristic-nofacedownblocker` counts a blocker gone when its removal hands its controller a face-down 2/2 (Reality Shift), as before #6724's manifest slice (`KillCountsFaceDown`). `heuristic-nolandspendrocks` prices the land drop's spend without a rock cast this turn or a land's trigger mana, as before #7050 (`LandSpendRocks`). `heuristic-freespecials` lets a special action spend a held answer's mana, as before #7115 (`HoldUpChargesSpecials`). `heuristic-shieldlifeonly` holds a shield against lethal life damage alone, `heuristic-millsfree` takes a "you may mill" or a self-mill row whatever its library holds, as before #7116 (`HoldCommanderShields`). `heuristic-lifeproxystack` adds the life-payment proxy to a declared payoff, as before #7117 (`DeclaredRowsPayLife`). `heuristic-threatenremoval` prices a threaten as removal, as before #7025 (`PriceThreatens`). `heuristic-earlyfaceburn` prices burn at a duel opponent's face out of reach as before #7186 (`DuelFaceBurnReach`). `heuristic-landaurashare` prices a buff Aura on the bot's own land at a quarter of the land, as before #7137 (`WholeLandAuraBenefit`). `heuristic-nopopulate` prices populate and proliferate riders at nothing, as before #7041 (`PricePopulateProliferate`). `heuristic-noforcedattacks` keeps Bident of Thassa's forced attack at the flat activation price, as before #7041 (`PriceForcedAttacks`). `heuristic-riderlifeproxy` pays the life-payment proxy on a rider row or a Harmful row, as before #7187 (`RiderRowsPayLife`). `heuristic-lostkeepscards` keeps its creature cards home when the next swing kills either way, as before #6791 (`BlockDeadEitherWay`). `heuristic-deathtriggerblind` does not count the opposing death triggers in what a combat takes, as before #6791 (`BlockDeathTriggers`). `heuristic-chumpnextturn` keeps home a creature card that must chump the next swing for less, as before #6791 (`BlockChumpNow`). `heuristic-declinedrawsfree` ignores the card a declined land offer draws, as before #6764 (`PriceDeclineDraws`). `heuristic-walkerlandsflat` prices a planeswalker's cast by its body and loyalty alone, as before #6715 (`PriceLandingAbility`). `heuristic-clockflat` is today's heuristic with a commander's removal capped at its tax until its next hit kills (#6719). `heuristic-tokenengineflat` is today's heuristic with an opposing token maker about to kill the bot priced as its body (#6719). `heuristic-discardmissesgraveyard` prices a discard pick blind to a payable flashback and to a spell whose own life loss would kill the bot, as before #7242 (`DiscardSeesGraveyard`). `heuristic-nomassgoad` keeps a mass goad's cast (Disrupt Decorum) at the flat proxy, as before #7154 (`PriceMassGoad`). `heuristic-copylandflat` is today's heuristic with Copy Land copying the first land offered (#7260). `heuristic-sylvanflat` prices Sylvan Library's pick as a discard and pays life for a land it can't play this turn, as before #7302 (`PriceSylvanPick`). `heuristic-delveflat` is today's heuristic paying a delve spell in mana whenever it can, as before #7318 (`DelveSavesMana`). `heuristic-doomedreborn` gives the dying-anyway bar to a token made after the item that dooms it, as before #7372 (`DoomedAtFirstSight`). `heuristic-counterbodyonly` prices the permanent a counter saves or stops by its board value alone, as before #7204 (`CounterReadsYield`). `heuristic-foodlifeblind` leaves Foods out of the life gain a payoff counts and eats them at the flat price, as before #7080 (`FoodFeedsLifePayoffs`). `heuristic-loyaltyflat` prices every loyalty counter the same, as before #6665 (`Weights.SpareLoyalty` 0). Arena names only; the lobby and `GET /bot/options` never offer them. |
| `--decks` | one curated deck id per chair, or none at all — a partial list is refused. No `--decks` deals a synthetic 65-card red deck that needs no Scryfall dump, and `exert-battle` (also synthetic) is that deck in red and white with fifteen exert cards, for [ADR 0130](decisions/0130-exert.md) §9's measurement, `monolith-battle` is that deck with six Basalt Monoliths and four Grim Monoliths, for #2500's, `answers-battle` is that deck with ten Basalt Gargoyles and eight Selfless Spirits, for [#2939](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2939)'s answer-pricing checks, `tricks-battle` is that deck with Brute Force, Dismember, Mother of Runes, Center Soul and a Rogue's Passage, for [#4312](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4312)'s, and `thopter-battle` is a mono-blue deck led by Sai, Master Thopterist with Ornithopters, Memnites, Hangarback Walkers, Burnished Harts and Mind Stones, for [#4991](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4991)'s, and `ghast-battle` is a black-green deck with six Crypt Ghasts and four Zendikar Resurgents, for [#4770](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4770)'s, and `xpumps-battle` is the battle deck in red and green with Tyvar's Stand, Mishra's Command, Primal Might and two Kessig Wolf Runs, for [#4976](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4976)'s. `cantblock-battle` is the synthetic deck with four Daring Discovery and four Untimely Malfunction, for [#4977](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4977)'s. `haste-battle` is the synthetic deck with six Expedite, four Hanweir Battlements and twelve creatures with a {T} ability (Frostwielder, Goblin Sharpshooter, Fervent Paincaster), for [#4981](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4981)'s. |
| `--names` | one tally name per chair. Use it when every chair is the same tier and the thing being compared is the deck or the configuration. |
| `--games`, `--seed` | game *i* uses `seed+i`, so two policies can be compared on the same deals. By default the seats run one goroutine each, so the seed fixes the deal and the policies' randomness, not the interleaving — a rerun is the same deals, not always the same games (#1409). Add `--lockstep` for the same games. |
| `--lockstep` | plays each game on one goroutine, seat by seat, so the same `--seed` replays the same games move for move (#1503). Off by default — see "Lockstep runs" below for what it changes. |
| `--rotate` | moves each contestant one chair along per game (contestant *k* sits at position `(k+i) mod n`). **Use it.** Turn order in Commander is worth real percentage points; without rotation you are measuring the chair. |
| `--starting-life` | each seat's starting life (default 40, whatever the decks' format; pass 20 for Standard and Limited decks). |
| `--turn-budget`, `--wall`, `--stall` | when to stop a game that will not end (default 60 turns, 30 minutes, `3×max-think+15s` with no committed move). |
| `--max-think`, `--model`, `--frontier-model`, `--endpoint` | the model tiers' deadline and transport. With an endpoint set and no `--max-think`, the deadline defaults to **20s**, the same local default `cmd/server` applies and for the same reason (**120s** with `--think`). |
| `--think`, `--max-tokens` | [let the model think](#letting-the-model-think-2196), and set the decision calls' reply budget (8000 with `--think` when unset). Both are recorded on the report's model line. |
| `--temperature` | the model seats' sampling temperature, `0` to `2` (default: `CMDCTRL_BOT_TEMPERATURE`, else none is sent). Recorded on the report's model line. |
| `--out` | artifacts directory. Each run gets its own `<out>/<RFC3339 start>/`. |
| `--decision-log`, `--decision-log-mode` | per-game decision logs under `<out>/decisions`. **Operator-only** — see the section above. |
| `--replays` | per-game replay JSONL under `<out>/replays`. Off by default: a four-seat replay is ~320 MiB — and this flag hands the directory to `ws.Room`, which also writes `games/<id>.json` (the full authoritative state, rewritten on **every committed move**) and `restore/<id>.json` while a game is live. Budget for all three. |
| `--min-think` | holds every bot decision to at least this long, as a live table's bot speed does (700ms at normal). `0`, the default, is no pacing. A seat whose only legal move is a pass is never held (#2898), so the report's game `elapsed` shows what pass pacing costs. Ignored by `--lockstep`. |
| `--block-grace` | how long an attacking bot holds its pass in declare-blockers while a defender is still declaring blockers with a legal block to make. Defaults to production's value. `0` turns it off — see below. |
| `--md`, `--json` | what to print. Markdown by default. |

Env fallbacks match the server's: `CMDCTRL_OPENAI_ENDPOINT`,
`CMDCTRL_OPENAI_API_KEY`, `CMDCTRL_BOT_MODEL`,
`CMDCTRL_BOT_FRONTIER_MODEL`, `CMDCTRL_BOT_MAX_THINK`,
`CMDCTRL_BOT_THINK`, `CMDCTRL_BOT_MAX_TOKENS`,
`CMDCTRL_BOT_TEMPERATURE`, `CMDCTRL_SCRYFALL_DUMP`.

**A model tier with no endpoint is refused, not downgraded.** An
`assisted` seat with no client plays Layer A + B and still calls
itself `assisted`, so the run would report a heuristic's win rate
under a model's name. That is the one misconfiguration that corrupts
the measurement instead of breaking it, so the arena will not start.

**A stall is reported, not fatal.** A table that stops committing
moves still played twenty turns of real decisions, and the dump of
every seat's legal moves at the moment it froze is the evidence that
says why. The game is marked `stalled`, counted, and the run
continues.

**`games.jsonl` is operator-only, for the same reason the decision log
is.** A stall dump enumerates every seat's legal moves, and a cast
move is enumerated from that seat's hand — so the file names cards in
hands the reader was never entitled to see. It is written `0600`
inside a `0700` run directory, and it is exactly the file someone
would reach for when reporting a stall. Quote the structural head of a
dump (step, pending kinds, per-seat life and move counts) in a bug
report; do not attach the file. `summary.md` and `summary.json` carry
no dump and are safe to paste.

**Turn order only cancels over a whole number of rotations.**
`--rotate` seats contestant *k* in chair `(k+i) mod n` for game *i*,
which balances turn order exactly when `--games` is a multiple of the
seat count. It is not, the arena prints a warning naming the
imbalance and does **not** silently change `--games` — and the run's
chair histogram goes into the report either way, so a finished run is
auditable on the point. Turn order in Commander is worth real
percentage points, the same order as the differences being measured,
so prefer 12 games over 10 on a four-seat table.

**`--block-grace` used to be a fidelity knob; since #1279 it is a
speed knob.** Before #1279 an attacking bot that passed at once could
let the step end before a slower seat had declared a block, so a run
with it off understated every combat difference. The engine now
completes each defender's declaration explicitly — their own pass, a
`finish_blocks`, or having no legal block — and hands the attacker
priority back after the last one ([ADR 0045](decisions/0045-combat-restrictions.md)
Decision 38), so no block is lost either way; the grace only saves the
extra round of passes. It still defaults to production's value, so a
run matches what a live table does. Since #1501 it almost never has
anything to hold for: nobody holds priority while a defender is
declaring (CR 509.1), so an attacking bot has no pass to hold until the
declarations are in. A declaring bot defender finishes with the
`finish_blocks` move, which the enumerator offers as always-legal, so
a defender whose policy wants no block still ends its declaration
rather than sleeping on it.

#### Lockstep runs (#1503)

By default an arena seat is a runner goroutine, exactly as at a live
table, and after every commit the Go scheduler decides which seat acts
first. That is where a seeded game forks: a defender's block lands
before or after the attacker's pass depending on which goroutine woke
first. `--lockstep` takes the goroutines away. The arena steps each
seat in chair order, one wake's act-loop at a time
(`aiseat.NewStepped` / `Runner.Step`), round after round — the same
enumeration, policy, observer, forced answers and dispatch a woken
runner runs; only *when* a seat acts is the arena's. The same seed then
replays the same game, move for move, which is what you want when a
run turns up a strange game and you need to watch it again with a
decision log on.

What else it changes, all of it following from "nobody else can act
while a seat holds":

- **No pacing and no block grace.** `--block-grace` is ignored: the
  defenders it would wait for cannot act until the attacker's step
  returns, so it would cost its full length on every combat and change
  nothing.
- **Stalls are exact, not timed.** A full round in which no seat
  committed anything is a table nothing will move again, so the game is
  marked stalled then and there; `--stall` is ignored. The dump says
  `no move in a full lockstep round`.
- **Nothing the policy computes may depend on an ID's value.** Seat and
  card IDs are fresh UUIDs in every game, so a sort, a tie-break or a
  float sum keyed by ID is a different order in every run. `ScoreEval`
  sums the opposition in value order for this reason (#2730 sorted by
  seat ID and still forked seeds 13 and 52 of a rotated four-deck run,
  #2904), and the cleanup release breaks a tie between two equally
  priced cards by hand position, as the discard itself does (#7387: on
  the ID's value it forked a `boteval strength` deal between two runs of
  one binary, which looked like CPU load and was not).
- **Model seats are only as reproducible as their endpoint.** Lockstep
  removes the scheduler, not the model's own sampling, and a decision
  that overruns `--max-think` falls back — the one place wall clock
  still reaches a lockstep game. A heuristic window reads its deadline
  too (plan, rank and lookahead stop early once it has passed), so
  `boteval strength` sets it to the game's wall clock (#7387).
- **It is not how a live table runs.** Use it to reproduce and to
  compare two policies move for move; keep the default for a run whose
  numbers should reflect production's scheduling, races included. The
  report's games line says `schedule lockstep` or `schedule concurrent`,
  and `summary.json` carries `lockstep`, so two reports can be told
  apart on the one point that decides whether their seeds are
  comparable.

#### Wall clock

| Table | Per game |
|---|---|
| 2 heuristic seats, synthetic deck | ~0.2 s |
| 4 heuristic seats, curated decks | ~3.5 s |
| 4 random seats | seconds |
| 1 assisted seat (local 14B, 20s think) | 5–15 minutes |
| 4 assisted seats on one GPU | they serialise; budget 4× |

A ten-game baseline with one `assisted` seat is an hour or two, so
`games.jsonl` is written **as each game ends** and Ctrl-C stops
between games rather than killing the run.

#### Reading the report

`summary.md` is the block that gets pasted into a PR; `summary.json`
is the same numbers for a tool; `games.jsonl` has one full result per
game.

- **Play** — seat-games, decided seat-games, wins, win %, a Wilson
  95% interval, and the **null rate** (1/seats). The interval and the
  null are the whole point: "assisted won 30% of a four-seat table" is
  not a result, because the null is 25% and ten games cannot tell them
  apart. The `beats null` column is `yes` only when the entire
  interval clears the null. Expect it to say `no` for a long time.

  **Win % is over *decided* seat-games**, not all of them. The null is
  P(win | somebody won) — on a four-seat table exactly one chair takes
  a decided game, so the four rates sum to 1 — and counting undecided
  games in the denominator would scale every policy down while leaving
  the null where it is. On a run where 40% of games hit the turn
  budget, every policy's ceiling would be 0.60 and a policy winning
  45% of the games that ended would report 27% and `beats null: no`.
  `seat-games`, `draws` and `stalled seat-games` stay in the table so
  the undecided share is visible rather than buried.

  One more caveat the footnote repeats: two chairs of the same policy
  contribute two seat-games to one game and at most one of them can
  win, so those trials are negatively correlated. The interval treats
  them as independent, which makes it **conservative** — it will not
  manufacture a `beats null` — but `seat-games` is not a count of
  independent trials.
- **Play by contestant** — the same columns again, one row per
  policy *and deck* ([ADR 0126](decisions/0126-bots-that-play-their-decks.md)
  §1). Four `heuristic` seats on the four curated decks are one Play
  row, which wins 25% by construction, and four rows here, which is
  where the deck balance shows. Name the chairs with `--names` or not;
  the deck column says which is which either way.
- **Cards** — for each contestant, every non-land card of its own it
  was offered: a `cast` or `activate` move naming it. Per card: the
  windows it was offered in, the windows it was taken in, and the
  seat-games in which it was offered and in which it was used at least
  once. A window counts a card once however many ways it is offered
  (two targets, two abilities). A card offered in five or more windows
  and never taken is `never`, and the summary table lists each
  contestant's `never` cards. Below it, ADR 0126's acceptance-bar cards:
  every mana rock and dork (A2: a repeatable tap mana ability, so not
  Lotus Petal or an Altar), and the six A3 canaries (Sol Ring, Rhystic
  Study, Faithless Looting, Entomb, Harrow, Viscera Seer),
  each with the share of games it was used in and the bar it is held
  to. A canary nobody was dealt says `not offered`. Each A2 row also
  counts the owner's way (#2435), in the `deficit open` columns. These
  count the seat-games in which the rock or dork was offered while the
  seat's mana deficit was open, and the seat-games among those in which
  it was used. `heuristic.DeficitOpen` gives that answer from the
  heuristic's own deficit (`rampFor` under `DefaultConfig`, ADR 0126
  §2), and the same rule is used for every contestant. A rock offered
  only after the seat's sources already covered its hand is counted in
  the every-offer columns only. In `summary.json` these columns are
  `games_offered_deficit`, `games_used_deficit`, `rate_deficit` and
  `meets_deficit`. The full per-card
  tables are folded under `<details>`. The tally is the runner's
  observer, so it needs no decision log; `summary.json` carries it as
  `cards` and `canaries`, and each game's per-seat counts are in
  `games.jsonl`.
- **Turn mana** — [ADR 0136](decisions/0136-planning-the-turns-mana.md)
  §8's two numbers, one row per policy (deck `all`) and one per
  contestant. Each is read off the runner's observer, so it needs no
  decision log; `summary.json` carries it as `turn_mana` on every
  `per_policy` and `per_contestant` row, and `games.jsonl` per seat.
  - **Stranded mana.** `own turns` are the seat's own turns in which
    it passed in a main phase with an empty stack, and each is read at
    the last such pass: the mana the seat could still make then (its
    floating pool, plus each untapped permanent it controls with a
    repeatable mana ability it can activate now, at what one activation
    nets; a summoning-sick dork adds nothing), and whether a cast was on
    offer. A turn is `stranded` when that pass left 2 or more mana and a
    cast was on offer; `idle` is 2 or more mana with or without one.
    `stranded %` is stranded over own turns, and `mean unspent` the mana
    left per own turn. The count is of mana, not colours: two red open
    with only a blue spell in hand is not stranded, because the blue
    spell was not offered. Acceptance bar P2 holds `heuristic`'s
    stranded share to half of `heuristic-noplan`'s.
  - **Plan misses.** `planned windows` carried a turn plan of two or
    more casts (the decision log's `trace.plan`). After the seat makes a
    plan's first move, its next main-phase window with an empty stack in
    the same phase in which it holds priority (not a prompt the first
    move raised as it resolved) is `checked`, unless another seat made a move other
    than a pass in between; a `plan miss` is a checked window in which
    the plan's next cast (skipping members held for the end step) is not
    offered. `miss % of planned` is P6's measure, held under 5%.
- **Opening hands** (#2693) — per policy and per contestant: the
  seat-games that kept a hand, the mulligans they took and mulligans per
  keep, the kept hands by size, and the seat's own turns 2–4 it reached
  with the ones in which it played no land (`missed land drops`). A land
  a spell puts onto the battlefield is not a land drop, so a ramp deck's
  misses read high. `summary.json` carries it as `opening`.
- **Funnel** — windows by layer, escalations, model calls, timeouts,
  fallback reasons, tokens, median prompt size. A model tier whose
  every window fell back to Layer B has the heuristic's win rate and a
  completely different explanation; this is where that shows up.
- **Latency** — decision p50/p99/p999/max and model-call p50/p99/max
  per policy. Read the tail, not the median: a seat whose p999 is nine
  seconds hangs the table twice a game and its mean says nothing about
  it.
- **Games** — one line each, so a stall or a runaway game is findable.

With `--decision-log` on, the header line also carries the writer's
own tally. The writer is asynchronous and **drops rather than blocks a
bot seat**, so a run can end with a corpus that has holes in it; the
report says `nothing dropped`, or names the cause (`queue` — the seats
outran the writer, `cap` — the 256 MiB per-game limit, `error`). A
position suite harvested from a run with drops is missing windows.

Record the model id and quantisation with every run (`--note` puts a
line in the report); the build's git revision is stamped
automatically.

### Position suite

A **position** is one frozen decision window with a human's answer
attached: the seat's own `GameView`, the exact list of legal moves it
was offered, and a label saying which of those moves are right, which
are specifically wrong, and why. They live one JSON file per position
under `server/internal/aiseat/suite/testdata/positions/`.

The answer is stored as **matchers, never as an index** — a move's
label, a regexp over it, a `legal.Kind`, or an action type plus a
subset of its params. The index is derived when the file loads. That
is the detail the whole suite rests on: a stored index stays correct
only until the enumerator's ordering changes, at which point every
position would silently start grading a different move while still
reporting a number. A matcher either still matches or it does not, and
one that matches nothing **fails to load**, naming the position.

A position can instead label how a cast is **paid** (`expected.keep`,
#6677, #6678): the spell, its mana, the sources to `keep` untapped, and
the sources that could pay in their place (`spend`). It has no accept
list. It asks the policy's `aiseat.ManaKeeper` and agrees when every
source to keep is priced above 0 and above the cheapest source in
`spend`. A policy without the hook disagrees, since its seat pays from
every source. Load refuses a keep label beside an accept list, and one
naming a source the seat does not have untapped.

Each position also carries `gate`: the policy names for which a miss
**fails `go test`**. `aiseat/suite`'s own test runs the `heuristic`
tier over the whole suite on **every CI run** — it is pure computation
over frozen JSON, so it costs milliseconds and needs no endpoint — and
a gated position is a pinned invariant ("do not chump-block at 40
life") or a pinned bug that can never come back quietly. Model tiers
run through the `boteval` binary, because they need a server to talk
to.

**Harvest, label, run.** Build the binary with
`make -C server build-boteval` and run these from `server/`:

```bash
# 1. play some games with the decision log on (any whole-game test works)
AISEAT_GAME_TESTS=1 AISEAT_DECISION_LOG=/tmp/dl \
  go test ./internal/aiseat -run TestFourHeuristicBotsPlayToAWinner

# 2. pull the interesting windows into an inbox of UNLABELLED positions
./bin/boteval suite harvest --from /tmp/dl --to /tmp/inbox --escalated
./bin/boteval suite harvest --from /tmp/dl --to /tmp/inbox --disagree --limit 20 --seed 1

# 3. look at one the way the model would, and decide what the right move is
./bin/boteval suite render --pos /tmp/inbox/<id>.json

# 4. fill in expected.accept / expected.reject, move it into the suite, run it
./bin/boteval suite run --policy heuristic --md
./bin/boteval suite run --policy assisted --max-think 20s --out report.json
./bin/boteval suite run --policy assisted --think --max-tokens 8000 --max-think 120s --md
```

`--think` and `--max-tokens` are the
[thinking experiment](#letting-the-model-think-2196); the report's
header records them (and `--note`), and a thinking run adds the median
reply length and how much the model thought.

`harvest` filters by escalation, heuristic/model disagreement, fallback
cause, layer, seat and tag, and samples deterministically under
`--seed` when `--limit` cuts, so the same logs always produce the same
inbox. Every harvested position arrives with `expected` empty; an
unlabelled position is reported as `skipped` and is never counted as
agreement.

`render` prints the exact system blocks and user delta the model would
be shown, then the move list with its real indices and `<- accept`,
`<- reject`, `<- heuristic` and `<- model@capture` markers. It rebuilds
the prompt from the frozen input rather than replaying a recorded one,
which is what lets it render a position harvested from a game no model
ever played in.

`run` reports agreement overall and per tag, plus reject-hits and the
funnel's own failure counts — malformed replies, out-of-range indices,
timeouts. Those are read off the funnel's classification rather than
recomputed, so a window where the model produced nothing usable is
counted as a model failure even though the heuristic underneath
answered it correctly. Counting that as agreement is exactly how a
broken endpoint would hide. `run` exits non-zero when a gated position
misses.

**Labelling rules of thumb.** Label only windows where the right move
is unambiguous to a competent player — make the land drop, block when
the alternative is lethal, do not chump-block at 40 life, never target
yourself with a burn spell. Write the one-line `note` that explains the
label; a position nobody can review is a position nobody will trust.
Gate a policy only once you have run the suite and seen it pass.


---

## Enumerating a modal announcement (#764)

A modal cast or activation is a product: every legal selection of
modes, times every legal set of targets for each clause of each
chosen mode. That product is unbounded in principle and is bounded in
practice by `legal.Options.MaxExpansionPerSource` (default 12, [ADR
0033](decisions/0033-ai-bot-seat.md) §1). The policy for spending
that budget is stated here because it decides what a bot is even
allowed to consider, and [ADR 0065
§6](decisions/0065-modal-and-multi-target-clauses.md) is where it was
decided:

- **Prefer the modes that have legal targets.** An option whose
  clause cannot be filled from the current board is dropped before
  any combination is built, so the budget is never spent on a
  selection the engine would refuse at announce. This is the same
  `ChoosableModeOptions` walk the `mode_pick` prompt uses, so the
  enumerator and the prompt offer the same bullets.
- **All-one-mode first for a repeatable spec.** With CR 700.2d in
  play (Mystic Confluence's "you may choose the same mode more than
  once") the selections that take one bullet `Max` times are emitted
  before the mixed multisets. When only one bullet is legal, "that
  bullet three times" is the only selection there is, and it must not
  be crowded out by mixtures the seat cannot take.
- **Modes outermost.** The budget is spent mode-selection first, so
  every selection gets at least one target set before any selection
  gets a second. Without that, one charm's first bullet with twelve
  targets would be the whole move list and the other three bullets
  would never be offered. Each selection is walked on its own and the
  moves are then taken round-robin across them (#2681).
- **Clauses spread the same way.** Within one selection, the target
  clauses' product is spent round-robin over the earlier clauses'
  picks: every first-clause target gets one pairing before any gets a
  second. Spent prefix-major, the bot's threat order could make every
  offered Arc Trail start with its own seat, so the 2 damage could only
  go at itself (#2746). Under the budget nothing changes.
- **Every multiset for a repeatable spec.** After the all-one
  selections come the mixed ones: Mystic Confluence offers [bounce,
  bounce, draw] and [bounce, draw, draw] as well (#2681).
- **The label names the modes.** A modal cast or activation reads
  "Cast Prismari Command (Target player draws two cards, then
  discards two cards; Target player creates a Treasure token)
  targeting …", so two moves with the same targets and different
  modes are told apart.

A `mode_pick` prompt is enumerated the same way: `choiceMoves` offers
every legal multiset of the bullets the prompt carries, capped by the
same budget, and labels each move with the bullets rather than their
indexes so the decision log reads.

A "choose up to" prompt (`ModeMin` 0) offers the empty answer first,
and the empty answer removes the ability (CR 700.2b). "Choose up to X"
(#4617, The Ruinous Wrecking Crew) carries the X paid for the spell as
the prompt's `ModeMax`, so the bot is offered no selection of more than
X bullets, and at X = 0 it is not asked at all.

The heuristic prices each answer by what its bullets do (#4674,
`PriceModePicks`, `mode_pick.go`). The prompt carries every offered
bullet as `mode_bullets`, the shape of a modal card's `modes.options`
(its declared purpose, and for a targeted bullet its legal targets as
the trigger is judged now, with the clause's `harmful` flag), to the
chooser alone. A bullet is worth its purpose at `purposeValue`, the
price a cast's mode gets, plus the best legal pick for each of its
target clauses priced as the `pick_target` that follows prices it. A
clause declared harmful prices an own permanent at what losing it costs.
Any other clause says nothing about which way it cuts, so it is priced
by `targetsValue` only when it cannot pick anything of the bot's own
("target opponent", "target spell you don't control") and at nothing
when it can: Charming Prince's "choose one" still takes its first
bullet rather than blink a creature for the target's sake. An answer is the sum of its bullets, and the empty answer is
worth nothing, so on an "up to" prompt the bot takes every bullet that
helps and none when each one hurts: Ertai Resurrected destroys an
opponent's creature and leaves its own alone, and The Ruinous Wrecking
Crew cast for X = 2 takes the rummage and the drain. A bullet with no
purpose and no target is worth nothing and is left out (the Crew's
symmetric edict), and what a bullet gives an opponent besides its target
(Ertai's "its controller draws a card") is not declared, so not priced.
A prompt that does not carry its bullets keeps the old answer, the
first. `heuristic-nomodepicks` is the arena back-out.

With `Config.ModeBulletsReadText` (`mode_bullet_text.go`, #7306), a
bullet that declares no purpose and no target is read from its printed
text when every sentence is a plain one: "create a Treasure token", "draw
a card", "scry N", "create a P/T … creature token", "you gain/lose N
life". It is priced as the same declared purpose would be, and the
answer's life is charged once on its total, on the curve at the life the
strongest opponent's attack leaves (`declared_life.go`'s reading). Black
Market Connections at 37 life takes all three bullets, at 12 the 3/2
alone, and at 5 facing a 6/6 only the Treasure. Before it the bullets
were worth nothing and the first answer, Sell Contraband alone, won at
any life. A bullet with any other sentence is still worth nothing.
`heuristic-modebulletsblind` turns it off; `BaselineConfig` leaves it
off.

## Enumerating an optional additional cost (#664)

A card with kicker, multikicker or buyback is not one cast, it is
several: an unkicked Burst Lightning and a kicked one are different
moves at different prices with different effects, and a bot only ever
offered the cheap one could never kick anything. Each announced set
walks the whole modes x targets x payments expansion on its own, so
the policy for choosing the sets is what keeps that product finite
([ADR 0073](decisions/0073-optional-additional-costs-and-the-cast-gate.md)
§9):

- **Decline everything, or pay exactly ONE of the offered costs — or,
  on a card with two kicker costs, both.** "Kicker {R} and/or {W}"
  (Thornscape Battlemage, Archangel of Wrath, CR 702.33b) prints lines
  that need both paid, so the pair is one extra announcement (#2153).
  Any other pair of different optional costs (a kicker beside a
  buyback) is a power-set search whose every member needs its own
  affordability probe, and a bot does not take that line; it is never
  offered one it cannot pay for.
- **A repeatable cost is offered up to THREE times.** Multikicker is
  unbounded in paper, but an announcement has to be finite and a
  decision loop has to terminate. Three is a policy number, not a
  rule, and it lives in `legal.maxEnumeratedRepeats`.
- **Priced through the engine's own helper.** `game.AdditionalCostMana`
  (which replaced `AddOptionalCostMana` in ADR 0100 sub-PR 3) adds the
  claimed costs' mana at CR 601.2f, and both the cast path and the
  enumerator reach it through `PriceCast` — so a kicked line is never
  advertised at the unkicked price, which is the same #544 discipline
  the cost modifiers follow.
- **An either/or additional cost is one move per payable branch**
  ([ADR 0100](decisions/0100-delve-either-or-and-variable-sacrifice-costs.md)
  §6). "Sacrifice an artifact or discard a card" is at most three
  announcements, each carrying its `cost_branch` and priced with it, so
  Lightning Axe's "pay {5}" move costs `{5}{R}` and its discard move
  `{R}`. A branch the engine's `AdditionalCostBranchPayableLocked` says
  the seat cannot pay is not offered, and a card with no payable branch
  is not offered at all (CR 601.2h). Each branch's cards are paid by the
  ordinary payment search — the same discard, sacrifice and blight
  payments a mandatory cost gets. One policy on top of the rule: a
  "pay N life" branch is not offered to a seat at N life or less, the
  line the alternative cost's life already refuses (CR 119.4 would allow
  it, and the next state-based check would kill the bot). The life a
  branch pays rides `MoveCost.Life`, and the move label names the branch
  ("Cast Lightning Axe (Pay {5})").
- **An optional cost that pays life is offered only while the seat
  survives it** ([ADR 0100](decisions/0100-delve-either-or-and-variable-sacrifice-costs.md)'s
  2026-11-20 amendment, #5782). Slaughter's "Buyback—Pay 4 life" and
  Phyrexian Scuta's "Kicker—Pay 3 life" are announced like any other
  optional cost, but the set is dropped when the seat can't pay the life
  (CR 119.4, or a rule that stops it paying life) or would be left at 0,
  the branch policy above. The life rides `MoveCost.Life`, so the policy
  prices a bought-back Slaughter at 4 life.
- **A variable sacrifice on a cast is a short ladder of counts**
  ([ADR 0100](decisions/0100-delve-either-or-and-variable-sacrifice-costs.md)
  §6). "Sacrifice any number of creatures" (Vicious Betrayal, Torgaar)
  is offered at zero and then at up to THREE positive counts, smallest
  first, each a prefix of the seat's fuel order
  (`legal.castVariableSacrificePayments`, `maxEnumeratedVariableCounts`),
  so the counts nest. Each count is priced on its own through the one
  pricer with `CostQuery.Sacrificing` set, so Torgaar paid with three
  creatures is offered at `{B}{B}` and a count the seat cannot afford is
  not offered at all. "Sacrifice X lands" (Devastating Summons) is the
  same ladder with the count as the move's `x_value`, starting at one
  when the card's X is the whole of its effect (#810). "Sacrifice X
  creatures. Destroy X target creatures" (Eliminate the Competition)
  lets the TARGETS fix X, and X fixes the one payment: the first X of
  the fuel order. The move label names what is sacrificed
  ("... (sacrificing Bear, Bear)").
- **The move label names the kick** ("Cast Burst Lightning (Kicker
  {4})", "... (Multikicker {G} x3)"), so the kicked and unkicked casts
  of one card are distinguishable in the move list and in a bot-eval
  trace.
- **A gift is one move per opponent** (#1267, [ADR
  0089](decisions/0089-gift.md)). Promising a gift names the opponent
  who receives it, so every set that promises one is expanded once per
  entry of `game.GiftOpponentsLocked` — the list the engine validates
  against — and each is targeted under the PROMISED clause (Long River's
  Pull counters any spell once promised). The unpromised cast is always
  offered beside them. The label names the recipient ("Cast Dawn's
  Truce (Gift a card) → Seat2"). Which opponent to feed is the policy's
  choice; the enumerator only makes sure it has one.

A NON-MANA optional cost (Constant Mists' "Buyback—Sacrifice a land")
is expanded through the same payment search the mandatory sacrifice
cost uses. A cast owing TWO card-shaped sacrifice clauses at once — a
mandatory one and a kicker's — is not enumerated, for the reason
escape's exile-from-graveyard cost is not: the two pools have to be
searched together into one flat list, and no card asks for it.

**A bot never splices** ([ADR 0202](decisions/0202-splice.md) §8).
Splicing reveals a second card from the hand and adds its whole text
and its splice cost to an Arcane spell (CR 702.47). The enumerator
offers no `splices`: each splice card is another set of targets and
another price on top of the modes x targets x optional costs product,
and a bot holding both cards can still cast each on its own. A bot's
cast never names a `splice` target either.

## Enumerating a cast from a zone that is not the hand (#673)

A bot casts from every zone the engine would accept a cast from —
hand, the command zone, its own graveyard, exile and the top of its
own library — at every price the engine would charge. Two questions,
and the enumerator asks the engine both rather than answering either
itself:

- **May this card be cast from here?** The card's own declaration
  (`game.CastableZonesFor` — flashback, escape, Gravecrawler) or a
  granted `game.CastPermission` ([ADR 0066](decisions/0066-granted-cast-and-play-permissions.md)
  — Snapcaster, cascade, impulse exile, warp's recast, a foretold,
  suspended or madness-discarded card). The graveyard is walked on
  every decision, because
  a card's own flashback opens it with nothing granted; exile and the
  library are walked only when something has granted a permission,
  because nothing else can open them.
- **At what price?** `game.CastOffersForLocked` is the one list: a nil
  entry for the printed mana cost when the cast path allows a claim of
  nothing, plus every alternative cost claimable from that zone, in
  announce precedence and already filtered through
  `AlternativeCostPayableLocked`, the predicate the client's picker is
  filtered with too. One move per entry, so a flashed-back Faithless
  Looting and a
  hard-cast one are separate moves at separate prices — the same rule
  the optional costs follow. The enumerator walks it as
  `game.CastOfferGrantsForLocked` (#5081), which pairs each entry with
  the permission a cast claiming it is made under, and prices, times and
  holds each move to a per-type budget under that one: beside Muldrotha,
  Green Goblin's granted mayhem is cast under Goblin Formula and spends
  none of Muldrotha's types, whichever of the two came first.

A third question the same walk answers, and the reason an adventure
needed no code here: WHICH FACE. `Card.CastableFaces` offers both
halves of an adventure (CR 715.3) and of a modal DFC, and a grant that
names faces NARROWS the choice to exactly those (CR 715.4's "cast the
creature from exile") — `faceForCastLocked`'s own rule, so a half the
enumerator offers is a half the announce path accepts.

A zone the card PRICES must be paid for. A Faithless Looting in the
graveyard is never offered at the {R} in its corner, because
`validateCastPathLocked` would refuse that cast and the enumerator
must not offer a move the engine refuses.

The move label names the price and, when the price eats cards, what it
ate: `Cast Voracious Typhon from graveyard (Escape—{5}{G}{G}, Exile
four other cards from your graveyard, exiling Fuel 0, Fuel 1, …)`. The
life half of a pitch rides `Move.Cost.Life`, so a policy reading only
the wire payload does not price Force of Will as free.

### The card component of an alternative cost

Escape's "exile N other cards from your graveyard", Force of Will's
pitched blue card and Daze's returned Island are all one mechanism: a
COST paid in cards, named on the wire as `alt_cost_ids`. The
candidates come from `game.AltCostCandidatesLocked`, which shares its
per-card predicate with the announce validator, so a payment the
enumerator builds is a payment `CastSpell` accepts.

**Up to THREE payments are enumerated per offer** —
`legal.maxEnumeratedCostPayments`, beside `maxEnumeratedRepeats` and
for the same reason. It was ONE until #1013, and the cap was never the
real constraint: the missing EVALUATION was. [ADR
0033](decisions/0033-ai-bot-seat.md) §1's corollary is that a variable
in a cost must not become an arity of the target cross product —
escape-five over a twenty-card graveyard is 15,504 payments, each
needing its own price — and the payments were indistinguishable to a
policy that priced the battlefield and the seats and valued a card in a
graveyard at nothing. It picked between them by index, so an Uro
escaping over a graveyard holding a second Uro, a Snapcaster target and
three lands ate whichever three were oldest.

Two things changed, and the corollary still holds.

**The payments are priced.** `aiseat.CostFuelPricer` is
`TargetOrderer`'s twin: an optional Policy extension the runner asks
for once per decision, threaded into the enumerator as
`legal.Options.OrderCostFuel`. It is a second hook rather than a second
meaning for the first because the two ask OPPOSITE questions — a
target order ranks the board by importance and the enumerator keeps the
TOP of it; a fuel price ranks a seat's own cards by what it would lose
and the enumerator spends the BOTTOM. A policy that answered one with
the other would pitch its best card every time. A policy with no
opinion gets `AltCostCandidatesLocked`'s zone order, byte-identical to
what it got before.

The heuristic's answer is `heuristic.fuelValue`
(`aiseat/heuristic/fuel.go`), in three cases:

| where the card is | what it is worth |
| --- | --- |
| in hand, or the command zone | `Weights.Hand` (the number `Evaluate` already charges per card in hand) plus what it would do if it resolved |
| a graveyard or exile, and the seat can still CAST it (escape, flashback, a granted impulse — read off the view's own `castable_here` / offer stamps) | `Config.FuelIdle` plus `Config.FuelRecast` × the same card-in-hand price: a real card, at a discount, because it needs its own cost and its own window |
| a graveyard or exile, and it is idle | `Config.FuelFloor` for a LAND, `Config.FuelIdle` for anything else. That gap is the whole of "eat the lands, not the spells" |
| on the battlefield (Daze's Island) | the same `boardValue` the rest of the evaluation uses |

Neither floor is zero: a card nobody can use today is still one
tomorrow's delve or flashback might want, and zero would make every
unreadable card the first thing a cost ate.

**Delve** (CR 702.66, [ADR 0100](decisions/0100-delve-either-or-and-variable-sacrifice-costs.md)
owner decision 3) is priced out of the same fuel. A delve cast is
offered TWO payments, both drawn from the graveyard in the seat's
`OrderCostFuel` order: the FEWEST cards that make the cast affordable
at the largest X the seat can reach (the ordinary move, emitted per
target set — the empty payment when the pool already pays), and the
FULL budget, `min(CastPrice.DelveBudget, graveyard size)` cards,
offered once against the first announcement out of the leftover
budget, like an alternative-cost payment. Murktide Regent and
Soulflayer want the second. `valueOfCast` charges every delved card its
fuel price, exactly as it charges escape's exiles, so the policy
compares the two on what each spends. A seat that controls Teval,
Arbiter of Virtue ("Spells you cast have delve", ADR 0100 sub-PR 2)
gets the same two payments on every cast: the enumerator asks the one
`DelveForLocked`, which reads the grant off the battlefield.

With `Config.DelveSavesMana` (`delve_saves.go`, #7318) the bot pays a delve
spell it has decided to cast with the fuller delve when the saved mana has a
use this turn. `FuelIdle` charged each delved card for a use the policy cannot
see, and the saved mana was worth nothing, so Treasure Cruise was cast for
{7}{U} over thirteen dead cards. The swap needs two things. Nothing the bot can
see of its own may use its graveyard: no row that reads it, no card castable
from it, no other delve spell, no card in hand that targets a card there. And
the rest of the hand must be able to take more mana after the cheaper payment
than after the dearer one, counting the casts on offer that are worth making,
spare mana rocks, and instants held up. It chooses between payments only: a
delve spell the bot would not have cast stays uncast. `BaselineConfig()` turns
it off; `heuristic-delveflat` seats today's heuristic without it.

**And the extra payments spend no target budget.** They are offered in
a second pass, out of whatever `MaxExpansionPerSource` the target walk
did not use, against the FIRST announcement it made — the same spell
with the same targets at a different price, which is what they all
are. An Uro with no targets has eleven unspent and gets its
alternatives; a removal spell with an escape cost over a wide board
spends its budget on targets and gets none. The corollary is enforced
rather than restated.

ONE function answers both halves, and that is deliberate: the
enumerator reads it to decide which payment to OFFER, and
`valueOfCast` reads it to price the payment it was offered. A second
scorer for the ordering would eventually disagree with the first about
what an escape costs, and the bot would take a payment it then priced
as a mistake. It also closes #673's declared gap — a non-hand cast
still costs no card in HAND, and what it really spends is now the
alternative cost's own price rather than nothing.

### A cost whose COUNT the activator announces (#1213 / #1421)

"Sacrifice one or more artifacts" (Radiant Lotus), "Sacrifice X
Treasures" (Grim Hireling), and "Tap X untapped Foods" (Apothecary
White) are the third variable in a cost, after the card-shaped payment
above and multikicker's repeat. Unlike either, what varies is a NUMBER
the activator names at announce, and every value of it is the same
ability with the same target at a different size.

**Up to THREE counts are enumerated per ability** —
`legal.maxEnumeratedVariableCounts`, beside `maxEnumeratedCostPayments`
and `maxEnumeratedRepeats` and for the same reason: [ADR
0033](decisions/0033-ai-bot-seat.md) §1's corollary that a variable in
a cost must not become an arity of the target/mode cross product. An
open count over a ten-artifact board is ten counts, and a budget spent
ten ways there would never reach a second target.

The counts offered are the SMALLEST ones — the clause's floor and the
two above it. Small is the conservative direction for a cost: it spends
the least board, and a policy that wants more can take the biggest of
the three. Inside each payment the permanents are already ordered
cheapest-to-keep first, by the same `Options.OrderCostFuel` hook the
card-shaped payments use, then by
`game.SacrificePaymentOrderForEffect`'s policy-neutral tie-break
(tokens, then lower mana value, then the ability's own source last). So
the counts NEST: a bot asked to sacrifice three eats the same two it
would have eaten to sacrifice two.

For a `CountFromX` sacrifice or tap-others clause the announced X IS
the count, so the move's `x_value` is the size of the payment it
carries rather than a value solved from the mana cost. The tap-others
enumerator uses the same three-count ceiling and nested, cheapest-first
payments. `effects.Register` refuses a cost that also puts `{X}` in its
mana component, or that has two CountFromX components, because one
announced number cannot pay two independently chosen counts. It also
refuses CountFromX on a mana ability, which has no X announcement.

The RETURN-to-hand component (`return_ids`) has no count to vary: every
printed clause returns exactly one permanent, and the enumerator offers
one move per candidate, cheapest-to-keep first, out of the ordinary
`MaxExpansionPerSource` budget.

### A waterbend payment (#1310 / #1311)

"Waterbend {8}: Transform Aang" and "Ward—Waterbend {4}" let the payer
tap untapped artifacts and creatures, each paying {1} of the generic
(CR 701.67a). A seat with no mana but a board of creatures can therefore
pay, and an enumerator that asked only "can the pool pay" would never
offer the move. `legal/waterbend.go` offers **one** payment, as crew
does: the permanents in the order the seat misses least — free ones
first (an artifact that is neither a creature nor a mana source, taken
whenever the budget allows), then creatures that make no mana (a
blocker spent each), then mana sources (tapping one for waterbend pays
what tapping it for mana would) — and the smallest prefix of that order
that makes the rest affordable. For "Waterbend {X}" it offers the
largest X the taps and the mana reach together, never below the printed
floor (Katara's "X can't be 0"). The heuristic prices each tapped
creature as a spent blocker, exactly as it prices a crew tap.

## Ordering target expansion by threat (#687)

`legal.Options.MaxExpansionPerSource` is spent in candidate order, so
before this the answer to "which twelve of an opponent's twenty
permanents may the bot point a removal spell at" was whatever order
`LegalTargetsForEffect` happened to walk the battlefield in — and the
table leader's best creature could simply be absent from the move
list, at which point no policy could pick it. [ADR
0033](decisions/0033-ai-bot-seat.md) §1 promised an ordering from the
start and it was not built until now.

**It is a hook, not a scorer in `legal`.** Ranking a board is a policy
question and `legal` may not import `aiseat` (which imports it), so
the enumerator takes `Options.OrderTargets` and the seat that wants an
order supplies one: `aiseat.TargetOrderer`, an optional Policy
extension the runner asks for once per decision. A policy with no
opinion pays nothing and gets exactly the enumeration it got before.

The heuristic implements it with the SAME functions it scores
everything else with — `Weights.Threat` for a seat (the one the attack
rotation ranks opponents with) and `Weights.boardValue` for a
permanent (the one `Evaluate` adds up, so #727's attachment roles and
every restriction discount apply). There is no second scorer to drift
from the first.

Two things it deliberately does not do:

- **It does not know what the spell is**, so it cannot prefer an
  opponent's creature for a Murder and your own for a Giant Growth.
  The ordering is by IMPORTANCE — the biggest objects on the table
  survive the cap, whoever controls them — and choosing among the
  survivors stays `Decide`'s job, where the spell is known. Its only
  power is to stop a target being dropped, and dropping the board's
  biggest permanent is wrong for every spell.
- **It prices nothing off the battlefield.** A spell on the stack and
  a card in a graveyard score zero, which keeps them in the engine's
  own candidate order. Those clauses have a handful of candidates and
  the cap does not bite on them. (A card in a graveyard is priced by
  the FUEL hook above, and deliberately not by this one: what a card
  is worth to SPEND and what it is worth to TARGET are different
  questions, which is why #1013 added a second hook rather than
  widening this one.)

The sort is stable, so equal scores keep the engine's order and two
enumerations of one board produce the same move list — which is what
makes a decision log replayable.

### The bot's own seat after its opponents (#6848, S75)

With twelve or more candidates for a spell's first clause, the capped
enumeration gives each first pick exactly one later pick, the first in
`TargetOrder`'s order. Players were ranked by `Threat`, the bot's own
seat included, so when the bot led the table every Arc Trail "creature
and …" pair ended at its own face: 12 of 40 casts in round 12 hit the
caster. With `Config.OwnSeatLast` (on) `TargetOrder` ranks the bot's own
seat after every opponent, so each first pick is paired with an
opponent first; the bot's own permanents keep their place (a pump's
pick is chosen among the survivors by `Decide`). The ordering, not
`legalStepSets`, is changed: it is the policy's view of which picks
matter, and it leaves the enumerator's budget rule alone. The kill
search also drops a card's option that damages the bot's own face when
another option of the same card reaches as far without it (M4 30422's
line sent Arc Trail's 2 at its caster while "heuristic2 and heuristic3"
was offered). `heuristic-ownseatfirst` turns it off; `BaselineConfig`
leaves it off. The strength position `burn-self-1055dffc-1444-s0`
(area `targeting`) is M1 seed 30107's round-8 window replayed on
develop: the bot leads at 32 life, its move list now pairs every
creature with an opponent, and it must kill Dire Fleet Daredevil rather
than aim Arc Trail at its own creatures. A position freezes the move
list, so the enumeration itself stays guarded by
`TestArcTrailOffersACreatureAndAnOpponent`.

With `Config.BeneficialOrdersOwnFirst` (on, #7854) the order knows a clause
that helps what it picks. The enumerator sets
`legal.TargetCandidate.Beneficial` from the clause's `Beneficial` flag, for a
spell's and an activated ability's clauses, and `TargetOrder` then ranks the
bot's own permanents and its own seat before every opponent's. Rootcast
Apprenticeship ("Choose three", judged59 seed 7990307) gets one or two offers
for each selection of modes, built from the first candidate of each clause:
every offer put its counters on an opponent's Hydra Broodmaster and nearly
every Squirrel went to an opponent, so the bot chose three artifact sacrifices
from a player with no artifact. Its counters and Squirrel clauses now declare
`Beneficial`. Clauses that declare nothing, or harm, keep their order.
`BaselineConfig` leaves it off; `heuristic-without:BeneficialOrdersOwnFirst`
turns it off.

### An "up to N targets" clause's fullest set (#6716, S75)

The ordering decides which single picks survive the cap, but the walk
spends the cap on every 1-set before any 2-set, so over a busy board a
multi-target clause was offered single picks only. Lord Windgrace's −11
("Destroy up to six target nonland permanents") destroyed one permanent
in four of the games #3615's round 9 lost to the pin, where six would
have won.

With `Config.FullestTargetSets` (on) the heuristic is an
`aiseat.FullestSetsOfferer`, and the runner sets
`legal.Options.FullestTargetSets`. A clause that takes two or more
targets is then also offered, ahead of the walk, its fullest set on each
side of the table: the opponents' best-ranked candidates, as many as it
takes, and the seat's own. `Decide` prices each set as it prices any
move, so the −11 names six opposing permanents and never its own
Windgrace. The enumerator half is [ADR 0033's amendment of
2026-12-17](decisions/0033-ai-bot-seat.md#amendment-2026-12-17-6716-an-up-to-n-targets-clause-is-offered-its-fullest-set).
`heuristic-singletargets` seats today's heuristic without it; the
measurement is in
[the measurement](bot-measurements/6716-an-up-to-n-targets-clauses-fullest-set.md).

### A wrapper forwards what it wraps (#1060)

Both hooks are **optional Policy extensions**, found by type assertion
on the policy the runner holds — and an assertion that answers false
is indistinguishable from a policy with no opinion. No error, no log
line, no failing test: the feature simply does not happen.

That is exactly what happened. Every shipped tier is the heuristic
inside a wrapper (`rules.Filter` for `heuristic`, `model.Policy` for
`assisted` and `strong`), neither wrapper forwarded either hook, and
both orderings were dead on every seat the lobby could create — for a
month, while the pin tests went on passing against a bare
`heuristic.New()` that no seat is ever given.

The fix is one mechanism rather than two forwarding methods. A wrapper
declares **what it wraps**, once:

```go
func (f *Filter) Unwrap() aiseat.Policy { return f.Inner }
```

and every lookup goes through `aiseat.Capability[T]`, which walks that
chain outward-in and takes the **outermost** implementer. Outward-in
is the whole of the semantics, and it is right in both directions: a
wrapper that implements an extension itself means to override it
(`rules.Filter` is a `Tracer`, and Layer A's own verdict is the one
that must be reported), and one that does not means to be transparent.
An optional interface added next year is forwarded by every wrapper
without anybody editing one.

`tiers/tiers.go` holds a compile-time assertion that each layer it
assembles is an `aiseat.Unwrapper`, so adding a wrapper to a tier
without teaching it the chain is a build failure rather than a feature
that quietly stops happening. The runtime half is
`TestEveryShippedTierForwardsItsOptionalHooks`, which builds every
tier through the factory and asks it everything the runner and the
enumerator will ask it.

## Proliferating (#2525)

A proliferate (CR 701.34a) asks the proliferating seat which permanents
and players with counters get another counter of each kind. The
enumerator offers the empty answer (always legal), the engine's
suggested set as ONE whole move, first, and then the subsets its walk
reaches. The suggested set is the beneficial pick: every permanent or
player of the seat's own that a counter helps, and every opponent's one
it hurts (a -1/-1 or stun counter, poison, rad), where a single unwanted
kind rules a permanent out. It is offered whole on purpose: on a board
wider than the expansion cap the walk never builds the large set, and a
bot that could only name small ones would strand the rest.

The heuristic scores an answer by its overlap with the suggestion (+1 a
member, -1.5 anything else), so the exact suggestion wins, a strict
subset ranks below it, and with nothing suggested it chooses nothing.
The same table of harmful counters serves the client's pre-selection and
the bot, so they cannot drift. The model tiers get the same move list and
the same labels (`proliferate <name> …`, seats by name).

## Choosing a Ring-bearer (ADR 0114 §7)

When the Ring tempts a bot seat that controls two or more creatures, it
owes a `ring_bearer` prompt (one creature is chosen by the server). The
enumerator offers one move per creature, labelled `choose your
Ring-bearer: choose Ring-bearer <name>`, and the prompt always has an
answer: it is only asked with candidates, and the submit re-check
refuses only a creature that has gone, leaving the rest open.

The heuristic gives the Ring to the creature that attacks hardest: the
highest power, then one that can attack this turn (untapped, not
summoning sick), then the current Ring-bearer, which costs nothing to
keep. A creature the Ring's "is legendary" would put into the legend
rule against a same-named legendary permanent the seat already controls
goes last. The same price orders the pool before the enumerator's cap
(`legal.Options.OrderRingBearer`, the `aiseat.RingBearerOrderer` hook,
forwarded through every wrapper like the two above), so on a wide board
the best candidates are the ones offered.

The cleanup discard to hand size has the same kind of hook (#6592):
`aiseat.DiscardPricer`, threaded in as `legal.Options.OrderDiscard`,
prices each card in hand and the enumerator orders the hand cheapest to
keep first before it spends its twelve subsets. Without it a discard of
three from ten held the hand's first two cards in every subset offered,
whatever they were. The heuristic's price is the one its discard score
already used (`handKeepValue` less `discardPayoff`,
`heuristic/discard_order.go`), so the first subset offered is the one it
scores highest. `Config.OrderDiscards`, off in the arena's
`heuristic-nodiscardorder`.

A cast's payment has one more hook (#6677, #6678): `aiseat.ManaKeeper`,
threaded in as `legal.Options.KeepManaSources`, chooses which of the
seat's mana sources the cast leaves untapped. See [Which sources pay for
a cast](#which-sources-pay-for-a-cast-6677-6678-s75).

The model tiers see the Ring in the board text: one `emblem:` line per
emblem, the Ring with its count ("The Ring (tempted 3 times): …"), and
a `Ring-bearer` tag on the creature. Legendary and the evasion reach the
evaluator through the effective type line and the block refusals, with
nothing new. The Ring's other three lines (ADR 0114 PR 3) are ordinary
triggers the seat controls: the loot's discard is the usual discard
prompt, and the end-of-combat sacrifice and the life loss ask nothing.

## Taking the companion (ADR 0172 §7)

A deck may reveal a companion that waits outside the game
([ADR 0172](decisions/0172-companion-a-card-outside-the-game.md)). The
enumerator offers its special action (`kind: "companion"`, "Pay {3}: put
<name> into your hand (companion)") from the seat's own
`Player.Companion`, through the same per-card walk as a hand card's
foretell, so the timing (your main phase, empty stack) and the {3} are
the engine's own answer. The heuristic prices it as a known card drawn
(`valueOfCompanion`): `Weights.Hand`, plus a tenth of that per point of
the card's mana value. That is above the flat special-action price, so
the seat takes it with mana it would otherwise not use, and below a real
spell of the same size, so it does not skip a cast for it.

The companion stays available all game, so `Config.CompanionWaits`
(`companion_waits.go`, #6768) makes it wait when taking it now costs
something. Its {3} counts against a held answer's mana (`holdUp` looked for
the card in every zone but outside the game, and read the cost as unknown).
It is priced just below a cast that clears the window's bar and that the
open mana can't pay for beside it, so a Signet goes first on two or three
lands. It is worth nothing while the hand has no room: one more card would
be past the maximum hand size after the turn's land drop and a cast the
leftover mana pays for, and no surplus land is in hand to discard. Before
it, the bot took Jegantha into a hand of seven on turn 3 and discarded Path
to Exile, Swords to Plowshares or Lightning Greaves at that turn's cleanup.
`BaselineConfig()` turns it off; `heuristic-without:CompanionWaits` seats today's
heuristic without it. The model
tiers see every seat's companion in the board text, one
`companion (outside the game): <name>` line per seat that has one.

## Rolling the planar die (ADR 0216 §4, #6519)

On a Planechase table the enumerator offers the planar die special action
(`kind: "planar_die"`, CR 901.9) to the active seat in its main phase with
priority and an empty stack, when it can pay the die's `{N}`. The heuristic
(`valueOfPlanarDie`) reads the cost from the view's
`planechase.die_cost`, already through the CR 601.2f pass: at `{0}` (the
first roll of the turn) it takes the roll at the flat special-action price,
so the seat rolls once it has nothing better to do in that main phase; at
`{1}` or more it never rolls, because the evaluator cannot see what a chaos
face or a planeswalk is worth and would otherwise tap its lands into the
die every turn. `aiseat/planar_die_bot_test.go` holds both halves on a
two-seat Planechase table of blank planes.

## Taking a card from the sideboard (ADR 0191)

A deck's sideboard is the cards the seat owns outside the game
([ADR 0191](decisions/0191-a-sideboard-is-the-outside-the-game-pool.md)).
A wish or Extrapolate the Impossible asks the seat for them with a
`choose_cards` prompt that declares `choose_destination: "outside"`; the
enumerator offers `choose nothing` (when the card says "may") and every set
the engine accepts, so a pair with the same name is never offered. The
heuristic prices an answer as the cards it takes
(`valueTakenFromOutside`): each named card is worth its `cardValue` plus the
library-take floor, so the seat takes the best card rather than none. The
built-in bot decks have no sideboard, so the prompt only reaches a bot with
a deck someone built for it. The model tiers see their own sideboard in the
board text (`your sideboard (outside the game): …`) and an opponent's as a
count.

A pick that then casts or plays what it names (Spawnsire of Ulamog's free
cast, Wish; `choose_destination: "cast_free_outside"` / `"play_outside"`, #3955)
is priced as the same take, and the enumerator offers every card a permission
opens in the sideboard as a cast ("Cast Ulamog's Crusher from outside the
game") or a land play at every price the engine accepts. An "any number" pick
from the database also offers the whole suggestion list as one answer. The
heuristic finds a card it owns outside the game when it prices the cast, and a
free cast from outside costs it no card in hand.

Wish gives the seat a standing right to play one card chosen when it is
played. A seat whose pool is the card database is offered
`outside_play` ("Wish: name a card you own from outside the game to play this
turn", a `special_action`-kind move) while its sideboard is empty; the pick it
opens is answered like any collection pick, and the named card is then cast
as an ordinary move. A seat with a sideboard needs no such move: its cards
are cast directly.

## Never offered a banned cast (#760)

The announce-time cast gate (`game.CastGateLocked`) is called once per
candidate cast in `castMovesForCard`, and it is the SAME function
`CastSpell` refuses with. A bot under a Rule of Law that had already
cast a spell would otherwise be offered the cast, refused, and offer
it to itself again on the next decision — the stall that shared
predicates exist to prevent. The view's `cant_cast` stamp is the third
reader of the same answer, so the human client greys exactly what the
bot is not offered.

## Another player's "any player may activate" ability (#1793)

Some activated abilities say "Any player may activate this ability"
(Xantcha, Sleeper Agent, Feral Hydra, Excavation; CR 602.2). The
enumerator offers such a row to every seat with priority and the mana
to pay, on whoever's permanent it is, through the same
`game.MayActivate` the engine refuses on (ADR 0106 §1). The move's
label names the permanent's controller — "Xantcha, Sleeper Agent
(controlled by Alice): {3}: …" — so a model tier can read whose
permanent it is reaching across to.

The heuristic takes such a move on ANOTHER player's permanent only when
the catalog row declares a purpose for the activator (owner decision 2,
ADR 0106 §1 decision 8). The purpose rides the wire row as
`purpose: {draws, controller_loses_life}`, and the policy prices it as
the cards it draws plus the life the controller loses, the second only
while that controller is a live opponent whose life can matter. A row
with no purpose scores below passing, so a bot never pumps an
opponent's Flailing Ogre or grows an opponent's Feral Hydra with its own
mana. Its own permanents' rows are scored like any other ability.

An any-player MANA ability (Mana Cache, #1864) is offered the same way,
as a `mana` move labelled with the controller, to the seats
`game.MayActivateMana` names. The heuristic prices every bare mana move
below passing (`ManaFloat`), so it never floats mana off an opponent's
Mana Cache, or its own; the auto-tapper does not plan a source with no
`{T}` either.

## Never offered an attack it cannot pay for (#1063)

The same shape, one step over. Propaganda, Ghostly Prison and Sphere of
Safety make attacking their controller cost mana at CR 508.1h
([ADR 0080](decisions/0080-attack-taxes.md)), and an attack tax is the
first thing that can make a DECLARATION fail for want of it.

`legal/combat.go`'s attack arm prices every candidate through
`game.PriceAttackDeclarationForEffect` — the SAME function the
declaration verbs charge with — and drops the move when neither the
seat's mana pool nor the auto-tapper can cover it. A move that is
offered on the strength of the tapper carries `auto_tap` in its params,
because `Move.Params` is exactly the payload that performs the move.

Two things follow that are worth stating:

- **The policy weighs the price, it does not merely tolerate it.**
  `MoveCost.mana` carries the cost string onto the wire (a policy may
  not import `internal/game`, ADR 0033 §3, and an attack has no printed
  cost to read off the CardView), and `attackValue` subtracts its mana
  value times `Config.AttackTaxPenalty` — 0.30 by default, so one point
  of tax is worth about one point of power getting through. A bot with
  two lands and a 1/1 passes rather than spending its turn for two
  damage. `LethalBonus` still dwarfs the term, so a lethal swing
  happens at any price the seat can pay.
- **Per-creature enumeration composes with a per-declaration charge.**
  The enumerator offers one move per (attacker, target) pair and the
  engine charges one declaration verb call at a time, so three separate
  attacks under Propaganda pay {2} three times — the same {6} one bulk
  `declare_attackers` pays. After each declaration the seat's mana has
  shrunk and the next enumeration prices the next attack against what
  is left, so a bot cannot strand itself mid-swing.

The human client reads the same price from
`turn.attack_targets[].tax` and labels its attack controls with it, so
what the bot is refused and what a person is warned about come from one
number.

## Cashing an edge two turns out (#1409)

The heuristic plans an attack one creature at a time, and two checks
used to decide it: `lethalPush` ("does everything I have kill them
now?") and `attackValue` ("is this one attack a good trade?"). Between
them sat the board that stalled the S31 gate: two seats under 7 life
behind full, even boards, one side a Drake up. All-in puts one Drake
through for 3, which is not lethal, and every single attack is blocked
at a loss, so neither seat declares the first attacker and the game
waits for a library to run out.

`heuristic/race.go` adds the two-turn race, three numbers computed
with the same blocker matching `lethalPush` uses:

- **now**: what the swing connects for after the defender blocks to
  survive, losing as few creatures as it can;
- **next**: what the bot's survivors connect for next turn into what
  the defender kept;
- **crack-back**: what every opponent's creatures connect for on the
  turn in between, all of them swinging at the bot, into what it kept
  home.

The bot commits when now + next is at least the defender's life and
the crack-back is less than its own. The swings it tries are prefixes
of the bot's creatures in evasive-first order, and the one it sends is
the one that ends the game soonest ([Which swing the race
sends](#which-swing-the-race-sends-2400)). Every creature outside it
stays home, because that reserve is what the crack-back check counted
on. The
decision's reason says so in those numbers: `attack: two-turn race — 3
now + 3 next turn ≥ their 6 life; crack-back 0 < my 6`.

It is deliberately pessimistic wherever the estimate could make the bot
suicidal: no blocked attacker of its own is home for the crack-back, the
defender counts as both attacking with everything and keeping
everything home, a trampler is held only by a blocker that absorbs all
of it, and menace counts as unblockable. A blocked attacker counts
toward next turn only when nothing the defender could put in front of
it kills it (#1527), spare blockers ganging up on it included (#1548,
below). A perfect mirror has no race — nothing is left over for next
turn — and the bot does not invent one.

### Gang blocks (#1548)

A block move names one pair, so two Ogres on a Wurm are declared one at
a time. The block planner scores each one as the whole group in front of
the attacker, less what the group without it already did:

- **the kill**: does the group kill the attacker now, when it did not
  before? Combat damage is played in its two steps: a first striker
  picks off the blockers it can before they deal regular damage, and
  spends that damage on the ones that would finish it; a deathtoucher
  needs one point per blocker; a double striker hits twice.
- **the losses**: the attacker divides its damage as badly for the
  defender as it can, so the group loses the most value whose lethal
  damage adds up to the attacker's power. A second Ogre on a chumped
  Wurm costs nothing, since the Wurm's 7 kills one Ogre either way.
- **the damage saved**: a trampler puts over what its blockers do not
  absorb, so a second chump on a Wurm saves its toughness. The same
  overflow counts toward whether the bot is desperate enough to chump.

The race predicts the same defender. Once the defender would survive,
the model adds spare blockers to any block that does not kill its
attacker when the kill is worth what they cost, and the joiners soak up
a trampler's overflow as they go. A blocked attacker of the bot's lives
into next turn only when its blockers plus every spare blocker that
could join them cannot kill it.

### Blocks that survive as a set (#3066)

Blocks are declared one at a time, and each is scored on its own, so a
defender could pick a set of good blocks that lets lethal damage
through. In the full seed-1409 Wurm mirror the defender, on 3 with its
3/3 commander, faced a Bear and a 3/3 commander. The Bear block scored
best (+6.90: it kills the Bear and loses nothing), and the commander's
3 killed it. Commander on commander takes 2 and lives.

With `BlockSetSurvives`, the block planner first asks whether finishing
the declaration now kills the bot: its life, ten poison counters from
infect and toxic, or the table's commander damage (21) from one
commander. A trampler's overflow, a double striker's second hit and a
menace attacker with one blocker count as getting through. If finishing
now survives, nothing changes, since blocking more never lets more
through. If it kills, each block on offer is asked whether some way of
spending the creatures still free after it survives. Which creature may
block which attacker is read off the block moves on offer. The search
stops at the first set that survives, prunes a branch whose free
creatures could not stop enough damage even one attacker each, and gives
up after 2000 boards (`blockSearchBudget`), when the block counts as
unknown.

- **Some block leaves a way to live:** the bot declares the best-scored
  such block, even at a score of zero or less. When this changed the
  pick, the reason says so:
  `block: chump to survive, a set that survives (+6.00)`.
- **None does:** the old decision, unchanged.

| Switch | Default | What it counts |
|---|---|---|
| `BlockSetSurvives` | on | When finishing the declaration kills the bot, only blocks after which some set of blocks survives, whenever one exists. |

`BaselineConfig()` turns it off. The decision and its numbers are in
[ADR 0126's amendment on blocks that survive as a
set](decisions/0126-bots-that-play-their-decks.md#amendment-2026-10-12-blocks-that-survive-as-a-set),
accepted on 2026-10-12. The horizon's unneeded waiting turn the
full Wurm mirror showed was #3080 (`HorizonRecastsSameTurn`, below).

### A desperate block keeps the most life (#6570, S75)

Once a hit would leave the bot at or below `BlockChumpLife` (8), each
point a block saves was worth a flat `DesperateDamage` (2.0). Every
point was alike, so a block that saved one point and killed a small
attacker could outscore one that saved five and lost the blocker. At
10 life facing exactly 10 (a 3/2, a 5/5 Kokusho and two 1/1 Spirits),
a 2/2 flier blocked a Spirit, ended combat on 1 and died to a
one-point drain; chumping Kokusho would have left 5.

With `Config.BlockLifeCurve` (on), the saved points are worth at least
what they are on the evaluation's own life curve at the total the
combat leaves (`desperateSaved`: `Weights.LifeCostValue(life,
through) − LifeCostValue(life, through − saved)`). Below `DangerLife`
(10) the curve is quadratic, so the points that keep a seat off 1 are
worth far more than those that keep it off 6. The Kokusho chump is
worth 15.6 there, the Spirit block 3.9. Above the danger zone the curve
is the flat `Weights.Life`, under `DesperateDamage`, so nothing changes.
Blocks that are not desperate keep `MarginalLife`. `BaselineConfig()`
turns it off; `heuristic-noblockcurve` seats today's heuristic with
the flat price.

### Life bars as a share of the starting life (#7192, S75)

`BlockChumpLife` (8) and `Weights.DangerLife` (10) were absolute totals
tuned for a 40-life Commander table, where 8 is a fifth of the starting
life. At a 20-life duel it is two fifths, so most of a Standard game was
played "desperate": in 120 Standard self-play games the bot chumped 62
times with 5 or more life to spare after taking the hit, throwing an
attacker away to save two or three points.

With `Config.ScaleLifeToStart` (on, `start_life.go`; the owner's decision
of 2026-12-22 on #7192) each bar is the same share of the table's starting
life (`settings.starting_life`) that it is of 40, rounded half up: a
20-life seat chumps at 4 and feels danger under 5, a 30-life seat uses 6
and 8, and a 40-life table, or a view without settings, keeps 8 and 10.
`DangerLife` carries the life curve with it (`MarginalLife`,
`LifeCostValue`, the crack-back's `lifeLossCost`), and the same switch
scales the bars defined by it or by the same 40-life share:
`BlockCardTradeLife` (20), `phyrexianLifeFloor` (10) and
`doomedOutletLifeAfter` (10). `FinishLife` and `ConcedeLife` (3),
`LifeFloor` (1) and `doomedOutletMaxLife` (2) stay absolute: they measure
a burn spell's reach or a single payment, not a share of the game.
`BaselineConfig()` turns it off; `heuristic-fixedlife` seats today's
heuristic with the absolute bars.

`Config.ScaleReserveLife` (on) scales `ReserveLife` (25) the same way,
under `ScaleLifeToStart`: the bot keeps `AttackReserve` bodies home below
13 at a 20-life table rather than from its first turn. It changes
attacks rather than blocks, so it has its own switch;
`heuristic-fixedreserve` seats today's heuristic without it.

### A token maker's tap leaves its tokens at home (#7935, S75)

`Config.TapKeepsBlockers` (#6791, `tap_keep.go`) charges an activation that
taps the bot's creatures the crack-back it lets through without them. With
`Config.TapKeepCountsTokens` (`tap_keep_tokens.go`), the creature tokens the
same activation makes stay home beside the blockers that remain: the row's
declared `creature_tokens`, plus, for a count-at-resolution row
(`tokens_per_controlled`), the creatures of that subtype the bot controls, as
`tokenPayoffValue` counts them. Each is the declared token body when there is
one, else a 1/1. A token made after attackers are declared can still block.

In data73 (seed 7307509, turn 6) Krenko, Mob Boss at 7 life with three Goblins
was priced −25.16 in every window as a lost blocker, though its {T} left three
Goblins for the one it tapped. The bot passed that turn and the next with a
lethal attack coming. `BaselineConfig()` turns it off;
`heuristic-without:TapKeepCountsTokens` seats today's heuristic without it.
[Measurement](bot-measurements/7935-a-token-makers-tap-keeps-its-tokens.md).

### A combat's drains before a block calls it survivable (#6791, S75)

`Config.BlockLifeGainDrains` (on, `block_drains.go`) takes, before a
block decides whether the combat leaves the bot at `BlockChumpLife`, the
life the attacking seat's "each opponent loses N" life-gain rows take per
lifelink event (Marauding Blight-Priest). `Config.BlockTargetDrains` (on)
adds its "target opponent loses that much life" rows (Vito, Thorn of the
Dusk Rose, Sanguine Bond, Exquisite Blood), each lifelinker's whole
combat damage per row, when the bot is that seat's only live opponent or
when that drain on top of the combat's damage would kill the bot (its
controller takes the kill). `BaselineConfig()` turns both off;
`heuristic-noblockdrains` seats today's heuristic without either, and
`heuristic-noblocktargetdrains` without the second.

### No chump under a held Fog (#3615 blocks1, S75)

After blockers are declared, `shieldSave` casts a held shield that
declares `prevent` (Riot Control, Holy Day, Moment's Peace, Fog) when
the combat damage still coming at the bot is lethal. The block planner
did not know it would: facing lethal it chumped with what it had, then
cast the Fog, which prevented the damage the chumps had died for. Zinnia,
Valley's Voice went to the command zone twice that way in blocks1's
games.

`Config.BlockHeldFog` (on, `block_fog.go`): when the damage the
declaration lets through is lethal and the bot holds such a spell at
instant speed that its open mana pays for, a block saves no life. It is
scored only for what it kills and loses, and it is not taken at all when
what it saves would end the lethal, since the Fog would then stay in
hand. A double block's half is priced the same way. A planeswalker's
loyalty is unchanged: the Fog prevents damage to the bot, not to its
walker. `BaselineConfig()` turns it off; `heuristic-chumpunderfog` seats
today's heuristic without it.

`Config.HeldFogReadsCantCast` (on, `block_fog.go`, #7252, #3615 judged25):
a Fog in hand that carries a `cant_cast` stamp is not counted. The stamp
is the cast gate's own refusal, so under the attacker's Dragonlord
Dromoka ("your opponents can't cast spells during your turn") Riot
Control never comes. Without it the bot declared no block at 26 life
facing 33 in the air and died, where Zinnia on the Ur-Dragon left it on
3. `heuristic-fogignorescantcast` turns it off; `BaselineConfig()` leaves
it off.

`Config.HeldFogPaysColors` (on, `block_fog.go`, #7801, #3615 data66): a
Fog in hand is counted only when the bot's open mana pays its cost colour
by colour (`payMana` over `manaAvailable`), not by mana value alone. In
seed 7970402, turn 8, group-hug held Fog ({G}) with one untapped Clifftop
Retreat (R or W), declared no block at 6 life facing 8 in the air and
died, where Faerie Mastermind's chump on Aetherborn Marauder left it on 3.
`heuristic-without:HeldFogPaysColors` turns it off; `BaselineConfig()`
leaves it off.

### A double striker's two hits in a block (#3615 blocks1, S75)

`decideBlock` read the damage coming at the bot as each attacker's
`connects`, one hit of its power, so an unblocked double striker counted
half. Aurelia, the Law Above with Embercleave and three others came at
the bot on 23 for 25; it read 14, chumped one attacker and passed a free
block of a 3/3 first striker with Stella Lee (2/4), ending on 3 rather
than 6.

`Config.BlockDoubleStrike` (on, `block_double_strike.go`): in the
desperate test, the life a block saves and the commander-damage track,
an unblocked double striker connects for twice its power (CR 702.4b).
A blocked one with trample connects for twice its power less what its
blockers absorb: its first hit kills them, and its second goes to the
player whole. A blocked one without trample still connects
for nothing. `BaselineConfig()` turns it off; `heuristic-blockonehit`
seats today's heuristic without it.

### A first-strike chump on a trampler it can't kill (#7838, #3615 bot62, S75)

`connects` (`gang.go`) credits a first-strike blocker, in front of a
trampler without first strike, with the trampler's whole power. That is
the attacker's optimistic half (`trample.go`; #6729 fixed its bound with
`FirstStrikeTeam`), but the block scorer read it too, where it errs toward
safety the bot doesn't have. In seed 6262101, turn 22, boros-voltron was
on 26 facing 24, nearly all of it from tramplers. It read Thalia (2/1,
first strike) on Rampaging Baloths (7/7) as holding 7, chumped it, and
held 1. Thalia on Courser of Kruphix (2/4) holds 2.

`Config.BlockFirstStrikeTramples` (on, `block_first_strike_trample.go`):
in `blockConnects` (the desperate test, the life a block saves) and in
`BlockSetSurvives`' search, a blocked trampler without first strike is
held in full only when its first-strike blockers destroy it first
(`diesFirst`). Otherwise each blocker absorbs its toughness, or 1 from a
deathtouch trampler (CR 702.19b, 510.1c-d).
`heuristic-without:BlockFirstStrikeTramples` turns it off;
`BaselineConfig()` leaves it off.

### Toxic poison, and a kill with damage to spare (#7142, blocks2, S75)

A block priced what it stopped in life only. Toxic N gives a player the
attacker damages N poison counters as well (CR 702.164c), and infect's
damage to a player is poison instead of life (CR 702.90b).
`BlockSetSurvives` counted both when the bot would die this combat, but
short of that the counters were free: at 4 poison the bot let Bloodroot
Apothecary (3/3, toxic 2) through rather than trade Ramirez DePietro for
it.

`Config.BlockToxicPoison` (on, `block_poison.go`): the counters a block
keeps off the bot are priced on the poison track, from the bot's
counters plus what the other attackers give it. The price is the larger
of a poison payment's (`Weights.PoisonCostValue`) and the same share of
the bot's life, as the crack-back reads poison (at 30 life and 4
poison, two counters are a third of what is left, ten life). An infect
attacker's damage takes no life. A one-for-one is no longer "at a
comfortable total" (`BlockCardTradeCost`) once the poison the bot has,
with what the attackers give it as the blocks stand, leaves less of the
ten-counter track than `BlockCardTradeLife` is of 40 life (five counters
at 20). `heuristic-blockignorespoison` seats today's heuristic without
it.

`Config.BlockSpareKill` (on): a gang that kills its attacker with under
two toughness to spare, against a player with mana open and a card in
hand, is one pump or two draws (Psychosis Crawler) from killing nothing.
A blocker that makes the kill safe is worth `BlockTrickShare` of the
kill, less what the attacker's damage now takes from the gang that it
did not before: the Elemental joins two Elephants on a 5/5 Crawler with
four blue mana open. Tapped out or empty-handed, no blocker is added.
`heuristic-blockexactkills` seats today's heuristic without it.
`BaselineConfig()` turns both off.

### A block spends the cheaper creature (#7140, blocks2, S75)

Blocks are declared one at a time, each the best single move, so the
declaration as a whole could lose more than it needed to.

`Config.BlockSpendsCheapest` (on, `block_spend.go`) changes two things:

- **Which blockers die.** `losses` lets an attacker kill the most of its
  blockers' combat value its damage can, but a block is charged by card
  value (`blockerLoss`), which puts a commander first. Trostani (2/5, the
  commander) is worth less in combat than a 3/3 deathtouch Wurm token, so
  Trostani and the Wurm on The Lord of Pain (5/5 menace) read as losing
  the Wurm and beat the Wurm with a Soldier token. An attacker kills what
  costs the defender most: with the switch on, the knapsack picks by
  `blockerLoss`, so the Wurm and the Soldier take the Lord.
- **Who chumps.** A chump (its blockers die and the attacker lives) that
  another free creature could make is charged the damage its creatures
  would stop elsewhere and live through. That is the other unblocked
  attackers' power that a matching of the free creatures' surviving
  single blocks covers with them and leaves through without them, priced
  as the block's own saved damage, after it. At 17, Kessig Flamebreather
  (1/3) chumped Adeline, two 1/3s held two of three Human tokens and
  Veyran (2/2, the commander) traded with the third. Now Kessig's chump
  costs a Human's 2, Veyran's costs nothing (it lives through no block),
  and Veyran chumps Adeline while the three 1/3s hold the Humans. A lone
  blocker of a lethal attacker is not charged.

`BaselineConfig()` turns it off; `heuristic-blockspendsany` seats
today's heuristic without it.

### A block that costs nothing is taken (#7235)

judged23 found the bot answering "No blocks" with an untapped creature
home that would live through the block, kill nothing of its own and save
life: Courser of Kruphix (2/4) in front of Orzhov Advokist (3/6),
Harmonic Prodigy (1/3) in front of Y'shtola's 2 commander damage. The pin
blocks in both. What turned them down was `trickRisk` (#6797): a blocker
that lives by one point of toughness, against a player with mana open
and a card in hand, risks `BlockTrickShare` of itself to a pump. That
charge came from a Yawgmoth blocking a prowess Mentor with blue mana
open, where the board says a pump is coming.

With `BlockFreeSurvivors` on, a lone new blocker that lives through the
block, on an attacker nothing else of the bot's blocks, in a block that
loses nothing and saves life or commander damage, is not charged the
trick risk unless the attacker has prowess (`block_free.go`). A blocker
needed elsewhere is still charged that (`neededElsewhere`).
`BaselineConfig()` turns it off; `heuristic-blocktrickanyway` seats
today's heuristic without it.

### A lost blocker the bot can still use, and the hit a block stops (#7235)

Two more reads of a block, both in `block_salvage.go`:

- **`Config.BlockSpendsSaves`.** A lone new blocker the block loses is
  not charged what the bot keeps of it. A blocker with a free "sacrifice
  this" row that pays (Sakura-Tribe Elder) is priced as a creature whose
  death pays is: its body less a card, and no card traded. That holds
  only without trample and when the block does not kill the attacker,
  which is when `losingCombat` has the bot sacrifice it. And in a block
  that kills the attacker, an instant in hand that saves the blocker and
  can be paid for now (Divine Resilience) costs that card, not the
  blocker.
- **`Config.BlockStopsHits`.** A block that stops the attacker's "deals
  combat damage to a player" triggers is worth what `hitTriggerValue`
  pays for the bot's own: a Ninja's row is a card (Orochi Soul-Reaver).
  Only a block that kills the attacker or loses nothing counts it, so it
  never pays for a chump.

`BaselineConfig()` turns both off; `heuristic-without:BlockSpendsSaves+BlockStopsHits` seats
today's heuristic without them.

### A block reads what cards do beyond their bodies (#7141, blocks3, S75)

Two of blocks1's four #7141 windows, each behind its own switch:

- **The bot's own damage bonus and halving** (`Config.BlockOwnDamageBonus`,
  on, `block_own_amps.go`). `decideBlock` read every creature's power as
  the damage it deals. With Gisela, Blade of Goldnight on the bot's side
  its blockers deal double and the attackers at it deal half, rounded
  down, so its 6/6 Imperial Hellkite kills a 10/10 Hydra Broodmaster and
  lives (t06w12). Gisela's `damage_bonus` now also declares
  `halves_taken` (`DamageBonus.HalvesTaken`, additive). With the switch
  on, the block reads a copy of the board on which each of the bot's
  creatures has the power its own `damage_bonus` rows give it against an
  opponent's permanent, and, under a `halves_taken`, each attacker at the
  bot or its permanents has half its power. What a card is worth is still
  priced off the card as it is (`baseCard`).
- **A gang of free deaths** (`Config.BlockFreeGangKills`, on,
  `block_free_gang.go`). Blocks are declared one at a time, and every
  step of a gang of small blockers before the last adds a death and no
  kill, so the bot stopped at one Spirit chumping Valgavoth while its
  Dictate of Erebos, doubled by Teysa Karlov, made each of those deaths
  free (t13w05). With the switch on, a block whose new blockers all die
  for free (`blockerLoss` no more than `ownDeathCredit`) is also credited
  the attacker's kill when the other free creatures offered a block of it,
  biggest power first, complete a gang that kills it.

`BaselineConfig()` turns both off; `heuristic-blockownamps` and
`heuristic-blockfreegang` seat today's heuristic without each.

A third window, Elenda's growth, is `Config.BlockSourceGrowth` (on,
`block_growth.go`). Elenda, the Dusk Rose's "whenever another creature
dies, put a +1/+1 counter on Elenda" row now declares a `death_payoff`
on any other creature with `source_counters` 1. `source_counters` was
allowed only on an activated row; it is now also allowed on a
`death_payoff` trigger, as `team_counters` is. With the switch on,
#6899's `deathGrowthCost` charges a block the counters its deaths put on
an opposing source that survives the combat, the way it charges
Cordial Vampire's team counters. The bot's own such row is priced per
death by its counters in `deathRowValue`, not by the generic
`DeathPayoff`. In t13w07 (seed 142305, round 12) Evolution Sage blocked a
Soldier token whose death put two counters on Elenda under Teysa, when it
could have killed the 1/1 Elenda and lived. Now it kills her.
`heuristic-nosourcegrowth` seats today's heuristic without it.

**Flanking** (`Config.BlockReadsFlanking`, on, `block_flanking.go`). A
creature without flanking that blocks a flanking attacker gets -1/-1 per
instance before damage (CR 702.25a, 702.25b), but `decideBlock` read it at
its printed size: a 2/4 "killed" Gustcloak Cavalier (2/2), and two 1/1s
were a double block to kill it. With the switch on, `decideBlock` reads
every group in front of a flanking attacker shrunk by it, and a blocker
at 0 toughness deals no damage and is lost whatever the attacker's power.
It has still blocked, so a chump that keeps the bot alive is unchanged,
and what a blocker is worth is still priced off the card as it is. The
bot's own flanking attackers, and an attacker that may leave combat when
it becomes blocked (the Gustcloak creatures), are not read.
`heuristic-without:BlockReadsFlanking` turns it off in the arena; `BaselineConfig`
leaves it off.

`Config.BlockEarlyGrowth` (#7477, on, `block_early_growth.go`) reads such
counters when they come before regular damage. With a first striker in the
combat there are two damage steps (CR 510.4), and what the first one's
deaths trigger resolves before the second. A block is priced against each
attacker without first strike as it will be then: with the counters that
the creatures the declared blocks kill in the first step put on it, from
an `opponent_creature_dies` row (Yahenni, Undying Partisan), a
`death_payoff` row's `source_counters` (Elenda) or its `team_counters`
(Cordial Vampire). First strikers that kill the attacker in the first step
still do. Not read: an attacker with first or double strike, and a new
chump that would feed an attacker the bot has already blocked.
`heuristic-without:BlockEarlyGrowth` seats today's heuristic without it.

**What a death in a block pays** (`block_dies_rows.go`), on either side.
`Config.BlockLossPaysBack`: a blocker the bot loses costs less what its own
death gives back beyond the tokens `BlockOwnDeathTokens` counts: the
permanent it comes back as (`returns_source: noncreature`, the Enduring
cycle), or a card for a clause that works from the graveyard
(`graveyard_team_with`, Brawn, when the bot controls the land and has no
copy there yet). `Config.BlockKillPaysBack`: an attacker's dies row costs
the kill its cards and its tokens together (Clavileño's grant), and the
life its own `self_dies` drain takes (`damage_each_opponent_power`, Flaming
Tyrannosaurus; Kokusho) is charged on the life curve at what the combat
leaves.

**A survivor before a chump** (`Config.BlockSurvivorOverChump`,
`block_survivor.go`). `BlockCalmTrade`'s case with a creature that lives in
place of a kill: when this combat doesn't kill the bot, a chump gives way to
the same creatures' block of another attacker that loses none of them, if
that is worth more on the life curve alone and no opponent's next swing
kills the bot after it and not after the chump. At 20 life Trostani (2/5)
holds a 4/4 rather than die to a 9/9. `BaselineConfig` leaves all three off.

### A block keeps the planeswalker alive (#7139, S75)

`Config.BlockSavesWalkers` (#6899, `block_walker.go`) prices a block in
front of an attacker at the bot's planeswalker by the share of its loyalty
the block keeps. Two gaps left walkers to die beside a cheap chump.

`Config.BlockKeepsWalkerAlive` (on) closes both:

- **Alive on little loyalty.** Teysa (2) and Elas il-Kor (4) attacked
  Lord Windgrace on 4. Lotus Cobra in front of Elas leaves him on 2, half
  a walker by the share, so the bot took no blocks. A walker on 2 still
  activates next turn. A block that turns its death off is worth the
  walker's board value at the loyalty it is left on, when that is more
  than the share. A walker that dies either way is still worth nothing.
- **The only keeper.** Blocks are declared one at a time, so the one flier
  that could stop Angelic Sell-Sword at Sorin went into a double block
  that Blood Artist could have filled. When a single creature is the only
  one whose block for a walker is worth making, its block of any other
  attacker is charged the best block another creature could make there.
  Not at a desperate total, or when the next attack is lethal: life comes
  first.

`BaselineConfig()` turns it off; `heuristic-walkershareonly` seats today's
heuristic without it.

`Config.BlockKeepsWalkerAtCost` (#7913, `block_walker_cost.go`, on) prices
the walker a block keeps at no less than what it cost. The board gives
every planeswalker the same flat part, `Permanent` (1.20), under its
loyalty. An eight-mana Ugin was worth what a three-mana Oko was worth at
the same loyalty, while a utility permanent has ADR 0126 §3's mana-value
floor. In bot68's seed 6820002, Wildsear attacked Ugin, the Spirit Dragon
on 6 loyalty (6.60), and the bot kept home the animated Forest that could
have chumped it (6.45 to lose). Now the block's price puts the floor under
the walker's flat part: the larger of `Permanent` and `PermanentPerMana`
(0.50) per point of its mana value. Ugin on 6 is 9.40 there, and the
Forest blocks. A walker of two mana or less is priced as before. Only the
block reads the floor. Pricing every walker this way everywhere (the board
evaluation, attacks, removal, loyalty costs) changed six strength-suite
positions, four of them for the worse. `BaselineConfig()` and
`heuristic-without:BlockKeepsWalkerAtCost` turn it off.

### What a blocker and a kill are worth (#7140, S75)

Three facts the block price left out, each its own switch, all on:

- **An attacker that dies into tokens** (`Config.BlockPricesDeathTokens`,
  `block_kill_tokens.go`). A kill of an attacker with a dies row was paid
  less one card, whatever the row makes. A 4/4 token already held Wurmcoil
  Engine, and the bot added Kynaios and Tiro of Meletis to finish it:
  deathtouch kills the commander and Wurmcoil leaves two 3/3 Wurms. The
  kill now gives back the declared creature tokens (`selfDiesTokens`),
  when they are worth more than the card, times one plus the attacking
  player's death doublers.
- **A clamped blocker's death** (`Config.BlockReadsClampDeaths`,
  `block_clamp_deaths.go`). A creature that dies wearing the bot's
  Skullclamp (`clampRows`) draws, so the block is paid those cards. Each
  opposing per-draw punisher (`drawPunish`, one the block kills left out)
  takes its life from what the combat leaves, and draws that would kill
  the bot cost `shieldLethalSave`. At 6 facing 6, the double block that
  went to 2 with Yuriko clamped lost the last 2 to Fate Unraveler. Fate
  Unraveler and Underworld Dreams now declare that row (`Fires:
  opponent_draw`, `DrawerLosesLife: 1`), as Sheoldred and Nekusar do.
- **My sweeper next turn** (`Config.BlockBeforeOwnSweep`,
  `block_own_sweep.go`). When the bot's turn is next, and a sweeper in its
  hand is payable from its untapped mana and worth casting on this board,
  a creature the sweep takes counts for a quarter of itself, as the
  blocker lost and as the attacker killed. With Supreme Verdict in hand
  the bot's Rabbit now stops a 4/4 and not a 1/1. Not at a desperate
  total, or when the next attack is lethal. A sweep that kills also pays
  the bot's death payoffs then, so what a swept blocker's death earns is
  cut to the same quarter (`Config.BlockSweepPaysDeaths`, #7639,
  `block_sweep_deaths.go`). At full price, Blood Artist's drain made losing
  a Vampire token free, and it tied with Pawn of Ulamog, which kills the
  same 1/1 and lives. An exiling or bouncing sweep pays nothing, and the
  credit stays whole.

`BaselineConfig()` turns them all off. `heuristic-deathtokensfree`,
`heuristic-clampdeathblind` and `heuristic-blocksweepblind` seat today's
heuristic without each.

### A block counts the drain already on the board (#7639, S75)

`Config.BlockReadsDeathDrains` (on, `block_death_drains.go`). A combat was
desperate only by its own damage. At 13 facing 3 the bot spent its
second blocker on a gang kill and went to 10, and Bastion of Remembrance and Zulaport Cutthroat,
doubled by Teysa Karlov, drained the 10 on the next turn. With the switch
on, when the combat leaves more than `BlockChumpLife` but one creature
death on the board of the opponent with the biggest declared death drain
would not, that drain comes off the bot's life before blocks are priced, so
the combat is desperate. One death is counted, whatever the board holds. A
block that keeps a planeswalker keeps its own price.

`BaselineConfig()` turns it off.
**A blocker whose own death pays it back** (#7636, `block_own_death.go`),
two switches, both on. `Config.BlockOwnDeathTokens` is the bot's side of
the first one above: its own blocker with a dies row costs less by the
creature tokens the row declares, each at `TokenLossShare`, when they are
worth more than the flat card, and a clamped blocker draws once more per
`death_extra_triggers`. Under Teysa Karlov a clamped Wurmcoil Engine now
blocks a deathtouch 1/1 for four Wurms and four cards.
`Config.BlockCashesCards` lets a creature card chump before a lethal next
attack, as `BlockNextAttack` lets a spare token, when its dies row leaves
its loss no dearer than a token's of the same body: Common Crook (2/2, a
Treasure) does, a 4/4 with the same row stays home, and so does a
commander. `BaselineConfig()` turns both off; `heuristic-without:<Switch>`
seats today's heuristic without one.

### A mana creature's mana, and a token's death that pays more (#7732, #7723, S75)

Two prices `blockLossValue` left out, each its own switch, both on:

- **A blocker's mana** (`Config.BlockPricesManaCreatures`,
  `block_mana_creature.go`). `blockerLoss` priced a blocker by its body
  and rows, and a mana ability is neither, so at 40 life the bot chumped
  a 5/9 Salt Road Patrol with Gyre Engineer ({T}: add {G}{U}) for 0.45
  against 5 life worth 0.60 (`judged-051f7e10-2480-s1`). A blocker the
  bot loses now also costs its repeatable mana: `killedManaValue`, as
  #6763's `KillPricesManaCreatures` prices an opposing one's kill, while
  the bot still needs it, and `SpareManaSourceCost` once its other
  sources cover what its hand and commander want (`manaIsSpare`, the
  test `spare_mana.go`'s rocks use). So Elvish Mystic beside eight lands
  still chumps to keep Lord Windgrace off 2 (`blocks1-keep-windgrace-s0`),
  and a chump that keeps the bot alive outweighs either price.
- **A token's death that pays more than the token**
  (`Config.BlockDeathSurplus`, `block_death_surplus.go`). A lost blocker
  cost `max(loss - ownDeathCredit, 0)`: a death payoff could make the
  death free but never worth having. Under the bot's own Butcher of
  Malakir, a 1/1 Vampire token would not chump a 7/6 at 34 life
  (`judged-c4dd01c6-1379-s0`): the two edicts counted for nothing past
  the token's 0.87, and the 7 life lost to the counter Elenda gets. A
  creature token that is not a commander is now charged its loss less
  the credit even below zero, once, as one of the deaths the block adds.
  A card and a commander keep the floor, and a token dearer than its
  payoff is still charged the rest.

`heuristic-without:BlockPricesManaCreatures` and
`heuristic-without:BlockDeathSurplus` seat today's heuristic without each;
`BaselineConfig()` turns both off. Measurements:
[7732](bot-measurements/7732-block-prices-mana-creatures.md),
[7723](bot-measurements/7723-block-death-surplus.md).

### Picks that read what the pick does (#7294, #7295, S75)

Two picks the engine declares nothing about, each its own switch, both
on:

- **A card exiled to be played this turn** (`Config.ImpulsePickPlayable`,
  `impulse_pick.go`). Florian, Voldaren Scion's "exile one of those cards
  (you may play it this turn)", Nahiri's Warcrafting, Case of the Burning
  Masks and the s82 gap b157 family name the card that is exiled with a
  window that closes at the end of the turn. Over the library the pick
  fell to the tutor price and took the dearest card: Demon of Fate's
  Design with two lands up over Sol Ring, The Lord of Pain with every
  source tapped over a land it could still play. A card the bot cannot
  play this turn is now worth only the take floor: a land needs the bot's
  own main phase and a land drop, a spell its untapped sources and pool,
  and outside the bot's own main phase an instant or flash. The prompt is
  matched by its `(you may play it this turn)` wording, which
  `TestFlorianQuestionCarriesTheImpulseMarker` pins. Expressive
  Iteration's prompt names the card that goes to the bottom and is not
  matched.
- **A power and toughness switch** (`Config.PriceSwitchPicks`,
  `switch_pick.go`). Inversion Behemoth's pick took the flat own-permanent
  price for each of the bot's creatures, so it switched its own
  summoning-sick Ulalek and itself to 5/2 and 9/2. Now the bot's own
  creature gains a quarter per point of power only when it can still
  attack this turn and is tougher than it is strong; one with no power
  dies to the switch and costs what losing it costs; any other costs
  0.2. An opponent's creature is worth its removal price where the switch
  kills it (power 0, or no more than its damage) and nothing otherwise.

`BaselineConfig()` turns both off. `heuristic-impulsepickraw` and
`heuristic-switchpickflat` seat today's heuristic without each.

### Damage that kills a commander planeswalker (#7296, S75)

`Config.DamageKillsWalker` (`target_purpose.go`'s `damageCardValue`).
Damage that takes an opponent's planeswalker's last loyalty was priced
like a commander creature's removal, capped at what the commander's
return leaves (#2679: two commander taxes and a swing). Lord Windgrace on
1 loyalty was worth less than the Walking Ballista whose last counter
would ping it, so the bot passed, and Windgrace went to 3. A walker
comes back only by a recast, with none of the activations it would have
made, so the kill is now worth the whole walker. Damage that does not
kill keeps the share of loyalty it takes.

`BaselineConfig()` turns it off; `heuristic-walkerkillnet` seats today's
heuristic without it.

### Removal before an equip gives its target shroud (#7341, S75)

`Config.RemovalBeforeShroud` (`shroud_window.go`). An instant-speed move
aimed at an opponent's creature clears `PassThreshold`, not
`InstantThreshold`, when an opponent's equip on the stack is attaching an
Equipment that grants shroud or hexproof (Lightning Greaves, Swiftfoot
Boots) to that creature. The instant bar is higher because the same
removal is usually on offer later; once the equip resolves it is not
(CR 702.18a, 702.11b). The move's own price still has to clear the pass
bar, so a removal the bot prices at a loss is not cast.

In #3615 judged33 (`judged-bff0022b-2888-s1`) an opponent cast Atraxa,
Praetors' Voice and equipped Greaves to it. Go for the Throat at Atraxa
priced 0.40 after Teval's life charge, under the 1.50 bar, and the bot
passed; Atraxa had shroud from then on. With the switch the bot casts Go
for the Throat in response. `BaselineConfig()` turns it off, and
`heuristic-noshroudwindow` seats today's heuristic without it.

### A haste Equipment stays on the fresh creature it hastes (#7342, S75)

`Config.EquipKeepsFreshHaste` (`equip_move.go`'s `hostNeedsHaste`). Before
the bot's attack (its precombat main phase or beginning of combat), an
equip that moves a haste Equipment (Lightning Greaves, Swiftfoot Boots)
off a creature that entered this turn onto one that did not is an idle
equip, priced below passing like the other idle equips of #2449. The host
needs the haste to attack; the new host could attack already. A move
between two creatures that both entered this turn is left to #2449's
value comparison, as `equip_haste.go` leaves it.

Without it two rules disagreed. In #3615 judged33
(`judged-cfe6fd3e-2720-s3`) Boots went from Archmage Emeritus, cast that
turn, to Liberator, Urza's Battlethopter (the bigger creature, so #2449's
comparison let it through), then back to the now summoning-sick Emeritus
by #7150's haste rule: five equips at {1}, spending the mana Dovin's Veto
needed. `BaselineConfig()` turns it off, and `heuristic-equipleavesfresh`
seats today's heuristic without it.

### An equip isn't paid with the Treasure it replaces (#7938, S75)

`Config.EquipKeepsAttachedTreasure` (`equip_payment_attached.go`). With
Gemcutter Buccaneer out, Treasures are Equipment ("Equipped creature gets
+2/+0", equip Pirate {1}, equip {3}) and keep their "{T}, Sacrifice: Add
one mana". An equip whose mana is more than the bot's untapped repeatable
sources, floating mana and unattached one-shot sources make has to crack
a Treasure that is attached to one of its creatures, or the equip's own
source. Such an equip is idle, priced below passing like the other idle
equips of #2449. The count is the estimate `leftoverCracksTreasure` and
`paymentSacrificePoison` make: the auto-tapper spends one-shot sources
last.

In #3615 judged62 (`judged-7d858831-1571-s3`) every land was tapped, one
Treasure was on Admiral Brass and a tapped one was unattached. The bot
equipped the tapped one onto Brass at the flat +0.90, and the {1} was paid
by sacrificing the one already there: Brass kept its +2/+0 and the bot
lost a Treasure. 10 of the round's 23 Treasure equips went this way.
`BaselineConfig()` turns it off, and
`heuristic-without:EquipKeepsAttachedTreasure` seats today's heuristic
without it.

### A race still sends a free attacker that is no reserve (#7413, S75)

`Config.RaceSendsFreeExtras` (`race_free_extra.go`). A committed race or
attrition plan declares its swing and then keeps every other creature
home: they are the reserve its crack-back check counted on. A creature
that can't block, or that has vigilance, is no part of that reserve. When
no creature at the defending seat can block it either (`freeAttack`), the
bot still attacks with it after the swing: at the plan's target first,
then at the seat with the least life. A blockable creature still stays
home.

In #3615 judged40 (`judged-3062907e-1217-s3`) an attrition plan had sent
Gisa, Glorious Resurrector and Glamer Spinners, and Phoenix of Ash (decayed
by Gisa, so it can't block) stayed home with no flier across the table.
With the switch on it attacks for 2. #7413's second window, a race made
only of a goaded Bird that keeps Rendmaw and Bolg home at a seat on 3
life, is not this switch's. `BaselineConfig()` turns it off, and
`heuristic-racekeepsextras` seats today's heuristic without it.

### A race sends an attacker that forces a block it survives (#7413, S75)

`Config.RaceSendsForcingExtras` (`race_forcing_extra.go`). After a
committed race or attrition plan has declared its swing, and no free extra
(`race_free_extra.go`) is on offer, the bot also attacks the plan's seat
with a creature outside the swing when three things hold. The swing's
damage now plus the creature's own reaches the seat's life, so the seat
must block it or die. No creature there kills it in a block
(`blockerDies`, which reads first strike). And the creatures there that
could block it deal less than its toughness together. The reserve it
leaves is priced as one block: the bot's life must stay above the plan's
crack-back plus the biggest power among its opponents' creatures.

In #3615 judged47 (`judged-0bdd883b-895-s3`) Seacoast Drake raced a seat
on 2 with no flier, and Fire-Field Ogre (4/2 first strike) stayed home.
The seat's only blocker, Ancient Hydra 5/1, dies to the Ogre's
first-strike damage before it deals any, so the Ogre's attack is the kill
or the Hydra. With the switch on it attacks. `BaselineConfig()` turns it
off, and `heuristic-racekeepsforcers` seats today's heuristic without it.

### An X-damage row with no counters to pay X (#7099, S75)

`Config.ZeroXDamageIsEmpty` (`empty_activations.go`'s `zeroXDamageOnly`).
An activated row of the bot's own that only deals X damage, with X paid by
removing counters of a kind its source holds none of, can only deal 0. It
is priced as an empty activation, below the pass, beside #7183's zero-X
row that gives up its source. The same row with counters on its source,
or a row that does more than the damage, is priced as before.

In #3615 judged40 (`judged-24e92ca6-1324-s0`) Arcbound Javelineer, its
modular counter gone, tapped to deal 0 damage to Bola Slinger attacking
another seat, priced +2.50 as a removal pick. `BaselineConfig()` turns it
off, and `heuristic-zeroxdamage` seats today's heuristic without it.
### A prevention shield helps what it picks (#7448, S75)

`Config.PreventShieldsHelpPick` (`prevent_shield_pick.go`). An activated
row whose whole text is a prevention shield for its target ("Prevent the
next 1 damage that would be dealt to any target this turn", Elvish Healer;
"Prevent all damage that would be dealt to target creature this turn")
helps what it picks, as a clause declared Beneficial does (#6715). The
catalog declares such a row `Answers: prevent` and leaves its clause
undeclared, so `moves.go` priced the pick as harm, by the target's threat.
With the switch an opponent's permanent, or an opponent, is priced below
nothing by `beneficialPickValue`; the bot's own pick keeps its price. A
shield against what the target deals ("damage that would be dealt by
target creature") and a row that also does something else are left as
they were.

In #3615 judged43 (`judged-17b51a55-1393-s1`) the bot tapped Elvish Healer
in its own upkeep, with an empty stack, to shield heuristic0's Vein Ripper
(+11.37), and then paid the Ripper's ward by sacrificing Hagra
Sharpshooter (`judged-17b51a55-1398-s1`, still a known miss: that window
comes after the shield is on the stack). `BaselineConfig()` turns it off,
and `heuristic-preventshieldharm` seats today's heuristic without it.

### A count of what the target opponent controls (#7430, S75)

Carpet of Flowers' trigger adds "X mana of any one color, where X is the
number of Islands target opponent controls". The pick is a player, and no
reader knew its X counts what that player controls, so it kept the
ordinary target price, harm to the opponent the bot fears most: the
trigger went at a seat with no Island while another held one (#3615
judged41, `judged-7ea0c192-313-s0` and `judged-a64e442d-685-s0`). With
`Config.PickCountsTargetsPermanents` (`counted_pick.go`) a "target
opponent" pick whose X is "the number of <subtype>s target opponent
controls" is worth one for each permanent of that subtype the opponent
controls (an Island by any means, a shockland too), with the usual target
price only as a tie-break. Only a one-word subtype is read: Reap's "black
permanents" and Superior Numbers' "in excess of" keep the ordinary
price. `BaselineConfig()` turns it off, and `heuristic-countpickflat`
seats today's heuristic without it.

### A creature cast into the bot's own entering damage (#7461, S75)

`Config.DoomedCastBodies` (`doomed_cast_body.go`). A nontoken creature the
bot casts while its own permanents deal damage to each creature entering
under its control (Marauding Raptor's declared `entering_damage`, 2; two
Raptors 4) dies as it enters when that damage reaches its toughness. Its
toughness counts its declared +1/+1 and -1/-1 entry counters and, as an
upper bound, every positive toughness anthem on the battlefield; an
indestructible creature or one with protection is spared. Such a cast is
priced without its lasting body (`purposeSet.doomedBody`:
`resolvedValueFor` prices no body), and without the yields a permanent
that stays brings (landfall payoffs, engine rows, a damage amplifier).
Its enters effect, its commander bonus and its targets keep their price.
It is #7183's `doomedTokenBody` for a creature spell.

In #3615 judged44 (`judged-d1c33589-1332-s3`) the bot cast Malcolm,
Keen-Eyed Navigator (2/2) and then Benthic Biomancer (1/1) into its own
Raptor, and both died, while Pitiless Plunderer (1/4) and Seafloor Oracle
(2/3) were castable. `BaselineConfig()` turns it off, and
`heuristic-doomedcastbody` seats today's heuristic without it.

### A second copy of a legend the bot controls keeps no body (#7936, S75)

`Config.DuplicateLegendCasts` (`legend_duplicate_cast.go`). A legendary
permanent spell whose name a legendary permanent the bot controls already has
loses one of the two to the legend rule (CR 704.5j) as it enters. Such a cast is
priced like #7461's doomed body (`purposeSet.doomedBody`): no lasting body, and
none of the yields a permanent that stays brings. Its enters effect keeps its
price, since it resolves before the legend rule is checked. Copies are #7621's
and #7575's.

In data73 (seed 7307509, turn 6) the bot cast a second Krenko, Mob Boss for 4
mana beside its own untapped one, and the legend rule put one into the
graveyard. `BaselineConfig()` turns it off;
`heuristic-without:DuplicateLegendCasts` seats today's heuristic without it.
[Measurement](bot-measurements/7936-a-second-copy-of-a-legend.md).

### Combat priced by what combat does (#2675, #2690, #2676)

Three fixes from the 2026-10-08 review games, each a knob that
`BaselineConfig` turns off:

- **The focus bonus needs an attack worth making** (`FocusNeedsValue`,
  [#2675](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2675)).
  `FocusBonus` (1.00) is added only to an attack whose own value is
  positive. A creature with no power deals nothing, so a 0/1 Plant no
  longer attacks into a 2/4 for the bonus, and an attacker with no power
  already declared is not a blocker the defender has to spend.
- **An attack is priced against every block**
  (`GangAwareAttacks`,
  [#2690](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2690)). The
  defender may block with any group of its free blockers, and does when
  the group kills the attacker for less than it is worth (the gang
  block planner's own `gangJoin`). A commander that dies also costs
  `CommanderTax`, the next cast's surcharge. Tapping a creature that
  could attack, in the bot's own first main phase, costs that attack at
  its `attackValue` rather than at `Weights.Power` per point, so a loot
  is not charged 3.0 for an attack priced below zero.
- **A token whose only use is blocking is priced by that use**
  (`Weights.BlockOnlyBody`, 0.10 per point of toughness,
  [#2676](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2676)). A
  token with no power and no abilities of any kind is worth that much in
  combat instead of its body price (0.45 for a 0/1), so the bot chumps
  a 3/3 with a Plant at 23 life rather than take the hit. A creature
  card keeps its body price, so a real creature still does not chump at
  a healthy life total.

### Land-drop order (#4317, S75)

With `Config.OrderLandDrops`, a bounce land ranks behind other land drops
when the bot controls no land it can return. With another land in play it
keeps the ordinary land score. This orders the lands already on offer;
it does not change mulligans or refuse the only land available.

A known untapped land earns a small sequencing bonus when it unlocks an
ordinary printed mana cost in hand and a known tapped land is also on offer.
A competing untapped land or an unknown entry alone does not justify the bonus.
With no spell waiting, or when every offered land enables a spell, the
original score and ordering remain. The turn planner's mana model checks
colours, restricted sources and filter lands. Additional costs and X are
excluded; targets, taxes, discounts and global entry replacements are not
predicted. The real enumerator still decides which spells can be cast
after the land is played.

The bot reads structured `purpose.land_entry` and
`purpose.returns_land_on_entry` metadata, plus basic-land types, rather
than names or oracle text. Unconditional self-tap constructors mark their
own entry; no own catalog replacement marks an untapped entry. A
conditional entry leaves the fact absent and gets no speculative entry bonus.
`heuristic-nolandorder` turns off only this ordering in the arena.

### The land drop priced against the turn's mana (#6625, S75)

`Config.LandDropByTurnMana` (`land_tempo.go`, on; off in
`BaselineConfig` and the arena's `heuristic-nolandtempo`) adds two cases
#4317 left:

- **A land that gives no mana this turn goes first when the untapped
  one buys nothing.** Such a land is one with `land_entry: tapped`, a
  shockland (`land_entry: pay_life`, whose life the bot declines when the
  mana would go unused), or a land with no mana ability whose only row
  fetches a land tapped (an ability row whose `lands` exceeds its
  `lands_untapped`: Evolving Wilds, Terramorphic Expanse). It gets +0.25
  over an untapped land on offer that unlocks no spell in hand and not
  the commander (tax included). Played now it is untapped next turn,
  and the untapped land still gives its mana the turn it is played.
  Prismatic Vista fetches untapped, so it is not one.
- **A bounce land waits for the casts.** While every land the bot
  controls is untapped and a spell with a mana cost is on offer, a
  bounce land drops to 0.25 over passing: below an ordinary cast, so
  the turn's rock or ramp spell is cast first and the bounce land then
  returns a tapped land.

The commander now counts for #4317's untapped-land preference as well:
an untapped land that makes the commander castable this turn beats a
tapland.

`Config.IdleTaplandBeforeShock` (#6776, on; off in `BaselineConfig` and
the arena's `heuristic-shockfirst`) treats a shockland as the untapped
land a tapland goes before. On such a turn a land that only ever enters
tapped (or a fetch that finds a tapped land) gets +0.25 over a shockland
whose mana buys nothing, plus `taplandOverShock` (0.25) so the colour
tie-break (capped at 0.20) cannot put the shockland first. The
shockland waits for a turn it can enter untapped for its life. Before
this, Hallowed Fountain went in tapped on turn 1 beside Bojuka Bog, and
the Bog entered tapped on turn 2 as well.

`Config.LandDropBySpend` (#6765, `land_spend.go`, on; off in
`BaselineConfig` and the arena's `heuristic-landspendoff`) prices a land
drop by the castable plays it leaves this turn, not one spell at a time:

- **More castable together.** An untapped land "buys a play" when it
  makes a hand or commander spell payable that was not (as before), or
  when the most total mana value castable together from hand and command
  zone (ordinary printed costs, each paid out of what the ones before it
  left, at most ten cards) is higher with it than without. At 5 life with
  Quartzwood Crasher and two three-drops, a Forest pays for all three and
  Temple of Triumph for the Crasher alone.
- **Idle only when every untapped land is idle.** A tapland gets the idle
  turn's +0.25 only when no untapped land on offer buys a play. Before, a
  Forest that cast nothing made Wooded Ridgeline "free" while the Mountain
  beside it cast Grumgully.
- **A fetch that finds a tapped land is the slow land.** An untapped land
  that buys a play gets +0.25 over Terramorphic Expanse or Evolving Wilds
  as it does over a tapland: on turn 2 the Swamp casts Mind Stone, and the
  fetch leaves one mana. A shockland is not one: it can enter untapped.

### A flashback card cast from hand (#6639, S75)

`Config.PriceHandFlashback` (`hand_flashback.go`, on; off in
`BaselineConfig` and the arena's `heuristic-nohandflashback`). A cast from
hand is charged the card it spends (`Weights.Hand`), but a card with
flashback goes to the graveyard as a cast again. The wire now says so: a
hand card carries `flashback_cost` when its printed flashback is mana alone
([protocol.md](protocol.md#a-hand-cards-flashback-cost-6639)). The cast is
credited what `fuelValue` would price that graveyard card at, less the
floor every graveyard card has: `FuelRecast` × (`Weights.Hand` + what the
card does when it resolves). Before, Strike It Rich on turn 1 was priced
+0.10 and passed in the first main phase (`judged-7f1eb202-49-s2`, whose
frozen view predates the field and so stays a known miss); it is now
+1.48. The leftover window of the second main phase already cast it, so
the change is mostly when, not whether.

### A jump-start or retrace card cast from hand (#6639, S75)

`Config.PriceHandRecastDiscard` (`hand_flashback.go`, on; off in
`BaselineConfig` and the arena's `heuristic-nohandrecast`). The sibling of
`PriceHandFlashback` for the two graveyard casts that also discard a card:
a hand card carries `jump_start_cost` or `retrace_cost`
([protocol.md](protocol.md#a-hand-cards-jump-start-and-retrace-costs-and-a-graveyards-dredge-6639-6900)).
The second cast pays its own card, so the cast from hand is credited
`FuelRecast` × what the card does when it resolves, without flashback's
`Weights.Hand` share: less than a flashback card, more than a card with
neither.

### A graveyard's dredge engines (#6900, S75)

`Config.ExileReadsDredge` (`land_text.go`, `target_outcomes.go`, on; off in
`BaselineConfig` and the arena's `heuristic-nobogdredge`). A graveyard card
with dredge carries its N on the wire (`CardView.dredge`). Bojuka Bog's
land drop adds 0.08 per point of dredge in the fullest opposing graveyard
to the reanimation targets `LandDropReadsText` already counts (Stinkweed
Imp's dredge 5 is 0.40, Sheoldred's price; the sum stays capped at 1), and
`graveyardHateValue` adds the same per point when it picks the graveyard a
hate effect exiles.

### A God below its devotion (#6659, S75)

`Config.PriceGodDevotion` (`god_devotion.go`, on; off in `BaselineConfig`
and the arena's `heuristic-nogoddevotion`). A Theros God's "as long as
your devotion to <colours> is less than N, it isn't a creature" is
stamped on its static (`DevotionGateColors`, `DevotionGateThreshold`,
metadata the static never executes) and crosses as the card's
`creature_at_devotion`. The cast of a God was priced as the body its
printed type line names, so Heliod, Sun-Crowned was a three-mana 5/5
indestructible and outbid Adeline on curve. Now the bot counts its
devotion over its permanents' mana costs and the God's own (CR 700.5),
and below the threshold prices the cast as the card without the
creature type, power and toughness; its rows and statics are priced as
before.

### Which land to play by the colours the hand asks for (#6654, S75)

`Config.LandDropColours` (`land_order.go`, on; off in `BaselineConfig`
and the arena's `heuristic-nolandcolours`) breaks the tie between land
drops that the sequencing prices above leave equal. Before it the move
order chose: a Mountain into a hand of green spells, Rogue's Passage
over a Forest, Treasure Vault over an Island, Silent Clearing over
Scrubland. Each land gets `landDropColourFit`, #2677's `landColorFit`
read for a land the bot plays: for each colour its repeatable mana rows
make, the pips the hand and the commander ask for in it (at most 3) over
one plus the bot's sources of that colour already, and 0.1 for a colour
nothing asks for. A land with no mana row whose ability row fetches a
land (Evolving Wilds, Prismatic Vista) is worth its best single colour.
The sum is scaled by 0.05 and capped at 0.20, so it stays under the
+0.25 sequencing prices of #4317 and #6625, and a land whose every
coloured row costs life (`life_cost`: Silent Clearing, Mana Confluence)
gives up 0.03. A bounce land held back for the turn's casts keeps its
place. A fastland's "enters tapped unless you control two or fewer other
lands" is stamped on its replacement
(`effects.EntersTappedUnlessOtherLandsAtMost`, metadata the replacement
never executes) and crosses as `land_entry_other_lands_at_most: 2` with
no `land_entry`. Under the same switch the bot reads it by its own land
count (`landEntry`): untapped with two or fewer other lands, tapped after,
in every land-entry price. A fastland that still enters untapped also
gets +0.05 (`fastlandWhileUntapped`), so it is played before a land that
enters untapped whenever it is played: Spirebluff Canal before Command
Tower, an Island or a Snarl.

`land_entry: pay_life` is projected for a land whose only own
replacement is "you may pay N life; if you don't, it enters tapped"
(`game.Purpose.LandEntry`, the shocklands).

Checklands and slowlands (#6775, `Config.CheckLandEntry`, on; off in
`BaselineConfig` and the arena's `heuristic-nocheckland`) are stamped the
same way: a checkland's or a Castle's "enters tapped unless you control
an Island or a Swamp" by `effects.SelfEntersTappedUnlessLandTyped`,
crossing as `land_entry_unless_land_types: "Island Swamp"`, and a
slowland's "unless you control two or more other lands" by
`effects.EntersTappedUnlessOtherLandsAtLeast`, crossing as
`land_entry_other_lands_at_least: 2`. `landEntry` reads them against
the bot's board: untapped while it controls a land whose type line names
one of the types (a shockland or a Triome counts), or two other lands.
Before, both crossed with no entry, so the colour tie-break preferred
them as untapped duals: Deserted Beach went in tapped on turn 1 over the
Island that cast Sol Ring, and Drowned Catacomb over the Island that cast
the commander. On a turn whose mana buys nothing they are now the idle
tapland (#6625).

Battle lands (#6765, `Config.BattleLandEntry`, on; off in
`BaselineConfig` and, with `LandSpellNeedsTarget`, the arena's
`heuristic-nolandfacts`) are the third shape: Prairie Stream's "enters
tapped unless you control two or more basic lands" is stamped by
`effects.SelfEntersTappedUnlessTwoOrMoreBasics` and crosses as
`land_entry_basics_at_least: 2`. `landEntry` counts the bot's basics
(a type line carrying Basic). Before, it crossed with no entry, and in
round 11's `judged-d5b862da-874-s0` Prairie Stream went in tapped
beside one basic over the Island that cast Arthur, Marigold Knight.

A spell with no target buys the land drop nothing (#6625,
`Config.LandSpellNeedsTarget`, on; off in `BaselineConfig` and
`heuristic-nolandfacts`). `landUnlocksSpell` and the spend search
(`spendCandidates`) leave out a hand spell whose target clause of at
least one target has an empty legal set, as the server stamps it for
the bot's seat (CR 601.2c). In `judged-199558c5-157-s2` the Swamp went
in over Bojuka Bog on turn 2 for an Infernal Grasp with no creature on
the table, and the Bog cost turn 3's mana. A counterspell's
(`target_mode: stack_spell`) empty stack is not read that way: it is
held up for a spell to come, and a clause counted by X is not read.

A shockland that buys no more than the untapped land beside it waits
(#6765, `Config.PainlessLandBeforeShock`, `land_shock_life.go`, on; off in
`BaselineConfig`). A shockland can enter untapped, so it was no slow land
to go before, and its second colour won the tie: in
`judged-f2bf9f24-564-s2` Overgrown Tomb paid 2 life for the seventh mana
of Omnath, Locus of Rage that a Forest makes free. When the shockland's
mana, its life paid, casts more mana value this turn, it keeps its place,
and so it does when the other land adds only one mana value to the turn:
tapped now, it saves the 2 life later (`judged-085b122c-46-s2`).

A tapped land weighed over two turns (#6765, `Config.LandDropTwoTurns`,
`land_two_turns.go`, on; off in `BaselineConfig` and the arena's
`heuristic-landoneturn`). A tapped land in hand costs one mana on
whichever turn it is played, so it goes on the turn where that mana buys
least. The tapped land is played now, over an untapped land that buys a
play, when the tapped land now and the untapped one next turn spend as
much mana value over the two turns as the other order and cast the
commander a turn earlier. The other order plays another untapped land
from hand next turn, or the tapped one when there is none. A larger
two-turn spend alone does not count: with no draw in the search it
undervalues this turn's cast, and #6776's one-drop on turn 1 would wait
for a two-drop on turn 2. The spend search is `land_spend.go`'s,
with next turn's hand less the cards cast now, every permanent the bot
controls untapped, and no draw. Below `DangerLife` this turn's mana is
never put off. In `judged-9148a977-243-s1`, Myriad Landscape on turn 2
casts Mother of Runes and puts Adeline on curve on turn 3 (1 + 3), where
the Plains casts Ajani's Pridemate and leaves Adeline a turn late (2 + 2).
In `judged-be9d728a-548-s0`, Goldmire Bridge casts Clavileño now and
keeps both Swamps for later turns (3 + 4, against 4 + 3). Both give up one
mana of this turn's casts, which is all a tapped land costs, and with
`Config.LandTwoTurnsOneMana` (on; off in `BaselineConfig`) an order that
gives up more is refused: `judged-f2bf9f24-564-s2`'s Forest casts Omnath
now and Lord Windgrace next turn (7 + 5), where Overgrown Tomb tapped
casts them the other way round (5 + 7). Without a
commander the untapped land still goes first, so
`judged-1109f082-418-s1`'s Mountain still casts Storm-Kiln Artist and
Chain Lightning.

With `Config.LandTwoTurnsMore` (#6765) the tapped land may also spend more
over the two turns, when it still spends mana this turn: in
`judged-8a4c6df8-560-s1` Temple of Enlightenment now leaves three open and
casts Dragonlord Ojutai next turn.

**Which land, continued** (#6765, `land_choice.go`; off in
`BaselineConfig`, and with `LandTwoTurnsMore` in the arena's
`heuristic-oldlandchoice`):

- `LandDropXSinks`: a mana that raises the X of an X ability on offer,
  priced above passing, is a play the untapped land buys. Hydra
  Broodmaster's {X}{X}{G} at four mana is X=1, and at five X=2.
- `LandDropUnlockFirst`: with only untapped lands from hand on offer, one
  that buys a play goes before one that buys none. With a tapland, a
  shockland or a land from another zone on offer, the tempo rules decide.
- `LandDropSubtypePays`: a land with the subtype a landfall row on the
  bot's battlefield asks for adds that row's payout and 0.25, so Titania,
  Nature's Force's Forest goes before an idle tapland.
- `IdleBounceLand`: a bounce land that can return a tapped land goes now
  (+0.25) when no untapped land on offer buys a play.
- `LandDropSpareAbility`: from `RampWantCap` sources, with nothing in hand
  short of mana, a land with an activated ability gets 0.025. That beats
  another basic of a covered colour, not a dual.

**A land discarded instead of played** (#6765,
`Config.DiscardLandBeforeDrop`, `discard_land_first.go`; off in
`BaselineConfig` and `heuristic-landbeforediscard`). The land drop
outranks every loyalty ability, so Lord Windgrace's +2 came after the last
land had left the hand. When the decision is the land drop, a loyalty
ability that adds loyalty, costs no mana, discards one card and draws goes
first if the card the bot would discard is a land that a permanent of the bot's
plays from the graveyard (Icetill Explorer; for Titania, a Forest), so the
drop is kept. Such a land is also priced as the cheapest discard
(`replayedLandKeep`), or the bot would throw a spell away. A land the bot
does not need at all is `Config.LandLootBeforeDrop`'s (#7652). In every
other hand the land is played first
(`TestALandTheBotWantsIsPlayedNotDiscarded`).

### Removal kept for a real threat (#6626, S75)

`Config.KeepAnswers` (`keep_answers.go`, on; off in `BaselineConfig`
and the arena's `heuristic-nokeepanswers`) prices a removal spell's
target against what holding the spell is worth. Three parts:

- **The only answer is kept.** An instant that removes an opposing
  permanent waits, as held removal does (`hold_removal.go`), when what
  it removes is priced below `KeepAnswerThreat` (4.0) divided by the
  instant answers in hand, this one included, while an opponent still
  holds a card. An instant answer is an instant whose statement
  declares `remove`, or whose target entry deals damage or exiles. A
  2/2 commander at 40 (3.1, it comes back for {2} more) and a Mind
  Stone (1.2) are below the bar; Sheoldred, the Apocalypse (9.8) and a
  Purphoros leading the table (4.2) are above it. With two instant
  answers the bar halves. The cast is not kept when it answers an
  opponent's spell or ability on the stack, when a pick is in combat
  against the bot, or when it opens this turn's attack.
- **A draw punisher dies in the upkeep.** WaitForMain holds an instant
  cast in the bot's upkeep for the main phase, because nothing the bot
  can see changes in between. A permanent with a row declared `fires:
  opponent_draw` (Sheoldred, the Apocalypse, Smothering Tithe) fires in
  the draw step, so removal at one is cast in the upkeep. Sheoldred's
  opponent row declares `drawer_loses_life: 2`, which the engine yield
  also prices.
  Since #7828 (`Config.PunisherPickAtBest`, `punisher_pick.go`) the
  upkeep cast is weighed against the same card's other picks, which the
  gate holds for the main phase. When one is priced more than
  `HeldPickMargin` above the punisher pick plus what the draw step's
  trigger would cost the bot (`LifeCostValue` of the life it loses), the
  card is cast at that pick instead, as `KeepBestPick` does for a held
  card: Stroke of Midnight goes at Avenger of Zendikar, not at Scrawling
  Crawler to save 1 life at 26. Holding the card for the main phase was
  tried first, and one of the two held cards was never cast. A draw whose
  loss would kill the bot is still answered at the punisher. Off
  (`BaselineConfig`, `heuristic-without:PunisherPickAtBest`), #6626's
  rule as before.
- **Divided damage kills or buys nothing.** A divided pick of opposing
  creatures and planeswalkers (Ureni's X damage) is priced by the move's
  `distribution`: a target counts only where its share is lethal, so
  no share goes to a 7/7 it cannot kill. The enumerator announces the
  even split, the remainder to the first pick, unless a lethal-first
  split kills more of the targets (#6626, `legal/divide_lethal.go`):
  each creature or planeswalker then takes its lethal damage, cheapest
  first, and the rest goes to a player target or the cheapest survivor.
  Only a division aimed wholly at the opponents is reshaped, since one
  over the seat's own creatures is counters.

### Removal held through a chip attack (#7608, S75)

Held removal is let go at a pick in combat with the bot, by both
`hold_removal.go` and `keep_answers.go`. With `Config.HoldThroughChip`
(`hold_chip_attack.go`, on; off in `BaselineConfig`) an attacker at the bot
is no such pick while its hit costs the bot no more than `PassThreshold` on
the life curve (`attackerSaved`): one or two power well above
`DangerLife`. The spell stays on offer after a pump and in the end step
before the bot's turn. An attacker is still answered when the bot blocks
it, when the attack is lethal, or when its hit may do more than its power:
infect, toxic, double strike, a triggered row of its own or of an
attachment that is declared as a combat damage trigger, or one that does
not say when it fires. A death trigger says so (`dies` on its row).
When the card has a much better pick held, it still goes at that one
(`BestPickInCombat`). Before, Infernal Grasp went at a 1/1 Goldvein Hydra on
turn 2 at 40 life.
`heuristic-without:HoldThroughChip` turns it off.

### Leftover mana does not spend a removal card (#6696, S75)

ADR 0126 §5's leftover bar lets a move under `PassThreshold` go when all
it spends is mana that would empty anyway. A removal spell also spends
the card, and a card in hand keeps. In `judged-5b100a3a-218-s3` (#3615
round 9) the bot, on 40 life with Lightning Bolt, Lightning Strike and
Incinerate in hand, fired the Bolt at a lone 1/1 Carrion Feeder (+0.58)
in the end step before its turn because its one Mountain was untapped;
the blind judge kept it. With `Config.LeftoverKeepsAnswers` (on,
`leftover_answers.go`) a cast that aims removal at an opposing permanent
(`removalPick`: declared damage, an exile, or a statement that declares
`remove`) is not leftover-eligible and must clear `PassThreshold` on its
own price. It still is against an opponent's item on the stack and for a
pick in combat with the bot. `BaselineConfig()` turns it off;
`heuristic-leftoveranswers` seats today's heuristic without it. The
measurement is in
[the measurement](bot-measurements/6696-leftover-mana-and-a-removal-card.md).

### A hit that halves the bot's life (#6791, S75)

Shredder, Shadow Master's combat damage to a player makes that player
lose half their life, rounded up. In `judged-3b1af09b-2088-s1` the bot was
on 14 with a token copy of Shredder attacking it and Omnath, Locus of Rage
untapped: the hit takes 14 to 9 and then to 4, but the block read only
the 5 damage, called 9 survivable (above `BlockChumpLife`) and took it.
Such rows now declare `{fires: combat_damage_to_player, halves_life:
true}` (ADR 0241's amendment of 2026-12-21), and with
`Config.BlockHalvingHits` (on, `block_halving.go`) `decideBlock` counts,
after the combat's damage, each declared attacker that connects with the
blocks already made halving what is left, rounded up, one after another.
That loss is what the combat takes for the desperate test and the life
curve, and a block that stops such an attacker outright saves its
halving as well as its damage (a blocked trampler still connects, so its
halving is not saved). Omnath now blocks. `BaselineConfig()` turns it
off; `heuristic-nohalvinghits` seats today's heuristic without it.

### A first striker's hit that grows the swing (#6724, S75)

Drana, Liberator of Malakir's first-strike hit puts a +1/+1 counter on
each attacking creature its controller controls, and the trigger
resolves before the regular damage step. In judged18's
`judged-dc8e04b7-1840-s2` the bot had Drana, Olivia and three more
attackers against a seat on 14 with two small ground blockers. The
all-in kills only with the counters, so the bot read it 4 short and sent
Olivia alone at another seat as a two-turn race. The row now declares
`{fires: combat_damage_to_player, attacker_counters: 1}` (ADR 0241's
amendment of 2026-12-22), and with `Config.FirstStrikeHitCounters` (on,
`first_strike_counters.go`) `lethalCombatWith` adds those counters to
each attacker without first strike or double strike when no blocker
can stop the first striker's hit, while the swing is still to be
declared. The bot now swings all-in at the seat on 14. The frozen views
that hold Drana carry the declaration, as a live view does.
`BaselineConfig()` turns it off; `heuristic-nofirststrikecounters` seats
today's heuristic without it.

### A block priced by what its cards are worth (#6611, S75)

`decideBlock` priced both sides of a block by `CombatValue`, the body
alone. A 2/2 Thopter token would not trade with Selfless Spirit (2/1
flying, a card), a 1/1 Thopter token would not trade with Third Path
Iconoclast, and Doomed Traveler would not chump a 3/3 Ooze at 21 life
though its death makes a 1/1 flying Spirit. With
`Config.BlockTradesByCard` (on, `block_value.go`):

- the attacker a block kills is worth the larger of its body and its
  board value (`permanentValue`, which counts its ability rows), so
  killing an engine is worth more than killing its stats;
- a nontoken blocker the bot loses costs the larger of the two as well,
  so a utility creature such as Oracle of Mul Daya is not traded for a
  vanilla body at 37 life;
- a creature token costs `Config.TokenLossShare` (0.6) of its body: it
  is no card, and the decks that make tokens make more;
- a creature with a row that triggers when it dies costs its body less
  a drawn card (`Weights.Hand`), never below zero: its abilities are
  cashed, not lost.

The last reads `ability_rows[i].dies`, a flag on the wire since #6611:
`game.TriggeredAbility.Dies`, set by `effects.WhenThisDies` and
`effects.WhenThisEntersOrDies` and projected like `exert`. #4316's rule
stands: a block that kills nothing still has to save more life than the
blocker costs. `BaselineConfig()` turns it off; `heuristic-blockbodies`
seats today's heuristic with it off. The measurement is in
[the measurement](bot-measurements/6611-blocks-priced-by-their-cards.md).

With `Config.BlockKillsYield` (`block_value.go`, #7141), the attacker a
block kills is also worth what its declared firing rows would yield its
controller, read as `Config.PriceOpposingYield` reads a removal target
(`opposingYield`). Before it, an engine creature's kill was its board
value, which counts a row as a flat utility: in #3615's judged24
(`judged-6c71faf3-969-s2`) Eternal Witness, its enter trigger spent, let an
attacking Esper Sentinel through rather than trade with it. The catalog now
declares Esper Sentinel's tax draw `{fires: opponent_cast, draws: 1}`, as
Rhystic Study's (its first noncreature spell each turn, within the one cast
per opponent a turn cycle that `opponent_cast` already counts), so a removal
target and the bot's own cast read it too. `heuristic-blockkillbody` turns
the block read off; `BaselineConfig()` leaves it off.

### Late attackers still face the defender's best block (#4316, S75)

With `Config.PriceOutnumberLoss`, outnumbering blockers does not make a
late attacker safe: if a legal single blocker can kill it without dying,
the attacker keeps the existing best-block loss price, including commander
recast cost. Earlier declarations do not reserve the defender's blocks.
The exact `lethalPush` matching still overrides the loss for a killing
swing, and the race and attrition planners keep their existing matching.
Surviving attackers retain the old outnumber price. This is a conservative
single-block guard; it does not solve a joint assignment of all blocks.
`heuristic-nooutnumber` restores only the previous late-attacker price.

### The attrition horizon (#1548)

Gang blocks take away a lot of two-turn kills. The full seed-1409
Wurm-edge mirror (two Wurms, six Ogres, five Bears and a 3/3 commander
against one Wurm and the rest the same, both players on 6) has none
left: whatever the bot sends, a gang-blocking defender holds the two
turns to 2 damage. When no race exists, `heuristic/attrition.go` plays
the race's own model forward. An exchange is acceptable when the
crack-back on the turn in between is less than the bot's life, it makes
progress the defender cannot trade away (damage that connects however
it blocks, or a creature of theirs that stays dead; a commander goes
back to the command zone, so trading into one is not progress), no
more of the bot's creatures die than the defender's (a commander of the
bot's that it casts again does not count: [A commander trade on the
horizon](#a-commander-trade-on-the-horizon-2474)), and the bot's
creatures are still worth more than the defender's afterwards. After
an acceptable exchange the board is rebuilt, with both sides untapped
and the defender's creatures home to block, and asked again: a lethal
all-in or a two-turn race ends the line, otherwise one more exchange,
up to three. The bot sends the first exchange of the line that ends in
a race soonest ([Which swing the race
sends](#which-swing-the-race-sends-2400)), and keeps everything else
home, exactly as a race does:
`attack: attrition — 1 of mine for 1 of theirs and 0 sure now, a race
within 1 exchange(s); crack-back 0 < my 6`. In the Wurm mirror that is
one Wurm into theirs. Nothing is remembered between decisions, and the
search stops after 100 swings evaluated per decision.

### The free answer (#2310)

The race's **now** is what the defender takes when it blocks only to
survive. A defender has another cheap answer: block with everything
whose block costs it nothing, and take the rest. A block is free when
the blocker lives, or when the blocker is the defender's commander.
CR 903.9a sends a dying commander to the command zone, and the
defender casts it again before the bot's next attack. This is the
definition of a free block that the attrition horizon already used.

The race now has to win against both answers. It computes now and next
for each and decides on the pair that leaves the defender more life.
Under the free answer, an attacker of the bot's that a free block kills
is dead for next turn, and a commander that died blocking is back to
block. The crack-back is the larger of the two. Under the free answer
the defender loses none of the creatures its chumps would have cost it,
so they can all swing back. The recast commander cannot: it was cast
that turn, so it can attack only if it has haste.

Without this the full seed-1409 Wurm mirror looped. Once the Ogres had
traded off, the race sent a lone 3/3 commander: `3 now + 4 next turn ≥
their 6 life`. The defender blocked it with its own commander, both
were cast again, and the same race came back for about a dozen turns.
The loop ended only when the commander tax outran one player's lands.
Against the free answer that swing is 0 now and 2 next, so it is not a
race. The bot sends the smallest swing that is: its commander and two
Bears, `4 now + 2 next turn`.

#2310 measured two refinements and left them out, because both made
the heuristic gate's games longer while the race sent the smallest
swing that qualified. One counts a commander as free only while the
defender can pay the tax to cast it again (CR 903.8). The other lets a
trampler's overflow past a free chump through. #2400 changed which
swing is sent and measured them again: the tax is now on, and the
overflow is not (next section).

### Which swing the race sends (#2400)

Several swings can race. The bot used to send the smallest: the
shortest prefix of the evasive-first order that qualified. That made
every more accurate count of the defender's free blocks slow the games
down. A count that let a smaller swing qualify sent that smaller swing,
and it was the bigger one that ended the game. In #2310's measurement,
counting the commander tax made gate seed 211 send a lone Ogre where it
had sent three attackers, and the game ended on turn 14 instead of 11.

Now the race tries every prefix and sends the one that ends the game
soonest (`Config.RaceEndsSoonest`):

1. **The fewest turns to the kill the model sees.** A race kills in two
   turns, or in one when the swing is lethal now. An attrition line
   counts its exchanges before the race that ends it.
2. **The most damage the defender cannot avoid.** This is the least of
   what it takes blocking to survive and what gets past its free
   blocks. It is the attrition horizon's `sure` damage.
3. **The smallest swing.** A tie keeps the swing tried first, so the
   reserve is spent only when it buys something.

On the board #2310 fixed, with the defender's 3/3 an ordinary
creature, three swings race. The lone commander is `3 now + 4 next
turn`, and it used to be sent. The commander and two Bears are `5 now +
2 next turn`. Everything is `4 now + 4 next turn`, because the defender
chumps. The bot now sends the commander and two Bears. Creatures traded
are not a tie-break. In the full seed-1409 Wurm mirror, preferring the
exchange that killed more sent both Wurms into their Wurm and an Ogre.
That left an Ogre edge, which the defender's commander traded away for
free.

Inside the attrition search, a deeper level only asks whether some line
exists, so it still takes the first one it finds. That keeps the search
inside its budget of 100 swings per decision.

With the objective changed, the three refinements #2310 left out were
measured again. Each is a `Config` switch:

| Switch | Default | What it counts |
|---|---|---|
| `RaceEndsSoonest` | on | The objective above. |
| `FreeCommanderNeedsTax` | on | The defender's commander is a free blocker only while its mana sources, tapped or not, make its mana value plus {2} for each earlier cast (CR 903.8). |
| `FreeTrampleOverflow` | off | A trampler's overflow past a free block gets through in the free answer (CR 702.19b). |
| `RecastChumpForNext` | off | A commander that dies chumping under blockToSurvive's answer is back to block next turn, and out of the crack-back unless it has haste (CR 903.9a). |

`BaselineConfig()` turns all four off. The numbers, and the owner's
decisions of 2026-10-12, are in [ADR 0126's amendment of
2026-10-12](decisions/0126-bots-that-play-their-decks.md#amendment-2026-10-12-the-race-sends-the-swing-that-ends-the-game-soonest).

### No race hands the defender a free kill (#6569, S75)

A race that does not kill this turn counts every attacker the
defender's block kills as dead for NEXT. So a swing could qualify on
NEXT alone, the rest of the board being lethal next turn, while the
attacker it sent went into a blocker that kills it and lives. A 4/4
Zombie attacked into an untapped 4/6 Consecrated Sphinx on "0 now + 46
next turn": the Zombie dealt nothing and was lost.

With `Config.RaceRefusesFreeKills` (on), the race and the attrition
horizon turn down a swing that does not kill now and sends a new
attacker into such a block (blockToSurvive's answer kills it, and none
of the creatures blocking it dies) when the swing without it connects
for as much now (`givesFreeKill`). An attacker that draws the free
block so that the rest connects is still sent, as #2310's commander and
two Bears are. The
ordinary attack price then decides that attacker, which prices the
Sphinx's block as the loss it is. A swing that kills now is the all-in,
which may spend a creature to draw a block. `BaselineConfig()` turns it
off; `heuristic-racefreekills` seats today's heuristic with it off.

### The race stops once it qualifies (#6597, S75)

`RaceEndsSoonest` ranks the swings that race by how soon they end the
game and then by the damage the defender cannot avoid now. Every small
creature added makes NOW a point or two bigger, so the race sent them
all, and the defender's untapped creatures ate the ones they kill and
survive: eight 1/1 Soldiers went with a Sphinx and Y'shtola at a seat
on 14 behind two 2/2s and a 1/2, and three died for nothing, when the
Sphinx and Y'shtola raced alone (6 now + 8 next turn).

With `Config.RaceSparesFreeKills` (on), a third key sits between the
two (`swingKey.lost`): the free kills the swing offers, counted as
the most of its attackers the defender can block at once, each with an
untapped creature that kills it and lives (`freeLosses`, a matching
over `soloExchange`). Of two swings that end the game as soon, the one
that gives away fewer goes. It asks what the defender can do rather
than what blockToSurvive guessed, because the defender's own blocks
take every free kill: the guess traded a 3/1 for a Tireless Provisioner
that a 2/4 then ate. `BaselineConfig()` turns it off;
`heuristic-racespendsfree` seats today's heuristic with it off.

### A spare reserve goes when a kill rests on one attacker (#7413, S75)

A committed race keeps everything outside its swing at home as the
reserve its crack-back check counted on, and of two swings that end the
game as soon it sends the one that hands the defender fewer free kills,
then the smaller one. In judged40's `judged-ed97f330-1181-s2` that was a
goaded 2/2 flying Bird alone at a seat on 3. The defender's three
blockers (Dockside Extortionist, Vorinclex, an unkicked Faerie Squadron)
couldn't touch it, so the kill next turn was the Bird's alone, and
Rendmaw, Creaking Nest (5/5 menace) and Bolg of the North (5/5) stayed
home at 33 life against a crack-back of 6. One removal spell on the Bird
would have ended the race.

With `Config.RaceSpendsSpareReserve` (on, `race_spare_reserve.go`) the
race reads four more things:

- **The reserve is spare** when every opponent swinging every creature it
  has at a board with nothing of the bot's home (`spareCrack`, the race's
  crack-back with no blockers) still leaves the bot alive.
- **A fragile kill.** While the reserve is spare, a two-turn swing whose
  NEXT stops covering the defender's life once any one of the bot's
  survivors is gone (`fragileNext`) ranks behind one that doesn't
  (`swingKey.fragile`, after the turns and before the free kills). A
  swing that makes the kill robust is not refused for a free kill
  (`RaceRefusesFreeKills`): Bolg's death to Vorinclex is what keeps
  Vorinclex off Rendmaw.
- **No attack-count trigger.** A swing that brings the bot's attackers to
  an opponent's attack-count trigger (Aurelia, the Law Above's three or
  five) counts as fragile whatever its NEXT (`swingPunished`):
  `attackPunisherGate` would keep the attacker that sets it off home, and
  the race would go out half declared (curated seed 2020204, seating B).
- **Menace needs two blockers** in the race's defender model
  (`blockToSurvive`, CR 702.111b). It used to let one creature chump a
  menace attacker, so Dockside alone "stopped" Rendmaw and the defender
  kept two blockers it would have had to spend.

Every swing still has to pass the race's own crack-back check, so this
only chooses among swings the race would already send. In the window the
bot now adds Rendmaw after the Bird ("2 now + 3 next turn"), and the
strength position passes. `BaselineConfig()` turns it off;
`heuristic-raceholdsreserve` seats today's heuristic with it off.

### The race's defender trades, gangs up, and the commander counts (#7544, #7545, S75)

`blockToSurvive` is what the race and the attrition search think the
defender does. It blocked where the blocker lives, chumped to survive and
joined a block to kill. In bot34's commander audit that sent Olivia (5/5
flying, the bot's commander) at an untapped 1/1 deathtouch reach creature,
Kaust (2/2, the commander) at a 2/2 token, and Satya (3/5 menace, the
commander) at an untapped Tarmogoyf and a 1/1 Human, each on an attrition
line that read "0 of mine for 0 of theirs". Four switches, all on:

- **`Config.RaceDefenderTrades`** (`race_trade.go`). After its other
  blocks, the model blocks a commander of the bot's still unblocked with the
  cheapest spare blocker that kills it alone and costs less than it is worth. The cost is a token's reduced body, or a card's body or
  board value, and above `BlockCardTradeLife` with three or more players left, the
  `BlockCardTradeCost` a card costs, as `decideBlock` charges it. The
  attacker's worth is its body or board value without a commander's tax,
  as in `decideBlock`, so a 3/3 is not predicted to trade for a 3/3
  commander. One creature never trades with a menace attacker.
  Any other attacker is the next switch's.
- **`Config.RaceDefenderTradesSpares`** (`race_trade_spare.go`, the owner's
  decision of 2026-12-24). The model also trades a spare blocker for an
  ordinary attacker, where `decideBlock` would: the kill, plus the life
  saved at the defender's total, less the blocker and the
  `BlockCardTradeCost`. The blocker must also be worth less than the
  attacker, which `decideBlock` does not ask: at a low total it trades a Bear
  for a Bear, and the race still does not count that. A race or an exchange
  has to hold without the trade too, so the switch refuses some and allows
  none that were refused before.
- **`Config.AttritionPricesCommander`** (`race_trade.go`). An exchange
  counts creatures, and a commander cast again (#2474) was not counted at
  all. One that loses the bot's commander to blockers worth less, together,
  than the commander and its tax is refused; dying to a blocker that lives
  is worth nothing. A commander for a commander still passes. When that
  leaves the search with no line, it looks once more with the commander
  home, so the rest of the board can still attack.
- **`Config.RaceFindsGangKill`** (`race_gang.go`). The matching of
  surviving blockers goes for damage stopped, so it put the Tarmogoyf on
  another attacker, where it also lives. Now the attackers the model leaves
  alive are tried from the one worth most down, its commander tax included:
  a blocker that lives in front of it goes there first and the cheapest
  others join to kill it (`gangJoin`). The answer is kept when the defender
  comes out ahead (`defenceValue`: kills, less losses, less the life the
  damage costs) and still lives. At most one gang is found this way, and
  two blockers that would each die to the attacker are not looked for,
  except as below.
- **`Config.RaceFirstStrikeGang`** (`race_first_strike_gang.go`, #7845,
  #3615 bot62). First strikers are the exception: each dies to the
  attacker alone, but together their first-strike damage destroys it
  before it deals any (CR 510.4), so none dies. In seed 6262400, turn 21,
  the race read "28 now" with Annoyed Altisaur (6/5, trample) unblocked;
  Knight of the White Orchid and Thalia, Heretic Cathar double-blocked it
  and killed it for nothing. Now `anchoredGang` also tries the cheapest
  first strikers able to block the attacker until together they destroy
  it first (`diesFirst`), priced on `lossValue` like the anchored gangs.
  `heuristic-without:RaceFirstStrikeGang` turns it off; `BaselineConfig()`
  leaves it off.

The defender may also decline a trade or a gang, so the race has to beat
that answer too (`plainAnswer`): its two numbers, its crack-back, its sure
damage and its free-kill check are never better for the bot than with the
switches off (`TestATradingDefenderNeverHelpsARace`).

The two-turn race may still spend the commander; only the attrition search
refuses to. `BaselineConfig()` turns all four off; `heuristic-racenotrades`,
`heuristic-attritionfreecommander` and `heuristic-racegangblind` seat
today's heuristic with one off.

### An attacker goes at a seat it connects with (#6609, S75)

The attack price compares one attacker with one seat at a time. A
blocker the defender would not block with at a profit left the damage
at full value, and the threat scale and the focus bonus then sent a 3/1
into an untapped 4/3 Goreclaw while two other seats had no creature at
all. The defender gets the choice to trade, chump or take it; an open
seat gives it none. In the judged positions (#3615) that was 7 of 22
multiplayer windows, and in 42 all-heuristic games 335 of 1,642 attack
declarations went at a seat with an untapped creature while another
legal seat had none.

With `Config.AttackOpenSeats` (on, `attack_open_seat.go`), when an
attacker has a legal seat where nothing can block it (`couldBlock`, two
blockers for menace), its attacks at seats that can block it are not
considered, unless the whole swing kills that seat this turn
(`lethalPush`). The race and the attrition plan choose their own
defender and are unchanged. An attack a requirement owes (a Goblin
Rabblemaster's "attack each combat if able") with no pass on offer goes
at the seat the attack price likes best (`owedAttack`), not the first
one listed. `BaselineConfig()` turns it off; `heuristic-attackblocked`
seats today's heuristic with it off. The measurement is in
[the measurement](bot-measurements/6609-attacks-at-an-open-seat.md).

**An owed attacker joins the kill (#7176).** With `Config.OwedJoinsKill`
(on), that owed attack goes first at a seat where the bot has already
declared attackers and the whole swing kills it (`killUnderway`). The
all-in trim leaves such a creature out of a kill that does not need it,
but it has to attack anyway, so it adds its damage and its attack
triggers as margin against the blocks. With no kill under way it is
priced as before. `heuristic-owedelsewhere` seats today's heuristic with
it off.

**A runaway leader (#6985).** On #3615 round 13's 3-seat tables the bot
spent its attack on a trailing seat, killing no one, while one opponent
ran away with the game: the leader won 75 of those 119 windows, against
26 of the 90 where the bot attacked it. The open-seat rule never priced
an attack at the leader, and the attrition plan ranked seats by speed
alone. With `Config.PressRunawayLeader` (on, `attack_runaway.go`), an
opponent whose board power is at least `RunawayLeaderPower` (10) and at
least max(2×, +8) the next opponent's, with two or more opponents left
and an attacker that none of its untapped blockers kills, is pressed:
that attacker's attack at it is priced even while another seat is open
(its threat scale then weighs against the trailing seat's), the attrition
plan goes at no other seat, and of two two-turn races that end as soon
the one at it is sent. A kill this turn or next keeps its priority.
`heuristic-nopressleader` seats today's heuristic with it off.

**Damage toward next turn's kill.** The attack price weighs a point of
damage by the seat's threat, never by how close it puts the seat to
dying. With three Goblins and Purphoros on board the bot sent a Goblin
at an open seat on 14 while another open seat sat on 7: three Goblins
put that seat on 4, and next turn the Goblins, Patron of the Arts and
one Purphoros pump connect for 4 past its two blockers. With
`Config.AttackTowardKill` (on, `attack_next_kill.go`), an attacker that
nothing at its seat can block earns `Config.NextKillBonus` (3.0), shared
by the part of the gap it closes, when the attacks still on offer can
bring that seat within the bot's reach next turn. The reach
(`nextSwing`) is every creature of the bot's, untapped and no longer
summoning sick, pumped by its cheapest team-pump row as many times as
its mana sources pay (at most three), into every creature the seat has.
A seat dies three ways, and each is a track: life (everything but
infect), poison (infect and toxic, against the poison it has left) and
each of the bot's commanders' damage (against what that commander has
left to deal it). The best track counts. A seat already in reach gets
nothing more, and the kill this turn is `lethalPush`'s.
`heuristic-nonextkill` turns it off.

**The race's seat.** The two-turn race went at the first seat in focus
order that races, so it swung into the focus's blockers while another
seat raced as soon with nothing in the way. With `Config.RaceBestSeat`
(on, `race.go`) every seat's race is ranked by the race's own
`swingKey` (the fewest turns to the kill, the fewest free kills given
away, the most damage the defender cannot avoid) and the best is sent,
the focus first on a tie. A race with attackers already declared at
its seat is finished, not split. `heuristic-racefocusfirst` turns it
off. `BaselineConfig()` turns both off.

**A race with something to spare (#6724).** A race counts the creatures
the defender has now, and the defender has a turn before the second swing.
A race is sturdy when it is still a kill without the damage of the bot's
biggest attacker (`race_sturdy.go`). With `Config.RaceSturdySeat` (on), of
two races that end as soon, the sturdy one is sent: The Ur-Dragon goes at
the seat on 12, not at the open seat on 35 with 2 to spare
(`judged-6574b032-1382-s1`). With `Config.RaceBeforeUltimate` (on), a sturdy
race at the last opponent goes before an attack that only delays its
planeswalker's ultimate, when that ultimate cannot be used on the turn
between (`judged-70a39372-2341-s3`). `BaselineConfig()` turns both off.

**Round 5's windows: free blocks, death triggers and the attrition
plan's seat.** Two judged windows (#3615 round 5) still sent an
attacker at a seat with blockers. Teysa Karlov 2/4 went at a seat whose
Sai 1/4 blocks her for free, priced +1.47: the damage that block saves
was priced at the defender's marginal life, almost nothing at 41, so
the attack kept nearly all its value and the focus bonus on top. And
Goreclaw's attrition line, which picks its own seat, went at the focus
seat into an untapped Adeline 4/4 while a seat with no creatures was
open to it (and Old Gnawbone's Treasures). Four switches, each on in
`DefaultConfig` and off in `BaselineConfig()`:

- `Config.AttackFreeBlocks` (`attack_blocks.go`): a blocker that lives
  through the block saves the defender the whole attack, so an attack a
  blocker stops for free is worth nothing, and one whose blocker kills
  the attacker and lives is worth minus the attacker. The seat's threat
  scale does not lift an attack the defender blocks.
  `heuristic-nofreeblocks` turns it off.
- `Config.AttackDeathTriggers` (`attack_blocks.go`): what the defender
  gains by killing an attacker is less what the bot's `death_payoff`
  rows pay for that death, times one plus its death-trigger doublers
  (Teysa Karlov). A row is priced by what it declares: cards drawn,
  life drained, life gained; an edict (a row that declares `remove`
  with no target, Butcher of Malakir) at each opponent's cheapest
  creatures; a row that declares none of these at `Config.DeathPayoff`.
  The attacker's own rows are left out, as a sacrificed payoff's are.
  With Butcher and Teysa out, no seat profits from killing Midnight
  Reaper, so it attacks. `heuristic-nodeathattacks` turns it off.
- `Config.AttackTokenTrades` (`attack_blocks.go`): a token the defender
  blocks with and loses costs it `TokenLossShare` of its body, as the
  bot's own token blocker does (#6611). Without it, the death triggers
  above sent Zulaport Cutthroat into a Soldier token.
  `heuristic-notokentrades` turns it off.
- `Config.AttritionOpenSeats` (`attack_open_seat.go`): the attrition
  plan tries first the seats where nothing can block any creature that
  could join its swing, the focus first among them, then the rest.
  `heuristic-attritionfocus` turns it off.

`heuristic-noround6attacks` turns all four and #6608's
`Config.FocusByDamage` off.

### Free damage at an open seat is not passed (#6795, S75)

`decideAttack` sends its best attacker only above `PassThreshold`
(0.25). That bar guards an attack's risks: a block that kills it, a
trade the bot did not want. An attack at a seat with no untapped
creature that can block it has none of those, and what it does cost
is already in its price: the threat scale, and what the attacker is
worth at home until the bot untaps (`keepValue`, #6608). Early in a
game a small creature's attack at an open seat priced under the bar,
Memnite +0.08 and Danitha, Sword of Hope +0.02 (threat ×0.50, needed at
home −0.28), and the bot passed with "nothing worth doing". A blind
judge sent the creature in 8 of the heuristic's 19 misses in 111 judged
attack windows (#3615 round 11).

With `Config.AttackOpenFree` (on, `attack_open_free.go`), when no
attack clears the bar and no wider swing is on, the best attack at a
seat where nothing can block its attacker (`canBeBlockedAt`) is still
sent if its whole price is above zero. An attacker with a `{T}` mana or
activated ability is left out: the attack price does not see what
tapping it gives up. A seat that cannot lose life or take damage is not
open. `BaselineConfig()` turns it off; `heuristic-noopenfree` seats
today's heuristic with it off. The measurement is in
[the measurement](bot-measurements/6795-free-damage-at-an-open-seat.md).

### An attack that bounces off a blocker (#6795, S75)

An attack **bounces off** when the defender can block it with a creature
that survives the block and does not kill the attacker: nothing dies and
no damage gets through. `Config.AttackFreeBlocks` prices it at nothing,
so Y'shtola 2/4 into a lone 2/3 was passed (#6795's w112). The owner
decided on 2026-12-21 to narrow that without removing it:

- **Vigilance and no downside: attack.** It costs no blocker, the
  defender may choose not to block, and it has to respect a trick.
- **Attack triggers with value: count that value.**
- **Neither: no value.** Without vigilance it only costs a blocker.

With `Config.AttackBounceOff` (on, `attack_bounce_off.go`):

- A bounce-off needs a free blocker that survives without killing the
  attacker, and no blocker that kills it, alone or with every other
  blocker at the seat (a double block). A menace attacker is never one.
- A vigilant bounce-off with no downside is worth 0.10. A downside is any
  cost on the attack move (a tax, life, an exert), an opponent's
  attack-count trigger that fires (Aurelia), an opponent's trigger
  labelled for a creature that "attacks you", or a "sacrifice" trigger
  on the attacker itself (Runaway Carriage, Morkrut Necropod, Rotting
  Giant). The last two are read off the row's label, because the wire
  declares no purpose for them.
- The bot's attack triggers are priced on every attack it prices one at
  a time, a bounce-off or not, because they fire whichever seat is
  attacked: the attacker's `self_attacks` rows, a saddled Mount's
  `saddled_attacks` rows, the bot's `creature_attacks` rows, its
  `you_attack` rows on the first attacker and its own `player_attacks`
  rows at their count, one firing each (`firingValue` and the bodies of
  declared tokens, as a saddle prices its payoff). Nothing is counted
  twice: Hellrider's `damage_defender` stays `pingPrice`'s, and a team
  pump stays the kill and crack-back checks'.
- Like an attack at an open seat, the best bounce-off attack above zero
  with no downside is sent when no attack clears `PassThreshold`.

A row that counts its tokens off its source as it fires
(`tokens_counted`, as Elenda's dies trigger does, #6917) is priced with
`Config.AttackCountedTokens` (#7381, on; off in `BaselineConfig` and the
arena's `heuristic-attacktokensflat`). Jacked Rabbit's attack trigger
now declares `{fires: self_attacks, tokens_counted: source_power}` with
1/1 tokens: a 2/3 Rabbit's attack makes two 1/1 Rabbits. On
blc-peace-offering's round 4 (`judged-20d9b08a-650-s0`, judged36's seed
951706) the Rabbit stayed home with two seats whose blockers could not
kill it, where the pin attacked. With the tokens priced it attacks one
of them. Neither the attack reserve (#7284) nor the crack-back kept it
home: the trigger was unpriced.

An attack trigger that makes a token copy can kill a seat no combat damage
reaches (`Config.AttackCopyKill`, #7381, on; off in `BaselineConfig`;
`attack_copy_kill.go`). Satya, Aetherflux Genius declares `copies_creature`
and Pyrogoyf `entry_power_damage`, so with a tapped Pyrogoyf 6/7 and an
opponent on 3 life behind five blockers, Satya attacks that opponent and the
copy's entry deals it 6 before blocks (`judged-64736e7c-1923-s1`). The kill is
claimed only when one firing covers the opponent's life. The copy's power is
read without counters, and a legendary creature is no candidate. The
damage itself is priced as the entering creature's power
(`Config.PriceEntryPowerDamage`, #7381, on; off in `BaselineConfig`;
`entry_power_damage.go`): it was priced as removal of whatever it named, so
with an opponent on 6 both 6s went at a 10/10 that neither kills. The games are in
[the measurement](bot-measurements/7381-an-attack-triggers-copy-that-kills.md).

The keep-home price is unchanged (#6652). `BaselineConfig()` turns it
off; `heuristic-nobounceoff` seats today's heuristic with it off. The
measurement is in
[the measurement](bot-measurements/6795-attacks-that-bounce-off-a-blocker.md).

### An attack for the monarch or the initiative (#7225, S75)

Combat damage to the monarch makes the attacking player the monarch
(CR 725.2), and combat damage to the player with the initiative takes the
initiative (CR 726.3a). Before #7225 nothing in `aiseat` read
`GameView.monarch` or `GameView.initiative`, so with two seats open to the
same attacker the bot went at whichever its threat order named, and left
the holder a card every end step (seed 310010 turn 4: Stella Lee at
`heuristic2` while the monarch `heuristic0` had nothing untapped).

With `Config.AttackForCrown` (on, `crown_attack.go`), an attack at the
opponent holding the monarch or the initiative is worth
`Config.CrownCards` (2) cards, at `Weights.Hand` each, for each crown it
holds: the draw the holder loses at its next end step and the one the
bot gains at its own. It counts when `attackValueOf` expects the attack to
connect (its reason is "undefended", "outnumbers their blockers" or
"lethal, unblockable") and the attacker has power. Only the first
attacker at the holder this combat earns it, because one hit takes the
crown. An all-in kill is priced as before. `BaselineConfig()` turns it
off; `heuristic-crownblind` seats today's heuristic with it off. The
measurement is in
[the measurement](bot-measurements/7225-attacks-for-the-monarch-and-the-initiative.md).

### A block that keeps the monarch or the initiative (#7226, S75)

The other half of #7225: any combat damage to the bot while it holds the
monarch or the initiative hands the crown to the attacking player. The
block scorer priced only the exchange and the life, so the bot kept the
monarch in 4 of the 42 combats it was attacked in (seeds 310000–310015 on
#7225's audit table), passing at 36 life against one 4/4 token with a
token to chump it.

With `Config.BlockForCrown` (on, `crown_block.go`), a block that turns an
attacker at the bot from connecting to stopped (`blockConnects` falls to
0) is credited `Config.CrownCards` cards for each crown the bot holds,
when every other attacker that would still connect can get a blocker of
its own from the single blocks on offer that stop it (a bipartite
matching that leaves out the creatures this block uses). A trampler a
chump cannot stop, or two attackers against one blocker (seed 310013
turn 8), earn nothing: the crown goes anyway. Blocks are declared one at
a time, so each block of a set that keeps the crown is credited in its
own decision. A trade of a card for a token at a comfortable total is
still priced below the crown by `cardTradeCost` and stays a pass.
`BaselineConfig()` turns it off; `heuristic-crownunguarded` seats today's
heuristic with it off. The measurement is in
[the measurement](bot-measurements/7226-blocks-that-keep-the-monarch.md).

### An attack at a planeswalker (#6633, S75)

The enumerator offers an attack at every planeswalker an opponent
controls (CR 508.1b), but the attack price read the seat it hit and
skipped every other target, so the bot never attacked a planeswalker. A
2/2 that nothing could block went at a player on 41 rather than at a
Teferi, Master of Time on 1 loyalty (`judged-9dcccd09-726-s3`).

With `Config.AttackPlaneswalkers` (on, `attack_walker.go`) an attack at
an opponent's planeswalker is priced as burn at one is
(`DamageByLethality`): the share of its loyalty the attacker removes
(CR 120.3c), all of it at or above its loyalty (CR 704.5i), of the
planeswalker's board value, times `RemovalConfidence` and the leader's
boost. Power already declared at the same planeswalker counts first, so
a second attacker adds only what is left. The walker's controller
defends it (CR 506.2): its best block keeps the loyalty and kills what
it can, and the price is the removal less that block. The reserve at
low life, the attack tax and the value of the attacker at home apply as
to a seat. While the swing kills the walker's controller, the seat is
attacked and its walker is not. `BaselineConfig()` turns it off;
`heuristic-nowalkerattacks` seats today's heuristic without it. The
measurement is in
[the measurement](bot-measurements/6633-attacks-at-a-planeswalker.md).

#### A hit trigger needs a player (#7351, judged34)

Combat damage to a planeswalker is not damage to a player (CR 120.3c),
so a creature's "deals combat damage to a player" trigger fires only on
a hit at a seat. The attack price counted the hit's damage alone, so
Yuriko, the Tiger's Shadow, with no blocker on either side, took 1 of
Nissa, Who Shakes the World's 8 loyalty rather than hitting the seat on
9 and firing its reveal and drain (`judged-02a5dffd-1664-s1`).

With `Config.AttackPricesHitTriggers` (on, `attack_hit_triggers.go`) an
attack at a player that connects (no blocker can stop it, or none
profits from the block) adds the attacker's hit triggers: a triggered
row that declares `fires: combat_damage_to_player` at one firing's
value (the engine-yield units, once per opponent with `per_opponent`),
and any other triggered row of a Ninja at a card, as ninjutsu's
`hitTriggers` reads it. An attack at a planeswalker is charged the most
those triggers would pay at an opponent it could attack instead, in
`walkerAttack`, so the near-ultimate attack (`urgentWalkerAttack`) pays
it too. `BaselineConfig()` turns it off; `heuristic-hitblind` seats
today's heuristic without it. The measurement is in
[the measurement](bot-measurements/3615-judged-positions-judged34.md#a-hit-trigger-needs-a-player-7351).

With `Config.AttackWalkerGangs` (on, `attack_walker_gang.go`, #7332),
attackers at one planeswalker are priced together. Priced one at a
time, a single blocker turned every attacker away, since a block keeps
that attacker's loyalty: judged32 (seed 610200, round 6) sent a token and
Smirking Spelljacker at a player while Elspeth, Storm Slayer sat on 3
behind one Atraxa, which can block only one of them. The defender can
block as many attackers at the walker as it has blockers to spare, and
it blocks the hardest hitters, so the power left over that reaches the
loyalty kills it. An attacker that completes such a kill, or starts one
that other creatures offered an attack there can finish, is priced at
its even share of the kill less what those blocks gain the defender
beyond the loyalty. Power already sent counts against the loyalty only
past those blocks, so the second attacker does not read the walker as
dead. Such a gang, and the attacker that finishes one already started,
is sent before an attrition plan, which prices only seats: judged32's
window had sent the whole attack at heuristic2 for a three-exchange race.
A race inside two turns still comes first, and a walker that one
attacker kills alone with no blocker to spare for it is left to the
ordinary price (judged20's flier at Tezzeret on 1, not Morska and a
partner). `judged-7e1bb3a6-962-s1` now passes. `BaselineConfig()` turns
it off; `heuristic-walkersolo` seats today's heuristic without it.

### A commander trade on the horizon (#2474)

The full seed-1409 Wurm mirror used to stop on its last board: the
bot's Bear and 3/3 commander, on 6, against the defender's 3/3
commander, on 3. A player sees the kill. Swing both. The defender has
to block the commander with its own, both die, and the Bear puts it on
1. Both commanders are cast again, and the bot's is summoning sick, so
it waits a turn. Then the Bear and the commander swing into one blocker
and one of them gets through. No two-turn race sees that, and the
attrition horizon refused it for two reasons:

- **A commander of the bot's that died counted as lost.** The horizon
  already counted the defender's commander as cast again (CR 903.9a).
  With `HorizonRecastsCommander`, the bot's own commander that dies in
  an exchange is not lost while the bot's mana sources pay its mana
  value plus its tax (CR 903.8). It is back on the next board,
  summoning sick: it can block and counts toward a race's next turn,
  but cannot attack. When nothing else works, the line may wait a turn
  for it. That turn counts as an exchange, and it needs the crack-back
  on it, every opponent swinging everything into everything the bot
  has, to be less than the bot's life. Its cast count goes up, so a
  second trade in the same line pays the higher tax. This is a second
  pass of the search, with its own budget, and it runs only when the
  first finds no line. Allowed in the one pass, the trade made more
  exchanges acceptable everywhere, and the search spent its budget on
  them before it reached lines it used to send.
- **The defender's model only guessed.** Blocking to survive, the
  model first takes every block the defender survives: their commander
  on the Bear. Then nothing is left for the bot's commander, and the
  model falls back to a guess that counts every attacker blocked and
  dead. With `HorizonPlaysFreeAnswer`, where the model only guessed and
  the defender survives its free answer, the line plays the free answer
  forward instead: commander for commander, the Bear unblocked.

The race itself does not change. A commander the bot casts again is
summoning sick on the race's next turn (CR 302.6), so the race is right
to count it out. `RecastChumpForNext` is the same question from the
defender's side, inside the race.

| Switch | Default | What it counts |
|---|---|---|
| `HorizonRecastsCommander` | on | When the search finds no line, a second pass in which the bot's commander that dies in an exchange is cast again, summoning sick, and the line may wait a turn for it. |
| `HorizonPlaysFreeAnswer` | on | Where blockToSurvive's model only guessed, the line plays the free answer forward. |
| `HorizonRecastsSameTurn` | on | #3080: that commander is cast again in the same turn's second main phase when the bot's mana still untapped at the attack pays its tax (all its mana, on a later turn of the line). It is ready to attack on the next board, and the line waits no turn for it. |

`BaselineConfig()` turns both off. The decision and its numbers are in
[ADR 0126's amendment on a commander
trade](decisions/0126-bots-that-play-their-decks.md#amendment-2026-10-12-the-attrition-horizon-trades-commanders),
accepted on 2026-10-12.

### One all-in at a time, and no overkill (#3615, S75)

`lethalPush` asks of every opponent whether everything the bot could
still send would kill it, and each attacker at a seat that answers yes
earns `LethalBonus`. At a four-player table that sent the whole team:
the bonus stayed on after the attackers already declared had made the
kill sure, so four creatures with 29 power went at a seat on 6 that the
three fliers alone killed, and the bot, on 8, died to the crack-back
its ground creature would have blocked. When two seats could each be
killed by the whole team, both were offered the bonus and the attackers
went wherever each priced best.

With `Config.TrimLethalPush` (`lethal_push.go`), a seat that the
attackers already declared at it kill on their own, blocked as well as
it can block them (the same matching), is secured: no more attackers
go at it, and it leaves the push. Of the seats still in the push one is
kept, the one with the least life left once the attackers already at it
connect (the highest threat on a tie), since that kill needs the fewest
of what is left. What is left after the kill is priced as an ordinary
attack, so the reserve below `ReserveLife` applies to it again, and
because `lethalPush` counts only creatures not yet declared, a second
kill in the same turn is still found. While any seat is secured the
two-turn race and the attrition horizon stay out of it, as they do
while a push is on. `heuristic-nolethaltrim` turns it off in the arena;
`BaselineConfig` leaves it off.

### No attack at a player whose damage is prevented (#6762, S75)

Teferi's Protection gives its caster, until their next turn, a life
total that can't change and protection from everything, so every point
of damage dealt to them is prevented. The seat's view says both
(`life_total_locked`, and `protection from everything` in the player's
`keywords`), but the heuristic read only `cant_lose`, and it kept
attacking the seat, four times "all-in for the kill" in 160 self-play
games. With `Config.ReadLockedLife` (on, `locked_life.go`) a locked
life total counts as `CantLoseLife` (ADR 0057 Decision 6: no push,
finish or danger premium at it), and protection from everything sets
`SeatEval.NoDamage`: no attacker is sent at the seat and no kill,
commander damage included, is counted there. Two attack reads that
ignored `CantLoseLife` now honour it for any seat that has it: the
two-turn race does not end at it, and an unblockable attacker that
reaches its life is not "lethal". `heuristic-attacklocked` seats
today's heuristic without it.

### An attacker is charged what it is worth at home (#6608, S75)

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
[the measurement](bot-measurements/6608-attackers-kept-home.md).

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
[the measurement](bot-measurements/7284-the-reserve-yields-to-a-survivable-crack-back.md).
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

**A creature kept home that protects nothing (#7640).** Three switches
(on, `home_worth.go`) drop the charge for leaving home where nothing at
home helps. What the attack is worth, and what a block costs it, are
priced as before.

- `BorrowedCreaturesAttack`: a creature the bot controls until end of turn
  is no blocker on the opponents' turns and no attacker next turn, and is
  sent when the planner leaves it out. The view has no field for how long
  a control lasts, so it is read off this turn's log: the control entry,
  and the ability label or declared `threatens` of what resolved with it.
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

### An attack meets its blockers in damage-step order (#3615, S75)

`attackValue` priced an attack against each blocker the defender could
put in front of it by asking `kills` both ways, power against toughness
as though both creatures dealt damage at once. Combat damage comes in
two steps (CR 510.4), so a first striker that destroys its blocker
takes nothing back, a double striker deals its power twice (CR
702.4b), and an attacker a first-striking blocker destroys deals
nothing. In the curated-deck logs that read Jegantha (5/5) into
Baneslayer Angel (5/5, first strike) and Adeline (8/5) into Aurelia
(6/4, double strike) as trades; each attacker died and killed nothing.

With `Config.AttackStrikeOrder` (`strike_order.go`) each one-blocker
exchange is read by the block side's own questions, `gangKills` and
`losses`, asked of a group of one. `heuristic-nostrikeorder` turns it
off in the arena; `BaselineConfig` leaves it off.

### A swing wider than the defender's blockers (#6640, S75)

The attack price takes one attacker at a time, and the first attacker at
a seat is priced as if the defender blocked it. So a board of small
creatures sent none: four Goblins, a Beetleback Chief and a Kessig
Flamebreather sat home against a 34-life seat with one untapped 2/4.
The defender can block only as many attackers as it has creatures
(CR 509.1a). With `Config.AttackWide` (on, `attack_wide.go`), in a window
where no one attacker is worth sending, the bot weighs a whole swing at
each seat. The defender blocks as `decideBlock` would, each blocker in
front of the attacker where it gains most while that gain is positive.
The swing is worth what connects, threat-scaled as attack damage is,
less what the blocks kill, plus the blockers that die, less what sending
the swing at once costs the bot's defence until it untaps (the
crack-back [An attacker is charged what it is worth at home](#an-attacker-is-charged-what-it-is-worth-at-home-6608-s75)
prices, for the set). A defender those blocks would leave dead blocks to
live instead, so then only what no set of blocks can stop counts
(`lethalCombat`), and only that is a kill. Members are dropped while
dropping one raises the value, and a swing of two or more worth more than `PassThreshold` is
sent like a race plan, one declaration per window, and finished before
anything else is declared. `BaselineConfig()` turns it off;
`heuristic-nowide` seats today's heuristic without it. The measurement
is in [the measurement](bot-measurements/6640-a-swing-wider-than-the-defenders-blockers.md).

### Hellrider's pings in a swing that does not kill (#6868, S75)

#6955 (`attack_pings.go`, `Config.AttackPings`) counts a "creature_attacks"
row's `DamageDefender` in the kill check, so a swing the pings make lethal
is sent. A swing that kills nobody was still priced on its combat damage
alone: in round 11, A 11007 T7, Hellrider and five Goblins against three
seats with one blocker each priced the wide swing at −0.19 with six pings
not counted, and passed. With `Config.PriceAttackPings` (on,
`attack_ping_price.go`) the pings each new attacker sets off are added to
`wideValue`'s damage and to `attackValue`'s, at the rate and threat scale
of combat damage; no block stops them. `heuristic-nopingprice` turns it
off; `BaselineConfig` leaves it off.

### Trample overflow on the attacking side (#1504)

`lethalPush` and the race's now and next count what a blocked trampler
puts over its blockers. The defender assigns each blocker lethal damage
(its toughness less the damage already on it, or 1 from a deathtouch
source) and the rest goes to the player, exactly as the engine and the
bot's own damage assignment do. So a Bear in front of a 7/7 trampler
still lets 5 through, and a one-Wurm edge is cashed the way a one-Drake
edge is. Before, a chumped Wurm counted as a Wurm that did nothing.

The count is a lower bound, never an overestimate. Which blockers go on
which trampler is a partition problem, so `heuristic/trample.go`
relaxes it to a matching: each trampler has slots, and a blocker in
slot j is credited with no more than it could absorb there. The bound
takes the larger of that relaxation and the plain blocker matching, and
a board with no trampler computes only the matching, so it is unchanged.
A first-strike blocker counts as holding a trampler in full, because it
may kill it before it deals any damage. `TestUnblockedPowerNeverOverestimates`
checks the bound against every possible set of blocks on 3000 random
small boards. On 2936 of them it is exact.

The gate that measures this plays **lockstep** (next section), so a
change to the race term moves the same forty games every time it runs.

## Replaying a heuristic gate seed (#1409)

`TestFourHeuristicBotsPlayToAWinner`, `TestTwoHeuristicBotsPlayToAWinner`
and `TestHeuristicBeatsRandomHeadToHead` run their seats on one
goroutine, in seat order: each seat's ordinary act-loop (the runner's
own `step`, reached through `aiseat.NewStepped` / `Runner.Step` since
#1503 — `lockstep_export_test.go` keeps #1409's names as one-line
delegations), round after round. A seed is then a whole game rather than a deal, and a
red night replays move for move. The soak (`TestRandomBotSoak`) keeps
one goroutine per seat on purpose: it tests concurrent liveness, and the
races lockstep removes are exactly what it exists to find (discussion
#1390). `AISEAT_HEURISTIC_SCHEDULE=concurrent` plays the gate the old
way, for comparing the two.

The arena (`boteval arena`) starts one goroutine per seat by default,
so its `--seed` fixes the deals and the policies' randomness but not the
interleaving. `boteval arena --lockstep` plays the gate's schedule, so a
seed is a whole game there too (#1503; see "Lockstep runs" above).

## Known limitations

Stated plainly, because most of them are design decisions rather than
bugs.

**Play quality is capped by catalog coverage, not by the policy.** At
several thousand catalogued cards, a bot is a competent player of a
deliberately small format. A better model does not move this ceiling;
more cards do. This is the honest expectation to set.

**The heuristic plays most of its deck, but not all of it.** S66 taught
it to price what a card does ([above](#how-the-heuristic-prices-a-card)).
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
([ADR 0136](decisions/0136-planning-the-turns-mana.md),
[#2458](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2458);
`aiseat/heuristic/plan.go`). Everywhere else it prices one move at a
time ([How the heuristic plans a turn](#how-the-heuristic-plans-a-turn)).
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
  does not stop the table ([ADR 0018](decisions/0018-triggers-on-the-stack.md)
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
[above](#the-card-component-of-an-alternative-cost)), and a
graveyard cast whose payoff is not a permanent — Lingering Souls'
two tokens, made by a sorcery's resolution the scorer does not model
— is priced at roughly nothing and taken only when nothing else is
on offer. The move is enumerated either way; what is missing is the
number, not the option.

**No deckbuilding.** A bot never builds, tunes or swaps a deck. In the
lobby, picking one of the curated decks is the whole of the
customisation. The API also takes a pasted decklist instead of a
curated one (`{tier, format, source}`, [above](#under-the-hood)). The
test harness uses that path, and so can anyone trying a list that is
not in the picker. A pasted list is validated exactly like a human
upload, and its uncatalogued cards are listed in the response's
`unimplemented`. It is not covered by the curated decks' build-failing
test, though. The heuristic prices a card the engine does not
implement as a card spent for nothing, with no credit for what it
would have done ([ADR 0037](decisions/0037-unimplemented-card-signal.md)).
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
hidden-information guarantee in [ADR 0033 §3](decisions/0033-ai-bot-seat.md),
enforced by an import test that fails the build over it. The two
requirements are incompatible and the guarantee is the more important
of the pair. What `strong` actually buys is the frontier model on
every surviving window and a wider candidate list.

**No Voltron and no combo deck.** See the deck section above.

**Bots do not concede lightly.** The concede heuristic is deliberately
conservative, on the grounds that a human playing a bot generally
wants the finish.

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
([ADR 0131](decisions/0131-krrik-pay-life-for-black-mana.md)), and for
the two payments that are not casts: a mana ability's own mana cost (the
move carries `phyrexian_life`) and a mana `pay_unless` such as ward
(the "pay" answer carries it). The enumerator offers the fewest symbols
paid with life that make the move payable, after mana. The heuristic
prices a life-paid ward like a Phyrexian cast: declined below the floor
of 10, and below the all-mana answer above it.

**A tax for targeting is a pure price too.** Terror of the Peaks makes
an opponent's spell that targets it cost an additional 3 life
([ADR 0080](decisions/0080-attack-taxes.md)'s 2026-10-15 amendment,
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
0032](decisions/0032-planeswalkers.md)'s amendment of 2026-10-10). A mana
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
0129](decisions/0129-energy-getting-and-paying-it.md) §7, owner decision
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
the loop breaker fires ([ADR 0055](decisions/0055-loop-breaker.md)) the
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
([ADR 0193](decisions/0193-demonstrate-a-loop-record-once-replay-n-times.md),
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
§5](decisions/0055-loop-breaker.md)'s outcome for a bot-only table.

**A real loop stops a bot-only table outright; a batch of triggers
does not.** When a trigger or activation loop's shortcuts run out (the
second ask offers only "stop here"), autopass stays suspended and no
bot seat has a move that keeps the loop going. The room's commit
sequence stops with the notice naming the ability and count still in
the game state. The table does not finish, and it does not spin forever
([ADR 0055](decisions/0055-loop-breaker.md) §5).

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

## Engineering notes

Rules the bot seat code depends on. AGENTS.md §5 summarises them.

- Runs **in process** with the game server — no separate binary, no socket. One goroutine per bot seat, started by `Lobby.Start` and by the lobby's restore path. User-facing guide: [docs/bot.md](bot.md); architecture: [ADR 0033](decisions/0033-ai-bot-seat.md).
- Endpoints: `GET /bot/options`, `POST /games/{id}/seats/bot`, `DELETE /games/{id}/seats/bot/{player_id}` — see [docs/lobby.md](lobby.md).
- **`aiseat.Start` subscribes before it returns (#938).** The room subscription is taken on the CALLER's goroutine, so "Start returned" means "this seat is listening from now on" — the only ordering a caller can establish, since nobody schedules the runner goroutine. Taking it inside the loop left a window in which a commit reached every other seat and not this one; the first step still reads the live game, so no state was lost, but a seat that DECLINES a window parks until the next commit, and a commit that landed in the window is a wake that is never coming. Anything new that starts a runner keeps that property: do not move the `room.Subscribe()` back onto the runner's goroutine.
- **A wait in these tests must poll a MONOTONE predicate (#634).** A bot table moves on a goroutine the test does not schedule — one turn cycle of the two-seat runner fixture is ~95ms — so any condition the table merely passes through can be missed outright by a test goroutine that loses the processor for a cycle, and then either never comes true again (a 30s `waitFor` timeout) or comes true one turn late against the wrong board. `n == 1 land`, `ActiveSeat == 1` and any `== k` on a counter that keeps climbing are all that shape. Wait for a thing that has HAPPENED and stays happened — a `>=` on a monotone counter, a latch, or a tally over the runner's own decision log (`aiseat.Config.Observer`), which is a complete history rather than a sample. `waitFor` / `waitForRunner` / `waitForChan` in `runner_test.go` are the only wait primitives; the budget is a backstop, never an assertion (#848). `waitForChan` is for the handshakes that are a channel rather than a predicate — a policy reporting that it was asked, a blocking call reporting that it returned — and it exists so that a `select` on a channel against a `time.After` never has to be written here again (#1048). `internal/aiseat` now has no `select` on a channel against a `time.After` at all; what is left is two deliberate short sleeps inside negative assertions (`runner_test.go`'s 300ms block grace, `manager_decisionlog_test.go`'s 50ms after `Shutdown`), which a slow machine makes MORE likely to pass (#876).
- **A test starts runners and managers only through `startBot`, `newManager`, `newTierManager` or `startRunner` (#4219).** Each registers a `t.Cleanup` that cancels the runner and waits for `Done`, so no runner outlives its test. `defer cancel()` is not enough: it only asks, and a runner still inside a step reads process-wide hooks such as `game.CatalogTriggers` through the room's view, which races the next test when that one swaps the hook (`installTriggerLoop`, `withCatalogTriggers`). `TestNoTestStartsARunnerItDoesNotStop` fails a raw `aiseat.Start`, `aiseat.NewManager` or `aiseat.NewManagerWithConfig` in a test file.
- **The bot reads one `Spec`-level signal, and only one (#686).** `protocol.CardView.Unimplemented` — `game.Unimplemented(c)`, i.e. `c.NeedsEffect && !IsAutoCard(CatalogKey(c))`, the same bit behind the deck-upload summary and the stack overlay's `manual` chip — is what tells an `assisted` / `strong` seat that a spell it just cast resolved into silence and is a candidate for ADR 0033 §8 improvisation (`aiseat/model/improvise.go`). Two consequences for anyone changing coverage: a card that stops being flagged stops being improvised, silently; and the bit reaches the bot through the WIRE VIEW, not through the catalog, so `aiseat/` still imports nothing from `internal/game` (`heuristic/imports_test.go` enforces it). Nothing else in `aiseat/` reads a catalog signal at all — the whole point of ADR 0033 §3 is that a policy sees a filtered view and a move list.
- **Pacing is per-decision, not per-seat (ADR 0075 §2.2, sub-PR 6).** `aiseat.Config`'s base pacing is still `MinThink` 700ms, `MaxThink` 2s (5s for `strong`, which `CMDCTRL_BOT_MAX_THINK` can widen for the model tiers) — but that is only the floor now. When `Config.FollowTablePace` is set (true for every production Config: `DefaultConfig`, `ConfigFor`, every tier's `RunnerConfig`), the runner re-reads `g.Settings.BotPace` — a `game.TableSettings` field a host can change mid-game — through `TableSettingsSnapshot()` before EVERY decision and remaps `MinThink`/`MaxThink` to that preset (`fast` 0/2s, `normal` 700ms/2s, `slow` 2s/8s), so a pace change is live on a bot's very next move with no seat restart. `MaxThink` is always the larger of the preset and the Config's own value, so `strong`'s longer deadline is never shortened by a `fast` table. `FollowTablePace` defaults to **off**, which is what keeps a hand-built `Config` — the zero value tests and `NewManagerWithConfig` use to strip `MinThink` to 0 for a fast whole-game test — in charge of its own numbers regardless of what `BotPace` the game carries. Each preset also carries a `StackHold` ([ADR 0119](decisions/0119-a-stack-you-can-follow.md) §2: `fast` 0, `normal` 2s, `slow` 3s): a pass on another seat's top stack item waits until that item has been on the stack that long, measured from the commit at which the runner first saw it. It overlaps `MinThink`, re-reads the stack every 100ms, and re-enumerates if the top item changes (the window is reported as `ForcedStackChanged`). With `FollowTablePace` off, or on a stepped runner, there is no stack hold.
- **The arena lives OUTSIDE `aiseat/`**, at `server/internal/botarena/`, and that is not a style choice: `heuristic/imports_test.go` bans `internal/game` from every subpackage of `aiseat/` — including their `_test.go` files, over Imports, TestImports *and* XTestImports — because a **policy** holding authoritative state could read an opponent's hand. An arena has to hold the `*game.Game` and the `*ws.Room`, so it sits above the ban and hands each policy nothing but the filtered `aiseat.Input` a runner would. `botarena.BattleDeck` is the whole-game tests' deck moved here verbatim; the copy in `heuristic_game_test.go` stays where it is, because those tests may not import this package.


## A card chumps when the next swing kills either way (#6791, S75)

Owner decision, 2026-12-22. `Config.BlockNextAttack` lets spare tokens
chump when the next attack would kill; a creature card stayed home. With
`Config.BlockDeadEitherWay` (`block_next_attack.go`) a card chumps too when
the last opponent's next swing kills whether it chumps now or not: the card
is then worth nothing and the life is the resource. Only with one opponent
left, since with more the next swing may go elsewhere. `BaselineConfig()`
turns it off; `heuristic-lostkeepscards` seats today's heuristic without it.

**A body that can't block a flier does not stop one (#6791).** The count
above lets each of the bot's creatures stop any one attacker, so eight
Squirrels "held" a swing of fliers and the only flier stayed home. With
`Config.BlockEvasiveSwing` (`block_evasive_swing.go`) a creature card also
chumps when, kept home, it would not save the bot: the last opponent's next
swing, with each of the bot's creatures stopping only what it can block,
kills at the life this combat leaves. A creature the bot's own next attack
needs for the kill stays home. It does nothing with `BlockDeadEitherWay`
off. `BaselineConfig()` turns it off;
`heuristic-without:BlockEvasiveSwing` seats today's heuristic without it.

**A spare token chumps a three-hit clock (#6791).** Above `BlockChumpLife`
and outside the next attack, saved damage is priced at `Weights.Life`, 0.12
a point, so nine damage was worth less than a 1/2 Plant. With
`Config.BlockSpareToken` (`block_spare_token.go`) a block by creature tokens
prices the damage it saves at half `DesperateDamage` a point when that
attacker's hit alone kills in three, by life or by commander damage, the bot
keeps another free token able to block it for each attacker, and the bot's
next attack does not need the token for the kill. `BaselineConfig()` turns
it off; `heuristic-without:BlockSpareToken` seats today's heuristic without
it.

## A block counts what the combat's deaths cost (#6791, S75)

`Config.BlockDeathTriggers` (`block_death_triggers.go`) reads the opposing
`death_payoff` rows before a block calls a combat survivable. Each creature
that dies with the blocks as they stand takes the row's drain (Zulaport
Cutthroat), feeds its life gain into that seat's `fires: life_gain` drains
(Marauding Blight-Priest), and, when it dies in the first-strike step, puts
the row's counters on the attackers still to hit (Cordial Vampire). A
chump's own death is taken off the damage it saves, so the bot chumps a
regular attacker before a first striker that would grow the rest. The
survivable-set search reads the same loss. When finishing would kill, a
block that saves damage is still made. A row that `fires` on
`opponent_creature_dies` counts too (#7692), for the creatures its controller
doesn't control: Sangromancer's 3 life for each chump, which costs the bot
something only beside a `life_gain` drain of the same seat. No judged position
shows it, and no measured game was looked at for it; the unit tests in
`block_opposing_deaths_test.go` are the evidence. A drain of the dead
creature's own controller (Massacre Wurm, Archfiend of the Dross) has no
declared amount yet and is not counted. `BaselineConfig()` turns it off;
`heuristic-deathtriggerblind` seats today's heuristic without it.

## A card that must chump next turn chumps now (#6791, S75)

With `Config.BlockChumpNow` (`block_next_attack.go`) and one opponent left,
a creature card chumps now when, kept home, it would face a swing that
leaves the bot at `BlockChumpLife` or less, and chumping now leaves more
life after both combats. At 40 against 27, Thieving Skydiver stops The
Ur-Dragon's 10 now rather than a 4/4 next turn
(`judged-ff7f3bc2-1933-s3`). A commander, and a creature the bot's own next
attack needs for the kill, stay home. `BaselineConfig()` turns it off;
`heuristic-chumpnextturn` seats today's heuristic without it.

## A put that draws when declined (#6764, S75)

"You may put a land card from your hand onto the battlefield. If you don't,
draw a card" (Hakbal of the Surging Soul, and Kynaios and Tiro of Meletis'
offer to an opponent) was answered as if "no" gave nothing, so the bot put
its ninth land instead of drawing. The prompt now carries `decline_draws`,
and `Config.PriceDeclineDraws` (`puts.go`) adds the draw to choosing
nothing: a card each at `Weights.Hand`, less an opponent's draw punishers,
refused when it would be the bot's life or its library can't cover it. A
land that a card in hand still needs (`rampFor`) is put as before. `BaselineConfig()`
turns it off; `heuristic-declinedrawsfree` seats today's heuristic without it.

Which land it is counts too. With `Config.PutSeesLandSubtype`
(`put_landfall.go`) a landfall row that pays only for a land subtype pays in
full for a land with it and nothing for one without, where every land offered
used to earn the row's average over the bot's lands. Hazezon, Shaper of Sand
now declares its two Sand Warriors for a Desert, so beside it a Desert is put
and a Mountain is kept for the card. `BaselineConfig()` turns it off;
`heuristic-putlandshare` seats today's heuristic without it.

## The next draw is a land drop, not a card the bot can't cast (#6764, S75)

Ordering its own library's top (Brainstorm's put-back, Ponder), the bot put
the better card first whether or not it could cast it. With
`Config.LandOnTopOfUncastable` (`top_order.go`) a top card whose mana value is
more than the bot's mana sources is worth nothing there when a land lies under
it and the hand holds no other land, so the land is drawn first.
`DrawFitsMana` (#7331) already prices a card three or more mana out of reach
as a late land; this rule adds the cards one or two short.
`BaselineConfig()` turns it off; `heuristic-topuncastable` seats today's
heuristic without it.

## A planeswalker's cast counts the removal it lands with (#6715, S75)

Owner decision, 2026-12-22 (ADR 0126's amendment of that date). A walker's
cast was its body, its kind and its starting loyalty, so at 9 life facing a
25/23 Ugin was cast over Vraska, Betrayal's Sting, whose −2 takes the
creature. The server now lists `landing_abilities` on a castable walker, and
`Config.PriceLandingAbility` (`landing_ability.go`) adds the best of them:
the opposing target's removal price, as for a removal spell, less the
loyalty spent. A bounce and a steal are not counted.
`BaselineConfig()` turns it off; `heuristic-walkerlandsflat` seats today's
heuristic without it.

A removal that hangs on a sacrifice has no targets of its own to list
(Grist, the Hunger Tide's −2, "you may sacrifice a creature. When you do,
destroy target creature or planeswalker"). `Config.PriceLandingSacrifice`
(`landing_sacrifice.go`, #7652) reads the row's declared `sacrifice_payoff`
on the card and prices it as the activation is once the walker is out: the
best creature to give up, the payoff less its cost, less the loyalty spent.
The larger of the two is added. `BaselineConfig()` turns it off.

Since 2026-12-24 (#7633) `Config.PriceLandingSweep` (`landing_sweep.go`) also
counts a sweep the walker survives (Elspeth, Sun's Champion's −3), priced as on
a spell. The better of the sweep and the targeted removal counts, not both.
`heuristic-without:PriceLandingSweep` seats today's heuristic without it.

## Casualty's copy (#7719, S75)

Casualty copies the spell when it is cast, and the copy may take new
targets (CR 702.153a). The cast price counted the creature the cost
sacrifices and nothing the copy does, so a casualty Go for the Throat
(granted by Silverquill, the Disputant) priced as one removal spell less
the Elves, and the hold kept it with Questing Beast, Titania and Goreclaw
at the last opponent (`judged-15cb6502-1068-s3`).

With `Config.PriceCasualtyCopy` (on; `casualty_copy.go`; off is the arena's
`heuristic-casualtynocopy`), a targeted instant or sorcery with one pick
that pays a cost keyed `casualty` adds the price of the same spell at the
best other of its legal targets: not the cast's own pick and not a
creature the cost sacrifices, priced by the harm function the cast's pick
reads. A copy with no pick worth anything adds nothing, since it may keep
the old target. On that board the casualty cast at the Beast prices
+23.99 against the plain cast's +15.60. The position stays a known miss:
#6903's fetch before the casts cracks Verdant Catacombs first, because its
Swamp makes Mortify castable, and the casualty cast follows a window
later.

## A commander's clock, short of lethal (#6719, S75)

Owner decision, 2026-12-22. #2679's cap prices an opposing commander's
removal at its tax and one turn of its body, because it comes back, and
#6660 lifted the cap only when the next hit was the bot's 21st point (CR
903.10a). With `Config.PriceCommanderClock` (`commander_clock.go`) the part
of the price above the cap counts in the share 1/N, N being the hits left:
half at two, a third at three, nothing beyond, and nothing until the
commander has hit the bot once. An attachment on a clocked commander with
shroud or hexproof adds a quarter of the commander's value to its own
removal price. `BaselineConfig()` turns it off; `heuristic-clockflat` seats
today's heuristic without it.

## A token maker that kills next turn (#6719, S75)

At 6 life, Krenko beside Purphoros and Witty Roastmaster is four Goblins and
12 damage next turn, and Krenko was priced as a 3/3. With
`Config.PriceLethalTokenEngine` (`token_engine_lethal.go`) an opposing
permanent whose `{T}` row, with no other cost, makes enough creature tokens
for its controller's declared `creature_enter_payoff` damage to reach the
bot's life is priced at 1.5 times `LethalClockFloor` or more, and instant
removal at it is not held. `BaselineConfig()` turns it off;
`heuristic-tokenengineflat` seats today's heuristic without it.

## A draw punisher that kills next turn (#7633, S75)

At 4 life, with four cards to draw before its next main phase, the bot aimed
removal at a Bird token and left Scrawling Crawler, which costs it 1 life a
card. `PriceDrawPunishers` charges only the draws the bot chooses. With
`Config.PriceLethalDrawPunisher` (`draw_punisher_lethal.go`) an opposing
permanent with a declared `drawer_loses_life` is priced by how many turns of
the library clock (`library_clock.go`, rounded up) take the bot's life through
all such permanents its opponents control. At one turn it has the floor of a
token engine that kills next turn, 1.5 times `LethalClockFloor`, and instant
removal at it is not held. At two or three turns the floor counts in the share
1/N. `BaselineConfig()` turns it off;
`heuristic-without:PriceLethalDrawPunisher` seats today's heuristic without
it.

## What kills the bot as the stack resolves (#6767, S75)

At 1 life, with its own Bojuka Bog trigger on the stack at a graveyard that
held a Bloodghast, the bot cast Utter End at a Sol Ring, and Syr Konrad's
"a creature card leaves your graveyard" was about to kill it. With
`Config.AnswerGraveyardKill` (`stack_graveyard_kill.go`) an opposing
permanent whose declared `graveyard_leave_payoff` reaches the bot's life when
a row on the stack (`exiles_target_graveyard`) empties its controller's
graveyard is priced as a lethal token maker is, and no hold sets aside an
answer to it. A graveyard exiled by a spell, one card picked out of a
graveyard, and deaths on the stack are not read. A kill of a payoff that
fires on "another creature" is no longer charged that payoff's own drain
(`DrainOthersOnly`, #6918), which refused Mortify at Konrad at 1 life.
With `Config.ExilesSetOffNoDeaths` (`kill_drains.go`) nor is a spell declared
`removes_by_exile`: an exiled creature does not die. That refusal is what
misplayed the frozen position; the first switch matters when a bigger
creature elsewhere outbids Konrad, or a hold would wait. A modal spell's exile
bullet and an ability's exile are still charged. `BaselineConfig()` turns
both off.

## Which land Copy Land copies (#7260, S75)

A `copy_target` pick priced every untapped land alike, so Copy Land copied
the first one offered: a fifth Forest over the blue source the hand needed.
With `Config.PriceCopiedLand` (`copy_land.go`) a prompt that offers only
lands prices each as the bot's own: one mana source, one more for each mana
past the first it makes, `searchColorFit` for its colours, and a fifth of the
board price of its ability rows, leaving out the drawbacks ("Enters tapped.",
City of Brass's damage). A Tron piece counts what it would make beside the
bot's own pieces and what it adds to them, read from its mana row's label and
the bot's land types. A bounce land's second mana is not counted, since it
costs a land drop. A prompt that offers other permanents too keeps
the old price. `BaselineConfig()` turns it off;
`heuristic-copylandflat` seats today's heuristic without it.

## A chump gives way to a trade the life does not need (#7502, S75)

At 5 life a block that saves 5 is priced on the steep end of the life curve
plus `DesperateDamage`, so a creature chumped a 5/5 though another attacker
offered an even trade and the combat left the bot alive either way. With
`Config.BlockCalmTrade` (`block_calm_trade.go`), when the bot lives
through this combat without blocking, a chump that kills nothing is dropped under the same creature's kill of
another attacker if three things hold: the trade is worth more on the life
curve without the desperate rate, the bot still survives the attacking
player's next swing after the trade, and no other opponent's swing kills it
only after the trade. `BaselineConfig()` turns it off;
`heuristic-chumpovertrade` seats today's heuristic without it.

## A block does not misread the bodies in it (#7637, S75)

Three things the block price got wrong about a card, each behind its own
switch. `BaselineConfig()` turns all three off, and `heuristic-without:<Switch>`
seats today's heuristic without one.

- **A spent enters trigger** (`Config.BlockDropsSpentEnters`,
  `block_spent_enters.go`). "When this creature enters" has fired by the time
  the creature is in combat, but Gray Merchant's drain still added a row's worth
  to what losing or killing it was worth. The row now carries `enters`
  (`ability_rows[i].enters`), and both sides of a block leave it out, with
  any other row marked `spent` (#7619).
- **Next turn's token burn** (`Config.BlockCountsEnterBurn`,
  `block_enter_burn.go`). Life the opponents' free token makers burn away next
  turn through creature-enter damage (Krenko, Mob Boss beside Purphoros) is
  counted when a block asks whether the life it saves is needed. The saved
  damage takes the desperate price when the burn kills the bot without the
  block and not with it, or, against a last opponent, when the burn and that
  player's next swing kill the bot without the block. A maker that costs mana
  is not counted.
- **A kill that comes back** (`Config.BlockKillReturns`, `block_returns.go`).
  Killing Bloodghast is not a card: a land drop returns it. Its trigger declares
  `returns_source: battlefield`, and the kill of such an attacker is worth
  nothing. A block that keeps its blocker is still made for the damage. A card
  whose return waits for more (Vengevine, Nether Spirit) declares nothing.

## A sacrifice keeps the creature that gives the others a keyword (#7498, S75)

Told to sacrifice a creature, the bot gave up Ainok Bond-Kin over a vanilla
2/2, and its 6/11 Treebeard lost first strike. With
`Config.SacrificeKeepsGrants` (`sacrifice_grant.go`) giving up the bot's own
permanent costs what each creature that stays is worth less without the
keywords it gives, read from the view's `keyword_grants`
([ADR 0242](decisions/0242-what-a-lords-anthem-reaches.md), amended), unless
another permanent that stays gives the same one. An edict asked as a
`choose_cards` prompt charges the permanent's anthems too, which #7401 counted
on a `sacrifice_choice` only. `BaselineConfig()` turns it off;
`heuristic-sacgrantblind` seats today's heuristic without it.

## An attacker's own trigger clears blockers (#7499, S75)

Scalding Salamander's attack trigger deals 1 damage to each creature without
flying the defending player controls, before blocks. The attack price read the
blockers as they stood. With `Config.AttackCountsOwnSweep`
(`attack_sweep.go`) the creatures the attackers' declared sweeps kill at a
seat (a `self_attacks` row whose sweep has `defending_player`, less
`spares_keyword`) do not block, and the ones the new attackers kill are worth
what a blocker that dies is worth. The one-attacker price and the wide swing
read it; the lethal push does not. `BaselineConfig()` turns it off;
`heuristic-attackersweepblind` seats today's heuristic without it.

## An attack trigger's pump and seat (#7638, S75)

The price of an attack read every creature as it stood; only the kill checks
counted the bot's own attack-trigger pumps. With `Config.AttackPricesOwnPumps`
(`attack_own_pump.go`) the one-attacker price and the wide swing read the
attackers as a declared `self_attacks` team pump leaves them, and damage it
adds to an attacker already declared counts when nothing there can block it. A
race or attrition plan still counts no pump, but once its swing is declared, a
pumping attacker it left home joins when that is worth sending, no block kills
it, and the bot's life covers the crack-back. A pump that lasts (Edgar Markov's
counters) is worth no more than one that doesn't: the row doesn't say.

With `Config.SweepPicksSeat` (`attack_sweep_seat.go`) a member of a wide swing
under way leaves it for a seat where its own trigger kills something, when that
one attack beats the whole swing. `BaselineConfig()` turns both off;
`heuristic-without:AttackPricesOwnPumps+SweepPicksSeat` seats today's heuristic
without them.

## An attack trigger with a condition or a counted amount (#7638, S75)

`Config.AttackRowConditions` (`attack_row_conditions.go`) reads the bot's
"whenever you attack a player" rows (`fires: you_attack_player`) and the power
an attacker needs to fire a row (`attacker_min_power`). The attacker that is the
first to meet the condition is paid for one firing, so Bitter Work's card goes
to the first 4-power creature at each player, and an attack at a planeswalker
earns none. The permanent's cast, and an opponent's removal, price such a row as
a `you_attack` row, once a combat, when its controller has a creature that meets
the condition. Its draws count toward decking (`attack_deck_out.go`). The wide
swing, the race and the attrition plan don't count these rows.

`Config.AttackCountedDamage` (`attack_counted_damage.go`) reads the damage an
attacker's own trigger deals to each opponent when its power
(`damage_each_opponent_power`: Giggling Skitterspike) or a count of permanents
(`damage_each_opponent_per_type`: Dáin of the Ancient Halls) sets it: in the
one-attacker price and in the kill checks. Skitterspike's row says only that it
fires on its attack; nothing reads its block or becomes-target firings.
`BaselineConfig()` turns both off;
`heuristic-without:AttackRowConditions+AttackCountedDamage` seats today's
heuristic without them.

## A trigger's pick by what the trigger does (#6719, S75)

`Config.PickByOutcome` (on, `pick_by_outcome.go`) prices a target prompt of the
bot's own trigger by its effect where the creature's size alone was read. A pick at
the generic target price, which reads it as removed, is also worth
`LethalBonus` when this turn's all-in swing (`lethalPushAs`) kills its
controller only without it. "Deals damage equal to its power" (Pyrogoyf,
Warstorm Surge) is declared as `TargetPurpose.DamageIsEnteredPower` (wire
`damage_is_entered_power`) and priced as that much damage, read as the least
power among the creatures that entered this turn; a commander it kills counts
at its recast cost, as in a combat damage division. A -1/-1 counter on a
creature the bot goaded takes only toughness, since that creature attacks
somebody else (CR 701.15b). `Config.PriceLandAuras` (on) prices an Aura on its
controller's own land (Tarmogoyf Nest) as an enchantment when it is a removal
target, not at `AttachedAura`: the land's own price does not show what the Aura
adds. `Config.HoldThroughEquip` (on) keeps held removal held through an
opponent's Equip at its pick, unless the Equipment shields the creature or has
a triggered ability and the removal does not exile (Skullclamp).
`heuristic-without:<Switch>` turns each off. Measured in
[the measurement](bot-measurements/6719-picks-by-outcome.md).

## A trigger's target at low life (#7500, S75)

At 2 life with no fliers, the bot's tap-and-stun trigger went to Vein Ripper,
the biggest body. Paying its ward (sacrifice a creature) set off its own drain
for 2, and the next opponent's 3/4 flier was the attack to stop. With
`Config.LowLifePicks` (`low_life_picks.go`), at `Weights.DangerLife` or less,
a target of the bot's own trigger whose ward is paid by sacrificing a creature
costs the life the opponents' declared "a creature dies" drains then take, and
`LethalBonus` when that is all the bot has. A trigger that stuns or destroys
gains `LethalBonus` at a creature without which the first lethal attack to
come, in turn order, no longer kills. `BaselineConfig()` turns it off;
`heuristic-lowlifepickblind` seats today's heuristic without it.

## A suspend waits for the rock it can't be paid beside (#7483, S75)

A suspend, foretell or plot is priced at a flat `SpecialActionValue` (+1.00),
meant for mana the seat has nothing better to do with. An early mana rock's
ramp premium can be below that: with two lands, mkc-revenant-recon suspended
Watcher of Hours for {1}{U} over Arcane Signet (+0.80) on round 2. With
`Config.SpecialYieldsToRamp` (`special_yield.go`), in the bot's own main
phase, a suspend, foretell or plot that costs mana is priced just below the
best mana-source cast on offer (a cast with a ramp premium) that clears the
window's bar, when the open mana cannot pay for both. The rock goes first,
and the action is offered again afterwards. When both fit, nothing changes.
`BaselineConfig()` turns it off; `heuristic-specialoverramp` seats today's
heuristic without it.

## What a creature cast does besides its body (#7653, S75)

A creature cast was priced by its card's size, keywords and declared enters
purpose, so of two creatures the bot took the better body. Five switches price
what five judged positions missed. `BaselineConfig()` turns each off, and
`heuristic-without:<Switch>` seats today's heuristic without it.

- `Config.PriceEnterEdicts` (`enter_edict.go`): an enters trigger that makes
  each player or each opponent sacrifice a creature (Merciless Executioner) is
  worth each opponent's cheapest creature that qualifies, less the bot's own
  cheapest when it sacrifices too. It is read off the row's label.
- `Config.PriceCountedBodies` (`cast_size.go`): a creature whose size is a
  count is cast at that count. It reads `size_counts` and the Tarmogoyf
  family's card types in all graveyards. Off the battlefield the view gives
  such a card no size. Pyrogoyf's damage as it enters is still not priced: the
  view does not say when its row fires.
- `Config.PriceOffspring` (`offspring.go`): a paid offspring cost is worth its
  1/1 copy and the copy's own enters effect. A legendary copy keeps only that
  effect. The turn plan still counts only the unpaid cast, so a second spell
  worth more than the copy gets the mana.
- `Config.ExtraBodiesBlock` (`extra_blockers.go`): at `Weights.DangerLife` or
  less, each copy or declared token a creature cast brings adds the crack-back
  it stops, 3.00 at most.
- `Config.PriceAttackDoubling` (`attack_doubling.go`): Kalonian Hydra's attack
  trigger is worth half of one doubling of the counters it enters with and
  those on the bot's creatures.

## What the bot's own triggers and repeatable rows are worth (#7656, S75)

Two switches, both off in `BaselineConfig()`; `heuristic-without:<Switch>`
seats today's heuristic without one.

- `Config.DeclinePutForSpareDrop` (`put_spare_drop.go`). "You may put a land.
  If you don't, draw a card" (Hakbal) is declined for the card while this
  turn's land drops still play every land in hand.
- `Config.TokenRowsPayLife` (`token_row_life.go`). A row that declares
  `makes_blocker` says what its life buys, so the life is a cost and not the
  `LifePayoff` proxy, as #7117 has it for a declared draw. Trading Post's Goat
  had outbid cracking a Blood by the 0.35 its 1 life was credited.

Yuma, Proud Protector's land sacrifice (`judged-d5120688-2031-s0`) is still a
miss: the view gives its token trigger's effect but not that a Desert sets it
off, and no purpose field says so.

## "Can't be blocked by creatures with power 2 or less" (#7550, S75)

`couldBlock` let any untapped creature block Questing Beast, so a swing at a
6-life seat whose creatures all had power 2 or less was priced as chumped by a
1/1 Human. With `Config.ReadBlockerBars` (`blocker_bars.go`) it reads the
view's `cant_be_blocked_by` ([ADR 0045](decisions/0045-combat-restrictions.md),
amendment of 2026-12-23) and leaves the barred creatures out: a power at most
or at least a number, or greater or less than the attacker's own. Every attack
price, the wide swing, the kill checks and the crack-back read it. A rule about
a colour, a creature type or artifacts is not on the wire yet and is still
missed. `BaselineConfig()` turns it off; `heuristic-blockbarsblind` seats
today's heuristic without it.

## Combat damage a prevention stops (#7610, S75)

The bot blocked Regal Behemoth with a 4/4 Beast and scored a kill, though
Temple Altisaur prevents all but 1 of the damage dealt to another Dinosaur. With
`Config.CombatReadsPrevention` (`damage_limit.go`) it reads the view's
`combat_damage_limit`, the most combat damage one source can deal the creature,
wherever combat asks who dies: attacks and blocks, on either side. The server
fills it from the standing preventions on the battlefield
(`ReplacementEffect.DamageLeft`). A prevention that reads the source (Uncle
Istvan) sends no limit and is still missed. `BaselineConfig()` turns it off.

## A copy payment with nothing worth copying (#7532, S75)

Aurora Shifter's "you may pay {E}{E}. When you do, this creature becomes a copy
of another target creature you control" asks for the payment before the
reflexive trigger's target. The bot paid whatever it could copy. In judged48
(seeds 7585104 and 7585105) Satya, Aetherflux Genius, its legendary commander,
was the only other creature, so the Shifter became a second Satya and the
legend rule (CR 704.5j) took one. In the second game the Shifter was already
a copy of Aetherstorm Roc. With `Config.CopyPaymentReadsTargets`
(`become_copy_payment.go`), a may-pay of the bot's own whose question reads
"to copy another creature you control" is declined when no other creature it
controls makes a better body than the source has now. A candidate is priced as
#7315's pick prices it (`copyBody`), and a legendary one, or one that copies as
a 0/0, counts as nothing. `BaselineConfig()` turns it off;
`heuristic-copypaysblind` seats today's heuristic without it.

## A ward listed as a bare keyword, and a suspect at a suspected creature (#7534, S75)

#6896's `PriceUnpaidWard` drops a trigger's pick at a ward the bot can't pay,
and #7275's `ward_cast.go` does the same for a cast. In a game view, though, a
warded permanent's `Abilities` carries the bare keyword `ward` and its cost is
on the "Ward {N}" row. `wardCost` stopped at the keyword with an empty cost,
which reads as payable. In judged48 (seed 7585302) Nelly Borca's suspect went
at Octavia, Living Thesis (ward {8}) with every land tapped, and the ward
countered it. With `Config.WardCostReadsRow` (`ward_targets.go`), a bare
keyword does not end the search and the cost comes from the row.

The same window's next pick was an Ape that was already suspected. A suspected
permanent can't become suspected again (CR 701.60d), and Nelly's "goad all
suspected creatures" goads it whatever she picks. With
`Config.SuspectSkipsSuspected`, a suspect pick at an opposing creature that is
already suspected is worth nothing. `BaselineConfig()` turns both off;
`heuristic-wardkeywordonly` and `heuristic-resuspects` seat today's heuristic
without each.

## An earthbent land that dies in a block comes back (#7724, S75)

Earthbend makes a land a 0/0 creature with +1/+1 counters, and when it dies or
is exiled it returns to the battlefield tapped. The return was on the wire only
as a delayed trigger's label, so a block charged an earthbent land as a card
lost. In `judged-2b0cd995-1635-s1` the bot at 12 chumped Teysa Karlov with
Delighted Halfling, not with its earthbent Smoldering Marsh, whose return
triggers Bristly Bill and Druid Class. The server now marks the return
(`delayed_triggers[].returns`, `"battlefield_tapped"`, [protocol.md](protocol.md)),
and both landfall rows declare what they pay (Bill's new
`landfall_payoff.target_counters` 1, Druid Class's `life_gain` 1). With
`Config.BlockEarthbendReturns` (`block_earthbend.go`), a blocker the bot owns that
such a return names is charged its body less what one land entering pays through
the bot's landfall rows, never its worth as a card, and it is not a card traded
(`cardTradeCost`). A landfall row's `target_counters` is priced as counters on
its source are. The window's frozen view predates the fields, so it stays a
known miss; `TestEarthbentBlockerOnItsWindow` stamps them and passes.
`BaselineConfig()` turns it off, `heuristic-without:BlockEarthbendReturns` in the
arena. [Measurement](bot-measurements/7724-earthbent-blockers.md).

## Equipment and buff Auras on a creature that leaves this turn (#7865, S75)

After combat the bot paid three equips to move Basilisk Collar, Skullclamp and
Swiftfoot Boots onto Echoing Assault's token copy, which that card's own delayed
trigger sacrificed at the end step. The view said so only in the trigger's
label. The server now sends `delayed_triggers[].removes` (`how` and `cards`,
[protocol.md](protocol.md)) for a trigger that sacrifices, exiles or returns to
hand the permanents it names. The fact is declared beside the trigger body's
registration (`BodyRef.Removes`, `game/delayed_removal.go`), so nothing is added
to a restore point. A blink's return declares nothing: its card is in exile, and
nothing leaves when it fires.

With `Config.PriceLeavingHosts` (`host_leaves.go`), such a host is worth this
turn's attack and nothing after it. An equip or a buff Aura that no attack this
turn can use is declined. One that helps an attack still to come keeps its
price, and the Aura is priced by that attack alone. Skullclamp keeps its price
on a creature that will be sacrificed, since it draws, and so does an Aura with
a trigger of its own (Rancor). `BaselineConfig()` turns it off,
`heuristic-without:PriceLeavingHosts` in the arena.
[Measurement](bot-measurements/7865-hosts-that-leave.md).

## A face-down cast keeps the turned-face-up trigger (#7585, S75)

A card cast face up never triggers its own "when this is turned face up"
(CR 708.8), but the face-up and the morph cast had one price, so the
cheaper, listed first, won: with three lands open, Ainok Survivalist went
face up for {1}{G} with Mind Stone and Wizard Class there for its trigger to
destroy. The server now lists on a face-down offer what that trigger could
target now (`turned_up_targets`, [protocol.md](protocol.md)). With
`Config.FaceDownKeepsFlip` (`face_down_flip.go`), a face-down cast whose list
names only opponents' permanents is worth 0.3 more. That beats the face-up
cast of the same card and little else, so the turn plan still spends the
mana on something better. A list that names one of the bot's own permanents
earns nothing, because the trigger may be a pump, so Skinthinner beside the
bot's own nonblack creature prices as before. `BaselineConfig()` turns it
off, `heuristic-without:FaceDownKeepsFlip` in the arena.
[Measurement](bot-measurements/7585-a-face-down-cast-keeps-its-flip.md).

## Counters a face-down card turns up with, and marks that remove nothing (#7635, S75)

A face-down cast is priced as the card it is, on the reading that it will be
turned up. Hooded Hydra is a printed 0/0 that turns up with five +1/+1
counters, so its face-down cast was worth less than a vanilla creature's. The
server now sends those counters in `turned_face_up.entry_counters`, read off the
catalog's own replacement, and the offer's `turn_up_cost`. With
`Config.PriceTurnedUpCounters` (`face_down_counters.go`), the body counts them
when the bot's mana sources and at most two lands in hand reach that cost, and is
a 2/2 otherwise. Colours are not checked, and a card that turns creatures up for
free (Kaust, Eyes of the Glade) is not read.

A pick of an opponent's permanent that declares nothing is priced as removal.
Bounty Board's bounty counter removes nothing, and the bot paid its last two
mana for one over a creature. Rows that only put such a counter on a creature now
declare a `lasting` direction. With `Config.PriceLastingMarks`
(`lasting_marks.go`), a harm at an opponent's permanent is worth a little
(`OwnPermanentTarget`), a harm at the bot's own or a benefit at an opponent's
costs that, and a benefit at the bot's own keeps its price. `BaselineConfig()`
turns both off, `heuristic-without:PriceTurnedUpCounters` and
`heuristic-without:PriceLastingMarks` in the arena.
[Measurement](bot-measurements/7635-turned-up-counters-and-marks.md).
## A turned-face-up regrowth or token maker is priced (#7975, S75)

The `turn_face_up` special action is priced at the flat
`SpecialActionValue` plus what the card declares in `Purpose.FaceUp`
(`turned_face_up` on the wire), and only Unstable Hulk declared one. In
data74 a face-down Den Protector was offered its megamorph flip in 42
windows and taken in none (+1.10, "nothing worth doing"). One of those
windows was its own end step with eight untapped lands and fourteen cards in
the graveyard (seed 7407301, turn 7). Den Protector now declares its return
as `FaceUp`'s `GraveyardReturn` of any card to hand. That is the new kind
`card`, accepted only in that slot, and the face-up slot is the one
fireless place a `GraveyardReturn` may sit. Thelonite Hermit declares its
four 2/2 Saprolings as creature tokens, which the face-up price already read.
With `Config.PriceFaceUpReturns` (`face_up_return.go`) the flip is credited
with the cards of the declared kind the bot's graveyard holds, up to the
count, at `Weights.Hand` each (`graveyardReturnValue`, as for a Class
level). An empty graveyard adds nothing. `BaselineConfig()` turns it off,
and `heuristic-without:PriceFaceUpReturns` does the same in the arena.
The bigger face-up body of a manifested card (Curator Beastie's 6/6 under a
2/2) is still unpriced. The controller's view carries no face-up
characteristics, which #7975 leaves open.
[Measurement](bot-measurements/7975-a-turned-face-up-regrowth.md).

## Exhume by the creatures it returns (#7579, S75)

Exhume names no target, so nothing said it reanimates and it was priced by
its mana value: held with a big creature of the bot's to return, and left in
the graveyard by a return to hand. Exhume and Crypt Champion now declare
`each_player_reanimates` (Crypt Champion with a mana value limit of 3). With
`Config.PriceEachPlayerReanimation` (`each_reanimates.go`) the return is the
change in `ScoreEval` with each seat's best creature card back on its board,
and a pick that returns one of the bot's graveyard cards to its hand prices
Exhume by the same. `BaselineConfig()` turns it off;
`heuristic-without:PriceEachPlayerReanimation` seats today's heuristic
without it. A targeted reanimation spell (Zombify) in the graveyard is still
priced by its mana value there.

## No mana to return a card castable from the graveyard (#7579, S75)

Phyrexian Reclamation paid {1}{B} and 2 life to return a creature Muldrotha
already let the bot cast from the graveyard. Its row now declares `to_hand`,
and with `Config.ReturnRowSkipsCastable` (`castable_return_row.go`) an
activation that does nothing else ranks below the pass when every pick is
castable from the graveyard now (`castable_here`, or an alternative cost on
offer). Outside the bot's turn Muldrotha's permission is shut, so the view
does not say so and the row keeps its price. `BaselineConfig()` turns it off;
`heuristic-without:ReturnRowSkipsCastable` seats today's heuristic without it.

## A free counter goes where it does the most (#7618, S75)

Agitator Ant's two counters went on the first creature listed, a 1/1 Squirrel
over Mycoloth. Fight Rigging's went on the first too, because the "fight" in its
name read as removal. Any other trigger's counter went on the biggest body,
whatever its abilities did with counters. `Config.PriceCounterHosts`
(`counter_hosts.go`) prices each of the bot's creatures by what the counters add:

- the lasting growth, as `attach_host.go` prices an attachment's pump: power
  counts half on a creature blockers can stop and a quarter more on the commander,
  plus a quarter more on a lifelinker;
- `LethalBonus` when the growth makes this turn's attack kill;
- its own declared triggers: one firing of a `fires: counters_on_self` row
  (Exemplar of Light's draw, unless the log shows it spent this turn), and a token
  per counter for a row whose `tokens_counted` is `source_plus_one_counters`, over
  two turns for an upkeep's (Mycoloth);
- a tenth of its body, as a tiebreak.

The gain only ranks the bot's own creatures. An opponent's creature stays below
all of them, and an optional gift is taken or declined as before. Agitator Ant's
goad is not priced. An activated row's counters are not read here.
`BaselineConfig()` turns it off; `heuristic-without:PriceCounterHosts` seats
today's heuristic without it.

## Two additions that complete a block's kill, and Uncivil Unrest's double (#7729, S75)

Blocks are declared one at a time. `Config.BlockPairKills` (#6701) prices the
first of two blockers that kill an attacker nothing blocks yet, but not two
that join a block already there: in `judged-cd78457d-2571-s1` Yargle (3/9)
blocked B'Elanna Torres (6/6), and Vizier of the Anointed (2) and Blistercoil
Weird (1) together make the 6 that kills her, while neither does alone. With
`Config.BlockGangPairKills` (`block_pair.go`), a one-creature addition that does
not complete the kill is priced as the first of two offered additions that do:
the kill, less what the two add to the block's losses and the partner's best
block elsewhere. The next window offers the partner as a gang block that kills,
which decideBlock already prices. A partner that is not on offer makes no pair.

The same window's Uncivil Unrest doubles the damage of a creature with a +1/+1
counter, and declared nothing. It now declares a `damage_bonus` of `times` 2
with the new `plus_one_counter_sources` (additive): only a creature its
controller controls with a +1/+1 counter, to any permanent or player. Every
reader that cannot see the source (a cast's price, the removal price of an
opposing amplifier) skips such a bonus. With `Config.CounterDamageDoublers`
(`damage_bonus.go`, `block_own_amps.go`), the attack's lethal count reads it on
each countered attacker, and a block reads an opponent's countered attacker at
the bot or its permanents as dealing double. The window passes either way.
`BaselineConfig()` turns both off; `heuristic-without:BlockGangPairKills` and
`heuristic-without:CounterDamageDoublers` in the arena.
[Measurement](bot-measurements/7729-gang-pair-kills.md).

## A split card's front half is that half (#7879, S75)

Off the stack and the battlefield a split card shows both halves joined
(CR 709.4b), in its mana cost and its type line, and `castFaceOf` took a cast
of face 0 for the card as shown. So Commit // Memory's Commit ({3}{U}) was
priced as a ten-mana spell, a Room's left door as both doors, and a sorcery
half beside an instant half as an instant. With `Config.SplitHalfCasts`
(`split_half.go`), every reader of a cast sees the front half's name, types
and cost. The declared purpose, rows, modes and targets on the card are
already the front half's, so they stay. A fused cast (`fuse: true`,
CR 702.102a) is both halves and keeps its price, and so does every card that
is not a split card. `BaselineConfig()` turns it off,
`heuristic-without:SplitHalfCasts` in the arena.
[Measurement](bot-measurements/7879-a-split-cards-front-half.md).

## Token doublers, first-main triggers and enters steals (#7654, S75)

Three judged windows were missed because a card said nothing about what it
does. Each has a new purpose declaration ([protocol.md](protocol.md)) and a
switch that prices it. `BaselineConfig()` turns all three off, and
`heuristic-without:<switch>` seats the bot without one.

- `Config.PriceTokenDoublers` (`token_doubling.go`): a card that declares
  `doubles_tokens` (Parallel Lives) is worth the tokens the bot expects to make
  over the next two turns. They come from its landfall and creature-enter
  rows, its rows that say how often they fire, and one token maker a turn from
  hand that its mana sources pay for. Tokens from activated rows, deaths and
  counts are left out. With no token expected it adds nothing, and each
  doubler already out doubles it. Felidar Retreat now declares its Cat Beast.
- `Config.PriceFirstMainRows` (`first_main_rows.go`): a row that declares
  `fires: your_first_main` (Black Market Connections, Four Knocks) is an engine
  row that fires on each of the next two turns, less its
  `controller_loses_life` over both. It is never worth less than nothing, since
  the Connections let their controller choose fewer bullets.
- `Config.PriceEnterSteals` (`enter_steal.go`): a permanent whose enters trigger
  takes a target (`enters_steals`; Thieving Skydiver only when kicked, up to
  mana value X) is worth the best opposing pick, as removal and as the bot's own
  permanent, with the ramp a mana source brings. Hexproof, shroud and a ward it
  can't pay after the cast leave a target out.

The enumerator offers the Skydiver's kicker at one X, the most the mana pays
for, so the bot can't take a Sol Ring for less.
[Measurement](bot-measurements/7654-three-declarations.md).

Bloodletter of Aclazotz ("if an opponent would lose life during your turn,
they lose twice that much life instead") is a replacement on life loss, not
on damage, so it declared nothing (#7841, data69: a seat at 30 took 26 from
13 unblocked, and the attacker read 16 power at 27 life as a two-turn race).
It now declares a `damage_bonus` of `times` 2 with the new
`opponents_life_on_own_turn` (additive). With `Config.OwnTurnLifeDoublers`
(`life_amps.go`), `ampsOf` hands such a bonus out only in its controller's
turn: the kill search's burn and each-opponent damage, the attack's pings
and the cast price count it then. It never makes damage to a permanent
bigger. The attackers' power, an attack trigger's sweep and the bot's
blockers skip it, and `lethalCombatWith` doubles what connects with the
defending player after blocks and trample are read. The defending seat's
own block still reads no opponent's amplifier but Uncivil Unrest's (see
above). `heuristic-without:OwnTurnLifeDoublers` in the arena.
