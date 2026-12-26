# Protocol v0

Wire protocol between the `cmd_and_ctrl` Go game server and its TypeScript
clients. Version 0 started as the minimum needed to prove the seam in S01
(`ping`/`pong` only) and was extended in S03 with `action` and `snapshot`
frame kinds plus the supporting action-type catalog and view schema. All
additions within v0 are backwards-compatible — an old ping-only client
still works against a newer v0 server.

- **Transport:** WebSocket (`ws://host:8080/ws`, `wss://` in production)
- **Framing:** one JSON object per WebSocket text frame
- **Authoritative direction:** the server. Clients propose actions; the
  server accepts, validates, and emits state deltas.
- **Version negotiation:** every frame carries a `v` field (integer). Server
  refuses any frame whose `v` does not match its supported version.

---

## Connection lifecycle (S04)

`GET /ws` requires authentication and game binding:

- **Credential** transported as a session cookie (`cmdctrl_session`, browser),
  `Authorization: Bearer <token>` header (CLI), or `?token=<token>` query
  parameter (browser WebSocket — the only transport that works cross-
  origin, since browsers cannot set Authorization headers on WS upgrade).
- **Game / player binding** via query parameters:
  - `?game=<uuid>` — the game the connection is for. A RolePlayer session
    implicitly fixes this; supplying a mismatched value returns 403.
  - `?player=<uuid>` — the viewer's seat. A RolePlayer session also fixes
    this. Omitting it for an admin connection yields the admin's
    omniscient debug view; any other seatless connection is a spectator,
    who sees public information only (see below).
- **Admins** ([ADR 0110](decisions/0110-remember-me.md) §3, owner
  answer 4) are the shared token's session and any signed-in session
  whose Discord ID is on `CMDCTRL_DISCORD_ADMIN_USER_IDS` (see
  [lobby.md](lobby.md#who-is-an-admin-adr-0110-3-adr-0112-2)). An admin may bind
  to any `?game=`, optionally as any `?player=`, and is not read-only.
  A signed-in admin's own seat or spectator session at its own game,
  asking for no other seat, binds exactly as anyone's would, and the
  connection is still marked admin for the table-host gates and the card
  overrides below. Every admin binding is logged at Info with
  `admin_user_id` (or `admin_id` for the token), the game and the seat.

Upgrade errors surface as HTTP status codes before the WebSocket handshake
completes:

| Status | Meaning |
|---|---|
| 401 | missing or invalid credential |
| 403 | session not valid for the requested game / player |
| 404 | unknown game |
| 409 | the table has been archived and the session is not an admin's (#4564, [ADR 0211](decisions/0211-closing-idle-tables.md) §4); the body is `game_closed: this table was closed`. A browser sees only close 1006, so the web client asks `GET /games/{id}` after a failed dial and stops on `archived_at` (#5082, [lobby.md](lobby.md)) |
| 503 | server shutting down |

### Per-connection visibility (S04)

Every snapshot frame is filtered per recipient before it goes on the wire:

- The recipient's own seat carries full `hand.cards` and `library.cards`.
- Every other seat's `hand.cards` and `library.cards` are replaced with
  an empty array `[]`. The `count` field is preserved so the UI can still
  render a placeholder stack.
- Shared zones (`battlefield`, `stack`, `exile`), plus every seat's
  `graveyard` and `command` zones, are unchanged.
- **Spectators see public information only** (#1588, owner decision
  2026-09-30, [ADR 0069's amendment](decisions/0069-face-down-objects.md)).
  A spectator is any seatless connection that is not the admin — a
  `RoleSpectator` session minted via `POST /games/{id}/spectate` (S11).
  A card is known to a spectator only when EVERY seat knows it, so a
  face-down card (foretold, hideaway, Necropotence's exile, Gonti, a
  morph's face), a card revealed to one seat, and every hand card read
  exactly as they do to a seat that is not a knower: `face_down` and
  `face_down_kind` stay public, `face_visible` is false, hand counts are
  kept and hand contents are withheld. Move lists, cast stamps, pending-
  choice options and log entries follow the same rule.
  `RoleSpectator` connections additionally have every inbound `action`
  frame rejected with `bad_request` ("spectator connections are
  read-only").
- **The admin keeps the omniscient debug view** (admin without
  `?player=`): every card is known, hands and libraries are still
  withheld, and the connection keeps its ability to mutate state —
  admins are the moderator escape hatch. Server-side the two are
  different `FilterViewFor` viewers: the empty string is the admin,
  `protocol.SpectatorViewerID` is a spectator.

The filter runs inside the hub after `Room.Apply`'s state capture, so
all recipients see the same `seq` for a given state even though the
payloads differ.

---

## Frame envelope

Every frame is a JSON object with at least:

```json
{
  "v": 0,
  "kind": "<kind>",
  "id": "<uuid-v4>"
}
```

- `v` — protocol version. Currently `0`.
- `kind` — discriminator. Each kind has its own additional fields below.
- `id` — client-generated UUIDv4 (client → server frames) or
  server-generated (server → client frames). Used to correlate
  responses/errors to the originating action.

Unknown fields MUST be ignored by readers to allow forward-compatible
additions within a version.

---

## v0 frame kinds

### `ping` (client → server)

A no-op action used to prove the WebSocket round-trip. The server replies
with a `pong` delta carrying the same `id`.

```json
{
  "v": 0,
  "kind": "ping",
  "id": "3c2f8d7e-6b5a-4f1e-9a2c-0d8e7f6a5b4c",
  "payload": {
    "msg": "hello"
  }
}
```

| Field | Type | Required | Notes |
|---|---|---|---|
| `payload.msg` | string | no | Echoed back in the `pong`. For S01 debugging only. |

### `pong` (server → client)

Server response to a `ping`.

```json
{
  "v": 0,
  "kind": "pong",
  "id": "3c2f8d7e-6b5a-4f1e-9a2c-0d8e7f6a5b4c",
  "payload": {
    "msg": "hello",
    "server_time": "2026-04-10T17:42:31Z"
  }
}
```

| Field | Type | Required | Notes |
|---|---|---|---|
| `payload.msg` | string | no | Echoed from the originating `ping`. Omitted if the ping carried no msg. |
| `payload.server_time` | string (RFC3339) | yes | Server wall clock at the moment of reply. |

### `error` (server → client)

Any server-side failure in processing a client frame.

```json
{
  "v": 0,
  "kind": "error",
  "id": "3c2f8d7e-6b5a-4f1e-9a2c-0d8e7f6a5b4c",
  "payload": {
    "code": "bad_request",
    "message": "unknown kind 'explode'"
  }
}
```

| Field | Type | Required | Notes |
|---|---|---|---|
| `payload.code` | string | yes | Short machine-readable code. v0 codes: `bad_version`, `bad_json`, `bad_request`, `internal`. S15 adds `insufficient_mana`, #3855 adds `paper_payment_required`, #705 adds `illegal_block`, #1063 adds `attack_tax_unpaid`, #6190 adds `combat_cost_unpaid`, and #1507 adds `illegal_attack` (#1571 gives it a second reason) — see below. [ADR 0122](decisions/0122-an-agent-at-the-table-a-local-mcp-seat.md) §6.1 adds `no_decision` and `rate_limited`, answers to a [`legal_moves_request`](#legal_moves_request-client--server--adr-0122-61). [ADR 0148](decisions/0148-capacity-limits-for-a-public-launch.md) adds `server_full`, the one error frame a [refused newcomer](#server-full) gets before the socket closes with 1013. [ADR 0177](decisions/0177-away-players-and-moving-the-table-on.md) §6 adds `stand_in`, the answer to an action from a seat a bot is playing while its player was away ([below](#who-is-at-the-table-presence-and-stand_in-adr-0177)). [ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) adds `draft_pick_refused` and `draft_deck_refused`, sent only on [the draft socket](#the-draft-socket-draftidws). |
| `payload.message` | string | yes | Human-readable message safe to display to the user. |
| `payload.missing` | string[] | no | Present only when `code == "insufficient_mana"` (S15). List of mana symbols the caller's pool could not cover, in the order they appear in the printed cost (e.g. `["{R}", "{1}"]`). A long generic shortfall is one `{N}`, and a run of more than 16 of one coloured symbol (an X-sized "spend only black mana on X" shortfall) is one `"{B}×N"` entry (#3895, #3904). Client renders these verbatim into the override toast. |
| `payload.card_id` | string (UUID) | no | Present when `code == "insufficient_mana"` (S15) or `code == "paper_payment_required"` (#3855): instance ID of the card whose cast was rejected (for `paper_payment_required` on an `activate_ability`, the ability's source). Lets the client's "Cast anyway" / "Auto-tap & cast" buttons re-fire the same cast without needing to round-trip through the user's last click. Also present when `code == "illegal_block"` (#705): instance ID of the refused blocker; and when `code == "illegal_attack"` (#1507): a creature from the refused declaration. |
| `payload.paper_payment` | object | no | Present only when `code == "paper_payment_required"` (#3855): `{ "slots": [{ "symbol": "{B}", "options": ["B"] }, …], "artifact_sources"?: true }` — see below. |
| `payload.reason` | string | no | Present when `code == "illegal_block"` (#705): the stable snake_case token naming why the block was refused — see below. Also carries the attack tax's price on `attack_tax_unpaid` (#1063) and `attack_limit` (#1507), `attack_requirement` (#1571) or `band` ([ADR 0224](decisions/0224-banding.md)) on `illegal_attack`. |

`id` matches the originating client frame's `id` when possible; otherwise
empty string.

#### `insufficient_mana` (S15)

Emitted only when a `cast_spell` arrives with `strict: true` and the
caller's mana pool cannot cover the effective cost (printed cost +
commander tax for command-zone casts) — or, since #1296, when a
catalog `activate_ability` arrives with `strict` / `auto_tap` and
neither the pool nor the auto-tapper can pay; that frame says
"insufficient mana to activate that ability" and carries no
`card_id`, so the two cast buttons below are never offered for it. The `missing` list carries the
remaining unpaid symbols; the client's error-toast override surfaces
them and offers two buttons:

1. **Cast anyway** — re-fire the same `cast_spell` with
   `force_cast: true`, which bypasses the gate: the pool pays what
   it can (#3844) and the player pays the rest on paper. The cast's
   log entry carries `paper_paid` (the shortfall) and reads
   "<player> cast <card>, paying {4}{G}{G} on paper" (ADR 0118 §2 as
   amended by #3855; see **Unpaid casts** under LogEvent). If
   something reads the payment, the answer is a
   `paper_payment_required` frame instead (below).
2. **Auto-tap & cast** — fetch
   `GET /games/:id/auto-tap-preview?card=<id>`, render the plan in
   `AutoTapPreviewModal`, and on confirm re-fire the cast with
   `auto_tap: true` (atomic server-side tap-and-cast, see below).

#### `paper_payment_required` (#3855)

Emitted when a payment is WAIVED with a shortfall — a `cast_spell`
or catalog `activate_ability` without `strict` whose pool cannot
cover the cost, or a `cast_spell` with `force_cast` — and something
reads the mana spent: the spell itself (converge, sunburst, adamant,
"the amount of mana spent", "if no mana was spent"), a permanent
watching the cast (Vexing Bauble, Boromir, Coin of Mastery, Lux
Artillery, Satoru), or the ability (Protective Sphere). Nothing was
paid. [ADR 0068 amendment 2026-10-15](decisions/0068-the-mana-spent-on-a-spell.md).

`paper_payment.slots` is what the pool would leave unpaid, one entry
per mana, coloured requirements first and then the generic: `symbol`
is the printed symbol (`"{R}"`, `"{W/U}"`, `"{1}"`) and `options` the
symbols that may pay it (`W U B R G C` for a generic slot). A run of
more than 16 identical slots (a shortfall sized by an announced X) is
one entry with `count` (#3904); every other slot has none. A slot
with `x: true` (#3941) is part of the cost's `{X}` that a "spend only
<colours> mana on X" clause restricts (Soul Burn); the picker lists
those apart from the rest and marks the mana it declares for them.
`artifact_sources: true` means a reader counts mana from artifact
sources (Coin of Mastery), so the picker also asks, per mana, whether
an artifact made it.

The client asks the player and re-sends the refused action with
`paper_payment`:

```json
{ "paper_payment": { "mana": [{ "color": "B" }, { "color": "C", "artifact": true }, { "color": "W" }] } }
{ "paper_payment": { "free": true } }
```

A `mana` entry may carry `count` (absent means one): that many
identical mana, the answer to a counted slot (`{ "color": "B",
"count": 999991 }`). A count below zero, or one that takes the total
past the shortfall, is refused.

A `mana` entry may carry `x: true` (#3941): this mana paid for the
cost's `{X}` part (the picker sets it on the mana it prefilled from an
`x` slot). When any entry is marked, the marked mana must be exactly
the `x` slots' worth and pay them, and the unmarked mana must pay the
rest; the marked mana is recorded as having paid `{X}` (a card that
reads "the {B} spent on X" counts it). With no mark the engine assigns
the declared mana to the slots itself and gives the `{X}` part the
colours the card reads first. A mark with no `x` slot is refused.

`mana` must be a legal payment of exactly the slots — as many mana,
each coloured slot paid by one of its options (a hybrid by either
half, never a third colour), any symbol for the generic — in any
order; anything else is refused as `bad_request` with nothing paid.
`free: true` declares the spell was cast without paying its mana cost
(an effect on paper): the waived share is recorded as zero, so a
spell the pool paid nothing toward is "no mana was spent" and Vexing
Bauble counters it. Either way the record is exact. The declaration
is public: the log line names it (see **Unpaid casts**). A
`paper_payment` sent when nothing is waived is ignored. A cast nothing
reads never gets this frame and stays one click; the bot never gets
it, because every move it is offered is strict.

#### `illegal_block` (#705)

Emitted when a `declare_blocker` or `declare_blockers` names a pair — or,
since #750, a block COUNT — the engine's block-legality check refuses
(CR 509.1b; [ADR 0045](decisions/0045-combat-restrictions.md) addendum,
Decisions 8, 12 and 13). Nothing is stored, logged or announced, and for a
set the WHOLE set is refused, not the offending entry. `message` is a
player-facing sentence the server builds and addresses to the caller, so the
client shows it verbatim and never re-derives the rule — for example
`"Cold-Eyed Selkie has islandwalk, and you control an Island (Island)."` (a
player other than the defending player reads the defender's name instead of
"you"). `card_id` is the blocker; `reason` is one of:

| `reason` | Refused because |
|---|---|
| `cant_block` | a "can't block" restriction is on the blocker (Pacifism, Carrion Feeder) |
| `cant_be_blocked` | a "can't be blocked" restriction is on the attacker (Whispersilk Cloak, Rogue's Passage) |
| `flying` | the attacker has flying and the blocker has neither flying nor reach (CR 702.9b) |
| `landwalk` | the attacker has a landwalk ability (`islandwalk`, …, `nonbasic landwalk`) and the defending player controls a land it names (CR 702.14c) |
| `fear` | the attacker has fear and the blocker is neither an artifact nor black |
| `intimidate` | the attacker has intimidate and the blocker is not an artifact and does not share a color with it |
| `shadow` | exactly one creature has shadow, so they cannot block each other |
| `horsemanship` | the attacker has horsemanship and the blocker does not |
| `skulk` | the attacker has skulk and the blocker has greater current power |
| `protection` | the attacker has protection from a quality the blocker has (CR 702.16f, #662) |
| `cant_be_blocked_by` | a block rule on the attacker names creatures that may not block it ("can't be blocked by creatures with power 2 or less", #750) |
| `cant_be_blocked_except_by` | a block rule on the attacker allows only the creatures it names, and the blocker is not one ("can't be blocked except by Walls", #750) |
| `cant_block_attacker` | a block rule on the blocker's side refuses this attacker (Champion of Lambholt, #750) |
| `too_few_blockers` | the declaration would leave fewer creatures blocking the attacker than its minimum — menace's 2 (CR 702.111b), Pathrazer of Ulamog's 3. `n` is that minimum |
| `too_many_blockers` | the declaration would put more creatures on the attacker than its maximum (Hungering Hydra's "can't be blocked by more than one creature"). `n` is that maximum |
| `declaration_limit` | the declaration would put more creatures into blocks in this COMBAT than a whole-combat limit allows — Silent Arbiter's "no more than one creature can block each combat" (CR 509.1b, #1507). Every stored block counts, whichever attacker it is on and whichever defender made it, so in a multiplayer combat the first defender to block can use the limit up. The sentence names the limit and its card: "No more than one creature can block each combat (Silent Arbiter)." A per-player limit counts each defending player's blocks on their own (Mirri, Weatherlight Duelist's "each opponent can't block with more than one creature this combat", #1534) and reads "Each opponent can't block with more than one creature this combat (Mirri, Weatherlight Duelist)." `card_id` is a blocker from the refused declaration |
| `not_defending` | the blocker's controller is not defending against that attacker: it is attacking another player, a planeswalker another player controls or a battle another player protects — or nothing at all (CR 802.4a / 509.1a, #1339). A creature whose planeswalker or battle has left is still defended by the player who was defending it (#1364, CR 506.4c): "Grizzly Bears is still attacking, though what it attacked is gone, so only P3 can block it." Like the count reasons it comes only from the declaration verbs. The sentence names where the attacker is pointed ("Grizzly Bears is attacking P3, so only P3 can block it."). A pairing the declaration already holds is not re-judged, so an attacker reselected after it was blocked (CR 508.7a) keeps its blockers |
| `blocker_capacity` | the declaration would have one creature block more attackers than it can (CR 509.1a/b, #1706): a creature that "can block an additional creature each combat" (High Ground, Two-Headed Giant of Foriys) already blocking two. `n` is its capacity. Only a creature that can block more than one is ever refused this — an ordinary blocker's second entry re-points it. "Two-Headed Giant of Foriys can't block more than two creatures each combat." |
| `block_requirement` | the declaration — or the defending player's `pass_priority`, `finish_blocks` or `advance_step` that ends it — would leave a CR 509.1c blocking requirement unobeyed that some legal declaration could obey (#1597, [ADR 0045](decisions/0045-combat-restrictions.md) Decisions 55-58): "blocks each combat if able" (Grand Melee, Razorgrass Screen), Lure's "all creatures able to block this creature do so", "must be blocked if able", "must be blocked by exactly one creature if able". A requirement never beats a restriction, so a Lure'd menace attacker with one potential blocker asks nothing. `card_id` is the creature that could obey it, and the sentence names the requirement and the card that prints it: "Wall One must block Bear if able (Lure).", "Their Wall must block this combat if able (Grand Melee).", "Gaea's Protector must be blocked if able." Only a defender whose declaration is still pending is judged. The creatures owed are on the snapshot as `CardView.must_block` |

| `blocks_declared` | the blocker's controller has already FINISHED declaring blockers this combat (CR 509.1, #1501, [ADR 0045](decisions/0045-combat-restrictions.md) amendment of 2026-10-03): by `finish_blocks`, by passing, or by having no legal block as the step began. The declaration is one turn-based action, so a block after it — on a ninja that entered attacking after the declaration, say — is not part of it. Returned only once every other check has passed, so a block that is illegal anyway reports what is wrong with it (`flying`, `too_few_blockers`, …) rather than its lateness. A pairing the declaration already holds is not re-judged, so repeating it is still a no-op. `card_id` is the blocker. "You have already finished declaring blockers this combat." to the defender, "P2 has already finished declaring blockers this combat." to anyone else |
| `cant_block_alone` | the declaration would leave a creature that "can't block alone" as the only creature its controller blocks with (CR 506.5, 509.1b, #5396): Toby, Beastie Befriender's Beast. Another blocker of the same player's, on any attacker, makes it legal, so declare that one first or both in one `declare_blockers`; another player's blockers do not count (CR 802.4b). The sentence is "Beast can't block alone: declare another blocker with it." A declaration that completes with it alone anyway (its companion taken back with `remove_from_combat`) takes it out before anything is announced. |

The tokens are stable once shipped. The addendum reserves more
(`tapped`, …); each is added to this table in the change that first sends
it. `declaration_limit` joined with #1507, `block_requirement` with #1597,
`blocker_capacity` with #1706, `blocks_declared` with #1501,
`cant_block_alone` with #5396.

The two COUNT reasons are about the whole declaration rather than about one
pair, which is why they can only come from the declaration verbs and never
from a per-pair legality query. `card_id` is a blocker named in the refused
declaration when there is one — a count broken by a blocker being re-pointed
AWAY names none, because no creature in that declaration is the problem.

#### `illegal_attack` (#1507)

Emitted when a `declare_attacker` or `declare_attackers` breaks a
CR 508.1c count limit on the whole declaration — Silent Arbiter's and
Dueling Grounds' "no more than one creature can attack each combat",
Crawlspace's "no more than two creatures can attack you each combat"
([ADR 0045](decisions/0045-combat-restrictions.md) Decisions 44-45).
`reason` is `attack_limit` for a limit, or `attack_requirement` for a
CR 508.1d requirement (#1571, below). For `attack_limit`, `card_id` is a creature
from the refused declaration that the limit counts. `message` is a sentence
the server builds and addresses to the caller: the seat a Crawlspace
protects reads "No more than two creatures can attack you each combat
(Crawlspace).", and anyone else reads that seat's name. A limit on one
planeswalker reads the same for everyone: "No more than one creature can
attack The Eternal Wanderer each combat." (#1534). A limit with a condition
(Mirri, Weatherlight Duelist's "as long as Mirri is tapped") is refused the
same way while the condition holds, and not at all otherwise.

Nothing was declared. No creature is tapped, no attack is announced and no
attack tax is charged, because the limit is judged first. A `declare_attackers`
batch is refused WHOLE. Every creature in an over-full swing is eligible on
its own, so there is no entry to skip, and which creatures stay home is the
attacking player's choice: they send a smaller set. "Attack you" means the
player, so an attack on a planeswalker they control does not count. A
declaration that does not raise a limit's count is never refused by it, so a
limit that arrives after the attackers were declared unmakes nothing.

How many creatures the smaller set may hold is on the snapshot before the
click: `turn.attack_targets[].attack_limit` (#1533, see `TurnView` below) is
the room each target has left. The client's "attack with all" answers this
refusal by offering its attackers picker capped at that number.

**`attack_requirement`** (#1571, [ADR 0045](decisions/0045-combat-restrictions.md)
Decisions 48-52). An attack declaration must obey the most CR 508.1d
requirements it can without breaking a restriction or paying a cost:
"attacks each combat if able", "creatures your opponents control attack this
turn if able" (Bident of Thassa), and goad's "attacks each combat if able and
attacks a player other than the goader if able" (CR 701.15b). Two things are
refused with this reason:

- a `declare_attacker` / `declare_attackers` that makes a requirement that
  could still be obeyed unobeyable — a goaded creature at its goader while
  another opponent is open, a creature with no requirement in the one slot
  Silent Arbiter leaves while a creature that must attack waits. A batch is
  refused whole; nothing is declared, tapped or paid;
- the ACTIVE player's `pass_priority` (and `advance_step`) in
  `declare_attackers` while a free attack would obey a requirement the
  declaration does not. That pass is where the declaration ends, and it is
  judged once per combat. Declaring nothing is refused only when a
  requirement can actually be met: a creature that is tapped, summoning sick,
  under "can't attack", or could attack only by paying an attack tax owes
  nothing.

`card_id` is the creature carrying the requirement, and `message` names it:
"Zurgo Helmsmasher must attack this combat if able.", "Late Bear must attack
this combat if able (Bident of Thassa).", "Grizzly Bears is goaded by you and
must attack a player other than you if able." The creatures owed are on the
snapshot before the click as `CardView.must_attack`.

#### `combat_cost_unpaid` (#6190)

Emitted when a `declare_attacker`, `declare_attackers` or
`finish_blocks` is refused because a NON-MANA cost to attack or block
(CR 508.1h / 509.1d) was not paid: Exalted Dragon's "unless you
sacrifice a land", Hollow Warrior's "unless you tap an untapped
creature you control", Floodtide Serpent's "unless you return an
enchantment you control to its owner's hand".

`payload.reason` is the clause as the card prints it ("a land") and
`payload.card_id` the creature it is about, so the dock can open the
picker that pays it. Nothing was staged, tapped, sacrificed or
returned, and there is no override: the permanents ride the declaration
as `sacrifice_ids` / `tap_ids` / `return_ids`, so the move is to send it
again with them named — or to declare something else, since nobody is
required to pay a cost to attack or block (CR 508.1d, 509.1c).

#### `attack_tax_unpaid` (#1063)

Emitted when a `declare_attacker` or `declare_attackers` is refused
because the attacking player cannot pay the CR 508.1h attack tax the
declaration owes — Propaganda, Ghostly Prison, Sphere of Safety
([ADR 0080](decisions/0080-attack-taxes.md)).

Nothing was declared: no creature is tapped, no `EventAttack` fired,
nothing was spent, and the board is exactly as it was. `reason` is the
declaration's whole price as a cost string (`"{2}"`, `"{2}{2}"`) and
`missing` is the symbols the mana pool and the auto-tapper together
could not cover. `card_id` is absent — the refusal is about the
DECLARATION, not about one creature, and a bulk swing has no single
card to point at.

**There is no override.** `insufficient_mana` offers `force_cast: true`
because a sandbox table may track its mana on paper; an attack tax
waived is the enchantment played as a blank, which the engine will not
do. The player's move is to attack with fewer creatures — a smaller
batch is priced smaller — or to make more mana.

#### `block_tax_unpaid` (#5375)

Emitted when a `finish_blocks` (or a declaring defender's `pass_priority`)
is refused because the defender cannot pay the CR 509.1d block tax the
staged blocks owe — Archangel of Tithes attacking
([ADR 0221](decisions/0221-block-taxes.md)). `reason` is the whole price
(`"{1}{1}"`) and `missing` the symbols the pool and the auto-tapper could
not cover; no `card_id`. Nothing was spent and the declaration is still
open with its blocks staged: take a block back (`remove_from_combat`) or
make more mana. There is no override.

### `action` (client → server) — added in S03

A request to mutate the authoritative game state. The server validates,
applies the mutation, and broadcasts a `snapshot` frame to every connected
client on success. On failure it replies with an `error` frame addressed
to the originating client only (no broadcast). Since [ADR 0122](decisions/0122-an-agent-at-the-table-a-local-mcp-seat.md)
§6.4, on success the originating client also gets an [`ack`](#ack-server--client--adr-0122-64)
carrying the action's `id`, after the snapshot of the state the action
produced.

```json
{
  "v": 0,
  "kind": "action",
  "id": "a4f7b8e1-2c3d-4e5f-9a2c-0d8e7f6a5b4c",
  "payload": {
    "type": "draw_card",
    "player": "8a2c0d8e-7f6a-5b4c-9a2c-0d8e7f6a5b4c"
  }
}
```

| Field | Type | Required | Notes |
|---|---|---|---|
| `payload.type` | string | yes | One of the action types in the table below. |
| `payload.player` | string (UUID) | conditional | See the per-action `player required` column in the catalog below. Required for most "a specific player does X" actions; omitted for actions that operate on a specific card by instance ID (`tap`, `untap`, `move_card`, `add_counter`, `set_commander_damage`) and for game-wide actions (`pass_priority`, `pass_turn`). |
| `payload.params` | object | conditional | Action-specific parameters, shape depends on `type`. See the table. |

**Pace:** a seat may send 240 actions at once and 5 a second after that,
counted per seat and not per connection. Past it the server holds each action
until the budget allows it, in order, and refuses nothing; only a seat sending
over several sockets at once can get `rate_limited`. The server admin is not
limited.

#### Action types (v0)

All are accepted at face value — there is no rules enforcement at S03.
Rules enforcement grows incrementally in the S13+ B→C graft track (see
PLAN.md §2.1).

The client mirrors the accepted verbs as a string-literal `ActionType`
union in `client/src/lib/protocol.ts`, so a mistyped action name is a
compile error rather than a runtime `bad_request`. The server registry
(`server/internal/actions/actions.go` plus the hub-level `undo` verb)
remains the source of truth; the union is a client-side convenience and
does **not** change the wire schema — add literals as the UI grows call
sites for verbs the server already accepts.

| `type` | `player` required | `params` shape | Effect |
|---|---|---|---|
| `draw_card` | yes | — | Moves the top of `player`'s library to their hand. S13: server-side no-op when called during the active player's `draw` step (the step-entry hook has already drawn automatically, except on the starting player's turn 1 of a **two-player** game per CR 103.8a — CR 103.8c has nobody skip in a larger multiplayer game). Outside that window the action behaves as before. |
| `play_card` | yes | `{ "instance_id": "<uuid>" }` | Moves the card from `player`'s hand to the battlefield; stamps controller to `player`. |
| `move_card` | no | `{ "src": <ZoneRef>, "dst": <ZoneRef>, "instance_id": "<uuid>", "as_commander"?: bool, "to_bottom"?: bool }` | General-purpose zone-to-zone move. Clears tapped state, counters, marked damage and the deathtouch mark if leaving the battlefield (CR 400.7). Caller must control the card. S13.1, amended by [ADR 0115](decisions/0115-commanders-die.md): when the card is a commander AND `dst` is a hand or a library, its owner is asked whether to put it in the command zone instead (the CR 903.9b replacement) — nothing moves until that prompt is answered, and #707 made the move complete afterwards from whatever zone the card was in. When `dst` is a graveyard or exile the card moves at once (a commander moved off the battlefield to its graveyard dies), and the CR 903.9a state-based action asks its owner afterwards with a `commander_return` prompt. `as_commander` pre-answers that question "yes" for a graveyard or exile destination, so the commander lands and then goes to the command zone in one action (the context menu's "Graveyard → command zone"); for a hand or library destination it is a routing flavour on the request, not a gate on the offer. #170: when `to_bottom` is true the card is seated at the BOTTOM of the destination library instead of the top — a no-op if a replacement rewrote the destination, or if the destination is not a library. |
| `tap` | no | `{ "instance_id": "<uuid>" }` | Sets a battlefield card's tapped state to true. Caller must control the card (admin sessions bypass) — see "controller-only card actions" below. |
| `untap` | no | `{ "instance_id": "<uuid>" }` | Sets a battlefield card's tapped state to false. Same controller gate as `tap`. |
| `untap_all` | yes | — | Untaps all of `player`'s cards on the battlefield. S13: server-side no-op when called during the active player's `untap` step (the step-entry hook has already untapped automatically). Outside that window the action behaves as before — sandbox / replay support. |
| `pass_priority` | no | — | Rotates priority to the next non-eliminated seat in turn order (CR 117.3d). Since #2275 the server counts the seats that have passed **in succession** (CR 117.4): once every seat still in the game has passed with nobody acting in between, the top of the stack resolves and `priority_holder` returns to the active seat (CR 117.3b), or, with an empty stack, the step ends and `priority_holder` resets per the new step's rules. Coming back round to the active seat is not that test — it was, before #2275, which let a non-active player's spell resolve on its caster's pass without the active player ever holding priority over it. A cast, an activation (a mana ability too, when its activator holds priority), a land play or other special action, anything put on the stack, and a player leaving the game all restart the succession, so the seats that passed before it pass again. The succession is server state only; nothing on the wire changed. S13: skips eliminated seats during the rotation and never waits for them; rejects with `bad_request` ("no player holds priority this step") on `untap` / `cleanup` (those don't grant priority per CR 502.4 / 514.3). Since #3622 that pass also LOCKS IN a staged attack declaration before priority moves, so the `attack` log lines and the attack triggers exist before any other seat can act; when the lock-in puts a trigger on the stack the active player keeps priority with it (CR 508.2) and the pass is spent. Since #1571 the ACTIVE player's pass in `declare_attackers` is the attack declaration's CR 508.1d checkpoint and is refused with `illegal_attack` / `attack_requirement` while a creature marked `must_attack` stays home; the same holds for `advance_step` out of that step. Since #1597 a DEFENDING player's pass in `declare_blockers` is likewise their block declaration's CR 509.1c checkpoint, refused with `illegal_block` / `block_requirement` while a creature marked `must_block` stays home; `advance_step` out of that step is refused the same way for every defender still declaring. Since #1501 nobody holds priority in `declare_blockers` while any defender is still declaring (`priority_holder = -1`, CR 509.1), so every seated player's `pass_priority` there is refused with `bad_request` ("you do not hold priority") — and so are `cast_spell`, `activate_ability`, `activate_loyalty`, `counter_spell`, `counter_ability` and `special_action`, the other priority-gated verbs — until the last defender sends `finish_blocks`. |
| `pass_turn` | no | — | The sandbox jump. Ends the current turn at once and jumps to the next seat's turn. Attackers and blockers leave combat and the cleanup sweep runs (marked damage removed, "until end of turn" effects end); the steps in between are skipped, so there is no end step, no step trigger and no discard to hand size. Lands on Untap with `priority_holder = -1`; the step-entry hook auto-untaps and walks the cursor on to Upkeep before the next snapshot is broadcast. The dock's End turn sends `end_turn` instead; the reference client offers `pass_turn` only in the ⋯ menu, as "Skip to next turn (sandbox)" ([ADR 0143](decisions/0143-gameplay-settings-overhaul.md) §4.2). Active player only. |
| `end_turn` | no | — | The dock's End turn (#2881; it was Pass turn before [ADR 0143](decisions/0143-gameplay-settings-overhaul.md) §4.2, and is drawn for the active player only). The server passes priority for the active player every time they would hold it until the turn ends, so every remaining step still begins, its triggers go on the stack and resolve, and the cleanup discard happens. The other players still receive priority in each step and pass or act as usual. The passing stops while a prompt the table waits for is open, while any prompt is owed by the active player, under a CR 732 loop notice, or when the rules refuse the pass (an attack requirement); it resumes once that is settled. Active player only; refused while a blocking prompt is open. |
| `mulligan` | yes | `{ "hand_size": <int> }` | Shuffles `player`'s hand back into their library and draws `hand_size` cards. Simplified London mulligan — no card-to-bottom penalty. Refused out of turn like `keep_hand` (CR 103.5, #2237): the starting seat decides first and the others follow in turn order; a seat that mulligans decides again only in the next round, which is the seats that mulliganed, in turn order again. |
| `shuffle_library` | yes | — | Reshuffles `player`'s library. |
| `change_life` | yes | `{ "delta": <int> }` | Adjusts `player`'s life by `delta` (positive for gain, negative for loss). |
| `add_counter` | no | `{ "instance_id": "<uuid>", "name": "<string>", "delta": <int> }` | Modifies a named counter on a card. Delta ≤ 0 that drives the counter to zero removes the entry. Caller must control the card. |
| `set_commander_damage` | no | `{ "from": "<uuid>", "to": "<uuid>", "amount": <int> }` | Sets total commander damage dealt from `from`'s commander(s) to `to`. Set semantics, not additive. Only on yourself (#4131): `to` must be the caller, else `bad_request`; the admin may set any seat's. |
| `set_battlefield_position` | no | `{ "instance_id": "<uuid>", "x": <float>, "y": <float> }` | Stamps a normalised (x, y) position in `[0, 1]` on a battlefield card. Server clamps out-of-range inputs rather than erroring. Target must be on the battlefield — other zones return `card_not_found`. Caller must control the card. Added in S06; controller gate added in S08.5. |
| `concede` | yes | — | Marks the calling player as eliminated and advances the turn cursor past them if they were the active seat. When exactly one non-eliminated seat remains, the game's `state` transitions to `ended` and `GameView.outcome` names the survivor the winner (`cause: "last_standing"`); when none remains it is a draw. Never stopped by a "can't lose the game" effect (CR 104.3a). One concession writes one `eliminated` log line (`cause: "concede"`). Idempotent calls return `bad_request` with "player is already eliminated". Added in S08; outcome since ADR 0057 (#749). **During the opening roll** ([ADR 0121](decisions/0121-animated-dice.md) §1) a concession strikes the seat from every round and the standings are read again: a single leader among the seats left chooses, several roll again; it mints no undo entry. |
| `keep_hand` | yes | — | Commits the calling player to their current opening hand during the mulligan window. Once every seated, non-eliminated player has called `keep_hand`, `mulligans_open` flips to false. Idempotent (no-op if already kept). Added in S08. Since [#2237](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2237) (CR 103.5) it is refused (`bad_request`, "it is not your turn to decide on your opening hand") from any seat but the one whose turn it is: the one with `mulligan_turn` set. |
| `mulligan_exile_hand` | yes | `{ "card_id": "<uuid>" }` | Serum Powder's clause ([#6126](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6126), [ADR 0168](decisions/0168-the-london-mulligan.md) amendment 2026-12-02): the mulligan window's third answer beside `keep_hand` and `mulligan`. Exiles every card in `player`'s hand, `card_id` included, face up, then draws as many off the top of their library (no shuffle). It is **not** a mulligan: `mulligans_taken` and `mulligan_bottom` do not change, and the same seat decides again on the new hand. `card_id` must be a card in that hand whose catalog row has the clause. Offered only to the seat with `mulligan_turn` set, while a mulligan is still on offer to it, as a `kind: "mulligan"` move in its own `legal_moves` with `source` the card; refused (`bad_request`) out of turn like `keep_hand`, once the seat has kept or the window is closed, and for any other card. Mints an undo entry, like `mulligan`. |
| `mulligan_reveal_look` | yes | `{ "card_id": "<uuid>" }` | No-Regrets Egret's clause (S9-13, #6479): "Any time you could mulligan and No-Regrets Egret is in your hand, you may reveal No-Regrets Egret. If you do, look at the top two cards of your library." A further answer in the mulligan window, on `mulligan_exile_hand`'s gates: offered only to the seat with `mulligan_turn` set, while a mulligan is still on offer to it, as a `kind: "mulligan"` move in its own `legal_moves` with `source` the card. `card_id` is revealed to every seat (a `reveal` event; every seat becomes a knower of it in the hand), and `player` alone becomes a knower of the top N cards of their library (the catalog row's `MulliganRevealLookTop`, two for the Egret), which then arrive named in that seat's own `library` zone (top card last). Nothing moves, and it is **not** a mulligan: the same seat decides again. Withdrawn while the seat already knows every card the look would show (a mulligan's shuffle clears that). Refused (`bad_request`) out of turn, outside the window, for another card, and when the look would show nothing new. Mints an undo entry, like `mulligan`. |
| `set_match_deck` | yes | `{ "main": ["<pool card id>", ...] }` | Sideboarding, between two games of a match ([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §3): `main` names, by pool id (`match.sideboarding.pools[].deck[]` / `sideboard[]` `instance_id`), the cards of the player's pool that are their deck for the next game, and every other card of the pool is their sideboard. The format's deck check runs on the result (CR 100.2a, 100.4a: the deck's size, the sideboard's size, and the four-card limit counted across both), and a deck that fails it is refused with `bad_request` ("that deck is not legal: …", naming what is wrong) and changes nothing. A card that is not in the player's pool, or one named twice, is `bad_request` ("that card is not in your deck or sideboard"). Refused while the player is ready ("you are ready; unready to change your deck") and when the table is not between games. Mints no undo entry. A bot seat does not sideboard. |
| `choose_play_first` | yes | `{ "play_first": bool }` | CR 103.1's choice for the next game of a match: `player` must be `match.sideboarding.chooser_seat`'s player, the loser of the previous game. `true` (the default if the action is never sent) takes the first turn, `false` gives it to the opponent. It stands as chosen when the window closes. Anyone else is `bad_request` ("the loser of the previous game chooses who plays first"). Refused while the chooser is ready. Mints no undo entry. |
| `sideboard_ready` | yes | `{ "ready": bool }` | Readies the player up for the next game of a match, or takes it back. When every player is ready the next game begins at once: the same seats, each deck seated from its pool as the player left it with new instance ids, life totals back to the table's starting life, an empty board, a `match_game` log line first in a log that begins again, and the mulligan window open. At `match.sideboarding.deadline` it begins whoever is ready. Mints no undo entry, and the server empties the undo history whenever a game of a match ends or begins. |
| `concede_match` | yes | — | Concedes the whole match ([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §3), which `concede` does not: `concede` concedes the game in play (CR 104.3a) and the match goes on. During a game it is that concession and the match ends with it; between games it ends the match where it stands (`outcome.cause: "match_conceded"`). The opponent wins the match whatever the score; `match.conceded_seat` names the conceder. `bad_request` ("there is no match in progress") at a table with no match or once it is over. Mints no undo entry. |
| `roll_opening` | yes | — | Rolls the calling player's d20 in the current round of the opening roll ([ADR 0121](decisions/0121-animated-dice.md) §3). Refused with `bad_request` ("you have no die to roll in this round of the opening roll") unless the seat is in the round's `seats` and has no die in its `rolls`. The die is drawn when the action is applied, on the seat's own keyed stream, so a seat's k-th opening die does not depend on when it rolls or who rolled first. Each die is a `roll` log line; a round every seat has rolled in ends with an `opening_roll` line: one leader becomes the chooser, several roll again in a new round. Mints no undo entry. Added in S61. |
| `host_roll_remaining` | no | — | Rolls, in seat order, for every seat in the **current** round of the opening roll that has not rolled, recording the presser as each die's `by` ([ADR 0121](decisions/0121-animated-dice.md) §3, owner decision 3: "Roll for everyone left"). **Host or admin only**, gated at the WebSocket edge like `set_table_settings` (`ws.Room.CanManageTable`); anyone else gets `bad_request` ("only the table host or the server admin may roll for everyone left"). A tie it causes opens a new round with its own dice to roll. Refused when every seat in the round has rolled. Writes an `opening_roll` line (`label: "rolled_for"`) naming the seats rolled for, the presser's own excluded. Mints no undo entry. Added in S61. |
| `choose_starting_player` | yes | `{ "seat": <int> }` | The winner of the opening roll chooses who takes the first turn (CR 103.1, [ADR 0121](decisions/0121-animated-dice.md) §2): `player` must be `opening_roll.chooser` (or the admin acting for that seat); `seat` is any seat still in the game, the chooser's own included. Then every library is shuffled and every opening hand dealt (CR 103.3, 103.5, 903.7), the starting seat takes turn 1, `opening_roll` disappears and the mulligan proceeds as before. Writes a `starting_player` line. **Final**: it mints no undo entry. Added in S61. |
| `roll_table_die` | yes | `{ "die": "d6" \| "d20" \| "coin" }` | "Roll a die" ([ADR 0121](decisions/0121-animated-dice.md) §5): rolls a d6 or a d20, or flips a coin, at the table, for the calling player. **Not a game roll**: no effect instructed it (CR 706.1), so it is never a `roll` or `flip` and no "whenever you roll" or "whenever you win a coin flip" ability sees it; it changes nothing but the log, where it writes one `table_roll` line. Legal at any time while the game is active, the opening roll and the mulligan included; refused for an eliminated seat, and with `bad_request` ("a table roll is a d6, a d20 or a coin") for any other `die`. Drawn from its own keyed stream outside the turn counters, so it moves no card's draw, and never replayed by an undo. **One per seat per 2 s**: the next inside that is refused with `bad_request` ("wait for your last roll to land"), so a held-down button cannot push the game's history out of the 200-entry log. Mints no undo entry, and an undo of another action does not erase its line (see `table_roll` below). Bots are never offered it. Added in S61. |
| `set_trigger_order_preference` | yes | `{ "trigger_order": "when_it_matters" \| "always" \| "never" }` (required) | When the game asks this seat to order its triggers (#1968, replacing #1530's checkbox; [ADR 0018](decisions/0018-triggers-on-the-stack.md) amendments of 2026-10-05 and 2026-10-09). Sets the calling seat's own mode (default `when_it_matters`); the admin may set any seat's. `when_it_matters` skips the CR 603.3b `trigger_order` prompt for a batch whose order cannot change the game: identical items (unless they each read their triggering creature's toughness and one copy's life gain could change what another reads, #3021: two Righteous Valkyrie gains), an all-prowess batch (#1511), copies of one source-blind catalog ability with no targets or modes (#1968: two Soul Wardens), or a batch whose items are pairwise independent (#2884, ADR 0018's 2026-10-09 #2884 amendment: each item's declared effect, given its chosen targets, touches nothing another item reads or writes, and nothing on the board reacts to what they do, such as Vivi Ornitier's trigger beside Ugin, Eye of the Storms exiling another permanent). `always` asks for every batch of two or more, those included. `never` never asks: the batch goes on the stack in the order it triggered. Only that seat is affected. The #1530 form `{ "always_ask": boolean }` is still accepted: `true` is `always`, `false` is `when_it_matters`; `trigger_order` wins when both are sent. A setting, not a play: mints no undo entry, an undo of another action does not revert it, it is legal during the opening roll, and it is refused with `bad_request` once the game is not active. Neither key, or an unknown mode, is `bad_request`. The value rides the engine snapshot, so it survives a restart. The client re-sends it whenever its own seat's `trigger_order` disagrees with the local setting. Bots are never offered it. |
| `set_auto_answers` | yes | `{ "rules": [{ "key": string, "answer": "always" \| "never" }] }` (required) | A seat's standing answers to repeated prompts ([ADR 0127](decisions/0127-answering-repeated-prompts-for-you.md) §3, #1961). The list **replaces** the calling seat's rules (an empty list clears them); the admin may set any seat's. Each `key` is a prompt's `auto_answer_key`, and a key with no rule is Ask. Refused with `bad_request` above 100 rules, for a key over 256 bytes, an empty key, a key named twice, an answer that is not `always` or `never`, a bot seat, a missing `rules`, or once the game is not active. A setting, not a play: mints no undo entry, an undo of another action does not revert it, and it is legal during the opening roll. It rides the engine snapshot. The client sends it whenever its own seat's `auto_answers` disagrees with the synced setting `gameplay.autoAnswers`. With a rule in place the server answers that prompt for the seat as its own commit, stamped with the chooser and free to undo, and writes an `auto_answer` log line; see **Automatic answers** below. Bots are never offered it, and the MCP seat does not expose it. |
| `loop_record_start` | yes | — | Asks to record a loop for the calling seat ([ADR 0193](decisions/0193-demonstrate-a-loop-record-once-replay-n-times.md), CR 732.2a). Any seat still in an active game past its opening roll and mulligans may ask, while no recording stands (#4736): priority is not needed, and a prompt may be open, the seat's own partway through a resolution included. The recording begins at the seat's **quiet priority**: holding priority with no prompt open and no trigger waiting. If the seat is there now it begins at once (`loop_recording.status` `"recording"`); otherwise it is **armed** (`"armed"`, with a `loop` log line), captures nothing, survives the step changing, and begins at the next such point. From the beginning on, every action any seat dispatches successfully is a step of the recording, until it is stopped or ends. A recording ends with a `loop` log line when an undo is taken, the step, turn or active player changes after it began, a player leaves, or the game ends. |
| `loop_record_stop` | yes | — | The recorder ends the demonstration. CR 732.2a ends a shortcut's sequence where a player has priority, so the closure check runs at the recorder's quiet priority: at once if they are there, otherwise at the next one (`loop_recording.stopping`, with a `loop` log line), recording every step until then (#4736). If the board came back to where it started (the closure check: same turn, step and active player, the recorder holding priority, the same stack, no prompt open, and every permanent from the start present with the same controller and tapped / face / phased / attached state) the recording is **ready**, with its net change per iteration. If not, it is discarded and the `loop` log line names the first difference. Refused with nothing recorded, and while the recording is only armed. |
| `loop_record_cancel` | yes | — | The recorder discards the recording and withdraws any outstanding proposal and its prompts. |
| `loop_propose` | yes | `{ "count": <int> }` (1–1000) | The recorder proposes `count` more iterations of a ready recording (CR 732.2a), holding priority with no prompt open and the board as the recording left it. Each other seat still in the game is then asked, one at a time in turn order after the proposer, with a blocking `loop_proposal` prompt (CR 732.2b). Once the last has answered, the server replays the sequence through the engine as **one commit**: one snapshot, one undo entry (stamped with the proposer, costing one of their undos), and one `loop` log line. It stops at the first divergence (a step refused, a reference to an object the iteration did not create, a prompt the recording did not see, a board that did not come back, the game ending, or the 20 000-step budget) and rolls back to the end of the last complete iteration. The CR 732 loop breaker sits out while it runs. |
| `resolve_loop_proposal` | yes | `{ "choice_id": "<uuid>", "accept": true }` or `{ "choice_id": "<uuid>", "shorten": { "iteration": <int>, "step": <int> } }` | Answers a `loop_proposal` prompt (CR 732.2b). `shorten` ends the sequence before step `step` (0-based, one of the answering seat's own steps — `loop_proposal.choice_points`) of iteration `iteration` (1–count); a point later than the current end is refused, an earlier one replaces it. The seat that shortened then has priority (or its prompt) at that point. CR 732.2c's "must make a different choice" is not enforced (owner decision 7). |
| `forget_trigger_order` | yes | `{ "key"?: string }` | Forgets a remembered trigger order ([ADR 0018](decisions/0018-triggers-on-the-stack.md)'s eighth amendment, #3016): the one filed under `key` (a trigger-order prompt's `auto_answer_key`, as the `auto_answer` log line carries it), or every one the seat has when `key` is absent or empty. Forgetting a key with nothing filed under it is not an error. Refused with `bad_request` for a key over 8192 bytes, and once the game is not active. The automatic-answer notice's **Ask me next time** sends it with the key, and the game menu's **Forget remembered trigger orders (N)** without one. The calling seat's own memory only (the admin may act for any seat); mints no undo entry, so an undo of a commit made after it keeps the order forgotten. Never offered by the enumerator, so no bot or agent seat sends it. |
| `cancel_assist` | yes | `{ "choice_id"?: "<uuid>" }` | The caster withdraws the request for help an assisted cast is parked on ([ADR 0150](decisions/0150-other-players-pay-any-player-offers-and-assist.md) §4, owner decision 5): the helper's `pay_amount` (`choice_id`, or the caster's one open request when absent) is dropped. Nothing was tapped, paid or moved, so the cast is simply not made. Refused when the caller has no open request. Never a bot move. |
| `outside_play` | yes | — | Names the card a live "play a card you own from outside the game" right (Wish, #3955) will play: opens an `outside_collection` pick over the whole card database with `choose_destination: "play_outside"`, `choose_min` 0 and `choose_max` 1, and the named card is created in `sideboard`, where the right already covers it. Priority holder only, the seat's own. Refused ("no permission to play this card from here") without a live right, for a seat with a sideboard, and while another player makes the seat's decisions. See [Casting or playing a card from outside the game](#casting-or-playing-a-card-from-outside-the-game-3955). |
| `outside_cost_name` | yes | `{ "card_id": "<uuid>" }` | S82 GAP12 (#6479): names the cards an outside-the-game additional cost will exile (Greatest Show in the Multiverse's "exile five instant and/or sorcery cards you own with the same artist and different names from outside the game"), for a seat whose pool is the card database ([ADR 0198](decisions/0198-outside-the-game-is-the-card-database-without-a-sideboard.md)). `card_id` is the spell in the seat's hand. It opens a `choose_word` prompt over the artist vocabulary; the answer opens an `outside_collection` pick (`choose_min` 0, `choose_max` the clause's count, `distinct_names` true) of the cards the clause accepts that have a printing by that artist, and each card named is created in `sideboard` as that printing. The cast then pays with them on `exile_ids`. Priority holder only, the seat's own. Refused ("no permission to play this card from here") for a seat with a sideboard, a card not in hand or without such a cost, while a naming of the same card is open, with 60 or more cards outside the game, and while another player makes the seat's decisions. Offered when the card's `additional_cost.exile_cost_can_name` is true. |
| `declare_attacker` | no | `{ "attacker": "<uuid>", "target": "<uuid>" }` | Marks a battlefield card as attacking the target player. Step-gated to `declare_attackers`; rejects with `bad_request` outside that step. Attacker must be a creature (`type_line` contains "Creature"); rejects with `bad_request` otherwise. Re-declaring the same attacker against a different target overwrites. Caller must control the attacker (admin sessions bypass) — see "controller-only card actions" below. Added in S08; controller gate added in S08.5. Since [ADR 0080](decisions/0080-attack-taxes.md) it also carries the CR 508.1j payment trio — see the attack-tax paragraph below the table. Since #1507 it is refused with `illegal_attack` / `attack_limit` when one more attacker would break a CR 508.1c count limit (Silent Arbiter, Crawlspace). Since #1571 it is refused with `illegal_attack` / `attack_requirement` when it would make a CR 508.1d requirement unobeyable (a goaded creature at its goader while another opponent is open). Since #2462 `legal_moves` offers it only while the active player holds priority: their `pass_priority` ends the declaration, so after it no attack is offered. Since #3621 the declaration is CLOSED once it is locked in (CR 508.1: the active player's pass, or the first state-check that announces it with no CR 508.1d requirement still owed): `legal_moves` offers no further attack and a `declare_attacker` for a creature not yet declared is refused with `bad_request` ("attackers have already been declared this combat"); re-pointing a creature that was already declared is still the sandbox's hand-correction, and `clear_combat` reopens the declaration. Since [ADR 0130](decisions/0130-exert.md) it takes an optional `"exert": true`, the choice to exert the attacker as it attacks (CR 701.43d, 508.1g): it is staged with the attack and paid as the declaration locks in, in the same event batch as the attacks, so the creature won't untap during the attacking player's next untap step. On a creature that can't be exerted as it attacks right now (no such ability, its condition fails, or it was already declared this combat) the action is refused with `bad_request` ("this creature can't be exerted as it attacks"). A creature re-pointed before the lock-in keeps a choice it already staged. Absent or `false` means no. **Enlist (#5658, CR 702.154).** It also takes an optional `"enlist": "<uuid>"`, the creature the attacker enlists as it attacks: staged with the attack and paid as the declaration locks in, when that creature is tapped. The creature must be untapped, a creature the attacker's controller controls other than the attacker, not attacking, without summoning sickness, and not enlisted by another attacker; otherwise, or when the attacker has no enlist or was already declared this combat, the action is refused with `bad_request` ("that creature can't be enlisted by this attacker"). A creature already enlisted can't then be declared as an attacker ("this creature has been enlisted, so it can't attack"). Under a declaration another player chooses, the declarer can't enlist. |
| `declare_attackers` | no | `{ "attackers": [{ "attacker": "<uuid>", "target": "<uuid>" }, ...] }` | Declares a whole attacking set in ONE action — the wire verb behind the client's "attack with all" cluster (#318). Step-gated to `declare_attackers`. Each entry is checked independently and **skipped silently** when the creature is unknown, is not a creature, is tapped, is summoning-sick (CR 302.6), has `defender` (CR 702.3), is already declared this combat, or names a seat that is the creature's own controller / eliminated / nonexistent — one ineligible creature must never sink a wide declaration. Rejects with `bad_request` when the batch is empty, exceeds 256 entries, contains a malformed UUID, or when EVERY entry was skipped. Caller must control every listed creature; a foreign creature rejects the whole batch (authorization is not part of the skip contract). Declared creatures tap unless they have `vigilance` (CR 508.1f / 702.20), emit one `EventAttack` each, and drain through a single state-check pass so simultaneous attack triggers reach the stack together (CR 508.1 / 508.2). Prefer this over looping `declare_attacker`: each action is one undo entry and one broadcast snapshot, so N creatures would otherwise cost N of both against a per-turn undo budget of 1. Added in S31. Since [ADR 0080](decisions/0080-attack-taxes.md) there is ONE exception to the silent-skip contract — the CR 508.1j attack tax is all or nothing; see below. #1507 adds the second: a CR 508.1c count limit (Silent Arbiter, Crawlspace) refuses the whole eligible set with `illegal_attack` rather than choosing which creatures to drop. #1571 adds the third, for the same reason: a set that makes a CR 508.1d requirement unobeyable is refused whole with `illegal_attack` / `attack_requirement`. [ADR 0130](decisions/0130-exert.md) adds `"exert": true` on any `attackers[]` entry, as on `declare_attacker`; an entry the verb would declare whose creature can't be exerted as it attacks refuses the whole set with `bad_request` (an entry skipped as ineligible drops its choice with it). **Enlist (#5658).** An `attackers[]` entry takes `"enlist": "<uuid>"` as `declare_attacker` does; a creature that is also an attacker of the set, or that two entries name, refuses the whole set with `bad_request`. **Banding ([ADR 0224](decisions/0224-banding.md), #5723, CR 508.1e / 702.22c).** An `attackers[]` entry takes `"band": <int>`: the entries that share a positive number attack as one band (absent or `0` is none; a negative number is `bad_request`; a number only one entry carries is no band). Bands are judged on the entries the verb would declare, all or nothing: a band with two or more creatures without banding, or whose creatures name different targets, refuses the whole set with `illegal_attack` / reason `band`, a creature of the band in `card_id` and a sentence ("A band can have only one creature without banding, and Grizzly Bears and Hill Giant both lack it."). `declare_attacker` announces no band, and re-pointing a banded attacker with it takes that one creature out of its band.
| `declare_blocker` | no | `{ "blocker": "<uuid>", "attacker": "<uuid>" }` | Marks a battlefield card as blocking the named attacker. Step-gated to `declare_blockers`. Blocker must be a creature; attacker must exist on the battlefield. Caller must control the blocker. Exactly a one-entry `declare_blockers`, so since #750 it can also be refused for a block COUNT: one creature is not a legal block on a menace attacker and comes back as `illegal_block` / `too_few_blockers` with nothing stored. Send `declare_blockers` for a block that needs several creatures. Added in S08; controller gate added in S08.5; count refusal in S37. |
| `declare_blockers` | no | `{ "blocks": [{ "blocker": "<uuid>", "attacker": "<uuid>" }, ...] }` | Declares a whole block in ONE action (#750, [ADR 0045](decisions/0045-combat-restrictions.md) addendum Decision 13). Step-gated to `declare_blockers`. Exists for a RULES reason, not as a batching convenience: a block COUNT (menace's minimum of two, Hungering Hydra's maximum of one) is a property of the whole declaration, so a two-creature menace block is legal only as a pair and **cannot** be sent as two `declare_blocker` actions — the first would be refused with `too_few_blockers`. **All or nothing**, unlike `declare_attackers`: the set is validated as it will be after the action (each entry's pair legality, then the count bounds for every attacker whose blocker set the action changes, including one that LOSES a re-pointed blocker), and if anything is refused nothing is stored, nothing is announced and the first refusal comes back as `illegal_block`. Rejects with `bad_request` when the batch is empty, exceeds 256 entries, or contains a malformed UUID. Caller must control every listed blocker; a foreign creature rejects the whole batch. An entry naming a creature that is already blocking RE-POINTS it — unless the creature can block more than one attacker (#1706; `block_capacity` / `blocks_any_number` on its card), when it ADDS the attacker while there is room and is refused with `blocker_capacity` once there is none. Like `declare_blocker` the verb only STAGES the pairings — nothing is announced until the declaration is locked in (#830), which since #1279 is when the blocking seat's declaration COMPLETES (see `finish_blocks`). Added in S37. |
| `finish_blocks` | yes | `{ "auto_tap"?: bool, "locked_sources"?: ["<uuid>", …], "phyrexian_life"?: int, "sacrifice_ids"?: ["<uuid>", …], "tap_ids"?: ["<uuid>", …], "return_ids"?: ["<uuid>", …] }` (optional, [ADR 0221](decisions/0221-block-taxes.md); the three id lists are #6190's non-mana cost to block) | Completes `player`'s CR 509.1 block declaration (#1279, [ADR 0045](decisions/0045-combat-restrictions.md) Decision 38) — the "Done blocking" / "No blocks" button. Whatever the seat has staged with `declare_blocker(s)` is its declaration; nothing staged is "declared, none". Step-gated to `declare_blockers`; **not** priority-gated, because nobody holds priority while a defender declares: since #1501 the step parks it (`priority_holder = -1`) from the moment it begins until the last defender still declaring finishes (CR 509.1 — the declaration comes before priority). This verb is therefore how a defender says "done", and it is offered in `legal_moves` as kind `finish_blocks` (AlwaysLegal) to every seat still declaring. Completing announces the seat's staged blocks (the `block` / `becomes_blocked` events and their triggers) and then a `blockers_declared` event, and when it was the last defender still declaring the ACTIVE player receives priority (CR 509.2 / 117.3a) — the post-block window. A defender with no legal block completes "declared, none" as the step begins and is never waited on; a defender who leaves the game while declaring is not waited on either. `pass_priority` by a defender who is still declaring completes their declaration the same way, for the one case in which a declaring defender holds priority (a table restored from before #1501 mid-step, or a player who became a defending player after the step began). Idempotent once declared. Rejects with `bad_request` outside the step, for a seat nothing is attacking ("you are not a defending player this combat"), and — player-scoped — for another seat's `player`. Since #1501 a `declare_blocker(s)` after completion is refused with `illegal_block` / `blocks_declared` (it was a sandbox allowance under #1279). Since #1597 `finish_blocks` is the declaration's CR 509.1c checkpoint, like the defender's `pass_priority` and `advance_step` out of the step: refused with `illegal_block` / `block_requirement` while a creature marked `must_block` stays home. Since #5375 it is also where a CR 509.1d **block tax** (Archangel of Tithes attacking) is paid: the staged blocks are priced as the declaration completes and paid with the optional params — the attack declaration's payment trio, strict (pool only) when absent — and an unpaid finish is refused with `block_tax_unpaid`, nothing spent and the declaration still open with its blocks staged. A pending defender's `pass_priority` pays from the pool or is refused the same way; `advance_step` out of the step takes back blocks the pool cannot pay for. The price is `turn.block_taxes`. Added in S37. |
| `clear_combat` | no | — | Resets `attacking_target` and `blocking_target` on every battlefield card. Not step-gated (escape hatch). Since #4131 only the active player or the priority holder may send it (`bad_request`, "only the active player or the priority holder can do that"); the admin always may. Added in S08. |
| `remove_from_combat` | no | `{ "instance_id": "<uuid>" }` | Takes ONE creature out of combat (#672, CR 506.4) — the per-card sibling of `clear_combat`, and the same state change as an effect that says "remove target creature from combat" (regeneration, #667, and a control change use the one primitive). Clears the creature's `attacking_target` / `blocking_target` and its announcement bookkeeping, so a later re-declaration still fires its attack trigger. Rulings: a removed **attacker**'s blockers stay blocking creatures (their `blocking_target` is kept) but block nothing, and deal and receive no combat damage; a removed **blocker**'s attacker stays blocked (CR 509.1h) and so deals no damage to the player unless it tramples; the removed creature deals and receives no combat damage. Not step-gated. Caller must control the card (admin bypasses); a battlefield card neither attacking nor blocking is refused (the engine's `ErrNotInCombat`), and a card not on the battlefield with `card_not_found`. One undo entry. Not enumerated in `legal_actions` (a sandbox verb). Added in #672. |
| `undeclare_attacker` | no | `{ "attacker": "<uuid>" }` | Takes ONE staged attacker back out of the attack declaration in progress (S82 seam S11-07, CR 508.1c): the rules-side sibling of `remove_from_combat`, for a declaration the engine still stages one creature at a time. Step-gated to `declare_attackers` (`bad_request` otherwise). Caller must control the creature. Refused with `bad_request` ("attackers have already been declared this combat") once the declaration is locked in or when the creature's attack was already announced, and when the creature is not attacking. A creature whose CR 508.1h attack tax was paid as it was staged is refused ("that attacker's attack tax is paid; undo the declaration instead"): the payment is not refunded. Otherwise the creature leaves the declaration and untaps when its declaration tapped it (CR 508.1f), with its staged exert and enlist choices, its band and its defender. `legal_actions` offers it, as a move of kind `undeclare_attack` whose `source` is the attacker and marked `always_legal`, only while an odd declaration under "You can't attack with an odd number of creatures" (Rule with an Even Hand) withholds the active player's pass; that pass is refused with `illegal_attack` / `attack_limit` and the sentence "You can't attack with an odd number of creatures (Rule with an Even Hand)." The client shows it as the card menu's "Take back attack" row. One undo entry. |
| `reveal_card` | no | `{ "card_id": "<uuid>", "to"?: "<player uuid>" }` | Reveals a HAND card to the table, or shows it to one player (#671, [ADR 0028](decisions/0028-admin-context-menu.md) amendment 2026-10-13); the verb behind the hand context menu's "Reveal to table" and "Show to <player>" rows. Without `to` it is a CR 701.20 reveal: every seat (eliminated ones too) becomes a knower and the grouped `reveal_cards` events fire, so the `reveals` frame and banner show it. With `to` the card gains that ONE seat as a knower and nothing else is announced: no reveal frame, and the log reads "P1 revealed a card from their hand to P2" for every viewer, naming the card to nobody (the event is `reveal_cards` with `target` set and no reveal group). The target must be a seated, non-eliminated player other than the owner (refused with `game: that player cannot be shown this card`). The card must be in a hand, else refused (`game: that card is not in a hand`), and `card_not_found` when it is nowhere. Knowledge lasts as long as the card's knower set does: it ends when the card goes to a library or face down in exile, and a move to a public zone makes everyone a knower anyway. The owner sees who else knows each of their hand cards through `known_by_seats` on their own hand `CardView`s (never on anyone else's). Caller must control the card (admin bypasses); one undo entry; not enumerated in `legal_actions` (a sandbox verb). Added in #671. |
| `advance_step` | no | — | **Passes priority until the current step ends** (#914, CR 117.4). Sandbox affordance — does NOT require the caller to hold priority (cf. `pass_priority` which does), but since #4131 the caller must be the active player or the priority holder (the admin always may). Used by the "next step" / "done" buttons so the active player can drive progression without waiting for opponent priority passes. With an EMPTY stack this is one move of the turn cursor and no pass, as it has always been. With anything on the stack it is the passes the rules require first: a step cannot end with objects on the stack, so the server resolves them (each resolution followed by state-based actions, the trigger drain and another priority round) and only then moves the cursor. The drive stops with the cursor unmoved and **no error** — the caller reads the broadcast state — when one of those resolutions raises a blocking prompt, when the CR 732 loop notice goes up, or when the game ends; a prompt that was already open when the action arrived is still refused with `ErrChoicePending` (see the choice gate below). Auto-resolves combat damage on entry to a combat damage step (same hook as `pass_priority`): first-strike damage on entry to `first_strike_damage`, regular damage on entry to `combat_damage`. A step this turn does not have is walked through, not entered — so an advance out of `declare_blockers` lands on `combat_damage` in a combat with no first or double strike in it, and on `first_strike_damage` in one that has (#717); an advance out of `declare_attackers` lands on `end_combat` when nothing attacked, since the declare blockers and combat damage steps are skipped (CR 508.8, #2899). Added in S08; the priority drive in S37. |
| `set_monarch` | optional | — | Designates `player` as the monarch (Conspiracy mechanic). Empty / omitted `player` clears the marker. Since #4131 a seat takes the crown for itself, or releases it / hands it on while it holds it; crowning another seat or clearing a crown you don't wear is `bad_request` (the admin bypasses). Added in S10. Since #375 the engine runs the CR 725.2 end-step draw and combat-damage transfer itself; since #1722 ([ADR 0096](decisions/0096-the-monarch-from-a-card-effect.md)) a manual set is the same write a card's "you become the monarch" makes, so it fires "whenever you become the monarch" triggers and re-reads "as long as you're the monarch" statics, does nothing when `player` already holds the crown, and is refused (`player not found`) for a seat that has left the game. |
| `set_initiative` | optional | — | `player` takes the initiative (CR 726). Empty / omitted `player` clears it. Since #4131 the same rule as `set_monarch`: take it for yourself, or release it while you hold it. Added in S10; since [ADR 0203](decisions/0203-the-initiative-and-dungeons.md) a take by hand is the same take a card makes, so the player ventures into Undercity; clearing ventures nobody. |
| `set_goaded` | no | `{ "instance_id": "<uuid>", "by": "<uuid>" }` | Marks a battlefield creature as goaded by the named player. Empty `by` clears the goad. Added in S10. Since #1571 the goad is enforced: the creature attacks each combat if able and attacks a player other than the goader if able (CR 701.15b), refused as `illegal_attack` / `attack_requirement`. Since #1598 goads stack, one per player (CR 701.15c): a second player's goad is added beside the first, a player who has already goaded the creature refreshes their goad, and each ends as its goader's next turn begins (CR 701.15a). Empty `by` clears every goad on the creature. Since #4131 the creature's controller may set or clear any goad on it; any other seat only goads as itself (`by` is the caller), and clearing is the controller's alone (`you do not control that card`). |
| `set_poison` | yes | `{ "amount": <int> }` | Sets `player`'s poison counter total. Set semantics (not increment) so two stale tabs don't double-count. Clamped at 0 from below. Added in S10. |
| `set_energy` | yes | `{ "amount": <int> }` | Sets `player`'s energy counter total. Same shape and clamp posture as `set_poison`. Added in S10. |
| `set_promise` | no | `{ "from": "<uuid>", "to": "<uuid>", "count": <int> }` | Sets the per-pair "I owe you" promise-token count from `from` → `to`. Set semantics; clamped at 0. Politics scaffold — visual reminder only. Since #4131 only either end of the pair (`from` or `to`) may change it (`bad_request` otherwise). Added in S10. |
| `start_vote` | yes | `{ "topic": "<string>", "options": ["<string>", …] }` | Opens a vote with `player` as initiator; since #4131 `player` must be the caller. At least 2 options required. Rejects with `bad_request` if a vote is already open (clients must `end_vote` first). Added in S10. |
| `cast_vote` | yes | `{ "option": <int> }` | Records / overwrites `player`'s ballot at the given option index. Re-voting overwrites. Added in S10. |
| `end_vote` | no | — | Closes the currently open vote. Since #4131 only the player who called the vote may end it, or any seat once that player has been eliminated or left (`bad_request`, "only the player who called the vote can end it"). Added in S10. |
| `undo` | no | — | Pops the room's most recent pre-mutation snapshot off its undo stack and restores the game state. Bumps `seq` like a normal action so clients see a regular `snapshot` frame. Authorization: a seated caller may only pop an entry whose stored caller matches their own seat (rewinding an opponent's move requires their cooperation — they undo first). Each successful seated undo debits the caller's `Player.UndosRemaining` (refreshed to `Game.Settings.UndoLimit` on entering their untap step; never debited when the limit is `-1`, unlimited — [ADR 0075](decisions/0075-table-settings-and-host-controls.md)). Admin (`?player=` omitted) bypasses both the caller and budget gates. Stack capped at 32 per room. No redo at v1. Errors: `bad_request` for empty stack ("nothing to undo"), cross-player request ("you can only undo your own most recent action"), or exhausted budget ("no undos remaining this turn"). Added in S11. |
| `set_table_settings` | no | a settings patch: `{ "undo_limit"?: <int>, "undo_scope"?: "own" \| "host_any", "starting_life"?: <int>, "commander_damage"?: <int>, "bot_pace"?: "fast" \| "normal" \| "slow", "allow_spawn"?: bool, "free_mulligans"?: <int>, "away_after"?: <int>, "planechase"?: bool, "vanguard"?: bool, "ranks"?: bool, "archenemy"?: <int>, "format"?: "commander" \| "standard", "best_of"?: 1 \| 3, "casual"?: bool }` (`"limited"` is a draft's format and is never chosen, #5440) | Changes the table's settings ([ADR 0075](decisions/0075-table-settings-and-host-controls.md) §2.3). The params object **is** the patch: only the fields present are applied, and a field left out is untouched. **Host or admin only** — the server compares the connection against the table's effective host (`is_host` on the seat, `ws.Room.CanManageTable`) and refuses anyone else with `bad_request` ("only the table host or the server admin may change table settings"). Valid in the lobby and mid-game alike. The whole patch is validated before any of it is applied, so one bad field changes nothing: ranges are `undo_limit` ≥ `-1` (`-1` = unlimited, `0` = no undos), `starting_life` 1..999, `commander_damage` 1..99, and the two enums as listed. **`starting_life` after `start` is rejected** (`bad_request`, "starting life cannot change once the game has started") — the value has already been applied to every seat; use `change_life` to adjust totals. So is **`free_mulligans` after `start`** ("free mulligans cannot change once the game has started"), because the mulligan window opens there (#3387). So is **`planechase` after `start`** ("planechase cannot change once the game has started"), because the communal planar deck is built there ([ADR 0216](decisions/0216-planechase-as-a-table-option.md) §1). So is **`vanguard` after `start`** ("vanguard cannot change once the game has started"), because each seat's vanguard is dealt there ([ADR 0232](decisions/0232-vanguard-as-a-table-option.md) §1); a Vanguard table whose server has no catalogued vanguard card to deal is refused at `start` (409, "a vanguard table needs vanguard cards, and none is available"). So is **`ranks` after `start`** ("rank cards cannot change once the game has started"), because each seat's Rank card is dealt there (seam S7-21); a Ranks table whose server has no catalogued Rank card to deal is refused at `start` (409, "a rank table needs rank cards, and none is available"). **`casual` after `start`** ("the casual option cannot change once the game has started"), because the decks were checked against it (seam S7-32, #6479); in the lobby this verb refuses turning `casual` **off** (`bad_request`, "Casual is turned off in the lobby's table settings"), since it has no seat list to ask whether a seated deck needs it: `PATCH /games/{id}/settings` does that. Turning `planechase` on is refused (`bad_request`, "Planechase is not offered on this server yet") on a server whose `GET /config` does not list `features.planechase` (ADR 0216 owner answer 3: cmd-dev only until the plane card batches land), the same switch `POST /games` and `PATCH /games/{id}/settings` read. An `undo_limit` change refreshes every seat's `undos_remaining` to the new value immediately; a `commander_damage` change is read at the next state-based action check, so lowering it can lose somebody the game at that check. **Not undoable**: the change pushes no entry onto the room's undo stack, and a later `undo` carries the settings forward rather than rolling them back — otherwise lowering the undo limit could be taken back with the undo it was meant to stop. Emits one `settings_changed` event per field that actually changed, and one `settings` log line per event. Deliberately absent from `legal_moves`: a bot never hosts and never changes a table's rules. The HTTP twin is `PATCH /games/{id}/settings` ([docs/lobby.md](lobby.md)). Added in S35. **`format` is never changed by this action** ([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §1): a patch naming the table's own format is a no-op, and one naming another is refused (`bad_request`, "the format is chosen when the table is made"). `PATCH /games/{id}/settings` may change it in the lobby until a seat has a deck. |
| `set_undo_limit` | no | `{ "limit": <int> }` | **DEPRECATED since S35** — a one-field alias for `set_table_settings` (`{"undo_limit": n}`), kept for old clients and `gamecli` scripts. Sets the table's undo limit (`Game.Settings.UndoLimit`, the per-player per-turn undo budget) and immediately refreshes every seat's `UndosRemaining` to the new value. Default is 1. Active games only. **Host or admin only** since [ADR 0075](decisions/0075-table-settings-and-host-controls.md) §2.3 — it was any seated player until S35, which is the behaviour change that ADR exists for. Shares the alias's non-undoable apply path. Negative values clamp to 0 (disables undo): the limit `-1` means **unlimited**, and this legacy verb deliberately cannot select it — unlimited is set through `set_table_settings`. A limit of 0 is kept as written; the game no longer rewrites 0 to the default at start. Emits one `settings_changed` event when the value changes. Added in S11. |
| `cast_spell` | yes | `{ "instance_id": "<uuid>", "from_zone"?: "hand" \| "command" \| "graveyard" \| "exile" \| "library" \| "outside" \| "battlefield", "targets"?: [...], "modes"?: [int...], "x_value"?: int, "distribution"?: { "<uuid>": int }, "hold_priority"?: bool, "split_second"?: bool, "strict"?: bool, "force_cast"?: bool, "paper_payment"?: { "free"?: bool, "mana"?: [{ "color": string, "artifact"?: bool }] }, "auto_tap"?: bool, "locked_sources"?: ["<uuid>", ...], "counter_source_ids"?: ["<uuid>", ...], "counter_counts"?: [int...], "counter_kind"?: string, "counter_kinds"?: [string...], "behold_type"?: string, "chosen_creature_type"?: string }` | S13.1 canonical "play a card from hand" verb (CR 601). Lands route to battlefield (CR 305 special action); other types go to the stack with a fresh metadata entry, the caster retains priority (CR 117.3c). Sorcery-speed gate (sorceries + lands) requires main phase + stack empty + caller is active. Casting from `command` increments the per-commander tax counter (CR 903.8). Caller must hold priority. Targets are `{ "kind": "player" \| "card" \| "self" \| "none", "id"?: "<uuid>" }`. S14: if the card is in the effect catalog with a declared `CardView.target_mode`, the client enters a targeting prompt before sending `cast_spell`; the server re-validates at resolve per CR 608.2b ("countered by game rules" fizzle if every targeted slot is illegal at resolution time). **S15:** `strict` engages the mana-cost gate — server parses `ManaCost` (plus commander tax), rejects with `insufficient_mana` error frame when the pool falls short, deducts on success. Sourced from the client's `gameplay.strictMana` setting, which is on by default since ADR 0118 (settings v19); with it on, a clicked cast is sent with `strict` and `auto_tap` both set, as a dragged one already was. The server's default for a payload with neither flag stays permissive. `force_cast` overrides the gate for one cast (the dock's "Cast anyway" and the "Cast anyway (don't pay)" row) — proceeds permissively without touching the pool. `auto_tap` runs the auto-tapper before the gate, taps the planned permanents, and drops produced mana into the pool — all atomic under one write lock. `locked_sources` excludes specific permanents from the auto-tapper's plan (the modal's lock-tap UI). Plan failure under `auto_tap: true` returns `insufficient_mana` before any cards tap (all-or-nothing). **S21 / #747:** `discard_ids`? and `sacrifice_ids`? pay a catalog card's additional cost (CR 601.2f): `sacrifice_ids` names exactly `additional_cost.sacrifice_options.max` distinct permanents; see **Sacrifice costs of N permanents** below. ADR 0100 §3: a VARIABLE clause on a cast takes the whole list — "sacrifice any number of …" (`min` 0 / `max` 0) any count including none, "sacrifice X …" (`count_from_x`) exactly `x_value` permanents; see **Variable sacrifice costs on a cast** below. **#1727:** a sacrifice that pays an ALTERNATIVE cost (Dread Return's flashback, Fireblast, Demon of Death's Gate) is named in `alt_cost_ids`, never `sacrifice_ids`, and the offer carries `sacrifice_options` instead of `pay_options`; see **A sacrifice as the price** below. **#500:** a land play past the seat's per-turn allowance (CR 305.2) is REJECTED with `bad_request` ("you've already played all the lands you can this turn"). The allowance is not always one — read `PlayerView.land_drops_per_turn` and `PlayerView.lands_played_this_turn` and disable the play before the click rather than only explaining the refusal. **#764:** a target entry may carry `slot` (which target CLAUSE it answers) and `mode` (which entry of `modes` — the mode OCCURRENCE — whose clause list that is). Both default to 0, which is what every single-clause non-modal cast has always meant, and a client that omits them keeps working: the server fills them in by walking the clauses in printed order. **#4497:** a list in which any target sends `slot` or `mode`, `0` included, is read exactly as given: each pick is filed under the clause it names, and a pick that clause refuses is refused, never moved to another clause. A list in which no target sends either is filed by what each pick can target: the first clause, in printed order, it is legal for that still leaves every later clause's minimum reachable. So a skipped "up to one" clause is passed over (Meager Meal with no creature: the player answers clause 1), and a pick legal under two clauses goes under the earlier one. Send them when the card has more than one clause (`CardView.clauses`) or when more than one chosen mode targets, because that is the only way to say which pick answers which question. The browser client stamps every pick. Modes may now REPEAT when `CardView.modes.repeatable` (CR 700.2d, Mystic Confluence) and every chosen bullet may target (CR 700.2c); the order of `modes` is the order they resolve in and the order their targets are asked for, so it is **not** sorted. **S45 / #1330 (CR 702.172a, Spree):** a mode option may carry its own additional cost — `CardView.modes.options[i].cost`, brace notation, present only on a bullet that prints one ("+ {1}{U} — Counter target spell."). Choosing that bullet adds its cost to the total the cast owes (CR 601.2f), on top of the printed cost and every OTHER chosen bullet's — there is no separate announcement for it, the choice is already `modes`. `activated_abilities[i].modes.options[i].cost` mirrors it for the shape's sake, but no printed activated ability charges more for choosing a mode, so it is always absent there today. **S45 / #1590 (CR 601.2b, a conditional mode count):** `CardView.modes.max` (and `activated_abilities[i].modes.max`) is the bound THIS caster is held to right now, not the printed one: Jeska's Will's "Choose one. If you control a commander as you cast this spell, you may choose both instead" stamps `max: 2` for a seat that controls a commander permanent and `max: 1` for everyone else, and the announce gate enforces the same number, read once at announce — a commander that leaves after `cast_spell` does not take a chosen bullet back. `min` does not move. A bystander's public copy of the card shows the printed `max`. No new field. **S45 / #1655 (CR 601.2b / 603.3c):** `min` may now move too. A forced count with no "may" ("If it was kicked, choose both instead", Prophetic Titan's delirium) raises `min` with `max`. A count that reads the caster's own optional costs (Inscription of Ruin's "If this spell was kicked, choose any number instead") stamps `modes.min` / `modes.max` for the cast with no optional cost announced, plus `modes.if_optional_paid: { "min": int, "max": int }` for the cast with the card's optional costs announced. It is absent when paying them changes nothing. The gate reads the `optional_costs` of the same `cast_spell`, because CR 601.2b announces both together. A bystander's copy shows the printed bounds and no `if_optional_paid`. A `mode_pick` prompt's `mode_min` / `mode_max` carry a trigger's forced count the same way; for a "when you cast this spell" trigger they read the spell's own announced kicker. **S10-10 (#6479), Far Out and an additional mode:** while the caster controls Far Out ("Rather than choose the indicated number of modes for spells and abilities you control, you may choose one or more modes. You can't choose any mode more than once."), `modes.min` / `modes.max` (and a `mode_pick` prompt's `mode_min` / `mode_max`) are widened to one up to every bullet. The server accepts the printed count, repeats included where `repeatable` allows them, or one or more DIFFERENT modes; a repeat outside the printed count is refused with `bad_request`. A mode an opponent chooses for the caster's spell (CR 700.2e) is never widened. A spell cast through Your Wish Is My Command's permission may choose one mode more than its count (`modes.max` + 1, no field of its own). A spell that resolves with more modes than it was written for performs each of them in printed order, each with its own targets. No new field. **#787 / #916 (CR 107.4f, CR 601.2b):** `phyrexian_life`?: int is how many of the cost's Phyrexian mana symbols — `{U/P}`, and CR 107.4's ten hybrid Phyrexian symbols `{W/U/P}` … `{G/U/P}` — are paid with **2 life each** instead of mana. It is announced with the cast because CR 601.2b makes "how do you intend to pay each hybrid and Phyrexian symbol" part of announcing the spell; absent (0) pays every symbol with its coloured half. `CardView.phyrexian_symbols` is the ceiling (how many the printed cost prints) and `alternative_costs[i].phyrexian_symbols` the ceiling when that offer is claimed instead, so a client sizes its stepper without parsing a mana string. The engine strikes the symbols a life payment can actually save first, refuses a count larger than the cost prints and a payment CR 119.4 forbids (only down to 0) with `bad_request` before anything is paid, pays the life through the one cost-shaped life path before spending the pool, and plans the auto-tap for the mana half only. `activate_ability` carries the identical field for an activated ability's mana component (#917). **ADR 0103 (CR 709.3, 702.102, 702.127):** every split card casts either half — `face: 1` is the right half — and a Room is a split card too. An aftermath half is refused from any zone but a graveyard, where aftermath itself opens it (`from_zone: "graveyard"`, `face: 1`), and it is exiled as it leaves the stack. `fuse`?: bool casts BOTH halves of a split card with fuse, from hand, with `face` 0 and no `alternative_cost`: the spell pays both halves' costs, its `targets` answer the left half's clauses then the right half's (`slot` numbering runs on across both), and it resolves left then right. `CardView.fused` is the announce surface of that cast. Refused for a card without fuse, from any other zone, and for a card whose halves declare modes or additional costs. `permission_type`?: string (#2167) names the card type a play or cast through a permission that opens one of each type spends — Muldrotha, the Gravetide; Aminatou's Augury — one of the cast surface's `permission_types` for that face. It may be omitted when the face has one type left; with two or more it is required (`choose which card type this uses`), and a type the face lacks, the permission's budget does not name or has spent, or one sent on a cast that spends no such budget is refused. **S82 seam S9-16 (#6479):** a budget may name COLOURS too — `white`, `blue`, `black`, `red`, `green` (Neon Graveyard's "for each color, you may cast a spell of that color from your graveyard"): a spell offers the colours it has that are left, and a colourless spell or a land none. |
| `counter_spell` | no | `{ "instance_id": "<uuid>", "to_zone"?: <ZoneRef> }` | Removes a spell item from the stack and routes its card to `to_zone` (default = owner's graveyard). Covers Counterspell (default), Hinder (`to_zone = library`), Remand (`to_zone = hand`), exile-bound counters. Battlefield + stack rejected as destinations (`bad_request: invalid stack-counter destination`). Caller must hold priority. Added in S13.1. |
| `counter_ability` | no | `{ "instance_id": "<uuid>" }` | Removes an activated / triggered ability item from the stack. Abilities cease to exist on removal (CR 608.2n); no destination needed. Caller must hold priority. Added in S13.1. |
| `activate_ability` | yes | `{ "source_card_id": "<uuid>", "label"?: string, "targets"?, "modes"?, "x_value"?, "distribution"?, "keyword_division"?, "ability_index"?: int, "ref"?: string, "sacrifice_ids"?, "crew_ids"?, "counter_source_ids"?, "counter_counts"?, "counter_kind"?, "counter_kinds"?, "discard_ids"?, "exile_ids"?, "top_ids"?, "return_ids"?, "exile_permanent_ids"?, "unattach_ids"?, "blight_ids"?, "reveal_ids"?, "waterbend_ids"?, "tap_ids"?, "strict"?, "auto_tap"?, "paper_payment"?, "cost_branch"?: int }` | Creates an activated-ability stack item linked to the source card. Same announce-time params as `cast_spell` (minus the source-zone routing). The source card stays in its origin zone; the stack item carries a synthetic ID. Mana abilities are NOT modeled this way (CR 605 — they don't use the stack). Caller must hold priority. Added in S13.1. **With `ability_index`** the payload names a catalog ability (S21 sub-PR 2) and the engine validates and pays the cost: `sacrifice_ids` pays a "Sacrifice a creature" or "Sacrifice two artifacts" component (exactly `activated_abilities[i].sacrifice_options.max` distinct permanents; see **Sacrifice costs of N permanents** below), `crew_ids` pays a crew number (CR 702.122a), and `x_value` is the X announced for an `{X}` in the ability's mana component (CR 602.2b). X is validated at announce — non-negative, zero unless the cost has an `{X}`, and at least the cost's printed floor — then locked onto the stack item, where the ability's effect reads it back. The card's `activated_abilities[i]` carries `demands_x`, `min_x` and `x_slots` so the client knows to prompt, what floor to enforce, and what a given X actually costs. **#625:** `counter_source_ids` (one `<uuid>`) and `counter_kind` pay a "remove N counters" component. The ability's view carries `counter_cost_n` (present means the ability has the component), `counter_cost_kind` (absent means "a counter" of any kind), `counter_cost_self` (the counters come off the source), `counter_cost_label` (the "from" clause, e.g. "a planeswalker you control") and `counter_cost_options: [{ "card_id": "<uuid>", "kinds": [{ "kind": string, "count": int }] }]`. The options list the permanents the viewer controls that could pay right now, most counters first. They come from the non-targeting candidate walk, so hexproof permanents are included, and the field is absent when nothing can pay. Send `counter_source_ids` for the other-permanent form. Omit it for the self form, or send the source's own ID. Send `counter_kind` for the any-kind form. It is optional for a printed kind, and if sent it must match that kind. The removal is paid at announce with the rest of the cost and is never modified by counter replacement effects. It is not a loyalty activation and has no timing restriction of its own. Errors: `not enough counters to pay that cost` when the named permanent holds too few, `you do not control that card` for another player's permanent, and `bad_request` for a payload that names a counter choice the ability has no component for. **#743:** an ability with an activation condition (CR 602.1b: "Activate only if an opponent controls four or more lands", "Activate only during your turn") is refused with `ability's activation condition is not met` while the condition is false, before X, targets or any cost are checked, so nothing is paid. The condition is checked only at activation, never at resolution. When sorcery speed and the condition both fail, the sorcery-speed error is the one returned. **#789:** the counter component grew three more printed shapes, and one payment shape covers all of them. `counter_counts`?: `[int, ...]` is the per-permanent split, parallel to `counter_source_ids`: omit it for a fixed one-permanent cost (the #625 shape, unchanged), send counts totalling exactly `counter_cost_n` for a removal spread across permanents (`counter_cost_among: true` — "Remove two +1/+1 counters from among artifacts you control"), and send the announced count for a removal whose size the activator chooses (`counter_cost_variable: true` — "Remove any number of storage counters"; `counter_cost_n` is then the FLOOR and `counter_cost_max` the most the viewer could name right now). A split payment is validated as a set, like a crew payment: every permanent distinct, controlled by the activator, matching the clause, holding at least the count named against it, and the counts totalling exactly N — any failure refuses the whole activation with no counter removed. **#943:** the last printed shape is an among removal of ANY kind (`counter_cost_among: true` with no `counter_cost_kind` — Tekuthal, Inquiry Dominus' "Remove three counters from among other artifacts, creatures, and planeswalkers you control"), where the parts may differ in kind as well as in count. `counter_kinds`?: `[string, ...]` is the per-permanent kind, parallel to `counter_source_ids`: send it only when the payment actually mixes kinds, and `counter_kind` (one kind for the whole payment) whenever one kind will do — so a payment of one kind is byte-for-byte the shape earlier clients send. If both are sent they must agree, an empty kind in the array is refused, and the set's identity is `(permanent, kind)`: one permanent may appear twice with two different kinds (it pays in both) and never twice with the same one. Nothing new is projected for the shape — a `counter_cost_options` row has always been a (permanent, kind) pair, so the existing option list already answers "which kinds, off which permanent". The other direction is `counter_cost_add` / `counter_cost_add_kind`, a cost that PUTS counters on the source (Devoted Druid's "put a -1/-1 counter on this creature"): nothing is chosen, so there is nothing to send, and `counter_add_blocked: true` means CR 118.3 refuses the activation because the permanent cannot have those counters. Such a cost is never doubled by a counter-doubling replacement — such a replacement applies only to a counter placed by an effect (CR 614.16). `activated_abilities[i].condition_unmet: true` marks an ability whose condition is false right now. It is absent when the ability has no condition or the condition holds, is evaluated with the permanent's controller as "you", and is sent to every viewer (a condition reads only public information). The client greys the row, as it does for `sorcery_speed`. **#917 (CR 107.4f / CR 602.2b):** `phyrexian_life`?: int is how many of the ability's Phyrexian mana symbols are paid with **2 life each** instead of mana — Birthing Pod's `{1}{G/P}`, Solphim's `{1}{R/P}{R/P}`. It is the same field name, meaning and validation `cast_spell` carries, because CR 602.2b asks the activator exactly what CR 601.2b asks the caster and the engine runs one strike-and-pay helper for both. Absent (0) pays every symbol with its coloured half. `activated_abilities[i].phyrexian_symbols` is the ceiling — how many symbols the cost prints — so the client never parses a mana string to size its stepper. The engine strikes the symbols a life payment can actually save first, refuses a count larger than the cost prints, refuses a payment CR 119.4 forbids (a player may pay life only down to 0), and refuses a claim against an ability with no mana component at all; every refusal is `bad_request` with nothing paid. The life is paid through the one cost-shaped life path before the pool is spent, the auto-tapper plans only the mana the activation still owes, and `PaidCost.LifePaid` on the stack item records the printed `Life` component and this together. **#660, widened by #1221:** an ability may function from a zone other than the battlefield (CR 113.6). Cycling and typecycling (CR 702.29a/e) function from HAND, unearth (CR 702.84a), scavenge (CR 702.97a), embalm (CR 702.128a) and eternalize (CR 702.129a) from a GRAVEYARD, and any of them may declare exile or the command zone; all of them reach the client on the card's `zone_abilities` rather than on `activated_abilities` (the field was `hand_abilities` through #660, and was renamed rather than duplicated when the other zones opened); `ability_index` is the ability's index in the card's full list either way, so the payload is unchanged. Activating an ability from a zone it does not function in is refused with `this ability cannot be activated from that zone`, before anything is validated and before anything is paid — a cycling fired at a permanent and a sacrifice outlet fired at a card in hand get the same error. Off the battlefield the card's OWNER is the only player who may activate it (CR 108.4). `discard_ids` pays a discard component: the general "Discard a creature card" clause (`discard_cost_n` / `discard_cost_label` / `discard_cost_options` on the ability's view) names exactly `discard_cost_n` distinct cards from the viewer's own hand, each matching the clause, and none of them the source of a hand activation. Cycling's "Discard this card" (`discard_self: true`) sends NOTHING — the source is the payment — and a payload that names cards for an ability with no discard component is refused. The discard is paid at announce, with the rest of the cost, through the engine's one discard path, so `EventDiscardCard` fires per card and every discard payoff sees it; being a cost it cannot pause, so a commander pitched to one goes to the graveyard, and the CR 903.9a state-based action offers it the command zone afterwards (CR 601.2h / 602.2b, ADR 0115, [ADR 0062](decisions/0062-abilities-and-special-actions-from-the-hand.md)). **#1221:** scavenge, embalm and eternalize pay a second self-cost, `exile_self: true` on the ability's view — "Exile this card from your graveyard". Like `discard_self` it is ADVISORY and sends nothing: the source IS the payment, so there is no pick and no field on the payload, and the keyword's own label spells the clause out. The card is exiled at announce, through the same exit every other move takes and with the same cost-cannot-pause bit, and the ability's effect reads the card back out of exile afterwards. An ability that declares the component on a zone it cannot be paid from is refused at server boot, not at activation. **#1404:** the same `exile_self: true` now also appears on a BATTLEFIELD ability, in `activated_abilities`: "Exile this artifact" (Perpetual Timepiece) or "Exile this creature" (Hanged Executioner). The payload does not change, and nothing is sent for it. The permanent is exiled at announce, so it has left the battlefield before anyone can respond. Leaves-the-battlefield triggers see it; dies and sacrifice triggers do not. A commander exiled this way is asked about the command zone BEFORE anything is paid, as every commander paid as a cost is (#1397): the owner's `optional_replacement` answer makes the activation, which then pays without pausing. **#2028:** `return_self: true` on a BATTLEFIELD ability is "Return this enchantment to its owner's hand" (Gossamer Chains) or "Return Shigeki to its owner's hand". It is advisory like `exile_self`, and nothing is sent for it. **#4000:** `exile_grantor: true` on a granted row is "Exile <the permanent that grants this>" (The Dominion Bracelet's equipped creature): advisory too, the grantor is the row's `granted_by`, and it is exiled at announce. The permanent goes to its OWNER's hand at announce, so it has left the battlefield before anyone can respond; leaves-the-battlefield triggers see it and the ability's effect reads it as it last existed there. A commander that returns itself is asked about the command zone before anything is paid, as every commander returned as a cost is. The source can't also be named in `sacrifice_ids`, `return_ids` or `exile_permanent_ids` (`bad_request`). **#4464/#4465:** `tap_grantor: true` on a granted row is "Tap <the permanent that grants this>" (Fishing Pole's equipped creature): advisory like `exile_grantor`, the grantor is the row's `granted_by`, it is tapped at announce with the ability on the stack, and an already tapped or departed grantor refuses the activation. **#1297:** `exile_ids`?: `["<uuid>", ...]` pays an "Exile N cards from your graveyard" / "Exile a card from your hand" component — Grim Lavamancer's "Exile two cards from your graveyard", Moorland Haunt's "a creature card", Holistic Wisdom's "a card from your hand" — exactly `activated_abilities[i].exile_cost_n` distinct cards from `exile_cost_options`, none of them the source and none also named in `discard_ids`; see **Exile-N-cards costs** below. It is the mana ability's `exile_ids` (#1283) with a second owner. **ADR 0109 §7 (#1902):** `top_ids`?: `["<uuid>", ...]` pays a "Put a card from your hand on top of your library" component (Penance, Leashling) — exactly `activated_abilities[i].top_cost_n` distinct cards from `top_cost_options`, none of them the source and none also named in `discard_ids` or `exile_ids`; an "Exile the top N cards of your library" component and a "Discard a card at random" component send nothing. See **Library costs and random discards** below. **#1208:** `activated_abilities[i].timing_closed: true` says the engine will refuse this activation RIGHT NOW for timing (CR 602.5d's "activate only as a sorcery", CR 606.3's loyalty window), as narrowed or OPENED by any per-player statement on the battlefield — The Wandering Emperor's "as long as she entered this turn, you may activate her loyalty abilities any time you could cast an instant", Leonin Shikari's "you may activate equip abilities any time you could cast an instant". It is the stamp of the one read `activate_ability` and the bot's move enumerator also ask, and it is the field a client greys the row on: `sorcery_speed` beside it is only the ability's PRINTED clause and does not change when a statement opens the window. Absent means the engine has no timing objection, which is every instant-speed ability at every moment; it is never stamped on a mana ability, because CR 605.3a gives one its own window and no timing statement reaches it (a card that stops mana abilities is a BAN and arrives as `cant_activate`). Evaluated once with the permanent's controller as "you" and sent to every viewer, exactly as `condition_unmet` is. **#2697 (CR 702.142a):** `activated_abilities[i].boast_blocked` is `"not_attacked"` or `"used"` on a boast ability ("Activate only if this creature attacked this turn and only once each turn") the engine will refuse right now, and absent otherwise, which is every other ability and every boast ability nothing objects to. `"not_attacked"` means the creature has not attacked this turn; `"used"` means the ability has been activated as many times this turn as the creature may (once, or twice under Birgi, God of Storytelling). It is the stamp of the one gate `activate_ability` and the bot's move enumerator also ask, and the activation is refused with `this creature hasn't attacked this turn, so its boast ability can't be activated` or `this boast ability has already been activated as many times as it can be this turn` before anything is paid. Two values rather than a flag because the halves recover differently, and the client owns the sentence. Public, like `condition_unmet`. **#4527 (CR 702.193a):** `activated_abilities[i].power_up_used: true` is on a power-up ability ("Activate this ability only once") that this permanent has already activated, and absent otherwise. It is the stamp of `Game.PowerUpUsed`, which `activate_ability` and the bot's move enumerator also read; the activation is refused with `this power-up ability has already been activated` before anything is paid. A permanent that leaves and returns is a new object and may activate it again. `charged_mana_cost` already carries the keyword's reduction by the permanent's mana cost on the turn it entered. Public, like `condition_unmet`. **#5221 (CR 602.5b):** `activated_abilities[i].once_used: true` is on an ability that says "Activate only once" without the exhaust keyword (Possessed Goat, Haunted Screen) once this permanent has activated it, and absent otherwise. It is the stamp of `Game.OnlyOnceSpent`, which `activate_ability` and the bot's move enumerator also read; the activation is refused with `this ability can be activated only once, and it has been` before anything is paid. A permanent that leaves and returns is a new object and may activate it again; a change of control does not reset it. It is never stamped `exhausted`, and nothing that watches exhaust abilities sees the activation. Public, like `condition_unmet`. **ADR 0093 (#754):** `ref`? is the row's stable ref (`activated_abilities[i].ref`); a ref that no longer names the row at `ability_index` is refused with `that ability is no longer at that position — the board changed` before anything is paid, and an absent ref is accepted. See **Granted abilities and ability refs** below. **#4566 (ADR 0100 amendment 2026-10-30):** `cost_branch` is the index of the branch of an either/or cost the activator pays (Bullseye, Death Dealer's "Sacrifice an artifact or discard a nonland card"). It is required when the row carries `cost_branches` and refused on any other row; the branch's picks ride the ordinary `sacrifice_ids` or `discard_ids`. `activated_abilities[i].cost_branches[]` has one `{label, payable, sacrifice_label?, sacrifice_options?, discard_cost_n?, discard_cost_label?, discard_cost_options?}` per branch, in the card's order; the discard branch's `discard_cost_options` and its `payable` reach the controller's frame only. **#5184 (CR 701.61a):** a "Forage" cost (Camellia, the Seedmiser) is two branches, `Exile three cards from your graveyard` (with `exile_cost_n: 3`, `exile_cost_label`, `exile_cost_options` and `exile_cost_zone: "graveyard"`, paid on `exile_ids` and public like any graveyard list) and `Sacrifice a Food` (paid on `sacrifice_ids`). |
| `activate_loyalty` | yes | `{ "planeswalker_id": "<uuid>", "label"?: string, "delta": int }` | Applies a planeswalker loyalty ability. Sandbox shape: the engine doesn't model the activation as a proper stack item (deferred to S14+) — `delta` is applied immediately to the planeswalker's `loyalty` counter. Sorcery-speed gated; once-per-turn-per-planeswalker (CR 606.3). Caller must hold priority. Added in S13.1. |
| `announce_trigger` | yes | `{ "source_card_id": "<uuid>", "label"?: string, "targets"?, "modes"?, "x_value"?, "distribution"? }` | Queues a triggered ability for APNAP-ordered drain onto the stack (CR 603.3b). The drain happens at every priority-grant boundary inside the SBA + trigger loop. Sandbox: the player whose card has the trigger announces it manually — auto-fire from card events is the bright line between S13.1 and S14+. Since #4131 a seat announces only as itself (`player` = the caller) and only with a source it controls (`you do not control that card`); a source that has left the battlefield also admits its owner and the player who controlled it as it last existed there (CR 603.3a, 603.10a); the trigger goes on the stack under that player. Added in S13.1. |
| `mark_damage` | no | `{ "instance_id": "<uuid>", "delta": int }` | Adjusts the damage noted on a creature on the battlefield by `delta` (positive to add, negative to remove). Drives the lethal-damage SBA (CR 704.5g). Either sign requires the card's controller (admins / spectators bypass); since #4131 a negative delta is no longer open to opponents. SBA loop fires after the mutation. Cleanup-step turn-based action zeros every creature's marked damage (CR 514.2). Added in S13.1. |
| `add_player_counter` | yes | `{ "name": string, "delta": int }` | Modifies a named player-level counter (poison, energy, experience, rad, plus homebrew names) by `delta`. Negative deltas clamp at zero. Drives the SBA loop after the mutation so 10 poison or future counter-driven losses fire immediately. The legacy `set_poison` / `set_energy` actions stay synchronised with the underlying `Player.Counters` map. Player-scoped: a seated caller may only adjust their own counters; admins bypass. Added in S13.2. |
| `discard_selection` | yes | `{ "card_ids": ["<uuid>", ...] }` | Resolves the cleanup-step interactive discard prompt (S13.4, CR 402.2). Caller must be in `discard_pending`; the count must exactly match the over-max amount; every supplied card ID must live in the caller's hand. Selected cards move to the caller's graveyard, the caller's pending entry clears, and the cleanup hook re-fires so the cursor resumes its auto-advance. Idempotent no-op for callers not in the pending map. Player-scoped. Added in S13.4. |
| `set_max_hand_size` | yes | `{ "value": int }` | Sets the named player's own maximum-hand-size grant (CR 402.2). Default 7; `-1` is no maximum. The grant is stamped when it is set and folded with the battlefield's maximum-hand-size statics in CR 613.11 timestamp order ([ADR 0113](decisions/0113-small-seams-for-the-s58-deck-requests.md) §3), so a permanent that arrives later still applies after it. Sandbox helper. Player-scoped. Added in S13.4. |
| `resolve_choice` | yes | `{ "choice_id": "<uuid>", "card_ids"?: ["<uuid>", ...], "color"?: "W" \| "U" \| "B" \| "R" \| "G" \| "C", "apply"?: bool, "tap_ids"?: ["<uuid>", ...], "order"?: ["<id>", ...], "assignments"?: [{ "blocker_id": "<uuid>", "amount": int }, ...], "trample_to_player"?: int, "creature_type"?: string, "card_name"?: string, "word"?: string, "distribution"?: { "<uuid>": int } }` | Resolves a pending async effect-driven choice (S14, CR 701.9b — "player chooses" discard). Caller must be the `chooser` of the named entry in `GameView.pending_choices`; `card_ids.length` must equal the entry's `count`; every supplied card ID must currently live in the entry's `from_player`'s hand. **ADR 0116:** for `discard_from_hand`, every card ID must also be in the entry's `eligible` list when it has one, and no ID may appear twice; anything else is refused and the entry stays open. **#2115:** `kind` may be `revealed_hand_pick`, the same pick with a variant. `card_ids` may be EMPTY when the entry's `choose_min` is 0 ("you may choose"); otherwise it holds exactly `count` IDs from `eligible`. With `pick_from_graveyard` set, a card may be in `from_player`'s graveyard as well as the hand. With `pick_destination: "exile"` the card is exiled and no `EventDiscardCard` fires, because exiling a card is not discarding it (CR 701.9a). Picked cards move to `from_player`'s graveyard (for `discard_from_hand`), the entry drains from the queue, and an `EventDiscardCard` event fires per card. Distinct from `discard_selection` (S13.4 cleanup, chooser == discarder); `resolve_choice` covers effects where chooser != discarder (Thoughtseize — caster picks from target's revealed hand). **S15:** the entry's `kind` may be `mana_pick` (Birds of Paradise / Arcane Signet); `card_ids` is omitted and `color` carries the chosen single-letter color, validated against the entry's `color_options` slice. The picked color drops into the chooser's mana pool as one `ManaToken`. **S17:** `kind` may be `replacement_order` (CR 616 multi-replacement order prompt — `order` carries the chosen permutation of replacement-effect IDs) or `optional_replacement` (a "may" yes/no — `apply` is the answer). **#1397:** an `optional_replacement` may also be the CR 903.9 question asked BEFORE a cost that moves a commander is paid (since [ADR 0115](decisions/0115-commanders-die.md), only a cost that puts it into a hand or a library: a sacrificed, discarded or exiled commander is paid and then offered by `commander_return`) ([ADR 0013 §5af](decisions/0013-replacement-effects.md#5af-amendment-2026-09-24-a-commander-paid-as-a-cost-is-asked-before-the-payment-not-during-it)). The cast or activation that asked is parked with nothing paid; answering it makes that cast or activation, so the answer can be followed by the spell or ability arriving on the stack. Same payload and same modal; the `chooser` is the commander's OWNER, who may not be the player paying, and `source` is the commander. **S18:** `kind` may be `damage_assignment` (CR 510.1c multi-blocker assignment — `assignments` is the per-blocker amounts, `trample_to_player` is the overflow when the attacker has trample). **#2692:** any split that adds up to `attacker_power` is accepted, in any order, because CR 510.1c divides the damage "as its controller chooses" with no damage assignment order; `trample_to_player` above 0 needs every blocker assigned lethal damage (CR 702.19b). **#1706:** the same kind carries CR 510.1d's division — `damage_assignment.blocker_divides: true`, `attacker_card_id` a BLOCKER that blocks every creature in `blocker_card_ids`, and the chooser its controller. The answer's shape is the same (`assignments` keyed by the attackers' ids); any split that adds up to `attacker_power` is accepted — no lethal-first order — and `trample_to_player` must be 0. **#2956 ([ADR 0147](decisions/0147-auto-assign-combat-damage.md)):** `damage_assignment` also carries the server's canonical split, `legal.CanonicalDamageSplit`, the answer the bots give: `suggested` (`{ assignments: [{ blocker_id, amount }], trample_to_player? }`, this payload's own shape), `lethal` (each blocker's lethal damage, indexed like `blocker_card_ids`: 1 from deathtouch, else toughness less damage marked, never below 1) and `covers_lethal` (the power covers lethal for every blocker; the split then gives each its lethal damage and the rest goes over with trample, or onto the last blocker without). All three are omitempty and only a suggestion: the answer is checked as before. **#3620:** the wire is unchanged, but a text seat (MCP or bot) no longer gets only `suggested` as its legal move: the move list offers `suggested` first and then one `resolve_choice` per other meaningful split (each maximal set of blockers that can all take lethal damage, the remainder on one survivor), labelled with who takes what, so the seat can choose which blockers die. When the power covers lethal for every blocker there is still a single move. The browser pre-fills the prompt with `suggested`, and sends it unasked when `covers_lethal` is set and the player's "Auto-assign combat damage" setting is on. **#4455 (CR 510.1c, Wolverine, Claws Out):** `damage_assignment.as_though_unblocked: true` marks an attacker that "may assign its combat damage as though it weren't blocked". Such a blocked attacker is asked even with a single blocker, and `blocker_card_ids` may be empty (every blocker has left combat). Besides the ordinary division, the answer may put the whole `attacker_power` on what the attacker is attacking: every `assignments` amount 0 and `trample_to_player` equal to `attacker_power`, which owes no blocker lethal damage and needs no trample. Part on the player and part on a blocker is refused unless the attacker has trample; with no blocker left, an answer that assigns nothing is also accepted. The move list offers that split after the canonical one, and the browser never auto-sends `suggested` for such a prompt. **Banding ([ADR 0224](decisions/0224-banding.md), #5723):** `damage_assignment.banding: true` marks a division banding handed to the OTHER player. CR 702.22j: an attacker blocked by a creature with banding has its damage divided by the DEFENDING player among the creatures blocking it (`chooser` is that player, `allow_trample` and `as_though_unblocked` are off, so `trample_to_player` must be 0). CR 702.22k: a blocker (`blocker_divides`) blocking a creature with banding has its damage divided by the ACTIVE player among the creatures it blocks. Both read banding as damage is assigned. `suggested` is then the split that loses the chooser the least, and `covers_lethal` is never set, so the browser never sends it unasked. **#6192 ([ADR 0224 amendment](decisions/0224-banding.md)):** a Defensive Formation division is a banding one (`banding: true`) with `defender_assigns_by` naming the permanent. `damage_assignment.one_creature: true` marks an UNBLOCKED attacker that may assign its combat damage to a creature the defending player controls (Cunning Giant): `blocker_card_ids` are those creatures and `as_though_unblocked` is set; the answer is all of `attacker_power` on exactly one of them, or every amount 0 and `trample_to_player` equal to `attacker_power`. `suggested` is the player answer and `covers_lethal` is never set. **S82 seam S10-19 (#6479):** `damage_assignment.among_defender: true` marks an attacker that "may assign [its] combat damage divided as you choose among defending player and/or any number of creatures they control" (Butcher Orgg), blocked or not. `blocker_card_ids` are every creature the defending player controls, its blockers first, and `trample_to_player` is the share dealt to the DEFENDING PLAYER, never to a planeswalker or battle; `allow_trample` and `as_though_unblocked` are off. Any split that adds up to `attacker_power` is accepted, with no lethal damage owed; a blocked attacker with no blocker left may also assign nothing. `usual_target_card_id`, when set, is the planeswalker or battle the attacker attacks, listed last in `blocker_card_ids` because the attacker is unblocked or has trample: damage on it is the ordinary assignment (all of `attacker_power` when unblocked; for a trampler, lethal damage on every live blocker and the rest on it) and is refused beside any damage to the player or to a creature that is not blocking. `suggested` is that ordinary assignment, `covers_lethal` is never set, and the move list also offers all of it to the player and lethal on each creature with the rest to the player. **S19:** `kind` may be `trigger_prompt` (CR 603.5 "you may" optional triggered ability — `apply` is the answer; the server routes by inspecting the choice's kind, since `optional_replacement` and `trigger_prompt` share the `apply` payload). **[ADR 0197](decisions/0197-optional-triggers-ask-as-they-resolve.md):** it is asked as the ability RESOLVES, not as it triggers: the ability is on the stack (its targets and modes already chosen) and players have passed over it; while the prompt is open the item is the resolving one in `stack_items`. The one exception is miracle's "reveal it as you draw it" (CR 702.94a), still asked as the card is drawn. **S21:** `kind` may be `scry` (CR 701.22 — `bottom` is the looked-at cards going under the library and `top_order` the ones staying on top, listed TOP-FIRST; every looked-at card must appear in exactly one list, because a scry moves all of them). **S22:** `kind` may be `surveil` (CR 701.25 — the same shape with `graveyard` in place of `bottom`) or `look_at_top` ("look at the top N cards of your library, then put them back in any order" — Ponder, Sensei's Divining Top; answered with `top_order` alone, since there is no away lane). The three are the **scry family** and the dispatcher routes them **by the pending choice's `kind`**, not by the payload shape every other `resolve_choice` branch keys off: all three carry `top_order` and `look_at_top` carries nothing else, so no key's presence identifies them. Send the destination key that matches the kind — `bottom` for scry, `graveyard` for surveil, neither for `look_at_top`. **S26:** `kind` may be `choose_creature_type` (CR 614.12 "as this permanent enters, choose a creature type" — Cavern of Souls, Door of Destinies, Vanquisher's Banner, Adaptive Automaton); `creature_type` carries one name from the CR 205.3m vocabulary, validated and normalised server-side and stamped onto the source permanent's named tribe. Routed by presence. **#742:** `kind` may be `choose_color` (CR 105.4 "choose a color" — as a permanent enters, Coldsteel Heart / the Thriving lands, where the answer is stored on the permanent; or while a spell or ability resolves, Wash Out / Oona). It is answered with the same `color` field a `mana_pick` uses, validated against the entry's `color_options` (a subset of W/U/B/R/G, never C), and the dispatcher routes `color` **by the pending choice's `kind`**: the presence of `color` alone no longer says which resolver an answer belongs to. A `mana_pick` entry that carries `color_amounts` mints that many tokens of the picked colour instead of one. Added in S14. **#764:** `kind` may be `mode_pick` (CR 603.3c — a modal TRIGGERED ability's bullet, chosen as the ability is put on the stack, before the CR 603.3d target pick; an optional modal trigger asks its "you may" later, as it resolves, ADR 0197). It is answered with `modes`: the chosen ModeSpec indexes **in the order chosen**, repeats allowed only when `mode_repeatable`. The prompt carries `mode_options` (the oracle bullets), `mode_indexes` (the ModeSpec index each label belongs to — a bullet with no legal target is dropped server-side, so the row index is not the answer), `mode_min`, `mode_max` and `mode_repeatable`. `mode_min` is omitted when it is 0: a "choose up to" prompt, whose empty answer removes the ability (CR 700.2b). **#4617:** a "choose up to X" enters trigger (CR 107.3m) sends the X paid for the spell, capped at the bullets offered, as `mode_max`, and its `reason` names the X ("Choose up to X (X is 2)"); at X = 0 no prompt is sent. The dispatcher routes this kind **by the choice's `kind`**, like `coin_call` and `loop_shortcut`: an index list of zeroes (`[0, 0, 0]` is Mystic Confluence drawing three cards) and the empty list are both ordinary answers, so there is no presence to route on. **#996 ([ADR 0088](decisions/0088-ordered-library-placement.md)):** `kind` may be `put_in_library` — "put these cards on top of / on the bottom of the library in any order" (Brainstorm's put-back, "the rest on the bottom of your library in any order", Aetherspouts' "top or bottom"), the family's fourth member and routed the same way. It is answered with scry's two keys, `top_order` and `bottom`, **both TOP-FIRST** (the first entry of `bottom` is the card nearest the top of the pile that goes under the library; the last is the bottom card). The entry's `placement` says which lanes are open — `top` (`top_order` only), `bottom` (`bottom` only) or `top_or_bottom` (both) — and an answer that puts a card in a closed lane is refused. Every card appears in exactly one list. **#1298:** the entry may also carry `top_count` — EXACTLY how many cards `top_order` must hold (Cream of the Crop's "put one of those cards on top"; any other count is refused) — and `top_depth` — where the top lane lands, counted from the top (2 is Temporal Cleansing's "second from the top"; absent is the top). The chooser need not own the cards: Jace, the Mind Sculptor's +2 and Portent order another player's library, and Hinder's counterer picks the end of the countered spell's owner's library. A scry's `bottom` has always been applied in the order sent, and is top-first by the same rule. **#1210 (CR 614.12, [ADR 0073 amendment 2026-09-22](decisions/0073-optional-additional-costs-and-the-cast-gate.md#amendment-2026-09-22-1210-the-activation-gate-and-the-chosen-card-name)):** `kind` may be `choose_card_name` — "as this permanent enters, choose a card name" (Pithing Needle, Phyrexian Revoker, Sorcerous Spyglass, Meddling Mage, Nevermore), the fourth as-enters choice after creature type, colour and player. `card_name` carries FREE TEXT, not a vocabulary pick like `creature_type`: CR 201.2 lets a player name any card at all, including one this server has never imported, so the engine checks only that it's trimmed, non-empty and under `MaxChosenNameLen` (200 characters) — it never rejects an unrecognised name. The prompt's `name_options` is a convenience suggestion list built from cards in PUBLIC zones only (so it can never leak a hidden card), never a closed set the answer is checked against. Matching a chosen name against a card is case-insensitive and checks every face of a split or transforming card (CR 201.2b), so naming "Fire" also matches "Fire // Ice". Routed by presence, like `creature_type`. **#1997:** an entry whose answer may not be a basic land card's name (Null Chamber's "a card name other than a basic land card name", CR 201.4a) refuses one, with an error that says so, and stays open; its `name_options` leave those names out. Null Chamber asks two such entries, one to its controller and one to the opponent the controller chose. The wire shape is unchanged. **#6097:** an entry with `creature_card_name: true` asks for the name of a creature card (Psychic Paper's "choose a creature card name", CR 201.4b-d, whose answer becomes the equipped creature's name). That one has a vocabulary: the server checks `card_name` against the card database (case-insensitive, any face judged by its own type line), refuses any other name with `bad_request` and leaves the entry open, and stores the database's spelling. Its `name_options` hold only such names, and its chooser may search the database for the rest through `GET /games/{id}/creature-names?choice=&q=` ([lobby.md](lobby.md#get-gamesidcreature-names)). **S82 GAP8 seam S8-03 (#6479):** an entry may instead have a CLOSED vocabulary: "choose a creature card name with an identical mana cost" (Killer Cosplay) or "a legendary creature card name with the same mana value" (Gallery of Legends), whose named card is then copied, so the name must be a C2 catalog card's. Its `name_options` are then exactly the legal names (catalog cards, no hidden information); any other `card_name` is refused with `bad_request` and the entry stays open, and the answer is stored in the list's spelling. The wire shape is unchanged. **S8-35 (#6479):** `word`? answers a `choose_word` entry ("choose an artist", "choose a word": Drawn Together, Meddling Kids, Tainted Monkey). The entry carries `word_vocabulary`: `"artist"` asks for an illustrator the card database credits (a credit naming two, "A & B", credits each); the server checks `word` against that list case-insensitively, refuses any other with `bad_request` and leaves the entry open, and stores the database's spelling. Its `word_options` suggest the artists of the cards in public zones, and its chooser may search the rest through `GET /games/{id}/word-options?choice=&q=` ([lobby.md](lobby.md#get-gamesidword-options)). **S11-04 (#6479):** `"set"` asks for a Magic set by its expansion symbol (Greater Morphling's "the symbol of your choice"): `word` is the set's label, `"<name> (<CODE>)"` ("War of the Spark (WAR)"), or its bare code or name; the server checks it against the sets of the card database's printings, refuses any other the same way, and stores the label. Its `word_options` suggest the sets of the cards in public zones, and the same `word-options` route searches the rest. `"word"` asks for letters only, at least `word_min` and at most `word_max` letters (absent: 1 and 40); anything else is refused the same way. `word_exclude` lists answers the card rules out ("an artist other than Rebecca Guay"). **S82 gap11 k015 (#6479, owner answer Q32 (a)):** an `"artist"` entry may carry `covered_card`, `{ name, mana_cost?, type_line?, oracle_text?, pt? }`: a card in a hand revealed with its artist credit covered, whose artist the chooser is guessing (Squirrel Farm). It is the card as text only, with no image, artist or set, and it is public (every viewer gets it, as every seat saw the reveal); the reveal itself is a `reveal_cards` log line naming the card, with no reveal frame and no seat made a knower of the card's image. Absent once the card has left the hand, and on every other entry. A chosen word is matched case-insensitively and as a whole word against Oracle text, a possessive ("creature's") reading as the word it ends. The answer is logged as a `word_chosen` event (`label` the answer, `card_id` the object it was chosen for). **GAP10 (#6479):** a SECRET word (Hangman's "secretly note a word") is the same `word` entry and the same answer, but it is logged by no event and stored where no view shows it, so only its chooser knows it. **S82 S11-15 (#6479, owner answer Q32 (a)):** `word_vocabulary` may be `"card_facts"`: The Fact Checker's "they tell you its mana cost, type line, power, and toughness". `word` is then four parts joined by ` | ` — a mana cost (`none`, or a run of mana symbols such as `{1}{W}{U}`: colours, `{C}`, `{S}`, `{X}`, generic numbers, hybrid, twobrid and Phyrexian symbols), a type line the card database prints (`none` for none), and a power and a toughness (each a whole number from -99 to 999, or `none`). The server parses it, refuses anything else with `bad_request` and leaves the entry open, and stores and logs it in its canonical spelling. Its chooser searches the type lines through the same `GET /games/{id}/word-options?choice=&q=` route. **ADR 0131 §2 (#2531):** `phyrexian_life`? answers a `pay_unless` prompt for a mana cost (`pay_cost`): with `apply: true`, it is how many of the cost's symbols the chooser pays 2 life each for instead of the mana (a printed `{B/P}`, or a `{B}` under K'rrik, Son of Yawgmoth). The prompt's `phyrexian_symbols` is the ceiling and `phyrexian_granted` how many of those are the grant's. A claim past the ceiling, below 2 life, under a life lock, with `apply: false` or on a non-mana payment is refused with `bad_request` and the prompt stays open; one whose remaining mana cannot be paid is a decline and costs no life. Auto-tap never pays it. |
| `activate_mana_ability` | yes | `{ "card_id": "<uuid>", "ability_index"?: int, "ref"?: string, "sacrifice_ids"?, "counter_source_ids"?, "counter_counts"?, "counter_kind"?, "counter_kinds"?, "discard_ids"?, "exile_ids"?, "exile_permanent_ids"?, "reveal_ids"?, "color"?, "colors"?, "auto_tap"?, "phyrexian_life"?, "x_value"?: int, "cost_branch"?: int, "player_ability"? }` | S15. **#6125:** `x_value` is the X a mana ability with X in its cost announces (CR 107.3a; CR 602.2b via 605.3a). Two cases: Wizard's Rockets' "{X}, {T}, Sacrifice this artifact: Add X mana in any combination of colors", and Springjack Pasture's "{T}, Sacrifice X Goats: Add X mana of any one color. You gain X life", where `sacrifice_ids` must name exactly X permanents. Such a row carries `demands_x: true`. The client asks for X with its X picker, or takes the number of permanents sacrificed. `colors` named up front count the slots at that X. The server refuses `x_value` on a row without X, and below zero. The enumerator offers X = 1 for an {X} row and X = the number sacrificed for a sacrifice-X row. The auto-tapper never plans one. Additive. **#6085:** `reveal_ids` names the cards a "Reveal any number of <quality> cards from your hand" mana ability shows (Rosheen, Roaring Prophet's "{T}: Reveal any number of cards with {X} in their mana cost in your hand. Add {C}{C} for each card revealed this way."): any number of distinct cards from the row's `reveal_cost_options`, none included; the row carries `reveal_cost_any_number: true` and `reveal_cost_label` (public) and `reveal_cost_options` (controller only). The cards are revealed to the table as the ability resolves (CR 605.3b, 701.20a) and stay in the hand; a card not in the options, a repeat, or `reveal_ids` on a row with no such clause is refused before anything is paid. The client opens its discard picker with the verb Reveal; the legal-move enumerator offers one move revealing every option; the auto-tapper never plans the row. Additive. Activates the `ability_index`-th mana ability on a battlefield permanent the caller controls. `ability_index` defaults to 0 (the only ability for basic lands and most rocks). Single code path for catalog-declared abilities (Sol Ring, Arcane Signet, Birds of Paradise — looked up via the `CatalogManaAbilities` hook) and synthetic basic-land abilities (Forest → `{G}`) the engine derives from `TypeLine`. Pays the tap cost (rejects with `bad_request: "card already tapped"` if the source is tapped), then materialises the produced mana: single-color slots drop straight into the controller's pool as one `ManaToken`; multi-option slots (pipe syntax) queue a `mana_pick` PendingChoice for the controller. **#742:** a pipe option may carry a count (`{W3|U3|B3|R3|G3}`, "three mana of any one color"), which queues ONE `mana_pick` with `color_amounts` rather than one pick per mana. Mana abilities don't use the stack (CR 605.3) — synchronous under the write lock. Caller need NOT hold priority (mana abilities are special, CR 605.1a). Player-scoped: caller must control the source. **S21 / #747:** `sacrifice_ids`?: `["<uuid>", ...]` pays a mana ability's "Sacrifice a creature" component (Ashnod's Altar): exactly `mana_abilities[i].sacrifice_options.max` distinct permanents; see **Sacrifice costs of N permanents** below. **#743:** `mana_abilities[i].condition_unmet: true` is the same flag for a mana ability whose activation condition is false right now (Temple of the False God with four lands, Mox Opal without metalcraft). Same evaluation and visibility as `activated_abilities[i].condition_unmet`; the activation is refused with `ability's activation condition is not met` and nothing is tapped or paid. **#844 (CR 903.4f):** `mana_abilities[i].adds_no_mana: true` marks an ability whose printed text says "any color in your commander's color identity" (Command Tower, Arcane Signet, Commander's Sphere, Path of Ancestry) activated by a controller with no commander, or one whose commander's colour identity is colourless (Kozilek, Karn). That quality is undefined or empty, so the ability adds no mana. **ADR 0117 §5:** the flag also marks an ability whose output is computed and computes to no mana right now (a Vivi Ornitier whose power is 0, a Selvala, Heart of the Wilds whose greatest power is 0, an Exotic Orchard with nothing to copy, a Mage-Ring Network with no counters); a static empty declaration is not flagged. In every case the activation is NOT refused (the ability exists and may be activated; it simply does nothing, which is what the rulings on those four cards say), but no mana token is minted and no `mana_pick` is queued. Nothing offers the activation either (the engine still accepts it, CR 605.1a) — the client greys the row on this flag, and the bot's legal-move enumerator and the auto-tapper both skip the source. Absent for every other ability. **#764:** `modes` announces a modal activated ability's bullets (CR 602.2b) in the SAME message as the targets — activating is one indivisible step, so there is no prompt. `activated_abilities[i].modes` is the ModeSpec (same shape as `CardView.modes`) and `activated_abilities[i].clauses` its clause list when it has more than one; the target entries carry `slot` / `mode` exactly as a cast's do. **#789:** a mana ability may carry a COUNTER component, with exactly the field names, meanings and validation `activate_ability` uses — one component with two owners. Vivid Creek's "{T}, Remove a charge counter from this land" sends nothing at all (the self form with a printed kind and count); Mage-Ring Network's "Remove any number of storage counters" sends `counter_counts`. The ability's view carries the same `counter_cost_*` fields an activated ability's does. The auto-tapper only plans such a source when it can both decide and afford the cost — the self form, a printed kind, a fixed count, and enough counters right now — so a Vivid land with no charge counters left is not a five-colour source and is not planned as one. **#943:** `counter_kinds` is accepted here too, with the same meaning — one component, one payment shape, whichever ability kind carries it — though no printed mana ability needs it today. **#1283:** `exile_ids`?: `["<uuid>", ...]` pays an "Exile a card from your hand" component (Cadaverous Bloom) — exactly `mana_abilities[i].exile_cost_n` distinct cards from `exile_cost_options`; see **Exile-a-card costs on a MANA ability** below. **#1443:** `color`?: `"W" \| "U" \| "B" \| "R" \| "G" \| "C"` names the colour a pipe slot adds BEFORE the source is tapped, so no `mana_pick` is queued: the colour is produced straight into the pool, through the same production the answered pick would have used (restrictions, the CR 106.12b window, the slot's amount). `colors`?: `["W", ...]` is the same for an output with several picking slots — one entry per list in `mana_abilities[i].color_options`, in output order (Mystic Gate's `{W|U}{W|U}` takes two). Send one or the other, never both (`bad_request`). The count must match `color_options` and each colour must be in its slot's list, checked before anything is validated or paid; otherwise the activation is refused with `that colour is not one this mana ability can add` and nothing is tapped, paid or produced. Absent is the ordinary activation, unchanged — every picking slot queues its `mana_pick` — and is what the auto-tapper and the bot seats use. See **Colour options on a MANA ability** below. **ADR 0093 (#754):** `ref`? is the row's stable ref (`mana_abilities[i].ref`), checked exactly as `activate_ability`'s is. See **Granted abilities and ability refs** below. **#2215:** `auto_tap`?: `true` lets a MANA component of the cost (Crystal Quarry's `{5}, {T}`, a Signet's `{1}, {T}`) be paid by tapping the caller's other sources for whatever the floating pool is missing, through the same auto-tapper and pool top-up a cast uses (CR 605.3a allows activating mana abilities while paying for one). The source itself and every card another component names are never tapped for it. It is planned before anything is paid, so an unpayable cost is still refused with `insufficient_mana` and nothing tapped; without the flag the mana must already be floating. The web client sends it on every mana activation, and the legal-move enumerator on every move whose ability has a mana component. **ADR 0131 §2 (#2531):** `phyrexian_life`?: how many symbols of the ability's mana component (`mana_abilities[i].mana_cost`) are paid with 2 life each instead of mana, the field `cast_spell` and `activate_ability` use. The row's `phyrexian_symbols` is the ceiling and `phyrexian_granted` how many of those are K'rrik's. Refused with `bad_request` before anything is paid when it exceeds the symbols, when the ability has no mana component, or when the caller cannot pay the life (CR 119.4, CR 119.8, and the ability's own `life_cost` counts toward the total). Auto-tap never claims it. **#4885:** `player_ability`?: `"<uuid>"` in place of `card_id` activates a mana ability the PLAYER has, bound to no card (Channel's "pay 1 life: add {C}" until end of turn): the uuid is `PlayerView.mana_abilities[i].source`, the object that granted it. Sending both is refused. It pays the life (refused with nothing paid when the player can't, CR 119.4) and adds the mana, and is accepted wherever a card's mana ability is. **#5397 (CR 605.1a, CR 701.61a):** `cost_branch`?: the branch of an either/or cost a mana ability pays — forage, Thornvault Forager's "{T}, Forage: Add two mana in any combination of colors". The row carries `mana_abilities[i].cost_branches[]`, the same `{label, payable, sacrifice_label?, sacrifice_options?, exile_cost_n?, exile_cost_label?, exile_cost_options?, exile_cost_zone?}` entries `activated_abilities[i].cost_branches[]` has: branch 0 is `Exile three cards from your graveyard`, paid on `exile_ids` (public, like any graveyard list), branch 1 is `Sacrifice a Food`, paid on `sacrifice_ids`, and a branch the caller can't pay has `payable` absent. `cost_branch` is required on such a row and refused with `bad_request` on any other, before anything is paid; a forage paid records the forage and fires "whenever you forage" triggers. The auto-tapper never activates such a row, so a cast never forages unasked; the legal-move enumerator offers one move per payable branch. |
| `special_action` | yes | `{ "card_id": "<uuid>", "kind": "foretell", "suspend", "plot", "turn_face_up", "unlock", "companion", "ignore_effect", "planar_die", "reveal_agenda", "discard", "end_effect", "pay_to_cancel", "pay_to_prevent", "super_haste", "cast_as", "cast_as_chosen", "play_as_basic_land" or "treat_tokens", "strict"?: bool, "auto_tap"?: bool, "cost"?: "<printed cost>", "door"?: "left" \| "right", "route"?: "mana_cost" \| "morph" \| "disguise", "sacrifice_id"?: "<uuid>", "x_value"?: int, "reveal_id"?: "<uuid>", "discard_id"?: "<uuid>", "return_ids"?: ["<uuid>", ...], "copy_id"?: "<uuid>" }` | A CR 116.2 **special action**: a game action taken without using the stack and without passing priority, so there is no announce, no response window and nothing to respond to. Caller must hold priority; the caller keeps it. `kind` selects the action — `foretell` (CR 702.143a: pay {2} and exile the card from your hand face down, castable on a later turn for its foretell cost), `suspend` (CR 702.62a: pay the suspend cost and exile the card with N time counters), since #1342 `plot` (CR 702.170a: pay the plot cost and exile the card from your hand face up; it becomes plotted, castable without paying its mana cost in its owner's main phase with the stack empty on any later turn — the cast is an ordinary `cast_spell` with `from_zone: "exile"` under the card's granted permission) and, since #1194, `turn_face_up` (CR 708.6: pay a face-down permanent's morph cost and turn it face up). **Where the card is, is per kind:** foretell, suspend and plot act on a card in the CALLER'S OWN HAND, which must print the keyword — or, since #1391, the top card of the caller's OWN LIBRARY when a permanent the caller controls grants the kind there (Fblthp, Lost on the Range: plot a nonland card from the top of your library, for its mana cost or for its own plot cost; a card on top of a library with no such grant is `card not found`; since S8-15, a suspend a card declares in the command zone — Commander Suspend — acts on that card in the caller's OWN COMMAND ZONE, with the commander tax added to its cost). `cost` picks between two offers of the same kind on one card by the offer's printed cost — a Djinn of Fool's Fall on top under Fblthp offers plot for {3}{U} and for {4}{U} — and is omitted to take the first; `turn_face_up` acts on a face-down permanent on the BATTLEFIELD that the caller CONTROLS (CR 708.5), and a permanent someone else controls is reported as `card not found` rather than as a refusal, because a face-down permanent's identity is not theirs to probe. A card that offers no such action is refused with `this card offers no such special action`, before anything is paid — which covers a face-up permanent, a manifested noncreature card (CR 701.40b: it stays face down) and a permanent an effect turned face down whose card prints no morph or disguise either (CR 708.7; since #1209 one that DOES print morph keeps its way back up, because CR 702.37e keys on the card having the ability and not on how the permanent came to be face down). **Timing is per kind, and the engine is the only place it is written down:** foretell any time you have priority during YOUR turn and **legal under split second** (CR 702.61b — a special action is neither a cast nor an activation); suspend any time you could begin to CAST the card, which means sorcery timing for a sorcery, instant timing for an instant or a card with flash, and **not** under split second (CR 702.62c); plot only in your own main phase with the stack empty (CR 702.170a), whatever the card's type or flash says; `turn_face_up` any time you have priority, on any turn, with anything on the stack, and **legal under split second** for the same reason foretell is (CR 702.37c). Outside the window the refusal is `that special action cannot be taken right now`. The cost is mana and nothing else — no targets, no modes, no picker — and `strict` / `auto_tap` behave exactly as they do on `cast_spell`. Mana restricted to casting spells or activating abilities cannot pay for a special action, because it is neither. ADR 0062 Decision 4; #658 / #659 / #1342. **ADR 0103:** `unlock` (CR 709.5e, 116.2m) pays the mana cost of a LOCKED door of a Room the caller CONTROLS on the battlefield and gives the Room that door's unlocked designation. `door` is required for it (two doors can print the same cost) and refused on every other kind. Its window is plot's: your own main phase, stack empty. Mana restricted to casting or activating cannot pay it; mana restricted to unlocking doors can. A door that is already unlocked is `this card offers no such special action`. **ADR 0189 decision 4:** a manifested or cloaked card whose CARD also prints morph, megamorph or disguise may be turned face up either way (CR 701.40c, 701.58c), so `turn_face_up` can be offered twice, possibly at the same price. `route` picks one: `mana_cost` (the manifested creature card's mana cost, CR 701.40b), `morph` (the morph or megamorph cost; only megamorph adds the +1/+1 counter) or `disguise`. Empty takes the first offer, which is the cheaper by mana value and, on a tie, the keyword route; an unknown value is refused by the parser, and `route` on any kind but `turn_face_up` is `invalid parameter`. Every `turn_face_up` row in `special_actions` carries its `route`, and when a permanent has two rows their `label`s name the route ("Turn face up {1}{G} (megamorph, +1/+1 counter)", "Turn face up {1}{G} (mana cost)"); with one row the label is unchanged. **ADR 0172:** `companion` (CR 116.2g, 702.139a) pays {3} and puts the caller's revealed companion from outside the game into their hand. `card_id` is the companion's, read from the caller's `PlayerView.companion`; anyone else's companion is `card not found`. Its window is plot's: your own main phase, stack empty. Once per game: the card never goes back, so a second try is `card not found`. The {3} is generic, so neither mana restricted to casting nor mana that can't pay generic costs (Jegantha's own) pays it. Since #1986 (CR 116.2d, [ADR 0109](decisions/0109-rule-gates-land-types-mana-and-cost-components.md) amendment of 2026-10-23) `ignore_effect` is the seventh kind: "ignore this effect until end of turn" for a static ability that bears on the actor (Damping Engine). `card_id` is the permanent whose effect it is, which the actor need NOT control, and `sacrifice_id` is the permanent the actor sacrifices as the cost, required for this kind and refused on every other; it must be one of the `sacrifice_ids` of the seat's own `ignorable_effects` row for that source. There is no mana, no `strict` and no `auto_tap`, except for a row with a `mana_cost` (#6247, Leonin Arbiter's "Any player may pay {2} for that player to ignore this effect until end of turn"): that ignore names no `sacrifice_id` (sending one is refused) and pays the cost like any other special action's mana, with `strict` and `auto_tap`. It is legal on any turn, with anything on the stack and under split second (CR 702.61b), and writes an `ignoreEffect` record that both the cast gate and the land-play gate read until the turn ends. Refused before anything is paid for a `sacrifice_id` that is missing, not the actor's, or can't be sacrificed (the invalid-parameter error), and when the effect does not bear on the actor (the same "offers no such special action" error every other kind gives). **`planar_die`** ([ADR 0216](decisions/0216-planechase-as-a-table-option.md) §4, CR 901.9) is taken on no card: `card_id` is absent, and one that is sent is refused. It is offered only on a Planechase table, to the active player in their main phase with an empty stack, for `{N}` where N is how many times they have taken it this turn (`planechase.die_cost`). The die is a d6 on its own stream: one face is chaos, one the Planeswalker symbol, four are blank; the Planeswalker symbol triggers the sourceless planeswalking ability (CR 901.8). **`x_value`** (#5249, CR 107.3d): the X for an `{X}` in a `turn_face_up` cost (Aurelia's Vindicator's disguise {X}{3}{W}), chosen as the action is taken and charged as `{X}` generic mana each, exactly as an activation's `x_value` is; `strict` refuses an X the caller cannot pay before anything is spent. Bounded by the same ceiling every announcement has, and `invalid parameter` on a cost with no `{X}` or on any other kind. The X rides `turned_face_up`'s event, so the permanent's own abilities read it (CR 702.168e, 702.37f); the log line names it ("Turn face up {X}{3}{W} for X=2"). The legal move offers the largest affordable X with `value: { kind: "x", min: 0, max }`. **`reveal_id`** (#6249, CR 702.37e): a `turn_face_up` whose morph cost is not mana but "reveal a <colour> card in your hand" (Temur Charger's "Morph—Reveal a green card in your hand") names the card in the caller's hand it reveals. The card must be one of the row's `reveal_options`; it is revealed to the table and stays in hand (CR 701.20b). Required for that offer, and `invalid parameter` when missing, not a matching card in the caller's hand, or sent for any other offer or kind. The offer is made only while the caller's hand holds such a card, so a hand with none is `this card offers no such special action`. The legal move names the first matching card. **`discard_id`, `return_ids`, `copy_id`** (S82, CR 702.37e, CR 708.11): a `turn_face_up` whose morph cost is "Discard a card" (Gathan Raiders) names the card in the caller's hand it discards, one of the row's `discard_options`; one whose morph cost is "Return two Islands you control to their owner's hand" (Fathom Seer) names exactly `return_count` distinct permanents from the row's `return_options` (never the face-down permanent itself), which go to their owners' hands; a row with `return_sacrifices: true` is "Morph—Sacrifice two Mountains" (Skirk Volcanist, S82 #6479), and its `return_ids` are sacrificed instead (only permanents that can be sacrificed are listed). Each is required for its offer and `invalid parameter` when missing, wrong, or sent for any other offer or kind; the offer is made only while it can be paid. `copy_id` is Vesuvan Shapeshifter's "As this creature ... is turned face up, you may choose another creature on the battlefield": one of the row's `copy_options`, or empty for none; the permanent becomes a copy of it until it is turned face down, before any "when this is turned face up" ability looks. The legal move names the first card or permanents that pay, and the creature with the greatest power to copy. Since #6102 ([ADR 0227](decisions/0227-conspiracies-in-the-command-zone-and-hidden-agenda.md)), `reveal_agenda` (CR 702.106c, 116.2j) turns a face-down conspiracy the caller owns in their command zone face up and reveals its chosen name: free, any time the caller has priority; `card_id` is the conspiracy, as `conspiracies` on the caller's seat names it (offered in its `special_actions` only while it is face down). `discard` (CR 116.2e, #6224, Circling Vultures) discards the card from the caller's hand: free, any time the caller could cast an instant (with priority, on any turn, with anything on the stack, but not under split second); the discard is the ordinary one (discard triggers, madness) with `discard_cause` `special_action` on its event. `end_effect` (CR 116.2c, #5781, the licids) ends the effect that made a licid an Aura: `card_id` is the licid on the battlefield, offered only to the player whose ability made the effect (its `special_actions` row, "Pay {B} to end the effect"), whoever controls it now; any time that player has priority, on any turn, under split second too, for the printed cost with mana restricted to nothing. The licid becomes a creature again with its ability back and becomes unattached (an `unattach` event). **#6220:** `kind: "pay_to_cancel"` pays a waiting "… unless they pay {N} before that step" payment (Nafs Asp, Sabertooth Cobra): `card_id` is the delayed trigger's ID, as `PlayerView.pay_to_cancel[].id` lists it; only the player it names may pay, any time they have priority (split second does not stop it), with mana restricted to nothing (the zero spend context). Paying removes the trigger, so nothing happens at that step; once the step has begun the trigger has fired and the payment is refused with `special_action_not_offered`. A row with `next_turn_only: true` (S10-08, super haste's debt) may be paid only during the seat's next turn; before it the payment is refused with `that special action cannot be taken right now`. **S10-08 (#6479), super haste:** `kind: "super_haste"` puts a creature card from the caller's hand onto the battlefield tapped and attacking (Rocket-Powered Turbo Slug's printed super haste; Need for Speed's grant to the creature cards in its controller's hand at speed 4 or higher): `card_id` is the card in hand, offered in its `special_actions` row; free, any time the caller holds priority during their own declare attackers step (split second does not stop it). It is never declared as an attacker. With two or more things to attack, an `option_pick` asks what it attacks. It schedules a delayed trigger at the beginning of the end step of the caller's next turn, "you lose the game", listed on `PlayerView.pay_to_cancel` with `next_turn_only: true` and the card's mana cost ({X} as 0); paying it during that turn removes it, and if it fires unpaid the caller is asked once more, as a `pay_unless`, as it resolves. A card with no mana cost lists no payment. **S82 (#5458, Guardian Angel):** `kind: "pay_to_prevent"` is "until end of turn, you may pay {1} any time you could cast an instant. If you do, prevent the next 1 damage that would be dealt to that permanent or player this turn": `card_id` is the recipient (a permanent's or a player's ID), as `PlayerView.pay_to_prevent[].target` lists it; only the spell's controller may pay, any time they could cast an instant (with priority, on any turn, with anything on the stack, but not under split second), any number of times until end of turn, with mana restricted to nothing. Each payment adds 1 to the charge of that spell's shield on the recipient (a new shield when none is left). A permanent recipient that has left the battlefield is a new object (CR 400.7), and the payment is refused with `special_action_not_offered`. **S82 GAP8 seam S8-25 (#6479), "cast a card as though it were another card":** `cast_as`, `cast_as_chosen` and `play_as_basic_land` are not CR 116.2 special actions but declarations that ride this verb: free, no `cost`, `door` or `route` (each refused as `invalid parameter`), taken while the caller holds priority, on a card the caller could cast from where it is (their hand; their commander in their command zone; a library, graveyard or exile card a stored cast permission of theirs opens), and only while a permission in force says so (Form of the Mulldrifter, Richard Garfield, Ph.D., Fourth Stage of Magic Design, Dakkon Blackblade Avatar). `cast_as` stamps the card as the permission's named card (Mulldrifter); `cast_as_chosen` queues a `card_name` prompt whose `name_options` are the catalog cards with an identical mana cost the permission still allows (never one the source has seen chosen), and the answer stamps the card. A stamped card IS that card (name, cost, types, text, its alternative costs such as evoke) until it is cast: the caller then sends an ordinary `cast_spell` (or plays it as a land). The spell and the permanent it becomes stay that card; anywhere else it is its own card again (CR 400.7). A declaration the caller passes priority on without casting is undone; one whose permission no longer allows the cast ("once per turn" spent, the source gone) is refused at `cast_spell` with `the cast-as permission no longer allows this cast` and undone. `play_as_basic_land` plays the card at once, in the land-play window with a land drop left, as a copy of a basic land card that can produce one of its colours, drawn at random. **S82 GAP12 (#6479), a token treatment:** `treat_tokens` is no CR 116.2 special action either but the standing answer to Bin Chicken's "You may treat Food tokens as though they were Junk tokens and vice versa", which is on by default. `card_id` is the permanent with the static, on the battlefield, which the caller controls (anyone else's is `card not found`); its `special_actions` row reads "Stop treating Food and Junk tokens as each other" while the treatment is on and "Treat Food and Junk tokens as each other" while it is off, and taking it switches it. Free (`cost`, `door` and `route` are `invalid parameter`; `strict` and `auto_tap` are accepted and ignored), any time the caller holds priority, under split second too. The answer is the seat's: while it is on, every Food and Junk check made for that seat (a cost they pay, a choice they make, a count or condition of their spell, ability or static) reads a Junk token as a Food token and a Food token as a Junk token, and the seat's Food tokens have the Junk token's ability and its Junk tokens the Food token's; nobody else's checks change. A `special_action` event with the row's label is logged. |
| `sacrifice_permanent` | yes | `{ "instance_id": "<uuid>" }` | CR 701.21 sacrifice: moves a battlefield permanent to its owner's graveyard and emits `EventSacrifice`, so "whenever you sacrifice a permanent" payoffs fire — distinct from a manual `move_card` to the graveyard, which does neither. Caller must control the card (admin sessions bypass) — see "controller-only card actions" below. `player` must be the permanent's controller: `game.SacrificePermanent` checks that directly (CR 701.21a — only a permanent's controller may sacrifice it), so even an admin session names the real controller in `player` rather than leaving it empty. Sandbox affordance rather than a stack action — deliberately absent from the bot's legal-move enumerator (`internal/legal`), alongside `advance_step` and `activate_loyalty`. Added in S21 sub-PR 1. |

**Compound ward (#2945, ADR 0171):** a `pay_unless` pending choice may carry
`life_cost` beside `pay_cost`. It is mandatory life paid together with mana,
separate from the answer's optional `phyrexian_life` symbol count. The engine
validates the complete mana and combined life payment before charging either.
The computed `life_cost_unpayable: true` marks an unaffordable or locked life
payment; the client disables Pay while keeping decline available. Both fields
are omitted when zero/false. Existing answer payloads are unchanged.

**Poison ward (#4613):** a `confirm` pending choice may carry `poison_cost`, the
poison counters its accept branch gives the chooser (The Serpent Society's
"Ward—Get five poison counters"). It is always payable, so there is no
unpayable twin; the tenth counter loses the game. The accepting move carries
the same number as `cost.poison`. Both are omitted when zero.

**Loop hint (#2040):** a `confirm` pending choice may carry
`decline_ends_loop: true` when accepting would continue a loop the table is
already in. Channel Harm sets it when it is asked to deal damage it prevented
from another Channel Harm. It is a hint for bots: both answers stay legal, and
the field is omitted when false.

**Keep hint (#6713):** a `confirm` pending choice may carry
`accept_keeps_card: true` when its accept keeps a card in the chooser's hand
that the decline puts elsewhere: Sylvan Library's "pay 4 life to keep it". A
bot prices the keep by the room left in its hand. The field is omitted when
false.

**Ordered-top hint (#7410):** a `confirm` pending choice may carry
`accept_shuffles_ordered_top: true` when its accept shuffles a library whose
top cards the chooser has just put in order: "You may shuffle" on Ponder, Omen
and Pondering Mage, "You may have that player shuffle" on Portent and Natural
Selection. A bot declines while the order it set beats a random top. A look
with no reordering (Visions) and a mandatory shuffle don't carry it. The field
is omitted when false.

**Draw hint (#6920):** a `confirm` or `trigger_prompt` pending choice may carry
`accept_draws: N` when its "yes" draws N cards for the chooser: Rhystic
Study's "draw a card?", Solemn Simulacrum's death trigger, Moon-Circuit
Hacker's hit. A bot charges the draw what an opponent's per-draw punisher
takes and declines one its library can't cover. A `pay_unless` whose payment
only draws a card carries it too (#7617: Ghostly Pilferer's "pay {2} to draw a
card?"). The field is omitted when the prompt declares no draw.

**Mill hint (#7175):** a `confirm` pending choice may carry `accept_mills: N`
when its "yes" mills N cards from the chooser's own library: Cemetery
Tampering's "mill three cards?", Barrowgoyf's hit, Shard of Broken Glass. A bot
declines one that would leave its library too short. The field is omitted when
the prompt declares no mill.

**Tap-or-token hint (#7617):** a `confirm` pending choice may carry
`accept_taps: "<instance id>"`, the chooser's own permanent its "yes" taps, and
`decline_tokens: N`, the creature tokens its "no" gives the player who asks:
Charismatic Conqueror's "they may tap that permanent. If they don't, you create
a 1/1". A bot weighs the tap against the token. Both are omitted when the
prompt declares none.

**Hand-exile hint (#7530):** a `confirm` pending choice may carry
`accept_exiles_hand: true` when its "yes" exiles the chooser's whole hand and
then draws `accept_draws` cards: Wheel of Potential's "exile your hand and draw
N cards?", Herigast, Erupting Nullkite's cast trigger. A bot keeps a hand worth
more than the draw. The field is omitted when the prompt declares no exile.

**Decline-draws hint (#6764):** a `choose_cards` pending choice may carry
`decline_draws: N` when choosing nothing draws N cards for the chooser: Hakbal
of the Surging Soul's "you may put a land card from your hand onto the
battlefield. If you don't, draw a card", and Kynaios and Tiro of Meletis' offer
to an opponent of its controller. It goes to the chooser only, like the bounds,
and is omitted when the prompt declares no draw.


`activate_mana_ability` also accepts `tap_ids?: ["<uuid>", ...]` for a
mana ability's `tap_others_options` cost (#758, #5447). This field is
listed with the complete cost shape in **Tap-other-permanent costs** below.

`<ZoneRef>` is `{ "kind": "<zone_kind>", "owner": "<uuid>" }`. Owner is
omitted for shared zones (`battlefield`, `stack`, `exile`). Zone kinds are
`library`, `hand`, `battlefield`, `graveyard`, `exile`, `command`, `stack`.

#### Controller-only card actions (added in S08.5)

`tap`, `untap`, `move_card`, `add_counter`, `set_battlefield_position`,
`declare_attacker`, `declare_attackers`, `declare_blocker`,
`declare_blockers`, `remove_from_combat`, `reveal_card`, and `sacrifice_permanent` are gated on the caller being
the current controller of the named card. (`declare_attackers` and
`declare_blockers` apply the gate to every entry in the batch, and one
foreign creature rejects the whole batch.) A seated player issuing one
of these actions against a card controlled by a different seat receives
an `error` frame with `payload.code = "bad_request"` and
`payload.message = "you do not control that card"`. Admin connections
bypass the gate so a moderator can fix wedged board state. An admin
bound to a seat, their own included, keeps the bypass for `tap`,
`untap`, `move_card`, `add_counter`, `sacrifice_permanent`,
`mark_damage` and `set_battlefield_position` (the admin context menu's
overrides), and plays every other gate, the combat declarations
included, as that seat (ADR 0110 §3). `clear_combat` is the "combat is
wedged" escape hatch for the active player and the priority holder (#4131;
the admin, seated or not, keeps it).

This was deliberately permissive at S08 to support casual cross-seat
play; S08.5 wave 1 tightened it after a 2-player playtest surfaced
players accidentally tapping each other's permanents.

### The attack tax on a declaration (CR 508.1h, [ADR 0080](decisions/0080-attack-taxes.md))

Propaganda, Ghostly Prison and Sphere of Safety make attacking their
controller cost mana. The price is charged by the declaration action
itself, at CR 508.1h, before any creature is staged or tapped — never
as a prompt afterwards.

**Both `declare_attacker` and `declare_attackers` carry the same three
optional payment fields**, the trio `cast_spell`, `activate_ability`
and `special_action` already send:

| field | type | meaning |
|---|---|---|
| `auto_tap` | bool | tap lands for the tax when the mana pool alone cannot cover it, through the same planner and executor a cast uses |
| `locked_sources` | `["<uuid>", …]` | permanents the auto-tapper may not reach for |
| `phyrexian_life` | int | Phyrexian symbols in the tax paid with life instead of mana (CR 107.4f) |
| `sacrifice_ids` | `["<uuid>", …]` | the permanents a NON-MANA cost to attack sacrifices (#6190) |
| `tap_ids` | `["<uuid>", …]` | the permanents it taps |
| `return_ids` | `["<uuid>", …]` | the permanents it returns to their owners' hands |

There is deliberately **no `strict`**. An attack tax waived on paper is
the enchantment played as a blank, so the declaration always charges:
omitting all three fields means "pay out of the mana pool, refuse the
declaration if the pool is short".

**The payment is all or nothing** (CR 508.1j). `declare_attackers`
prices the ELIGIBLE set — what it would actually declare after the
silent skips above — and if that price cannot be paid in full it
declares nothing, taps nothing, announces nothing and returns
`attack_tax_unpaid`. Which attacks to drop when only some are
affordable is the player's choice, made by submitting a smaller batch;
the engine must not make it for them. This is the one exception to
`declare_attackers`' "skip what doesn't fit" contract.

The error frame carries the whole price in `payload.reason` (a cost
string such as `"{2}{2}"`) and the symbols the pool and the tapper
together could not cover in `payload.missing`. Unlike
`insufficient_mana` there is **no override**.

The price is public and the client never re-derives it: it rides
`turn.attack_targets[].tax` (see `TurnView` below) as the per-creature
cost of attacking that target, and the bot enumerator stamps the same
figure per move in `legal_moves[].cost.mana`.

#### A non-mana cost to attack or block (#6190, CR 508.1h / 509.1d)

Exalted Dragon "can't attack unless you sacrifice a land", Hollow
Warrior "can't attack or block unless you tap an untapped creature you
control", Floodtide Serpent "can't attack unless you return an
enchantment you control to its owner's hand". CR 508.1h and CR 509.1d
both allow it: "Costs may include paying mana, tapping permanents,
sacrificing permanents, discarding cards, and so on."

The permanents are the player's choice, so they ride the declaration in
the three id lists above — the same `sacrifice_ids` / `tap_ids` /
`return_ids` a cast and an activation already send, and `finish_blocks`
carries them for the block half. A declaration that owes a cost and
names no permanents is refused with `combat_cost_unpaid`, nothing
staged, tapped, sacrificed or returned; ids sent for a declaration that
owes nothing are refused too, rather than ignored.

What to name is public and server-stated, so the client re-derives
none of it: each creature's `attack_cost` and `block_cost` (see
`CardView`) list one entry per clause with `kind` (`sacrifice`, `tap`
or `return` — which id list the answer goes in), `clause` as the card
prints it, `source`, `count` and the `candidates` that could pay. A
face-down permanent carries neither field: the clause is its own text.

`legal_moves` does **not** offer a declaration that owes one: CR 508.1d
and CR 509.1c say a player is never required to pay a cost to attack or
block, and which land to sacrifice is not a choice the enumerator may
make for a seat. A human declares it from the dock, which asks first.

### Set-level rules on a card-set prompt (#624)

A `search_library` or `choose_cards` prompt can carry a rule about the
chosen cards **as a set**: "two basic lands that share a land type",
"discard two cards unless you discard a creature card". The rule stays
on the server. Nothing new is added to `PendingChoiceView`, because the
prompt's `reason` is already the card's own sentence and says the rule.
A `resolve_choice` that has the right number of cards, all of them
candidates, but breaks the rule gets an `error` frame with `payload.code
= "bad_request"`. The prompt **stays in `pending_choices`**, so the
client leaves its modal open and the player can choose again, and the
modal shows the error's message itself: the board's error toast sits
under the modal's backdrop, so a refusal shown only there is unreadable
while the prompt is open. For
`choose_cards` the message is `"that selection doesn't meet the card's
condition — check its text and choose again"`. (`search_library` still
answers with the generic `"invalid parameter"`.) Every set listed in
`legal_moves` for such a prompt already passes the rule.

### Earlier public permanent choices (#2948)

An ordered `choose_cards` prompt may carry `earlier_choices`, an array of
`{player_id, card_ids}` entries in choice order. These are public selections
made by earlier players, shown to every viewer. Only the current chooser's
prompt is queued. The cards remain on the battlefield until all choices finish;
clients resolve their IDs against the viewer's filtered battlefield. A
face-down card's public selection never reveals its hidden name. The field is
computed from the transient continuation and adds no saved snapshot field.

### One any-player offer for each object (ADR 0187 §2, #3572)

"For each land, destroy that land unless any player pays 1 life"
(Cleansing) is asked as one ordered `choose_cards` leg per player, in
APNAP order from the active player, and nothing is paid until the last
player has answered. A leg is an ordinary `choose_cards` (floor zero; the
answer is the lands the chooser will pay for) that also carries:

- `any_player_offer` with `controller`, `order`, `declined` (the earlier
  players who chose nothing, including a player who was given no leg
  because they can't pay) and `each_life` (the life one land costs).
  `each_life` is absent on every other offer. It is sent to every seat.
- `earlier_choices`, as above: one entry per earlier player who was asked,
  an empty `card_ids` for one who chose nothing.
- `choose_suggested[]` in the chooser's own copy: their lands that no
  earlier player chose, cut to `choose_max`. A default, never a rule. A
  seat that is not the chooser gets neither this nor the options, which
  `choose_cards` withholds from them already.

Every land still there is offered, including ones an earlier player chose:
two players may pay for the same land and each pays. `choose_max` is the
fewest of the lands and `life / each_life`. The leg blocks the table, is
never answered by a standing answer, and a table with one open is not a
restore point. `any_player_offer.each_life` is additive within snapshot v9.

### Where a `choose_cards` pick goes: `choose_destination` (#2680, #3270)

A `choose_cards` prompt may say what happens to the cards it names, in
`choose_destination` (sent to the chooser only, like the bounds):
`"battlefield"` and `"battlefield_tapped"` put the picked hand card onto
the battlefield ("you may put a land card from your hand onto the
battlefield"), and `"cast_free"` is "you may cast a spell from your hand
without paying its mana cost" (Buster Sword, Kari Zev's and Rishkar's
Expertise, Surtland Elementalist, Great Intelligence's Plan, CR 608.2g).
The last one changes what the client does with the answer: the pick opens
a pass-closed, any-timing `{0}` cast permission over the card in hand
(the snapshot after the answer shows it as an `alternative_costs` offer
keyed `granted-cost` with `mana_cost: "{0}"` and `timing_closed` unset),
and the client starts the card's cast chain (targets, modes, X) at once,
with that offer chosen. The holder's next `pass_priority` ends the
permission and the card stays in the hand. An empty `card_ids` answer
casts nothing.

`"cast_free_library"` is the same pick over cards the chooser only
*looked at* on top of their own library ("look at the top six cards of
your library. You may cast a spell from among them without paying its
mana cost", Aetherworks Marvel, #2110). The unpicked cards go to the
bottom of the library in a random order as the answer arrives, and the
picked one stays where it is, now the top card, known to its owner
alone, with a pass-closed `{0}` permission over it: the snapshot after
the answer shows it in the owner's `library.cards` with `castable_here`
set. The client starts its cast chain from the library pile. The
holder's next `pass_priority` ends the permission and sends the card to
the bottom with the rest. No other seat sees the prompt, the cards or
the permission.

`"copy"` (2026-12-23, #6764) is on a `their_permanents` or
`own_permanents` pick whose effect copies one of the permanents it names,
and does nothing else to them (Benthic Anomaly), and on a populate's
`choose_cards` pick (#7150).

`"phase_out"` (2026-12-25, #8313) is a pick whose named permanents phase
out and nothing else happens to them (Ripples of Potential, Change of
Plans; CR 702.26). The candidates an opposing attacker or an opposing
stack item threatens are listed first.

A pick over the cards the chooser owns outside the game (a wish, Extrapolate
the Impossible; [ADR 0191](decisions/0191-a-sideboard-is-the-outside-the-game-pool.md))
declares `choose_destination: "outside"`: the named cards come in from the
chooser's sideboard. Its `options[]` are those cards, sent to the chooser only
(every other seat gets the open prompt and nothing about its cards), and the
answer is the usual `resolve_choice { choice_id, card_ids }`. A pick whose
cards must have different names (Turtles Forever's outside half) carries
`distinct_names: true` (#4962), as the database prompt below does: the picker
disables a second card whose name is already picked, since a sideboard may hold
two cards with one name. The server refuses a repeated name either way. The
flag is derived from the effect's own rule (nothing new is stored), is absent
where a name may repeat, and is sent to the chooser only, like the bounds.

### `outside_collection` — a card from the card database (ADR 0198)

When the chooser's deck seated **no** sideboard, the same effects ask
`kind: "outside_collection"` instead: the player's pool of cards outside the
game is the whole card database, the casual "your personal collection"
([ADR 0198](decisions/0198-outside-the-game-is-the-card-database-without-a-sideboard.md)).
A deck with a sideboard never sees this kind; its pool stays the sideboard,
even once it is empty.

- `collection_options[]` are suggested cards (each a `CardView` with **no**
  `instance_id`, since no card exists yet), the ones the effect's filter
  accepts, cards the engine automates first. `choose_min`, `choose_max` and
  `choose_destination: "outside"` carry the bounds. `distinct_names: true`
  (#4947) marks a pick whose cards must have different names (Turtles
  Forever's up to four legendary creature cards, Extrapolate the Impossible's
  pair): the picker takes each name once. It is derived from the effect's own
  rule, and absent where a name may repeat (Research's "up to four cards",
  Spawnsire of Ulamog), since a player may own two copies. All of it is sent to
  the chooser only; every other seat sees the open prompt and whose it is.
- The chooser may search the whole database for any card the effect would
  accept: `GET /games/{id}/outside/cards?choice=<choice_id>&q=<text>`
  ([lobby.md](lobby.md)).
- The answer is `resolve_choice { choice_id, card_names: ["Card Name", ...] }`,
  by name, routed by kind. An empty or absent `card_names` declines when
  `choose_min` is 0. The server refuses (`bad_request`) a name the database
  does not have, a card the filter refuses, a set its rule refuses ("two cards
  with different names") and a count outside the bounds, and leaves the prompt
  open.
- Each named card is then created as a real card the chooser owns, built the
  way a deck import builds it, and the effect continues exactly as for a
  sideboard pick: a revealed card rides `reveals[]` with `from: "outside"`, and
  the card arrives in the hand. A card the effect leaves outside (Extrapolate the
  Impossible's other card) stays in the owner's `sideboard` list.

### Casting or playing a card from outside the game (#3955)

Two more destinations on the same two prompts (`choose_cards` over the
sideboard, `outside_collection` over the database) say what the effect does
with the picked cards: `choose_destination: "cast_free_outside"` is Spawnsire
of Ulamog's "cast any number of Eldrazi cards you own from outside the game
without paying their mana costs" (`choose_min` 0, `choose_max` up to 100; an
`outside_collection` pick with a ceiling above two may name the same card more
than once, since a player may own two copies, unless it carries
`distinct_names`), and `"play_outside"` is the
pick Wish's right opens (below). The answer is the usual one for the kind. A
Spawnsire pick leaves a **cast permission on each picked card in the
sideboard**, and the effect asks for nothing more.

**Wish** ("you may play a card you own from outside the game this turn") names
no card when it resolves: it stores a standing, one-use, until-end-of-turn
right, and the card is chosen when it is played. `PlayerView.outside_play`
(`{ "source_name": "Wish", "can_name"?: true }`, the owner's own seat only)
says the right is live. With a sideboard every card in `sideboard` carries the
cast surface below and the first one played (a land included) spends the right.
With no sideboard `can_name` is true and the **`outside_play`** action (no
params, priority holder, the seat's own) opens an `outside_collection` pick
with `choose_destination: "play_outside"`, `choose_min` 0 and `choose_max` 1
over the whole card database; answering it creates the card in `sideboard`,
where the right already covers it, and the client starts its cast or land play.
Declining spends nothing. `outside_play` is refused ("no permission to play this card from here") without a live
right, for a seat with a sideboard, and while another player makes the seat's
decisions. It is also a `special_action`-kind move in `legal_moves`
(`type: "outside_play"`), offered to a database-pool seat holding the right with
an empty `sideboard`.

The cast is an ordinary `cast_spell` with `from_zone: "outside"`, taken by the
owner afterwards. It is refused (`card cannot be cast from that zone`) without
a live permission naming the card, and `card not found` for a card that is not
in the caller's own container or while another player makes the caller's
decisions. `"outside"` is also accepted by the auto-tap preview's `from_zone`.

A sideboard card a live permission opens carries the cast surface a graveyard
or exile card does, on its owner's frame only: `castable_here`,
`alternative_costs`, `cast_prices`, `legal_targets`, `clauses`, and an
`exile_play` naming the grant (`cost_override: "{0}"`, `cast_only` and
`closes_on_pass` for Spawnsire's cast; none of them for Wish's right, which is
until end of turn at the card's own cost and timing, a land included). The
free cast closes at the holder's next `pass_priority` and the card stays in
`sideboard`; a card that is cast or played leaves it (CR 601.2a). Cast moves in
`legal_moves` carry `from_zone: "outside"` and a label ending "from outside the
game". The client opens the sideboard tab when it has answered such a pick (no sideboard pile is on the table; ADR 0191, amended 2026-10-19).

**Another player's sideboard (S11-09, Command the Chaff).** "Look at target
opponent's sideboard. You may cast a card from that sideboard without paying
its mana cost" makes the caster alone a knower of every card in that player's
seated sideboard (a deck that seated none has no sideboard to look at) and
opens the ordinary `resolution_cast` prompt over the cards a spell can be made
of: its `options` carry the cards, redacted for every other viewer, and the
cast moves in `legal_moves` carry `from_zone: "outside"` and the card's ID.
The cast is an ordinary `cast_spell` with `from_zone: "outside"`; it is `card
not found` for a card in another player's container that no live permission
of the caller's names.

### Casting a face-down permanent's card from the battlefield (S11-09)

Spellmorph ("You may cast this card face down as a 2/2 creature for {3}. Cast
it any time for its spellmorph cost.", Spellmorph Raise Dead) adds one cast
source: `from_zone: "battlefield"` on `cast_spell` (and on the auto-tap
preview) casts the card under a face-down permanent the caller controls, as the
card it is, for the zone-bound alternative cost the card prints
(`alternative_cost: "spellmorph"`). The permanent leaves the battlefield for
the stack (a `zone_move` from `battlefield` to `stack` and an `ltb` event) and
the spell is face up. Anything else is `card not found`: a face-up permanent, a
permanent someone else controls, or a card that prints no such cast. Such a
permanent's card view carries the cast surface on its controller's frame only
(`castable_here`, `alternative_costs`, `legal_targets`, `clauses`), and cast
moves in `legal_moves` carry `from_zone: "battlefield"`. The face-down
permanent offers no `turn_face_up` (the card is an instant). The client shows a
"Cast <card>" row in the permanent's menu while `castable_here` is set.

`choose_destination: "manifest"` is "manifest N cards from your hand"
(Kozilek, the Broken Reality; Scroll of Fate; [ADR 0189](decisions/0189-the-rest-of-face-down-and-manifest-dread.md)
decision 3): the picked hand cards are put onto the battlefield face down as
2/2 creatures under their owner's control, and the client's confirm verb is
"Manifest". `choose_min` and `choose_max` are both N. A player whose hand holds
N cards or fewer is not asked: they manifest all of them. Every targeted player
gets this prompt at once and nothing moves until all have answered, so no seat
learns another's picks first (CR 101.4a). The answer is the usual
`resolve_choice { choice_id, card_ids }`. The value rides the open
`ChooseDestination` vocabulary, so nothing in the saved snapshot changes.

### The sideboard: `sideboard` and `sideboard_count` (ADR 0191)

A deck's sideboard is the player's pool of cards owned from outside the
game, and it is not a zone (CR 400.11): no move verb reaches it. On
`PlayerView`, `sideboard` is the card list, present **only on the viewer's own
seat** (never for another seat, a spectator, the admin view or the controller of
that seat's turn, CR 723.4), and `sideboard_count` is how many cards the seat
owns outside the game, public like a hand's size. Both are omitted for a seat
with none. A card revealed from it (Extrapolate the Impossible) is public from
then on and rides the ordinary `reveals[]` frame with `from: "outside"`; the
card an effect brings in arrives in the hand with the same `instance_id`.
Nothing about the sideboard is a client action: the zone browser's sideboard tab
is read only.

### Attractions: `attraction_deck_count`, `junkyard` and `attraction_lights` (ADR 0207)

A seat playing with Attractions has a face-down Attraction deck and a face-up
junkyard in the command zone (CR 717.2, 717.6a). On `PlayerView`,
`attraction_deck_count` is how many cards are in the Attraction deck, public
like a library's size, and the cards themselves are on nobody's wire;
`junkyard` is the `CardView`s of the seat's junkyard, public and unredacted for
every viewer. Both are omitted for a seat with none. On `CardView`,
`attraction_lights` is the numbers lit up on an Attraction (CR 717.1), ascending,
redacted with the rest of a hidden card's identity and absent on every other
card. An opened Attraction is an ordinary permanent on the battlefield; the
open, the roll to visit and each visit are told by the zone-move, die-roll and
trigger lines the log already writes. None of this is a client action.

### Contraptions: `contraption_deck_count`, `scrapheap`, `crank_sprocket` and `sprocket` (ADR 0207 amendment, #6479)

A seat playing with Contraptions has a face-down Contraption deck and a
face-up scrapheap in the command zone, three sprockets and a crank counter
(`server/internal/game/contraptions.go`). On `PlayerView`,
`contraption_deck_count` is how many cards are in the Contraption deck, public
like a library's size, with the cards on nobody's wire; `scrapheap` is the
`CardView`s of the seat's scrapheap, public and unredacted for every viewer;
`crank_sprocket` is the sprocket (1-3) the crank counter is on. Each is omitted
for a seat with none. On `CardView`, `sprocket` is the sprocket (1-3) a
Contraption was assembled onto, redacted with the rest of a hidden card's
identity and absent on every other card. Assembling asks the ordinary
`option_pick` prompt ("Sprocket 1" to "Sprocket 3"), and the crank asks an
ordinary `choose_cards` prompt (any number of the Contraptions on that
sprocket); the assembled Contraption is an ordinary permanent, and its entry
and crank triggers are told by the zone-move and trigger lines the log already
writes. Neither is a new client action.

### Stickers and tickets: `sticker_sheets`, `stickers` and `counters.ticket` (ADR 0208)

A seat playing with stickers has three sticker sheets (CR 103.2d). On
`PlayerView`, `sticker_sheets` is `[{ name, scryfall_id?, stickers }]`, public
for every viewer because the sheets "remain revealed" (CR 123.2c), and omitted
for a seat with none. Each sticker is `{ kind, text?, ticket_cost?, in_use? }`:
`kind` is `"name"`, `"ability"`, `"pt"` or `"art"` (CR 123.1), `text` a name
sticker's word or words, an ability sticker's ability or a power and toughness
sticker's `"2/3"` (absent for an art sticker), and `in_use` is set while the
sticker is on an object, so it can't be put on another (CR 123.3). On
`CardView`, `stickers` is the stickers on that object in the order they went
on, each `{ kind, text?, ticket_cost?, sheet? }`, redacted with the rest of a
hidden card's identity and omitted when it has none; the card's name,
abilities and power and toughness already show what they changed. Ticket
counters are a player counter, `counters.ticket`. Putting a sticker on is the
ordinary `choose_cards` and option-pick prompts, and each placement is one
`sticker_placed` log line (`card_id` the object, `choice` what the sticker
says, `label` its kind, `amount` the tickets it cost). None of this is a
client action.

### `untap_choice` — the untap step's own determination (#826, CR 502.3)

`pending_choices` may carry `kind: "untap_choice"`. It is CR 502.3's
first sentence — "the active player determines which permanents they
control will untap" — asked when a card makes it a real decision:
a cap ("players can't untap more than one land during their untap
steps", Winter Orb) or an opt-out ("you may choose not to untap this
during your untap step", Rust Tick).

It carries and is answered exactly like `choose_cards`: `options[]` are
the permanents in question, `choose_min` / `choose_max` bound the pick,
and `resolve_choice { choice_id, card_ids }` names the ones that untap.
The set-level rule above applies — several caps compose, and a set that
breaks one, or that leaves a mandatory untap on the table, comes back
as a `bad_request` with the prompt still open.

Two things differ from `choose_cards`:

- **The options and the bounds reach every seat**, not just the
  chooser. The candidates are tapped permanents on the battlefield,
  which everyone can already see; `choose_cards` hides both because its
  candidates are usually a hand.
- **It opens in a step that grants nobody priority.** `priority_holder`
  is `-1` and the turn cursor sits on `untap` until the prompt is
  answered; `advance_step`, `pass_priority` and `pass_turn` are refused
  while it is open. Answering it untaps the whole determined set at
  once and carries the cursor on to the upkeep in the same frame.

Permanents that *cannot* untap — held by a "doesn't untap" static or a
"next untap step" marker (`CardView.no_untap`) — are never among the
options. A chosen permanent with a stun counter still spends the
counter instead of untapping (CR 122.1d).

### `choose_source` — "a source of your choice" (ADR 0107 §6, #1860, CR 609.7a)

`pending_choices` may carry `kind: "choose_source"`. It is asked as a
damage-prevention shield is made — "The next time a red source of your
choice would deal damage to you this turn, prevent that damage"
(Circle of Protection: Red, Deflecting Palm) — and the rest of the card
waits on it, so it blocks the table.

It carries and is answered exactly like `choose_cards` with a floor and
ceiling of one: `options[]` are the candidates, `choose_min` and
`choose_max` are both `1`, and `resolve_choice { choice_id, card_ids:
[id] }` names the source. The candidates are everything CR 609.7a
allows that has the card's property ("a red source"): permanents,
spells on the stack, face-up cards in a command zone, and cards in a
graveyard or exile that an item on the stack, a waiting prevention or
replacement effect or a waiting delayed trigger refers to. A card in a
hand or a library is never offered. All of them are public, so the
options and the bounds reach every seat. The client captions each one
with its controller and its zone.

The property is checked again when the source would deal the damage
(CR 615.9): if it no longer matches, the damage is dealt and the shield
is not used up.

### `ring_bearer` — choose your Ring-bearer (ADR 0114 §4, #2076, CR 701.54a)

`pending_choices` may carry `kind: "ring_bearer"`. It is asked when the
Ring tempts a player who controls two or more creatures: "choose a
creature you control" becomes their Ring-bearer. With exactly one
creature the server chooses it and says so in the log (owner decision
2); with none, nothing is asked. The rest of the tempting spell or
ability waits on the answer, so it blocks the table. Its `reason` is
`"choose your Ring-bearer"`.

It carries and is answered exactly like `choose_cards` with a floor and
ceiling of one: `options[]` are the chooser's creatures, `choose_min`
and `choose_max` are both `1`, and `resolve_choice { choice_id,
card_ids: [id] }` names the creature. It is not targeting: hexproof,
shroud, protection and ward do not apply. The candidates are battlefield
creatures, so the options and the bounds reach every seat. A candidate
that leaves the battlefield while the prompt is open is taken off it; if
none is left, the prompt is withdrawn and the Ring has still tempted the
player, with no Ring-bearer chosen (CR 701.54d).

### `proliferate` — choose what to proliferate (ADR 0013 amendment 2026-10-07, #2525, CR 701.34a)

`pending_choices` may carry `kind: "proliferate"`. It is asked of the
proliferating player once the proliferate has settled (so "proliferate
twice" asks twice, the second over the board the first answer left), and
the rest of the card waits on it, so it blocks the table. It is only
asked when some permanent or player has a counter.

It carries and is answered like `choose_cards` with a floor of zero:
`options[]` are the battlefield permanents with at least one counter,
`choose_min` is `0` and `choose_max` is the number of candidates,
permanents and seats together. Two fields are specific to the kind:

- `choose_players[]` — the seats that have a counter (player IDs). A seat
  is picked by sending its player ID in the answer's `card_ids`, beside
  the permanents.
- `choose_suggested[]` — the engine's beneficial pick (instance IDs and
  player IDs): everything of the chooser's a counter helps and everything
  of an opponent's one hurts. A default for the client to pre-select, not
  a rule; any subset is a legal answer.

`resolve_choice { choice_id, card_ids: [id…] }` names the picks, and an
empty list is a legal answer ("choose none"). Each pick gets one more
counter of every kind it already has. Counters are on the table, so the
options, the seats and the suggestion reach every seat unredacted.

### `entry_choose_permanents` — other permanents chosen as a permanent enters ([ADR 0170](decisions/0170-choosing-other-permanents-as-a-permanent-enters.md), #1893, CR 614.1c / 614.12)

`pending_choices` may carry `kind: "entry_choose_permanents"`. It is asked
while a permanent is entering and before it is on the battlefield:
"As this creature enters, put a phylactery counter on an artifact you
control" (Phylactery Lich), "As Sin enters, remove all counters from any
number of artifacts, creatures, and enchantments" (Sin, Unending
Cataclysm). The entry waits on it, so it blocks the table. `source` is
the entering card and `reason` is the card's sentence.

It carries and is answered like `choose_cards`: `options[]` are the
battlefield permanents the clause admits (the chooser's own, or anyone's
for "any number of …"), with `choose_min` / `choose_max`. A
"put a counter on an artifact you control" is not a "may", so its floor
is 1; an "any number of" has a floor of 0, and an empty `card_ids` is a
legal answer. `choose_suggested[]` is the card's recommended pick
(proliferate's field): a default for the client to pre-select, not a
rule. The candidates are public permanents, so the options, bounds and
suggestion reach every seat unredacted.

### `entry_exile_to_graveyard` — cards from exile put into graveyards as a permanent enters ([ADR 0170](decisions/0170-choosing-other-permanents-as-a-permanent-enters.md) amendment 2026-11-30, #5458, CR 614.1c / 614.12)

`pending_choices` may carry `kind: "entry_exile_to_graveyard"`. It is asked
while a permanent is entering and before it is on the battlefield: "As
this creature enters, you may put two cards your opponents own from exile
into their owners' graveyards. If you do, this creature enters with four
+1/+1 counters on it" (Ulamog's Despoiler). The entry waits on it, so it
blocks the table. `source` is the entering card and `reason` is the
card's sentence.

It carries and is answered like `choose_cards`: `options[]` are the cards
in exile the clause admits, `choose_min` is 0 and `choose_max` is the
clause's count. The only legal answers are an empty `card_ids` (the
decline) and exactly `choose_max` cards; a partial set is refused. The
candidates are in the shared exile zone, so the prompt is not redacted
beyond the per-card knower filter.

### `entry_exile_from_graveyard` — exile exactly X cards from your graveyard as a permanent enters ([ADR 0170](decisions/0170-choosing-other-permanents-as-a-permanent-enters.md) amendment 2026-12-01, #5458, CR 614.1c / 614.12)

`pending_choices` may carry `kind: "entry_exile_from_graveyard"`. It is
asked while a permanent is entering and before it is on the battlefield:
"As this creature enters, exile X creature cards from your graveyard. If
you can't, put this creature into its owner's graveyard instead"
(Frankenstein's Monster). The entry waits on it, so it blocks the table.
`source` is the entering card and `reason` is the card's sentence.

It carries and is answered like `choose_cards`: `options[]` are the cards
in the chooser's own graveyard the clause admits, and `choose_min` ==
`choose_max` == X. It is not a "may": only exactly X cards are accepted.
With fewer than X candidates the server never asks (the permanent goes to
its owner's graveyard). A graveyard is public, so every seat sees it.

### `entry_exile_from_graveyard_or_hand` — you may exile a card from your graveyard or hand as a permanent enters (S82 GAP12, #5465, CR 614.1c / 614.12)

`pending_choices` may carry `kind: "entry_exile_from_graveyard_or_hand"`.
It is asked while a permanent is entering and before it is on the
battlefield: "As Werewhat enters the battlefield, you may exile a creature
card from your graveyard or hand. If you do, that card becomes this
creature's back face ..." (Werewhat). The entry waits on it, so it blocks
the table. `source` is the entering card and `reason` is the card's
sentence.

It carries and is answered like `choose_cards`: `options[]` are the cards in
the chooser's own graveyard and hand the clause admits, `choose_min` is 0
and `choose_max` is 1. The empty answer declines. Its candidates include
cards in a hand, so every other seat gets it as a `choose_cards` pick over
a hand is sent: no `options`, zero bounds, only that it is open and whose it
is.

### `entry_counter_kind` — the counter one card buys as a permanent enters ([ADR 0170](decisions/0170-choosing-other-permanents-as-a-permanent-enters.md) amendment 2026-12-01, #5458, CR 614.12 / 122.1a)

`pending_choices` may carry `kind: "entry_counter_kind"`, asked after an
`entry_exile_from_graveyard` answer, once per card exiled: "for each
creature card exiled this way, this creature enters with a +2/+0, +1/+1,
or +0/+2 counter on it". `pick_options[]` are the counter kinds, each
`label` the counter's name (`"+2/+0"`); `count` is how many cards are still
to answer for, this one included. Answer with
`resolve_choice { choice_id, option_index }`; the question is asked again
with `count` one lower until it reaches zero, and then the permanent
enters with every chosen counter. It blocks the table.

### `graveyard_order` — reorder your graveyard as you choose ([ADR 0088](decisions/0088-ordered-library-placement.md) amendment 2026-11-30, #5458, CR 404.2)

`pending_choices` may carry `kind: "graveyard_order"`: "then reorder your
graveyard as you choose" (Fossil Find). `options[]` is the chooser's whole
graveyard, topmost first. It is answered like `look_at_top`:
`resolve_choice { choice_id, top_order: [id…] }`, top-first, naming every
card in `options` exactly once; anything else is refused and the prompt
stays open. A graveyard is public, so every seat sees the same options.
It blocks the table.

### `redistribute_life` — redistribute any number of players' life totals (#5537, CR 119.5, CR 119.7, CR 119.8)

`pending_choices` may carry `kind: "redistribute_life"`: "Redistribute any
number of players' life totals" (Reverse the Sands). `choose_players` is
every player still in the game, in seat order, and `choose_suggested` is
the engine's recommended answer in the answer's own shape (the chooser
takes the highest total, its holder takes the chooser's). Answer with
`resolve_choice { choice_id, life_from: [player id…] }`: `life_from[i]` is
the player whose life total `choose_players[i]` receives, naming each of
`choose_players` exactly once. A player given their own total back is not
chosen, so the identity (`life_from` equal to `choose_players`) is always
an answer. Anything that is not such a permutation is refused, as is one
that would raise the total of a player who can't gain life, lower the
total of one who can't lose life, or change the total of one whose life
total can't change; the prompt stays open. Each changed player gains or
loses the difference. Life totals are public, so every seat sees the
prompt's players and suggestion. It blocks the table; if the chooser
leaves the game it is dropped and nobody's total changes.

### `divide_shield` — which damage a charged shield prevents (ADR 0108 §7, #1904, CR 615.7)

`pending_choices` may carry `kind: "divide_shield"`. It is asked when a
charged prevention shield — "prevent the next 3 damage that would be
dealt to any target this turn" (Mending Hands), "the next 3 damage that
a source of your choice would deal to you and/or permanents you control"
— would meet two or more damage events dealt at the same time (one
damage instance) for more than the charge it has left. The protected
player (or the controller of the protected permanent) chooses which of
that damage the shield prevents, before any of it is dealt; the damage
waits on the answer, so it blocks the table. When the charge covers all
of it, nothing is asked.

It carries `divide_shield: { label?, charge, entries: [{ id, source_id,
source_name?, target_id, target_name?, target_is_player?, amount,
combat? }] }`: one entry per source and recipient, `amount` being the
damage as it would be dealt before any other replacement. It is answered
with `resolve_choice { choice_id, distribution: { <entry id>: share } }`,
each share between 0 and its entry's `amount` and the shares adding up
to exactly `charge` (every 1 damage the shield can prevent, it does). An
entry given nothing is not prevented at all; an entry given N has at
most N prevented. Damage that can't be prevented is never an entry. If
the chooser leaves the game, the shield is divided in the order the
damage was opened and the damage is dealt.

### `entry_reveal_from_hand` — a card choice inside an entry replacement (#1198, CR 614.1c)

`pending_choices` may carry `kind: "entry_reveal_from_hand"`. It is the
reveal-land cycle's own sentence, asked as the permanent enters:

> "As this land enters, you may reveal an Island or Swamp card from
> your hand. If you don't, this land enters tapped."   — Choked Estuary

It carries and is answered exactly like `choose_cards`: `options[]` are
the cards in the revealer's hand that the land's clause admits,
`choose_min` / `choose_max` bound the pick (always `0` / `1` for every
printed card today), and `resolve_choice { choice_id, card_ids }` names
what is revealed. **An empty `card_ids` is the decline**, and it is
always accepted — the floor is zero, so this prompt can never be left
without a legal answer.

Three things are worth saying out loud:

- **The permanent has not entered.** The CR 614 pipeline is suspended
  on the answer, so while the prompt is open the land is still in its
  owner's hand, nothing is on the battlefield, and no ETB trigger has
  fired. The answer decides HOW it enters — untapped if something was
  revealed, tapped if not — rather than fixing it up afterwards. Like
  every prompt that pauses an entry, it blocks the table:
  `advance_step`, `pass_priority` and `pass_turn` are refused while it
  is open.
- **The options and the bounds reach the CHOOSER ONLY**, exactly as
  `choose_cards`' do and unlike `untap_choice`'s. The candidates are
  cards in a hand, and HOW MANY of them match the land's clause is
  itself information about that hand. Other seats see that a choice is
  open and whose it is, and nothing else.
- **What was revealed arrives afterwards, as an ordinary reveal.** The
  answer produces the same grouped reveal frame any other reveal does
  (CR 701.20): every seat becomes entitled to read that card for as
  long as it stays where it is. Nothing moves — a reveal is not a zone
  change (CR 701.20b) — so the card is still in hand when the land has
  finished entering.

### `entry_controller` — choosing who a permanent enters under (ADR 0102, CR 614.12a)

`pending_choices` may carry `kind: "entry_controller"`. It is the
question behind "This enchantment enters under the control of an
opponent of your choice" (Captive Audience, Pendant of Prosperity),
asked as the permanent would enter.

- **The options are seats.** They ride `pick_options`, exactly as a
  player-choosing `option_pick`'s do: one entry per opponent of the
  chooser still in the game, in turn order starting after the chooser,
  each with `player` set to the seat and `label` to its name.
- **The answer is `resolve_choice { choice_id, option_index }`**, the
  same payload `option_pick` takes. Every offered seat is a legal
  answer.
- **`control_purpose`** is `"harm"` (the permanent hurts whoever
  controls it) or `"benefit"` (it helps them). It is a reading of the
  card's own text, and the client uses it only for wording.
- **`"tribute"`** (CR 702.104a, #6251) is the same prompt for tribute's
  "choose an opponent": the permanent enters under its controller as
  usual, and the chosen opponent is then asked, as an
  `optional_replacement`, whether to put the N +1/+1 counters on it.

The permanent has not entered while the prompt is open: the CR 614
pipeline is suspended on the answer, nothing is on the battlefield and
no ETB trigger has fired. Like every prompt that pauses an entry, it
blocks the table. The permanent then lands under the chosen seat — it
was never under the chooser, so no control-change line is written — and
the choice is narrated as `choose_controller`.

There is no prompt when the choice is forced: with one eligible opponent
(every two-player game) that opponent is used, and an entry that cannot
pause uses the first opponent in turn order after the chooser. An
offered seat that leaves the game comes off the open prompt.

### `turn_skip_order` — which skip takes an extra turn (ADR 0188 Decision 12, CR 616.1)

`pending_choices` may carry `kind: "turn_skip_order"`. It is asked when a
player owes "skip your next turn" (Magosi, the Waterveil) and an
extra-turn skip (Trouble in Pairs, Ugin's Nexus, Gerrard's Hourglass
Pendant) applies to the same extra turn as it would begin. Both are
replacement effects on one event, and the affected player chooses which
applies (CR 616.1). The turn is skipped either way; the question is only
which effect is used up. With only one of the two applying, nobody is
asked.

- **The turn change waits on it.** `turn.between_turns` is true, nothing
  of the next turn has begun, and `pass_turn`, `advance_step`,
  `pass_priority` and `end_turn` are refused ("the next turn is waiting
  on a question"). The enumerator offers the chooser the two answers and
  every other seat nothing.
- **`chooser`** is the extra turn's player; `source` is the card whose
  skip answer 0 spends. `accept_label` ("Use my skip (Magosi, the
  Waterveil)") and `decline_label` ("Let Trouble in Pairs skip it") name
  the answers.
- **`turn_skip_order`** carries `{ extra_turn_ref, skip_source,
  skip_source_name, others, recommended }`: the extra turn asked about,
  the skip's card and its name, the names of the extra-turn skips that
  apply, and the recommended answer's index, always `0`.
- **The answer is `resolve_choice { choice_id, apply }`.** `apply: true`
  uses the player's own skip (answer 0, recommended): the charge is
  spent and a `turn_skipped` line follows. `apply: false` lets the other
  effect take the turn: an `extra_turn_skipped` line, and the player
  still owes the skip. If that effect no longer applies (the Nexus has
  left), the charge is spent instead. The next turn then begins, or the
  next candidate extra turn asks again.
- **Standing answer.** The prompt carries the fixed ADR 0127 key
  `engine|turn_skip_order`: Always is answer 0, Never answer 1, logged
  as "Alice used their own skip (Magosi, the Waterveil) on their extra
  turn (automatic)" or "Alice let Trouble in Pairs skip their extra turn
  (automatic)".
- **The chooser leaving** drops the question, and their extra turn does
  not begin (CR 800.4k); rotation continues. Another seat leaving leaves
  it open.

### `entry_riot` — riot's counter or haste (ADR 0109 §10, CR 702.136a)

`pending_choices` may carry `kind: "entry_riot"`. It is riot's "You may
have this permanent enter with an additional +1/+1 counter on it. If you
don't, it gains haste", asked of the would-be controller before the
permanent enters (CR 614.12a). `source` is the entering card,
`entry_keyword` is `"riot"`, and `accept_label` / `decline_label` name
the two answers ("+1/+1 counter", "Haste").

- **The answer is `resolve_choice { choice_id, apply }`**, the payload
  of the yes/no kinds: `apply: true` takes the counter, `apply: false`
  takes haste. Riot is mandatory, so both answers are always accepted
  and there is no third.
- **One prompt per instance.** Which riots apply is read off the
  permanent as it would exist on the battlefield (CR 614.12), so a
  creature with printed riot under Rhythm of the Wild is asked twice
  (CR 702.136b), and one entering under an effect that removes its
  abilities is not asked at all.
- **The haste is shown.** A permanent that took haste carries
  `CardView.riot_haste: true` (omitempty, public, battlefield only,
  cleared by the face-down redaction like the ability list), and the
  client labels its haste chip "Riot".

An entry that cannot pause takes the counter. Like every prompt that
pauses an entry, it blocks the table.

**Unleash** (CR 702.98a) is asked through the existing
`optional_replacement` prompt — "you may have this permanent enter with
an additional +1/+1 counter on it" — with `entry_keyword: "unleash"` and
`source` the entering card. Its other half, "can't block as long as it
has a +1/+1 counter on it", is an ordinary can't-block restriction the
block gate reads.

### `entry_read_ahead` — the chapter a Saga starts on (#2123, CR 702.155b)

`pending_choices` may carry `kind: "entry_read_ahead"`. It is read
ahead's "As this Saga enters, choose a number between one and this
Saga's final chapter number", asked of the would-be controller before
the Saga enters (CR 614.12a). `source` is the entering card and
`entry_keyword` is `"read ahead"`.

- **The options are the chapters.** They ride `pick_options`, one per
  chapter in order, labelled "Chapter I", "Chapter II" and so on.
- **The answer is `resolve_choice { choice_id, option_index }`**, the
  payload `option_pick` and `entry_controller` take: option N is
  chapter N+1, and the Saga enters with that many lore counters. Every
  offered chapter is a legal answer.
- **Skipped chapters never trigger.** The turn a Saga with read ahead
  entered, a chapter triggers only if the Saga has exactly that
  chapter's number of lore counters (CR 702.155a).

The answer is narrated as `choose_option` ("chose chapter III for The
Cruelty of Gix"). A Saga with one chapter is not asked, and an entry
that cannot pause starts on chapter I. Like every prompt that pauses an
entry, it blocks the table.

### `entry_attack_target` — what a creature entering attacking attacks (CR 508.4)

`pending_choices` may carry `kind: "entry_attack_target"`. It is CR
508.4's "its controller chooses which defending player, planeswalker a
defending player controls, or battle a defending player protects it's
attacking", asked of the entering creature's would-be controller before
it enters (CR 614.12a) when a replacement makes it enter tapped and
attacking: Kira Nerys, Firebrand's "If a creature you control would
enter while you control an attacking creature, instead it enters tapped
and attacking". `source` is the replacement's source.

- **The options are the defenders.** They ride `pick_options`, the one
  the chooser's attack is already pointed at first. A player's option
  has `player` set; a planeswalker's or battle's has the permanent as
  its one entry in `cards`. Labels read "Attack Bob".
- **The answer is `resolve_choice { choice_id, option_index }`**, the
  payload `option_pick` and `entry_controller` take. Every offered
  defender is a legal answer: one that has gone since the prompt opened
  leaves the creature tapped and not attacking (CR 508.4a).
- **It was never declared.** The creature triggers no "whenever ~
  attacks" ability (CR 508.4), and one entering after blockers are
  declared is unblocked (CR 508.4d).

The answer is narrated as `choose_option` ("chose attacking Bob for
…"). With one defender the creature is not asked, and an entry that
cannot pause takes the first one. An effect that already names what the
creature attacks (a token created attacking, ninjutsu) is not asked
either. Like every prompt that pauses an entry, it blocks the table.

### `retarget` — changing a spell's or ability's target (#1196, CR 115.7)

`pending_choices` may carry `kind: "retarget"`. It is the prompt behind
Deflecting Swat's "you may choose new targets for target spell or
ability" and Bolt Bend's / Misdirection's / Imp's Mischief's "change
the target of target spell with a single target": one target SLOT of an
item already on the stack, offered to the retargeting effect's
controller.

It carries and is answered exactly like `pick_target` — `pick_target:
{players, cards, min, max}` with the legal alternatives, answered with
`resolve_choice { choice_id, targets }` — so the client's board picker
answers it with no second surface. The `kind` is what tells the server
the answer rewrites an item on the stack rather than building a new
one.

Three things differ from `pick_target`:

- **The target already in the slot is never among the alternatives.**
  CR 115.7a: a target can be changed only to *another* legal target.
  A slot with no alternative opens no prompt at all and stays where it
  is.
- **`min` is 0 for a printed "you may"**, and the empty list
  (`targets: []`) is the decline. `min` is 1 for a mandatory "change
  the target" that has somewhere to go, and a decline comes back
  `bad_request`.
- **Legality is judged for the ITEM, not for the chooser.** The
  alternatives are the targets the redirected spell could legally have
  chosen — its controller's point of view, its own colour and type for
  protection — while the prompt is addressed to whoever cast the
  redirect. That includes the PLAYER half of the keyword gate
  (CR 702.11d / CR 702.16i, #1197): a seat with hexproof is not among
  the alternatives offered to an opponent's spell, and a seat with
  protection from red is not among a red spell's.

A "choose new targets" prompt over a multi-target spell is a WALK: one
prompt per slot, in announce order, each answerable or declinable on
its own. Everything else about the announcement survives the walk — the
modes, X, the cost that was paid, and the division of damage, which
moves with the slot rather than staying on the old target's id.

**A retarget TO a fixed object** (#1743 — Spellskite, Mizzium Meddler,
Hydroelectric Specimen: "change a target … to this creature") uses the
same `kind: "retarget"` and the same payload, but its options mean
something else: they are the spell's or ability's CURRENT targets that
could legally become that object, and clicking one changes that target
to it. The destination is never among the options and is never sent.
It opens only when there is a choice — two or more such targets, or a
printed "you may" (`min` 0, and `targets: []` declines); a single
forced change is made with no prompt, and a spell nothing could move
onto the object asks nothing at all. The `reason` text says which
object the target is changing to.

When the object the controller names (or the only one on offer) fills
SEVERAL of the spell's target slots — the same creature chosen for two
instances of the word "target" (CR 601.2c, Azorius Ploy at one creature
twice) — a second question asks which instance changes (#3860). It is an
ordinary `kind: "option_pick"` prompt, answered with `{option_index}`:
one option per slot, `label` "Change <the clause's own words>" (suffixed
"(first)" / "(second)" when the words repeat) and `cards` showing the
creature. A prompt that ends unanswered changes nothing.

### `aura_host` — what an Aura put onto the battlefield enchants (#3158, CR 303.4f)

`pending_choices` may carry `kind: "aura_host"`. An Aura put onto the
battlefield any way other than by resolving as an Aura spell — Sun
Titan returning Animate Dead, Replenish, a fetched or a token-copied
Aura — chooses what it enchants as it enters, and this is that
question, addressed to the player it is entering under. `source` is the
Aura (still in the zone it is leaving). `aura_purpose` is `"benefit"` or
`"harm"` when the card declares what it does to its host (#3309), else
absent; the bot reads it, the client ignores it.

It carries and is answered exactly like `pick_target`: `pick_target:
{players, cards, min: 1, max: 1}` with the legal hosts, answered with
`resolve_choice { choice_id, target }` (or the banner's one-element
`targets`). A card host may be a card in a GRAVEYARD — Animate Dead's
"creature card in a graveyard" — which the board picker reaches through
the zone browser, as it does for Sun Titan's own target. The `kind`
routes the answer to the entry rather than to a trigger.

It is not targeting: hexproof and shroud do not keep a permanent off
the list, and protection does (CR 702.16c). The other cards entering
at the same time are never on it. The prompt opens only when there is
a choice: one legal host is taken without asking, and with none the
Aura stays where it was (CR 303.4g) and nothing is asked. An effect
that names the host ("attached to Light-Paws", a copy of an Aura
spell) asks nothing either. Like every prompt that pauses an entry, it
blocks the table, and an answer outside the list comes back
`bad_request` with the prompt still open.

### `ack` (server → client) — ADR 0122 §6.4

Every action the server applies is acknowledged to the connection that
sent it, and to no other, so a client knows exactly which of its actions
landed and in which state. It covers all three apply paths: an ordinary
action, a table-settings change (`set_table_settings`, `set_undo_limit`)
and `undo`.

```json
{
  "v": 0,
  "kind": "ack",
  "id": "a4f7b8e1-2c3d-4e5f-9a2c-0d8e7f6a5b4c",
  "payload": { "seq": 43, "generation": 0 }
}
```

| Field | Type | Required | Notes |
|---|---|---|---|
| `id` | string | yes | The `id` of the `action` frame being acknowledged. |
| `payload.seq` | uint64 | yes | The `seq` of the state the action produced: the snapshot that state was broadcast in. |
| `payload.generation` | uint64 | yes | That state's restore generation. |

- **Ordering.** On the originating connection the ack always arrives
  **after** the snapshot of the state it names. A client that sees the
  ack already holds that state, or a newer one: snapshots of other
  seats' actions may arrive between the two, and the ack's `seq` says
  which state was this action's.
- **Failure is unchanged.** A refused action gets its `error` frame
  with the action's `id` and never an ack.
- **The browser** handles the kind and records it in the protocol log,
  and does nothing else with it. A client that does not know the kind
  must ignore it (see [Frame envelope](#frame-envelope)); a browser
  holding a client from before this change logs it as an unknown kind
  until it reloads, which is harmless.

### `legal_moves_request` (client → server) — ADR 0122 §6.1

Asks for the bound seat's whole legal-move list. A snapshot's
`legal_moves` is capped at 48 moves and degrades past that
([`legal_moves_truncated`](#gameview-schema-summary) says when); this is
the list before the cap. It is also how a seat asks for one card's or
one prompt's moves past the enumerator's own caps (see
[The cut report](#the-cut-report-adr-0122-62)).

```json
{
  "v": 0,
  "kind": "legal_moves_request",
  "id": "5d1e2f3a-4b5c-4d6e-8f7a-9b0c1d2e3f4a",
  "payload": { "source": "9f3c…" }
}
```

| Field | Type | Required | Notes |
|---|---|---|---|
| `payload` | object | no | Empty, absent or `null` asks for the seat's whole list under the enumerator's ordinary caps. |
| `payload.source` | string (UUID) | no | One card's moves only: every move whose `source` is this instance, and every block on or by it. Lifts every count cap to 512. |
| `payload.choice` | string | no | One prompt's moves only: a pending choice's `id`, or `"cleanup_discard"` for the cleanup-step discard (CR 514.1). Lifts the caps like `source`. Wins over `source` when both are sent. |

- **The bound seat only.** The answer is always for the seat the
  connection is bound to — the seat `FilterViewFor` filters its frames
  for. No field names a seat, and a field that tries (`player`, `seat`)
  is ignored like any unknown field, so a connection cannot ask about
  another seat's moves.
- **Refusals**, each an `error` frame with the request's `id`:
  - `bad_request` from a connection with no seat: a spectator, or an
    admin with no `?player=`. An admin bound to a seat asks as that seat.
  - `no_decision` from a seat that owes no decision right now. A
    request for one card that has no moves is an empty answer, not a
    refusal.
  - `rate_limited` past **4 requests per second** per connection.
    Requests are answered one at a time, on the connection's own read
    loop, under the room's lock; a refused one is not counted.
  - `bad_request` for a `source` that is not a UUID or a `choice` that
    is neither a UUID nor `"cleanup_discard"`, and `bad_json` for a
    payload that is not an object.

### `legal_moves` (server → client) — ADR 0122 §6.1

The reply to a `legal_moves_request`, carrying its `id`.

```json
{
  "v": 0,
  "kind": "legal_moves",
  "id": "5d1e2f3a-4b5c-4d6e-8f7a-9b0c1d2e3f4a",
  "payload": {
    "seq": 42,
    "generation": 0,
    "moves": [ { "type": "cast_spell", "player": "…", "params": { … }, "kind": "cast", "label": "Cast Lightning Bolt targeting Bear", "source": "9f3c…" } ],
    "truncated": [ { "source": "9f3c…", "cap": "per_source", "omitted": 10 } ]
  }
}
```

| Field | Type | Required | Notes |
|---|---|---|---|
| `payload.seq` | uint64 | yes | The seq of the state the moves describe, read under the same room lock as the moves. |
| `payload.generation` | uint64 | yes | That state's restore generation. |
| `payload.moves` | LegalMoveView[] | yes | The seat's enumeration with **no wire cap**, in the order `legal_moves` is projected from. With `source` or `choice`, that card's or prompt's moves with the caps lifted. Never `null`; `[]` when the named card has none. |
| `payload.truncated` | LegalCutView[] | no | The enumerator's cut report for what is listed: each count cap that still left moves out. Absent when nothing was cut. |

A client discards a reply whose `seq` or `generation` is not the window
it is deciding in, and asks again after the next snapshot: a reply can
name a state whose snapshot has not reached this connection yet. The
moves are the same enumeration the seat's own frame is projected from,
so they carry nothing that frame does not already give the seat.

#### The cut report (ADR 0122 §6.2)

The 48-move wire cap is not the only place a list is cut. The
enumerator (`server/internal/legal`) has count caps of its own, and each
reports what it left out as a **LegalCutView**:
`{ source?, choice?, cap, omitted, at_least? }`.

- `source` is the card being expanded; `choice` the prompt being
  answered (a pending choice's `id`, or `"cleanup_discard"`). A cut can
  carry both: a prompt a card raised.
- `cap` names the cap:

  | `cap` | What it bounds | Default |
  |---|---|---|
  | `per_source` | moves per card or prompt across targets, modes and cost choices; for a block, the groups per attacker | 12 |
  | `max_x` | the largest X tried | 20 |
  | `variable_counts` | how many counts a variable-count cost is offered ("sacrifice any number") | 3 |
  | `subset_scan` | candidate subsets a filtered card-set prompt tests | 64 per offered move |
  | `creature_types` | creature types offered for a choose-a-creature-type prompt | 5 |
  | `card_names` | card names suggested for a choose-a-card-name prompt | 5 |
  | `cost_payments` | ways one alternative cost's card component is offered | 3 |
  | `repeats` | payments of a repeatable optional cost (multikicker) | 3 |
  | `ceiling` | the 512 a `source` or `choice` request stops at | 512 |

- `omitted` is how many candidate moves the cap kept the enumerator
  from building — each legal as far as the cap site could tell, though
  an affordability check it never reached might still have refused
  some. Exact unless `at_least` is `true`, when it is a lower bound: the
  site stopped before it could count the rest without doing the work
  the cap saves. `omitted: 0` with `at_least` means the walk stopped
  with candidates untested and cannot say whether any were legal (a
  `subset_scan` cut).
- A `creature_types` cut counts the whole vocabulary the prompt did not
  offer, since the server accepts any creature type. A `source` or
  `choice` request lists the board's types first and then the rest of
  the vocabulary, about 300 entries, under the ceiling.

The report reaches the client in three places: the reply's `truncated`;
per card in the digest as `legal_actions.sources[id].truncated`
(below), which carries every cut filed against a card the digest lists
— without `source`, which is the key; and, for a prompt, the frame's
`legal_prompt_cuts` (#4765), which carries every cut with a `choice`,
`source` included. A frame whose only moves answer a prompt has no
digest, so a prompt's cuts never ride the digest.

**Two answers are open sets** and are marked rather than listed: see
`value` on LegalMoveView below.

The in-process bot seat does not use any of this. It enumerates in
process, never reads the wire, and keeps its own caps.

### `visibility` (client → server) — ADR 0162 §2

Says whether the browser tab behind this connection is in front. The
client sends it on every `visibilitychange` and once right after the
connection opens. The server never answers it.

```json
{
  "v": 0,
  "kind": "visibility",
  "id": "0b6f3a1e-6c2d-4a7b-9e1f-2d3c4b5a6f70",
  "payload": { "visible": false }
}
```

| Field | Type | Required | Notes |
|---|---|---|---|
| `payload.visible` | bool | yes | `false` when the tab is hidden, `true` when it is in front again. |

- **Latest value per connection.** The hub keeps the last one each
  connection sent. A connection that never sends one counts as
  **visible**, so a client from before this frame is never taken for
  away while it is connected.
- **What it is for.** Discord DM notifications
  ([ADR 0162](decisions/0162-discord-dm-notifications.md),
  [lobby.md](lobby.md#get-menotifications-and-put-menotifications-adr-0162)):
  a seat is **away** when no connection is bound to it, or every one
  bound to it is hidden. Since [ADR 0177](decisions/0177-away-players-and-moving-the-table-on.md)
  the table sees it too, as the seat's `presence`
  ([below](#who-is-at-the-table-presence-and-stand_in-adr-0177)).
- **Refusals**, each an `error` frame with the frame's `id`:
  `bad_request` for a missing payload or a missing or `null` `visible`,
  and `bad_json` for a payload that is not an object or a `visible` that
  is not a boolean. A refused frame changes nothing.

### Who is at the table: `presence` and `stand_in` (ADR 0177)

Two fields on a seat's `PlayerView`, public to every seat and spectator,
because who is at the table is public at a real one
([ADR 0177](decisions/0177-away-players-and-moving-the-table-on.md)).
Neither is in the engine, its snapshot or its undo ring.

- **`presence?: { state, since, movable? }`**, omitted while the seat is
  present, and always on a bot seat and a seat that has left the game.
  The hub stamps it on every frame it sends, from its own connections.
  - `state` is `"offline"` (no connection is bound to the seat) or
    `"hidden"` (every connection bound to it sent `visibility` with
    `visible: false`).
  - `since` is RFC 3339: for `offline`, when the seat's last connection
    closed; for `hidden`, when it went hidden. A seat the server has not
    seen leave since it started is away since the server first looked.
  - `movable: true` means the table may move on without the seat (§2):
    it has been `offline` for the table's `away_after`
    (`settings.away_after`, minutes, `0` for never), the table is
    waiting on it, and nobody chose to keep waiting. A hidden seat is
    never movable, and practice tables never are. The deciders answer
    with [`POST /games/{id}/seats/{player}/away`](lobby.md#post-gamesidseatsplayer_idaway-and-post-gamesidseatsmetake-back-adr-0177):
    the host while their own seat is present, otherwise any present
    player still in the game, and the server admin always.
- **`stand_in?: { tier, since }`**: a bot (`tier` is `"heuristic"`) has
  been playing this person's seat since `since` (RFC 3339), because the
  table handed it over while they were away. `is_bot` stays false: the
  seat is still theirs.

The hub does not send a frame the moment a connection opens or closes.
The server's away clock looks at every table every 5 seconds and sends
a table a frame at its current `seq` when anyone's presence, or a
`movable` mark, changed. A frame at the same `seq` is the same game,
with fresher presence.

**`stand_in` error.** An `action` from a connection bound to a seat a
bot is playing is refused with `code: "stand_in"`, and nothing is
applied: the bot plays the seat until its player takes it back
(`POST /games/{id}/seats/me/take-back`). The admin is not held to it.

### `chat` (both directions) — added in S07

A chat message addressed to every client bound to the same game.
Bypasses the action / snapshot pipeline entirely: chat does not
mutate game state, does not bump the snapshot `seq`, and is not
included in crash-recovery dumps. Reconnecting clients receive an
empty chat history; persistent chat arrives with the S11 replay log.

**Client → server:** the client supplies only `payload.text` (trimmed,
non-empty, ≤ 1000 characters). The server **discards** any client-
supplied `author_id`, `author_name`, or `timestamp` and re-stamps all
three from the connection's authenticated principal before broadcast.

**Chat filter (#2984):** before it is stamped and broadcast, a listed slur in
`payload.text` (a small hand-kept denylist with normalisation; see
[lobby.md, Moderation](lobby.md#moderation-2984)) is replaced with asterisks of
the same length, so every client, the sender included, receives the masked
text. The frame is otherwise unchanged: no error, no field says a line was
masked. The server also keeps the last 20 lines of each table in memory, only
so a player report can attach them; reconnecting clients still receive no
chat history. Server-originated bot lines are not filtered.

**Rate limit:** a seat (or a spectator) may send 10 lines at once and one a
second after that, counted per person at the table and not per connection. A
line past it is refused with `rate_limited` and not sent. The server admin is
not limited.

**Server → client:** broadcast to every client bound to the same game
(including the originator, so the local UI surfaces the canonical
server-stamped message rather than echoing the unstamped local copy).
Spectator / admin connections without a bound `playerID` chat under
the synthetic name `"spectator"` and an empty `author_id` — the
client distinguishes spectator messages by the missing `author_id`.

```json
{
  "v": 0,
  "kind": "chat",
  "id": "c1d2e3f4-...",
  "payload": {
    "author_id": "8a2c0d8e-7f6a-5b4c-9a2c-0d8e7f6a5b4c",
    "author_name": "Alice",
    "text": "any responses?",
    "timestamp": "2026-04-18T14:32:11Z"
  }
}
```

| Field | Type | Required | Notes |
|---|---|---|---|
| `payload.text` | string | yes | 1 – 1000 characters after trimming. Empty or oversized payloads are rejected with `bad_request`. |
| `payload.author_id` | string (UUID) | no | Server-stamped from the connection's player principal. Empty for spectator connections. Ignored on inbound frames. |
| `payload.author_name` | string | yes (server) | Server-stamped from the seated player's name (or `"spectator"`). Ignored on inbound frames. |
| `payload.timestamp` | string (RFC3339) | yes (server) | Server wall clock at broadcast time. Ignored on inbound frames. |
| `payload.kind` | string | no | `"say"` (or absent) for a human message; `"bot_improvisation"` / `"bot_reasoning"` / `"bot_notice"` for the server-originated bot lines below. Ignored on inbound frames — a player who sends one gets `"say"`. Added in S31 sub-PR 8. |
| `payload.reason` | string | no | A bot policy's `Decision.Reason`. Present only on bot lines. Added in S31 sub-PR 8. |

The originating client receives the server-stamped frame with the
same `id` it sent. Other recipients see the same `id` — clients can
use this for deduplication if they ever render a local optimistic
copy before the broadcast lands.

**Server-originated bot lines — added in S31 sub-PR 8.** A bot seat
has no socket, so its lines come from `Hub.BroadcastChat` rather than
from `handleChat`, and each carries a freshly minted frame `id`.
There are three kinds and they are not interchangeable:

- `"bot_improvisation"` — the bot applied an effect by hand with the
  sandbox verbs because the catalog cannot execute that card
  ([ADR 0033 §8](decisions/0033-ai-bot-seat.md)). **Mandatory
  disclosure: a client must render these.** An unannounced
  improvisation is a bot cheating, and a client that hides the
  announcement is what makes it one. The same commit writes a tagged
  line to the replay log (see `snapshot` below).
  Since [#686](https://github.com/krakenhavoc/cmd_and_ctrl/issues/686)
  the kind also carries the *negative*: a bundle the server refused,
  naming the card and saying nothing was changed. It is the same
  mandatory disclosure and renders the same way — a client must not
  try to tell the two apart, and there is no replay annotation for a
  refusal, because nothing was committed.
- `"bot_reasoning"` — the bot narrating why it took an ordinary move.
  Debug output; the reference client hides it unless the viewer turns
  on **Settings → Gameplay → Advanced → Show bot reasoning**, and the server
  only emits it when the runner's `Narrate` config is on. It can name
  cards in the bot's *own* hand, which is a disadvantage the bot
  accepts rather than a leak — a policy is handed the same filtered
  view a human at that seat gets and never sees another seat's hidden
  state.
- `"bot_notice"` — the bot telling the table about the seat itself
  rather than a move: an own-key seat falling back to the heuristic
  because its owner's key stopped working or its limit was reached
  ([ADR 0182](decisions/0182-your-own-model-key-for-ai-seats.md)).
  Posted once per seat per game. The reference client always shows it
  in the bot feed, with no setting, and lets the viewer dismiss it.

`payload.reason` rides along on any of them, split out of `text` so a client
can show the announcement while keeping the reasoning behind the
setting.

### `snapshot` (server → client) — added in S03

A full authoritative view of the game state. The server emits a `snapshot`
on initial connect (to the joining client only) and after every successful
action (broadcast to all connected clients). There is no incremental delta
format at v0 — bandwidth is trivial at ≤4 players and the full-snapshot
design is much simpler to reason about. A future version may introduce
diffs; new frame kinds can be added inside v0 additively.

```json
{
  "v": 0,
  "kind": "snapshot",
  "id": "",
  "payload": {
    "seq": 42,
    "generation": 0,
    "game": { "id": "...", "state": "active", "seats": [ ... ], "turn": { ... }, "battlefield": { ... }, "stack": { ... }, "exile": { ... } }
  }
}
```

| Field | Type | Required | Notes |
|---|---|---|---|
| `payload.seq` | uint64 | yes | Per-room sequence number, monotonically **non-decreasing only within one `generation`** (#523, [ADR 0044](decisions/0044-surviving-a-deploy.md) decision 5 — see [Connection lifecycle (v0)](#connection-lifecycle-v0) below for the full rewind story). Clients use it, together with `generation`, to detect dropped or out-of-order frames. `seq` is bumped only on successful `action` dispatches (see `Room.Apply` in the server); the initial snapshot a joining client receives reuses the current (not-yet-bumped) value, so a new joiner during an action race may briefly see two consecutive snapshots with identical `seq` — both carrying the same state. Clients must treat snapshots idempotently: duplicate `seq` always means "same state, re-apply is a no-op". |
| `payload.generation` | uint64 | yes | This room's restore generation: 0 for a room that has never been rebuilt from disk, incremented by one every time a server restart restores it from its last written restore point. A change from the generation of the last snapshot a client rendered means the server rebuilt this room from an earlier point — accept and render the frame regardless of its `seq`, and discard whatever ordering state was being tracked for the old generation. |
| `payload.game` | object | yes | Complete `GameView`. See the schema below. |

The `id` field on a snapshot is always empty — snapshots are not correlated
to any particular client request.

#### GameView schema (summary)

The server's Go source at `server/internal/protocol/view.go` is the
canonical type definition. High-level shape:

- **GameView**: `{ id, state, seats[], battlefield, stack, exile, phased_out, turn, mulligans_open, starting_seat, opening_roll?, planechase?, archenemy?, match?, no_commanders?, undo_limit, settings, voice?, rematch?, idle_close_at?, stack_positions?, monarch?, initiative?, day_night?, promises?, vote?, discard_pending?, legal_moves?, legal_moves_truncated?, legal_prompt_cuts?, legal_actions?, controlled_legal_actions?, stack_items?, pending_triggers?, trigger_turns?, delayed_triggers?, split_second_active?, damage_cant_be_prevented?, exile_if_creatures_die?, damage_shields?, player_shields?, damage_multipliers?, damage_redirections?, attack_directions?, graveyard_target_bans?, pending_choices?, player_controls?, scheduled_player_controls?, declaration_controls?, attack_handoff?, log?, reveals?, loop_notice?, loop_recording?, outcome? }` — `mulligans_open` is true between `Start` and the moment all seated, non-eliminated players have called `keep_hand` (S08). `starting_seat` is the seat index that took the first turn: the seat the winner of the opening roll chose (#1480, [ADR 0121](decisions/0121-animated-dice.md) §2). A client ignores it while `opening_roll` is present (it reads `0` then). `opening_roll` ([ADR 0121](decisions/0121-animated-dice.md) §3, omitempty) is the open opening roll, present only between a start that opens it and the winner's `choose_starting_player`: `{ rounds: [{ seats: number[], rolls: [{ seat, result, by? }] }], chooser? }`. Round 1 is every seat; each later round is the tied leaders of the one before. `rolls` are in the order rolled; `by` is present only when somebody other than the seat rolled the die (the host's seat for "Roll for everyone left", `-1` for the server admin from no seat). `chooser` is present once one leader remains. No hand is dealt while it is present, and only `roll_opening`, `host_roll_remaining`, `choose_starting_player`, `roll_table_die`, `concede`, `set_table_settings` and `set_undo_limit` are accepted; every other action is refused with `bad_request` ("the opening roll is not finished"). None of them mints an undo entry. Public and identical for every viewer. The lobby still starts tables with the automatic roll (the same window, played out at once, the winner going first), so a live table never shows it yet. It is used by the server to enforce the CR 103.8a turn-1 skip-draw rule (two-player games only — CR 103.8c has nobody skip in a larger multiplayer game), and surfaced so spectators / reconnects render the same first-player decision. The source-less, turn-0 `roll` entries in `log` are the durable public roll record. Pre-S13 snapshots decode as `0` (S13). `stack_items` is the announce-time metadata for every item on the stack (S13.1) — see StackItemView below. An item that has begun to resolve and is waiting on one of its own prompts (a fabricate choice, a council vote, a library search) stays listed in its place until the answer finishes its resolution (#3613, CR 608.2n); for a spell, its card stays in `stack` too. Nothing can respond to it: the prompt blocks the table. `pending_triggers` is the APNAP queue of triggered abilities waiting to drain (CR 603.3b), in the order they go on the stack: the active player's first, then each other player's in turn order, each player's own in the order they triggered (#7990). Since #1529 the whole queue waits while any trigger of the batch still has its `trigger_prompt`, `mode_pick` or `pick_target` open, so a targeted trigger joins its batch and is offered in the same `trigger_order` prompt; the wire shape is unchanged. `delayed_triggers` (S22, omitempty) is the queue of CR 603.7 delayed triggered abilities still owed — "at the beginning of the next end step, return that card to the battlefield" — as `{ id, controller, source?, label?, at, created_seq?, cards?, on? }`, where `at` is the step whose beginning fires it and `cards` are the instance IDs the effect acts on. `on` (#663, omitempty) is the EVENT condition of a "when you next cast an instant or sorcery spell this turn" trigger (CR 603.7b): such a trigger is owed on the next matching event rather than at a step, so it carries `on` and an empty `at`. `returns` (#7724, omitempty) is `"battlefield_tapped"` on an earthbend's return: when a card in `cards` dies or is exiled it comes back to the battlefield tapped; it is absent on every other delayed trigger. `removes` (#7865, omitempty) is `{ how, cards }`: the permanents on the battlefield that the trigger takes away when its step begins (Echoing Assault's token, Sneak Attack's creature, an unearthed or dashed creature), where `how` is `"sacrifice"`, `"exile"` or `"hand"` (returned to the owner's hand). It is present only while at least one of them would still be taken. It is absent on a trigger that waits for an event, may not fire this turn, can be paid off, or removes them only on a condition, and on a blink's return, whose card is already in exile. A few single-card triggers do not declare it, so its absence is not a promise that a permanent stays. Public information, so it is not redacted per viewer. `split_second_active` mirrors the engine's "no responses allowed" gate (CR 702.61). Since #1519 it is set by any spell that PRINTS split second (the keyword is stamped by the deck importer or declared by the catalog entry), not only by the sandbox `split_second` cast flag; while it is true, `castable_here` is false on every graveyard, exile and library-top card and `timing_closed` is present on every non-mana ability row, instant-speed ones included, because both stamps read the engine's timing functions, which refuse under split second. Mana ability rows are unaffected, and so are the foretell and turn-face-up special-action rows (CR 702.61b); suspend's row goes unavailable because its window is a cast window (CR 702.62c). `damage_cant_be_prevented` ([ADR 0107](decisions/0107-state-triggers-rebound-disturb-and-damage-prevention.md) §5, omitempty) lists the live "damage can't be prevented this turn" grants (CR 615.12) by their source's name, oldest first — Skullcrack, Stomp. While one is live, every prevention effect (a Fog, a shield, protection) prevents nothing. Battlefield statics that say the same (Leyline of Punishment) are not listed. Public and identical for every viewer. `exile_if_creatures_die` ([ADR 0108](decisions/0108-turn-scoped-effects-object-history-and-damage-shields.md) §1, omitempty) lists the live "if a creature would die this turn, exile it instead" effects over a live set by their source's name, oldest first — Flaying Tendrils, Malicious Eclipse ("a creature an opponent controls"). One pinned to a single creature is that permanent's chip instead: `CardView.exiled_if_it_dies?: [string]` names the effects that would exile it if it died now (Lava Coil, Disintegrate), `CardView.exiled_with?: string` on a face-up card in exile is the instance ID of the permanent it is exiled with (CR 607.2a; Mimic Vat's imprint), absent once that permanent has left ([#7119](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7119)), and `CardView.cant_be_regenerated?: true` marks a permanent that can't be regenerated this turn (CR 701.19c; Incinerate, Whippoorwill). `CardView.assigns_no_combat_damage?: true` ([ADR 0187](decisions/0187-any-player-pays-per-object-graveyard-and-either-payments.md) §4, #3569) marks a creature that assigns no combat damage this turn (CR 510.1a; Carrion Rats, Carrion Wurm): it is a rule about assignment, not a prevention shield, so it holds under "damage can't be prevented" too. Public, battlefield only, identical for every viewer, and ends at cleanup. `CardView.combat_damage_limit?: number` (#7610, omitempty) is the most combat damage one source can deal a creature while a standing prevention covers it (CR 615.1a): `0` for "prevent all damage that would be dealt to it" (Cho-Manno), `1` for "prevent all but 1" (another Dinosaur beside Temple Altisaur). Absent when nothing covers it, when the prevention depends on the source, and while combat damage can't be prevented. Public, battlefield only, identical for every viewer. `CardView.detained_by?: [string]` (#6530, omitempty) names the sources detaining a permanent (CR 701.35a; Lavinia of the Tenth, Tax Collector): until that player's next turn it can't attack or block and its activated abilities can't be activated. The restrictions themselves are in `restrictions`; this field says why, for the board's Detained chip. Public, battlefield only, identical for every viewer. All three are public, survive the face-down redaction, and are identical for every viewer. `damage_multipliers` ([ADR 0108](decisions/0108-turn-scoped-effects-object-history-and-damage-shields.md) §3, omitempty) is one line per live "it deals double (triple) that damage instead" effect a resolved spell or ability made, oldest first, already worded for the banner: "Alice's sources deal double damage this turn — Insult", "Sources deal double damage to Bob and their permanents until Alice's next turn — Lightning, Army of One". Two Insults are two lines (×4). Battlefield statics that say the same (Furnace of Rath, Angrath's Marauders) are not listed. Public and identical for every viewer. `damage_redirections` ([ADR 0108](decisions/0108-turn-scoped-effects-object-history-and-damage-shields.md) §9, omitempty) is one line per live "that damage is dealt to <something> instead" effect a resolved spell or ability made, oldest first, already worded for the banner: "Damage to Alice from Goblin Guide is dealt to Beacon of Destiny instead, the next time — Beacon of Destiny", "Damage to Bob and their permanents from Lightning Bolt is dealt to Carol instead, the next 2 — Harm's Way". Battlefield statics that say the same (Pariah, Palisade Giant) are not listed. Public: the source and the destination are announced as the effect is made. Identical for every viewer. `attack_directions` ([ADR 0206](decisions/0206-attacking-only-the-nearest-opponent-in-a-direction.md), #4211, omitempty) is one row per live "each player may attack only the nearest opponent in the chosen direction and planeswalkers controlled by that opponent" rule: `[{ direction, source?, nearest? }]`. `direction` is `"left"` (the next player in turn order) or `"right"` (the previous one); `source` names what said so (Pramikon, Sky Rampart that chose, or Teyo, Geometric Tactician's −2 until its controller's next turn); `nearest` maps each player still in the game to the opponent that rule lets them attack, and a player with none that way has no entry. Two rows that disagree leave a table of three or more with nothing to attack. The client shows each row as a chip beside the turn line; the legal-action digest's `attack_targets` is still what decides a click. Public and identical for every viewer. `graveyard_target_bans` ([ADR 0109](decisions/0109-rule-gates-land-types-mana-and-cost-components.md) §6, omitempty) is one line per live static that stops cards in graveyards being the targets of spells or abilities (CR 601.2c), the printed clause and the card that prints it: "Cards in graveyards can't be the targets of spells or abilities. — Ground Seal". It names the clause, not a verdict: Tomik's line covers only land cards and only his opponents' spells and abilities. Every legal target set already leaves the refused cards out; the graveyard viewer shows the lines as a banner. Public and identical for every viewer. `CardView.land_type_effects?: [{ types, in_addition?, loses_all?, loses_abilities?, gains?, until?, source? }]` ([ADR 0109](decisions/0109-rule-gates-land-types-mana-and-cost-components.md) §1 and §2, omitempty) lists the resolved effects changing a battlefield permanent's land types, oldest first: `types` are the land types the effect gives (always an array, empty for a loss), `in_addition` is "in addition to its other types" (CR 205.1b; absent is CR 305.7's replacement, which takes the old land types and the rules-text abilities away), `loses_all` is "loses all land types" (Ultima, Origin of Oblivion's blight), and with it `loses_abilities` is the same effect's "and abilities" and `gains` the printed texts of the abilities it gives (`["{T}: Add {C}."]`), `until` is the duration in the card's words ("until end of turn", "until Bob's next turn", absent for none) and `source` names the card — Tidal Warrior's "becomes an Island until end of turn", Navigator's Compass's added type. The effective `type_line` already shows the result; a static type change (Spreading Seas, Blood Moon, Lithoform Blight) is not listed. Public, survives the face-down redaction, identical for every viewer. `CardView.anthems?: [{ power, toughness, creatures }]` ([ADR 0242](decisions/0242-what-a-lords-anthem-reaches.md), #7214, omitempty) lists a battlefield permanent's declared "+N/+N" statics, one entry each: what it gives each creature and the instance IDs of the battlefield creatures it reaches now, as the engine's own test of the static decides (Chief of the Foundry's +1/+1 and the other artifact creatures its controller controls). A permanent that lost all its abilities lists none. `creatures` is always an array. Public, identical for every viewer. A hand card carries it too (ADR 0242's amendment of 2026-12-25, #8173): the creatures its anthem would reach now if its owner cast it, sent only to a seat that knows the card. `keyword_grants?: [{ keyword, creatures }]` (ADR 0242's amendment, #7498, omitempty) lists the keywords its declared statics give other creatures now, one entry per keyword: the canonical token and the creatures that have it from this permanent and not from their own text or a counter (Ainok Bond-Kin's first strike). Same visibility as `anthems`. `cant_be_blocked_by?: [{ kind, amount? }]` ([ADR 0045](decisions/0045-combat-restrictions.md)'s amendment of 2026-12-23, #7550, omitempty) lists the "can't be blocked by creatures with …" rules that bind this creature now, wherever they come from (its own text, a grant, an Equipment, an effect until end of turn): `power_at_most` and `power_at_least` bar blockers with power `amount` or less, or `amount` or greater; `power_greater_than_own` and `power_less_than_own` compare the blocker's power with this creature's and send no `amount`. A rule about anything but power (a colour, Walls) is not listed, so an absent field does not mean the creature has no such rule. A client ignores a kind it doesn't know. Same visibility as `anthems`. `cant_block_attackers?: [{ kind, amount }]` (ADR 0045's amendment of 2026-12-26, #8392, omitempty) is the blocker's side: the rules that keep this creature from blocking attackers by their power, its own (Ironclaw Orcs' "can't block creatures with power 2 or greater") or another permanent's (Sidar Kondo of Jamuraa's "creatures your opponents control without flying or reach can't block creatures with power 2 or less", listed on each creature it binds). `power_at_most` and `power_at_least` bar attackers with power `amount` or less, or `amount` or greater. The same caveats hold: only comparisons of power are listed, and a client ignores a kind it doesn't know. Same visibility as `anthems`. `damage_shields` ([ADR 0108](decisions/0108-turn-scoped-effects-object-history-and-damage-shields.md) §7, omitempty) lists the live shields against a source ("prevent all damage a source of your choice would deal this turn" and the charged "prevent the next N damage … by a source of your choice"), oldest first, as `"<card> (<source>)"`, with `" — N left"` on a charged one — Pay No Heed (Goblin Guide), Healing Grace (Lightning Bolt) — 3 left. `player_shields` (#7728, omitempty) is what the whole shields among those and the Fogs decide, for a seat that has to know whether the damage pointed at it is already prevented: one `{ player?, combat_only? }` per live shield that prevents all damage, or all combat damage, that would be dealt to a player this turn from any source (Selfless Squire, Riot Control, Fog, Druid's Deliverance), oldest first, with `player` the protected player's id, absent for every player. A shield against one source, a charged one or one on permanents only is not listed. Public. Public: the source is announced as the shield is made. `pending_choices` (S14, omitempty) is the async effect-driven decision queue — see PendingChoiceView below. `player_controls` ([ADR 0166](decisions/0166-controlling-another-player-word-of-command.md), [ADR 0167](decisions/0167-controlling-another-players-turn-emrakul-the-promised-end.md), omitempty) is who is making whose decisions right now (CR 723): `[{ controller, controlled, source?, source_name?, until }]`, one entry per controlled player (the newest effect that applies, CR 723.1a). `until` is `"resolution"` while Word of Command makes a player play a card and again while the spell it forced resolves, and `"turn"` for the whole of a turn another player plays (Emrakul, the Promised End, CR 723.1), `"combat"` for one combat phase of the controlled player's that another player plays (Secret of Bloodbending, CR 723.2, #3999: played like a turn, except that `end_turn` and `discard_selection` are refused), and `"search"` while an opponent of an Opposition Agent's controller has a library search prompt open (CR 723.2, #3998): the prompt is then the controller's to answer, the only verb the controller may send as the searcher is `resolve_choice`, and the cards found are exiled face up with a play permission for the controller; `source_name` names the card. `"declarations"` (#4154, [ADR 0167](decisions/0167-controlling-another-players-turn-emrakul-the-promised-end.md)'s second amendment of 2026-10-19) is not player control: it is listed while the declarer of a `declaration_controls` effect (Master Warcraft) is making that player's attack declaration (the active player, in the declarer's half) or block declaration (a defending player whose declaration is pending). The only verbs the controller may send as that player are `declare_attacker`, `declare_attackers`, `pass_priority` (which finishes the declarer's half of an attack declaration and passes nothing), `declare_blocker`, `declare_blockers` and `finish_blocks`; it grants no visibility, and it takes precedence over any other control of the player. `declaration_controls` (#4154, omitempty) is every "you choose which creatures attack / block" effect this turn, oldest first: `[{ declarer, source_name?, attackers?, blockers?, scope }]`, `scope` `"turn"` (Master Warcraft) or `"combat"` (Odric, Master Tactician). The newest that applies is the one that works. `attack_handoff` (#4154, omitempty) is this combat's attack declaration under one: `{ stage?, declarer, source_name?, declined? }`. `stage` is absent while the declarer chooses the attackers (staging them with the ordinary verbs, each at a proposed target, paying nothing and exerting nothing), `"targets"` once they have: the active player then decides for themselves what each chosen attacker attacks (`declare_attacker` on a chosen one re-points it and charges nothing; on any other creature it is refused) and the costs, finishing with `declare_attackers` naming every chosen attacker at its target (the whole attack tax and any exert paid at once; leaving out a creature that has no free target declines its cost) or with `pass_priority`, which accepts the targets as they stand and declines every cost (refused while a taxed attacker could be pointed somewhere free). A declined cost takes the creature out (`declined` lists them; they can't be chosen again this combat) and hands the declaration back to the declarer. `"chosen"` means both halves are done; the declaration is announced then, and nothing more attacks this combat. Both are public and identical for every viewer. Public and identical for every viewer, except that `FilterViewFor` shows a controller every card the player they control can see (CR 723.4), and, while the control is `"turn"`, hands the controller that player's own per-seat answers (`castable_here`, `legal_targets`, `clauses`, `cast_prices` and the other cast stamps, and a permanent's or a hidden card's ability rows) on every card the controller has no answer of their own for, so the controller's client can announce that player's spells and abilities. `scheduled_player_controls` ([ADR 0167](decisions/0167-controlling-another-players-turn-emrakul-the-promised-end.md) §8, omitempty) is every turn-long control still waiting for the controlled player's next turn, and every combat-phase control still waiting for their next combat phase: `[{ controller, controlled, source_name?, until? }]`, where `until` is `"combat"` for the latter (#3999) and absent for a turn. Several may name the same player; the last one listed is the one that will apply. Public and identical for every viewer, and it grants no visibility. While one player plays another's turn, the controlled player's `legal_moves` are empty and every action they send but `concede` is refused (`bad_request`, CR 723.5, 723.6). The controller sends the controlled player's actions with `player` set to that player: every rules verb (`pass_priority`, `end_turn`, `cast_spell`, `activate_ability`, `activate_loyalty`, `activate_mana_ability`, `special_action`, `declare_attacker`, `declare_attackers`, `resolve_choice`, `discard_selection`). The sandbox verbs (`draw_card`, `play_card`, `move_card`, `tap`, `untap`, `untap_all`, `pass_turn`, `shuffle_library`, `change_life`, `add_counter`, `add_player_counter`, the `set_*` table markers, `clear_combat`, `remove_from_combat`, `advance_step`, `reveal_card`, `counter_spell`, `counter_ability`, `announce_trigger`, `mark_damage`, `sacrifice_permanent` and the manual vote verbs) are refused for both players, as either player, until the turn ends; an admin connection keeps them. A prompt the controlled player owes is never answered by their standing answers (`asked_by_hand: "controlled"`). `log` (S31, omitempty) is the public game log — see LogEvent below. `reveals` (S22, omitempty) is the broadcast reveal window — see RevealView below. `loop_notice` (#628, omitempty) is the CR 732 loop breaker: `{ source?, label, controller?, count, mandatory? }`, present once the engine has watched one triggered ability resolve 25 times in a turn with no player decision in between. It is an instruction to the CLIENT, not a change to the rules — priority still rotates and `pass_priority` is still accepted; what stops is AUTOMATIC passing, so the autopass toggle holds and a person has to ask for the next iteration. Table-wide and identical for every seat. Cleared by the next cast, activation, answered prompt or combat declaration, and at the turn boundary. `mandatory` (#2506, omitempty) marks CR 732.4's loop: only mandatory actions, and its last iteration gave the game back exactly as it found it. No `loop_shortcut` prompt goes with it; automatic passing stays suspended, and if every seat passes the loop round once more and it comes back unchanged, the game ends in a draw with `outcome.cause: "mandatory_loop"`. `outcome` ([ADR 0057](decisions/0057-win-and-lose-by-effect.md), #749, omitempty) is the result of an ended game: `{ kind, winner?, winner_seat?, winners?, winner_seats?, cause, source?, source_name? }`. `kind` is `"win"` or `"draw"`; `winner` / `winner_seat` name the winner of a win; `winners` / `winner_seats` (S8-16, #6479, omitempty) name every winner, in seat order, of a game several players won at once (Princess Twilight Sparkle, Team-Up!), and `winner` / `winner_seat` are then absent; `cause` is `"last_standing"` (every opponent has left, CR 104.2a), `"effect"` (an effect said this player wins, CR 104.2b — Felidar Sovereign, Laboratory Maniac, Thassa's Oracle) , `"all_lost"` (everyone left lost at once, CR 104.4a — a draw) or `"mandatory_loop"` (a loop of only mandatory actions repeated with no way to stop, CR 732.4 — a draw for every player still in the game, #2506). `source` / `source_name` name the object whose effect won, or the card whose loop drew the game. An effect win ends the game with the other seats **still seated**, so a client must read the winner from here, not from "the one non-eliminated seat". Absent while the game is active and for a table an admin ended with no result; a view with `state: "ended"` and no `outcome` (older replays) falls back to the one seat left standing. Public and identical for every viewer. Once the game has ended, `undo` is refused for every caller except the server admin. `undo_limit` (S11) is the per-player per-turn undo budget; since ADR 0075 it is always present and mirrors `settings.undo_limit` (`-1` unlimited, `0` no undos). `settings` (S35, [ADR 0075](decisions/0075-table-settings-and-host-controls.md)) is the table's configuration, `{ undo_limit, undo_scope, starting_life, commander_damage, bot_pace, allow_spawn, free_mulligans?, vanguard?, ranks?, casual? }`: `vanguard` (omitempty, default false; fixed once the game is active) deals each seat a vanguard card ([ADR 0232](decisions/0232-vanguard-as-a-table-option.md), `PlayerView.vanguard`); `ranks` (omitempty, default false; fixed once the game is active) deals each seat a Rank card at random (seam S7-21, `PlayerView.rank`); `casual` (omitempty, default off; fixed once the game is active) is the **Casual: any card** option (seam S7-32), under which the deck check accepts cards not legal in the table's format; `undo_limit` as above; `undo_scope` `"own"` (a seat undoes only its own entries) or `"host_any"` (the host may undo anyone's); `starting_life` (1–999, default 40; fixed once the game is active); `commander_damage` (1–99, default 21 — the damage from one commander that loses the game, read at every state-based action check, so lowering it mid-game can eliminate a player at the next check); `bot_pace` `"fast"` / `"normal"` / `"slow"`; `allow_spawn` (default false); `free_mulligans` (omitempty, default 0; −1 or 0–7; fixed once the game is active) is the free-mulligan house rule: 0 is the rules (one free mulligan in a game of three or more, CR 103.5c, none at two players), N gives N free mulligans at any table and never fewer than the rules, and −1 makes every mulligan free ([ADR 0168](decisions/0168-the-london-mulligan.md)'s amendments, #3387); `format` (omitempty, [ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §1) is the table's format, `"standard"`, or absent for Commander, the default and what every table from before formats is: it sets the starting life (20 in Standard) and the seat cap (two) when it is chosen, and is fixed once the game is active. Public and identical for every viewer, spectators included. Settings are not rolled back by `undo`. `voice` ([ADR 0159](decisions/0159-per-table-discord-voice-rooms.md) §6, omitempty) is the table's Discord voice room, absent when the server offers none: `{ enabled, status, you, url?, connected?, granted?, in_room? }`. `enabled` is the host's choice; `status` is `"off"`, `"pending"` (asked for, no room yet), `"ready"`, `"idle"` (removed for idleness; `POST /games/{id}/voice/refresh` reopens it), `"full"` or `"unavailable"`; `you` is the viewer's own access, `"granted"`, `"not_in_server"` (signed in with Discord but not a member of the community server), `"no_discord"` (a guest), `"spectator"` or `"pending"` (not checked yet); `url` opens the room and goes only to a granted viewer of a ready room. `connected` (#3311, omitempty) maps a seat id to `"live"` or `"muted"` for each seat connected to the room, and `granted` / `in_room` count the seats let in and the ones connected; a seated viewer gets all three, a spectator none. The room lives outside the engine: it is not in the snapshot and `undo` does not touch it. `rematch` ([ADR 0164](decisions/0164-rematch-the-host-offers-the-same-game-again.md), #3285, omitempty) is the host's offer of the same game again, present on an ended table once the host has made one: `{ game_id, host, host_name?, open, you }`. `game_id` is the new table, in the lobby until the host starts it; `host` is the old table's host seat; `open` is true while at least one other human is still on the results screen without having answered, and goes false for good once none is; `you` is the viewer's own part, `"host"`, `"undecided"` (asked while the offer is open), `"accepted"` or `"declined"`. The full view (the admin's) also lists `accepted` and `left` seat ids; every seat's view drops them, and a spectator's view has no `rematch`. The offer lives outside the engine like `voice`: it is not in the snapshot and `undo` does not touch it. It is answered over HTTP, not as an action frame ([docs/lobby.md](lobby.md#rematch-post-gamesidrematch-rematchaccept-rematchleave-adr-0164-3285)). `idle_close_at` ([ADR 0211](decisions/0211-closing-idle-tables.md) §6, omitempty) is when the server will close this started game for having had no move by a person, an RFC 3339 UTC time: present from the warning (36 hours after the last such move with the default thresholds, and never less than an hour before the close) until the next move by a person or an agent (an action, a bundle or an undo of their own), which clears it in its own frame. A bot's, a stand-in's, an admin's or the lobby's commit leaves it. The client shows it as one line over the action dock in the viewer's own clock. Public and identical for every viewer; it lives outside the engine like `voice`: not in the snapshot, and a restart forgets it until the sweep warns again. `stack_positions` ([ADR 0176](decisions/0176-a-movable-stack-panel.md), #3429, omitempty) is where the viewer dragged the stack panel to: `{ "<seat id>": { x, y } }`, `x` and `y` the panel's top-left corner as fractions (0 to 1) of the board's width and height. `FilterViewFor` keeps only the viewer's own entry, so a seat never sees another's placement and a spectator has none (a spectator can still drag the panel, but nothing is saved for them). The room stamps it from what each seat saved and drops it once the game ends. It lives outside the engine like `voice`: not in the snapshot, untouched by `undo`, and not written to disk, so a server restart puts every panel back at its default. It is saved over HTTP, not as an action frame ([docs/lobby.md](lobby.md#stack-position-put-and-delete-gamesidstack-position-adr-0176-3429)). `day_night` ([ADR 0132](decisions/0132-day-and-night.md), omitempty) is the game's day/night designation (CR 731): `"day"` or `"night"`, absent while the game has neither. It belongs to the game, so it is public and identical for every viewer. `monarch` / `initiative` (S10) are the player ID holding that designation, empty when unassigned; `promises` (S10) is the "I owe you" tally keyed `"{from}->{to}"` with zero entries dropped; `vote` (S10) is the open council's-dilemma / politics vote, absent when none is open. `discard_pending` (S13.4) maps player IDs to the number of cards each still has to discard and drives the discard prompt. `legal_moves` (S31) is the viewer's own enumerated legal moves, filled per seat by `FilterViewFor` and absent from the unfiltered view. `legal_moves_truncated` ([ADR 0122](decisions/0122-an-agent-at-the-table-a-local-mcp-seat.md) §6.1, omitempty) is `true` when the 48-move wire cap dropped anything from the viewer's own `legal_moves`, and absent otherwise; own seat only, by the same construction. A seat that needs the rest sends a [`legal_moves_request`](#legal_moves_request-client--server--adr-0122-61). `legal_prompt_cuts` (#4765, omitempty) is the enumerator's cut report for the prompts in the viewer's own `legal_moves`: each `{ source?, choice, cap, omitted, at_least? }` of [the cut report](#the-cut-report-adr-0122-62) whose `choice` names a pending choice or `"cleanup_discard"`, with `source` when a card raised the prompt. It rides every frame on which a prompt was cut, whether or not the 48-move cap also cut the list, and is absent otherwise; own seat only, by the same construction, and it covers the prompts of a seat the viewer plays for as `legal_moves` does. A card's own cuts are in `legal_actions` instead. `legal_actions` ([ADR 0105](decisions/0105-legal-action-highlights.md), omitempty) is a per-card digest of the same enumeration, under the same own-seat rule — see LegalActionsView below. While the viewer plays another seat's turn ([ADR 0167](decisions/0167-controlling-another-players-turn-emrakul-the-promised-end.md) §7), `legal_moves` also holds that seat's moves, each with `player` set to it, and the 48-move cap applies to each player's moves separately; `legal_actions` digests only the viewer's own moves, and `controlled_legal_actions` (omitempty) maps each controlled seat's player ID to the digest of its moves, under the same own-seat rule.
- **PlayerView**: `{ id, name, seat, life, poison?, energy?, speed?, coolness?, head_chef?, guild?, affiliations?, library, hand, hand_from_graveyard?, graveyard, command, commander_damage, life_history, life_lost_since_turn_of?, eliminated?, loss_cause?, final_board?, hand_kept?, mulligan_turn?, trigger_order?, trigger_order_always_ask?, auto_answers?, undo_auto_answer?, trigger_order_memory_count?, undo_blocked?, mulligans_taken?, mana_pool?, is_bot?, bot_tier?, bot_deck?, is_agent?, agent_client?, citys_blessing?, draft_notes?, dungeon?, completed_dungeons?, turn_skips?, timers?, playmat_url?, playmat_wash?, is_host?, presence?, stand_in?, emblems?, companion?, companions?, vanguard?, sideboard?, sideboard_count?, attraction_deck_count?, junkyard?, sticker_sheets?, keywords?, life_total_locked?, cant_gain_life?, cant_play_lands?, cant_play_from_hand?, ignorable_effects?, hand_revealed?, cant_lose?, cant_win?, end_gates?, counter_shields?, draw_limit?, game_name?, psychic_damage? }` — `psychic_damage` (S82 seam S10-20, omitempty) is the psychic damage the seat has been dealt this game (The Countering Runner): public, it costs no life, and a player dealt 20 loses the game (as a loss the card's text states, `loss_cause` "effect"); the engine is its only writer. `game_name` (S82 seam S10-20, omitempty) is the seat's name as the game reads it this turn, present only while an effect has changed it (Stet, Draconic Proofreader's "delete the first letter of target player's name until end of turn"); the client shows it in place of `display_name` / `name` while it is set, and it is gone after cleanup. `head_chef` (S82 seam S9-06, omitempty) is true while the player is the head chef (Ms. Bumbleflower, No Longer Kind: "like the monarch but you create a Food token rather than draw a card"); public, and moved only by the engine (the head chef's end-step Food, the transfer on combat damage, and the monarch's leave-the-game rule), so there is no action that sets it. `speed` (ADR 0138, #2122, omitempty) is the player's speed (CR 702.179): absent while they have none, then 1 to 4, and 4 is max speed (CR 702.179e). Public and identical for every viewer; the engine is its only writer (the start-your-engines state-based action and the inherent once-per-turn trigger), so there is no action that sets it. `mana_pool` (S15, omitempty) is the player's typed mana pool in tap order, as runs of one colour (#3041): `[{ color, count }]`, where `color` is a single-character symbol (`"W"`, `"U"`, `"B"`, `"R"`, `"G"`, `"C"`), `count` how many of it sit together, and adjacent mana of one colour is always one run. `restrictions` (#4694, omitempty) is the spend restrictions that run's mana carries, the `game.ManaRestrict*` tags `ManaAbilityView.restrictions` uses (mana an effect added "spend this mana only to cast spells with mana value 4 or greater"); adjacent mana of one colour with different restrictions is two runs, so a reader that plans a payment can tell them apart, and one that only counts (`ManaPoolPips`) sums them by colour as before. The amount floating is the sum of the counts, not the array's length. Before #3041 it was one string per mana, so a million floating {G} (one tap of a big Marwyn) was a four-megabyte frame. Drives the `ManaPoolPips` row in the player header. Server-side empties at every step boundary (CR 106.4) so the wire surface stays small. Public to all viewers (matches paper Magic — floating mana sits visibly next to the player). `life_history` is a per-player rolling log of `LifeChangeView` entries (`{ delta, new_total, at, seq }`, RFC3339 timestamp), bounded server-side at 50 entries and never filtered (life is public). `seq` (#703) is a per-player counter starting at 1, stamped on every recorded change (a zero delta records nothing and consumes no `seq`) and monotonic across frames. It is the only field that identifies an entry, and it is what a client must key a transient life-change cue on: the log is trimmed from the FRONT, so the array index is not stable and the entry count stops growing at the cap, while `at` reaches the wire as RFC3339 **seconds**, so two changes in the same second are indistinguishable. `seq` keeps climbing after the log stops growing; it is derived from the newest surviving entry, so it rewinds with an undo and continues correctly across a snapshot restore. Entries from a snapshot taken before #703 decode as `0`. `eliminated` is omitted unless true; set when the player has left the game — a concession (S08), a state-based loss, or an effect that says they lose (ADR 0057). An effect WIN eliminates nobody: see `GameView.outcome`. `hand_kept` is true once the player has committed via `keep_hand`; `mulligan_turn` (#2237, CR 103.5, omitempty) is true on the one seat whose turn it is to keep or mulligan, and on no seat outside the mulligan window, while the opening roll is open, or once every seat has kept (a seat that conceded is skipped, so a departure moves it on) — public, identical for every viewer; `mulligans_taken` counts mulligans in the current opening-hand window. Both omitted when false/zero. All five fields added in S08. `trigger_order` (#1968, omitempty) is the seat's trigger-order mode, `"always"` or `"never"`, absent for the default `when_it_matters`; it is **private to its seat** (`FilterViewFor` clears it for every other viewer and spectators), and it is what the client compares with its local setting before re-sending `set_trigger_order_preference`. `trigger_order_always_ask` (#1530, omitempty) is true exactly when `trigger_order` is `"always"`, kept for a client from before #1968; private on the same terms. `auto_answers` ([ADR 0127](decisions/0127-answering-repeated-prompts-for-you.md) §3, omitempty) is the seat's standing answers, `[{ key, answer }]` sorted by `key`, with `answer` `"always"` or `"never"`; **private to its seat** on the same terms, and what the client compares with `gameplay.autoAnswers` before sending `set_auto_answers`. `undo_auto_answer` (ADR 0127 amendment 2026-10-07, omitempty) is the seq of this seat's `auto_answer` log line while that automatic answer is the **top undo entry**, so an `undo` from this seat takes it back; it is absent as soon as any other commit sits on top. It is room state, stamped on each capture like `is_host`, and **private to its seat**. The client greys its notice's Undo from exactly this. `trigger_order_memory_count` (#3016, omitempty) is how many trigger orders the seat has remembered this game, for the game menu's **Forget remembered trigger orders (N)**; engine state, **private to its seat**. `undo_blocked` (#2963, omitempty) is why an `undo` from this seat would be refused by the undo stack right now: `"nothing"` (the stack is empty), `"not_yours"` (the most recent action is another seat's), `"game_over"` (ADR 0057), `"secret_vote"` (the action on top revealed a secret vote and may not be taken back, [ADR 0180](decisions/0180-secret-council.md) decision 4), `"past_bot"` (a bot has acted since: a bot's move can't be taken back) or `"too_deep"` (the room keeps snapshots for the last eight actions only); the last two refuse everyone, the admin included ([ADR 0194](decisions/0194-snapshot-only-what-someone-can-undo.md)). Absent when the stack allows it. It does not cover the per-turn budget, which stays `undos_remaining`. Room state stamped on each capture, **private to its seat**; the dock disables its Undo and shows the reason from it. `is_bot`, `bot_tier` and `bot_deck` (S31, all omitempty) mark a bot seat, one driven by an in-process `aiseat` runner instead of a browser ([ADR 0033 §9](decisions/0033-ai-bot-seat.md), [docs/bot.md](bot.md)). `is_bot` is true only on such a seat. `bot_tier` is its policy tier: `"random"`, `"heuristic"`, `"assisted"` or `"strong"`. `bot_deck` is the curated deck ID it was seated with, such as `"mono-red-aggro"`. It is empty when the bot was seated with a pasted decklist (`{tier, format, source}`). All three are public, unredacted, and absent on a human seat. The client renders the BOT chip, the robot avatar mark and the thinking pulse from them. They also ride the engine snapshot, and `bot_tier` is on the game's `seats` row as well, so a bot seat survives a restart ([docs/lobby.md](lobby.md)). `is_agent` and `agent_client` ([ADR 0122](decisions/0122-an-agent-at-the-table-a-local-mcp-seat.md) §7, S62, both omitempty) mark an **agent seat**: a guest seat played by an AI agent through an MCP client on someone's own machine, which declared itself in its join body (`agent`, [docs/lobby.md](lobby.md#post-gamesidjoin)). `is_agent` is true only on such a seat. `agent_client` is the client's declared name, normalised to at most 32 characters of `[a-z0-9._-]`, such as `"claude-code"` or `"codex"`, and `"unknown"` when the client named none. `turn_skips` ([ADR 0188](decisions/0188-skipped-turns-and-turn-bound-effects.md) Decision 9, #3559, omitempty) is how many of this player's next turns they will skip (CR 614.10: Magosi, the Waterveil; Lethal Vapors); absent at zero, and zero for a player who has left. Public and identical for every viewer. `citys_blessing` ([ADR 0096](decisions/0096-the-monarch-from-a-card-effect.md) amendment 2026-10-08, #2696, omitempty) is `true` on a seat that has the city's blessing (CR 702.131c): a player designation ascend gives and nothing takes away, so once present it stays for the rest of the game. Public and identical for every viewer, like the monarch. `dungeon` ([ADR 0203](decisions/0203-the-initiative-and-dungeons.md), #4096, omitempty) is the dungeon card this player owns in the command zone (CR 309.4): `{ id, key, name, room, rooms: [{ key, name, text, leads_to? }] }`, the rooms in printed order with the topmost first, `room` the key of the room the venture marker is in, `leads_to` the keys of the rooms each room's arrows point to (absent on the last room) and `id` the dungeon object, which is the source of its room abilities on the stack. `completed_dungeons` (omitempty) is the names of the dungeons the player has completed (CR 309.7), in order, repeats included. Both are public and identical for every viewer: a dungeon card and its marker are face up. The agent fields: both are public, unredacted and identical for every viewer, seats, spectators and the admin alike: being an agent is a fact about the seat, like `is_bot`. A seat is a bot, an agent or neither, never two. **The badge never comes off**: the server sets it when the seat is claimed, in the same commit, and nothing clears it, not a reclaim, an undo, a restart or any admin route. An agent seat never hosts and cannot link Discord. The badge is a declaration by a cooperating client: a client that does not send `agent` is not marked, and the server cannot tell it from a person. Both keys ride the engine snapshot (`isAgent`, `agentClient`), so an agent seat survives a restart with its badge. `is_host` (ADR 0075 §2.1, omitempty) is true on exactly one seat, the table host, and absent everywhere else, including on every seat of a table with no host. The host may manage the table alongside the server admin. It is public and unredacted. It is not engine state: the room stamps it on each capture from the host the lobby designated, and it moves to the next human seat in turn order when the host concedes or loses. It is never true on a bot or agent seat. See [docs/lobby.md](lobby.md#the-table-host). `playmat_url` ([ADR 0128](decisions/0128-playmats.md), omitempty) is the same-origin path of the **active** playmat of the seat's signed-in owner (they keep up to three, ADR 0128 §11, and show one), `/playmats/<uuid>`, which the client draws behind that seat's battlefield. It is public and identical for every viewer, like the seat's name, and it is never a third-party URL: the server fetched and stored the image, so a browser contacts only this server (`GET /playmats/{id}` needs a session, [docs/lobby.md](lobby.md#playmats-adr-0128)). It is absent for a guest, a bot, an agent seat and a person with none, and it is not engine state: like `is_host`, the room stamps it on each capture from what the lobby set, so it is not in the snapshot or the undo stack, and a change made mid-game (a new image in the active slot, switching or removing the active mat, a fit, an admin removing it) reaches every viewer on the next state broadcast with no new message type. A client must load it only when it is exactly `/playmats/` and a lowercase uuid (`isPlaymatPath` in `client/src/lib/playmat.ts`); the `<img>` carries `?token=` as an avatar does. `playmat_wash` (ADR 0128 amendment, omitempty) is how strongly the owner darkens that playmat under the cards, a whole percentage from 30 to 90, chosen by the owner (`PATCH /me/playmats`) and the same for every viewer; it is present only beside `playmat_url`, stamped by the room the same way, and a client draws 58 when it is absent. `land_drops_per_turn` and `lands_played_this_turn` (#500, both always present) are the two halves of the CR 305.2 land-drop badge: how many lands this seat may play this turn and how many it already has. `land_drops_per_turn` is the EFFECTIVE allowance — a controlled permanent granting extra land plays, or a one-turn grant, is already summed in — so it is normally `1`. Since #500 the engine REFUSES a land play past the allowance, so a client should disable the hand's lands once `lands_played_this_turn >= land_drops_per_turn` rather than wait for the `bad_request`. Both are public. `max_hand_size` (S13.4, always present) is the seat's EFFECTIVE maximum hand size (CR 402.2): `-1` for no maximum, otherwise a number from `0` up, normally `7`. Since [ADR 0113](decisions/0113-small-seams-for-the-s58-deck-requests.md) §3 (#2074) it is the CR 613.11 timestamp-order fold of every static that sets or changes it (Null Profusion's "is two", Jin-Gitaxias's "each opponent's … reduced by seven", Price of Knowledge's "players have no maximum") and the player's own rest-of-the-game grant; it never goes below `0`, so `-1` always means no maximum. The cleanup discard reads the same value for the active player only (CR 514.1). Public. The client shows a `HAND MAX n` or `NO HAND MAX` badge on a seat whose value is not `7`. `emblems` (#623, omitempty) is the seat's emblems (CR 114), in creation order, each `{ instance_id, label, text, level?, lines?, zone_abilities? }` — `label` is the board name ("Elspeth, Sun's Champion emblem") and `text` the emblem's printed ability, for the hover. `zone_abilities` (#5868, CR 114.4) are the emblem's activated abilities, the same `ActivatedAbilityView` rows a card's `zone_abilities` carries (Karn, Living Legacy's "Tap an untapped artifact you control: This emblem deals 1 damage to any target."), activated with an ordinary `activate_ability` whose `source_card_id` is the emblem's `instance_id`; **owner only**, taken off every other seat's frame (the controller of the owner's whole turn keeps them) because their targets are narrowed by who asks. The Ring ([ADR 0114](decisions/0114-the-ring-tempts-you.md) §2, §9, CR 701.54c) is an emblem too, labelled `"The Ring"`: its `level` is how many times the Ring has tempted the seat, its `text` is the lines it has gained so far (one per line), and `lines` is every line it can have, each `{ text, at }` with `at` the number of temptations that gains it, so a client can show the lines still to come. `level` and `lines` are absent on every other emblem. It is deliberately NOT a `ZoneView`: an emblem has no characteristics at all (CR 114.1), so there is no `CardView` to build and nothing for the card renderer, the image route or the targeting layer to do with one. Emblems are **public and unredacted** — an emblem sits face up in the command zone and any player may read it — so every seat's list reaches every viewer intact. Absent for a seat with none, which is nearly every seat. An emblem never appears in the `command` `ZoneView`: that zone is the cast surface and the commander pile, and an emblem is neither castable nor a card. Label and text are read from the catalog on every projection rather than stored, so a wording fix in a card file reaches a game already in progress. See [ADR 0064](decisions/0064-emblems.md). `companion` ([ADR 0172](decisions/0172-companion-a-card-outside-the-game.md) §5, omitempty) is the `CardView` of the companion this seat revealed as the game began, while it waits outside the game (CR 702.139a). It is absent for a seat with none and once the companion special action has put it into the hand, where it is an ordinary card. **Public and unredacted** like `emblems`: a revealed companion stays revealed. Since S10-03 a companion with Old Companion (The Companion of the Wilds) also carries, for its owner only (or the controller of the owner's turn), the cast stamps a castable card gets (`castable_here` and the rest of the cast surface): it may be cast straight from outside the game with `cast_spell` and `from_zone: "outside"`, for its own cost at its own timing; every other viewer's copy carries none. Its `special_actions` hold the `companion` row ("Put into your hand (companion)", `cost: "{3}"`, `available` per the engine's timing) for its owner only, and for a player controlling the owner's turn (ADR 0167); everyone else gets the card without them. The card is in no zone, so no other field lists it. `keywords` (#1197, #1201, CR 702.11d / CR 702.16i, omitempty) is the bare engine tokens a SEAT has right now — `"hexproof"`, `"shroud"` (#5842, CR 702.18a: Gilded Light; it stops the seat's own spells too), or a general `"protection from <quality>"` (`"protection from everything"` is the only quality a catalogued card grants a player today: Teferi's Protection, The One Ring, Leyline of Sanctity, Aegis of the Gods). Derived grants from a controlled permanent come first, then ones granted for a duration. EFFECTIVE, like `max_hand_size` and `land_drops_per_turn` — computed on every projection, not read off stored state. PUBLIC and unredacted, like `emblems`: protection and hexproof on a seat are facts about the board, and `legal_targets` already excludes a protected seat for a viewer who could otherwise see the refusal but not its reason. Absent for a seat with none, which is nearly every seat. Unlike `CardView.protection`, the wire does NOT parse the quality into a structured `ProtectionView` here — there is exactly one production quality today, so a second structured field for one value wasn't worth shipping. The client (`client/src/lib/playerKeywordBadges.ts`) title-cases the parsed quality itself rather than switching on today's two spellings, renders a badge on the seat tile beside the life total in the same visual language as a card's protection badge (#979, `KeywordBadgeRow.svelte`), and reuses the hexproof icon from `keywordIcons.ts`. `ignorable_effects` (#1986, CR 116.2d, omitempty) lists the static abilities that bear on this seat right now and that it may ignore until end of turn by sacrificing a permanent, `[{ source_id, source_name, label, sacrifice_ids, mana_cost? }]` with the choices in payment order (Damping Engine). Since #6247 a row may carry `mana_cost` (Leonin Arbiter's "{2}") with `sacrifice_ids` empty; its button pays the mana and sends `special_action { kind: "ignore_effect", card_id: source_id, strict: true, auto_tap: true }`. The seat's own frame only (and its controller's while they play it): another seat's frame, a spectator's and an opponent's drop it. The client shows one button per row that opens the sacrifice picker and sends `special_action { kind: "ignore_effect", card_id: source_id, sacrifice_id }`. `cant_play_lands` ([ADR 0109](decisions/0109-rule-gates-land-types-mana-and-cost-components.md) §4, CR 101.2, omitempty) is the clause that stops this seat playing any land from its hand right now ("Players can't play lands. — Territorial Dispute", "You can't play lands this turn — Turf Wound"), read from the same gate the play, the legal-move list and the land's own `cant_cast` read; a ban that names particular lands (City in a Bottle) or a zone other than the hand is on the land's `cant_cast` instead. Public, rendered as a NO LANDS badge. `cant_play_from_hand` ([ADR 0066](decisions/0066-granted-cast-and-play-permissions.md) amendment 2026-10-10, #2559, CR 101.2, omitempty) is the clause that stops this seat playing ANY card from its hand right now, a spell cast or a land played ("You can't play cards from your hand — Memory Vessel"). Each card in the hand carries the same clause on its own `cant_cast`, and while it is set `cant_play_lands` carries it too; the client shows one NO HAND badge for both. Public, for `cant_play_lands`' reasons. `hand_revealed` ([ADR 0199](decisions/0199-a-hand-played-revealed.md), #3953, CR 701.20a, omitempty) names why this seat plays with its hand revealed right now, one entry per source in order (`["Telepathy", "Stromgald Spy"]`): a permanent's static ("Your opponents play with their hands revealed", "Players play with their hands revealed") or a grant with a duration (Stromgald Spy's "for as long as this creature remains on the battlefield"). While it is set, every card in that hand is known to every seat, so each other seat's `hand.cards` carries all of them face up (`known_by_you`), a card drawn later included, and the owner's cards carry every other seat in `known_by_seats`; the moment it ends they are hidden again. Public and identical for every viewer; the client shows a HAND OPEN badge with the sources in its tooltip. `draw_limit` (#3927, #4016, CR 121.2b, omitempty) is the per-turn draw limit on this seat right now, `{ max, left, sources? }`: `max` is how many cards the player may draw each turn (1 under Narset, Parter of Veils or Spirit of the Labyrinth, 0 under Maralen of the Mornsong's "can't draw cards"), `left` how many more they may draw this turn, and `sources` the permanents that impose the lowest limit, by name. Derived from the battlefield on every projection, nothing stored; public and identical for every viewer. A draw the limit forbids is not performed, and a "you may draw" the player can't take is not asked (CR 121.3), so the client shows a `NO DRAW` or `DRAW MAX n` badge with the sources and the draws left in its tooltip. `cant_gain_life` ([ADR 0107](decisions/0107-state-triggers-rebound-disturb-and-damage-prevention.md) §5, CR 119.7, omitempty) is true while this seat can't gain life — a battlefield static (Leyline of Punishment, Erebos), a turn grant (Skullcrack) or the rest of the game (Screaming Nemesis). Effective and public, like `life_total_locked`. `life_total_locked` (#1200, CR 119.7 / CR 119.8, [ADR 0085](decisions/0085-life-total-cant-change.md), omitempty) is true while *"your life total can't change"* applies to this seat — Platinum Emperion's printed static, or a grant that lasts until this player's next turn (Teferi's Protection, Teferi's Reproach). EFFECTIVE and PUBLIC on the same terms as `keywords`: the derived half is not written anywhere on the engine's `Player`, so it is computed on every projection, and the lock changes what every player at the table may do — a Bolt that moves no life, a drain that drains nobody, a Phyrexian symbol this seat may not claim — so a viewer who can see the refusal but not its reason is strictly worse off. It is deliberately **not** another token inside `keywords`: that field is the bare engine ABILITY tokens a seat has and the client parses `protection from <quality>` out of it, while a life-total lock is not an ability the player has (ADR 0085 Decision 7). What it does NOT mean: damage is still dealt to the seat (it simply moves no life, so "whenever ~ is dealt damage" triggers and the CR 903.10a commander tally are unaffected), poison counters still land, and the player can still lose the game by every CR 104.3 route but their life total. The client renders it as a `LIFE` badge in the same `KeywordBadgeRow` language, appended after the keyword badges by `client/src/lib/playerKeywordBadges.ts`. `cant_lose`, `cant_win` and `end_gates` ([ADR 0057](decisions/0057-win-and-lose-by-effect.md) Decision 7, #749, all omitempty) are the "can't lose the game" / "can't win the game" gates on this seat (CR 104.3). `cant_lose` lists the causes that can't make the player lose right now — any of `"life"`, `"empty_draw"`, `"poison"`, `"commander_damage"`, `"effect"`; all five under a Platinum Angel. Concession is never in it: a player can always concede. `cant_win` is true when an effect can't make this player win (an opponent's Platinum Angel or Herald of Eternal Dawn, or their own Abyssal Persecutor); it does not stop them winning as the last player standing (CR 104.2a overrides it). `end_gates` names the sources, each `{ source?, source_name, cant_lose?, cant_win?, this_turn? }`, with `this_turn` on a gate a resolved spell granted until end of turn (Angel's Grace). EFFECTIVE and PUBLIC on the same terms as `keywords`: derived on every projection from the battlefield and resolved spells. A player behind a gate can sit at 0 or less life, 10 poison or 21 commander damage and stay in the game; the badge is how the table sees why. The client renders `CAN'T LOSE` / `CAN'T WIN` badges from these, with the sources in the tooltip. `counter_shields` ([ADR 0106](decisions/0106-five-small-seams-from-the-s50-rechecks.md) §4 decision 6, #1806, omitempty) is this seat's live "can't be countered" grants and unspent one-use promises, in the order they were made, each `{ source?, source_name, text, next_only? }`: `text` is the clause as printed ("Spells you control can't be countered this turn." from Veil of Summer, "The next creature spell you cast this turn can't be countered." from Insist), `source_name` the card it came from, and `next_only` marks a promise the seat's next matching spell will spend. A promise disappears from the list the moment a spell spends it (that spell's stack chip says it can't be countered from then on), and every entry disappears at cleanup. EFFECTIVE and PUBLIC on the same terms as `end_gates`: each came from a spell or ability the whole table watched resolve. A printed static on a permanent (Chimil, the Inner Sun) is not listed here; it is on the battlefield for everyone to read. The client renders a `NO COUNTER` badge from it, with the lines in the tooltip. `discord_id`, `discord_avatar_hash` and `display_name` (S12.5, all omitempty) are the Discord identity of a seat claimed through Discord sign-in. The client builds the avatar URL from the first two and prefers `display_name` over `name` as the seat label. **Since S34 sub-PR 4 they can change mid-game**: a seated player can link a Discord account to their seat, or move it to another one, through `GET /auth/discord/link` ([docs/lobby.md](lobby.md#get-authdiscordlink)). The change is applied through the room, so it arrives as an ordinary state broadcast to every viewer, and a client should read these fields from each frame rather than cache them per seat. No new message type. `draft_notes` (#6102, omitempty) is what the player noted during the draft their deck was drafted in (CR 905.2b: "Any player can look at this information at any time during the draft or game"): a list of `{ card, kind, number?, seat?, name?, values?, right? }`, the same notes the draft view shows (`kind` is `number`, `player`, `name`, `types`, `color`, `removed` or `guess`; a card removed face down has no `name`). Public, identical for every viewer; absent for a deck that was not drafted or noted nothing.
- **PlayerView.life_lost_since_turn_of** (#7943, omitempty): a map from player ID to the life this player has lost since that player's last turn ended, from damage and from life loss (the sum the turn tally's `LifeLost` counts, kept across turns). A player's entry is dropped from every seat as each of their turns ends, and counts from the start of the game before their first turn, so one player's entries on every seat cover the same span: that player's "this round". Zero entries are left out. Public and identical for every viewer. The heuristic bot reads its own entry on each opponent to spread its attacks across the table.
- **PlayerView.timers** (S8-20, #6479, owner answer Q11 (a), omitempty): the player's real-time timers a card started on the table clock (Noyd, Keeper of the Void's 30 minutes), in the order they started, each `{ id, source_name?, length_ms, remaining_ms, running?, prompt_id? }`. `remaining_ms` is what was left as the frame was made; `running` is true while it counts down and false once it has run out and while the table clock is held (a seat disconnected, the table paused). The client counts down locally from the frame between frames. `source_name` is the card's name as the timer started, absent when that card was not public. A timer that runs out is announced by the server's own tick (`wall_timer_ended`, not a player's action), so its "when it runs out" trigger goes on the stack while nobody acts and a fresh frame follows. Public and identical for every viewer. `prompt_id` (S9-09, omitempty) marks a timed prompt's timer ("you have ten seconds to search your library", Scavenger Hunt): it names the `PendingChoiceView.id` it bounds, so the chooser's sheet shows the same countdown. It leaves the seat when that prompt closes. When it runs out the server answers the prompt as time running out (a timed search finds nothing, CR 701.23b, and the library is still shuffled), and an answer the server receives after the table clock says time is up is treated the same way.

- **PlayerView**: `{ id, name, seat, life, poison?, energy?, speed?, coolness?, guild?, affiliations?, library, hand, graveyard, command, commander_damage, life_history, eliminated?, hand_kept?, mulligan_turn?, trigger_order?, trigger_order_always_ask?, auto_answers?, undo_auto_answer?, trigger_order_memory_count?, undo_blocked?, mulligans_taken?, mana_pool?, mana_abilities?, is_bot?, bot_tier?, bot_deck?, is_agent?, agent_client?, citys_blessing?, dungeon?, completed_dungeons?, turn_skips?, playmat_url?, playmat_wash?, is_host?, presence?, stand_in?, emblems?, companion?, companions?, vanguard?, sideboard?, sideboard_count?, attraction_deck_count?, junkyard?, sticker_sheets?, keywords?, life_total_locked?, cant_gain_life?, cant_play_lands?, cant_play_from_hand?, ignorable_effects?, hand_revealed?, cant_lose?, cant_win?, end_gates?, counter_shields?, draw_limit? }` — `speed` (ADR 0138, #2122, omitempty) is the player's speed (CR 702.179): absent while they have none, then 1 to 4, and 4 is max speed (CR 702.179e). Public and identical for every viewer; the engine is its only writer (the start-your-engines state-based action and the inherent once-per-turn trigger), so there is no action that sets it. `mana_pool` (S15, omitempty) is the player's typed mana pool in tap order, as runs of one colour (#3041): `[{ color, count }]`, where `color` is a single-character symbol (`"W"`, `"U"`, `"B"`, `"R"`, `"G"`, `"C"`), `count` how many of it sit together, and adjacent mana of one colour is always one run. `restrictions` (#4694, omitempty) is the spend restrictions that run's mana carries, the `game.ManaRestrict*` tags `ManaAbilityView.restrictions` uses (mana an effect added "spend this mana only to cast spells with mana value 4 or greater"); adjacent mana of one colour with different restrictions is two runs, so a reader that plans a payment can tell them apart, and one that only counts (`ManaPoolPips`) sums them by colour as before. The amount floating is the sum of the counts, not the array's length. Before #3041 it was one string per mana, so a million floating {G} (one tap of a big Marwyn) was a four-megabyte frame. Drives the `ManaPoolPips` row in the player header. Server-side empties at every step boundary (CR 106.4) so the wire surface stays small. Public to all viewers (matches paper Magic — floating mana sits visibly next to the player). `life_history` is a per-player rolling log of `LifeChangeView` entries (`{ delta, new_total, at, seq }`, RFC3339 timestamp), bounded server-side at 50 entries and never filtered (life is public). `seq` (#703) is a per-player counter starting at 1, stamped on every recorded change (a zero delta records nothing and consumes no `seq`) and monotonic across frames. It is the only field that identifies an entry, and it is what a client must key a transient life-change cue on: the log is trimmed from the FRONT, so the array index is not stable and the entry count stops growing at the cap, while `at` reaches the wire as RFC3339 **seconds**, so two changes in the same second are indistinguishable. `seq` keeps climbing after the log stops growing; it is derived from the newest surviving entry, so it rewinds with an undo and continues correctly across a snapshot restore. Entries from a snapshot taken before #703 decode as `0`. `eliminated` is omitted unless true; set when the player has left the game — a concession (S08), a state-based loss, or an effect that says they lose (ADR 0057). An effect WIN eliminates nobody: see `GameView.outcome`. `hand_kept` is true once the player has committed via `keep_hand`; `mulligan_turn` (#2237, CR 103.5, omitempty) is true on the one seat whose turn it is to keep or mulligan, and on no seat outside the mulligan window, while the opening roll is open, or once every seat has kept (a seat that conceded is skipped, so a departure moves it on) — public, identical for every viewer; `mulligans_taken` counts mulligans in the current opening-hand window. Both omitted when false/zero. All five fields added in S08. `trigger_order` (#1968, omitempty) is the seat's trigger-order mode, `"always"` or `"never"`, absent for the default `when_it_matters`; it is **private to its seat** (`FilterViewFor` clears it for every other viewer and spectators), and it is what the client compares with its local setting before re-sending `set_trigger_order_preference`. `trigger_order_always_ask` (#1530, omitempty) is true exactly when `trigger_order` is `"always"`, kept for a client from before #1968; private on the same terms. `auto_answers` ([ADR 0127](decisions/0127-answering-repeated-prompts-for-you.md) §3, omitempty) is the seat's standing answers, `[{ key, answer }]` sorted by `key`, with `answer` `"always"` or `"never"`; **private to its seat** on the same terms, and what the client compares with `gameplay.autoAnswers` before sending `set_auto_answers`. `undo_auto_answer` (ADR 0127 amendment 2026-10-07, omitempty) is the seq of this seat's `auto_answer` log line while that automatic answer is the **top undo entry**, so an `undo` from this seat takes it back; it is absent as soon as any other commit sits on top. It is room state, stamped on each capture like `is_host`, and **private to its seat**. The client greys its notice's Undo from exactly this. `trigger_order_memory_count` (#3016, omitempty) is how many trigger orders the seat has remembered this game, for the game menu's **Forget remembered trigger orders (N)**; engine state, **private to its seat**. `undo_blocked` (#2963, omitempty) is why an `undo` from this seat would be refused by the undo stack right now: `"nothing"` (the stack is empty), `"not_yours"` (the most recent action is another seat's), `"game_over"` (ADR 0057), `"secret_vote"` (the action on top revealed a secret vote and may not be taken back, [ADR 0180](decisions/0180-secret-council.md) decision 4), `"past_bot"` (a bot has acted since: a bot's move can't be taken back) or `"too_deep"` (the room keeps snapshots for the last eight actions only); the last two refuse everyone, the admin included ([ADR 0194](decisions/0194-snapshot-only-what-someone-can-undo.md)). Absent when the stack allows it. It does not cover the per-turn budget, which stays `undos_remaining`. Room state stamped on each capture, **private to its seat**; the dock disables its Undo and shows the reason from it. `is_bot`, `bot_tier` and `bot_deck` (S31, all omitempty) mark a bot seat, one driven by an in-process `aiseat` runner instead of a browser ([ADR 0033 §9](decisions/0033-ai-bot-seat.md), [docs/bot.md](bot.md)). `is_bot` is true only on such a seat. `bot_tier` is its policy tier: `"random"`, `"heuristic"`, `"assisted"` or `"strong"`. `bot_deck` is the curated deck ID it was seated with, such as `"mono-red-aggro"`. It is empty when the bot was seated with a pasted decklist (`{tier, format, source}`). All three are public, unredacted, and absent on a human seat. The client renders the BOT chip, the robot avatar mark and the thinking pulse from them. They also ride the engine snapshot, and `bot_tier` is on the game's `seats` row as well, so a bot seat survives a restart ([docs/lobby.md](lobby.md)). `is_agent` and `agent_client` ([ADR 0122](decisions/0122-an-agent-at-the-table-a-local-mcp-seat.md) §7, S62, both omitempty) mark an **agent seat**: a guest seat played by an AI agent through an MCP client on someone's own machine, which declared itself in its join body (`agent`, [docs/lobby.md](lobby.md#post-gamesidjoin)). `is_agent` is true only on such a seat. `agent_client` is the client's declared name, normalised to at most 32 characters of `[a-z0-9._-]`, such as `"claude-code"` or `"codex"`, and `"unknown"` when the client named none. `turn_skips` ([ADR 0188](decisions/0188-skipped-turns-and-turn-bound-effects.md) Decision 9, #3559, omitempty) is how many of this player's next turns they will skip (CR 614.10: Magosi, the Waterveil; Lethal Vapors); absent at zero, and zero for a player who has left. Public and identical for every viewer. `citys_blessing` ([ADR 0096](decisions/0096-the-monarch-from-a-card-effect.md) amendment 2026-10-08, #2696, omitempty) is `true` on a seat that has the city's blessing (CR 702.131c): a player designation ascend gives and nothing takes away, so once present it stays for the rest of the game. Public and identical for every viewer, like the monarch. `dungeon` ([ADR 0203](decisions/0203-the-initiative-and-dungeons.md), #4096, omitempty) is the dungeon card this player owns in the command zone (CR 309.4): `{ id, key, name, room, rooms: [{ key, name, text, leads_to? }] }`, the rooms in printed order with the topmost first, `room` the key of the room the venture marker is in, `leads_to` the keys of the rooms each room's arrows point to (absent on the last room) and `id` the dungeon object, which is the source of its room abilities on the stack. `completed_dungeons` (omitempty) is the names of the dungeons the player has completed (CR 309.7), in order, repeats included. Both are public and identical for every viewer: a dungeon card and its marker are face up. The agent fields: both are public, unredacted and identical for every viewer, seats, spectators and the admin alike: being an agent is a fact about the seat, like `is_bot`. A seat is a bot, an agent or neither, never two. **The badge never comes off**: the server sets it when the seat is claimed, in the same commit, and nothing clears it, not a reclaim, an undo, a restart or any admin route. An agent seat never hosts and cannot link Discord. The badge is a declaration by a cooperating client: a client that does not send `agent` is not marked, and the server cannot tell it from a person. Both keys ride the engine snapshot (`isAgent`, `agentClient`), so an agent seat survives a restart with its badge. `is_host` (ADR 0075 §2.1, omitempty) is true on exactly one seat, the table host, and absent everywhere else, including on every seat of a table with no host. The host may manage the table alongside the server admin. It is public and unredacted. It is not engine state: the room stamps it on each capture from the host the lobby designated, and it moves to the next human seat in turn order when the host concedes or loses. It is never true on a bot or agent seat. See [docs/lobby.md](lobby.md#the-table-host). `playmat_url` ([ADR 0128](decisions/0128-playmats.md), omitempty) is the same-origin path of the **active** playmat of the seat's signed-in owner (they keep up to three, ADR 0128 §11, and show one), `/playmats/<uuid>`, which the client draws behind that seat's battlefield. It is public and identical for every viewer, like the seat's name, and it is never a third-party URL: the server fetched and stored the image, so a browser contacts only this server (`GET /playmats/{id}` needs a session, [docs/lobby.md](lobby.md#playmats-adr-0128)). It is absent for a guest, a bot, an agent seat and a person with none, and it is not engine state: like `is_host`, the room stamps it on each capture from what the lobby set, so it is not in the snapshot or the undo stack, and a change made mid-game (a new image in the active slot, switching or removing the active mat, a fit, an admin removing it) reaches every viewer on the next state broadcast with no new message type. A client must load it only when it is exactly `/playmats/` and a lowercase uuid (`isPlaymatPath` in `client/src/lib/playmat.ts`); the `<img>` carries `?token=` as an avatar does. `playmat_wash` (ADR 0128 amendment, omitempty) is how strongly the owner darkens that playmat under the cards, a whole percentage from 30 to 90, chosen by the owner (`PATCH /me/playmats`) and the same for every viewer; it is present only beside `playmat_url`, stamped by the room the same way, and a client draws 58 when it is absent. `land_drops_per_turn` and `lands_played_this_turn` (#500, both always present) are the two halves of the CR 305.2 land-drop badge: how many lands this seat may play this turn and how many it already has. `land_drops_per_turn` is the EFFECTIVE allowance — a controlled permanent granting extra land plays, or a one-turn grant, is already summed in — so it is normally `1`. Since #500 the engine REFUSES a land play past the allowance, so a client should disable the hand's lands once `lands_played_this_turn >= land_drops_per_turn` rather than wait for the `bad_request`. Both are public. `max_hand_size` (S13.4, always present) is the seat's EFFECTIVE maximum hand size (CR 402.2): `-1` for no maximum, otherwise a number from `0` up, normally `7`. Since [ADR 0113](decisions/0113-small-seams-for-the-s58-deck-requests.md) §3 (#2074) it is the CR 613.11 timestamp-order fold of every static that sets or changes it (Null Profusion's "is two", Jin-Gitaxias's "each opponent's … reduced by seven", Price of Knowledge's "players have no maximum") and the player's own rest-of-the-game grant; it never goes below `0`, so `-1` always means no maximum. The cleanup discard reads the same value for the active player only (CR 514.1). Public. The client shows a `HAND MAX n` or `NO HAND MAX` badge on a seat whose value is not `7`. `emblems` (#623, omitempty) is the seat's emblems (CR 114), in creation order, each `{ instance_id, label, text, level?, lines?, zone_abilities? }` — `label` is the board name ("Elspeth, Sun's Champion emblem") and `text` the emblem's printed ability, for the hover. `zone_abilities` (#5868, CR 114.4) are the emblem's activated abilities, the same `ActivatedAbilityView` rows a card's `zone_abilities` carries (Karn, Living Legacy's "Tap an untapped artifact you control: This emblem deals 1 damage to any target."), activated with an ordinary `activate_ability` whose `source_card_id` is the emblem's `instance_id`; **owner only**, taken off every other seat's frame (the controller of the owner's whole turn keeps them) because their targets are narrowed by who asks. The Ring ([ADR 0114](decisions/0114-the-ring-tempts-you.md) §2, §9, CR 701.54c) is an emblem too, labelled `"The Ring"`: its `level` is how many times the Ring has tempted the seat, its `text` is the lines it has gained so far (one per line), and `lines` is every line it can have, each `{ text, at }` with `at` the number of temptations that gains it, so a client can show the lines still to come. `level` and `lines` are absent on every other emblem. It is deliberately NOT a `ZoneView`: an emblem has no characteristics at all (CR 114.1), so there is no `CardView` to build and nothing for the card renderer, the image route or the targeting layer to do with one. Emblems are **public and unredacted** — an emblem sits face up in the command zone and any player may read it — so every seat's list reaches every viewer intact. Absent for a seat with none, which is nearly every seat. An emblem never appears in the `command` `ZoneView`: that zone is the cast surface and the commander pile, and an emblem is neither castable nor a card. Label and text are read from the catalog on every projection rather than stored, so a wording fix in a card file reaches a game already in progress. See [ADR 0064](decisions/0064-emblems.md). `companion` ([ADR 0172](decisions/0172-companion-a-card-outside-the-game.md) §5, omitempty) is the `CardView` of the companion this seat revealed as the game began, while it waits outside the game (CR 702.139a). It is absent for a seat with none and once the companion special action has put it into the hand, where it is an ordinary card. **Public and unredacted** like `emblems`: a revealed companion stays revealed. Since S10-03 a companion with Old Companion (The Companion of the Wilds) also carries, for its owner only (or the controller of the owner's turn), the cast stamps a castable card gets (`castable_here` and the rest of the cast surface): it may be cast straight from outside the game with `cast_spell` and `from_zone: "outside"`, for its own cost at its own timing; every other viewer's copy carries none. Its `special_actions` hold the `companion` row ("Put into your hand (companion)", `cost: "{3}"`, `available` per the engine's timing) for its owner only, and for a player controlling the owner's turn (ADR 0167); everyone else gets the card without them. The card is in no zone, so no other field lists it. `companions` (S9-05, #6479, omitempty) lists every companion the seat has waiting outside the game, in order, when there is more than one (The Keeper of Kaldra adds three mid-game); it is absent with one or none, and when present its first entry is `companion`. Same posture as `companion`: public, each entry's `special_actions` its owner's alone, and each entry's `companion` row sends `special_action { card_id, kind: "companion" }` for that card. `keywords` (#1197, #1201, CR 702.11d / CR 702.16i, omitempty) is the bare engine tokens a SEAT has right now — `"hexproof"`, `"shroud"` (#5842, CR 702.18a: Gilded Light; it stops the seat's own spells too), or a general `"protection from <quality>"` (`"protection from everything"` is the only quality a catalogued card grants a player today: Teferi's Protection, The One Ring, Leyline of Sanctity, Aegis of the Gods). Derived grants from a controlled permanent come first, then ones granted for a duration. EFFECTIVE, like `max_hand_size` and `land_drops_per_turn` — computed on every projection, not read off stored state. PUBLIC and unredacted, like `emblems`: protection and hexproof on a seat are facts about the board, and `legal_targets` already excludes a protected seat for a viewer who could otherwise see the refusal but not its reason. Absent for a seat with none, which is nearly every seat. Unlike `CardView.protection`, the wire does NOT parse the quality into a structured `ProtectionView` here — there is exactly one production quality today, so a second structured field for one value wasn't worth shipping. The client (`client/src/lib/playerKeywordBadges.ts`) title-cases the parsed quality itself rather than switching on today's two spellings, renders a badge on the seat tile beside the life total in the same visual language as a card's protection badge (#979, `KeywordBadgeRow.svelte`), and reuses the hexproof icon from `keywordIcons.ts`. `ignorable_effects` (#1986, CR 116.2d, omitempty) lists the static abilities that bear on this seat right now and that it may ignore until end of turn by sacrificing a permanent, `[{ source_id, source_name, label, sacrifice_ids, mana_cost? }]` with the choices in payment order (Damping Engine). Since #6247 a row may carry `mana_cost` (Leonin Arbiter's "{2}") with `sacrifice_ids` empty; its button pays the mana and sends `special_action { kind: "ignore_effect", card_id: source_id, strict: true, auto_tap: true }`. The seat's own frame only (and its controller's while they play it): another seat's frame, a spectator's and an opponent's drop it. The client shows one button per row that opens the sacrifice picker and sends `special_action { kind: "ignore_effect", card_id: source_id, sacrifice_id }`. `cant_play_lands` ([ADR 0109](decisions/0109-rule-gates-land-types-mana-and-cost-components.md) §4, CR 101.2, omitempty) is the clause that stops this seat playing any land from its hand right now ("Players can't play lands. — Territorial Dispute", "You can't play lands this turn — Turf Wound"), read from the same gate the play, the legal-move list and the land's own `cant_cast` read; a ban that names particular lands (City in a Bottle) or a zone other than the hand is on the land's `cant_cast` instead. Public, rendered as a NO LANDS badge. `cant_play_from_hand` ([ADR 0066](decisions/0066-granted-cast-and-play-permissions.md) amendment 2026-10-10, #2559, CR 101.2, omitempty) is the clause that stops this seat playing ANY card from its hand right now, a spell cast or a land played ("You can't play cards from your hand — Memory Vessel"). Each card in the hand carries the same clause on its own `cant_cast`, and while it is set `cant_play_lands` carries it too; the client shows one NO HAND badge for both. Public, for `cant_play_lands`' reasons. `hand_revealed` ([ADR 0199](decisions/0199-a-hand-played-revealed.md), #3953, CR 701.20a, omitempty) names why this seat plays with its hand revealed right now, one entry per source in order (`["Telepathy", "Stromgald Spy"]`): a permanent's static ("Your opponents play with their hands revealed", "Players play with their hands revealed") or a grant with a duration (Stromgald Spy's "for as long as this creature remains on the battlefield"). While it is set, every card in that hand is known to every seat, so each other seat's `hand.cards` carries all of them face up (`known_by_you`), a card drawn later included, and the owner's cards carry every other seat in `known_by_seats`; the moment it ends they are hidden again. Public and identical for every viewer; the client shows a HAND OPEN badge with the sources in its tooltip. `draw_limit` (#3927, #4016, CR 121.2b, omitempty) is the per-turn draw limit on this seat right now, `{ max, left, sources? }`: `max` is how many cards the player may draw each turn (1 under Narset, Parter of Veils or Spirit of the Labyrinth, 0 under Maralen of the Mornsong's "can't draw cards"), `left` how many more they may draw this turn, and `sources` the permanents that impose the lowest limit, by name. Derived from the battlefield on every projection, nothing stored; public and identical for every viewer. A draw the limit forbids is not performed, and a "you may draw" the player can't take is not asked (CR 121.3), so the client shows a `NO DRAW` or `DRAW MAX n` badge with the sources and the draws left in its tooltip. `cant_gain_life` ([ADR 0107](decisions/0107-state-triggers-rebound-disturb-and-damage-prevention.md) §5, CR 119.7, omitempty) is true while this seat can't gain life — a battlefield static (Leyline of Punishment, Erebos), a turn grant (Skullcrack) or the rest of the game (Screaming Nemesis). Effective and public, like `life_total_locked`. `life_total_locked` (#1200, CR 119.7 / CR 119.8, [ADR 0085](decisions/0085-life-total-cant-change.md), omitempty) is true while *"your life total can't change"* applies to this seat — Platinum Emperion's printed static, or a grant that lasts until this player's next turn (Teferi's Protection, Teferi's Reproach). EFFECTIVE and PUBLIC on the same terms as `keywords`: the derived half is not written anywhere on the engine's `Player`, so it is computed on every projection, and the lock changes what every player at the table may do — a Bolt that moves no life, a drain that drains nobody, a Phyrexian symbol this seat may not claim — so a viewer who can see the refusal but not its reason is strictly worse off. It is deliberately **not** another token inside `keywords`: that field is the bare engine ABILITY tokens a seat has and the client parses `protection from <quality>` out of it, while a life-total lock is not an ability the player has (ADR 0085 Decision 7). What it does NOT mean: damage is still dealt to the seat (it simply moves no life, so "whenever ~ is dealt damage" triggers and the CR 903.10a commander tally are unaffected), poison counters still land, and the player can still lose the game by every CR 104.3 route but their life total. The client renders it as a `LIFE` badge in the same `KeywordBadgeRow` language, appended after the keyword badges by `client/src/lib/playerKeywordBadges.ts`. `cant_lose`, `cant_win` and `end_gates` ([ADR 0057](decisions/0057-win-and-lose-by-effect.md) Decision 7, #749, all omitempty) are the "can't lose the game" / "can't win the game" gates on this seat (CR 104.3). `cant_lose` lists the causes that can't make the player lose right now — any of `"life"`, `"empty_draw"`, `"poison"`, `"commander_damage"`, `"effect"`; all five under a Platinum Angel. Concession is never in it: a player can always concede. `cant_win` is true when an effect can't make this player win (an opponent's Platinum Angel or Herald of Eternal Dawn, or their own Abyssal Persecutor); it does not stop them winning as the last player standing (CR 104.2a overrides it). `end_gates` names the sources, each `{ source?, source_name, cant_lose?, cant_win?, this_turn? }`, with `this_turn` on a gate a resolved spell granted until end of turn (Angel's Grace). EFFECTIVE and PUBLIC on the same terms as `keywords`: derived on every projection from the battlefield and resolved spells. A player behind a gate can sit at 0 or less life, 10 poison or 21 commander damage and stay in the game; the badge is how the table sees why. The client renders `CAN'T LOSE` / `CAN'T WIN` badges from these, with the sources in the tooltip. `counter_shields` ([ADR 0106](decisions/0106-five-small-seams-from-the-s50-rechecks.md) §4 decision 6, #1806, omitempty) is this seat's live "can't be countered" grants and unspent one-use promises, in the order they were made, each `{ source?, source_name, text, next_only? }`: `text` is the clause as printed ("Spells you control can't be countered this turn." from Veil of Summer, "The next creature spell you cast this turn can't be countered." from Insist), `source_name` the card it came from, and `next_only` marks a promise the seat's next matching spell will spend. A promise disappears from the list the moment a spell spends it (that spell's stack chip says it can't be countered from then on), and every entry disappears at cleanup. EFFECTIVE and PUBLIC on the same terms as `end_gates`: each came from a spell or ability the whole table watched resolve. A printed static on a permanent (Chimil, the Inner Sun) is not listed here; it is on the battlefield for everyone to read. The client renders a `NO COUNTER` badge from it, with the lines in the tooltip. `discord_id`, `discord_avatar_hash` and `display_name` (S12.5, all omitempty) are the Discord identity of a seat claimed through Discord sign-in. The client builds the avatar URL from the first two and prefers `display_name` over `name` as the seat label. **Since S34 sub-PR 4 they can change mid-game**: a seated player can link a Discord account to their seat, or move it to another one, through `GET /auth/discord/link` ([docs/lobby.md](lobby.md#get-authdiscordlink)). The change is applied through the room, so it arrives as an ordinary state broadcast to every viewer, and a client should read these fields from each frame rather than cache them per seat. No new message type. **`mana_abilities`** (#4885) lists the mana abilities the player has, bound to no card: `{ source, label, life_cost, produced, usable }` per ability (Channel: `life_cost` 1, `produced` `"{C}"`), activated with `activate_mana_ability { player_ability: source }`; `usable` is false while the life can't be paid. Absent for a seat with none.
  `guild` (S82 seam S8-13, omitempty) is the player's Ravnican guild as its two colour letters in WUBRG order (`"WU"` is Azorius). `affiliations` (omitempty) are the clans, colleges and roles a face-up plane gave the player, each `{ kind, value }` with `kind` one of `clan`, `college`, `super` (Goldengrave, Strixhaven Rivalry, Showdown of the Supers); an affiliation ends when its plane leaves the face-up set. Both are public and identical for every viewer: a plane's secret choice is stored only once it is revealed.
- **PlayerView.mana_abilities** (#4885): `PlayerManaAbilityView[]`, `{ source, label, life_cost, produced, usable, uses_left? }`, each a mana ability the player has bound to no card, activated with `activate_mana_ability { player_ability: source }`. `uses_left` (S82 GAP12, #6479, omitempty) is sent only for one limited to so many uses a turn, The Snapstone Wielder's pool of mana of any color (owner answer Q35): how many uses are left this turn, `0` included. Such an ability costs no life (`life_cost` 0); `usable` is false once none is left or on another player's turn.
- **ZoneView**: `{ kind, owner?, count, cards[] }` — `owner` omitted for shared zones
- **`no_commanders`** (`GameView.no_commanders`, omitempty, [ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) slice 1): true when no seat brought a commander, which is when the client hides its commander UI (the commander damage setting and its mention in the table-settings tooltips; the command zone strip and the commander damage rows are already drawn only for a commander). It reads the cards, not the format: absent at every table with a commander, so a Commander table's view is unchanged, and a Standard table of sixty-card decks sets it. Public and identical for every viewer.
- **MatchView** (`GameView.match`, absent at a table with no match, which is every Commander table, [ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §3): `{ best_of, game, wins[], games[]?, over?, winner_seat?, conceded_seat?, sideboarding? }`. A match is one or three games between the same two players at one table; a best-of-one table has a `match` too, with `best_of: 1`, and a client shows a score only when `best_of` is more than 1. `game` is the number of the game in play, or of the last game played while the table is between games or the match is over. `wins` is each seat's games won, by seat index. `games` is every finished game, in order: `{ winner_seat?, cause?, starting_seat, turns }`, `winner_seat` absent for a drawn game and `cause` the game outcome's cause. A drawn game counts for nobody; the match is won by the first seat to win two games, and after three games by the seat with more wins, or is drawn. Once `over` is true, `winner_seat` is the seat that won the match (absent for a draw) and `conceded_seat` the seat that conceded it, if one did. The table's `state` is `"ended"` only when the match is over, and `outcome` is then its last game's (or `cause: "match_conceded"` for a match conceded between games): read the match's winner from `match.winner_seat`.
  - **`sideboarding`** is the window between two games: `{ deadline, seconds_left, ready[], chooser_seat, play_first?, deck_min, sideboard_max, pools[]? }`. While it is present, `state` is `"active"` (the table is in play), the board, the zones and the log are the finished game's, `outcome` is absent, `legal_moves` is empty, and every action but `set_match_deck`, `choose_play_first`, `sideboard_ready`, `concede_match`, a seat's own preferences and the table settings is refused with `bad_request` ("the table is between games of the match"). `deadline` (RFC 3339 UTC) is when the next game begins whoever is ready, and `seconds_left` the same by the server's clock when the frame was built. `ready` is the seats that are ready; a bot seat always is. `chooser_seat` chooses who plays first (CR 103.1: the loser of the previous game, or after a drawn game whoever chose for it) and `play_first` is that choice as it stands, sent to the chooser alone. `deck_min` and `sideboard_max` are the format's deck check; `sideboard_any` is true, and `sideboard_max` not to be read, at a `limited` table, whose sideboard is the rest of a card pool and has no size limit (CR 100.4b, #5440). `pools` is `[{ seat, player_id, deck[], sideboard[], registered[] }]`: a seat's deck and sideboard as they stand, each card a CardView whose `instance_id` is its **pool id** (stable for the match, and not the id any game's copy of the card has), and `registered` the pool ids of the deck as it was registered. A player's frame carries their own pool only and a spectator's none. A deck returns to its registered list only when the match ends: sideboarding never changes a saved deck, and a rematch seats the registered lists.
- **PlanechaseView** (`GameView.planechase`, absent unless the table plays Planechase, [ADR 0216](decisions/0216-planechase-as-a-table-option.md) §9): `{ planar_controller?, deck_count, face_up[], die_rolls, die_cost, no_planar_die? }`. `planar_controller` is the planar controller's player ID (CR 901.6: the active player), empty until the starting player is known. `deck_count` is the communal planar deck's size; its cards are on nobody's wire. `face_up` is the face-up plane cards as ordinary CardViews (`layout: "planar"`), public to every viewer, empty until every opening hand is kept (CR 901.5). A face-up plane's activated abilities (CR 311.4, S9-02: Waffle Hovel's "{5}: Target creature you control fights …") ride its CardView's `zone_abilities`, on the planar controller's frame alone (CR 901.6; the target sets are narrowed by who is asking, as a graveyard card's rows are); they are sent as an ordinary `activate_ability` with the plane's `instance_id` as `source_card_id`. A face-up plane's mana abilities (CR 605.1a, S10-06: The Food Court's "Sacrifice three Foods: Add {W}{U}{B}{R}{G}") ride its `zone_mana_abilities` on the same frame, with their sacrifice options and condition stamps, and are sent as an ordinary `activate_mana_ability` with the plane's `instance_id` as `card_id`. `die_rolls` is how many times the planar die special action has been taken this turn; `die_cost` is what the active player would pay to take it now (`"{0}"`, `"{1}"` …), priced by the CR 601.2f pass. `no_planar_die` (S82 seam S10-05) is set when the table is not playing Planechase and an effect put a plane face up anyway (Seek Bolas's Counsel's "Planeswalk to Pools of Becoming", owner answer Q23): the plane works as at a Planechase table, but there is no planar deck (`deck_count` 0) and no planar die, so `die_cost` is empty, the die is never offered and no die button is shown.
- **VanguardView** (`PlayerView.vanguard`, absent unless the table plays Vanguard, [ADR 0232](decisions/0232-vanguard-as-a-table-option.md) §6): `{ card, hand_modifier, life_modifier }`. `card` is the seat's vanguard card (CR 313, CR 902), an ordinary CardView, public (it is face up from the start, CR 902.3). Its `zone_abilities` are the abilities its owner may activate from the command zone (CR 902.7), sent as `activate_ability` with its `instance_id`, and are the owner's alone: every other viewer gets the card without them. `hand_modifier` is added to the owner's starting and maximum hand size of seven (CR 902.5); `life_modifier` to the owner's starting life (CR 902.4, on top of the table's starting life). The table option is `settings.vanguard`.
- **`PlayerView.rank`** (absent unless the table plays with Rank cards, seam S7-21, ADR 0232's 2026-12-06 amendment): the seat's Rank card, an ordinary CardView, public (it is face up from the start). As for a vanguard, its `zone_abilities` are the abilities its owner may activate from the command zone, sent as `activate_ability` with its `instance_id`, and are the owner's alone, with one exception (seam S10-04, First Officer (Rank)'s "You may activate another player's rank ability this turn"): while a seat holds that permission, its view of every other seat's rank carries that rank's rows as the permitted seat may activate them (stamped with it as the activator, `once_used` false), and it sends them as `activate_ability` with the other rank's `instance_id`; one activation spends the permission, which also ends with the turn. A rank that says "You choose the starting player" (Captain) opens the opening-roll window with its owner already the `chooser` and no die to roll, so the ordinary `choose_starting_player` answers it. The table option is `settings.ranks`.
- **ArchenemyView** (`GameView.archenemy`, absent unless the table plays Archenemy, [ADR 0231](decisions/0231-archenemy-as-a-table-option.md) §7): `{ archenemy, deck_count, schemes[] }`. `archenemy` is the archenemy's player ID (CR 904.2a). `deck_count` is the scheme deck's size; its cards are on nobody's wire. `schemes` is the face-up schemes as ordinary CardViews (`layout: "scheme"`), public to every viewer, in the order they were set in motion: an ongoing scheme stays until it is abandoned (CR 904.11), a non-ongoing one only until no scheme ability is left to leave the stack (CR 704.6e). A face-up scheme is never in `emblems`. The settings key `archenemy` (`TableSettingsView.archenemy`, absent when off) is `-1` for an archenemy chosen at random as the game starts, or the 1-based seat the host chose; the lobby refuses to turn it on (`archenemy is not offered on this server yet`) until ADR 0231's team map and client slices land.
- **CardView**: `{ instance_id, name, owner, controller, scryfall_id?, is_token?, oracle_id?, type_line?, colors?, power?, toughness?, tapped?, counters?, is_commander?, is_companion?, attraction_lights?, stickers?, battle_x?, battle_y?, attacking_target?, blocking_target?, auto?, target_mode?, mana_cost?, produced_mana?, mana_abilities?, abilities?, face_down?, face_down_kind?, face_visible?, phased_out? }` — **S16:** `power`, `toughness`, `type_line`, `colors`, and `abilities` carry the *effective* (post-CR-613-layer-resolution) characteristics, not printed. `power` retains its zero clamp for combat damage; `negative_power` (#825, omitted unless below zero) carries the signed effective power including counters for comparisons such as skulk. Use `negative_power` when present and `power` otherwise. Both fields are redacted for unknown cards. `starting_loyalty` (#6595, omitempty) is the loyalty a planeswalker card enters the battlefield with (CR 306.5b), printed like `power` and sent in every zone, so a bot can price a planeswalker in hand by the loyalty it will have; absent on any other card, and redacted for unknown cards. The wire keys are unchanged; only the resolution semantics are. Cards with no static ability affecting them produce identical wire output to pre-S16 (printed == effective). When an anthem is in play, the controlled creature's `power` / `toughness` arrive +1; when Mycosynth Lattice is in play, every permanent's `type_line` includes `"Artifact"`; when Lord of Atlantis is in play, other Merfolk creatures' `abilities` includes `"islandwalk"`. `colors` is the current `[]string` of `"W"`, `"U"`, `"B"`, `"R"`, and `"G"`, including layer-5 changes; absent means colorless, and a consumer must never infer color from `mana_cost` — a devoid card (CR 702.114a, #2152) prints coloured pips and has no `colors` in any zone, and carries `"devoid"` in `abilities`. It is redacted with other card characteristics. **S82 S8-01 (#6479):** `mana_cost` is the card's current mana cost: an Alchemy perpetual change ("its mana cost perpetually becomes {5}", "perpetually incorporates {1}{G}") is shown in every zone, and `colors` follows the changed cost. No new field. `abilities` (S16, omitempty) is a `[]string` of canonical keyword names ("flying", "first strike", "trample", "islandwalk", "fear", "intimidate", "shadow", "horsemanship", "skulk", "infect", "wither", etc.). Toxic (#748, [ADR 0056](decisions/0056-infect-wither-toxic.md), CR 702.164) is the one token that carries a number, `"toxic N"`, and it is CUMULATIVE: a creature may carry several entries (`["toxic 1", "toxic 1"]` for a Rat under Karumonix) and its toxic total is the sum of every N (CR 702.164b), so a client must not dedupe the list before summing. `"annihilator N"` (#2073, [ADR 0113](decisions/0113-small-seams-for-the-s58-deck-requests.md) §2, CR 702.86) is numbered the same way and is cumulative too: each entry is one instance and one attack trigger, so an Eldrazi with a printed annihilator 4 under Eldrazi Conscription carries `["annihilator 4", "annihilator 2"]`. `"modular N"` (#2012, CR 702.43) is numbered and cumulative the same way. `"prowess"` (#706, CR 702.108b) is the other cumulative token: each entry is one instance and one trigger, so Ty Lee under Sokka carries `["flash", "prowess", "prowess"]`; `"evolve"`, `"undying"`, `"persist"` (#2075) and `"exalted"` (#2538, one entry per exalted counter too) and `"decayed"` (#2650, likewise) are cumulative the same way; the badge row may dedupe it for display — drives S18's keyword renderer; behavior of the keywords lands with S18 (combat sub-step rewrite). Non-protocol-bumping change: pre-S16 clients ignore the unknown `abilities` field harmlessly. `mana_cost` (S15, omitempty) is the card's printed cost string in Scryfall format (`"{2}{R}{R}"`, `"{X}{G}"`, `"{W/U}{W/U}"`); the parser accepts generic, colored (`{W|U|B|R|G|C}`), variable (`{X}`), hybrid two-color (`{W/U}`), hybrid generic (`{N/W}`), phyrexian (`{W/P}`), and snow (`{S}`) symbols. Drives the cost chip on the cast modal and the strict-mode gate. Empty / omitted ⇒ treated as costless (for cards Scryfall ingestion couldn't parse, which the cost gate emits as an `EventCostWarning` rather than rejecting). Redacted to empty for cards the viewer is not a `known_by` of. `produced_mana` (S15, omitempty) is the parsed Scryfall `produced_mana` field (e.g. `"{C}{C}"` for Sol Ring, `"{W|U|B|R|G}"` for Birds of Paradise) — informational; the canonical activation surface is `mana_abilities`. `mana_abilities` (S15, omitempty) is the per-ability projection the client renders into the right-click "tap for mana" menu: each entry is `{ "label": string, "produced": string, "cost_tap"?: bool, "cost_sacrifice"?: bool }`. **#6595:** an entry whose cost sacrifices ANOTHER permanent (Ashnod's Altar's "Sacrifice a creature") carries `sacrifices_other: true` in every zone, read off the catalog; `sacrifice_label` and `sacrifice_options`, the legal picks, are stamped on the battlefield only. Synthetic basic-land abilities are rendered into this list when the catalog has nothing registered (Forest → `[{"label": "Add {G}", "produced": "{G}", "cost_tap": true}]`). `scryfall_id` is stamped at deck-import time and lets the client resolve images via `GET /cards/{id}/image`. Omitted for placeholder cards (demo game seeded via `CMDCTRL_SEED_DEMO`). **[ADR 0078](decisions/0078-token-art.md)**: for a TOKEN, `scryfall_id` (when present) is a Scryfall **token printing** the server resolved from the token's name / type line / P/T / colors — an id chosen for its ART, not a card this player owns or could look up as a purchasable printing, and it may change between one process and the next if the underlying Scryfall dump refreshes (a token already on the battlefield keeps whatever id it was minted with). `is_companion` ([ADR 0172](decisions/0172-companion-a-card-outside-the-game.md) §3, omitempty) marks a deck's revealed companion, outside the game (`PlayerView.companion`) or after it has come into the game; it grants nothing, is public, and is cleared with the other identity fields on the non-knower redaction. `is_token` (ADR 0078, omitempty) is `true` for a token (CR 111, the same printed-type-line test the CR 704.5d state-based action uses) and absent for a real card — public, so it survives the non-knower redaction exactly like `face_down_kind` and `phased_out` (`face_down_view_test.go`'s `redactedCardKeys` pins this). A pre-ADR-0078 client ignores the unknown key harmlessly. `token_copy` (#3043, omitempty) is `true` on a token that is a copy of a real card (CR 707.2 — a token carrying an oracle ID; a hand-written token has none) and always alongside `is_token`; the copy renders the original's art and frame, so the client marks it "TOKEN COPY". Public like `is_token`. `oracle_id` (S14) is the Scryfall oracle-level identifier (stable across printings) and is the catalog lookup key — every printing of Lightning Bolt shares one `oracle_id`. `type_line` (e.g. "Legendary Creature — Human Wizard"), `power`, and `toughness` carry Scryfall data the client uses to filter creature-only UIs and label combat rows; all three omitted for placeholder cards. `battle_x` / `battle_y` are normalised positions in `[0, 1]` stamped by `set_battlefield_position` (S06+). **Sent for battlefield cards only, and for every one of them (#29)** — so an absent pair means "this card is not on the battlefield", never "this card is at the origin". They previously carried `omitempty` on a plain float and so vanished whenever the position was `(0, 0)`, which conflated a deliberate origin stamp with a permanent nobody had positioned. The origin is a routine value, not an exotic one: `set_battlefield_position` *clamps* rather than rejects, so every negative and NaN coordinate lands on exactly 0, and `x = 0` is "first in the row" for the client's within-row sort. Outside the battlefield the pair is omitted because it is meaningless there — zone exit clears it — and those zones are the bulk of every frame. Note this makes the wire honest rather than more expressive: `game.Card` carries no "positioned" flag, so "on the battlefield but never positioned" is not a state the server can distinguish from `(0, 0)`; such a card reports `(0, 0)`. Clients should keep an `?? 0` fallback — replays captured before this change omit the pair on battlefield cards too. `attacking_target` (player UUID) and `blocking_target` (attacker instance UUID) are set by `declare_attacker` / `declare_blocker` and cleared on zone exit and by `clear_combat`. Both omitted when not set. **#1706:** a creature that can block more than one attacker carries `block_capacity` (how many, when two or more — High Ground, Two-Headed Giant of Foriys, a monstrous Hundred-Handed One's 100) or `blocks_any_number: true` (Palace Guard), both omitted for the ordinary creature that blocks one; they are read off the effective characteristic and are public. `cant_block_alone` (#5396, omitempty) marks a creature that can't block alone (CR 506.5, 509.1b): it may block only beside another blocker of its controller's; public, and cleared on a face-down permanent. `attack_cost` / `block_cost` (#6190, omitempty) are the NON-MANA costs this creature's controller must pay to attack or block with it (CR 508.1h / 509.1d) — Exalted Dragon's land, Hollow Warrior's tapped creature, Floodtide Serpent's returned enchantment — each entry `{ kind: "sacrifice" | "tap" | "return", clause?, source?, count, candidates? }`: which id list the answer goes in (`sacrifice_ids` / `tap_ids` / `return_ids` on the declaration), the clause as the card prints it, the permanent that charges it, how many permanents it asks for and which ones could pay, in battlefield order. `attack_cost` is priced against a target the creature may attack, `block_cost` for the creature alone; both public and cleared on a face-down permanent, whose clause is its own text. Fewer `candidates` than `count` means the declaration cannot be made at all. When it blocks two or more, `blocking_targets` lists every attacker it blocks in declaration order (the first entry repeats `blocking_target`); it is omitted for an ordinary block, so a client reads `blocking_targets ?? [blocking_target]`. `type_line`, `power`, `toughness`, `attacking_target`, `blocking_target` added in S08. `attached_to` (S24, omitempty) is the CR 301.5c / CR 303.4 attachment relation for an Equipment or an Aura — a `TargetRefView` (`{ kind, id }`) naming the permanent (`kind: "card"`) or player (`kind: "player"`) this card is attached to. Omitted for every card attached to nothing. Shipped in ONE direction only: "what is attached to this creature" is derived client-side by partitioning the battlefield on this field, so the two directions cannot disagree. Not redacted — attachment is public battlefield state exactly like `attacking_target`. See [ADR 0036](decisions/0036-attachments.md). `restrictions` (S24, omitempty) is the CR 508.1c / 509.1b / 602.5 restriction set the engine computed for this permanent, as stable snake_case tokens: `"cant_attack"`, `"cant_block"`, `"cant_be_blocked"`, `"cant_activate"`, `"cant_activate_mana"`, (#2733) `"cant_become_suspected"` (Airtight Alibi: suspect instructions do nothing to it), and (#5673) `"cant_crew"` (Intercessor's Arrest, CR 702.122d: the creature can't be tapped to pay a Vehicle's crew cost, so it is absent from every crew row's `crew_options`; a saddle cost still offers it). Omitted for the permanent nothing is restricting, which is nearly all of them. Deliberately NOT folded into `abilities`: a restriction is not a keyword the permanent has, it is an effect something else has (Pacifism, Arrest, a Whispersilk Cloak), so it renders as a disabled control with a reason rather than as a keyword badge. The client READS it and derives nothing — who may attack is the server's decision and this is how it says so. Public battlefield state, redacted only for a card the viewer is not a `known_by` of (#95). See [ADR 0045](decisions/0045-combat-restrictions.md). `attack_target_restrictions` (#1794, [ADR 0106 §2](decisions/0106-five-small-seams-from-the-s50-rechecks.md), omitempty) is this creature's CR 508.1c restrictions on WHOM it may attack, each `{ player, planeswalkers?, source? }`: `player` is the seat it can't attack (its owner, read live, so a copy names its own owner), `planeswalkers` adds "or planeswalkers that player controls", and `source` names the card that imposes it — Xantcha, Sleeper Agent's "can't attack its owner or planeswalkers its owner controls". A row naming the creature's own controller is not sent, since no creature may attack its controller anyway (CR 506.2). The client draws the card's "CAN'T ATTACK <name>" chip from it and nothing else: which targets an attacker may pick is `legal_actions.sources[].attack_targets`, which leaves the owner out. Public, redacted like `restrictions`. `auto` (S14, omitempty) is true when the card's `oracle_id` is registered in the catalog (drives the gold-leaf AUTO badge). `target_mode` (S14, omitempty) is the announce-time target-prompt shape the client should show when casting: `"any"`, `"player"`, `"creature"`, `"permanent"`, `"stack_spell"`, `"stack_ability"`, `"stack_item"`, `"card_in_graveyard"`, `"card_in_exile"` (#3259, a card in a player's exile pile, answered by the zone browser's exile tab like a graveyard card), `"commander_creature"` (S9-04, a Commander enchantment's clause: a commander creature on the battlefield, or a commander in the caster's own command zone, answered by the zone browser's command tab). An Aura on the battlefield may name a card off the battlefield in `attached_to`: a card in a graveyard (ADR 0154), or, for a Commander enchantment, its commander in a command zone, a graveyard, exile or on the stack. The three stack values (#1211, CR 115.4) differ only in the sentence the picker writes — `"stack_spell"` a spell, `"stack_ability"` an activated or triggered ability, `"stack_item"` either — and all three are answered by an ordinary `{kind: "card", id}` ref: a picked ABILITY carries its STACK ITEM id (the id in `stack_items[i].id`), which for a spell item is already the card instance id, so no new ref kind arrives on the wire. Legality is `legal_targets` and never the mode. Empty ⇒ no prompt (cast fires immediately). Both fields redacted to zero for cards the viewer is not a `known_by` of. `target_cost_notes` (#746, omitempty) is a `[]string` of the printed clauses of the card's own cost modifiers whose price depends on its targets — Fireball's "This spell costs {1} more to cast for each target beyond the first", strive's "{1}{W} more" — stamped with the other cast clauses on cards in the viewer's own hand, command zone, castable graveyard, castable library top and (since #978) an exiled card the viewer's own grant opens. The X picker opens before targeting, and the auto-tap preview it reads is priced with no targets (so at the one-target price); the picker shows these clauses under its readout rather than a surcharge it cannot know yet ([ADR 0048](decisions/0048-cost-modification.md) addendum, open question 2). The cast itself is priced with its real targets. Absent for nearly every card; redacted with the other card-identity fields for a card the viewer is not a `known_by` of, and stripped with `legal_targets` and the other cast clauses from an opponent's revealed hand card. It ships on the snapshot rather than on the auto-tap preview response the ADR first named ([ADR 0048](decisions/0048-cost-modification.md) §15, amendment). `phyrexian_symbols` (#916, omitempty) is how many symbols in the card's cost carry CR 107.4's "or 2 life" option — 1 for Gitaxian Probe's `{U/P}`, 2 for Dismember's `{1}{B/P}{B/P}` — and is the ceiling on the `phyrexian_life` a `cast_spell` may claim. Shipped as a count rather than left to the client for the reason `activated_abilities[i].demands_x` is: a client re-deriving it would be a second parser of the mana-cost syntax. Stamped with the other cast clauses on cards in the viewer's own hand, command zone, castable graveyard, castable library top and (since #978) an exiled card the viewer's own grant opens, stripped from an opponent's revealed hand card, and redacted with `mana_cost` for a card the viewer is not a `known_by` of. `alternative_costs[i].phyrexian_symbols` answers the same question for an offer that replaces the printed cost, and `activated_abilities[i].phyrexian_symbols` for an activated ability's mana component.
- **TurnView**: `{ seq, number, active_seat, priority_holder, phase, step }` — `seq` is the 1-based identity of this turn and increments at every turn boundary; `number` remains the table-facing round shared by the seats in one rotation. Consumers that group per-turn state use `seq`; the UI continues to display `number`. `priority_holder` is the seat index (0-based) that currently holds priority within the step, OR `-1` (the `NoPriority` sentinel) during steps that don't grant priority. S13 lands the cursor with `priority_holder = -1` for `untap` and `cleanup` (CR 502.4 / 514.3); since #1501 it is also `-1` in `declare_blockers` while any defending seat is still declaring blockers (`block_pending_seats` non-empty), because CR 509.1 takes the declaration before anyone receives priority, and the active seat receives it when the last declaration completes; auto turn-based actions (auto-untap, auto-draw, auto-advance through cleanup) fire from the step-entry hook so the cursor never sits idle on a no-priority step. Added in S07; turn identity split in S41. Two omitempty fields carry CR 500.7 extra turns ([ADR 0059](decisions/0059-turn-machinery.md) Decision 11, #753): **`extra`** is true on a turn an effect created (Time Warp, Final Fortune) — `number` stays the round, so the board keeps "T3" and marks the turn "Extra turn" instead of numbering it (owner decision 1); **`extra_turns`** is the seat indices of the queued extra turns in the order they will be taken, next first (CR 500.7: the most recently created first), without the turns of players who have left (CR 800.4k: those never begin). Public: the effect that queued them was public. **`next_seat`** ([ADR 0188](decisions/0188-skipped-turns-and-turn-bound-effects.md) Decision 9, #3566, omitempty) is the seat index whose turn begins after this one, as the engine decides it: the queued extra turns from the top, then normal rotation from the seat whose normal turn this follows (so in seat 2's extra turn after seat 0's it is seat 1, not seat 3), passing a seat that has left and spending each seat's `turn_skips` in a copy. Seat 0 is a real answer, so the field is present for it; it is absent only while the game is not in play. It cannot see a replacement skip (Trouble in Pairs, Ugin's Nexus), which is decided as the turn would begin. Public, and identical for every viewer. **`turn_order_reversed`** (#6223, omitempty) is true while the game's turn order runs the other way round the table (Aeon Engine's "reverse the game's turn order"): the next turn, priority and every APNAP walk go to the seat with the lower index. `next_seat` already follows it. Public. **`pass_hint`** (#3826, omitempty, per viewer) says what the viewer's own next pass hands over: `ends_turn` when it is the viewer's turn, they hold priority on an empty stack and no later step of the turn grants priority (`upcoming` holds only cleanup, so an added end step or phase keeps it empty), and `your_turn_next` when it is another player's turn with the same conditions and `next_seat` is the viewer's seat, which already counts extra turns, skip charges and departed seats. Empty for a routine pass, for a viewer without priority, for a spectator and for the unfiltered view. It is the structural fact only: the viewer's own auto-pass and stops live on the client ([ADR 0009](decisions/0009-smart-priority-autopass.md)), so it never promises which earlier window the client stops at, and an opponent's response still asks the viewer again. The dock's next button reads it ([ADR 0111](decisions/0111-action-dock.md) amendment); the model prompt and the MCP seat print it on the turn line. **`between_turns`** ([ADR 0188](decisions/0188-skipped-turns-and-turn-bound-effects.md) Decision 12, #3561, omitempty) is true while the turn change waits on a `turn_skip_order` question (below): the old turn is over and the next has not begun, so `seq`, `active_seat` and `step` still describe the old turn and `priority_holder` is `-1`. Public. Three more carry the turn plan (ADR 0059 Decision 11, sub-PR 2b): **`phase_id`** identifies the phase in progress within this turn — the template's phases are 1 (beginning) through 5 (ending), and a phase an effect added (Relentless Assault's combat, Sphinx of the Second Sun's beginning phase) gets the next id, so two combats in one turn have two ids; **`phase_ordinal`** is the nth phase of its family this turn (2 in the second combat, 3 in the third main phase; precombat and postcombat main are one family, CR 505.1b); **`upcoming`** is the rest of the turn, `[{ step, phase_id }]` in order, including every added phase and step, and absent at cleanup. `first_strike_damage` appears in `upcoming` for every combat and is walked through when no combatant has first or double strike as it would begin (#717); `last_strike_damage` (S8-17) is not in every combat: it is added to `upcoming`, after `combat_damage`, as the first combat damage step of a combat begins in which a combatant has last strike or triple strike; `declare_blockers`, `first_strike_damage` and `combat_damage` are likewise walked through, never entered, in a combat in which no creature was declared as an attacker or put onto the battlefield attacking (CR 508.8, #2899), so a turn can go `declare_attackers` to `end_combat` on the wire. All three are public — the turn's structure is public information — and omitted when zero or empty.
  Five omitempty fields join it during combat. **`block_decision_seats`** is the seat indices that still owe a block decision — since #1279, a DEFENDING seat whose block declaration is still open and that has a legal block to make; a seat leaves it once its declaration is complete, even with an untapped creature at home. **`block_taxes`** ([ADR 0221](decisions/0221-block-taxes.md), #5375) is one row per still-declaring defender whose blocks a CR 509.1d block tax would charge — `{ seat, cost?, each?, labels, life? }`: `cost` is the price of the blocks staged now (what `finish_blocks` charges), `each` what one more blocker adds when all of the seat's creatures pay alike, `labels` the printed clauses, and `life` (#6191) the life the staged blocks cost (Heat Wave's "pays 1 life for each blocking creature"), checked against the life total before anything is paid (CR 119.4); omitted at every table without one. A block tax may be priced per blocked attacker (#6191: Hipparion's "can't block creatures with power 3 or greater unless you pay {1}", Awesome Presence), so a block move's `cost` is what that block adds and may be absent for one attacker and present for another; a block move's `cost.life` is the life it adds. **`block_pending_seats`** / **`blocks_declared_seats`** (#1279, [ADR 0045](decisions/0045-combat-restrictions.md) Decision 38) are where each defending seat's CR 509.1 declaration stands: still declaring, or finished (with or without blocks). A defending seat is in exactly one of the two; a seat nothing is attacking is in neither; both are absent outside `declare_blockers`. The engine completes a defender's declaration as the step begins when they have no legal block, when they send `finish_blocks`, when they `pass_priority` in the step (only possible for a declaring defender who holds priority, which since #1501 a live table never gives one — `priority_holder` is `-1` while anyone is declaring), and — for anyone still pending — as the step ends. Once every seat defending at that moment has finished, the declaration as a whole is over (#2021, ADR 0045 Decision 74): a seat that becomes a defending player afterwards (an attack reselected onto it, a creature put onto the battlefield attacking it) is listed in `blocks_declared_seats` and never asked to declare. This is the distinction an empty set of blockers cannot carry ("has not declared yet" vs "declared no blocks"), and what ninjutsu and "attacks and isn't blocked" wait on. Public, like `block_decision_seats`. **`attack_targets`** (S27) is what the ACTIVE player's creatures may attack right now, as `[{ kind: "player" | "planeswalker" | "battle", id, tax?, tax_life?, attack_limit? }]`: `id` is a seat id for a player and an instance id for a permanent, and the client must not re-derive "who protects which battle". **`tax`** (omitempty, [ADR 0080](decisions/0080-attack-taxes.md)) is the CR 508.1h price ONE creature pays to attack that target — `"{2}"` against a seat with Propaganda out, `"{2}{2}"` against one with Propaganda and Ghostly Prison, absent when attacking it is free. Server-priced, per creature; a declaration's real price is this once per attacking creature. **`tax_life`** (omitempty, #5869) is the life ONE creature pays to attack that target — `2` against a seat under Sivitri, Dragon Master's +1 — paid after `tax`'s mana and only from a life total at least that large (CR 119.4); a declaration of n attackers pays n times as much, and the legal move's `cost.life` includes it. **`tax_phyrexian`** (omitempty, #4198) is how many symbols in ONE creature's `tax` carry CR 107.4f's "or 2 life" option (1 for Norn's Annex's `{W/P}`), and **`tax_phyrexian_granted`** how many of them are payable with life only through a life-for-mana grant (ADR 0131); a declaration of n attackers prints n times as many, and the answer rides `declare_attacker` / `declare_attackers` as `phyrexian_life`. **`attack_limit`** (omitempty, #1533, [ADR 0045](decisions/0045-combat-restrictions.md) Decision 46) is how many MORE creatures may be declared attacking that target this combat under a CR 508.1c count limit — Silent Arbiter's "no more than one creature can attack each combat", Crawlspace's "no more than two creatures can attack you each combat" — after the creatures already attacking: the smallest allowance among every limit that counts an attack on it. Absent when no limit counts that target (a Crawlspace protects its controller, not their planeswalkers or the other seats); `0` is sent, not dropped, when a limit is used up. Server-computed from the same count the declaration verbs refuse with, so `n` new attackers at that target are accepted exactly when `n <= attack_limit`; the client's "attack with all" picker caps its selection at it and never re-derives the rule.
- **StackItemView** (S13.1): `{ id, kind, controller, owner, source_card_id, label?, ability_text?, targets?, modes?, x_value?, distribution?, hold_priority?, split_second?, cant_be_countered?, damage_cant_be_prevented?, doubled_by?, doubled_by_name?, mana_spent?, colors_spent?, mana_spent_unknown? }` — announce-time metadata for one item on the stack. `kind` is `"spell"` (card lives in `stack` zone), `"activated"` or `"triggered"` (no card; source stays in its origin zone). `targets` is a list of `TargetRefView` slots: `{ kind: "player" | "card" | "self" | "none", id?: "<uuid>" }`. Resolution re-checks targets per CR 608.2b — if every targeted slot is illegal, the spell is "countered by game rules" and routes to its owner's graveyard. **#1553:** `cant_be_countered: true` marks a spell that can't be countered, either by its own printed "this spell can't be countered" (Supreme Verdict, Thrun) or because the mana that paid for it carried that rider (Cavern of Souls, Delighted Halfling, Boseiju, #1547). It is also true when a mark, a turn grant or a permanent's static covers the spell (ADR 0106 §4), and, since #2014, on an activated or triggered ability a permanent says can't be countered ("Spells and abilities can't be countered", Spider-Punk). It is read from the engine's one counter gate, so it says exactly what a Counterspell or a Stifle would find; omitted when false. Public. `damage_cant_be_prevented: true` ([ADR 0107](decisions/0107-state-triggers-rebound-disturb-and-damage-prevention.md) §5) marks a spell whose own text says its damage can't be prevented, under its condition as it stands now (Combust; Banefire with X of 5 or more). Read from the engine's prevention gate; omitted when false. Public. **#761:** `mana_spent` is how many mana paid for the spell and `colors_spent` the distinct COLOURS among them, in WUBRG order (colourless is not a colour, so it never appears there though it counts in `mana_spent`). Mana is spent face up, so both are public. `mana_spent_unknown: true` means the cast went through permissive mode or a strict-mode override with a pool that did not cover the cost: the engine took only the share the pool could pay (#3844), so `mana_spent` and `colors_spent` are that share, a lower bound, and it has no record of the rest — render that as unknown, never as the whole payment or as zero, because "nothing was spent" is a stronger claim and the one Vexing Bauble punishes. All three are absent on an ability item and on a copy of a spell (CR 707.10 — mana is not an object, so nothing was spent to cast the copy, and that zero is real). `PlayerView.commander_casts` (S13.1, omitempty) is the per-commander cast tax counter map keyed by commander UUID string. `CardView.damage_marked` (omitempty) drives the lethal-damage SBA. **#764:** a `TargetRefView` may additionally carry `slot` (the target CLAUSE it answered) and `mode` (the index into `modes` — the mode OCCURRENCE — whose clause list that is), both omitted at zero; and the item carries `mode_labels?: [string]`, the oracle bullet of each chosen mode in printed (resolution) order, CR 608.2c, and with repeats. The labels travel with the item because the caster's hand card is gone by the time the spell is on the stack, and `modes: [0, 2]` is not something a table can read.
- **ProtectionView** (`CardView.protection`, omitempty, #662): `{ printed, kind, value? }`, one per "protection from <quality>" on a permanent, parsed by the engine so no client or bot parses the token. `printed` is the quality as the card spells it. `kind` is `"color"`, `"card_type"`, `"subtype"`, `"everything"`, `"player"` (CR 702.16k; `value` is the chosen seat's id), `"mana_value_at_most"` (#2181, CR 702.16a / 202.3: `value` is the bound N as a decimal string, so Reaver Titan's "mana value 3 or less" is `{ printed: "mana value 3 or less", kind: "mana_value_at_most", value: "3" }`; a spell counts the X it was cast with, a token that is no copy is 0) or `"ring_bearer"` (#2145, CR 701.54: matches a source that is its controller's Ring-bearer when the check is made; no `value`); among the later kinds, `"non_shiny_cards"` (S8-39, Secret Lair the plane: a source that is a card, neither marked foil in its deck list nor a Secret Lair printing; no `value`). A client that meets a `kind` it does not know shows the `printed` text and nothing else. **S82 S9-20 (#6479)** adds two kinds on the same field, no new key: `"name_sticker_letter"` ("names that start with the same letter as a name sticker on it", Knight in _____ Armor; `value` is the lowercase first letters of the permanent's name stickers, empty while it has none, which matches nothing) and `"modified_creatures"` (Louvaq, the Aberrant; no `value`). A creature with ratmanship (Mister Cheddar, Cheese Sliver) carries `"ratmanship"` in `abilities`, and a refused block against it is `cant_be_blocked_except_by` with the label "Cats, Rats, or other creatures with ratmanship": no new refusal token. **S82 S11-12 (#6479):** a creature with nimble carries `"nimble"` in `abilities`, and a refused block against it is `cant_be_blocked_by` with the label "creatures with power 3 or greater": no new refusal token.
- **The spell a trigger counters** (#7855): a triggered `StackItemView` may carry `counters_spell?`, the stack id of the spell its row counters as it resolves, on a row that counters the spell whose cast triggered it and has no target to say so ("counter that spell": Chalice of the Void, Hesitation, Vexing Bauble, Nullstone Gargoyle, Presence of the Master, Erayo's Essence, Jace, Unraveler of Secrets' emblem). The row declares it (`game.TriggeredAbility.CountersEventSpell`), and the field is set only while that spell is still on the stack. Additive, omitted on every other item. Public: the trigger and the spell are both on the stack.
- **Trigger doubling attribution** (#752, CR 603.2d): `StackItemView` may additionally carry `doubled_by?` (the public doubler permanent's UUID) and `doubled_by_name?` (its public card name). The fields are additive and omitted for ordinary spells, abilities, and undoubled triggers. A `trigger_prompt` or `pick_target` `PendingChoiceView` carries the same two optional fields, so the chooser can tell that the pending trigger is the additional trigger. The server projects these fields only from the engine's explicit trigger-doubler metadata; card identity in unrelated hidden zones remains subject to the normal per-viewer filter.
- **`StackItemView.ability_text`** (#3830, additive): the printed Oracle text of the ability an `activated` or `triggered` item is, so the stack can show the card's words rather than the engine's `label`. A triggered ability's clause ("Whenever another creature you control enters, Purphoros deals 2 damage to each opponent."), an activated ability's whole "cost: effect" line ("{2}{R}: Creatures you control get +1/+0 until end of turn."), a keyword's own line with its reminder text for a keyword trigger ("Echo {3}{R} (At the beginning of …)"), and a modal ability with its "•" lines joined by `\n`. It is the Oracle text, so the card names itself as the Oracle does ("Purphoros", "this enchantment"), never by a printing's flavor name. Derived on the server from the source card's Oracle text, once per catalog card, by matching the catalog row that made the item to a clause (`server/internal/cards/oracletext`); nothing is written per card. **Absent** — and the client shows `label` as before — on a spell, on a copy, on an item no single clause of its source's own answers (a granted or borrowed ability, a delayed or reflexive trigger, a rule's item such as a sandbox announce, a row the matcher cannot place), and on any item whose source the table cannot see: face down, or in a hand or library some seat does not know. That last rule holds for every viewer, the controller included, so the field never needs per-viewer filtering. `label` is unchanged.
- **CardView.must_attack** (#1571, [ADR 0045](decisions/0045-combat-restrictions.md) Decision 51): `true` on a creature the active player owes an attack with right now — during `declare_attackers`, while the declaration could still obey a CR 508.1d requirement it does not (Zurgo, goad, Bident of Thassa), and this creature is one of the attacks that would answer it. Under a limit that lets only one of two such creatures attack, both are marked until one does. It clears the moment the active player's `pass_priority` would be accepted. Omitted otherwise. Public (it survives the redaction below): the requirement's sources are on the board. Server-computed from the same answer the legal-move enumerator gives; the client badges the creature and holds autopass, and never derives a requirement.
- **CardView.must_block** (#1597, [ADR 0045](decisions/0045-combat-restrictions.md) Decision 58): `true` on a creature a defending player owes a block with right now — during `declare_blockers`, while that player's declaration is pending and could still obey a CR 509.1c requirement it does not (Lure, Grand Melee, "blocks each combat if able", "must be blocked if able"), and this creature is one of the blocks the server wants: the same blocks `legal_moves` offers the seat as one `AlwaysLegal` "Block as required" move. It clears the moment that player's `pass_priority` would be accepted. Omitted otherwise. Public (it survives the redaction below): the requirement's sources are on the board. The client badges it and never derives a requirement; autopass already holds for a defender with a legal block (`block_decision_seats`).
- **CardView.block_refusals / min_blockers** (#3898, [ADR 0105](decisions/0105-legal-action-highlights.md) amendment "Blocking on the board"): during `declare_blockers` only. `block_refusals` is on each creature that a defending player who is still declaring could put into the declaration (one that may block now, or one already blocking, which a click may re-point). It lists `{attacker, reason, message}` for every attacker that player defends against that the creature could not be declared blocking on its own right now. `reason` is one of the `illegal_block` reason tokens, and `message` is the sentence an `illegal_block` frame would carry to the creature's controller. Both come from the same validator `declare_blocker` runs, on top of the declaration as it stands. Pairings already declared are left out, and so is anything face down. A lone block on a menace attacker reads `too_few_blockers`. `min_blockers` is on an attacking creature whose defending player is still declaring, when the fewest creatures that may block it is 2 or more (CR 509.1b). The board greys the refused attackers while a creature is selected and collects a group for a `min_blockers` attacker before it sends one `declare_blockers`. Neither field survives the non-knower redaction.
- **CardView.goaded_by / goaders** (#1598, [ADR 0045](decisions/0045-combat-restrictions.md) Decision 53): a creature may be goaded by several players at once (CR 701.15c). `goaders` is every player whose goad is on it, oldest goad first, each ending as that player's next turn begins (CR 701.15a); omitted when it is not goaded. `goaded_by` keeps its S10 shape, one player ID, and is the most recent goader — always the last entry of `goaders` — so a client that reads only `goaded_by` still sees that the creature is goaded. Both are public and survive the face-down redaction below. Additive; a server before #1598 sends `goaded_by` alone. Since #2733 a goad from a continuous effect (an Aura's "enchanted creature is goaded", Hot Pursuit's "as long as this enchantment remains on the battlefield") is listed too, ahead of the goads that end at a next turn, and lasts as long as that effect does; `goaded_by` is still the last entry.
- **Your own `library.cards`**: one entry per card, the last one the top. A card you know (`known_by_you`) is at its real position. The others are unknown cards in instance-ID order, not library order: a card keeps its `instance_id` through a shuffle, so their real order would show where every card you had already seen is.
- **CardView.known_by_you / face_down** (S13.5): per-viewer card visibility. `known_by_you` is true when the viewer is in the server-side KnownBy set for that card; the wire surfaces full printed characteristics in that case. When false, the wire keeps only instance_id / owner / controller / tapped / damage_marked / face_down / battlefield position / combat declarations (`attacking_target`, `attacking_target_kind`, `defending_player`, `blocking_target`, `blocking_targets`, `block_capacity`, `blocks_any_number`) / `goaded_by` / `goaders` / `must_attack` / `must_block` / `attached_to`, and zeroes everything read off the card itself — name, type line, Scryfall ID, P/T, counters, costs, faces, `auto`, `target_mode`, `mana_abilities`, `activated_abilities`, `restrictions`, `exile_play`, the hand-zone cast stamps, and the type-derived `summoning_sick` / `loyalty_activated` / `defense` / `protector_player` (#95; `face_down_view_test.go` pins this as an allowlist). The engine state stays observable, but identity doesn't leak. `face_down` is the visual flip flag (CR 406.3 / 708); the client draws a card back for a face-down card the viewer does not know, and the face for one it does. **ADR 0069** adds `face_down_kind` and `face_visible`. `face_down_kind` is WHY it is face down — `exiled` (CR 406.3, Necropotence), `foretold` (CR 702.143b), `hideaway` (CR 702.75a, [ADR 0091](decisions/0091-hideaway.md)), `permitted` (#1573 — Gonti, Night Minister and Outrageous Robbery's "exiles it face down; they may look at and play it", [ADR 0066's 2026-09-24 amendment](decisions/0066-granted-cast-and-play-permissions.md)), or one of the CR 708.2 permanent states `manifested` / `morphed` / `disguised` / `cloaked` — and it is PUBLIC, so it survives the redaction and labels the card back. `face_visible` is whether THIS viewer may look at the face: its controller for a CR 708.5 permanent, its owner for a foretold card (CR 702.143d), the holder of the cast permission over it for a `permitted` card (it arrives with the ordinary `exile_play`, `castable_here` and `cast_prices` for that seat alone; every other seat, the card's owner included, gets a card back and none of the three), the controller of the permanent that hid it for a `hideaway` card (and, by CR 406.3, anyone who has already looked — a hideaway land that changes hands hands the look over and the previous controller keeps theirs), nobody for a plain face-down exile (CR 406.3). A face-down CREATURE on the battlefield is also face-visible, with `known_by_you` and `scryfall_id`, to a seat that holds a look grant (#5251: Found Footage's "you may look at face-down creatures your opponents control any time", Lumbering Laundry's until-end-of-turn form). The grant is re-derived every frame and never stored on the card, so the creature reads as a back again on the frame after the grant ends, and it is never public: a spectator, another opponent and a replay see a back even when every seat holds a grant. A hidden SPELL that its linked ability has opened arrives with the ordinary `exile_play` stamp for the holder (`cost_override: "{0}"`, not `cast_only`, since hideaway says *play*); a hidden LAND is offered through the existing `may_cast` prompt and, on yes, played during the resolution as a land play (ADR 0091 decision 5). Since #1194 a spell CAST FACE DOWN (CR 708.4 — morph, megamorph, disguise) is one of these too while it is on the stack: it arrives as `face_down` with `face_down_kind: "morphed"` or `"disguised"` (or, since S10-03, `"disguised_granted"`: a commander cast with the disguise Disguise Agent grants, a disguise with ward {2} whose `turn_face_up` cost is the card's mana cost), the public 2/2 body, and `face_visible` true for its caster alone. It is stamped per-viewer beside `known_by_you`, equals `face_down && known_by_you`, and is what the client keys on to draw the real face plus a face-down badge. **The one exception to the redaction list above** is a face-down PERMANENT: CR 708.2 makes it a 2/2 colourless creature with no name, that body is public (an opponent has to see the 2/2 to block it), and so `type_line` (`"Creature"`), `power`, `toughness`, `colors`, `abilities`, `counters` and `summoning_sick` reach every viewer for it. When the effect that put it face down LISTED its characteristics (CR 708.2, #1270), that listed body is the public one: `type_line` is `"Artifact Creature — Cyberman"` for Cyber Conversion's victim and `"Land — Forest"` (no `power` / `toughness`) for Yedora's return, and `face_down_kind` is `"turned"` for both. No new field: the listing is read at layer 0, so the existing fields carry it. Everything that names the card underneath — `scryfall_id`, `mana_cost`, `faces`, `layout`, `auto`, `target_mode`, the ability lists — is still stripped from a non-knower, and most of it is never stamped at all because `CatalogKey` returns the empty key for a face-down permanent. **#8172 (owner decision of 2026-12-25):** the CONTROLLER's own view of a face-down permanent on the battlefield also carries `face_up: { name, type_line?, colors?, power?, toughness?, abilities? }`, the printed card underneath (CR 708.5: what a player sees when they peek at their own morph, disguise, manifest or cloak), so a seat that reads the view rather than the art (the bot seat) knows what turning it face up would make. The object itself is unchanged: `name`, `type_line`, `power`, `toughness` and `abilities` stay the public 2/2 for the controller too. It is sent to the permanent's controller, and to a player controlling that player (CR 723.4), and to nobody else: not an opponent, not a seat holding a look grant (#5251; the grant shows the face, it does not make the permanent theirs), not a spectator, not the admin view and not a replay, which stores the unfiltered view where the field does not exist. Stamped by the filter and never trusted from the input; absent on a face-up card (`face_up_view_test.go`). Library cards have no knowers post-shuffle; opening-hand cards are known to their owner only; battlefield / stack / exile / graveyard / command-zone cards are public (all seated players are knowers). `ShuffleLibrary` clears every library card's KnownBy; `Mulligan` clears hand + library and re-grants the owner on the new opening hand. S14's `keepKnownInHandZone` view-filter path preserves revealed opponent-hand cards end-to-end: a seated viewer receives opponent hand zones containing only their `KnownByYou == true` entries (the `Count` stays accurate so the client can render the hidden remainder as face-down placeholders); the admin still sees a fully-hidden opponent hand via `hideZoneContents`, and a spectator (#1588) is a non-knower of anything a single seat does not know, so face-down cards read as backs to them too.
- **Secret commanders** (S10-03, Command From the Shadows): at a table where a seat starts the game with that conspiracy, every commander in a command zone is known to its owner alone from the deal on, so every other seat and every spectator receives it in `command.cards` as an unknown card (`known_by_you: false`, no name, type line, colours, cost or `is_commander`). Its first cast puts it on the stack, a public zone, and from then on every seat knows it as usual. The client draws the back with the tooltip "Secret commander".
- **CardView.known_by_seats** (#671, omitempty): the OTHER seats' player IDs, in table order, that currently know this hand card — the `reveal_card` verb's feedback, and anything else that makes a seat a knower (Thoughtseize, a reveal). Stamped by `FilterViewFor` on the viewer's OWN hand cards only and never on anyone else's, because who has seen your card is your information. The owner is not listed; absent when nobody else knows the card.
- **CardView.attack_band** ([ADR 0224](decisions/0224-banding.md), #5723, omitempty): on an attacking creature in a band (CR 702.22c), the band's number — `1`, `2`, … in battlefield order of each band's first member. Attackers with the same number are one band: a creature that blocks one of them blocks all of them (CR 702.22h), which the server applies as the defender's block declaration is locked in (the blocker's `blocking_targets` then lists the whole band). Absent for an attacker in no band, and once only one member of its band is still in combat (CR 702.22f). Public: the band is announced to the table (CR 508.1e).
- **CardView.defending_player** (#1339, omitempty): on an attacking creature, the seat defending against its attack — the only seat whose creatures may block it (CR 802.4a): the player attacked, the controller of the planeswalker attacked, or the PROTECTOR of the battle attacked (CR 310.9d). Server-computed from the same function the block option generator and `declare_blocker(s)` read, so the client's block pickers offer exactly the blocks the server accepts; a block on any other attacker is refused with `illegal_block` / `not_defending`. Absent when the card is not attacking. A creature attacking a planeswalker or battle that has since left the battlefield keeps the seat that was defending it (#1364, CR 506.4c "it may be blocked", CR 802.2a), and its `attacking_target_kind` is absent because it attacks nothing — it may be blocked by that seat, and if unblocked it deals no damage. The same holds since #1376 when the planeswalker or battle is removed from combat WITHOUT leaving the battlefield (CR 506.4 — a control change, or phasing out): `attacking_target` is then the reserved id `00000000-0000-0000-0000-000000000506` (`game.AttackingNothing`), which names no seat or card, so the creature still reads as attacking but no arrow can resolve and no damage is dealt, and `defending_player` is the seat that was defending it before the removal. Public, like `attacking_target` it is derived from. A client reading a frame that predates the field falls back to `attacking_target` for a player attack (`defendingPlayerOf`, `client/src/lib/attackTargets.ts`).
- **CardView.melded_from / melds_into** ([ADR 0145](decisions/0145-meld.md), #2699, both omitempty): meld (CR 701.42, 712.4). `melded_from` is a MELDED permanent's two cards, carrier first, as `CardFaceView`s (name, type line, mana cost, P/T, and `image`, `/cards/{scryfall_id}/image` of that card's own printing). Everything else on the view already describes the combined back face — `name`, `type_line`, `scryfall_id` and the abilities are the back face's own record — so this is only what the permanent is made of and what its owner gets back when it leaves (CR 712.21). `melds_into` is a meld card's combined back face (name, type line, oracle text, P/T and its `image`) for the hover panel's preview; absent on every other card and on a melded permanent. Both name the card and are cleared on the non-knower redaction with `faces`. A melded permanent has no `faces` and its `layout` is `meld`.
- **CardView.combined** (S8-18, #6479, omitempty): a COMBINED creature — several unrelated cards combined into one object (Monster Mash-Up, Grusilda, The Meld Hound), a copy of several creatures at once (It Came from Planet Glurg), or a host an augment card was combined with. Its `name` is every card's name joined with ` // `, and its `merged_from`, when present, lists the cards it is made of, each as its own card (name, type line, cost, P/T, image), which is what they become when it leaves. The hover panel reads it as "combined: A + B" instead of mutate's "A over B". Cleared on the non-knower redaction with `merged_from`.
- **CardView.underneath** (S82 seam S10-12, ADR 0235, #6479, omitempty): the cards underneath this object, bottom first, each as `CardFaceView` (name, type line, cost, P/T, image): Mountain Mover's Mountains from outside the game, the artifact Weaponized Scrap's upgrade covers. They are in no zone, no rule sees them, and they go wherever the card goes until an effect takes them off. Public. The hover panel lists them, top card first, as "underneath: A, B". Cleared on the non-knower redaction with `merged_from`.
- **Artist credit is NOT on `CardView`** (#2982): Scryfall's `art_crop` image drops the artist line, and its image guidelines ask that the line not be hidden, so a surface that shows an art crop as the main view of a card prints "Illus. <artist>" itself. The name rides `GET /cards/{scryfall_id}` (`artist`, and `card_faces[i].artist` for a double-faced card; both omitted when Scryfall prints none), which the client already fetches and caches for the hover panel, rather than a per-card field in every snapshot. See [docs/lobby.md](lobby.md#get-cardsid).
- **CardView.activates_as_though_haste** (#3928, omitempty): set beside `summoning_sick` on a creature whose controller may still pay its {T} and {Q} costs under an "as though those creatures had haste" static (Thousand-Year Elixir, CR 302.6 and 609.4). The creature still has `summoning_sick` and still can't attack; the client greys a {T} row for sickness only when `summoning_sick` is set and this is not (`activationSick` in `contextMenu.logic.ts`). The permission is the controller's alone, so another seat's "any player may activate" row on the same creature stays sick. The engine, `internal/legal` and this flag all read `game.ActivationSummoningSickLocked`. Cleared on the non-knower redaction with `summoning_sick`, and kept with it on a face-down permanent.
- **CardView.class_level / solved** (S46, [ADR 0071](decisions/0071-designations-that-switch-abilities-on.md), both omitempty): the two DESIGNATIONS a permanent can have. `class_level` is a Class's CR 716.2 level — 1 for a Class nobody has levelled, up from there — and is present only for a Class on the battlefield, so the client renders its badge on presence rather than by parsing the type line. An **uncatalogued** Class carries it too: the level is engine state, not catalog state, exactly as an uncatalogued Saga still shows its lore counters. `solved` is a Case's CR 719.3 solved marker, absent rather than `false` for everything else. Both are PUBLIC — a level and a solved marker are visible across the table in paper — and both are cleared on the non-knower redaction with the other type-derived bits (`summoning_sick`, `loyalty_activated`, `defense`, `protector_player`), because a level says "Class" and a solved flag says "Case" as loudly as loyalty says "planeswalker"; CR 708.2 gives a face-down permanent no subtypes, so it is neither.

  **There is no field for "which printed abilities are active", and there does not need to be.** The designation gate is evaluated where an object becomes abilities, so an inactive ACTIVATED ability is already missing from `activated_abilities` — the same accessor the engine, the legal-move enumerator and the lobby read — and an inactive static or trigger has no per-ability representation on the wire to grey out. A station threshold needs nothing at all: charge counters ride the existing `counters` map, exactly as lore counters do.

- **CardView.token_text** (S46, [ADR 0083](decisions/0083-token-abilities.md), omitempty): a TOKEN's printed ability text, verbatim — `"When this token dies, you gain 1 life."`, with `\n` between printed lines. Absent for every printed card and for a vanilla token, which is what makes it additive: a pre-ADR-0083 client ignores the unknown key harmlessly. **It exists for the tokens ADR 0078's resolver still can't place.** [ADR 0078](decisions/0078-token-art.md) resolves most tokens to a Scryfall token printing at creation and stamps it onto `scryfall_id`; a token that resolves to nothing (no matching printing, or the dump the process loaded doesn't have one) keeps `scryfall_id` empty and renders through `Card.svelte`'s `.name-fallback` branch — the name on a grey rectangle. A mana or activated ability escapes that either way, because it reaches the player as a row in the right-click menu; a token's own TRIGGER ("when this token dies, create a 2/2 red Dragon") or STATIC has no control to hang text off, so without this field the words are nowhere on the client at all for a token that has no art. `EmblemView.text` is the same field for the same reason, one object over. **Derived on every read** from the token template's catalog entry (`game.TokenTextForCard`), never stored, so a wording fix reaches a game already in progress. Keyed on `CatalogKey` and not `CatalogAbilityKey`: a token silenced by Dress Down still shows what it PRINTS, exactly as the client keeps rendering a silenced card's oracle text. CR 707.2 rides along — a token that is a copy of a printed card has that card's oracle ID, answers empty here, and renders that card's own printing instead. Cleared on the non-knower redaction with the other catalog reads, though a token is known to every seat so the cell never fires in a real game.

- **CardView.ability_rows** (#2219, omitempty): `[{ kind, label }]`, the card's non-keyword abilities for the art tile's chips. `kind` is `"triggered"`, `"static"` or `"activated"`; the list is in that order. `label` is written by the server: a triggered row's `Key` and an activated row's `Label` (the names a stack item carries, ADR 0041 P9), a static slot's own label, each with the card's own name dropped from the front (`"Inferno Titan — 3 damage divided…"` reads `"3 damage divided…"`; a granted row keeps its grantor's name); a row the catalog gives no words is described by what it is (`"Replacement effect"`, `"Power/toughness effect"`; #2410 gave the shared constructors words, so those are now the rare case). A replacement that does all its work as the permanent enters ("This land enters tapped", CR 614.12) is **left out once the card is on the battlefield** and kept in the hand, because it has already applied. The client draws one chip per kind present with a count (⚡ ◆ ↻) after the keyword chips and lists the labels on hover or focus; **it never reads oracle text for them**. Built by `game.AbilityRowsOf` from the catalog through the same accessors the engine uses, so it is the card's **current** abilities: a CR 613.1f "loses all abilities" effect empties it, a layer-6 grant the layer pass let survive is in it (beside `granted_abilities`' text), an ADR 0071 designation gate decides a gated row, and a face-down permanent has none (CR 708.2). Off the battlefield it is what the card prints. Left out: keyword abilities (a trigger with a `Keyword`, the static synthesised from `PrintedKeywords`, and activated keyword abilities such as equip, crew and cycling — the keyword chips and the type line carry those) and mana abilities (ADR 0105's drop pip). An ability that only wears a keyword's frame around its own effect (`"Exhaust — {4}: Earthbend 4."`) is counted. Static rows come from `Static` and every other `CardDef` slot that holds a static ability of the object (cost modifiers, replacement effects, "can't gain life" and the rest); `game.TestEveryCardDefSlotIsClassifiedForAbilityRows` fails on a new slot until it is placed. Stamped only on the **battlefield, the hand, the command zone and the stack** (#6659: a seat decides to cast its commander there, as from the hand; #6696: a seat deciding whether to counter a permanent spell reads its triggered rows, Grave Pact's edict for each death; the stack lane draws no chips) and on every face-up **graveyard** card ([#6699](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6699): a seat choosing what to return reads what the card does when it comes back; the client draws nothing for it); absent for an uncatalogued card, which keeps `unimplemented`. Public on a card the viewer can see and cleared with the ability rows on the non-knower redaction. Additive: a client that ignores it shows no chips.
  A triggered row that triggers when its own object dies ("When this creature dies, …", `effects.WhenThisDies`) carries `dies: true` (#6611, omitempty): bot data, which prices a creature whose death pays something as costing less to lose in a block. Additive.
- **CardView.temporary_keywords** (#7243, omitempty): the entries of `abilities` that a resolved effect gave this permanent until the end of the **current** turn (CR 514.2), e.g. Localized Destruction's `indestructible`. Left out: a keyword the permanent prints or copied, one a longer-lasting resolved effect also gives it, and one it no longer has. A keyword a static ability of another permanent gives as well (a lord) is still listed, because the layer pass keeps one token for both. Computed by `game.TemporaryKeywordsForEffect` on every read; battlefield only. Public, and cleared with `granted_abilities` for a viewer who cannot see the card. Bot data: the price of a creature it gives up leaves these out. Additive: a client that ignores it behaves as before.
- **CardView.creature_this_turn_only** (#7833, omitempty): this permanent, whose printed card is not a creature, is a creature only by effects that end with the **current** turn: a resolved effect that adds the Creature type until end of turn (a manland, Gideon's animation) or a layer-4 static that declares `StaticAbility.OnlyDuringControllersTurn` (Bello, Bard of the Brambles; Gideon Blackblade; Kaito, Bane of Nightmares). False when a longer-lasting source makes it a creature too. When the turn ends an Equipment on it becomes unattached (CR 301.5c) and an Aura that enchants a creature goes to the graveyard (CR 704.5m). Computed by `game.CreatureOnlyThisTurnForEffect` on every read; battlefield only. Public, and cleared with `granted_abilities` for a viewer who cannot see the card. Bot data: an Equipment's or Aura's host is priced for this turn only. Additive: a client that ignores it behaves as before.
- **CardView.may_make_mana_unautomated** (#2258, omitempty): `true` when the card is `unimplemented` AND its printed text has a mana ability (an "Add {X}" clause, reminder text and instants and sorceries excluded). It marks an uncatalogued mana rock, creature or land whose mana the engine does not run, which `mana_abilities` cannot show because the catalog has no row for it. Computed once per card at deck import (`game.PrintsManaText`, stored as `Card.PrintsManaAbility`, carried in restore points) and joined with the catalog at view build (`game.MayMakeManaUnautomated`), so no oracle text is parsed per frame. It over-approximates: a card with one automated mana ability and one unautomated rule reads true until it has a full Spec. The client's `engineMayMissMana` reads it to keep smart autopass from passing the main phase when a hand spell is unpayable ([ADR 0118](decisions/0118-strict-payment-by-default-and-alternative-costs-for-every-spell.md) decision 8). Cleared on a face-down permanent with `unimplemented`. Additive: a client that ignores it behaves as before.
- **CardView.discard_by_opponent** (ADR 0153 §5, omitempty): on a card in the viewer's own hand that does something when a spell or ability an opponent controls makes its owner discard it: `"battlefield"` (it is put onto the battlefield instead of the graveyard: Obstinate Baloth), `"library"` (it goes on top of its owner's library instead; Nephalia Academy declares it for every card in its controller's hand) or `"trigger"` (the discard triggers an ability of the card: Metrognome). Declared by the card's catalog entry, never inferred from its text. The bot prices a discard an opponent forces off it, and only when the discard prompt's `source` is a spell or ability an opponent controls. A `trigger` card's own triggered `ability_rows` row may carry `purpose.on_opponent_discard` (a `discard_payoff` shape) saying what the trigger pays. Cleared on a hidden or face-down card. Additive: a client that ignores it behaves as before.
- **CardView.purpose** (ADR 0126 §6, omitempty): what the card does, as
  the catalog declares it. See
  [Declared purpose](#declared-purpose-what-a-spell-or-an-ability-does-adr-0126-6-2026-10-06).
  Hand, command zone (#6659), battlefield, stack, face-up exile (#6712)
  and face-up graveyard (#6699); cleared with
  `ability_rows` on the non-knower redaction.

- **CardView.prepared** (#1328, [ADR 0090](decisions/0090-preparation-cards.md), omitempty): a permanent's CR 722.3a PREPARED designation. While it is set, the permanent's controller may cast the copy of its prepare spell that sits in exile — and that copy needs no new field: it is an ordinary card in `exile` whose `name` / `type_line` / `mana_cost` are the prepare spell's (face `1` active), carrying the `exile_play` stamp the client's exile button already reads, with `faces: [1]` and `player` naming the prepared permanent's controller. The stamp is DERIVED from the live permanent on every frame, so it disappears the moment the permanent leaves, is unprepared or its copy is cast; the copy itself leaves the `exile` zone view at the next state check. Public (the prepared creature and its copy are both visible across the table) and absent rather than `false` for every permanent that is not prepared; cleared on the non-knower redaction with `class_level` and `solved`. The client renders it through the same designation badge ("PREPARED").
- **CardView.doors** ([ADR 0103](decisions/0103-rooms.md), omitempty): a Room's two CR 709.5c designations, `{ "left": bool, "right": bool }` — `true` is an unlocked door. Present only for a face-up Room on the battlefield, so `false` inside it is a locked door and its absence means "not a Room on the battlefield". A locked half has no name, mana cost or rules text (CR 709.5), so a fully locked Room's `name` and `mana_cost` are empty: the client labels it from `faces`, which carries both halves. Public; cleared on the non-knower redaction with `class_level`. Each locked door's unlock is a `special_actions` row with `kind: "unlock"` and `door: "left"` or `"right"`, priced at that half's cost, with the server's own `available` timing answer.
- **CardFaceView.scryfall_id** (S82 GAP12, #5465, omitempty): the printing a face's art is drawn from when it is not the card's own `scryfall_id`. Only a back face a card took from ANOTHER card carries it (Werewhat's "that card becomes this creature's back face", owner answer Q36): the permanent arrives with `layout: "transform"`, two `faces`, `faces[1].scryfall_id` the borrowed card's printing and `faces[1].image` `/cards/{that id}/image` (its front face: it was a card in exile, CR 712.8a). While that face is up (`active_face: 1`), the card's art is that printing's front image, not face 1 of the card's own `scryfall_id`; `cardImageURL` reads it. Absent on every printed face. When the permanent leaves the battlefield it is single-faced again (no `faces`, its own `layout`).
- **CardFaceView.purpose** (#8034, omitempty): what a cast of THIS face does, the same `PurposeView` as `CardView.purpose` but read off the face's own catalog key. It is stamped beside the face's cast surface on a face the card offers a cast of, other than the face that is up, whose purpose is `CardView.purpose`. Earth, Heaven // Earth's aftermath half, arrives in its owner's graveyard with `faces[1].purpose.sweep` (`creatures`, `damage`, `amount_is_x`), where the card's own `purpose` is Heaven's. Absent on every other face and on a face whose entry declares nothing. Public, and cleared on the non-knower redaction with `faces`.
- **CardView.layout `prototype`** (#5656, CR 718, no new field): a prototype card arrives with `layout: "prototype"` and two `faces`. `faces[0]` is the card as printed and `faces[1]` the same card with the inset's `mana_cost`, `power` and `toughness` (same name, type line and text, CR 718.5; both `image`s are the one printed image). Both faces carry their own cast surface, so the face picker asks "not prototyped or prototyped" and the cast sends `face: 1` for the prototyped spell (CR 718.3). That spell, the permanent it becomes and a copy of either have `active_face: 1`, and the flat `mana_cost`, `power`, `toughness` and `colors` are then the inset's (CR 718.3b). In every other zone the card is `active_face: 0` (CR 718.4).
- **CardView.fused** ([ADR 0103](decisions/0103-rooms.md), omitempty): for a split card with fuse in its owner's hand, the announce surface of the FUSED cast — `name` both halves, `mana_cost` both costs, and the same per-viewer target and price fields as a `faces` entry, the clauses being the left half's then the right half's. The client offers it as a third choice in the face picker and sends `fuse: true`. Stripped from a non-knower with `faces`. A split card out of play is its WHOLE card (CR 709.4): `name` is "Left // Right" and `mana_cost` both costs; `faces` carries each half.
- **CardView.harnessed** (#1321, [ADR 0071](decisions/0071-designations-that-switch-abilities-on.md) amendment 2026-09-23, omitempty): a permanent's CR 701.64 HARNESSED designation — the marker that switches its printed "∞ — [ability]" lines on (CR 702.186b). Unlike `class_level` / `solved` it carries no subtype gate: any permanent can print "Harness [this permanent]" (The Mind Stone is the first), so the field is read straight off the card once it is on the battlefield. Public (harnessed is visible across the table in paper) and absent rather than `false` for every permanent that is not harnessed; cleared on the non-knower redaction with `class_level`, `solved` and `prepared`. There is still no field for "which printed abilities are active" — an inactive `∞` trigger has no per-ability wire representation to grey out, exactly as an inactive Class or Case line has none.
- **CardView.ring_bearer** ([ADR 0114](decisions/0114-the-ring-tempts-you.md) §3, §9, #2076, omitempty): the permanent is its controller's Ring-bearer (CR 701.54b, 701.54e). Set when the Ring tempts that player and they choose it; it stops when another creature becomes their Ring-bearer, when another player gains control of it, or when it leaves the battlefield. A phased-out Ring-bearer keeps it (CR 702.26d). Public, read straight off the card, and kept on a face-down permanent and through the non-knower redaction: the choice was made in public and says nothing about which card it is. Absent rather than `false` otherwise.
- **CardView.monstrous** (#1700, [ADR 0071](decisions/0071-designations-that-switch-abilities-on.md) amendment 2026-09-28, omitempty): a permanent's CR 701.37b MONSTROUS designation, set by the monstrosity keyword action ("{cost}: Monstrosity N.") and kept until the permanent leaves the battlefield. It switches on the permanent's "as long as this creature is monstrous" lines and stops a second monstrosity from doing anything. Read straight off the card once it is on the battlefield, like `harnessed` — no card type owns monstrosity. Public and absent rather than `false` for a permanent that is not monstrous; cleared on the non-knower redaction with the other designations. The counters the action placed ride the ordinary `counters` map.
- **CardView.renowned** (#2049, [ADR 0071](decisions/0071-designations-that-switch-abilities-on.md) amendment 2026-10-09, omitempty): a permanent's CR 702.112b RENOWNED designation, set when one of its renown triggers resolves ("renown N": "when this creature deals combat damage to a player, if it isn't renowned, put N +1/+1 counters on it and it becomes renowned") and kept until the permanent leaves the battlefield. It switches on the permanent's "as long as this creature is renowned" lines and stops its renown from triggering again. Read straight off the card once it is on the battlefield, like `monstrous`. Public and absent rather than `false` for a permanent that is not renowned; cleared on the non-knower redaction with the other designations. The counters ride the ordinary `counters` map.
- **CardView.saddled** (#2695, [ADR 0071](decisions/0071-designations-that-switch-abilities-on.md) amendment 2026-10-08, omitempty): a Mount's CR 702.171 SADDLED designation, set by its saddle ability or by a spell or ability that says it becomes saddled, and kept only until the turn ends or the permanent leaves the battlefield. It switches on the Mount's "as long as it's saddled" lines and is what its "attacks while saddled" triggers read. Read straight off the card once it is on the battlefield, like `monstrous`. Public and absent rather than `false` for a permanent that is not saddled; cleared on the non-knower redaction with the other designations. Which creatures saddled it is `saddled_by`, below.
- **CardView.crewed_by / CardView.saddled_by** (#3543, [ADR 0186](decisions/0186-crewing-and-saddling-who-paid-and-what-they-count-for.md) §6, both `[]string`, omitempty): on a Vehicle (`crewed_by`) or a Mount (`saddled_by`) on the battlefield, the card IDs of the creatures tapped this turn to pay for its crew or saddle ability that are still on the battlefield as the same objects (CR 702.122c, CR 702.171c), in the order they were tapped. Derived from the turn tally's crew records for the permanent's current object, so a creature that left or was flickered is dropped (CR 400.7), a Vehicle or Mount that left and came back shows nobody, and both are absent from the next turn on. Recorded when the cost is paid, so a crew or saddle ability that was countered still names its creatures. Tapping to pay is public: every seat and a spectator get the same lists. Cleared with `saddled` on a face-down permanent. Not sent for a Vehicle crewed by removing a loyalty counter (Heart of Kiran taps nobody).
- **`activated_abilities[i].saddle`** (#2695, omitempty): a Mount's saddle ability (CR 702.171a, "Saddle N") is crew's cost over OTHER untapped creatures, so it rides crew's fields. `crew_cost` is the saddle number, `crew_options` is the untapped creatures the controller controls with the Mount itself left out, the picks go back on `activate_ability` as `crew_ids`, and `saddle: true` tells the client to word the prompt "Saddle". It is activated at sorcery speed, which `cant_activate` reports like any other sorcery-speed ability. `saddle` is absent on every other ability, crew included.
- **`activated_abilities[i].crew_power`** (ADR 0186 Decision 6, #3549, omitempty): what each creature in `crew_options` counts for when it pays THIS cost, keyed by card ID, from the same `Card.CountedPower` the server's payment check sums. It differs from the creature's `power` when a rule makes it count differently ("crews Vehicles as though its power were 2 greater", "using its toughness rather than its power"), and it is read per cost: a creature that crews for 3 can saddle for 1, so the same creature shows 3 on a Vehicle's crew ability and 1 on a Mount's saddle ability. Present on every crew and saddle ability that offers a creature, absent on every other ability, and absent on a teamwork prompt, which counts plain power (CR 702.194a). A client that ignores it sums `power` instead, which under-counts such a creature and never over-counts.
- **CardView.paired_with** (#5675, CR 702.95b, omitempty): the instance ID of the creature a soulbond ability paired this one with. It is set on both creatures of a pair, and it goes when either changes controller, stops being a creature or leaves the battlefield (CR 702.95e). The abilities a pair shares ("as long as this is paired with another creature, each of those creatures has …") arrive as ordinary granted rows; this field is the reason, for a badge. Read off the card on the battlefield. Public, absent for an unpaired permanent, and **kept on a face-down permanent**: the pair was made in front of the table and says nothing about the hidden card. Additive; an older client ignores the key.
- **CardView.suspected** (#2698, [ADR 0071](decisions/0071-designations-that-switch-abilities-on.md) amendment 2026-10-08, omitempty): a permanent's CR 701.60 SUSPECTED designation. A suspected creature has menace and can't block for as long as it is set, so the same card also carries `"menace"` in `abilities` and `"cant_block"` in `restrictions`; this field is the reason, for a badge. It stays on a permanent through a control change and is cleared when the permanent leaves the battlefield. Read straight off the card once it is on the battlefield, like `monstrous`. Public, absent rather than `false`, and, unlike the other designations, **kept on a face-down permanent**: it was given to the object in front of the table and says nothing about the hidden card. Additive; an older client ignores the key.
- **CardView.printing_override** (S82 seam S11-04, #6479, omitempty): `{ artist?, set?, set_name? }`, what the permanent's printing shows until end of turn because an effect changed it (Brushstroke Paintermage's "target permanent's artist becomes the artist of your choice", Greater Morphling's expansion symbol and artist). `artist` is the illustrator its art is now credited to; `set` (Scryfall's lower-case code) and `set_name` are the set whose expansion symbol it now shows. Every rule that asks about its artist or set reads these in place of the printing's; the card image still prints the originals, so the client shows a PRINTING badge naming them. Public on a permanent the viewer can see, and absent on one they cannot (a face-down permanent's printing is hidden); cleared at the turn's end and when the permanent leaves the battlefield (CR 400.7). Absent when nothing changed them.
- **CardView.chosen_color / named_tribe** (#781, both omitempty): the answers a player gave to this permanent's "as this enters, choose a color" (CR 105.4) and "as this enters, choose a creature type" (CR 614.12) instructions — one uppercase colour letter (`"W"` / `"U"` / `"B"` / `"R"` / `"G"`) and one canonical creature type (`"Elf"`). Written by the engine onto `game.Card.ChosenColor` / `game.Card.NamedTribe` when the entry prompt is answered, and **cleared on every battlefield exit** (`game/zone.go`, `game/entry_tail.go`) — so a non-empty value means exactly "a permanent on the battlefield whose controller has answered", and `viewOfCard` copies both with no zone gate of its own. Absent for the overwhelming majority of cards, and absent in the window between the permanent entering and the prompt being answered; a consumer must read an absent value as the weaker outcome (no anthem, no mana), **never** as "any colour". **PUBLIC.** The choice is announced at the table and hidden from nobody, including the player who made it, and CR 607.2d is why it has to be on the card rather than only in the log: the linked ability says "creatures you control of the chosen color", and that set cannot be computed without the answer — an opponent could not tell which of their creatures a Heraldic Banner was pumping, and the controller had to remember what they named. Cleared on the non-knower redaction with the other type-derived bits (`class_level`, `solved`, `summoning_sick`, `loyalty_activated`), because `"Elf"` names Cavern of Souls and `"G"` names Coldsteel Heart as loudly as loyalty says "planeswalker"; CR 708.2 also leaves a face-down permanent with no such ability to have asked the question. The client renders both through one module (`client/src/lib/chosenValues.ts`) — a chip on the card tile's keyword row and a line in the hover panel's footer, with the linked clause in the tooltip. The engine event kinds (`EventColorChosen`, `EventCreatureTypeChosen`) are still absent from the public log; see #781.
- **CardView.chosen_option** (#1572, omitempty): the answer a player gave to this permanent's "as this enters, choose <A> or <B>" instruction (CR 614.12) when the options are words printed on the card — a Siege's anchor word (`"Khans"`, `"Dragons"`, `"Jeskai"`, `"Temur"`). Same lifecycle and the same PUBLIC / non-knower-redaction rules as `chosen_color` above: written onto `game.Card.ChosenOption` when the entry prompt (an ordinary `option_pick`, answered with `option_index`) is answered, cleared on every battlefield exit, absent in the window before the answer. It is the one chosen value that decides which of the permanent's OWN printed abilities exists ([ADR 0071](decisions/0071-designations-that-switch-abilities-on.md)'s designation gate): only the ability after the chosen anchor word appears in `activated_abilities` or acts at all, and before the answer neither does. The client does not render it yet.
- **CardView.chosen_number** (#1941, omitempty): the number chosen as this permanent entered (CR 614.12a) — the life Phyrexian Processor's controller paid, which is the size of every token it makes. Same lifecycle and the same PUBLIC / non-knower-redaction rules as `chosen_color`: written onto `game.Card.ChosenNumber` when the entry's `pay_amount` prompt is answered, cleared on every battlefield exit, absent at zero. The card tile shows it as a "Paid: N" chip.
- **CardView.chosen_player_id** ([#8217](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8217), omitempty): the seat id chosen as this permanent entered (CR 614.12): Sawhorn Nemesis's doubled player, True-Name Nemesis's protection. Same lifecycle and the same PUBLIC / non-knower-redaction rules as `chosen_color`: written onto `game.Card.ChosenPlayer` when the entry prompt is answered, cleared on every battlefield exit, absent before the answer. Not `ActivatedAbilityView.chosen_player`, which flags a mana ability's chooser. The client does not render it yet.
- **CardView.notes** (#6097, #5948, omitempty): what this permanent's abilities have noted for it, in order (`game.Card.Notes`): Long List of the Ents' and Volo's Journal's creature types, Day of the Moon's names, The Toymaker's Trap's numbers already chosen ("1", "4"), the number Duelists' Convocation International wrote down ("Number 3141592653") and each digit it crossed out ("Crossed out the 3 in place 1"). Every note is public; the list is per object, cleared when the permanent leaves the battlefield, and cleared by the non-knower redaction with `chosen_color`. The card tile shows it as a "Noted: …" chip.
- **CardView.stored_dice** (S9-03, #6479, omitempty): the dice results stored on this permanent, in order (`game.Card.StoredDice`): Centaur of Attention's five d6, Socketed Sprocketer's installed result. Public (the dice sit on the card); per object, cleared when the permanent leaves the battlefield, and cleared by the non-knower redaction with `chosen_color`. The card tile shows it as a "Dice: …" chip.
- **CardView.commander_color** (#5948, CR 903.4b, omitempty): the colour a commander's owner chose for it before the game began — The Prismatic Piper, Faceless One and Clara Oswald print "If <this> is your commander, choose a color before the game begins. <This> is the chosen color." One uppercase letter (`W` `U` `B` `R` `G`). PUBLIC in every zone, because the rule has the choice revealed as the commander goes to the command zone; cleared by the non-knower redaction with `chosen_color`. Unlike `chosen_color` it is an attribute of the card (`game.Card.CommanderColor`) and survives every zone change. It is already folded into the card's `colors` (the second sentence is a characteristic-defining ability, CR 604.3) and into its commander's colour identity. The card tile and the hover panel show it as a chip through `chosenValueChips`.
- **CardView.intensity** (S82 GAP7 seam S7-14, #6479, omitempty): the card's intensity, an MTG Arena mechanic the Comprehensive Rules do not define ("Starting intensity N"; "<card> intensifies by N"; "cards you own named X intensify by N"). Present on a card that has one, absent on every other card; `0` is a real value. An attribute of the card (`game.IntensityOf`: the catalog's starting intensity plus each `intensify` record in `game.Card.Perpetual`), so it is kept in every zone and through every zone change. PUBLIC wherever the card is visible to the viewer and cleared by the non-knower redaction with `chosen_color`; a face-down permanent has none. The card tile and the hover panel show it as an "Intensity N" chip through `chosenValueChips`. No new log kind: an intensify can touch hidden cards ("cards you own named X" includes a library), so the change is read off the cards the viewer may see.
- **The pregame commander-colour prompt** (#5948, CR 903.4b, CR 103.2c): when the mulligan window closes, before any opening-hand offer, each seat whose commander prints that ability gets its colour. A deck whose other cards need exactly one colour outside the rest of its commanders' identity chose that colour at deck construction: it is recorded without a prompt and revealed in the history as a `choose_color` log line. Otherwise the seat owes an ordinary `pending_choices[i]` with `kind: "choose_color"`, `source` the commander, `reason` "<name> is your commander: choose its color", `color_options` the colours the deck allows (all five for a deck that shows no choice) and no `color_purpose`. It is answered with `resolve_choice` `{ choice_id, color }` like any colour prompt, and holds the table as any open choice does. The deck checker (`internal/deck`) accepts a deck whose cards need one colour beyond the other commanders' identity for each such commander.

- **GameView.phased_out / CardView.phased_out** (S46, [ADR 0084](decisions/0084-phasing.md), #1199): the CR 702.26 phased-out permanents. A shared, owner-less, public `ZoneView` beside `battlefield`, `stack` and `exile`, with `kind: "phased_out"`, and every card in it carrying `phased_out: true`.

  **A phased-out permanent is absent from `battlefield`, not flagged inside it**, and that is the whole point rather than a detail. CR 702.26b says a phased-out permanent "is treated as though it does not exist"; ADR 0084 makes that true of the engine by keeping it out of `Game.Battlefield.Cards`, and the wire follows so that the two surfaces that read the view — the bot's sixteen battlefield walks in `internal/aiseat`, and the positional stamps in `view.go` that index `view.Battlefield.Cards[i]` against `g.Battlefield.Cards[i]` — are correct without learning the rule.

  Phasing is **not** a zone change (CR 702.26d), so there is no `zone` log entry beside it and the permanent's `instance_id`, counters, damage, tapped state and `attached_to` are all unchanged across a phase cycle. `phased_out` on the card is redundant with the zone it arrived in and is carried anyway, so a client that one day renders phased-out permanents in place on the board has the bit without another wire change. It is **public** like `face_down_kind` and survives the non-knower redaction: everyone can see the board stop showing a permanent, and a viewer who cannot identify the card still has to be able to tell "phased out" from "died".

- **The engine event log is not on the wire.** S14 documented an `events` field on `GameView`, a rolling window of `EventView` entries (#139), but it was never added: no `GameView` in `server/internal/protocol/view.go` or `client/src/lib/protocol.ts` has ever carried one. The engine's log (`game.Game.Events`, kinds in `server/internal/game/events.go`) stays on the server. Game-state persistence saves it (`server/internal/game/snapshot.go`), and it reaches clients only through two table-visible projections built from it: `log` (LogEvent, below) and `reveals` (RevealView, below).

  Two engine event kinds about **prompts that changed hands when a player left the game** are deliberately server-side only and are **not** projected into `log`: `pending_choice_dropped` (#864) and `pending_choice_reassigned` (#902, CR 800.4g/h — `actor` the departed chooser, `target` the player who inherits, `source` the object, `label` the `PendingChoiceKind`). Both are diagnostics for a stalled table. What a player needs to see is already on the wire without them: the prompt itself, which the very next `snapshot` carries under its new `PendingChoiceView.chooser` — no new field, and no client change, because the picker already renders a prompt exactly when `chooser` is the viewer.
- **LogEvent** (S31, omitempty): `{ seq, kind, turn?, round?, step?, batch?, seat, target_seat?, library_seat?, card_id?, card_ids?, stack_item_id?, target?, source?, amount?, old_zone?, new_zone?, combat?, combat_step?, unpaid?, sides?, results?, faces?, call?, wins?, seats?, choice?, label?, cause?, actor_is_host?, auto_answer_key?, text }` — one line of the **public game log** ([ADR 0033](decisions/0033-ai-bot-seat.md) §4). `turn` is the per-turn sequence identity carried forward from the latest step entry; `round` is present on `step` entries and is the table-facing number used in their rendered text. `GameView.log` is the last 200 table-visible events, **oldest first**, and it is a projection of the engine's own event log rather than a stored buffer — nothing on `game.Game` holds it, so it survives an undo, a snapshot restore and a deploy by riding `Game.Events`, which already does.

  `kind` is one of `step`, `cast`, `resolve`, `fizzle`, `counter`, `zone`, `draw`, `mill`, `discard`, `life`, `damage`, `attack`, `block`, `no_blocks`, `token`, `attach`, `sacrifice`, `exert`, `enlist`, `attack_tax`, `eliminated`, `game_over`, `win_prevented`, `reveal`, `roll`, `flip`, `opening_roll`, `starting_player`, `table_roll`, `choose_color`, `choose_type`, `choose_player`, `choose_controller`, `choose_name`, `choose_option`, `control`, `special_action`, `planeswalk`, `companion_revealed`, `activate_across`, `trigger`, `activate`, `cycle`, `counters`, `count_capped`, `scry`, `surveil`, `discover`, `manifest_dread`, `saga_chapter`, `class_level`, `door_unlocked`, `door_locked`, `room_fully_unlocked`, `settings`, `away_seat`, `idle_close`, `spawn`, `conjure`, `token_card`, `transform`, `meld`, `phase_out`, `phase_in`, `storm`, `turn_face_down`, `day_night`, `speed`, `citys_blessing`, `venture`, `dungeon_completed`, `monarch`, `head_chef`, `initiative`, `extra_turn`, `extra_turn_skipped`, `turn_skip`, `turn_skipped`, `extra_phase`, `turn_ended`, `game_restarted`, `match_game`, `player_control_scheduled`, `player_control_began`, `player_control_ended`, `ring_tempted`, `vote`, `vote_secret`, `votes_revealed`, `clash`, `clash_won`, `auto_answer`, `loop`, `triggers_ordered` — deliberately coarser than the engine's event kinds, because several engine events are one line to a reader and most engine events are no line at all. **Which** engine kinds get no line is no longer a matter of taste: `server/internal/protocol/log_event_kind_gate_test.go` (#984) reads every declared `game.EventKind` and fails unless the projection has an arm for it or the file lists it as a deliberate silence with a written reason.

  **A batch the game ordered itself (#6697, CR 603.3b, CR 732.1a).** A `triggers_ordered` entry says the game put a player's two or more simultaneous triggers on the stack in the order they triggered without asking them: `seat` is the player, `amount` the count and `call` why, `"independent"` (identical copies, an all-prowess batch, or a batch whose order cannot change the game) or `"never"` (the player's trigger-order mode, for a batch whose order cannot change the game; one whose order can is answered with the suggested order as an `auto_answer`, #6721). "Alice's 2 triggers went on the stack in the order they triggered: their order can't change the game (automatic)". A batch the player ordered, by hand or by a remembered order, gets none. It names no card. Additive.

  **Leaving and ending the game ([ADR 0057](decisions/0057-win-and-lose-by-effect.md) Decision 7, #749).** An `eliminated` entry carries `cause` — `"life"`, `"empty_draw"`, `"poison"`, `"commander_damage"`, `"effect"` or `"concede"` — and its text says why: "Alice lost the game (0 or less life)", "… (drew from an empty library)", "… (10 poison counters)", "… (commander damage)", "… (Pact of Negation)" with `card_id` the source of an effect loss, and "Alice conceded". `amount` is still 1 on a concession for older clients. A concession is ONE line: the engine's separate concede event is silent. The seat says it too (#4879): an eliminated `PlayerView` carries `loss_cause`, the same vocabulary, on every frame from then on and for every viewer, so a reload still knows a player was decked (`empty_draw`, CR 704.5b). It is absent while a player is in, and on a seat restored from a snapshot that predates it. An eliminated seat also carries `final_board` (#4912): what that player had at the moment they left, recorded before CR 800.4a took their objects out of the game, `{ battlefield?, hand?, graveyard?, exile?, command?, commanders? }`, each zone a list of `{ instance_id, name?, scryfall_id?, layout?, active_face?, type_line?, power?, toughness?, tapped?, face_down?, is_token?, is_commander?, counters?, attached_to?, attached_to_name? }` (CardView's keys, nothing that acts). `commanders` (#4547) is the names of the commanders the player owned, each once, wherever each was when they left: the command zone first, then the battlefield (one an opponent had stolen included), the stack, the graveyard, exile, the hand and the library. It is what the tombstone's commander line reads, so a spectator or a fresh device names the commander too; it is absent for a player with none and on a record written before #4547, where a client falls back to the record's command zone. It names no zone, and a commander's name is public from the start of the game (CR 903.6). The battlefield is what they controlled; `attached_to` and `attached_to_name` name what an Aura or Equipment was on, a card or a player, so a host on another board can still be named. Exile is the cards they owned there. It never holds the library. It is public and identical for every viewer, the hand included (owner decision, 2026-11-04): it only exists once the player has left. Every card is face up (CR 708.9 reveals the face-down ones as they leave), except a face-down exiled card when the departure ends the game, which arrives with `face_down` and no name or art. The record never changes once written; it is absent while a player is in and on a seat restored from a snapshot that predates it. A loss a "can't lose the game" effect stopped writes nothing (it would repeat on every check while a player sits at 0 life; `PlayerView.cant_lose` shows the state instead). A `game_over` entry closes a game that ended with a result: `seat` is the winner (`NoSeat` for a draw), `cause` is the outcome cause, `card_id` the winning source of an effect win, or the card whose loop drew the game — "Alice won the game (Felidar Sovereign)", "Alice won the game: last player standing", "The game is a draw", "The game is a draw: Flow Engine's loop repeats with no way to stop (CR 732.4)" (#2506). A `win_prevented` entry is an effect win a "can't win the game" gate stopped: `seat` would have won, `card_id` is the winning source and `target` the gate's source — "Alice would have won the game (Laboratory Maniac), but can't (Platinum Angel)". Once per prevented win.

  **A card that changes its name (#7646).** `text` keeps the name a card had when the line was written: a double-faced card that turns over later, an Adventure once it is back to being its creature, and a copy that is itself again off the battlefield ("Brutal Cathar transformed into Moonrage Brute", "P1 cast Stomp"). Who may read the name is still decided by the card as it is now, so a card back in a hand or a library, or face down, reads "a card" to a seat that doesn't know it. Not kept: the earlier lines of a permanent that becomes a copy while it is on the battlefield, which take the copied name.

  **An ability's `resolve` / `fizzle` (#1257).** For a SPELL, `card_id` is the spell and there is no `label`. For a triggered or activated ABILITY, which has no card on the stack, `card_id` is the ability's **source** and `label` the stack item's label — the same string the stack overlay printed for it ("Grapeshot — storm", "Sacrifice a creature: scry 1"). `text` names the ability by the label, prefixed with the source's name when the label does not already start with it: "Grapeshot — storm resolved", "Viscera Seer — Sacrifice a creature: scry 1 resolved", "Prodigal Pyromancer — {T}: deal 1 damage to any target was countered by game rules (no legal targets)". A copy of an ability (CR 707.10) carries its original's source and label, so it reads the same. A `label` on a `resolve` entry is therefore how a client tells an ability from a spell. **Redaction keys on the source's knowers, not on a dropped name**: a viewer who may not identify the source gets `card_id` and `label` both cleared and reads "an ability resolved". The source's id goes with the label because a source in a hidden zone (a hand, a library) has an instance id the zone filter never hands a non-knower, and the knower test has to be direct because a face-down permanent's name is empty on every view (CR 708.2), so the ordinary name-drop test sees nothing to drop while the label names the card outright. A source the view cannot account for at all — a token or copy that has ceased to exist, both public — keeps its line. Before #1257 these entries carried neither field and every ability rendered as "a card resolved".

  **A `counter` entry's source, and copies of spells (#7596).** `card_id` on a `counter` entry is the card that did the countering: the countering spell, or the **source** of the countering ability ("Jin-Gitaxias, Progress Tyrant countered Mind Stone"). A counter made by hand in the sandbox has none and reads "a card countered …". A viewer who may not identify that card gets the entry without `card_id` and reads "a card"; the countered item, `label` included, stays. A copy of a spell ceases to exist as it leaves the stack (CR 707.10a), so like a token's its name is captured with the event and its `resolve`, `zone`, `counter` and `vote` lines keep it. A face-down copy's name is never captured.

  **`resolve` comes after the resolution's own prompts (#3613).** A spell or ability that asks something as it resolves (CR 608.2c) writes its `resolve` line when the last answer is in, after the lines its effect wrote, rather than when it began; a spell's move to the graveyard follows it (CR 608.2n). A resolution that asks nothing is unchanged: `resolve` comes first, then its effect's lines.

  **An extort drain (#4544).** No field marks one and none was added. The client reads it from three things that are already on the wire: a `resolve` entry whose `label` ends in ` — extort` (every extort trigger is built by `effects.Extort`, labelled "<card> — extort", so a granted extort reads the same), and the `life` entries that share its `batch` (everything one resolution emits is one batch, CR 603.2c): each opponent's loss is a negative `amount` on its `seat`, and the extort player's gain a positive one. A trigger whose {W/B} was declined has the `resolve` entry and no `life` entries, so nothing plays. A viewer who may not identify the source has the label cleared (above) and sees no effect. `server/internal/cards/effects/extort_log_test.go` pins all three; the effect is `client/src/lib/extort.ts`.

  **An attachment (#4444, additive).** An `attach` entry is an Aura, Equipment or Fortification becoming attached to something (CR 701.3a): an equip (CR 702.6a) or reconfigure, an "attach it to" effect, an Aura spell resolving onto its target (CR 303.4a), an Aura or Equipment entering the battlefield attached, a token created attached (a Role, CR 303.7, or a token copy of an Aura spell, CR 707.10), and an effect moving one to another object. `card_id` is the attachment, `target` the host card (`target_seat` the host player, for a Curse), `seat` the attachment's controller, and `label` what the attachment is as it attaches: `"Aura"`, `"Equipment"` or `"Fortification"`, empty for any other permanent. `text` uses the rules' verbs: "Bonesplitter equips Grizzly Bears", "Pacifism enchants Grizzly Bears", "… fortifies …", else "… is attached to …". A token created attached has its `token` entry in the same `batch`. An attach onto the host it is already on does nothing (CR 701.3b) and writes no line, and a link breaking (an unattach, or the CR 704.5m/n state-based action) writes none either: the board's `attached_to` shows it, and an Aura that falls off has its own `zone` line to the graveyard. `label` is redacted with the card's name, like every `label`. It is what the client's attach cue reads (ADR 0209 §3); `server/internal/protocol/log_attach_test.go` pins it. EventAttach was a deliberate silence in `log_event_kind_gate_test.go` until this line.

  **A discard and a mill (#4445, additive).** A `discard` entry is a player discarding a card (CR 701.9a), one entry per card: an effect's discard (Mind Rot, a random discard, a revealed-hand pick), the cleanup step's discard to hand size (CR 514.1) and a cost. `card_id` is the card, `seat` the player, `old_zone` `"hand"`, `new_zone` where the card went (`"graveyard"`, or `"exile"` for madness, CR 702.35a), `cause` why (`"effect"`, `"cleanup"` or `"cost"`, the engine's `DiscardCause`) and `source` the card whose effect or cost it was (empty for the cleanup discard; redacted like every `source`). `text`: "P1 discarded Swamp", "… to hand size", "… into exile". A discarded commander goes to its graveyard like any card (CR 903.9a), and its owner sending it home is a `zone` entry into the command zone after this one. A cycling's discard (CR 702.29a) is told by its `cycle` entry instead, which replaces the discard's line and keeps its `old_zone` and `new_zone`. Before this line a discard wrote nothing: since #650 the engine emits `EventDiscardCard` instead of a zone move, and the event-kind gate listed it as told by a zone line that was no longer written. A `mill` entry is one mill instruction's cards (CR 701.17a): `seat` the player who milled, `amount` the count, and, additively, `card_ids`, the milled cards its `text` names, in milled order (the first five; `amount` is still the count). A milled card is in a graveyard, where its instance ID is on every viewer's zone view, so `card_ids` is not redacted. Neither kind is a `zone` entry from the battlefield, so neither is a death. They are what the client's mill and discard cues read (ADR 0209 §3); `server/internal/protocol/log_discard_mill_test.go` pins both.

  **A library search (#4447, additive).** A search of a library (CR 701.23a) is exactly one entry, and that entry carries `library_seat`, the seat whose library was searched. It is the `search` entry ("P1 searched their library and shuffled it", "P1 searched P2's library"), where `library_seat` equals `target_seat` and `seat` is the searcher, unless the search revealed what it took (a fetch land, a "reveal it" tutor, Bribery, CR 701.23e): then the `reveal` entry before it already told it ("P1 fetched Forest from their library onto the battlefield", "P1 revealed Island from their library"), the search's own line is not written, as before, and the `reveal` carries `library_seat` instead. The reveal has it from the frame it is first sent in, set to the searcher's seat, because the search line can come a frame later (a fetched shock land asks "pay 2 life?" as it enters, and the search finishes after the answer); when that line says the library was another player's (Bribery), the reveal's `library_seat` becomes that player's seat. A plain shuffle (`label` `"shuffle"`) is no search and has none, nor has any other reveal. A library is a hidden zone (CR 400.2), a face-down pile no player may look at (CR 401.2): the entry names no card and carries no `card_id`, `card_ids` or `amount` for what was found, and a search that finds nothing (CR 701.23b) reads the same. Where a found card went public, it has its own entry: a `zone` entry onto the battlefield with its `card_id`, in the same `batch`; a card found to a hand has none an opponent can read. A seat is public, so `library_seat` is not redacted. A fetch land's sacrifice is its cost, a `sacrifice` entry written as it is activated, in a batch before the search's. It is what the client's library_search cue reads (ADR 0209 §3); `server/internal/protocol/log_library_search_test.go` pins it for every viewer, with an opponent's view checked for the found card's ID and name.

  **A sacrifice paid as a cost (#4427, additive).** A `sacrifice` entry ("P1 sacrificed Treasure") carries `cause` `"cost"` when the permanent was sacrificed to pay a cost (CR 118.1, 601.2h, 602.2b): an activated ability's, a mana ability's (CR 605.3b), a spell's additional or alternative cost, or a pay-unless. When the cost was the sacrificed permanent's own ability's (a fetch land or Evolving Wilds cracked, a Treasure sacrificed for its mana, CR 111.10a, by hand or by the auto-tapper paying for a spell as it is cast, CR 601.2g, a Clue for its card, CR 111.10f, a Food, a Lotus Petal), `source` is that permanent itself, equal to the entry's `card_id`. A permanent sacrificed to another permanent's ability (a creature fed to Viscera Seer) has `cause` `"cost"` and no `source`, as before: a cost is not the batch's resolution, and several of them must not read as a board wipe. An effect's sacrifice and a sandbox sacrifice have no `cause`, and their `source` is what it was (the card behind the batch), even when that is the sacrificed card itself (Ball Lightning's end-step trigger). The entry is written as the cost is paid, in the activation's or the cast's `batch`; a fetch land's search comes when its ability resolves, in a later batch (above). Nothing new is revealed: the activation is a public action, and the `source` is the card the entry already names, redacted with it (a token that has since ceased to exist, CR 111.7, is known as its card is). It is what the client's crack cue reads (ADR 0209 §3); `server/internal/protocol/log_self_sacrifice_test.go` pins it for every viewer, a spectator included.

  **Triggers and activations ([ADR 0119](decisions/0119-a-stack-you-can-follow.md) §5, S60).** Two kinds tell what goes on the stack as it goes there, not only when it resolves. Both are named and redacted exactly as an ability's `resolve` line is (above): `card_id` is the ability's **source**, `label` the stack item's label, and a viewer who may not identify the source gets both cleared.

  - `trigger` — a triggered ability triggered (CR 603.2) and was queued to go on the stack the next time a player would receive priority (CR 603.3): "Alice's trigger: Mulldrifter — draw two cards". `seat` is the ability's controller. The line is written as the ability triggers, which is the frame in which it reaches the stack except while its controller is ordering several (CR 603.3b). A harvested trigger and one announced by hand read the same. Consecutive identical lines (same controller, source and label, in the same step) collapse into one, with `amount` the count and " ×N" on the text; `amount` is absent on a trigger that happened once. Redacted: "Alice's ability triggered". The engine also emits its trigger event as a breadcrumb on every activation; that one names its source as the event's card and gets no line, so an activation is never told as a trigger. Because the discriminator is the engine event's existing shape, a restore point written before this change projects its triggers too.
  - `activate` — a player activated an ability that uses the stack (CR 602.2): "Alice activated Prodigal Sorcerer — {T}: deal 1 damage to any target". `seat` is the activator. Redacted: "Alice activated an ability". **Mana abilities get no line** (CR 605.3b: they do not use the stack, and every land tap would be one). An activation another line already tells gets none either: a cycling's `cycle` line stands for its activation (the projection skips the activation that follows a cycle of the same card), and an activation of another player's permanent is `activate_across`. An ability activated by hand through the sandbox's free-form `activate_ability` (no `ability_index`) emits no engine activation event, so it has no `activate` line; its `resolve` line still tells it.

  **A `fizzle` with `call: "condition"` (#3907, [ADR 0197](decisions/0197-optional-triggers-ask-as-they-resolve.md) §4).** An optional trigger whose declared intervening "if" no longer held as it resolved was removed (CR 603.4) with its "you may" never asked: "Land Tax — search for up to three basic lands did nothing: its condition no longer held (CR 603.4)". Without `call` a `fizzle` is CR 608.2b's no-legal-targets case, as before.

  The text names an ability by its label, prefixed with the source's name unless the label already starts with the name or with a legendary's short name ("Tatyova — gain 1 life and draw a card", not "Tatyova, Benthic Druid — Tatyova — …"). This applies to the `resolve` and `fizzle` lines too.

  **Chosen values (#984).** `choose_color` (CR 105.4), `choose_type` and `choose_player` (CR 614.12) are the answers a player gives out loud to a "choose a ..." prompt — Coldsteel Heart's colour, Cavern of Souls' tribe, True-Name Nemesis' player. All three carry `card_id` (the card the answer was given for). `choice` carries the VALUE on the first two — the colour **letter** (`"G"`), the canonical creature type (`"Elf"`) — and is absent on `choose_player`, whose answer is a seat and therefore rides `target_seat` like every other player in the log. `text` renders it as "P1 chose green for Coldsteel Heart". `choice` is **redacted with the card's name**: the answer identifies the card as loudly as the name does (which is why `CardView.chosen_color` / `named_tribe` are stripped for a non-knower, #781), so a viewer who may not identify the card gets "P1 chose a color for a card" and no `choice` at all. **#1572:** `choose_option` is the same line for an "as this enters, choose <A> or <B>" anchor word (a Siege): `card_id` is the permanent, `choice` the word (`"Temur"`), redacted with the card's name, rendered "P1 chose Temur for Frostcliff Siege". **ADR 0102:** `choose_controller` is the answer to an `entry_controller` prompt — "enters under the control of an opponent of your choice". `card_id` is the permanent and the chosen seat rides `target_seat`, as on `choose_player`; `text` renders it "P1 chose P2 to control Captive Audience".

  **Votes ([ADR 0146](decisions/0146-voting.md), #2143).** A `vote` entry is one vote cast (CR 701.38), as it is cast: `seat` voted, `choice` is the option as the card prints it (a word, or the name of the permanent or player voted for) and `card_id` the card that called the vote. `text` renders "P1 voted for knowledge (Plea for Power)". A player with an extra vote has two entries.

  **Clash (#5424, CR 701.30).** A `clash` entry is one player's clash, written once the cards of the clash have moved: `seat` clashed, `target_seat` is the player they clashed with, `card_id` the card whose effect said to clash, and `cause` where their revealed card went, `"bottom"` or `"top"`, absent when their library was empty and they revealed none. There are two per clash, the effect's controller first, and the revealed cards are the `reveal` lines before them. A `clash_won` entry follows when someone won (CR 701.30d): `seat` won and `target_seat` is the player they clashed with; a tie has none. `text` renders "P1 clashed with P2 and put the revealed card on the bottom of their library (Hoarder's Greed)", "… and left the revealed card on top of their library (…)", "… and had no card to reveal (…)" and "P1 won the clash with P2 (Hoarder's Greed)".

  **The Ring tempts you ([ADR 0114](decisions/0114-the-ring-tempts-you.md) §9, #2076).** A `ring_tempted` entry is one temptation (CR 701.54): `seat` is the player, `amount` how many times the Ring has now tempted them, `card_id` the creature chosen as their Ring-bearer (absent when they controlled none), and `cause` is `"forced"` when it was their only creature and the server chose it for them. `text` renders "The Ring tempts P1 (2) — P1 chooses Nazgûl as their Ring-bearer", "… — P1's only creature, Nazgûl, becomes their Ring-bearer", or "… — P1 controls no creature". The creature's name is redacted like any other `card_id`.

  **The six narrated silences (#1021).** Writing the log's deliberate silences down (#984) showed six of them to be gaps rather than decisions, and each is now a line. They are eight `kind`s for six decisions, because scry is not surveil and a Saga chapter is not a Class level — a client tones and filters by `kind`.

  - `control` — a permanent changed controller (CR 613.1b). `seat` is the player who GAINED control and `target_seat` the one who lost it, which is one sentence for a gain, an exchange (CR 701.12) and a duration expiring: "P1 gained control of Grizzly Bears from P2".
  - `special_action` — a CR 116.2 special action: foretell, suspend, plot, turning face up. `label` is the action as the card prints it ("Foretell {2}"). The card's zone move says only that a card left a hand for exile; this says which action it was.
  - `planeswalk` — a player planeswalked (CR 901.11, [ADR 0216](decisions/0216-planechase-as-a-table-option.md) §5). `choice` is `"from"` for each plane they planeswalked away from and `"to"` for the plane they planeswalked to; `label` is that plane's name, because a plane turned face down is in no zone a view shows; `card_id` is the plane. The starting plane is not a planeswalk and has no line.
  - `chaos_ensues` — a resolving spell or ability said that chaos ensues (CR 311.7, #5648): "Chaos ensues (Path of the Animist)". `label` is the name of the card whose effect it was. Written only at a table playing Planechase; the planar die's chaos face is a `roll` entry with `planar_face`, not this one.
  - `encounter` — a player encountered a phenomenon (CR 312.5, [ADR 0216](decisions/0216-planechase-as-a-table-option.md) slice 5): "P1 encountered Chaotic Aether". It follows the `planeswalk` `"to"` line for the same card (turning a phenomenon face up is a planeswalk to it, CR 701.31d). `label` is the phenomenon's name and `card_id` the phenomenon. Once no ability of the phenomenon is left to leave the stack, the planar controller planeswalks away from it (CR 704.6f), which is an ordinary `planeswalk` `"from"` line.
  - `set_in_motion` — the archenemy set a scheme in motion (CR 701.32, 904.9, [ADR 0231](decisions/0231-archenemy-as-a-table-option.md)): "P1 set I Call for Slaughter in motion". `label` is the scheme's name and `card_id` the scheme.
  - `abandon_scheme` — an ongoing scheme was abandoned (CR 701.33, ADR 0231): "P1 abandoned Fear My Authority". `label` is the scheme's name and `card_id` the scheme, face down at the bottom of the scheme deck by now.
  - `specialize` — a card specialized (S7-07, #6479; an MTG Arena keyword: "Specialize {N}" discards a card and the card perpetually becomes the specialized card of the discarded card's color): "P1 specialized Alora, Rogue Companion into Alora, Cheerful Thief". `card_id` is the card, which is the specialized card from now on; `label` is the name it had before; `choice` is the color letter it specialized by.
  - `unspecialize` — a card unspecialized (S7-07): "Lukamina, Bear Form unspecialized into Lukamina, Moon Druid". `card_id` is the card; `label` is the specialized name it had.
  - `planar_reveal` — a card of the planar deck was revealed ([ADR 0216](decisions/0216-planechase-as-a-table-option.md) slice 5: Interplanar Tunnel, Spatial Merging): "P1 revealed Lethe Lake from the planar deck". One line per card, top first. `label` is the card's name, because the planar deck is on nobody's wire, and `card_id` the card.
  - `companion_revealed` — a seat revealed its companion as the game began (CR 103.2b, [ADR 0172](decisions/0172-companion-a-card-outside-the-game.md) §5), one line per seat with one, in turn order from the starting player: "Alice revealed Jegantha, the Wellspring as their companion". `card_id` is the companion, which is public. Taking it later is an ordinary `special_action` line.
  - `activate_across` — a player activated the "Any player may activate this ability" row of a permanent another player controls (CR 602.2, [ADR 0106 §1](decisions/0106-five-small-seams-from-the-s50-rechecks.md), #1793), activated or, since #1864, mana (Mana Cache): "Bob activated Alice's Xantcha, Sleeper Agent". `actor` is the activator, `card_id` the permanent and `target_seat` its controller. Every other activation is an `activate` entry (below).
  - `auto_answer` — the server answered a prompt with its chooser's standing answer ([ADR 0127](decisions/0127-answering-repeated-prompts-for-you.md) §6): "Bob paid {1} for Rhystic Study (automatic)", "Bob didn't pay for Rhystic Study (automatic)", "Alice answered Yes to Consecrated Sphinx — draw two cards (automatic)". `seat` is the chooser and `card_id` the card that asked. `call` is the answer — `"pay"`, `"dont_pay"`, `"yes"`, `"no"`, `"cant_pay"` for a pay-unless declined because the player couldn't pay it (#6804: "Bob couldn't pay {1} for Rhystic Study (automatic)"; #7486: an energy payment short of counters, "Bob couldn't pay {E}{E} for Aurora Shifter (automatic)"; `label` the cost and no `auto_answer_key`, since no rule answered), `"target"` for a trigger's only legal target (#7492: "Bob chose Grizzly Bears as the target for Ravenous Chupacabra (automatic)", the pick in `target` or `target_seat`, no `auto_answer_key`; a viewer who may not identify the target reads "Bob chose the only legal target for Ravenous Chupacabra (automatic)"), or `"order"` for a remembered trigger order (#3016: "Luke ordered Pitiless Plunderer — create a Treasure, then Falkenrath Noble — drain 1 (automatic)", with `label` the rows' stack labels in resolution order joined by ", then ", which the stack shows every seat anyway, and no `card_id`) or for a "never" seat's batch placed in the prompt's `trigger_order_suggested` order (#6721: the same line, with no `auto_answer_key`, so the chooser's notice offers no "Ask me next time"; undoing it asks the player by hand) — and is public, as the answer is at a paper table; so is "(automatic)", because CR 732.1a asks that the table understand each player's shortcut. `label` is the cost paid on a `pay`, or the optional trigger's stack label on a `yes` / `no` about a trigger, and is redacted with the card's name: a viewer who may not identify the card reads "Bob paid for a card (automatic)". `auto_answer_key` is the key of the rule that answered, on the **chooser's own view only** (`FilterViewFor` clears it for everyone else); the chooser's notice uses it for "Ask me next time".
  - `cycle` — a cycling (CR 702.29b). It **replaces** the `zone` entry for the discard that paid the cost, the way a `sacrifice` entry replaces the zone move it causes, and keeps that entry's `seq`.
  - `counters` — the count of one counter kind on one card changed (CR 122). `label` is the kind (`"+1/+1"`), `amount` the count **after** the change — the engine's event carries no delta, so a placement and a removal are the same line with a different number, and `amount` ≤ 0 means the last one came off. `delta` (#4442, additive) is the signed change the line records: `+2` for two put on, `-1` for one taken off. The log fold measures it from the card's previous total of that kind, back to its last move to a zone other than the battlefield (CR 400.7: the new object has no counters; a permanent's "enters with" counters land before its own zone move is logged, so they count). It is what the client's counter cue reads to tell a placement from a removal (ADR 0209 §3), and it is redacted with `amount`. **Loyalty and lore counters get no line**: a planeswalker's loyalty moves on every activation and every point of damage, both of which are already entries, and a lore counter's advance is the `saga_chapter` line below. The rule is `counterKindIsNarrated` in `log.go`.

    Counters on a **player** (poison, energy, experience, rad) are a different engine event — `player_counter_placed`, added by [ADR 0056](decisions/0056-infect-wither-toxic.md) Decision 5 — and get **no log entry yet**. It is a separate kind from `counter_placed` because the card-counter trigger helpers compare the event's target against card IDs, and it carries the **signed delta that landed** rather than the new total (the total is on `PlayerView.counters`). It is also the event the layer listener bumps on, which is what keeps a "corrupted" static reading an opponent's poison count from going stale. Its line — a `poison` entry reading "Alice got 3 poison counters (7/10)" — is [ADR 0056](decisions/0056-infect-wither-toxic.md) Decision 6 and lands with the client PR; until then `PlayerView.poison` carries the current total to every viewer on every frame, and the silence is recorded in `silentEventKinds` (`log_event_kind_gate_test.go`) with that reason.

    Counters on players also go through the **CR 614 replacement window** now, on the same `RepEventCounter` kind as counters on permanents, with `CounterPlayer` set instead of `CounterTarget`. That is what makes Vorinclex halve an opponent's poison and Lae'zel's "or on yourself" clause work. No action or view shape changed.
  - `scry` / `surveil` — a finished scry (CR 701.22) or surveil (CR 701.25). These carry **no `card_id` for anyone**, not even the spell that scried: the cards are hidden at both ends, and an entry with no card reference cannot leak one. `amount` is the public half — how many cards the table watched go to the bottom of the library, or into the graveyard. It is **not** the size of the scry ("scry 2"), which the engine's event does not carry.
  - `discover` — a finished discover (CR 701.57b, [ADR 0099](decisions/0099-discover.md)). `amount` is the N and `card_id` the discovered card, which the walk exiled face up; `card_id` is absent when nothing was found. The line comes when the card is settled: right after the `cast` line of the discovered spell, or once the card is in a hand (on "Put it into your hand", or on the pass that closes a "Cast it free" window).
  - `manifest_dread` — a player manifested dread (CR 701.62a, [ADR 0082](decisions/0082-casting-face-down-and-turning-face-up.md) amendment 2026-10-07). Carries no `card_id` for anyone: the manifested card is face down and known only to its controller, and the card put into the graveyard already has its `zone` line. Not emitted when the library showed no cards.
  - `saga_chapter` / `class_level` — a Saga reached a chapter (CR 714.2b) or a Class became a level (CR 716.2); `amount` is the chapter or the level.
  - `door_unlocked` / `door_locked` — a Room's door was unlocked (CR 709.5c: the unlock special action, an instruction, or the Room entering with the door of the half that was cast) or locked (CR 709.5g). `label` is the door's name. `room_fully_unlocked` — a Room got its second unlocked door (CR 709.5i); its own line by owner decision (ADR 0103). A fully locked Room has no name, so these lines name it by its two halves.
  - `away_seat` — the table moved on without a player who was gone ([ADR 0177](decisions/0177-away-players-and-moving-the-table-on.md)). `label` is `stand_in` (a bot took the seat), `concede` (the seat was conceded for them; the concession's own `eliminated` line follows) or `take_back` (the player took their seat back from the bot). `target_seat` is the seat, `seat` who decided (`-1` for the server admin, "The admin"), `amount` the whole minutes the seat had been offline. `text` reads "Ana handed Bo's seat to a bot (offline 3m)", "Ana conceded for Bo (offline 3m)" or "Bo took their seat back".
  - `idle_close` — the server closed the table, or warned that it will, because nobody used it ([ADR 0211](decisions/0211-closing-idle-tables.md) §4, §6). `label` is `idle_lobby`, `idle_game` or `idle_bots` for a close and `idle_warning` for the warning before a started game is closed; `amount` is the whole hours idle (minutes for `idle_bots`); on a warning, `call` is when the game closes (RFC 3339, UTC). No seat did it (`seat` is `-1`). `text` reads "Closed: no activity for 24 hours.", "Closed: no moves for 48 hours.", "Closed: only bots left for an hour." or "No one has moved for 36 hours. This game closes at 21:14 UTC on Friday unless someone makes a move."
  - `settings` — the host or the admin changed a table setting ([ADR 0075](decisions/0075-table-settings-and-host-controls.md) §2.3, S35). `label` is the setting's key (`undo_limit`, `undo_scope`, `starting_life`, `commander_damage`, `bot_pace`, `allow_spawn`, `free_mulligans`, `away_after`, `planechase`, `vanguard`, `ranks`, `archenemy`, `format`, `best_of`, `casual`) and `choice` its **new** value as text — an int in decimal (`"-1"` is unlimited), a bool as `"true"`/`"false"`, an enum as its string. One line per field that actually moved; a no-op patch says nothing. `seat` is the host who changed it, or `-1` for the server admin, which the rendered text reads as "The admin". The only kind that is about the rules the game is being played under rather than about the game, which is exactly why it is written down: a budget that quietly halved mid-game is what this line prevents. It carries **no card**, so none of the card-identity redaction below applies to it.
  - `transform` — a permanent was turned over to its other face (CR 701.27a, S46, [ADR 0079](decisions/0079-transforming-a-permanent.md)). The entry's card name is the face it turned **into**, because `viewOfCard` reads the active face; `label` is the name of the face it turned **from**, which is the only place that name survives. A transform is **not** a zone change (CR 712.18 — the permanent doesn't become a new object), so there is no `zone` entry beside it and this is the only line the table gets. It is narrated rather than silent, unlike the other board-state changes, because a card physically turning over is announced out loud and a reader scrolling back wants to know when it happened. A **convert** (CR 701.28a, [ADR 0152](decisions/0152-more-than-meets-the-eye-convert-and-living-metal.md) §2) is the same entry with `converted: true`, and its text says "converted" instead of "transformed".
  - `meld` — two cards were melded into one permanent (CR 701.42a, [ADR 0145](decisions/0145-meld.md), #2699). `card_id` is the melded permanent, which has just entered the battlefield (its own `zone` line says so, under the combined back face's name), and `label` names the two cards it was melded from — the only line that says the permanent is two cards. Cleared with the name on a redacted entry, like every label.
  - `turn_face_down` — a permanent that was face up on the battlefield was turned face down (CR 708.2a, S46, [ADR 0082's 2026-09-23 amendment](decisions/0082-casting-face-down-and-turning-face-up.md), #1209). `card_id` is the permanent and `target` the object that did it (Ixidron, Cyber Conversion). Narrated for `phase_out`'s reason: turning face down is neither a zone change nor a transform (CR 701.27b says so in as many words), so no other line says it, and the board silently stops showing a card the table could read a second ago. The entry **names the source and not the permanent**, and that is not a redaction: a CR 708.2 object has no name for ANY viewer, its controller included (`CardView.Name` is the effective characteristic's, and the controller gets the art through `scryfall_id` / `face_visible` instead), so the line reads "Ixidron turned a card face down" for the whole table. The reverse direction is the next entry, and only for an effect's turn; the CR 116.2g special action's own `special_action` entry already carries that one.
  - `turn_face_up` — a face-down permanent was turned face up by an **effect** (CR 708.8 / 701.40b, [ADR 0082's second 2026-10-07 amendment](decisions/0082-casting-face-down-and-turning-face-up.md), #2590: Hauntwoods Shrieker, Zimone, Staff Room). `card_id` is the permanent, which is public again by the time the line is written (turning it up makes every seat a knower), and `target` the object that did it. The text reads "Zimone, Mystery Unraveler turned Grizzly Bears face up". The special action has no line of this kind.
  - `extra_turn` — an effect gave a player an extra turn (CR 500.7, [ADR 0059](decisions/0059-turn-machinery.md) Decision 11, #753). `seat` is the player who will take it and `card_id` the card whose effect created it; one entry per turn, so Time Stretch writes two. Narrated because it changes the turn structure: the next player to act is no longer the next seat. The turn itself begins with the ordinary `step` spine; `TurnView.extra` marks it.
  - `extra_turn_skipped` — a queued extra turn was skipped instead of beginning (CR 614.10, [ADR 0059](decisions/0059-turn-machinery.md) amendment, #2529; Trouble in Pairs). `seat` is the player who would have taken it and `card_id` the card whose effect created it. The text reads "Alice skips their extra turn (Time Warp)". Narrated because the `extra_turn` line promised a turn the turn bar will not move to.
  - `turn_skip` — an effect made a player skip their next turns (CR 614.10, [ADR 0188](decisions/0188-skipped-turns-and-turn-bound-effects.md) Decision 1, #3559; Magosi, the Waterveil, Lethal Vapors). `seat` is the player who will skip, `card_id` the card whose effect wrote the debt and `amount` how many turns it adds. The text reads "Bob will skip their next turn (Magosi, the Waterveil)", or "… their next 2 turns (…)". Narrated because the next seat clockwise will no longer be the next to play.
  - `turn_skipped` — a turn was skipped because its player owed a skip (CR 614.10a). `seat` is the player who would have taken it, `card_id` the card whose effect wrote the debt, and `label` is `extra` when the turn skipped was an extra turn. The text reads "Bob skips their turn (Magosi, the Waterveil)" or "Bob skips their extra turn (…)". No `turn_began` step line follows: the turn never began.
  - `extra_phase` — an effect added phases or a step to the current turn (CR 500.8 / 500.9, [ADR 0059](decisions/0059-turn-machinery.md) Decision 11, #753). `seat` is the active player, whose turn gets them, `card_id` the card whose effect added them, `amount` how many, and `label` what was added: the phase kinds in the order they will occur, comma-separated (`"combat,main"`), or `"step:<step>"` for a single step (`"step:end"`, Y'shtola Rhul). The text reads "Alice's turn gets an additional combat phase and an additional main phase (Relentless Assault)". Narrated for `extra_turn`'s reason: a player about to pass priority out of a main phase has to know another combat is coming. The added phases themselves begin with the ordinary `step` spine; `TurnView.upcoming` shows them before they do.
  - `turn_ended` — an effect ended the turn (CR 724.1, [ADR 0059](decisions/0059-turn-machinery.md) amendment 2026-10-05, #2165): Sundial of the Infinite, Time Stop. `seat` is the active player, whose turn it was, and `card_id` the card whose effect ended it. The text reads "Alice's turn ends (Sundial of the Infinite)". Written once, as the process begins, so the `zone` lines for the stack being exiled follow it and read as part of it; the cleanup step it skips to then begins with the ordinary `step` line. A turn that ends normally has no such line.
  - `match_game` — the next game of a match began ([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §3). `seat` is the player who chose who plays first (CR 103.1: the loser of the previous game), `target_seat` the starting player, `amount` the game's number in the match and `label` the choice, `"play"` or `"draw"`: "Game 2. Bob chose to play first", "Game 2. Bob chose to draw, so Alice plays first". Like `game_restarted` it is always the first line of the log, which begins again with each game of a match; the games before it are in `match.games`.
  - `game_restarted` — the game was restarted (CR 727, [ADR 0201](decisions/0201-restarting-the-game.md), #3856): Karn Liberated's −14. `seat` is the player who restarted it, who takes the new game's first turn (CR 727.1a); `card_id` and `label` name the card, and `amount` is how many cards the effect left in exile to enter under that player's control once the mulligans are over. The text reads "Alice restarted the game (Karn Liberated) and goes first; 2 exiled cards will enter the battlefield under their control". It is always the **first** line of the log: the log begins again at a restart, because every card of the new game is a new object (a new `instance_id`) and the old game's lines could only name "a card". The client's mulligan sheet reads it for its first-turn line in place of the opening roll's.
  - `player_control_scheduled`, `player_control_began`, `player_control_ended` — a turn-long player control ([ADR 0167](decisions/0167-controlling-another-players-turn-emrakul-the-promised-end.md), CR 723.1: Emrakul, the Promised End) was created, began with the controlled player's turn, and ended as the next turn began. `seat` is the controller, `target_seat` the controlled player and `card_id` the card whose effect it is. The texts read "Alice will control Bob during Bob's next turn (Emrakul, the Promised End)", "Alice controls Bob this turn (Emrakul, the Promised End)" and "Alice no longer controls Bob (Emrakul, the Promised End)". No `began` line is written when the controller has left the game by then, and no `ended` line when either player left during the turn (CR 800.4a ended the control then). The extra turn the effect gives is the ordinary `extra_turn` line, written as the controlled turn ends.
  - `venture` — a player moved their venture marker into a room (CR 309.4, [ADR 0203](decisions/0203-the-initiative-and-dungeons.md)). `seat` is the player and `label` is "<dungeon> — <room>" ("Undercity — Forge"). Narrated because the marker moves in the middle of a resolving venture and the room ability it triggers is named only by its own stack line.
  - `dungeon_completed` — a player completed a dungeon (CR 309.7). `seat` is the player and `label` the dungeon's name. Narrated because the state-based action that completes it (CR 704.5t) has no spell or ability behind it.
  - `monarch` — a player became the monarch (CR 725.1). `seat` is the new monarch. Added (#4450, additive) so the client's crown cue has a moment to play on; `GameView.monarch` still carries the holder. Clearing the crown, or a manual set that changes nothing, has no line.
  - `head_chef` — a player became the head chef (S82 seam S9-06, Ms. Bumbleflower, No Longer Kind: the monarch with a Food token for the draw). `seat` is the new head chef. Additive; `PlayerView.head_chef` carries the holder, and clearing it has no line.
  - `initiative` — a player took the initiative (CR 726.2). `seat` is the new holder and `card_id` the object whose effect gave it, when there is one (#4450, additive). Clearing the marker has no line.
  - `citys_blessing` — a player got the city's blessing (CR 702.131, [ADR 0096](decisions/0096-the-monarch-from-a-card-effect.md) amendment 2026-10-08, #2696). `seat` is the player and `card_id` the ascend permanent or spell whose check gave it. Narrated because the blessing arrives with no spell or ability of its own, so the marker beside the player's name would otherwise appear unexplained. One line per player per game.
  - `day_night` — the game became day or night (CR 731.1, [ADR 0132](decisions/0132-day-and-night.md), #2561). `label` is the new designation, `"day"` or `"night"`; there is no card or seat on the entry. Narrated because the untap-step check (CR 502.2) changes it with no spell or ability behind it, and a daybound permanent arriving does the same, so without a line every werewolf would turn over with nothing saying why. A game that gains its first designation gets the line too; only a flip from one to the other is what "whenever day becomes night or night becomes day" waits for.
  - `speed` — a player's speed changed (CR 702.179, [ADR 0138](decisions/0138-speed.md), #2122). `seat` is the player and `amount` the new speed, 1 to 4; the text is "Alice's speed is now 2", or "Alice has max speed" at 4. There is no card on the entry. Narrated because the start-your-engines state-based action gives a player speed 1 with nothing on the stack, and because reaching max speed switches abilities on across that player's board.
  - `phase_out` / `phase_in` — a permanent phased out or in (CR 702.26, S46, [ADR 0084](decisions/0084-phasing.md), #1199). Narrated for `transform`'s reason and one that is stronger here: phasing is **not** a zone change (CR 702.26d), so there is no `zone` entry beside it, and the board simply stops showing the permanent — which is indistinguishable from a permanent that died unless the log says which. Teferi's Protection removes a whole board this way, and a reader scrolling back has no other way to learn that it came back rather than never left.

  **`no_blocks` (#1279, #1500).** A defending player completed their CR 509.1 block declaration (`game.EventBlockersDeclared`) with zero blockers. The blocks a defender DID make are already `block` entries above, so this line is narrated only when `amount` on the underlying engine event is 0 — a defender who blocked with N creatures gets no second line about the same declaration, because the N `block` entries already said it. `seat` is the defender; the entry carries no `card_id` and no `target`, and `text` reads "P2 declares no blockers". It is public — the same sentence for every viewer, spectators included — because being asked to block and choosing not to is a fact the whole table watches happen, the same as an attack declaration.

  **`exert` ([ADR 0130](decisions/0130-exert.md) §5).** A player exerted a permanent (`game.EventExert`, CR 701.43a). `seat` is the player who exerted it and `card_id` the permanent; `text` reads "P1 exerted Oketra's Avenger". An exert as it attacks is paid as the attack declaration locks in, so its line comes just before that declaration's `attack` lines. The skipped untap it causes needs no line of its own: the card's `no_untap.next` already names the exerting player's untap step.

  **`enlist` (#5658).** A creature enlisted another (`game.EventEnlist`, CR 702.154c): the cost of its enlist ability was paid by tapping the other creature. `card_id` is the attacker and `target` the creature tapped; `text` reads "Barkweave Crusher enlisted Elk". It is logged as the declaration locks in, in the same `batch` as the declaration's `attack` lines and ahead of them.

  **`attack_tax` (#5271).** An attack declaration paid a CR 508.1h attack tax (`game.EventAttackTaxPaid`): Propaganda's, Ghostly Prison's, Windborn Muse's "can't attack you unless their controller pays {2}". `seat` is the player who paid, `target_seat` the defending player, `card_id` the permanent whose clause charged and `label` what it charged for this payment (`{2}{2}` for two creatures); `text` reads "P3 paid {2} to attack P4 (Ghostly Prison)". One line per taxing permanent per payment, so a board with Propaganda and Ghostly Prison gets two. It is logged when the declaration verb pays, before the declaration's `attack` lines. A refused declaration paid nothing and has no line.

  **`storm` (S46, [ADR 0086](decisions/0086-storm-and-the-turns-cast-order.md), #1238).** A storm trigger resolved and settled on its count (CR 702.40a — in the pinned August 2026 edition storm is **702.40**; 702.39 is provoke). `card_id` is the storm spell, `amount` is how many *other* spells were cast before it this turn, by any player, and `text` reads "Grapeshot — storm count 3". The count is how many copies are about to be created, and an entry is emitted at zero too ("storm count 0" is the turn's first spell), so a reader can tell a trigger that found nothing to copy from one that never fired. `amount` is **not** redacted with the card name, unlike `counters` / `saga_chapter` / `class_level`: it is a fact about the turn's casts, which every seat watched, not a value read off the permanent — a viewer who may not identify the card reads "a card — storm count 3". This entry is the only line the table gets for the copies: a copy of a spell is *created*, not cast (CR 707.10), so it emits no engine event and produces no `cast` line, and the trigger's own `resolve` entry names the ability ("Grapeshot — storm resolved", #1257) but not the count. Since #1255 a storm spell COUNTERED in response to its own trigger is still copied, from last-known information (CR 608.2h), so a `counter` line for the spell can be followed by this entry and its copies.

  **`spawn` (S35, [ADR 0075](decisions/0075-table-settings-and-host-controls.md) §2.4).** The host or the admin put cards or tokens onto a live table from nowhere. `label` is the card or token name, `amount` the count, `new_zone` where they went and `target_seat` the seat whose zone it was; there is no `card_id`, because one entry covers every copy the request made. `text` reads "Luke (host) spawned 2 × Treasure onto Ana's battlefield". This line is the condition the feature ships under: a spawned Treasure is indistinguishable from an earned one on the board, so if the log does not say where it came from, nothing does.
  **`conjure` ([ADR 0099](decisions/0099-discover.md)'s 2026-11-24 amendment, #5948).** A card's effect conjured a card: a new, real card that was in nobody's deck ("conjure a card named Mox Jet into your hand"). One entry per card. `seat` is the player who conjured it (its owner), `new_zone` where it went and `label` its name. A conjure into a hand or a library names the zone and not the card, so `label` is absent there for everyone, as for a spawn. `text` reads "Ana conjured Blood Artist onto the battlefield" or "Ana conjured a card into their hand". A card conjured onto the battlefield has no separate `zone` line.

  **`token_card` (S7-11, #6479).** A card's effect created a "token card" and put it into a hand, a library or a graveyard ("create three Gunk token cards and shuffle them into target opponent's library"). Off the battlefield a token card is a card; on the battlefield it is a token. One entry per card. `seat` is the player whose effect made it, `target_seat` the player who owns it and whose zone it went to, `new_zone` the zone and `label` its name, which the ability that made it names in public. `text` reads "Ana created a Gunk token card in Bea's library" or "Ana created a Leeches token card in their hand".

    Two things about it are not like the other kinds. **A spawn into a hand or a library names the zone and NOT the card** ("Luke (host) spawned a card into Ana's hand"), and that redaction happens at BUILD time rather than per viewer — the entry carries no card reference for the knower predicate to key on, so the name is dropped for everyone, the spawner included. And **`actor_is_host` is stamped by the room, not by the projection**: the host is a property of `ws.Room`, not of the engine, so `protocol.StampHostOnLog` runs on the same pass that sets `PlayerView.is_host`. It is absent on a spawn by somebody who is not the host — the dev route (`POST /games/{id}/dev/spawn`) still lets anyone at a preview table spawn — and absent on an admin spawn, which has no seat at all and renders as "The admin spawned …".

  `label` is **redacted with the card's name**, exactly as `choice` is and for the same reason: "Foretell {2}" prices the card as loudly as an `alternative_costs` entry does, which `redactCardForViewer` already strips from a face-down card. So does the `amount` of a `counters`, `saga_chapter` or `class_level` entry (and a `counters` entry's `delta`), because `redactCardForViewer` strips `counters` from a non-knower too — a viewer who may not identify the card reads "a card's counters changed" and gets neither the kind nor the number.

  **Players are seat indices, not UUIDs.** `seat` is the responsible player (`-1` when there is none — an SBA life loss, a spell resolving with nobody to credit) and `target_seat` is the player acted on. `card_id` and `target` are card instance IDs; exactly one of `target_seat` / `target` is set on an entry that has a target at all. `step` rides only on `step` entries: every entry after one belongs to that step until the next, and a consumer that wants the step on every line carries it forward. All of this is wire-cost discipline — the struct repeats 200 times on every snapshot frame.

  `text` is the rendered line ("Aang cast Lightning Bolt", "Turn 13 (round 7) — Katara · precombat main": a step line counts turns and names the round, as the agent board header does, #2790) and is what a panel prints.

  **Stack item.** `stack_item_id` (ADR 0119 §3, omitempty) is on every `resolve`, `fizzle` and `counter` entry, for spells and abilities alike: the ID of the stack item that left the stack. For a spell it equals its card's ID; an ability's item has an ID of its own that no other field carries (an ability's `resolve` and `fizzle` `card_id` is its source permanent, and a countered ability's `target` is empty). It lets a client match the entry to the item that departed between two frames. It is additive, rides a new omitempty engine field, `game.Event.ResolvedStackItemID` (`events[].resolved_stack_item_id` in the snapshot; additive under v7, so no schema or protocol version change; `events[].stack_item_id` is untouched because stamping it would change frozen fixture values); an entry from before this field decodes without it. It is not redacted: the stack is public and an item ID names nothing the stack view does not.

  **Batch, cause and source (#4395, [ADR 0209](decisions/0209-table-effects-sound-and-signature-animations.md) §3, omitempty, additive).** Three fields let a client tell why a permanent left the battlefield and group what happened at once.
  - `batch` is on every entry: `game.Event.Batch` (#829, CR 603.2c), the engine's own "at the same time" identity. Two entries with the same `batch` are one occurrence (a board wipe, a mass bounce, one combat damage step); only equality means anything, and it never repeats within a game. An entry that folds several events (a run of draws, mills or identical triggers) carries the first one's. It was left off the wire until now because adjacency was thought to be enough; it is not (a sweep and the trigger it causes are adjacent, and so are two separate removal spells), and the cue for a board wipe needs the real grouping. Absent only on an entry from an event that predates batches.
  - `cause` on a `zone` entry whose `old_zone` is `battlefield` says why it left: `destroy` (an effect that says "destroy", CR 701.8), `sba` (a state-based action, CR 704.5: lethal damage and deathtouch 704.5g/h, which CR 701.8b also calls a destruction, zero toughness 704.5f, zero loyalty 704.5i, the legend rule 704.5j, an illegally attached Aura 704.5m, a battle at zero defense 704.5v/w), `exile_effect` (a spell, ability or cost exiled it, CR 701.13), `bounce` (returned to a hand), or `other` (put into a library, a non-destroy "put into a graveyard", a sandbox move, a player leaving the game). The cause is the instruction, not the destination: a destruction turned into an exile by Rest in Peace is `destroy` with `new_zone: "exile"`, so a client picks its look from `new_zone` first and `cause` second. A sacrifice is its own `sacrifice` entry (CR 701.21a), whose kind says so, and the zone move that follows it is still not repeated. `cause` is shared with `eliminated` and `game_over`, which use other values; the kinds never overlap. Absent on a zone entry that is not a battlefield exit.
  - `source` on those `zone` entries and on `sacrifice` entries is the card behind the exit: the spell or ability whose resolution the `batch` is (`game.Event.LeaveSource`). Every death of one Damnation, Blasphemous Act or Toxic Deluge shares one `batch` and one `source`, so "three or more permanents left in one `batch` from one `source`" is a board wipe. It is empty when nothing resolving is behind the exit: combat damage, a cost (CR 602.2b), a sandbox move. A state-based action that follows a resolution in the same batch is attributed to that resolution, which is what the wipe cue wants; the one looseness is an SBA caused by something that is not a resolution in the same batch as one that is (a loyalty cost taken after a spell resolved, with no step change between). `source` is redacted like `card_id`: a viewer who may not identify the card (a face-down permanent's ability) gets the entry without it, and `batch` still groups it.

  The engine fields are `events[].leave_cause` (on `zone_move` events, a sacrifice's included) and `events[].leave_source` (on `zone_move` and `sacrifice` events) in the snapshot (additive under the current schema version, no bump; `events[].cause` is a different, older field: what KIND of thing moved the card, and is untouched), and `leaveCause` on a keyed replacement frame, so a destruction that paused on a replacement prompt keeps its cause across a restore. A fixture from before the fields decodes without them.

  **Unpaid casts ([ADR 0118](decisions/0118-strict-payment-by-default-and-alternative-costs-for-every-spell.md) §2, #2188; amended by #3855).** `unpaid` (omitempty) marks a `cast` (or `activate`) entry whose player DECLARED it was cast without paying its mana cost, the `free` answer to a [`paper_payment_required`](#paper_payment_required-3855) frame. Its `text` appends " without paying its mana cost" after the zone: "Alice cast Craw Wurm without paying its mana cost", "Alice cast Craw Wurm from exile without paying its mana cost". `paper_paid` (omitempty, a cost string) is the mana paid outside the pool: with `paper_declared: true` it is a declaration and the line reads "Alice cast Craw Wurm, declaring {C}{C}{G}{G} paid on paper"; without it, it is the shortfall a one-click Cast anyway (`force_cast`, the "Cast anyway (pay on paper)" row) asserts was paid, and the line reads "Alice cast Craw Wurm, paying {4}{G}{G} on paper". Until #3855 every `force_cast` was `unpaid`. A permissive cast nobody asked about (no `strict`, nothing reads its payment) is **not** marked, because that seat may be paying on paper. Life for Phyrexian symbols and every additional cost are paid either way. The flag is public, because the pool and the cost are public, so it is never redacted; the card's name is redacted per viewer as on any `cast` entry, and a face-down spell reads "Alice cast a card without paying its mana cost". The flag rides the engine's `game.Event.Unpaid` (`events[].unpaid` in the snapshot file), an additive field of schema 7.

  **Combat damage steps.** `combat` (S19) marks a `damage` entry as combat damage (CR 510). `combat_step` (#187, omitempty) says which combat damage step dealt it: `"first_strike"` or `"regular"` (CR 510.4 — a combat with a first-strike or double-strike creature has two combat damage steps). S8-17 (#6479) adds `"last_strike"`, the step after regular damage that a combat gets when a combatant had last strike or triple strike as its first combat damage step began (step `last_strike_damage`, added to the turn's plan only for such a combat); with that step, regular damage is tagged `"regular"` too, and a line reads "… (last strike)". It is set **only when the combat had a first-strike step**, on the damage of both steps; a combat with no first strike or double strike anywhere has untagged damage, including damage that lands later from a CR 510.1c damage-assignment prompt or a CR 616 replacement-ordering prompt. So the tag's presence alone says there are two beats to show, and a client never works out from keywords which creature dealt damage in which step. A tagged entry's `text` says so: "Fencing Ace dealt 1 combat damage to Grizzly Bears (first strike)", "Grizzly Bears dealt 2 combat damage to Fencing Ace (regular damage)"; untagged lines are unchanged. The tag rides the engine's `game.Event.CombatStep` (`combat_step` in the snapshot file), so it survives an undo, a restore and a deploy like the rest of the log; an event written before the field existed decodes untagged. A paused prompt keeps the step it was queued in: `DamageAssignmentFrame.CombatStep` is **server-side only** and is not on `PendingChoiceView.damage_assignment`. Both fields are additive and their zero value means untagged, so there is no snapshot schema bump, and `snapshot_drift_test.go` needs no new entry because `Event` and `DamageAssignmentFrame` are embedded in the snapshot by value. Engine bugs that change *which* damage is dealt, not how it is tagged: [#702](https://github.com/krakenhavoc/cmd_and_ctrl/issues/702) (a first-strike multi-blocker prompt's damage lands after the regular step's), [#715](https://github.com/krakenhavoc/cmd_and_ctrl/issues/715), [#716](https://github.com/krakenhavoc/cmd_and_ctrl/issues/716). See [ADR 0053](decisions/0053-combat-damage-beats.md) Decision 1.

  **`no_untap` (#751, omitempty).** This optional battlefield field is `{ static?, never?, next? }`. `never` (#4574) is "can't become untapped" (CR 614.17: Frozen in Ice, Spider-Woman): no untap of any kind works on the permanent, so the client offers none; it is always sent with `static`. `static` means the permanent does not untap during its controller's untap step right now. That is either a static restriction, or (#1313) a live "for as long as" hold from a resolved ability ("it doesn't untap during its controller's untap step for as long as you control Ty Lee"). A hold never appears in `next`. `next` is a deduplicated list of live player UUIDs whose next untap step the permanent skips; a controller-keyed marker is written as the current controller's ID. A player-wide skip (#3995: "lands target player controls don't untap during their next untap step") puts that player's ID in `next` on every permanent of its types they control as the frame is built, including one that arrived after the effect began. Face-down permanents retain `next` and keep `static` from a hold, but omit `static` from a restriction of their own (a face-down permanent has no abilities); the client shows a badge only when a tapped permanent's restriction applies to its controller and shows player names in the hover footer for any permanent carrying the field.
  **`untaps_on_others_turns` (#8010, omitempty).** Set on a battlefield permanent that a live untap-step permission (CR 502.3) untaps during the untap step of every other live player: Endbringer's and Thousand Moons Infantry's own "untap this creature during each other player's untap step", or each permanent of a Seedborn Muse's controller. Tapping such a permanent costs it no block on the next player's turn. Restrictions and skips stay in `no_untap`. The bot seat reads it; the client shows nothing for it.

  **Visibility.** The log goes through the same per-viewer filter as every other field, in two places. At build time, an event whose card sits in a hidden zone at *both* ends (library → hand, hand → library) is emitted with no card reference at all — not even the instance ID, which would otherwise let a client follow a tutored card onto the battlefield — and a draw never names the card for anyone, including the drawer. A `choose_cards` entry for one card picked from a hand or a library that some seat did not know then (a face-down pile of one) carries no `card_id` for anyone, the chooser included, and still doesn't once the card is public (#7882). At filter time, every surviving `card_id` / `target` goes through the same `known_by` predicate that redacts `CardView`, so a face-down permanent's entry reads "a card entered the battlefield" for everyone but its controller, and `text` is re-rendered to match. A log entry can never say more than the zones alongside it already do.

  **Reveals.** A `reveal` entry (#170 follow-up) is one line per reveal: the engine's per-card `reveal_cards` events that share a `reveal_seq` collapse into one entry, with `amount` the card count and `old_zone` the zone they were revealed from. It **never carries `card_id`**, for any viewer, whatever zone the cards came from; the instance ID of a card revealed out of a hand or library is the same correlation handle the build-time rule above withholds, and the knower filter cannot stand in for it because a reveal makes every seat a knower. A reveal to the whole table names the cards by printed name in `text` ("Aang revealed 3 cards from their library: Island, Swamp, Opt"), up to five names and then "and N more", and the names are not redacted per viewer: the table saw them, and a later shuffle clearing `known_by` does not un-see them (the same argument as `reveals` below). A reveal to one player sets `target_seat` and names nothing for anyone ("Aang revealed a card from their hand to Katara"); no engine path emits that shape yet.

- **RevealView** (S22, omitempty): `{ seq, turn?, seat, source?, reason?, from?, cards[], count? }` — one **broadcast reveal** (CR 701.20). `GameView.reveals` is the reveals that happened **this turn**, oldest first, at most **4** of them. Like `log` it is a projection of `Game.Events` and nothing on `game.Game` stores it, so it survives an undo, a snapshot restore and a deploy for free.

  This is the counterpart to the controller-only look-at-cards prompt that `scry` / `surveil` / `look_at_top` ride, and the two are shaped nothing alike on purpose. A look-at names one chooser and ships `CardView`s complete with instance IDs, and `filterPendingChoices` drops every option a non-chooser does not know. A reveal names no chooser, goes to every seat **identically**, is never redacted, and carries **no instance IDs at all**.

  **What a non-controller learns, and for how long.** They learn the printed identity of each revealed card — `name`, `mana_cost`, `type_line`, and `scryfall_id` (a *printing* id, so the client can draw the face). That is exactly what a player sitting at the table sees and nothing more: a reveal off the top of a library does not make the rest of the library's order public. They learn it for two different durations, and the split is deliberate. The **frame entry** lives for the rest of the turn it happened in, or until four newer reveals push it off, whichever comes first — long enough that a client which dropped a frame still catches it. The **knowledge** is permanent and is not carried by this field at all: it is the ordinary `known_by` set, which `RevealForEffect` writes for every seat, and which a shuffle clears. So a card revealed on its way to hand stays readable to the whole table in that hand; a card revealed on top of a library about to be shuffled does not.

  **No correlation handle.** `source` is the *name* of the card that revealed, never its instance ID, and it is omitted when that card is not in a zone the table can see. `RevealedCardView` has no ID field to fill in — a type with nowhere to put one cannot forget to blank it. This is the same "the instance ID alone is the leak" argument the public log settled at build time and the pending-choice options had to settle again at filter time, arriving here a third time: a reveal makes a card public *for that moment and to that extent*, and the cards usually go straight back into a hidden zone, so a stable UUID would let any client — or any bot policy, which reads the same bytes under [ADR 0033](decisions/0033-ai-bot-seat.md) §3 — recognise the card turns later in a zone it was never entitled to read.

  **Bounded.** `cards[]` is truncated to 8 entries and `count` reports the true total, so a client renders "+N more". The cap exists for Hermit Druid, which reveals a whole library when it finds no basic land; every card in the catalog that reveals a *fixed* number fits under it (Fact or Fiction's five is the largest). Truncating what is drawn never truncates what is known — the identities are public through `known_by` either way. A saturated window costs ~7 KB on a four-player frame, against the log's 32 KiB and `legal_moves`' 24 KiB budgets.

  `seq` is the engine sequence number of the reveal's first event: monotonic and stable across frames, which makes it the dedupe key a client must use, since there are deliberately no card IDs to key on. `seat` is a seat index (`-1` when there is none). `from` is the zone the cards were revealed *out of* — the cards did not move, because a reveal is not a zone change.

- **Zone abilities** (#660, widened by #1221; [ADR 0062](decisions/0062-abilities-and-special-actions-from-the-hand.md), [ADR 0020](decisions/0020-activated-abilities.md)'s 2026-09-22 addendum): `zone_abilities` is an `ActivatedAbilityView[]` on a card in a NON-BATTLEFIELD zone the viewer may activate it from — their own hand, their own graveyard, their own command zone, or their own cards in exile — listing the CR 602 activated abilities that function from THAT zone (CR 113.6): cycling and typecycling (CR 702.29) out of a hand, unearth (CR 702.84), scavenge (CR 702.97), embalm (CR 702.128) and eternalize (CR 702.129) out of a graveyard. Same shape as `activated_abilities`, same `index`, same `activate_ability` payload; a separate field because the two are read by different UI. **It is scoped to one seat, and since #1221 that is enforced rather than inherited.** Through #660 the field existed only for a hand and rode the hand's own secrecy — the per-viewer redaction strips it with the rest of the cost surface, because a row reading "Cycling {3}" names the card as loudly as its mana cost does. A GRAVEYARD is public, so the rows now ride the same per-seat carrier `castable_here` and `legal_targets` do (#1055): the seat whose card it is gets the list, every other seat gets the card and no list, and a spectator gets no list either. The two lists are disjoint by construction — the server filters each card's abilities by the zone it is in — so a permanent never carries `zone_abilities` and a card off the battlefield never carries `activated_abilities`. The LIBRARY is never stamped: CR 401.2 makes it hidden and no printed ability functions from one. **[ADR 0219](decisions/0219-an-ability-a-resolved-effect-gives-an-exiled-card.md) (#4973):** an ability a resolved effect gave an exiled card (Q, Stacking the Deck's "That nonland card gains '…'") is an ordinary row here, with `granted_by` naming the grantor and a `grant:` ref; there is no new field. It ends when the card leaves exile. **#1865 ([ADR 0106 §1 amendment 2026-10-16](decisions/0106-five-small-seams-from-the-s50-rechecks.md)):** a SPELL on the stack whose ability functions there (Lightning Storm's "Discard a land card: …", which any player may activate) carries it on its stack card's `zone_abilities` too. A spell has a controller, so the rows go to every seat that may activate them (the spell's controller, and every seat for an `any_player` row), each seat's copy stamped with that seat as the activator (its own price, verdicts and `discard_cost_options` out of its own hand), and a spectator gets none. The payload is the ordinary `activate_ability` with the spell's instance ID as `source_card_id`. **Discard cost components** ride `ActivatedAbilityView` for both: `discard_self` marks cycling's "Discard this card" (advisory; nothing to pick), and `discard_cost_n` / `discard_cost_label` / `discard_cost_options` describe a general "Discard a creature card" clause — the count, the clause as printed, and the cards in hand that could pay it right now, source excluded. Exactly `discard_cost_n` options means there is nothing to ask and the client skips its picker. The answer rides back as `discard_ids`. **#1369:** on a PERMANENT's `activated_abilities[i]` the list is read out of the controller's hand, so it reaches the controller's frame alone — every other seat, and a spectator, gets the row with its `discard_cost_n` and `discard_cost_label` and no `discard_cost_options`. For a filtered clause the list's length is how many matching cards that hand holds, and its IDs are a handle on specific hidden cards ([ADR 0066](decisions/0066-granted-cast-and-play-permissions.md)'s 2026-09-23 amendment).

- **Zone mana abilities** (#1228; [ADR 0011](decisions/0011-mana-pool-and-auto-tapper.md)'s and [ADR 0020](decisions/0020-activated-abilities.md)'s 2026-09-23 addenda): `zone_mana_abilities` is a `ManaAbilityView[]` on a card in a NON-BATTLEFIELD zone the viewer may activate it from, listing the CR 605 MANA abilities that function from THAT zone (CR 113.6). Today that is two zones: the hand ("Exile this card from your hand: Add {R}" on Simian Spirit Guide and Elvish Spirit Guide) and, since #5896, the graveyard (Jack-o'-Lantern's "{1}, Exile this card from your graveyard: Add one mana of any color.", offered in the zone browser's card menu). `zone_abilities`' twin one ability kind over, and a separate field for the reason `mana_abilities` is separate from `activated_abilities` — the wire verb differs, so a client sends `activate_mana_ability` for a row it read here and `activate_ability` for one it read there. Same shape as `mana_abilities`, and `index` is the ability's index in the card's FULL mana-ability list, so the payload is byte-identical to a permanent's. **Scoped to one seat**, riding the same per-seat carrier `zone_abilities` does: a hand is already hidden wholesale, and the graveyard is a public pile, so the row reaches the owner's frame alone. The two lists are disjoint by construction — the server filters each card's abilities by the zone it is in — so a permanent never carries `zone_mana_abilities`, and **`mana_abilities` now means the battlefield and only the battlefield**: a Spirit Guide that reached the battlefield publishes neither list, because CR 113.6 makes "from your hand" the ability rather than a permission added to it. **The exile-this cost component** rides `ManaAbilityView.exile_self`, the same wire name `ActivatedAbilityView` carries it under (#1221): advisory, with nothing to pick — the payment IS the source — and the server validates the zone and makes the move.

- **Special actions** (CR 116.2 — foretell #658, suspend #659, turn face up #1194, [ADR 0062](decisions/0062-abilities-and-special-actions-from-the-hand.md) Decision 4 and [ADR 0082](decisions/0082-casting-face-down-and-turning-face-up.md) decision 9): a card in the viewer's OWN hand — and, since #1194, a FACE-DOWN PERMANENT the viewer controls — carries `special_actions`, an array of `{ kind, label, cost?, charged_cost?, available? }`. One row per CR 116.2 special action the card offers — `"Foretell {2}"`, `"Suspend 1—{R}"`, `"Plot {3}{U}"` — and the client fires the `special_action` verb straight from the row: there are no targets, no modes and no cost picker, because neither kind has a choice to make. `available` is the SERVER's per-kind timing answer for this frame, so a client greys the row rather than re-deriving a rule it would get backwards (foretell stays legal under split second, CR 702.61b; suspend does not, CR 702.62c). An unavailable row is greyed, never hidden: a player has to be able to see that the card has the keyword. Like `zone_abilities`, this is not public, and unlike it this one stays HAND-ONLY — foretell and suspend are announced out of a hand and nowhere else — `"Suspend 4—{U}"` names Ancestral Vision as loudly as its mana cost would — so the per-viewer redaction strips it with the rest of the cost surface. A kind the engine cannot carry out is never projected. The battlefield row is `turn_face_up` and nothing else: it is DERIVED from the face-down kind and the card underneath rather than declared by any card (CR 702.37b's morph cost for a morphed or disguised permanent, CR 701.40b's mana cost for a manifested or cloaked CREATURE card, and no row at all otherwise), so every face-up permanent on the board carries an empty list. **Since #1391 the top card of the viewer's OWN library carries the rows too**, when a permanent they control grants a special action there (Fblthp, Lost on the Range's plot). The rows sit on the projected card, so the owner sees them only while they can see it, and every other seat's frame drops them even when the top card is revealed — they are the owner's to take. A card may offer the same kind twice there (its own plot cost and its mana cost), and the client sends the row's `cost` back as the verb's `cost` param to say which. The client shows them as pills beside the library pile. **`route`** ([ADR 0189](decisions/0189-the-rest-of-face-down-and-manifest-dread.md) decision 4, omitempty): on a `turn_face_up` row, which rule it is taken under — `mana_cost`, `morph` or `disguise`. A manifested or cloaked card whose card also prints morph or disguise lists two rows, possibly at the same cost, and the client sends the row's `route` back as the verb's `route` param to say which. Controller only, like every `turn_face_up` row. **`demands_x`** and **`x_max`** (#5249, omitempty): a `turn_face_up` row whose cost has an `{X}` (CR 107.3d) says so with `demands_x: true`, and `x_max` is the largest X the viewer can pay for right now from the pool and auto-tap together, priced as the engine charges it (absent when not even X = 0 is payable). **`x_min`** (#5537, omitempty): a hand card's `suspend` row declared "Suspend X—{X}…. X can't be 0." (Aeon Chronicler) carries `demands_x` and `x_max` too, with `x_min: 1`: the X is the number of time counters, and the verb refuses an `x_value` below `x_min` as `bad_request`; `x_max` is then absent when not even X = 1 is payable. A suspend with a fixed N still refuses any `x_value`. **`special_actions[i].reveal_options`** (#6249, omitempty): on a `turn_face_up` row whose morph cost is "reveal a <colour> card in your hand", the instance IDs of the viewer's hand cards that may be revealed; the client asks which one (or takes the only one) and sends it as `reveal_id`. The client asks for X under that ceiling and sends it as the verb's `x_value`. **Since S8-15 (#6479) a card in the viewer's OWN command zone carries the rows too** when the card declares a special action there: Commander Suspend (Groaaaaag, Hungry Monster) offers `suspend` from the command zone, and its `charged_cost` includes the commander tax (CR 903.8). The command zone is public, so the row rides every frame (it names nothing the card does not); only the owner may take it, and the client offers it only on the owner's own card, in the command-zone browser's card popover, and the verb is the same `special_action` with the card's instance ID. **Since S8-25 (#6479)** the `cast_as`, `cast_as_chosen` and `play_as_basic_land` rows (see the `special_action` verb) ride a hand card, a commander in the command zone and, while a cast-as permission is in force for the card's owner, a graveyard or exile card a cast permission opens; the label names the permission ("Cast as Mulldrifter", "Play as another card with the same mana cost").

- **Sacrifice costs of N permanents** (#747, [ADR 0020](decisions/0020-activated-abilities.md) and [ADR 0021](decisions/0021-additional-costs.md) addenda): a sacrifice cost clause is shipped as `sacrifice_options` — a `LegalTargetsView` `{ cards[], min, max }` — in three places: `activated_abilities[i].sacrifice_options` (with `sacrifice_label`), `mana_abilities[i].sacrifice_options` (with `sacrifice_label`) and a hand card's `additional_cost.sacrifice_options` (with `additional_cost.label`). There is no separate count field. **`min` and `max` are the count and are always equal**: "Sacrifice a creature" is `1 / 1`, "Sacrifice two artifacts" is `2 / 2`, "Sacrifice five Treasures" is `5 / 5`. The answer rides back as `sacrifice_ids` on `activate_ability`, `activate_mana_ability` or `cast_spell`, and must name exactly `max` distinct permanents from `cards` (order does not matter). Anything else — too few, too many, one ID twice, a permanent the viewer does not control, one that does not match the clause, or the source itself when the cost also sacrifices the source — is refused with nothing paid. The N permanents leave the battlefield as one simultaneous event, so a "whenever a creature dies" watcher paid in with them sees every death (CR 603.10a). `cards` lists only permanents the viewer controls, from the non-targeting candidate walk (hexproof and shroud do not narrow it), without the source when the cost also sacrifices the source, and **in payment order**: tokens first, then lower mana value, then the ability's own source, then board order. That is the order the legal-move enumerator takes its one payment from (a sacrifice-N move names the first `max` of it), and the client's "Choose for me" button fills the picker with the first `max` too. A list shorter than `min` means the cost cannot be paid right now.

  **#1213: a count the ACTIVATOR announces.** `min` and `max` are no longer always equal. Two printed clauses vary:

  - **"Sacrifice one or more artifacts"** (Radiant Lotus) ships `min: 1` with `max: 0` — `LegalTargetsView`'s "no ceiling". Name any number at or above `min`; the board is the only bound.
  - **"Sacrifice X Treasures"** (Grim Hireling) ships `count_from_x: true`, and the count is the `x_value` the same message announces. Naming a different number of permanents is refused, not made cheap. Such an ability sets `demands_x: true` even when its mana component has no `{X}` at all — read the flag, never the cost string — and the announced X buys PERMANENTS rather than generic mana, so the mana owed is the same at every X.

  A fixed clause is byte-for-byte what it was: `min == max == N`. The bot's enumerator offers at most three counts for a variable clause ([docs/bot.md](bot.md)), which is policy rather than a rule; a client may name any number the bounds admit. Set-level restrictions ("with different names") still have no wire shape.

- **Return-a-permanent-to-hand costs** (#1213, [ADR 0073 amendment](decisions/0073-optional-additional-costs-and-the-cast-gate.md)): "Return a Forest you control to its owner's hand" (Quirion Ranger), "Return an artifact you control to its owner's hand" (Master Transmuter), "{1}, Return a land you control to its owner's hand" (Meloku the Clouded Mirror). `activated_abilities[i].return_label` is the clause as printed and `return_options` is a `LegalTargetsView` `{ cards[], min, max }` whose `min` and `max` are both the clause's count (1 for every printed card) and whose `cards` are the permanents that could pay right now, in the same payment order `sacrifice_options` uses — so the client reuses one picker and one "Choose for me". The answer rides back as `return_ids` on `activate_ability`: exactly `max` distinct permanents from `cards`. A TAPPED permanent is a legal pick (returning is not tapping) and so is the ability's own source when the clause admits it (Master Transmuter may return herself). An absent or empty list means the cost cannot be paid, and the engine refuses the activation (CR 118.3). The permanent goes to its OWNER's hand, not the activator's, and — being a cost — the move cannot pause: a commander returned this way takes its owner's hand rather than opening a CR 903.9 prompt (CR 601.2h / 602.2b). **#1227:** the clause may be a COMBAT one — ninjutsu's "Return an unblocked attacker you control to hand" (CR 702.49a) — in which case `cards` is empty outside the declare-blockers step and everything after it, and changes as blockers are declared. Nothing about the wire changes; a client that greys the row on an option list shorter than `min` (as both of this client's ability menus now do) is showing the player the same refusal the engine would give.
- **Delve** (CR 702.66, [ADR 0100](decisions/0100-delve-either-or-and-variable-sacrifice-costs.md) sub-PR 1): a card with delve carries `delve: { options: { cards[] }, max }` on its cast surface. `options.cards` are the caster's OWN graveyard cards that may be exiled — never the spell itself — in the server's payment order (lands first, then cards with no graveyard cast surface, then the rest, oldest first), which is also the order "Choose for me" fills from. `max` is the budget for the default announcement (this zone, X = 0, nothing tapped) and is a hint only; the picker's cap is the auto-tap preview's `delve_budget`, priced for the announcement as it stands. The picks ride `cast_spell` as `delve_ids`?: `["<uuid>", ...]`: zero up to the budget, distinct, each paying `{1}` of the generic mana in the total cost — after the cost modifiers and after the convoke taps, with X at the announced value, and never a coloured symbol (a "spend mana as though any colour" grant does not make one delvable). Exiling nothing is always legal. A list longer than the budget, a card named twice, a card not in the caster's graveyard, a card also named to `alt_cost_ids`, or `delve_ids` on a card without delve is refused as `bad_request` with nothing exiled and nothing paid. The cards are exiled at CR 601.2h with the spell already on the stack, so a "leaves your graveyard" trigger goes above it; a delved commander is asked about the command zone BEFORE anything is paid (#1397). The stack item's paid-cost record keeps the exiled objects (`PaidCost.Delved`), and the permanent the spell becomes keeps them as the cards "exiled with it" (CR 607.2q, ADR 0100 sub-PR 2) — Murktide Regent's counters, Soulflayer's keywords, Ethereal Forager's return — for as long as each is still in exile as that object. Delve does not change the spell's mana value. Since sub-PR 2, `delve` also appears on every card its viewer could cast while they control a permanent that says "Spells you cast have delve" (Teval, Arbiter of Virtue), with no change to the shape.
- **`landing_abilities`** (#6715): on a planeswalker card the viewer may cast, the removal it could use the turn it lands: one entry per loyalty ability with a single target clause that destroys, exiles or damages what it picks and that the starting loyalty can pay. `loyalty_cost` is signed, `destroys`, `exiles` and `damage` are the declared removal, and `targets` lists the permanents it could target if the walker were on the battlefield now. Absent when there is none, and for every other viewer. Bot data; the client does not read it.
- **Loyalty spent as mana** (S82 GAP12, #6479, Ashiok, Genderfear's "you may cast cards your opponents own in exile with deceit counters on them by spending loyalty from planeswalkers you control as though it were mana of any color"): a card the viewer could cast through a permission that grants it carries `loyalty_pay: { walkers: [{ id, loyalty }], max? }` on its cast surface. `walkers` are the planeswalkers the viewer controls with any loyalty, in battlefield order (their names are on the battlefield); `max` is the budget for the default announcement and a hint only — the picker's cap is the auto-tap preview's `loyalty_budget`. The picks ride `cast_spell` as `loyalty_payments`?: `[{ "permanent_id": "<uuid>", "amount": <n> }, ...]`. One loyalty pays one mana of any colour (CR 609.4b: how the cost may be paid, not the cost): any coloured, hybrid, Phyrexian or generic symbol and the mana announced for X, never `{C}` nor a symbol only a snow, legendary or rainbow source pays. The engine decides which symbols the loyalty pays, choosing a split the floating pool (or, with `auto_tap`, the auto-tapper's plan) can fund for the rest; mana pays the rest. Spending none is always legal. Refused as `bad_request` with nothing paid: `loyalty_payments` on a cast whose permission grants none (a hand cast included), an entry with an amount below 1, a planeswalker named twice, a total above the budget, or a planeswalker also named to `sacrifice_ids`, `alt_cost_ids`, `exile_permanent_ids` or `return_ids`; a permanent that is not on the battlefield, not the caster's, not a planeswalker or without that much loyalty is refused with the engine's own error. The counters come off as a cost (CR 118.3) with the spell already on the stack, beside the convoke taps; a planeswalker left with no loyalty is put into its owner's graveyard at the next state check (CR 704.5i). Loyalty is not mana: no mana ability is activated, nothing enters a pool, and no "mana spent to cast it" reader counts it. The face-down filter clears `loyalty_pay` with the rest of the cast surface.
- **Either/or additional costs** (CR 601.2b, 601.2f–h, [ADR 0100](decisions/0100-delve-either-or-and-variable-sacrifice-costs.md) sub-PR 3): "As an additional cost to cast this spell, sacrifice an artifact or discard a card" (Demand Answers) ships as `additional_cost: { label, branches: [...] }`. Each entry of `branches` is an `AdditionalCostView` of its own — `discard_cards`, `sacrifice_options`, `mana_cost` ("{5}"), `pay_life` (a fixed "pay 3 life"), `blight` with `blight_options` — plus its `key` and `payable`: whether the viewer could pay it right now (enough other cards in hand, a permanent matching the clause, life of at least `pay_life` per CR 119.4, a creature to blight). Absent `payable` means the branch cannot be taken (CR 118.3). Mana is never asked, because CR 601.2g lets the caster tap afterwards. A cost with branches carries no components of its own. The caster names the branch on `cast_spell` as `cost_branch`?: `int`, an index into `branches`. It is **required** on a card with branches and refused (`bad_request`) on any other card, out of range, or for a branch that is not payable. It is never defaulted to 0. The chosen branch is then paid exactly like a mandatory cost: its cards ride `discard_ids` / `sacrifice_ids` / `blight_ids`, a payload for the other branch is refused, its mana joins the total at CR 601.2f next to a kicker's (so a cost modifier sees it), and its life is paid with the spell on the stack. A card whose every branch is unpayable is not castable (CR 601.2h: `castable_here` is false out of a graveyard or exile, and the legal move list offers no cast from hand). The stack item's paid-cost record keeps the branch (`PaidCost.CostBranch`, index + 1) and every card the additional cost discarded (`PaidCost.Discarded`, for Grab the Prize's "if the discarded card wasn't a land card"). A CR 707.10 copy keeps both. **Reveal and behold branches** (ADR 0100 amendment 2026-10-07): a branch that reveals a card from the viewer's hand ("reveal an Elf card from your hand or pay {3}") or beholds ("behold a Merfolk": a Merfolk you control, or reveal one from hand) ships `reveal: true` (plus `behold: true` for behold) and `reveal_options`, the cards that could pay it, hand cards first and then, for behold, permanents; present-and-empty means the branch is not payable. The one pick rides `cast_spell` as `reveal_ids` (exactly one id, refused when the announced branch has no such component or the card is not among the options). Paying shows a hand card to the table as an ordinary `reveal_cards` event and moves nothing. **Optional behold** (#4642, [ADR 0073](decisions/0073-optional-additional-costs-and-the-cast-gate.md)'s 2026-10-30 amendment): "you may behold a Hero" is an `optional_costs[]` entry (key `behold`) with the same `reveal`, `behold` and `reveal_options` fields; present-and-empty `reveal_options` means there is nothing to behold and the offer cannot be taken. Taking the offer (its index in `cast_spell`'s `optional_costs`) requires exactly one id from `reveal_options` in `reveal_ids`, and `reveal_ids` is refused on a cast that did not take it. **Behold and exile** (#4687, ADR 0100's 2026-11-05 amendment): the Lorwyn Eclipsed Champions' "behold a Kithkin and exile it" is the card's own `additional_cost` (no `branches`) with `reveal`, `behold`, `reveal_options` and `behold_exile: true`. Every cast names exactly one id from `reveal_options` in `reveal_ids`; it may not also be named by another cost of the same cast. The card is exiled with the spell on the stack (an ordinary zone move, no `reveal_cards` event), and the permanent the spell becomes returns it to its owner's hand when it leaves the battlefield. Empty `reveal_options` means nothing can be beheld, and the card is not castable. **Behold of a chosen type** (#5406): Celestial Reunion's "you may choose a creature type and behold two creatures of that type" is an optional behold (key `behold`) that also ships `behold_count` (2) and `behold_types`, one `{ "type", "cards" }` per creature type the viewer could choose, alphabetically: only the types with at least `behold_count` matching objects (creature cards in the viewer's hand, hand cards first, then creatures they control; Kindred cards and permanents never match), each with those objects. `reveal_options` is then every object of every listed type, with `min` and `max` both `behold_count`; present-and-empty (and no `behold_types`) means the offer cannot be taken. Taking it, `cast_spell` sends the type as `behold_type` (any CR 205.3m creature type, matched case-insensitively) and exactly `behold_count` distinct ids of that type in `reveal_ids`. A missing or unknown type, the wrong count, an id twice, or an object not of the type is refused as `bad_request` with nothing paid, as is `behold_type` on a cast that did not take such an offer. Hand cards are revealed in one `reveal_cards` event; chosen permanents are not. The type lands on the stack item's paid-cost record (`PaidCost.BeholdType`), which the resolution reads. **A creature type named as the spell is cast** (#6245, CR 601.2c): Selective Snare's "X target creatures of the creature type of your choice" ships `cast_creature_types` on its cast surface, one `{ "type", "cards" }` per creature type a creature on the battlefield has (alphabetically, a changeling adding none) whose target clause finds cards when the spell has that type, each with those cards. The client asks for the type before the targets, narrows the picker to that type's `cards`, and `cast_spell` sends the type as `chosen_creature_type` (any CR 205.3m creature type, matched case-insensitively). It is required on such a spell and refused as `bad_request` on any other, or when it names no creature type. The type is stamped on the spell on the stack (its chosen type) and read again at resolution (CR 608.2b), so a target that stopped being of that type is illegal; it is cleared as the card leaves the stack. **#5458:** a permanent spell with no target that names a creature type as an additional cost (Caller of the Hunt's "As an additional cost to cast this spell, choose a creature type", CR 601.2b) ships `cast_creature_types` too: every type a creature on the battlefield has plus the spell's own creature types, alphabetically, each with the creatures of that type on the battlefield now (which the picker counts, not targets). The same `chosen_creature_type` is required. The permanent the spell becomes keeps the type (CR 400.7d), and it is cleared as that permanent leaves the battlefield.
- **Variable sacrifice costs on a cast** (CR 601.2b, 601.2f–h, 107.3a, [ADR 0100](decisions/0100-delve-either-or-and-variable-sacrifice-costs.md) sub-PR 4): "As an additional cost to cast this spell, sacrifice any number of creatures" (Vicious Betrayal), "you may sacrifice any number of creatures" (Torgaar, Famine Incarnate) and "you may sacrifice one or more creatures" (Plumb the Forbidden) all ship `additional_cost.sacrifice_options` with `min` 0 and `max` 0: an open count from zero, zero included, bounded only by `cards`. "Sacrifice X lands" (Devastating Summons) ships `count_from_x: true` and no `demands_x`: the number of permanents picked IS the X, sent as `x_value` on the same `cast_spell`, and the X prompt does not open. No new field — the existing `sacrifice_options` carries both shapes, and a fixed clause is unchanged (`min == max == N`). The whole `sacrifice_ids` list pays the variable clause: the engine holds a cast with one to no other sacrifice (effects.Register refuses the rest), so the width question a flat list raises has one answer. The count is recorded as `PaidCost.Sacrificed`, and a per-sacrifice discount ("This spell costs {2} less to cast for each creature sacrificed this way") reads it at CR 601.2f, so the auto-tap preview prices the cast from `?sacrifice_ids=` exactly as `cast_spell` charges it. Either shape is payable with an empty board, so it never makes a card uncastable. Bots are offered zero (when the floor allows it) and up to three positive counts, smallest first; for "sacrifice X … destroy X target …" the targets fix X and so the payment ([docs/bot.md](bot.md)).
- **"Sacrifice all" costs on a cast** (#2097, CR 601.2b, 601.2h, 118.3): "As an additional cost to cast this spell, sacrifice all creatures you control" (Soulblast) ships `additional_cost.sacrifice_options` with `all: true` and `min == max ==` the number of `cards`, which are every permanent the clause will take: the viewer's own matching permanents, not a phased-out one (CR 702.26b). The caster chooses none of them. `cast_spell` may send `sacrifice_ids` empty, and the server takes the set as it is when the spell is cast; or it may name exactly that set in any order, which is how the bot enumerator's moves name it. Any other list is refused with `bad_request` and nothing is paid. An empty set is a legal payment, so the clause never makes a card uncastable. The client shows the list as a confirmation, not a picker. The payment is recorded on `PaidCost.Sacrificed` and `SacrificedObjects` like every sacrifice. The move label spells the clause and the permanents (`(Sacrifice all creatures you control: Bear, Elf)`, or `: none`). **#6208:** an ACTIVATED ability prints the clause too (Tomb of Urami's "{2}{B}{B}, {T}, Sacrifice all lands you control"), and `activated_abilities[i].sacrifice_options` ships the same `all: true` with `min == max ==` the number of `cards` — the SOURCE among them when the clause matches it, since Tomb of Urami is itself a land. `activate_ability` may send `sacrifice_ids` empty or exactly that set, on the same terms; the row is never greyed for the clause, because an empty board pays it; and the client confirms instead of picking.
- **Waterbend costs that are not a spell's** (#1310 / #1311, CR 701.67a, [ADR 0020 amendment 2026-09-23](decisions/0020-activated-abilities.md), [ADR 0073 amendment 2026-09-23](decisions/0073-optional-additional-costs-and-the-cast-gate.md)): "Waterbend [cost]" means pay the cost, and for each generic mana in it you may tap an untapped artifact or creature you control instead. Two surfaces carry it, both in the `TapCostView` shape a hand card's convoke / waterbend already ships as `tap_cost` (`{ key: "waterbend", label, options: { cards[] }, max, demands_x? }`), so one client picker serves all three. **An activated ability** — "Waterbend {8}: Transform Aang", Katara's "Waterbend {X}" — carries `activated_abilities[i].waterbend`: `options.cards` are the viewer's untapped artifacts and creatures that could pay right now (from the walk the engine validates against; the ability's own source is among them unless its cost also prints `{T}`, and a hexproof permanent is too, because a cost does not target), and `max` is how many — the waterbend's generic, capped by what the priced cost still charges; `max: 0` with `demands_x` means "as many as the X you announce". The ability's `mana_cost` is the WHOLE cost (`{8}`, `{X}`), because paying mana for all of it is always legal. The picks ride `activate_ability` as `waterbend_ids`: zero up to `max` distinct permanents, each paying `{1}`, the rest paid from the pool and the auto-tapper, which will not also tap a permanent named here (CR 118.3). Tapping is not the `{T}` symbol, so a creature that arrived this turn may pay (CR 302.6). The taps land with the ability already on the stack; a list that names a permanent that cannot pay, more than `max`, a permanent twice, or a permanent another component of the same cost spends is refused as `bad_request` with nothing tapped and nothing paid, and so is `waterbend_ids` on an ability without the clause. **A pay-or-counter prompt** — "Ward—Waterbend {4}" (The Unagi of Kyoshi Island) — is a `pay_unless` whose `PendingChoiceView` carries `tap_cost` beside `pay_cost`, listing the CHOOSER's waterbenders. The "Pay" answer is `resolve_choice { choice_id, apply: true, tap_ids: [...] }`; the taps pay part of the generic and the pool and auto-tap pay the rest. If the rest cannot be paid, the answer is a decline with NOTHING tapped. A malformed `tap_ids` — on a prompt with no `tap_cost`, on `apply: false`, or naming a permanent that cannot pay — is refused and the prompt stays open, so a client bug never costs the payer their spell.

- **Echo, and pay-unless payments that are not mana** (#1888, CR 702.30a / CR 118.12a / CR 702.24a, [ADR 0108 §5](decisions/0108-turn-scoped-effects-object-history-and-damage-shields.md)): an echo trigger asks its controller with the ordinary `pay_unless` prompt (held in the upkeep, #997). Most echo costs are mana and answer as before. "Echo—Discard a card", "Echo—Sacrifice two lands" and the cumulative upkeeps that discard or sacrifice carry `pay_cards: { action: "discard" | "sacrifice" | "exile_graveyard" | "tap" | "minus_one_counter", count, options[] }` beside `pay_cost`, which then holds the payment's words ("Discard a card", "Sacrifice three lands", "Exile three cards from your graveyard"). `options` are instance IDs: the chooser's hand for a discard (sent to the chooser only; every other seat gets an empty list and the count), the permanents of the clause's kind the chooser controls for a sacrifice (in the payment order "Choose for me" uses), the chooser's own graveyard in zone order for `exile_graveyard` (ADR 0187 §3, an any-player offer such as Carrion Rats'; graveyards are public, so every seat gets the list), and the untapped permanents of the clause's kind the chooser controls, in battlefield order, for `tap` (#1997, Koskun Falls' "unless you tap an untapped creature you control"; public, and the chosen permanents are tapped as the payment). `minus_one_counter` (#5746, Thelon's Chant's "unless the player puts a -1/-1 counter on a creature they control") lists, in battlefield order, the permanents of the clause's kind the chooser controls that can have a counter put on them; each one named gets one -1/-1 counter as the cost (public). `hand_to_library_top` (#6187, Tainted Specter's "unless they put a card from their hand on top of their library") lists the chooser's hand, sent to the chooser only as a discard's is; each one named goes on top of their library, and it is not a discard. `sacrifice_total_power` (#6187, Phyrexian Dreadnought's "unless you sacrifice any number of creatures with total power 12 or greater") also carries `total_power` and `powers` (each option's power now, by instance ID) and has `count: 0`: the "Pay" answer names any number of distinct options, at least one, whose powers add up to `total_power` or more. A random discard (#6187, Balduvian Horde's "unless you discard a card at random", CR 701.9b) names nothing: the prompt carries `pay_random_discard: n` instead of `pay_cards`, the answer is a plain yes or no, and the server picks the cards as the payment is made; "yes" with fewer than `n` cards in hand is a decline. The chosen graveyard cards go to exile as the cost, and a commander among them is then offered CR 903.9a by its owner as usual. The "Pay" answer is `resolve_choice { choice_id, apply: true, card_ids: [...] }` naming exactly `count` distinct options; the cards are discarded or sacrificed as the cost and the permanent stays. `card_ids` on a mana prompt or on `apply: false`, the wrong count, a card named twice or one that cannot pay is refused and the prompt stays open; `apply: true` with no `card_ids` is a decline when the chooser cannot pay (fewer options than `count`) and is refused when they can. **CardView.echo_due** (omitempty) marks a battlefield permanent whose echo will trigger at its controller's next upkeep: it came under their control since the beginning of their most recent upkeep. It is derived from `Player.UpkeepsBegun` and `Card.ControlledSinceUpkeep`, never stored, and a face-down permanent never carries it (CR 708.2).
- **Computed life costs** (#1594, CR 601.2f–g via CR 602.2b, [ADR 0020 Decision 47](decisions/0020-activated-abilities.md)): `activated_abilities[i].life_cost` is the life an activation would charge the permanent's CONTROLLER right now, not a printed number. For a fixed "Pay 2 life" the two are the same; for War Room's "Pay life equal to the number of colors in your commanders' color identity" and Murderous Betrayal's "Pay half your life, rounded up" it is computed per snapshot by the same function the engine charges with, so a five-colour partner pair's War Room reads 5 and the same land under a mono-green commander reads 1. Zero is omitted, as before: a colourless commander (or none) makes War Room's cost free. No shape change and nothing to send back — the amount is fixed at announce and recorded on the stack item's paid cost; `activate_ability` carries no life field.
- **Energy costs** ([ADR 0129](decisions/0129-energy-getting-and-paying-it.md) §2 and §8, CR 107.14, CR 118.3): `activated_abilities[i].energy_cost` is a "Pay N {E}" component, the energy counters an activation removes from the activator, omitted at zero. `energy_cost_x: true` marks "Pay X {E}" (Sphinx of the Revelation): the announced `x_value` is added to `energy_cost`, `demands_x` is set, and the X may not exceed the activator's energy. When the controller has less energy than the printed part, `cant_activate` carries the engine's refusal, "Not enough energy (have 2, need 3)", the same text the error frame carries. Energy is charged under every payment posture: `strict`, permissive and `force_cast` decide only the mana. Nothing new is sent back; the engine reads the amount off the ability. The client draws {E} as an energy pip. Since ADR 0129 PR 2, `mana_abilities[i].energy_cost` is the same component on a mana ability (Aether Hub's "{T}, Pay {E}:"), with the same `cant_activate` when the controller is short, and the `/autotap` preview's `sources[i].energy` is the energy a planned source pays, so the client lists "Pay {E}" against it before the player confirms.
- **A loyalty cost of −X** (#1944, [ADR 0032](decisions/0032-planeswalkers.md)'s amendment of 2026-10-10, CR 107.3a, 606.6): `activated_abilities[i].loyalty_cost_x: true` marks a −X loyalty ability (Chandra, Awakened Inferno). `loyalty_cost` is present at 0, so the row is still a loyalty ability; `demands_x` is set, and the announced `x_value` is removed in loyalty counters on top of `loyalty_cost`. An X above the loyalty on the permanent is refused with the ordinary "not enough loyalty" error. The legal-move enumerator offers one move per X from the floor to that loyalty, each with its own `cost.loyalty` (−X) and a label ending "for X=N".
- **The cumulative-upkeep payments** (#6189, CR 702.24a): `pay_cards.action` takes seven more values — `counter_opponent_creature`, `counters_on_source`, `opponent_gains_life`, `opponent_creates_token`, `gain_control_land`, `draw` and `exile_library_top` — of which the last four name nothing beyond the answer's `apply: true` (`counters_on_source`, `draw` and `exile_library_top` carry no `pay_cards` at all, as an energy payment carries none). Two carry `picks: "players"`: the `options` are SEAT ids and the answer's `card_ids` name seats, the same seat more than once when `repeats` is set. `repeats` marks a payment one option may pay several times (CR 702.24a: each choice is made separately for each age counter), so `card_ids` may hold a duplicate, which every other payment still refuses. A cumulative upkeep that pays mana and life sends both (`pay_cost` and `life_cost`), and mana restricted to cumulative upkeep costs can fund it, which `legal_actions` and the view agree on.
- **Giving up a land drop** (S10-15, #6479): a `pay_unless` prompt may carry `pay_state: { action: "land_drop", count, payable }`, Boulder Jockey's "you may pay {D}" ("{D} is a land drop. You may give up one potential land drop this turn to pay for {D}."). Paying (`apply: true`, no `card_ids`) lowers the payer's land plays left this turn by `count`; `payable` is false when fewer are left, and the server then refuses `apply: true`. A `{D}` in a mana cost (`mana_cost`, the cast price) is the same payment, made as the spell is cast: `cast_spell` is refused with `no land drop left this turn to pay {D}` when the caster has none left, and `legal_actions` offers no such cast. The client draws `{D}` as a pip read as "land drop".
- **An alternative cost that gives an opponent life** (#6256, CR 118.9): an `alternative_costs[]` offer may carry `opponent_gains_life` (the amount) with `opponent_options` (the opponents who could be given it — those who can gain life, CR 614.17b). Taking such an offer means naming one of them: `cast_spell` carries `alt_cost_opponent` beside `alternative_cost`, required exactly when the claimed offer has that price and refused on any cast that does not. An offer whose `opponent_options` is absent cannot be taken.
- **Cumulative upkeep's outcome in the log** (#6188, CR 702.24a): answering a cumulative upkeep's `pay_unless` now emits one of two events on the wire — `cumulative_upkeep_paid` (the permanent, the payer, `amount` its age counters, `spent_symbols` one colour symbol per mana the payment spent) or `cumulative_upkeep_not_paid` (the permanent, the player, `amount` its age counters), the second before the sacrifice. The prompt itself is unchanged.
- **An either payment** ([ADR 0187](decisions/0187-any-player-pays-per-object-graveyard-and-either-payments.md) §5, CR 118.12, CR 118.12a, #3575): "any player may sacrifice two lands of their choice or have this enchantment deal 5 damage to that player. If a player does either, …" (Worms of the Earth) is one `pay_unless` with two or more ways to pay, not two offers. It carries `pay_either: [{ action, count?, words, payable, options? }]` instead of `pay_cards`, `pay_life`, `pay_damage`, `pay_energy` and `pay_nothing` (at most one of those six is present), and `pay_cost` holds the whole offer's words ("sacrifice two lands or take 5 damage"). Each entry is one branch, in the card's order: `action` is the branch's kind (`"sacrifice"`, `"discard"`, `"exile_graveyard"`, `"life"`, `"damage"`, `"energy"`, `"nothing"`), `count` how many cards it names or the amount of life, damage or energy, `words` the branch as a verb phrase ("sacrifice two lands", "take 5 damage"), `payable` whether the chooser can make that branch right now (CR 118.3: enough cards to name, enough life, a damage branch always), and `options` the instance IDs that could pay a branch that names cards, with the same visibility `pay_cards.options` has (a discard's go to the chooser only). **The answer names the branch**: `resolve_choice { choice_id, apply: true, pay_option: n, card_ids?: [...] }`, `pay_option` an index into `pay_either`, `card_ids` exactly the branch's `count` options when it names cards and absent when it does not (`{apply: true, pay_option: 1}` takes the damage; `{apply: true, pay_option: 0, card_ids: [a, b]}` sacrifices two lands). A `pay_option` past the list, on a `{apply: false}`, or on a prompt that is not an either payment, `apply: true` with no `pay_option` (no branch is ever guessed), and `card_ids` that are not exactly the branch's payment are each refused and the prompt stays open. Naming a branch the chooser cannot pay at all with no cards is a decline, as an unfundable mana "yes" is. Taking damage counts as paying even when it is then prevented (CR 118.12). The log line for an answer reads "Alice paid for Worms of the Earth (sacrifice two lands or take 5 damage)"; the sacrifice or damage event that follows says which branch.
- **Either payments for a may-pay and a ward** ([ADR 0100 amendment 2026-10-30](decisions/0100-delve-either-or-and-variable-sacrifice-costs.md), #4566, CR 118.12, 118.12a, 702.21a): a controller's own "you may sacrifice an artifact or discard a card. If you do, …" (K'un-Lun Warrior, Contract Hero, Vision of Love, Bullseye, Death Dealer) and a ward with two ways to pay (Titania, Rugged Rumbler's "Ward—Discard a card or pay {2}") are the same `pay_unless` with `pay_either`, answered with `pay_option`. Two additions: a discard branch may take only nonland cards ("discard a nonland card"), whose `options` then hold no land; and `pay_either[i].action` may be `"mana"` (`words` "pay {2}", no `count`, no `options`), answered `{apply: true, pay_option}` alone and paid from the pool and the auto-tapper like a plain mana pay-unless; an unfundable answer is a decline. A may-pay with no payable branch asks nobody, and a ward the caster can pay no way counters with no prompt.
- **Energy paid while resolving** ([ADR 0129](decisions/0129-energy-getting-and-paying-it.md) §3, owner decision 3, CR 118.12, CR 118.12a): a `pay_unless` whose payment is energy ("you may pay {E}{E}. If you do", "sacrifice it unless you pay {E}") carries `pay_energy` (the amount; present at 0, since paying 0 {E} is a payment) beside `pay_cost`, which holds the symbols ("{E}{E}"). It is answered `{apply}` like any pay-unless; `card_ids` or `tap_ids` on it are refused. A "Pay" from a chooser with less energy than `pay_energy` is the decline (CR 118.3), so the client greys Pay with "Not enough energy (have 1, need 2)". Every energy prompt holds the step it was asked in. **`kind: "pay_amount"`** is "you may pay any amount of {E}" / "one or more {E}": `pay_amount: { min, max, goal?, unit }`, where `min` is the smallest payment (0 for "any amount", 1 for "one or more"), `max` the chooser's energy when asked, `goal` the amount the card is for (Harnessed Lightning: the damage that destroys its target; omitted when the card names none) and `unit` what one energy buys (`damage`, `counters`, `cards`, `power`, `tax` or `other`). The chooser answers `resolve_choice { choice_id, amount }` with 0 or a whole number in `min`..`max`, within their energy; anything else is refused and the prompt stays. It is routed by kind (paying nothing is 0) and **blocks the table**: the spell that asked is paused mid-resolution. A chooser who leaves pays nothing and the rest of the card runs with 0 (CR 800.4f). The legal-move enumerator offers 0, `min`, `goal` and `max`, each with `cost.energy`.
  **Life, and a number that is not paid** ([ADR 0129](decisions/0129-energy-getting-and-paying-it.md)'s amendment of 2026-10-09, #1941, CR 608.2d, 119.4): `pay_amount` also carries `resource` (`"energy"`, `"life"` or `"none"`; absent reads as energy), `no_max` (a number with no printed ceiling, when `max` is only the server's overflow guard of 1,000,000), `marks` (further numbers the card names, ascending) and `self_damage` (the chooser is dealt the same amount). A life payment's `max` is the chooser's life total when asked (CR 119.4); nobody is asked whose life total can't change (CR 119.8). A `"none"` number is answered with a whole number in `min`..`max` and has no 0 decline unless `min` is 0; nothing is paid. Volcano Hellion's "an amount of damage of your choice" is `{ min: 0, no_max: true, goal, marks: [lethal, your life], unit: "damage", resource: "none", self_damage: true }`; Necrodominance's and Phyrexian Processor's "pay any amount of life" are `resource: "life"`. The enumerator offers the floor, `goal`, each of `marks` and `max` (never the overflow guard), a life payment with `cost.life` and an unpaid number with no cost; its labels read "pay 4 life" and "choose 4". The same answer, gate and departure rule as energy.
- **A printed ceiling on X** (#2581, CR 107.3a, CR 601.2b): `x_max` on the cast surface is the largest X the viewer may announce under the spell's printed "X can't be greater than <count>" — Open the Way's "the number of players in the game", Winter's Chill's "the number of snow lands you control" — counted now. It is per viewer (like `cast_prices`, never on the public half of a pile or a revealed hand), absent for every card with no printed ceiling, and present at 0 when X = 0 is the only announcement. `cast_spell` refuses an `x_value` above the count as `bad_request`, with nothing moved or paid; the count is read once, as X is announced, so a count that changes after the cast leaves the spell's X as announced. The bot enumerator never announces more, and a move's open X range (`value.max`) stops at it. The auto-tap preview reports the same number as `x_max`.
- **The engine's bound on X** (#3895): every announced X — `x_value` on `cast_spell`, `activate_ability` and `announce_trigger`, and the auto-tap preview's `x` — is a whole number from 0 to 1,000,000. Anything outside is refused as `bad_request` (a 400 on the preview) before any cost is read, with nothing moved or paid. A move's open X range never reaches past it. Not a rule of the game: no printed card bounds X, and the number is far past any X a game needs.
- **Energy in alternative and additional costs** ([ADR 0129](decisions/0129-energy-getting-and-paying-it.md) §5, PR 4, CR 107.14, CR 118.3, CR 118.9): `alternative_costs[i].energy` is the energy an offer charges (Nissa, Worldsoul Speaker's granted eight, Primal Prayers' one, Amped Raptor's "equal to its mana value"), omitted at zero. An offer the caster is short of energy for is not listed, and a claim of one is refused with "Not enough energy (have 2, need 8)". `cast_prices[i].energy` is the same on a price in the exile strip. A granted offer that casts "as though it had flash" (Primal Prayers, CR 601.3c) answers `timing_closed` for its own claim: the printed cost may be closed while the offer is open. **Replicate** (CR 702.56a) is an `optional_costs` entry keyed `replicate` and paid by naming its index once per payment, like a multikicker; `optional_costs[i].energy` is the energy each payment charges, `max_times` is capped at the payments the viewer's energy covers, and `energy_short: true` means it covers none, so the offer cannot be taken. A cast whose replicate payments and alternative cost together owe more energy than the caster has is refused. The energy is charged under every payment posture. The legal-move enumerator names it on `cost.energy`. A replicate cost that taps a permanent (#4092, Psionic Ritual's "Replicate—Tap an untapped Horror you control") ships `optional_costs[i].tap_others_label` and `tap_others_options` instead, in `AdditionalCostView`'s shape: `min` / `max` are what one payment taps, the cards are the viewer's untapped permanents that could pay, and `max_times` is capped at the payments they cover; an options list shorter than `min` means the offer cannot be taken. A cast paying it N times names N times `min` permanents on `cast_spell`'s `teamwork_ids`, validated together (each once, the caster's, untapped, matching without targeting) and tapped with the spell on the stack; the enumerator's move names them the same way. **#3999:** an optional "you may waterbend {N}" (Secret of Bloodbending) is an `optional_costs` entry keyed `waterbend` whose `mana_cost` is the {N} and whose `tap_cost` is the waterbend picker (`TapCostView`, `max` the {N}): while the offer is chosen it is the cast's tap cost, so `tap_ids` names the caster's untapped artifacts and creatures that pay {1} of it each; unchosen, a `tap_ids` is refused.
- **Life in an optional cost** ([ADR 0100](decisions/0100-delve-either-or-and-variable-sacrifice-costs.md)'s 2026-11-20 amendment, #5782, CR 118.3, CR 119.4, CR 601.2h): an `optional_costs` entry that pays a fixed amount of life (Slaughter's "Buyback—Pay 4 life", Phyrexian Scuta's "Kicker—Pay 3 life", a Defiler's granted "you may pay 2 life") carries **`pay_life`**, the amount, and **`life_short: true`** when the viewer can't pay it now (a life total below it, or a rule that stops them paying life), so the offer cannot be taken. Both are omitted when unset. A cast that announces it below that life total is refused. The life is paid with the rest of the total cost, and the legal-move enumerator adds it to the move's `cost.life`.
- **"As though it had flash if …"** (#5207, [ADR 0025](decisions/0025-alternative-costs.md)'s 2026-11-09 amendment, CR 601.3b–c): the clause is a timing permission, never an `alternative_costs` entry, so a flash cast may claim any alternative cost. A card whose own permission opens the window now (Bard's Company with a Human out) is simply castable; when the condition is on a choice and only the permission opens the window, the card's own `x_max` carries its ceiling (Silver Scrutiny's 3) and its `legal_targets` the narrower clause (Timely Ward: commanders only), and `cast_spell` refuses anything outside them. A condition on paying a cost ("if you pay {2} more", "if you behold a Dragon", Quantum Reduction's teamwork) is an `optional_costs` entry with **`opens_flash: true`** (additive): when the spell is castable now only because of it, a cast that does not announce it is refused with the sorcery-speed error. **#5363:** the claims that need it say so, additively and per viewer: **`opens_flash_required: true`** on the card means the printed cost is accepted right now only with an `opens_flash` cost announced, and the same field on `alternative_costs[i]` says it of that claim (Asinine Antics through Omniscience at instant speed). Such a claim is not `timing_closed` (nor `printed_cost_timing_closed`), since it can be taken; the cost picker pre-selects the `opens_flash` cost for it and says why. Both are omitted for every other card and moment. And when only the card's own permission opens the window for a claim of an alternative cost, that entry's `x_max` and `legal_targets` narrow to the permission's condition the way the card's own do (Timely Ward through Omniscience at instant speed: the free offer targets commanders only).
- **A cast that owes more than one tap cost** ([ADR 0073 amendment 2026-10-19](decisions/0073-optional-additional-costs-and-the-cast-gate.md), #4177, CR 701.67b, 702.51a, 702.126a): a spell cast for a waterbend cost (Hama, the Bloodbender's permission) that also has convoke or improvise, or a waterbend of its own, or a chosen optional waterbend, still ships ONE `tap_cost` and takes ONE `tap_ids` list. The `tap_cost.label` joins the costs ("Waterbend {3} + Convoke"), its `options` are the permanents any of them accepts and its `max` is the sum of their budgets, an affordance as before; the server shares the list between the costs, the waterbend's taps paying only its own {N} and a convoke or improvise tap any other part of the total (a tax, say). A list with a tap that pays for nothing under any of them is refused as `bad_request` with nothing tapped. No new field.
- **Untap convoke** (S8-31, #6479, Shadowmoor Draw Spell): "Each tapped creature that you untap while casting this spell pays for {1} or one mana of that creature's color. This counts as convoke." The spell ships the convoke `tap_cost` (`key: "convoke"`, `color_clause: true`) with `untaps: true`: `options.cards` are the caster's TAPPED creatures that can become untapped (none with a stun counter), and each one named in `tap_ids` is untapped, not tapped, with the spell on the stack. It counts as convoke for "creatures that convoked it". A `tap_ids` naming an untapped creature is refused as `bad_request`. Additive.
- **Splice** ([ADR 0202](decisions/0202-splice.md), CR 702.47): a castable hand card may carry **`splice_offers`**, per viewer and never public: `[{ card_id, name, label, mana_cost, target_mode?, legal_targets?, clauses? }]`, each a card in the viewer's hand that may be spliced onto it ("Splice onto Arcane {1}{R}"), with its text's target clause judged from the spell being cast. `cast_spell.splices`?: `["<uuid>", ...]` names the revealed cards, in the order their text happens; each one's `mana_cost` joins the total (the auto-tap preview takes the same `splices` query parameter, and `splice_payments` as that array JSON-encoded, so its plan leaves alone what the costs spend, #4159). A spliced text's targets ride `targets` with **`splice`**: the 1-based position of its card in `splices` (absent for the spell's own text), `slot` / `mode` indexing that text's own clauses. A card not in the hand, named twice, the spell itself, a spell without the quality, or a spliced text missing a required target is refused with `bad_request`. A stack item names the spliced cards in **`spliced`** and lists their targets in `targets`, each with `splice`. `splice` on any target that is not a `cast_spell`'s is refused. A splice cost that is not mana (#4055, ADR 0202's 2026-10-19 amendment) has an empty `mana_cost` and carries **`cost_label`** ("Sacrifice two Mountains") with the picker for its one component, in the additional cost's shapes: `sacrifice_label` / `sacrifice_options`, `exile_cost_n` / `exile_cost_label` / `exile_cost_options`, `tap_others_label` / `tap_others_options`, `return_label` / `return_options`, `chooses_opponent` / `opponent_options`; a card the viewer cannot pay is not offered. The payment rides **`cast_spell.splice_payments`**?: `[{ sacrifice_ids?, exile_ids?, tap_ids?, return_ids?, opponent? }, ...]`, entry k paying `splices[k]` (no longer than `splices`, and a card whose cost is mana alone needs none). An object named twice, by two splice cards or by one and the cast's own costs, a payment for a component the card's cost lacks, or an `opponent` who is not an opponent still in the game who can gain life is refused with `bad_request`. Nothing is recorded on the stack item.
- **Exert costs** ([ADR 0130](decisions/0130-exert.md) §4, CR 701.43a, CR 602.2b): `activated_abilities[i].exert` and `mana_abilities[i].exert` (omitempty) mark an "Exert this creature" / "Exert this land" component (Steward of Solidarity, Arena of Glory). Activating the row exerts its source: it won't untap during the activator's next untap step, and the log has an `exert` line. It is always payable while the source is on the battlefield, even after an earlier exert this turn (CR 701.43b), so it never sets `cant_activate`, and nothing is sent back for it. The auto-tapper never pays an exert mana row, so a seat whose only way to pay is an exert row activates it itself with `activate_mana_ability`. In `legal_moves`, a move whose cost exerts its source carries `cost.exert: true`. The client draws an "exert" chip on the row.
- **Tap-other-permanent costs** (#758 / #759 / #1421, [ADR 0071 addendum 2026-09-23](decisions/0071-designations-that-switch-abilities-on.md), [ADR 0073 amendment 2026-09-24](decisions/0073-optional-additional-costs-and-the-cast-gate.md)): "Tap N untapped permanents you control" is one cost component shared by ordinary activated abilities and mana abilities. `activated_abilities[i]` and `mana_abilities[i]` carry the same `tap_others_label` plus `tap_others_options` `LegalTargetsView` (`{ cards[], min, max, count_from_x? }`); for a fixed clause `min` and `max` are both the printed count, and `cards` are the UNTAPPED permanents the viewer controls that could pay right now. The answer rides back as `tap_ids` on the corresponding `activate_ability` or `activate_mana_ability` payload: exactly the required number of distinct permanents from `cards`. The client reuses the same picker with the verb "Tap". This is not the `{T}` symbol, so a creature that arrived this turn is a legal pick (CR 302.6), and paying it does not target, so a hexproof creature is too (CR 601.2h). The source is left off when the clause says "another", or when the same ability also prints `{T}` (CR 118.3 — one permanent cannot pay both components). An absent or short list means the cost cannot be paid and the engine refuses the activation. Ordinary activated abilities record the payment in `PaidCost.TappedOthers`; station reads the tapped creature's power from it as the ability resolves, or its last-known power if it has left the battlefield (CR 608.2h). Mana abilities resolve immediately as usual. **"Tap X untapped tokens you control: Add X mana"** (#5447, CR 605.3b, Hazel of the Rootbloom) is the same component on a mana ability with the count left to the activator: a mana ability announces no X, so `mana_abilities[i].tap_others_options` ships `min` 0 and `max` the number of `cards`, any number of them (none included) is a legal `tap_ids`, and the number sent is the X the output reads. Such a row publishes no `color_options`, because how many colours are picked is not known until the payment is named; each mana asks its `mana_pick`. The enumerator offers one move per count from one up (never the no-mana none), and the row is greyed with nothing to tap.
- **"Untap N tapped creatures you control" as an activation cost** (#5669, CR 701.26b, 614.17b, 122.1d, 118.11, 601.2h, Halo Fountain): the tap-other-permanents component turned over. `activated_abilities[i]` carries the same `tap_others_label` and `tap_others_options`, plus **`tap_others_untap: true`**: `cards` are then the TAPPED permanents the viewer controls that could be untapped to pay (one that can't become untapped is left off), `min` and `max` are the printed count, and the answer rides `tap_ids` on `activate_ability` as before. The client's picker uses the verb "Untap", and a row with too few options is greyed "nothing to untap". A permanent with a stun counter is a legal pick: the counter is removed in place of the untap and the cost is still paid. Not the `{Q}` symbol, so a creature that arrived this turn may be named (CR 302.6). When the ability also costs `{T}` and its source matches the clause, the source is one of the `cards` whatever its state, because the two halves are paid in either order; **`tap_others_frees_source: true`** says the source is tapped and naming it untaps it first, so the row is not "already tapped" and `tap_ids` must include the source. Activated abilities only; nothing is recorded on `PaidCost.TappedOthers`. **#6208, "Untap a tapped land AN OPPONENT CONTROLS"** (Benthic Explorers): the same clause with the owner turned over, and the first untap cost a MANA ability may print, so `mana_abilities[i]` carries `tap_others_label`, `tap_others_options` and **`tap_others_untap: true`** as well, answered by `activate_mana_ability`'s `tap_ids`. The `cards` are then the tapped permanents an OPPONENT controls that could be untapped to pay — untapping to pay does not target, so a hexproof one is on the list, and one that can't become untapped is left off — and the viewer's own permanents never are. No `tap_others_frees_source` on that form: the activator does not control the permanent, so the source is never an option. What the payment untapped is recorded on `PaidCost.UntappedOthers`, which is how Benthic Explorers' "one mana of any type that land could produce" reads the land (CR 106.7); such a row publishes no `color_options`, because the types are not known until the land is named, and each mana asks its `mana_pick`.

  **#1421: "Tap X".** On an ordinary activated ability, `count_from_x: true` means `min` and `max` are `0 / 0` because the printed clause has no fixed bounds. The picker requires at least one useful pick and allows as many of the offered permanents as the player chooses; the number picked is sent as both the length of `tap_ids` and `x_value`. The engine requires those values to agree, then locks X onto the stack item for the effect to read at resolution. A variable tap clause sets `demands_x: true` even though it adds no generic mana, so clients must read the flag rather than parse the mana cost. A cost may not combine this clause with `{X}` mana or a second CountFromX component, since one announced X cannot represent two independently chosen values. It is also refused on a mana ability: CR 605.3b has no X-announcement step there. Fixed clauses remain byte-for-byte unchanged.

- **Discard costs on a MANA ability** (#1213): `mana_abilities[i]` carries `discard_cost_n` / `discard_cost_label` / `discard_cost_options` with exactly the meanings `activated_abilities[i]` gives them (#660), and the answer rides back as `discard_ids` on `activate_mana_ability`. Skirge Familiar's "Discard a card: Add {B}" is the one printed card. It is the same component with a second owner, so one client picker serves both ability kinds. The discard goes through the engine's one discard path, so `EventDiscardCard` fires per card and madness sees it; the AUTO-TAPPER never plans such a source, because which card to pitch is a decision the planner does not make. **#1369:** `discard_cost_options` reaches the controller's frame alone; every other viewer, spectators included, gets the count and the label.
- **Colour options on a MANA ability** (#1443, [ADR 0040](decisions/0040-mana-pipeline.md) amendment 2026-09-24): `mana_abilities[i].color_options`?: `string[][]` is, for each slot of the ability's output that asks for a colour, the colours that pick would offer the controller if the ability were activated now — one list per PICKING slot, in output order. A painland's `{R|W}` ships `[["R","W"]]`; Birds of Paradise under a mono-green commander `[["G","W","U","B","R"]]` (identity first, #843); Command Tower only the identity's colours (CR 903.4f); Mystic Gate's `{W|U}{W|U}` two lists. It is the SAME list, from the same server function, that the `mana_pick` prompt's `color_options` would carry — so a client may draw these at the card and send the answer back as `activate_mana_ability`'s `color` / `colors`, and nothing is tapped until the player has chosen. Clients render in the order sent. Absent for an ability that picks nothing (a Forest, Sol Ring's `{C}{C}`) and for one that adds no mana (`adds_no_mana`). A slot counts as picking by its PRINTED width, so a Command Tower narrowed to one colour still ships a one-entry list. For a computed output (Exotic Orchard) the list is what the board supports now; if the activation's own cost changes it, a named colour it no longer offers falls back to the `mana_pick`. **#2558:** `mana_abilities[i].different_colors: true` marks an ability that adds "N mana of different colors" (Firemind Vessel, `produced` `"{W|U|B|R|G:2}"`): `color_options` carries one list per mana, and the answer must name N DIFFERENT colours — a repeat is refused with `that colour is not one this mana ability can add` before anything is paid. A client offers only answers whose colours all differ. Absent for every other ability.
- **Trigger mana on a MANA ability** (#4770, [ADR 0074](decisions/0074-triggered-mana-abilities.md) amendment of 2026-10-30, owner decision 2): `mana_abilities[i].trigger_adds`?: `string` is the mana that tapping the permanent for this ability now would ALSO add through triggered mana abilities (CR 605.1b), in `produced`'s grammar: `"{B}"` on a Swamp under Crypt Ghast, `"{G}"` on a Forest under Mirari's Wake or Zendikar Resurgent, `"{B}{B}"` on a Swamp under both Crypt Ghast and Mirari's Wake, `"{W|U|B|R|G}"` on a land under Fertile Ground. `produced` stays what CR 106.7 says the ability "could produce", which never includes it. The auto-tap planner's own judge answers it, priced through the CR 106.12b window as the planner prices it (a tap-keyed doubler such as Mana Reflection doubles the land's mana, not the trigger's), so it is the mana auto-pay counts. Absent when no trigger would fire, for an ability whose cost has no `{T}` (only a tap for mana fires one), and when the extra mana depends on the colour picked (Mirari's Wake on a dual land) or the ability's picks are past the planner's 36-combination cap. It is stamped on every permanent's rows, an opponent's Mana Flare included, whether or not the row can be activated right now: `tapped`, `condition_unmet` and the rest say that. It describes the board as it is: a trigger that enters later in the turn shows in the next view. The heuristic bot's turn plan reads it behind `PlanTriggerMana` ([bot.md](bot/the-mana-model.md)); the client does not render it.
- **Computed mana on a MANA ability** (#7249): `mana_abilities[i].produces_now`?: `string` is, for a row whose output is computed and so carries no `produced` (Gaea's Cradle, Cabal Coffers, the Tron lands), the mana activating it now would add, in `produced`'s grammar: `"{C}{C}{C}"` on an Urza's Tower beside an Urza's Mine and an Urza's Power-Plant, `"{C}"` without them. It comes from the reader the activation and auto-pay use, asked with the largest payment the row could make (CR 106.7's reading). On a permanent it is stamped on every row whose output is computed; on a library search's option (`pending_choices[].options[]`) it is what the row would add once the card entered under the searcher's control, sent only for a row the catalog declares reads the board alone (`ProducedReadsBoard`) or one that asks other permanents what they could produce (Reflecting Pool, Cactus Preserve; #7612), so a row that reads its source's power or counters is not guessed at off the battlefield. A land in its owner's hand carries the same answer, what the row would add once the land was played (Urza's Mine beside an Urza's Tower and an Urza's Power-Plant: `"{C}{C}"`; judged84), without `condition_unmet`; another seat's view strips the hand. Absent for a fixed output (`produced` says it) and for a row that adds nothing now (`adds_no_mana`). A search's option also carries `condition_unmet` on a row whose activation condition fails now, the card itself not counted (Shrine of the Forsaken Gods below seven lands; #7612). It describes the board as it is now. The heuristic bot reads it behind `ReadComputedMana` ([bot.md](bot.md)); the client does not render it.
- **Exile-a-card costs on a MANA ability** (#1283, [ADR 0011](decisions/0011-mana-pool-and-auto-tapper.md) amendment 2026-09-23): `mana_abilities[i]` carries `exile_cost_n` / `exile_cost_label` / `exile_cost_options` — the discard triple's shape under its own names — and the answer rides back as `exile_ids` on `activate_mana_ability`: exactly `exile_cost_n` distinct cards from the options, none of them also named in `discard_ids`. Cadaverous Bloom's "Exile a card from your hand: Add {B}{B} or {G}{G}" is the printed card. It is NOT a discard: the card goes to exile through the ordinary zone change, no discard event fires and madness does not see it, which is why it has its own fields. Like the discard, the AUTO-TAPPER never plans such a source. Not to be confused with `exile_self` (#1228), which exiles the SOURCE and sends nothing. **#1297:** the options come with `exile_cost_zone` — `"hand"` or `"graveyard"`, the pile they are in — so the client resolves them out of the right zone; a clause that names no pile is the hand, and every mana ability that prints the component today is one. **#1369:** a HAND list is read out of the controller's hand, so it reaches the controller's frame alone; every other viewer, spectators included, gets `exile_cost_n`, `exile_cost_label` and `exile_cost_zone` and no list. A graveyard list (`exile_cost_zone: "graveyard"`) is read off a public pile and goes to every viewer.
- **"Discard X cards" on an ACTIVATED ability** (#2527, [ADR 0113](decisions/0113-small-seams-for-the-s58-deck-requests.md)'s 2026-10-07 amendment): `discard_cost_count_from_x: true` beside `discard_cost_label` ("X cards") and `discard_cost_options` marks a discard cost whose count is the X the activator announces — Gix, Yawgmoth Praetor. `discard_cost_n` is absent (there is no fixed count) and `demands_x` is set. The picks ride back as `discard_ids` and their number IS `x_value`: the engine refuses an activation whose `discard_ids` length differs from `x_value`, whose cards are not distinct cards in the activator's own hand, or whose X is negative, with nothing paid. Zero cards at X=0 is a legal payment. The client always opens its picker (any number of the offered cards, none included) and skips the X stepper. `discard_cost_count_from_x` is public; `discard_cost_options` is the controller's hand and reaches the controller's frame alone, like every other hand-sourced list.
- **"Exile a creature you control" as a SPELL's additional cost** (#3402, CR 601.2b / 601.2h, Soul Exchange): a hand card's `additional_cost` carries `exile_permanent_label` (the clause as printed) and `exile_permanent_options`, a `LegalTargetsView` with `min` / `max` the clause's count and the permanents that could pay it in payment order (the activation's own walk; a hexproof creature is on it, a tapped one too). Present-and-empty means the cost cannot be paid and the spell is not castable. The picks ride `cast_spell` as `exile_permanent_ids` (the name an activation already uses), are refused on a spell with no such cost, and are exiled with the spell on the stack. The auto-tap preview (`GET /games/:id/auto-tap-preview`) takes `exile_permanent_ids` too, so the exiled creature is not tapped for mana. The legal-move enumerator's cast move carries `exile_permanent_ids` and says "exiling X" in its label.
- **"Return a permanent you control to its owner's hand" as a SPELL's additional cost** (#5247, CR 601.2b / 601.2h / 118.3 / 400.3, Fear of Isolation): a hand card's `additional_cost` carries `return_label` (the clause without the verb) and `return_options`, the activated ability's fields of the same names: a `LegalTargetsView` with `min` / `max` the clause's count and the permanents that could pay it in payment order (the activation's own walk; a hexproof or tapped permanent is on it). Fewer cards than `min` means the cost cannot be paid and the spell is not castable. The picks ride `cast_spell` as `return_ids` (the name an activation already uses), are refused on a spell with no such cost, and are returned with the spell on the stack, each to its owner's hand; a commander's owner is asked CR 903.9b before anything is paid. The auto-tap preview takes `return_ids` too: a land named there may still tap for mana first (CR 601.2g), a Treasure may not be sacrificed for it. The legal-move enumerator's cast move carries `return_ids` and says "returning X" in its label.
- **"Return a permanent you control to its owner's hand" as a KICKER** (#5358, CR 702.33a / 601.2b / 601.2h / 118.3, Chocobo Kick's "Kicker—Return a land you control to its owner's hand"): additive. An `optional_costs[i]` entry keyed `kicker` with no `mana_cost` carries the same `return_label` / `return_options` pair, off the same walk: `min` / `max` the clause's count and the permanents that could pay it in payment order. Fewer cards than `min` means the offer cannot be taken right now; the spell can still be cast unkicked. Taking it (`optional_costs: [i]`), the caster names the permanent on `cast_spell`'s `return_ids`, validated, paid, previewed and enumerated exactly as the mandatory form's (a land tapped for this spell's mana may still pay it, CR 601.2g); unkicked, a `return_ids` is refused. A card carries at most one return-to-hand component across its additional and optional costs, so the one list is never ambiguous.
- **X fixed by a non-mana cost, or read by a target** (#6122, CR 107.3a/b, 601.2b-c, 702.34a). Three additive shapes:
  - **"Return X <permanents> you control to their owner's hand" as a SPELL's additional cost** (Infernal Harvest's "return X Swamps you control"): `additional_cost.return_options` carries `count_from_x: true`, `min: 0` and `max` set to every option. Any number of the options may be named on `cast_spell.return_ids`, none included, and that number is the cast's `x_value`; the server refuses any other count. The client opens the return picker with no fixed count and sends the number picked as X, the way "sacrifice X" works. The enumerator offers X from the floor up to 2, returning the first X permanents in payment order.
  - **"Flashback—<mana>, Exile X cards from your graveyard"** (Summons of Saruman): the offer's `pay_options` carries `count_from_x: true`, `min: 0` and `max` set to every option. The cards named on `alt_cost_ids` are the spell's X, sent as `x_value`, so the X prompt is skipped. It is an alternative cost that includes X, so X is not locked at 0 (CR 107.3b). X = 0 exiles nothing. The enumerator offers X from the floor up to 3, exiling the cheapest cards.
  - **"Target creature with power X"** (Ent-Draught Basin's "{X}, {T}:"): a target clause's `LegalTargetsView` carries `power_equals_x: true` with `powers`. The client narrows the superset by an exact match with the announced X, as for `mana_value_equals_x`. The engine checks it at announce and again at resolution (CR 608.2b).
- **"Tap an untapped Vampire you control" as a SPELL's additional cost** (#3868, CR 601.2h / 118.3 / 302.6, New Blood): a hand card's `additional_cost` (or one of its `branches`, Disruption Protocol) carries `tap_others_label` (the clause without the verb) and `tap_others_options`, a `LegalTargetsView` with `min` / `max` the clause's count and the untapped permanents that could pay it in payment order (the activation's own walk; a hexproof creature is on it, and so is one that arrived this turn, since the cost is not {T}). Fewer cards than `min` means the cost cannot be paid and the spell is not castable. The picks ride `cast_spell` as `teamwork_ids` (the list escalate's taps use), are tapped with the spell on the stack, and are recorded on the payment. The auto-tap preview already takes `teamwork_ids`, so a tapped permanent is not also tapped for mana. The legal-move enumerator's cast move carries `teamwork_ids` and says "tapping X" in its label. **"Tap any number of untapped creatures you control"** (#3961, CR 601.2b / 601.2f, Burn at the Stake, Explosive Singularity) ships the same two fields with `min` 0 and `max` the number of cards: any number of them, none included, is a legal payment, so the cost never makes the spell uncastable. Their count is what the spell reads: the damage at resolution, or a per-creature discount at CR 601.2f, which the auto-tap preview prices from the `teamwork_ids` it is sent. The enumerator offers one cast per count (none, one to three, and every option), each priced on its own.
- **"Exile any number of blue cards from your hand" as a SPELL's additional cost** (#3175, CR 601.2b / 601.2f / 601.2h, March of Swirling Mist): a hand card's `additional_cost` carries `exile_from_hand_label` (the clause as printed) and `exile_from_hand_options`, a `LegalTargetsView` with `min` 0, `max` the number of options and the caster's hand cards that could pay it. None is always a legal payment, so the cost never makes the spell uncastable. The picks ride `cast_spell` as `exile_from_hand_ids` (distinct cards in the caster's own hand matching the clause, not also named to a discard or a pitch), are refused on a spell with no such cost, and are exiled with the spell on the stack. Their number is the card's per-card discount ("{2} less for each card exiled this way"), so the auto-tap preview (`GET /games/:id/auto-tap-preview`) takes `exile_from_hand_ids` too. The options are read out of the owner's hand and reach the owner's frame alone; a viewer shown the card gets the label without them. The legal-move enumerator's cast move carries `exile_from_hand_ids` and names the cards in its label.
- **A pitch bound to X** (#3175, CR 107.3a / 107.3b, Shining Shoal's "exile a white card with mana value X from your hand rather than pay this spell's mana cost"): the offer in `alternative_costs` has `x_locked_at_zero: false` (an alternative cost that includes X leaves X open) and its `pay_options` carry `mana_value_equals_x: true` with each card's `mana_values`. The client does not ask for X: it sends the pitched card's mana value as `x_value`, and the engine refuses any other, with nothing paid. A card with {X} in its own cost counts it as 0 in hand.
- **"Discard X cards" as a spell's additional cost** (#6145, CR 601.2f / 107.3a, Channeled Force): a hand card's `additional_cost` carries `discard_x: true` and `demands_x: true` with no `discard_cards`: the count is the `x_value` the cast announces, and `discard_ids` must name exactly that many cards from the caster's hand (the spell itself excluded). `discard_x_max` is the largest X the hand pays, absent at 0; a narrowed clause ("discard X land cards", "discard X creature cards") lists the cards that may pay it on `discard_options`. The client opens its X prompt capped there, then the discard picker for exactly X. The enumerator's move names exactly X cards (X of 1 or 2) and never carries an open X `value`.
- **"Exile six cards from your graveyard" as a SPELL's additional cost** (#3536, CR 601.2b / 601.2h / 118.3, [ADR 0189](decisions/0189-the-rest-of-face-down-and-manifest-dread.md) §2, Abhorrent Oculus): a hand card's `additional_cost` carries `exile_cost_n` (the count), `exile_cost_label` (the clause as printed, without the verb), `exile_cost_options` (every card in the caster's graveyard that could pay it, in pile order, the spell itself excluded) and `exile_cost_zone` (`"graveyard"`) — the four fields an activated ability's exile cost ships, off the same engine walk. Fewer options than `exile_cost_n` means the cost cannot be paid and the spell is not castable; the graveyard is public, so the list reaches every viewer. The picks ride `cast_spell` as `exile_ids` (the name an activation already uses): exactly `exile_cost_n` distinct cards from the options, none of them also named in `discard_ids`, `alt_cost_ids` or `delve_ids`; an `exile_ids` on a spell with no such cost is refused. The cards are exiled with the spell on the stack (a countered spell does not give them back), and the cost is charged under every alternative cost and every "without paying its mana cost". The auto-tap preview ignores `exile_ids` on a cast (a graveyard card is no mana source). The legal-move enumerator's cast move carries `exile_ids` and names the cards in its label ("exiling X, Y, …"). **#1948 (ADR 0189 amendment 2026-10-16):** "exile X cards from your graveyard" (Skeletal Scrying, Harvest Pyre, Chill Haunting, Haunting Misery) ships `exile_cost_x: true` and `demands_x: true` with no `exile_cost_n`: the count is the `x_value` the cast announces (one X for the whole spell, the mana cost's {X} included), and `exile_ids` must name exactly that many. `exile_cost_x_max` is the largest X the graveyard pays (the number of options), absent at 0; a larger `x_value` is refused. The client opens its X prompt capped there, then the graveyard picker for exactly X. The enumerator's move names exactly X cards and never carries an open X `value`. An either/or branch (`additional_cost.branches[i]`) may carry a fixed `exile_cost_n` too (Soaring Stoneglider's "exile two cards from your graveyard or pay {1}{W}"); its `payable` is false with fewer options than the count.
- **"Exile five ... cards you own ... from outside the game" as a SPELL's additional cost** (S82 GAP12, #6479, CR 400.11, 601.2h, 607.2q; Greatest Show in the Multiverse): the same fields with `exile_cost_zone: "outside"`. `exile_cost_options` are cards in the caster's own `sideboard` (the outside-the-game container: a seated sideboard, or cards named with `outside_cost_name`), and reach the caster alone; a viewer shown the card gets the clause without them. `exile_cost_same_artist` and `exile_cost_distinct_names` are the clause's set rule ("with the same artist and different names"): one illustrator credited on every card picked (a credit "A & B" credits both) and no two names alike. The server refuses a set that breaks it, and the spell is uncastable (`payable` false, a `cant_cast` reason) while no such set is outside the game (CR 118.3). `exile_cost_can_name` is true when the seat may name the cards from the card database (`outside_cost_name`). The cards move from `sideboard` to exile as the spell is cast and are linked to the permanent it becomes.
- **"Reveal X black cards from your hand" on an ACTIVATED ability** (#2598, [ADR 0020](decisions/0020-activated-abilities.md)'s 2026-10-08 amendment, Decisions 58–60): `activated_abilities[i].reveal_cost_label` ("X black cards") and `reveal_cost_options` mark a reveal cost, with `reveal_cost_count_from_x: true` when the count is the X the activator announces (the whole Martyr cycle) and `reveal_cost_n` the printed count otherwise; `demands_x` is set beside the X form. The picks ride back as `activate_ability.reveal_ids` and, for the X form, their number IS `x_value`: the engine refuses an activation whose `reveal_ids` length differs from the count (or from `x_value`), whose cards are not distinct cards in the activator's own hand matching the clause's colour, or that sends `reveal_ids` to an ability with no reveal cost, with nothing paid or revealed. Zero cards at X=0 is a legal payment. Revealing moves nothing (CR 701.20b): the cards stay in the hand, every seat learns them (`reveal` events, the same `reveals` window a cast's reveal uses), and no other component's pick is excluded from them. The client reuses its discard picker with the verb "Reveal", asked first, and skips the X stepper. `reveal_cost_label`, `reveal_cost_n` and `reveal_cost_count_from_x` are public; `reveal_cost_options` is the controller's hand and reaches the controller's frame alone.
- **"Discard a card with mana value X" on an ACTIVATED ability** (#2190, [ADR 0113](decisions/0113-small-seams-for-the-s58-deck-requests.md)'s second 2026-10-07 amendment): `discard_cost_mana_value_x: true` beside `discard_cost_n: 1`, `discard_cost_label` and `discard_cost_options` marks a discard cost whose card's mana value is the announced X — Kozilek, the Great Distortion. `demands_x` is set but the client does not ask for X: the card picked IS the announcement, so it sends that card's mana value as `x_value` (the engine refuses any other, and a card whose cost it cannot read, with nothing paid) and narrows the ability's target clause by it (`mana_value_equals_x`, with `mana_values` counting {X} on a spell on the stack as the value chosen for it). `discard_cost_mana_value_x` is public; `discard_cost_options` is the controller's hand and reaches the controller's frame alone.
- **"Discard N cards with different names" on an ACTIVATED ability** (#4896, [ADR 0020](decisions/0020-activated-abilities.md)'s 2026-11-05 amendment, CR 201.2a / 201.2b / 709.4): `discard_cost_different_names: true` (omitempty) beside `discard_cost_n`, `discard_cost_label` and `discard_cost_options` marks a fixed-count discard whose cards may not share a name — Ormos, Archive Keeper's "Discard three cards with different names". `discard_cost_options` lists every card that could be one of the set; a card with no name never is. The engine refuses a `discard_ids` set in which two cards share a name, with nothing paid, and both halves of a split card count ("Fire // Ice" and "Fire" share one). The client opens its picker even when the options number exactly `discard_cost_n`, greys a card whose name is already picked, holds the confirm until the picks' names differ, and says the hand is short when it holds fewer than N names. The flag is public (it is the printed rule); the options reach the controller's frame alone.
- **Library costs and random discards on an ACTIVATED ability** ([ADR 0109](decisions/0109-rule-gates-land-types-mana-and-cost-components.md) §7 and owner decision 3, #1902): three components, paid at announce with the rest of the cost. `top_cost_n` (the count; present marks the component), `top_cost_label` (the clause as printed, without the verb) and `top_cost_options` (every card in the viewer's own hand but the source, in hand order) describe "Put a card from your hand on top of your library"; the answer rides back as `top_ids`, and the client skips its picker when the options number exactly `top_cost_n`. The card goes to the top of its owner's library, its owner still knows it, and it is not a discard. `library_exile_cost_n` is "Exile the top N cards of your library": nothing to pick, nothing sent, and a library of fewer than N cards refuses the activation with `not enough cards in your library to pay that cost`. `discard_cost_random: true` beside `discard_cost_n` and `discard_cost_label` is "Discard N cards at random": nothing to pick, no `discard_cost_options`, no `discard_ids` (one is refused), and a hand that can't supply N cards after the rest of the cost refuses with `not enough cards in your hand to discard at random`. The engine draws the cards (CR 701.9b), and the library exile and the random discard are paid after every other cost (CR 601.2h); the client confirms either one before sending. A commander put on top of its library is asked CR 903.9b first (#1397); a commander exiled off the top or discarded at random is paid like any other card and then offered the command zone by the CR 903.9a state-based action (ADR 0115). **Privacy:** `top_cost_options` is read out of the controller's hand and reaches the controller's frame alone; every other viewer gets the count and the label.
- **"Mill N cards" as a cost** (#3845, CR 701.17a / 701.17b, [ADR 0020](decisions/0020-activated-abilities.md)'s 2026-10-15 amendment, Decisions 65-66): `activated_abilities[i].mill_cost` carries the count (omitted at zero) — The Warring Triad's "{T}, Mill a card", Millikin's. `mana_abilities[i].mill_cost` is gone (#4175): an ability whose cost mills is not a mana ability (CR 605.1a), so no mana row carries one; a client that still reads it sees it absent. There is nothing to answer: it rides no params field. A library of fewer than N cards can't pay it, so the row's `cant_activate` carries the engine's refusal ("Not enough cards in your library to mill (have 1, need 2)") and the legal-move list has no move for it. Library sizes are public, so the field and the refusal are the same for every viewer.
- **Exile-N-cards costs on an ACTIVATED ability** (#1297, [ADR 0020](decisions/0020-activated-abilities.md) and [ADR 0073](decisions/0073-optional-additional-costs-and-the-cast-gate.md) amendments 2026-09-23): `activated_abilities[i]` (and `zone_abilities[i]`) carry the same four fields a mana ability's exile cost does — `exile_cost_n` (the count; present marks the component), `exile_cost_label` (the clause as printed, without the verb: `"two cards"`, `"a creature card"`), `exile_cost_options` (the matching cards in the viewer's OWN hand or graveyard that could pay right now, in pile order, the source excluded; absent when nothing can pay) and `exile_cost_zone` (`"hand"` or `"graveyard"`; `"exile"` is the processing form below). The answer rides back as `exile_ids` on `activate_ability`. The cards are exiled at ANNOUNCE (CR 602.2b), with the rest of the cost and before the ability is on the stack, through the ordinary zone change with the cost-cannot-pause bit — so a commander exiled this way is exiled and then offered the command zone by the CR 903.9a state-based action (ADR 0115), no `EventDiscardCard` fires and madness does not see it. A graveyard card is not a hand payment, a hand card is not a graveyard payment, and a card that fails the clause's predicate (Tome Shredder's "an instant or sorcery card") is refused with nothing paid. The server records the exiled cards on the stack item's paid-cost record (`PaidCost.Exiled`, not on the wire), which is how an effect reads "the card exiled this way" (Holistic Wisdom). The client reuses the discard picker with the verb changed and the pile named, and skips it when the options number exactly `exile_cost_n`. **#1369:** when `exile_cost_zone` is `"hand"` the options reach the controller's frame alone — every other viewer, spectators included, gets the count, the label and the zone and no list, because the list's length and IDs are facts about a hidden hand. A graveyard list is read off a public pile and goes to every viewer ([ADR 0066](decisions/0066-granted-cast-and-play-permissions.md)'s 2026-09-23 amendment). **"Put a card an opponent owns from exile into that player's graveyard"** (#5457, Void Attendant) is the same component with `exile_cost_zone: "exile"`: `exile_cost_options` are cards in the shared `exile` zone that an opponent of the viewer owns, the picks ride `exile_ids`, and each goes to its owner's graveyard instead of being exiled. A face-down option stands for its group (same owner, same exiled-with link): the server moves one card of the group, drawn at random. The client's picker reads the options out of `exile` and its button says "Put into graveyard". **"Exile a spell you control"** (#5655, Synthesis Pod) is the same component with `exile_cost_zone: "stack"`: `exile_cost_options` are the spells on the shared `stack` that the viewer controls (a copy of a spell included, an ability never), the pick rides `exile_ids`, and the spell is exiled at announce without resolving and without being countered. The server keeps the spell as it last existed on the stack, so the effect reads its mana value with the announced X counted. The client's picker reads the options out of `stack`.
- **Set rule on a sacrifice cost** (#2526, [ADR 0020](decisions/0020-activated-abilities.md) amendment 2026-10-07): "Sacrifice a Swamp and a Forest" (Jarad, Golgari Lich Lord) — a sacrifice clause whose parts are different kinds of permanent. Its `sacrifice_options` carry one extra field, `each_of`: `[{ label, cards[] }]`, one entry per printed part, each listing the candidates (from `cards`) that could fill it. `cards` is the union and `min` / `max` are the entry count (`2 / 2`), so a client that ignores `each_of` still sees an ordinary sacrifice of two. The answer is the usual `sacrifice_ids`, and must name exactly one permanent per entry, all distinct, each passing its entry — two Swamps are refused with nothing paid; a Swamp Forest can fill either entry but not both. `SacrificeCostModal` holds confirm until the picks fill every part. Absent on every clause without a set rule.
- **Difference rule on a sacrifice cost** (#3940, [ADR 0020](decisions/0020-activated-abilities.md) amendment 2026-10-16): "Sacrifice three artifact tokens with different names" (Transmutation Font). The `sacrifice_options` carry `different: { label, keys: { "<card id>": "<key>" } }`, the target clause's own set-rule shape: the rule's words ("each have a different name") and every option's key, its lower-cased name. No two picks may share a key. Every listed option has a key: a permanent with no name can't pay (CR 201.2b) and is not listed. `min` / `max` are the count (`3 / 3`). The answer is the usual `sacrifice_ids`; a payment with two Clues is refused with `illegal target` and nothing paid. `SacrificeCostModal` greys an option whose key is already picked, and "Choose for me" takes the first option of each key, which is the payment the enumerator offers. Absent on every clause without the rule.
- **Exile-a-permanent costs** (#1600, [ADR 0020](decisions/0020-activated-abilities.md) amendment 2026-10-03): "Exile a creature you control" — The Soul Stone's harness ("{6}{B}, {T}, Exile a creature you control"), Altar of Bhaal, City of Shadows, and on a MANA ability Food Chain ("Exile a creature you control: Add X mana …"). `activated_abilities[i]` (and `mana_abilities[i]`) carry `exile_permanent_label` (the clause as printed, without the verb) and `exile_permanent_options`, a `LegalTargetsView` `{ cards[], min, max }` shaped exactly like `return_options`: `min` and `max` are the clause's count (1 on every printed card) and `cards` are the permanents the viewer controls that could pay right now, in the payment order `sacrifice_options` uses. The answer rides back as `exile_permanent_ids` on `activate_ability` or `activate_mana_ability`: exactly `max` distinct permanents from `cards`, none of them also sacrificed or returned by the same payment. An absent or short list means the cost cannot be paid (CR 118.3) and the engine refuses the activation. It is NOT `exile_ids`, which names CARDS in a hand or a graveyard, and it does not target, so a hexproof creature you control is on the list. The permanents are exiled at announce, through the ordinary zone change with the cost-cannot-pause bit: leaves-the-battlefield triggers see them, dies and sacrifice triggers do not, and on a mana ability those triggers reach the stack after the mana is in the pool (CR 605.3a). A commander named to the cost is asked about the command zone BEFORE anything is paid (#1397); the cost is paid either way. The AUTO-TAPPER never plans a mana ability with this component. The exiled permanents are recorded on the paid-cost record (`PaidCost.Exiled`, not on the wire), which is how Food Chain reads "the exiled creature's mana value" — as it last existed on the battlefield.
- **"Exile one or more other artifacts you control with total mana value X" on an ACTIVATED ability** (#5401, Fabrication Foundry): `exile_permanent_total_mana_value_x: true` beside `exile_permanent_label` and `exile_permanent_options` (an open count: `min` 1, `max` 0) marks an exile-a-permanent cost whose permanents' total mana value is the announced X. The cost has no {X} symbol; X is announced with the activation (CR 601.2b via CR 602.2b) and bounds the target (`mana_value_at_most_x`). `demands_x` is set but the client does not ask for X: the permanents picked ARE the announcement, so it sends their total mana value as `x_value` and narrows the target clause by it. The engine refuses, with nothing paid, an `x_value` the picks do not add up to (CR 601.2h): with no set of artifacts totalling X the ability cannot be activated for that X. A permanent's {X} counts as zero (CR 202.3e). Public. Additive: no new `activate_ability` field; the picks ride `exile_permanent_ids` and X rides `x_value`.
  - **Craft** (#2124, [ADR 0137](decisions/0137-craft.md), CR 702.167b): on a craft ability ("Craft with artifact {3}{W}{W}") the same `exile_permanent_options` may also list CARDS in the viewer's own graveyard, after the permanents — a material named without the word "card" may be either, and one payment may mix them. `min` / `max` are the clause's count ("Craft with two creatures" is 2). A client resolves the ids against the battlefield AND the viewer's graveyard; `exile_permanent_ids` carries both kinds back. No new field: a craft ability is otherwise an ordinary activated ability whose cost also exiles its source.
  - **Craft variants** (#2709, [ADR 0137](decisions/0137-craft.md)'s 2026-10-10 amendment): "Craft with one or more creatures" ships `min` N with `max` 0 — any number from N up, the list's length being the announcement. A graveyard-only clause ("four or more red instant and/or sorcery cards") lists only cards in the viewer's graveyard. Two set rules ride the same view: "a Dinosaur, a Merfolk, a Pirate, and a Vampire" is `each_of` (one group per part, the sacrifice set rule's shape, #2526), and "two that share a card type" is the new `shares: { label, keys: { "<card id>": ["artifact", "creature", …] } }`, every candidate's card types, listing only types enough candidates have to pay the count. The picks must all have one key in common; a candidate with no listed key is part of no payment. The engine refuses a payment that breaks either rule with `illegal target`.
- **Unattach-an-Equipment costs** (#4799, [ADR 0020](decisions/0020-activated-abilities.md) amendment 2026-11-02): "Unattach an Equipment from Captain America" (Captain America, First Avenger). `activated_abilities[i]` carries `unattach_label` ("an Equipment from <the source's name>") and `unattach_options`, a `LegalTargetsView` `{ cards[], min, max }` shaped like `return_options`: `min` and `max` are the cost's count (1), and `cards` are the Equipment attached to that permanent right now, whoever controls them. The answer rides back as `unattach_ids` on `activate_ability`: exactly `max` distinct Equipment from `cards`. An empty list means the cost cannot be paid (CR 118.3), and the engine refuses the activation. Paying does not target, and the Equipment stays on the battlefield attached to nothing (CR 701.3d). When the ability's divided clause reads its amount from the pick ("damage equal to that Equipment's mana value divided as you choose"), that clause's `divide` carries `by_unattach`: `{ "<equipment id>": amount }` for every entry in `unattach_options`. The division is then `by_unattach[the picked Equipment]`, and `total` is ignored; send `unattach_ids` with the `distribution`, since the server sizes the division from it.
- **Blight costs on an ability** (#4684, [ADR 0020](decisions/0020-activated-abilities.md) amendment 2026-11-03): "Blight N" inside an activation cost (Gristle Glutton's "{T}, Blight 1:", Evershrike's Gift from the graveyard). `activated_abilities[i]` (and `zone_abilities[i]`) carries `blight`, the N, and `blight_options`, a `LegalTargetsView` `{ cards[], min: 1, max: 1 }`: the creatures the activator controls that could take the -1/-1 counters right now, the source included, in the shape a cast's `additional_cost.blight_options` ships. The answer rides back as `blight_ids` on `activate_ability`: exactly one id from `cards`. An empty list means the cost cannot be paid (CR 701.68b), and the engine refuses the activation. Naming the creature does not target it. A legal move's `cost.blight` (`{ card_id, counter: "-1/-1", n }`) names the same creature and N for a policy.
- **Collect evidence** (#5193, CR 701.59, [ADR 0020](decisions/0020-activated-abilities.md) amendment 2026-11-06): "Collect evidence N" — exile any number of cards from your graveyard with total mana value N or greater. On an ability's cost (Forensic Researcher's "{T}, Collect evidence 3:") `activated_abilities[i]` carries the any-number exile fields (`exile_cost_any_number`, `exile_cost_label`, `exile_cost_options`, `exile_cost_zone: "graveyard"`) and `exile_cost_mana_value_min`, the N: the picks, on `activate_ability.exile_ids`, are enough once their mana values add up to N, and `cant_activate` is set when the whole graveyard is short. As an optional additional cost ("you may collect evidence 6") `optional_costs[i]` carries `collect_evidence` (the N) and `evidence_options`, a `LegalTargetsView` `{ cards[], min: 1, max }` over the viewer's graveyard, present-and-empty when it is short (CR 701.59b); taking the offer names the cards on `cast_spell.exile_ids`. The server refuses a set that falls short. Additive.
- **Squad with a cost that is not only mana** (#6084, CR 702.157a): an `optional_costs` entry keyed `squad` is paid by naming its index once per payment, like a multikicker, and each payment pays its card-shaped half again. "Squad—{1}, Discard a card" (Thrill-Kill Disciple) carries `discard_cards` (what one payment discards); paying it k times names k times that many hand cards on `cast_spell.discard_ids`, and `max_times` is capped at the payments the viewer's hand covers. "Squad—Exile four cards from your graveyard" (Ruthless Radrat) carries `exile_cost_n` (what one payment exiles), `exile_cost_label` and `exile_cost_options`, the viewer's graveyard cards that could pay it, the walk the server validates against; paying it k times names exactly k × `exile_cost_n` of them on `cast_spell.exile_ids`, and `max_times` is capped at the payments the options cover. Fewer options than `exile_cost_n` means the offer cannot be taken now. A cast that names the wrong number of cards for its payments is refused. The legal-move enumerator names the cards the same way. Additive.
- **Escape with a card-type floor** (#6084, CR 702.138a, Nethergoyf): "Escape—{2}{B}, Exile any number of other cards from your graveyard with four or more card types among them." The graveyard card's `alternative_costs[i]` (key `escape`) carries `card_types_at_least` (the N) and `pay_card_types`, a map from each `pay_options` card's instance ID to its card types as the engine counts them (printed, a modal double-faced card's front face). `pay_options` is a `LegalTargetsView` `{ cards[], min: 1, max }` over the viewer's other graveyard cards, the spell excluded; the picks ride `cast_spell.alt_cost_ids` and are enough once the distinct card types among them number N or more. An offer whose options can't reach N is not stamped, and the server refuses a set that falls short. Additive.
- **An optional graveyard exile linked to the permanent** (#6092, CR 601.2b / 607.2q, Redemptor Dreadnought's "As an additional cost to cast this spell, you may exile a creature card from your graveyard"): an `optional_costs` entry keyed `exile-from-graveyard` carries the squad exile's fields: `exile_cost_n` (how many cards it exiles, 1), `exile_cost_label` and `exile_cost_options`, the viewer's graveyard cards that could pay it. `max_times` is 1. Taking the offer names exactly `exile_cost_n` of the options on `cast_spell.exile_ids`; declining it names none. Fewer options than `exile_cost_n` means the offer cannot be taken now. The exiled card is linked to the spell and then to the permanent it becomes, so the permanent's abilities read it as "exiled with" it. No new field. Additive.
- **Collect evidence X sized by the targets** (#5240, CR 701.59a / 601.2c / 601.2f, [ADR 0021](decisions/0021-additional-costs.md) amendment 2026-11-06, Urgent Necropsy): a hand card's `additional_cost` carries `exile_cost_from_targets: true` with `exile_cost_label` (the clause, with its "X"), `exile_cost_options` (the viewer's graveyard cards, in pile order), `exile_cost_zone: "graveyard"` and `exile_cost_target_mana_values`, each permanent's mana value as the engine reads it (a face-down one is 0), keyed by instance id. X is the sum over the distinct permanents named in `cast_spell.targets`; the cards on `exile_ids` must total X or more, none at X = 0, and the server refuses a set that falls short. The client asks for them after the targets. The legal-move enumerator's cast moves name a payment that reaches each target set's X, and offer no set the graveyard cannot pay. Additive.
- **Private prompt text** ([ADR 0133](decisions/0133-opening-hand-actions.md)): a `pending_choices[i]` with `private_text: true` asks a question that names a card in the chooser's hidden hand — an opening-hand action ("Begin the game with Leyline of Sanctity on the battlefield?", a `confirm`). The chooser gets `source`, `reason`, `accept_label` and `decline_label`; every other viewer (spectators and admins included) gets the prompt, its `kind` and its `chooser`, with `reason` replaced by a neutral line and no `source` or labels. The table sees who the game is waiting on and not which card. Miracle's "you may reveal this card as you draw it" (a `trigger_prompt`, CR 702.94a, #7776) is one too: it names the card still in its owner's hand, so every other viewer gets "Deciding whether to reveal the card they drew". A granted miracle's question names the drawn card and the price it would be cast for ("Reveal Test Pillar for its miracle cost {W}{W}?" under Aminatou, Veil Piercer).
- **Why the trigger-order prompt was asked** (#3015, [ADR 0018](decisions/0018-triggers-on-the-stack.md)'s 2026-10-13 amendment): a `pending_choices[i]` with `kind: "trigger_order"` (the CR 603.3b "Order your triggers" prompt, with its `trigger_options`) may carry `trigger_order_why`, one sentence in the player's terms that says why the game asked rather than ordering the batch itself, naming the card or cards: "Ajani's Pridemate watches life totals.", "The game can't yet compare Wolverine Riders' trigger with the others, so it can't tell whether the order matters.", "One of these triggers changes Marwyn, which another looks at.", "The first life gain can change Righteous Valkyrie's bonus, which another trigger counts.". Built on the server from the reason the prompt is counted under (`cmdctrl_trigger_order_prompts_total{reason}`), so every reason has a sentence and an unknown one gets a generic line. Additive and `omitempty`: absent on every other kind, on a prompt queued before this field, and when the prompt has no reason. Display text only: nothing reads it back, the same prompt is answered the same way, and bots ignore it. The client shows it under the heading. It names only public cards (a face-down permanent is "a face-down permanent"), so every viewer gets it. It rides the engine snapshot (`pendingChoices[].triggerOrderWhy`), so a restored prompt keeps its sentence.
- **"Use this order again"** (#3016, [ADR 0018](decisions/0018-triggers-on-the-stack.md)'s eighth amendment, an [ADR 0127](decisions/0127-answering-repeated-prompts-for-you.md) automatic answer): a `trigger_order` prompt whose every trigger has a row identity carries `auto_answer_key`, `"trigger_order|"` and the sorted set of the batch's distinct rows (a catalog trigger's ability ref, or an engine keyword trigger's body and its source's catalog key). Counts and source instances are ignored, so three Falkenrath Noble drains and a Solemn draw are the same batch as one of each. A trigger with no row (a closure trigger, a delayed or reflexive trigger) or a source that is face down or in a library or hand leaves the prompt with no key, and it is asked as before. On a keyed prompt each `trigger_options[i]` carries `row` (1, 2, … in first-appearance order; copies of one ability share it), and the prompt carries `trigger_order_remembered: true` when the seat has an order filed under its key. Both are omitempty and **the chooser's alone**, like `auto_answer_key`. The answer `resolve_choice {choice_id, order, remember?}` takes `remember`: `true` files the answer's ranking of the rows under the key in the same commit, `false` forgets any order filed there, and absent changes nothing, so an older client is unaffected. `remember: true` is refused with `bad_request` on a prompt with no key and on an order that interleaves copies of one row (Plunderer, Noble, Plunderer), since only a ranking can be reused; it is ignored for a bot seat and for a chooser another player controls. A seat remembers at most 32 orders per game, and a 33rd replaces the one applied least recently. The next prompt with the same key is answered by the room as an automatic answer (below): the remembered ranking applied by a stable sort, so copies of one row keep the order they triggered in, logged as "Luke ordered Pitiless Plunderer — create a Treasure, then Falkenrath Noble — drain 1 (automatic)". It answers in the default and the "always" modes; a "never" seat is answered with the suggested order instead (#6721, below), so a remembered order waits unused. The memory is game state, not a setting: undoing the commit that taught it takes it back, and it rides the engine snapshot as `seats[].triggerOrderMemory` (`{ <key>: { rows, used } }`, additive). An agent seat's move list offers one extra answer on a keyed prompt, the order shown with each row's copies together and `remember: true`; a bot is never offered it.
- **Every row of a `replacement_order` prompt names its card** (#7555): `replacement_options[i].label` names the effect's card and says what it does, and falls back to the card's name and the replacement's row wording when it declares no label. A card's own entry effect ("Fertilid — enters with two +1/+1 counters") carries the entering card's `source_card_id`. When that card is still in a hidden zone (a land put onto the battlefield from a library), everyone but the chooser reads "An effect of the card that is moving" with no `source_card_id`. No new field.
- **A suggested trigger order** (#6689): a `trigger_order` prompt carries `trigger_order_suggested`, every `trigger_options[i].id` once, in the RESOLUTION order the game suggests, and `trigger_order_suggested_why`, the rules it follows ("scry before draws; life gain before life loss"), absent when none moved a trigger. The rules are the ones the bot orders its own triggers by (#6676, `protocol/trigger_order_suggest.go`): a token or creature maker before what counts the board or pumps the team, +1/+1 counters before what reads power, a draw before a discard or "put a land from your hand" (with an empty hand, after a draw that needs one, #7661), a scry or surveil before a draw, life gain before the controller's own life loss (by far when the loss would be lethal), a trigger whose own loss would be lethal after the controller's triggers that lose no life (#7826), life gain before a life-total check (after one that needs N or less life, or a reset of the total, #7658), what destroys or sacrifices before what counts deaths, and energy a trigger gives before a trigger that pays energy or counts the controller's energy (#6942). A batch no rule reads is suggested in the order a batch the game orders itself takes (the last collected resolves first). Each trigger is read from its label, its printed text and its source's row purpose when the source is in a public zone. The client opens the reorder list on it, so "Resolve in this order" accepts it in one click, "Auto-order" sends it, and "Clear order" lets the player place each trigger by hand. Display only: the answer is validated as any other order, bots ignore it, and it is public, like the options. Built with the view, not stored, so nothing rides the snapshot. Additive.
- **A suggested replacement order** (#7556, [ADR 0013](decisions/0013-replacement-effects.md)'s 2026-12-23 amendments): a `replacement_order` prompt may carry `replacement_order_suggested`, every `replacement_options[i].id` once, in the order the game suggests applying them, and with it always `replacement_order_suggested_why`, one line that says what that order gets: "least damage: 4 instead of 5", "most counters: 4 instead of 3", "fewest counters: 0 instead of 1", or "every order gives the same result". The suggestion is the best result for the chooser, the player the event affects (CR 616.1), on the event's own amount: for damage that is the player dealt it, never its source's controller. Both are absent when an effect is one the game can't play out, or when which result is better isn't certain. The client opens the list on it, so "Apply in this order" accepts it in one click, "Auto-order" sends it, and "Clear order" lets the player place each effect by hand. Display only: the answer is validated as any other order, and it is public, like the options. Worked out again on a restore, so nothing rides the snapshot. Additive.
- **Life taxes on a spell's targets** (#3860, CR 601.2f, [ADR 0080 amendment 2026-10-15](decisions/0080-attack-taxes.md)): a `LegalTargetsView` that describes a SPELL's target clause (the card's `legal_targets` and each entry of `clauses`, `modes[i]`'s and the `alternative_costs[i]` / `optional_costs[i]` clauses, never an ability's) may carry two more fields. **`life_taxes`** is `{ "<card id>": N }`: the extra life it costs the viewer to cast the spell naming that candidate, because a permanent charges for being targeted (Terror of the Peaks: "spells your opponents cast that target this creature cost an additional 3 life"). It is priced by the accessor `cast_spell` charges, so the picker's number and the engine's refusal cannot disagree, and it is per candidate (a spell that names two taxed permanents pays both). Since #6206 it also carries what the SPELL charges itself for each target it names ("This spell costs 3 life more to cast for each target", Phyrexian Purge): the same field, the same accessor, and every candidate of such a spell carries the same figure. **`life_taxes_unpayable`** lists the cards in `life_taxes` whose tax the viewer cannot pay on their own life total (CR 119.4); they stay in `cards` so the picker can explain them, and `cast_spell` at one is refused with `bad_request` ("you can't cast that — targeting Terror of the Peaks costs 3 more life"). Both are absent when no candidate is taxed, which is nearly always. The matching legal-move field is **`cost.target_tax_life`** (included in `cost.life`): the part of a cast's life price that is the tax — the spell's own per-target life among it since #6206 — which buys nothing, so a policy reads it as a pure price.
- **Targets an opponent chooses** (#2055, CR 601.2c, [ADR 0019 amendment 2026-10-16](decisions/0019-structured-targeting.md)): a `LegalTargetsView` with `chosen_by_opponent: true` is a clause "of an opponent's choice" (Nova Pentacle, Evangelize, Arena). The controller's picker skips it and the action names no target for it (a ref aimed at it is refused); its `players` / `cards` are the superset any opponent could pick from. Once the announcement arrives the server asks the controller which opponent with an ordinary `option_pick` of seats (only when more than one could choose), then that opponent with an ordinary `pick_target` whose `pick_target.chosen_for` names the controller; nothing is paid until the last answer, which puts the spell or ability on the stack. A trigger's walk asks the same two questions as it goes on the stack.
- **A pick that hurts what it picks** (#4249): a `pick_target` prompt's `pick_target.harmful: true` says the clause's effect is bad for the permanent picked (The Abyss and Magus of the Abyss destroy it), from the clause's `Harmful` flag (`effects.Harmful`). Nothing else on a prompt says which way a pick cuts, and on the controller's own upkeep there is no `chosen_for`; a bot that must pick one of its own gives up the least valuable. Absent on every other prompt. A card's, alternative cost's, mode's or activated row's clause view (`legal_targets`, `clauses`) carries the same flag (#4314), which the bot's cast and activate pricing reads.
- **A pick that helps what it picks** (#6572): `pick_target.beneficial: true` is the mirror of `harmful`: the clause's effect is good for the permanent picked (Bristly Bill, Spine Sower, Duskshell Crawler and Ivy Lane Denizen put a +1/+1 counter on it), from the clause's `Beneficial` flag (`effects.Beneficial`, never with `Harmful`). A bot gives such a pick to its own permanent. Absent on every other prompt; a clause view carries the same flag. Additive: a snapshot carries it as `pendingChoices[].pickTargetBeneficial`.
- **Targets chosen at random on an activation** (#4051, CR 602.2b / 601.2c, [ADR 0019 amendment 2026-10-20](decisions/0019-structured-targeting.md)): an activated ability's `LegalTargetsView` with `at_random: true` is a clause "chosen at random" (Goblin Test Pilot). The picker skips it and `activate_ability` names no target for it (a ref aimed at it is refused); `players` / `cards` are what the server draws from as the ability is activated. The drawn target is on the stack item's targets like any other, and the log says "(at random)". An ability whose only clause is random opens no walk. **S10-09 (#6479):** a random clause may also be X-counted (Goblin Polka Band's "Pay {R} for each target: Tap any number of random target creatures"): the ability demands an X like any {X} cost, and the server draws exactly X different targets as it is activated (none at X = 0). An X larger than the number of legal targets is refused (`illegal target`), and the legal moves offer only an X the board can fill.
- **"Choose X. You may choose the same mode more than once."** (#6125, CR 601.2b, 700.2d, Doomsday Confluence {X}{X}{B}): the card's `modes` carries `count_is_x: true` and `repeatable: true`, with `min` / `max` 0. The number of modes on `cast_spell.modes` must be exactly the cast's `x_value`, and X = 0 names none. The client asks for X first, which shows the {X}{X} cost, then opens the mode picker for exactly X picks with repeats allowed. The enumerator offers X = 1 with one mode, and only when the seat can pay for it. Additive.
- **Set rules over a clause's targets** (#1559, CR 601.2c, [ADR 0019 amendment 2026-09-24](decisions/0019-structured-targeting.md)): any `LegalTargetsView` that describes a TARGET clause — a card's `legal_targets` and each entry of `clauses`, `modes[i].legal_targets` / `modes[i].clauses`, `alternative_costs[i].legal_targets`, `optional_costs[i].legal_targets` / `clauses`, `activated_abilities[i].legal_targets` / `clauses`, and a `pick_target` prompt's `pick_target` — may carry two more fields. **`different`** is `{ label, keys? }`: a rule no two picks of THIS clause may break by sharing a key. `label` completes "those targets must …" ("each have a different mana value", "be controlled by different players", "each have a different name") and is what the picker says in its banner; `keys` maps each legal card id to its key, and a card missing from it (an unreadable cost) collides with nothing. The client greys and refuses a candidate whose key a pick of the same clause already holds; the engine refuses a set that breaks the rule at announce with `bad_request` and the message `illegal target: those targets must <label>`, and re-judges the rule over the surviving picks at resolution (two survivors that now share a key are BOTH illegal). Player picks have no key. **`same`** (#1807, [ADR 0106 §5](decisions/0106-five-small-seams-from-the-s50-rechecks.md)) has the same `{ label, keys? }` shape and the opposite rule: every pick of THIS clause must share one key. Its only label so far is "come from a single graveyard", keyed on each card's owner. The client greys and refuses a candidate whose key differs from a pick of the same clause, so with nothing picked every candidate is open; a card missing from `keys` fits any group. The engine refuses a set with two keys at announce with `illegal target: those targets must <label>`, and offers a trigger or cast only when one key group can fill the clause's minimum. **`total`** (#4616, [ADR 0019 amendment 2026-10-30](decisions/0019-structured-targeting.md)) is `{ label, max, values? }`: the picks of THIS clause may total no more than `max` of one statistic. Its only label so far is "have total mana value N or less" (The Super Hero Civil War's "up to two target creatures with total mana value 6 or less"), and `values` maps each legal card id to its mana value. A card missing from `values` (an unreadable cost) fits no total. The client greys and refuses a candidate whose value, added to the picks so far, passes `max`, and the dock shows the running total. The engine refuses such a set at announce with `illegal target: those targets must <label>`, and at resolution sums the picks still individually legal: when they no longer fit, every one of them is illegal. **`mana_value_at_most_x`** (with **`mana_values`**, card id → mana value) marks a clause bounded by the announced X — "with mana value X or less" (Agadeem's Awakening). Like `count_from_x`, the server builds the legal set before X is chosen, so it is a superset: the client drops each card whose `mana_values` entry exceeds the X it collected (a card with no entry meets no bound), and the engine refuses a pick above the announced X. **`mana_value_equals_x`** ("with mana value X", Lazav) narrows the same `mana_values` by an exact match. **`power_at_most_x`** and **`toughness_at_most_x`** (with **`powers`** / **`toughnesses`**, card id → the candidate's power or toughness now, counters included) are the same bound on another statistic (ADR 0109 §9). **`x_from_counters_removed`** says the X is the number of counters the activation's cost is removing — the sum of its `counter_counts` — rather than the `x_value` (Simic Manipulator). A spell's clause and an activated ability's clause can be X-bounded; a trigger's never is. Both fields are absent on every clause that prints neither, which is nearly all of them, and on cost-payment views (`sacrifice_options` and friends), which are not targeting.
- **Divided effects** (#1563, CR 601.2d / 700.2i, [ADR 0065 amendment 2026-09-28](decisions/0065-modal-and-multi-target-clauses.md)): any `LegalTargetsView` describing a TARGET clause — a card's `legal_targets` and `clauses[]`, `modes[i].legal_targets` / `clauses`, `activated_abilities[i].legal_targets` / `clauses`, and a `pick_target` prompt's `pick_target` — may carry **`divide`**: `{ total?, from_x?, double_from_x? }`, the amount the clause's effect is "divided as you choose" among its picks. `total` is a fixed amount (Fury's 4); with `from_x` the amount is the X the client collected (Fire Covenant), or twice X once X reaches `double_from_x` (Shatterskull Smashing's 6). A `pick_target` prompt's amount is always a fixed `total` — a trigger announces no X. The caster announces the split with the targets as **`distribution`**, target id → share, on `cast_spell`, `activate_ability` or the `pick_target` answer to `resolve_choice`. The engine refuses (`bad_request`) a division in which any target of the clause gets less than 1, the shares do not sum to the amount, a share names something that is not one of the clause's targets, or there are more targets than the amount (each must get at least 1) — the message after `game: invalid parameter:` says which. A lone target may omit `distribution`: it takes the whole amount. The settled division rides `StackItemView.distribution`, is carried by undo, snapshot and copy, and is honoured at resolution; a target that became illegal takes nothing and its share is **not** moved to the others (CR 608.2b). `divide` is absent on every clause that divides nothing. A card on the free-form S13.1 path (no structured clause) keeps sending `distribution` as unjudged data for the table, as before.
  **#1657 ([ADR 0065 amendment 2026-09-28 (b)](decisions/0065-modal-and-multi-target-clauses.md)):** `divide` gains **`up_to`** — "distribute UP TO that many" (Lathiel, the Bounteous Dawn): the shares may add up to LESS than the amount, never more, and each chosen target still gets at least 1; the engine refuses a sum over the amount. An amount the card reads off the board or off the claimed cost — Ureni's "X is the number of lands you control", Orca's "equal to its power", Avacyn's Judgment's "2, or X if its madness cost was paid" — arrives already resolved into `total` / `from_x` for the viewer (and, on an `alternative_costs[]` entry's `legal_targets`, for that cost): the client never sees the rule. The server fixes the amount when the division is announced — the cast, the activation, or the moment a trigger's `pick_target` prompt opens — so a prompt's `total` does not move while it is open. `activated_abilities[i].legal_targets` now carries `divide` for a single-clause divided ability too (Mogg Mob); it was omitted before #1657.
  **S82 GAP12 (#6479), keyword division:** an activated ability that distributes a sacrificed creature's keyword abilities among its targets (Some Disassembly Required: "Distribute the sacrificed creature's keyword abilities among any number of other target creatures until end of turn") carries **`divide_keywords`** on its `activated_abilities[i]` row: an object keyed by each `sacrifice_options` card id, whose value is that creature's keyword abilities right now, `[{ id, label }]` (`label` is how a player reads it: `"flying"`, `"protection from red"`, `"ward"`; `id` is unique among the creature's, `"protection#2"` for a second instance). The division is announced with the targets (CR 601.2d through CR 602.2b), on `activate_ability` as **`keyword_division`**: keyword ability id → target id, every id of the sacrificed creature's list given to exactly one of the targets, each target at least one, and never the sacrificed creature itself as a target. With one target it may be omitted (that target takes them all); with no target nothing is divided and it must be omitted. Anything else is refused (`bad_request`). A keyword ability the engine keeps as catalog rows (ward, crew, bushido, …) moves whole, its rows granted to the target until end of turn; one with neither token nor rows (kicker, flashback) is the target's by name. The settled division rides `StackItemView.keyword_division`, `[{ id, label, target }]`, public like `distribution`; a target that became illegal gets nothing and its share is not moved (CR 608.2b). The browser asks for the division in a sheet once two or more targets are picked. Brigid, Who's Seen Some Stuff's thoughtweft is the same keyword unit lent by a static: a creature with `"thoughtweft"` in `abilities` also has the printed keyword abilities of the other creatures its controller controls with it, as tokens in `abilities` and as granted-ability lines ("Ward, from Bristlebane Battler.").
- **PendingChoiceView** (S14, omitempty): `{ id, kind, chooser, from_player, count, source, reason, options[], color_options? }` — one entry in the async effect-driven decision queue. `kind` is one of `discard_from_hand` (S14), `mana_pick` (S15), `replacement_order` / `optional_replacement` (S17), `damage_assignment` (S18), or `trigger_prompt` (S19, CR 603.5 optional "you may" triggered ability, asked as the ability resolves since ADR 0197, and since its §10 also the "you may" of an activated ability whose whole effect is one — chooser is the source's controller by default; `reason` is the prompt header text; `source` is the card that fired). `chooser` is the seat who picks (Thoughtseize — caster); `from_player` is the source zone owner (the discarder, or for `mana_pick` the controller of the mana source). `count` is how many cards must be picked (always 1 for `mana_pick` / `optional_replacement` / `trigger_prompt`). `source` is the card that produced the effect; `reason` is a human-readable tag (`"Thoughtseize"`, `"Add one mana of any color"`) for client copy. `options[]` is an array of `CardView` entries for `discard_from_hand` (omitted for non-card-list kinds); **ADR 0116:** a `discard_from_hand` entry also carries `eligible` (the instance IDs among `options[]` the chooser may pick: "you choose a nonland card from it") and `eligible_label` (what they are, as the card prints it: `"nonland card"`). `options[]` stays the whole revealed hand, which every seat may see because the reveal goes to the whole table (CR 701.20a), and `eligible` is filtered per viewer by the same rule as `options[]`. An entry with no `eligible` (one queued before ADR 0116) accepts every option. **#2115:** a `revealed_hand_pick` entry carries the same `options[]`, `eligible` and `eligible_label`, plus `choose_min` / `choose_max` (0 and `count` for "you may choose", `count` and `count` otherwise), `pick_destination` (`"discard"` or `"exile"`) and `pick_from_graveyard` (when set, `options[]` ends with `from_player`'s graveyard, every card of which is in `eligible`). All of it reaches every seat: the hand was revealed and a graveyard is public; `color_options` is the legal-color button list for `mana_pick`; `type_options` is the full creature-type vocabulary for `choose_creature_type`, materialised from the engine rather than stored on the choice. The chooser's client pops `ChoicePromptModal` and submits `resolve_choice` with the kind-appropriate payload. Distinct from `discard_pending` (S13.4 cleanup-step over-max, chooser == discarder). **S16.5 adds `copy_target`** — "you may have this permanent enter as a copy of ..." (Clone, Phyrexian Metamorph, Spark Double, Sakashima the Impostor). `options[]` carries the permanents that may be copied (public battlefield cards, unredacted; #4027: every legal candidate reaches the chooser, a face-down one the chooser cannot identify as a back, never dropped); answered with the shared `{choice_id, card_ids}` payload, where an EMPTY list declines and the permanent enters as its own printed self. The permanent is still on the stack while the prompt is open — the answer decides what it enters AS, so its own ETB trigger has not fired yet either. **S21/S22 look-at kinds:** `scry`, `surveil` and `look_at_top` put the looked-at library cards in `options[]`, top-first. `put_in_library` (#996) puts the cards being placed there too — from a hand, a library, the battlefield or the stack — with the same chooser-only redaction, and adds `placement` (`"top"` / `"bottom"` / `"top_or_bottom"`), which stays public along with `count` — as do #1298's `top_count` and `top_depth`. A look at ANOTHER player's library (Jace's +2, Portent) projects the cards to the looker alone; the library's owner gets the prompt and its shape, not the cards. Both keywords are "look at", not "reveal" — only the chooser is a knower. The **count** stays visible to the table, which is correct: "scry 2" is a printed number, and `search_library` goes further still by dropping `options[]` outright for non-choosers, because the number of MATCHES is itself hidden information about a hidden zone. **#3217:** a `search_library` entry for a "search your library and/or graveyard" card also carries `search_graveyard` (omitempty): the instance IDs among `options[]` that are in the searcher's graveyard, a public zone; everything else in `options[]` is a library card. It does not change `search_min`: "and/or" lets the searcher look only in the library, so a stated-quality search may still find nothing. **#4519:** the searcher chooses the zones, and is asked FIRST, before any card is shown, because looking through the library is searching it (CR 701.23a). An and/or search ("search your library and/or graveyard", and "search your hand and/or library", Last Light of Durin's Day) arrives `search_zones_pending` (omitempty, chooser-only) with `search_other_zone` (`"graveyard"` or `"hand"`, present on the prompt before and after the question): `options[]` is withheld (as are `search_min`, `search_graveyard` and `search_hand`), no knowledge of the library is granted, no Opposition Agent control is recorded, and a pick is refused with `bad_request`. The answer is `{choice_id, search_zones: [...]}`, any non-empty subset of `"library"` and `search_other_zone`; an empty, unknown or foreign zone is refused and leaves the prompt open. **#5408:** "search your graveyard, hand, and/or library" (Say Its Name) sends `search_other_zone` `"graveyard_and_hand"`, a third value; its answer is any non-empty subset of `"library"`, `"graveyard"` and `"hand"`, each named on its own (`"graveyard_and_hand"` itself is refused), and a subset without `"library"` carries `search_library_skipped` afterwards. The same prompt (same `id`) then reappears without `search_zones_pending`, with the candidates of the chosen zones only and `search_min` recomputed from them, and the ordinary `{choice_id, card_ids}` pick follows (an empty one is asked even when the chosen zones hold no match, so the table cannot tell from the prompt closing whether the library had one). The library is shuffled and the search announced (`EventSearchLibrary`) if and only if `"library"` was chosen, whatever is then taken, nothing included. A search answered with the other zone alone carries `search_library_skipped` (omitempty, chooser-only): no library card is offered, made known or shuffled, and an Opposition Agent never takes control or exiles what is found. Another seat sees the same prompt before and after the answer, with none of these fields. `library_searched`, which #4516 added to the answer, is gone. All of it is chooser-only, like `options[]`. **#3988:** a "search that player's graveyard, hand, and library" entry (Kotose, the Silent Spider) carries `search_graveyard` and also `search_hand` (omitempty): the instance IDs among `options[]` that are in the searched player's hand. It also sets `search_all_zones`. Every zone is searched, so the library is shuffled and the search announced whatever is taken. Both fields are chooser-only. **#4033:** on an "all cards with the same name" search (Eradicate, Extirpate, Quash) the graveyard's matches are found, a graveyard being public (CR 701.23b), so they are not offered: `search_graveyard` is absent, `options[]` holds only the hand's and the library's matches, and the graveyard's are exiled with whatever is taken. **#3053:** a `search_library` entry carries `search_max` (the most the searcher may take) and `search_min` (omitempty, the fewest). `search_min` is absent when the search names a quality ("a basic land card", "up to two Forest cards"): the searcher may find nothing (CR 701.23b), even with exactly one match, and an empty `card_ids` is a legal answer. It is at least 1 only for an unconditional search ("a card", "three cards", CR 701.23d), where an empty or short answer is refused with `bad_request` like any other illegal set; the count is lowered by candidates that have left the library since the prompt opened. Both are chooser-only, like `options[]`. **#4134:** a `search_library` entry for a "you may search" (Path to Exile, Assassin's Trophy) is asked BEFORE it looks. Looking through the library is searching (CR 701.23a), so showing the candidates beside a "don't search" button would be a free look that never shuffles. The prompt therefore arrives `search_undecided` (omitempty) and `search_optional` (omitempty): `options[]` is withheld (as are `search_graveyard`, `search_hand` and the bounds), no knowledge is granted, no Opposition Agent control is recorded, and there are two answers, both on the shared yes/no payload. `{choice_id, apply: true}` begins the search: the same prompt then reappears with `options[]` and the bounds, without either flag, and from then on "don't search" is gone (`apply: false` is refused with `bad_request`) and the search finishes with a shuffle whatever is taken. `{choice_id, apply: false}` declines: the search never happens, so the library is not looked at, not shuffled and not announced (no `EventSearchLibrary`, so "whenever a player searches" triggers stay quiet), and only the rest of the effect after the search still happens. A decline is not the empty `card_ids` list, which is a search that finds nothing (CR 701.23b) and still shuffles and announces. A card pick before `apply: true` is refused. Under a live Opposition Agent the Agent's controller takes over only after `apply: true` (CR 723.2, "while they're searching"), so it can neither begin nor decline for the searcher. A mandatory search carries neither flag and opens with its candidates as before. Both fields are chooser-only. **#7184:** a `search_library` entry also carries `search_dest` (omitempty): where the search puts what it takes, `"hand"`, `"battlefield"`, `"library"` or `"exile"`. It is absent when that depends on the card found (a card of a subtype goes to the battlefield instead of the hand) or is left to the rest of the effect. `search_enters_tapped` (omitempty) marks a battlefield search whose own text puts the card onto the battlefield tapped (Cultivate's first land, Rampant Growth); a land's own enters-tapped clause is its `land_entry`, not this. Both are printed on the card, so every seat sees them. **#4140:** a search with no matching card asks all the same, so a `search_library` entry can carry an empty `options[]` (and `search_max` of 0 for "any number"): the answer is an empty `card_ids` ("find nothing", which still shuffles and announces), after the `apply` question first when the search is optional. Other seats see the same prompt shape whether or not the searcher's library held a match. **S31 correction:** every kind now drops an option the viewer is not a knower of, rather than projecting it as a back. Redacting kept the `instance_id`, which is the right trade for a face-down permanent (the ID is already on that viewer's wire) and the wrong one for a card whose zone the seat projection has already stripped for that same viewer — a stable UUID for a specific card in a hidden zone is a correlation handle, since the card is drawn in private and cast in public under the same ID. The chooser always keeps their whole list, known or not; picking a back is a legal answer.
  **`commander_return`** ([ADR 0115](decisions/0115-commanders-die.md), CR 903.9a / CR 704.6d). "Your commander was put into a graveyard or into exile since the last state-based action check; put it into the command zone?", asked of the commander's OWNER (not its controller) as a state-based action. `source` is the commander, in its owner's graveyard or in exile; `reason` names it. Answered with `{apply}`: `true` moves it to its owner's command zone, `false` leaves it where it is, and it is not asked again until it is put into a graveyard or exile again. The entry carries one computed field, `playable_from_zone` (omitempty): whether the owner could cast or play the commander from the zone it is in now (a cast permission, flashback, escape, an adventurer on an adventure), ignoring timing and mana. It is recomputed on every view, never stored. While any `commander_return` prompt is open, no waiting trigger goes on the stack (CR 704.3); in the cleanup step a "yes" gives the active player priority (CR 514.3a) and a "no" does not. The prompt is plain data, so a table waiting on it is a restore point. A restore point that names a pending-choice kind the server does not know is refused and kept, as an unknown effect key is. Shipped switched off in ADR 0115 PR 2 and switched on in PR 3: since then every commander put into a graveyard or exile (destroyed, sacrificed, countered, discarded, milled, exiled, or paid as such a cost) is asked through this kind after it lands, and `optional_replacement` is left for a commander headed for a hand or a library (CR 903.9b). **ADR 0115 PR 5:** the CR 903.9b `optional_replacement` for a commander now sets `source` to the commander on every path (it already did for a cost; a battlefield exit left it empty), so the client can show the card. No field was added: `source`, `chooser` and `reason` of a `commander_return` are public on every seat's view, which is what lets the seats that are not deciding read "X is deciding about their commander" and the owner's prompt show the card. The line is client-side; nothing on the wire says "deciding".
  **`optional_replacement` facts and the shockland price** (#2390). An `optional_replacement` carries two computed fields (omitempty), recomputed on every view and never stored: **`dredge`** is N when the prompt offers a dredge (CR 702.52a) — the number of cards the yes mills — with the card it returns in `source`, in the chooser's graveyard; a grant that names no card (The Necrobloom's "land cards in your graveyard have dredge 2") leaves `source` empty, and the land is picked after the yes. **`playable_from_zone`** is set on CR 903.9b's commander question when the commander is headed for its owner's HAND, the one zone it can always be cast from (without the CR 903.8 tax); it is unset for a library. Since #2420 it is set on the question asked before a cost is paid too, when that cost returns the commander to its owner's hand (ninjutsu, "return a creature you control to its owner's hand", Daze's alternative cost). An `entry_pay_life` prompt's pay move in `legal_moves` now carries its life as `cost.life` (#547's MoveCost), beside the `pay_cost` text ("2 life"). Nothing else changed: the client renders these prompts as before; the heuristic bot reads the fields to answer them (docs/bot.md). **#2056** adds three more, on an `optional_replacement` that offers a "may" redirection (Blood of the Martyr's "you may have that damage dealt to you instead"): **`redirect_amount`** (the damage), **`redirect_from`** (the player or permanent it would be dealt to) and **`redirect_to`** (where the yes deals it instead), read off the paused event on every view and never stored. The prompt's `reason` names the damage too ("Blood of the Martyr — have the 3 damage from Shock to Grizzly Bears dealt to you instead?"), and its `chooser` is the redirection's controller, not the creature's.

  **`entry_sacrifice` devour facts** (#2419). An `entry_sacrifice` that is CR 702.82a's devour carries **`devour`** (N, the +1/+1 counters each sacrificed creature buys), and **`devour_draw`** / **`devour_life`** (what the creature's own "for each creature it devoured" ability pays per creature, Skullmulcher and Marrow Chomper; omitted when zero). All three are computed on every view and omitted on the fixed-count sacrifice lands (Heart of Yavimaya) that share the kind. The client renders the prompt as before; the heuristic bot prices each creature against its counters.
  **`may_cast`** (S28 cascade; ADR 0099 discover). "You may play or cast it", asked during a resolution about one card. Answered with `{apply}`. Since #4250 no keyword cast asks one: cascade and discover (#4243), and suspend, rebound, madness, the exile-until shape (`exile_until`), the paid cast whose decline has a consequence (`paid_or_else`, #3510) and the free cast with "else into your hand" (`free_or_hand`, #3801) all ask a `resolution_cast` inside the resolution, which carries the same `may_cast_keyword`, `accept_label` and `decline_label` (see that entry below). What is left of `may_cast`: `play_or_hand`, a land played at once from the looked-at top card of the chooser's own library (#3801; the prompt is `private_text`, and every other viewer gets a neutral reason and no `may_cast_card`; since #4697 it plays a modal double-faced card's land back face when no face is a spell that fits), and an offer that is only its card's text, like hideaway (no keyword). A top card that gives the chooser more than one answer (a land face and a spell face that fits, or two land faces) is not a `may_cast` but a `resolution_cast` under `play_or_free_or_hand` (#4697, see that entry below). `play_or_exile` (#6091, Djinn of Wishes' "you may play that card without paying its mana cost. If you don't, exile it") is `play_or_hand` with the declined card exiled instead of put into the hand: `decline_label` "Exile it", and the card is revealed, so the prompt is public. The entry carries `may_cast_card` (the instance id of the offered card) and `accept_label` / `decline_label` (the branch names, e.g. "Play it" / "Put it into your hand"). The permissions under a keyword's `resolution_cast` are the ones its `may_cast` used to stamp on "yes": flash-timed (CR 608.2g), capped at the mana value the keyword allows where it has one (a face over the cap is refused with `that spell's mana value is too high for this free cast`), and, for an offer made with no open resolution, closing on the holder's next `pass_priority` with the card sent where the keyword says (the hand, the bottom of the library, the graveyard for madness, or left in exile). If that move raises a trigger or a prompt, the pass is spent on it and priority stays with the holder.
- **LegalMoveView** (S31, omitempty): `{ type, player, params?, kind, label, source?, always_legal?, cost?, targets_stack?, has_targets?, interacts?, combat_interacts?, combat_defender_only?, value_only?, answers_now?, idle_hint?, value? }` — one fully-specified thing the viewer's seat may do right now, produced by `server/internal/legal` ([ADR 0033](decisions/0033-ai-bot-seat.md) §1). `type` is the action type the move performs (`pass_priority`, `cast_spell`, `activate_ability`, `activate_mana_ability`, `declare_attacker`, `declare_blocker`, `declare_blockers`, `finish_blocks`, `resolve_choice`, `keep_hand`, `mulligan`, `discard_selection`, `special_action`, `roll_opening`, `choose_starting_player`) and `params` is **exactly** the `ActionPayload.params` object that performs it — a client fires a move by sending `{ type, player, params }` unaltered, and the server is contractually obliged to accept it. `kind` coarsely groups the move (`pass` / `land` / `cast` / `activate` / `mana` / `attack` / `block` / `finish_blocks` / `choice` / `mulligan` / `special_action` / `opening_roll`) so a consumer can ask "is there anything here but pass?" without parsing labels. `finish_blocks` (#1501) is a declaring defender's "No blocks" / "Done blocking": offered, always-legal and with no `source` or `params`, to every seat whose block declaration is still pending and owes no CR 509.1c requirement — it is NOT a pass, and the viewer holds no priority while it is on offer. `opening_roll` ([ADR 0121](decisions/0121-animated-dice.md) §4) is the only kind on offer while `opening_roll` is present in the view: `roll_opening` (always-legal, no `params`) to a seat in the current round that has not rolled, while nobody has won; and, to the winner alone, one `choose_starting_player` per seat still in the game (`params: { seat }`, labelled `"I go first"` for the winner's own seat, always-legal, and `"<name> goes first"` for each other). `host_roll_remaining` and a table roll are never listed. `label` is human-readable and menu-ready (`"Cast Lightning Bolt targeting Kess"`). `source` is the instance ID of the card the move is about, when there is one — this is the join key the client greys hand cards on.
  **Own seat only, always.** `legal_moves` names cards in a hand; another seat's list would leak exactly the hidden information every other redaction in this document protects. The server enumerates per seat into an unexported map and `FilterViewFor` hands back only the viewer's own entry; the admin (empty viewer ID), spectators and replay readers get nothing, which is the one place the admin's "empty viewer sees everything" convention deliberately does not apply. The unfiltered `GameView` that reaches the crash dump and the replay log carries no move list at all.
  **Empty is the normal case.** The list is populated only when the seat actually owes a decision — priority, a pending choice, a combat declaration, the mulligan window or a cleanup discard. A seat with nothing to do gets the field omitted, and a client must read an absent `legal_moves` as "no information", not as "nothing is legal": the safe reading when the field is missing is to stay permissive and let the server reject.
  **`always_legal`.** Present and `true` on a move the server cannot refuse whatever else happens between this frame and the click: `pass_priority`, and a pending choice's one unconditional answer (a `search_library` prompt's "fail to find", CR 701.23b, offered only when its `search_min` is 0, or, on the undecided prompt of a "you may search" (#4134), "don't search" instead; a `choose_cards` prompt's "choose nothing" when its `choose_min` is 0). Absent means "legal right now", which is what every entry in this list already promises — the flag is the stronger claim that it is still legal after the board has moved or after some other answer to the same prompt was rejected. Automated seats read it as the way out of a prompt they cannot otherwise answer: a seat owing a choice is enumerated that choice's answers and nothing else, so there is no pass to fall back on, and a bot with nowhere to go stops playing and holds the table (#544). Choice kinds that have no unconditional answer mark nothing.
  **`targets_stack`** (S35, #1307). Present and `true` on a `cast_spell` or `activate_ability` move when at least one of its chosen targets is an object already on the stack — a spell (a card in `stack`) or an activated / triggered ability (an entry in `stack_items` with no card behind it, CR 115.4). This is what lets a client tell a counterspell-shaped response (Counterspell, Stifle) apart from any other instant or ability it happens to be able to cast or activate right now, without re-deriving targeting rules client-side. Never set on `mana` or `land` moves — neither ever targets. On a modal move (Cryptic Command) the flag is per ANNOUNCEMENT: only the modes whose chosen targets are on the stack come back flagged, so a card with one counter mode and one burn mode ships both, correctly split.

  **`has_targets`** (#2853). Present and `true` on a `cast_spell` or `activate_ability` move that chooses at least one target, on the stack or anywhere else. Every `targets_stack` move also has it. Smart autopass reads it to tell an activated ability that answers something (a pinger, a removal activation) from an untargeted value ability (Mind Stone's draw, a fetch land, a Clue, cycling), which by default is no reason to stop on an opponent's stack item. Per announcement, like `targets_stack`: a modal ability with a targeted and an untargeted mode ships both. Absent on a server from before #2853, and the client then reads every non-counter activation as untargeted.

  **`interacts`** (#2853, owner answer 2; [ADR 0142](decisions/0142-declared-answers-on-catalog-abilities.md)). Present and `true` on an `activate_ability` move with no target, or an `activate_mana_ability` move, that can still answer something on the stack. The enumerator reads it from what the ability row **declares** it answers (`purpose.answers`, see [Declared purpose](#declared-purpose-what-a-spell-or-an-ability-does-adr-0126-6-2026-10-06)): a stack-tier answer (`protect`, `survive`, `pump`, `prevent`, `remove`, `sac_outlet`, `restrict`, `graveyard`) sets it, and `value` or a combat-tier answer does not. Five of those answers are **threat-gated** ([ADR 0009 amendment #3555](decisions/0009-smart-priority-autopass.md#amendment-a-free-answer-stops-you-only-for-a-threat-3555)): `protect`, `survive`, `pump`, `prevent` and `sac_outlet` set it only while an item on the stack that the seat does not control targets the seat, a permanent it controls or an item it controls, or is an instant or sorcery spell with no target. Otherwise such a row sets `combat_interacts`, and a mana sacrifice outlet sets `interacts` in beginning of combat, declare attackers and declare blockers only. `remove`, `restrict` and `graveyard` are not gated. The printed text is never read (ADR 0142 S4). Every catalog row that can reach this flag declares; a row that declares nothing (an ability carried on a card instance, built at run time) sets it, a stop rather than a missed window (ADR 0142 owner answer 3), except a loyalty row with no target clause, which can't declare unless its own card opens it at instant speed and counts as `value` (#7759). Granting first strike, double strike or deathtouch is a combat answer and sets `combat_interacts` instead (ADR 0142 owner answer 2). A "Sacrifice this creature: …" move also sets it while its creature is a target of a stack item its controller does not control, whatever the row declares (ADR 0142 owner answer 4). On a mana move only a creature sacrifice outlet (Ashnod's Altar), declared, or read from a cost that sacrifices a creature when the mana ability declares nothing, or that threatened self-sacrifice sets it. Pure value (draw, mana, a fetch, tokens, scry, a Clue, charge counters) never does. Smart autopass stops for it as it does for a targeted ability. Never set together with `has_targets`.

  **`combat_interacts`** (#2871, [ADR 0142](decisions/0142-declared-answers-on-catalog-abilities.md)). Present and `true` on an `activate_ability` move with no target that does not set `interacts` but changes attacks or blocks. A row that declares a combat-tier answer in `purpose.answers` (`combat_grant`, `animate`, `makes_blocker`) sets it: crew and animations (`animate`), granted or removed combat keywords and permissions, first strike, double strike and deathtouch included (`combat_grant`, ADR 0142 owner answer 2), and creature tokens that can block (`makes_blocker`). A threat-gated stack answer (`protect`, `survive`, `pump`, `prevent`, `sac_outlet`) with no threat on the stack sets it too, so combat stops for it as before (#3555). The printed text is never read; a row that declares nothing sets `interacts` instead. Smart autopass counts it as a response only in a combat window: beginning of combat, declare attackers, declare blockers, or with a triggered or activated item on the stack whose text names an attack or a block. Elsewhere it is a value ability. Never set together with `interacts` or `has_targets`. A "Sacrifice this creature: …" move also sets it while its creature is attacking or blocking (ADR 0142 owner answer 4).

  **`combat_defender_only`** (#2871, owner answer). Present and `true` beside `combat_interacts` on a row whose only combat answer is `makes_blocker` (a creature token that can block, populate, amass): it declares neither `combat_grant` nor `animate`. Its token matters only as a blocker, so smart autopass counts it only while the viewer is a defending player in this combat: some attacker's `defending_player` (or, on an older frame, its player `attacking_target`) is the viewer, which covers a planeswalker they control and a battle they protect. Never set without `combat_interacts`.
  **`value_only`** (#2877, [ADR 0142](decisions/0142-declared-answers-on-catalog-abilities.md)'s amendment of 2026-10-30). Present and `true` on a `cast_spell` move whose announcement is declared to answer nothing: the card, each chosen mode and the alternative cost it claims say exactly `value` in `purpose.answers` (Opt, Brainstorm, Fact or Fiction, Mystic Confluence choosing "Draw a card" three times). It is per announcement, like `targets_stack`, and is never set on a move that targets the stack, on one whose costs sacrifice, exile or return a creature (that cast is a sacrifice outlet, whatever the card declares), or on a cast any part of which declares nothing or something else. Smart autopass does not count such a cast as a response to an opponent's item on the stack unless the player ticks "Value instants (Opt, Brainstorm) on an opponent's spell" (owner, 2026-10-30, option (a)); with the stack empty, in combat or at an opponent's end step, it is an instant like any other. Never set on an activation. An older server never sends it, and every cast then counts as before.
  **`answers_now`** (#4734, [ADR 0009](decisions/0009-smart-priority-autopass.md)'s amendment of 2026-10-30). On a `cast_spell`, `activate_ability` or `activate_mana_ability` move whose declared answers are something other than `value` alone, whether one of them can answer what is happening now: `true` when one matches the window the viewer holds priority in, `false` when none does. The declared answers are [ADR 0142](decisions/0142-declared-answers-on-catalog-abilities.md)'s, read from the announcement: an activated row's `purpose.answers` (a targeted row's too, when it declares: #4734 slice 7), a mana ability's (or its creature-sacrifice cost's `sac_outlet`), and a cast's card, chosen modes and alternative cost, with `sac_outlet` added when its costs give up a creature. A move that declares several kinds matches when one does. The server computes it for the viewer's seat, so every client reads one answer. It is **absent** on a move that keeps today's class, which every reader then classes exactly as before: one that declares nothing (most instants, a row carried on a card instance, an undeclared targeted row), one that declares exactly `value` (a cast's `value_only` covers it; #7816: but it is `false` in the viewer's own combat with an empty stack, where their postcombat main phase is still to come, unless it targets a permanent, counts creatures the fight could remove, or could spend floating mana), and one that declares `remove`, which keeps its windows. A move that declares `animate` or `combat_grant` is also absent at the viewer's own beginning of combat, when no opponent's item is on the stack and nothing else it declares matches (see below). What matches, per kind: `protect`, `survive`, `pump`, `prevent` and `sac_outlet` match an opponent's item on the stack that threatens the viewer, or a combat that involves the viewer. An opponent's item that targets a permanent the viewer controls threatens all five, and so does an untargeted instant or sorcery spell unless its declaration says it misses the viewer (exactly `value`, or a declared `sweep` whose class holds nothing of theirs), and so does an ability that declares a sweep reaching the viewer or an edict. One that targets the viewer threatens `protect`, `prevent` and `sac_outlet`; one that targets a spell or ability the viewer controls, `protect`. A permanent spell threatens nothing, and the viewer's own items never do. A threat under an opponent's item that threatens nothing matches only once that item has resolved (#7173). `restrict` matches in an opponent's upkeep, and while an opponent's spell (a copy included) is on the stack, never for an opponent's ability alone. `graveyard` (split from `restrict`, owner decision Q5) matches while an opponent's spell is on the stack, and while an opponent's spell or ability targets a card in a graveyard, any player's (a reanimation or regrowth trigger, whose target exiling the graveyard leaves illegal, CR 608.2b); it does not match an opponent's upkeep, nor an opponent's ability that targets nothing in a graveyard. A move with `targets_stack` matches while an opponent's item is on the stack. In combat: in declare attackers, when the viewer or a planeswalker or battle of theirs is attacked, or the viewer attacked, `pump` and `combat_grant` match (the other four saving kinds wait for declare blockers unless an opponent's item threatens the viewer: #7111, #7229), and `animate` and `makes_blocker` match only when the viewer is attacked. In declare blockers and the first-strike damage step, `protect`, `survive` and `sac_outlet` match a creature of the viewer's that is blocking or blocked; `pump`, `prevent` and `combat_grant` a creature of theirs that is blocking or attacking; `protect` and `prevent` also an unblocked creature attacking the viewer or theirs; `animate` and `makes_blocker` never. In the first-strike damage step a creature of the viewer's counts for `protect`, `survive`, `sac_outlet` and `prevent` only while a creature it fights is still to deal regular combat damage, an unblocked attacker counts only while it is still to deal regular damage, and `pump` and `combat_grant` need a creature of the viewer's still in danger or still to deal damage (#8347, CR 510.4). In both steps a creature of the viewer's that is blocking or blocked counts for those four kinds only while the creatures it fights could deal it lethal combat damage (#8356). A ninjutsu activation (commander ninjutsu included) is `true` in those two steps while the viewer controls an unblocked attacker, whatever it declares (#6941, ADR 0009's amendment of 2026-12-18): its row declares `survive`, which would match only a blocked or blocking creature there. A cast or activation that would otherwise carry no `answers_now` (it declares `remove` or nothing) is `true` in the viewer's own upkeep when it targets a permanent an opponent controls whose triggered row declares `fires: "opponent_draw"`, such as Sheoldred, the Apocalypse or Smothering Tithe (#7590, ADR 0009's amendment of 2026-12-23): that row fires on the viewer's draw in the next step. In those two steps on the viewer's own turn, an activation whose declared targets are only dealt damage and which declares no kind (Walking Ballista's ping) is `true` at an opposing creature in the fight and `false` at the viewer's own attacker; at a player or a creature outside the fight it is `false` too, and absent while an opposing creature is in the fight, its source has been blocked, an opponent's item is on the stack, or it sacrifices another permanent (#7457). Beginning of combat, the regular combat damage step and end of combat match nothing for combat. `combat_grant` and `animate` matched the viewer's own beginning of combat until the owner decided on 2026-10-31 (#4734) that a manland, a Crew row or a keyword grant must not stop smart auto-pass there every turn. Now a move that declares either one, at the viewer's own beginning of combat with no opponent's item on the stack, carries no `answers_now` unless something else it declares matches, so it keeps the class it had before the amendment (`combat_interacts`): the step is not ticked by default, so it is no stop, and a player who ticks it still stops there through the stops grid. An opponent's item on the stack still matches there as in any step, and animating in the first main phase is a play. A move one of whose targets is a triggered ability the viewer controls that is the top item of the stack (Strionic Resonator or Lithoform Engine copying it, a Stifle of their own) is `true` whatever it declares, and carries `true` even where it would otherwise be absent (#6523). So, with such a trigger on top, is a move one of whose targets is the trigger's source (Otawara bouncing the viewer's Mystic Remora in response to its cumulative upkeep), a move whose `Copies` target slot names another item on the stack the viewer controls (Stella Lee copying the viewer's spell below her trigger), and an activation when the trigger's row is declared to copy the viewer's other activated abilities (Ulalek, Fused Atrocity copying it) (#6999, ADR 0009's amendment of 2026-12-19): nobody chose to put a trigger on the stack, so a client's own-stack auto-pass (`gameplay.autoPassOwnStack`) holds for it while it still passes the viewer's own spell. Under the viewer's own trigger every other match waits, and the move carries `false` until the trigger has resolved, whatever is below it on the stack (#7434, #7859), unless the trigger itself threatens the viewer's permanents. The top is the item with the highest insertion order; with the viewer's own spell, or an opponent's item, on top such a move keeps the verdict it had before. A "Sacrifice this creature: …" move also matches while its creature is a target of an opponent's item on the stack, or is attacking or blocking in declare attackers, declare blockers or the first-strike damage step ([ADR 0142](decisions/0142-declared-answers-on-catalog-abilities.md) owner answer 4). An untargeted activation of the viewer's own permanent whose whole cost is {T}, with or without mana, and which declares nothing but `value`, `makes_blocker` or a pump that isn't until end of turn, is `true` in one more window: the end step, with an empty stack, of the player whose turn comes just before the viewer's (Thermo-Alchemist's ping; #7542, ADR 0009's amendment of 2026-12-23). The permanent untaps in the viewer's untap step, so the activation would be lost. It is not `true` when the permanent won't untap then, or when the row's declaration says it would do nothing on that board; at every other opponent's end step it keeps the verdict it had, absent for a `value` row. An activation with {T} in its cost whose row targets only players and declares nothing or `value` (Loran of the Third Path) follows the same rule: `true` at that end step, `false` in every other window (#7758). An untargeted loyalty ability of the viewer's own planeswalker is `true` at any opponent's end step with an empty stack while that planeswalker has activated none this turn (#7751). When unblocked attackers at the viewer are the only thing `protect` matches, it matches only a card whose text could stop their damage (#7702). All three are ADR 0009's amendment of 2026-12-24. The old flags are unchanged: `interacts`, `combat_interacts`, `combat_defender_only` and `value_only` are set as before, beside this, so a reader that does not know `answers_now` behaves as it did. A reader that knows it reads it first and ignores `interacts`, `combat_interacts` and `combat_defender_only` on that move. In the viewer's own main phase with an empty stack a cast or an activation is a play whatever this says. A `special_action` move carries it in two cases. It is `true` on a foretell or suspend of a card in the viewer's hand, at their own end step with an empty stack, while that hand holds more cards than their maximum hand size (#7547). It is `false` on any special action with no verdict of its own, turning face up included, in the viewer's own declare attackers or declare blockers step with no creature attacking, an empty stack, a main phase still to come and no floating mana; a cast or activation with no verdict is `false` there too (#7991, #8108, #8109). A reader treats a `false` special action as no response and, outside the viewer's own main phase, no play. Every other special action leaves it absent. Per announcement, like `targets_stack`.
  **`idle_hint`** (#1918, omitempty). A player-facing sentence on a legal `cast_spell` move that would do nothing on the board as it stands, for example `"Overloaded, this does nothing right now: there's no spell you don't control."` The move is still legal and the server still accepts it. CR 601.2c only asks a spell for legal targets, and an overloaded spell has none (CR 702.96a). The field is advice, like `cost`, and is never sent back. It is deliberately narrow. Only an alternative cost that turns "target" into "each" sets it, which today means overload. It is set only when nothing matches the clause that cost replaced. That clause is read **without** the targeting restrictions, because "each" is not targeting (CR 702.96b): an opponent's hexproof creature is something an overloaded Cyclonic Rift returns, so with one on the table the hint is absent. It is not a general "this does nothing" detector, and its absence promises nothing.
  **`cost`** (omitempty): `{ life?, phyrexian_life?, loyalty?, counters?: [{ card_id, counter, n }], mana?, hand?, energy? }`. It is the part of a move's price that `params` cannot name, because the engine reads it off the ability rather than off the payload (#74, #547). It is advice about the move, never sent back. `life` is life paid at announce. `phyrexian_life` (#1677, CR 107.4f) is the part of `life` that pays Phyrexian mana symbols instead of mana. It is already included in `life`, and it is in life points, 2 per symbol, where `params.phyrexian_life` counts symbols. It is broken out because it buys nothing: a policy may read a printed life cost as a sign of how much a move does, and life spent on a Phyrexian symbol is the same move at a different price. `loyalty` is a loyalty ability's signed counter delta on the source. `counters` (#625) lists the counters a "remove N counters" cost takes and which permanent they come off. That permanent is often not `source`: Heart of Kiran's alternative crew is paid with a planeswalker's loyalty counter. A policy should price the removal against that permanent, including the whole permanent when the counter is its last loyalty. **`mana`** is a mana cost string the move charges that `params` cannot name, on two kinds of move. On a `declare_attacker` move ([ADR 0080](decisions/0080-attack-taxes.md)) it is the CR 508.1h attack tax, `"{2}"` for an attack into Propaganda: an attack has no printed cost, so without this a bot prices an attack under Ghostly Prison exactly like a free one. On every `cast_spell` move ([ADR 0136](decisions/0136-planning-the-turns-mana.md) §2) it is the **total mana the cast charges** (CR 601.2f), which the card's printed `mana_cost` is not: the printed cost or the alternative cost the move claims (CR 118.9), plus the commander tax (CR 903.8) and the mana of the announced additional costs, with the board's increases and reductions applied, less what the move's delve payment exiles, and with X settled at the move's `x_value`. Tatyova, Benthic Druid cast from the command zone a second time is `"{5}{G}{U}"`; Blaze at X=3 is `"{3}{R}"`; a flashed-back Faithless Looting is `"{2}{R}"`. Phyrexian symbols the move pays with life are left out (they are in `life`), and the rest are written as their coloured half, because the move pays them with mana. A cast that charges no mana says `"{0}"`. It is the cost the server's payment check was run against when it offered the move, so a cast move always carries `cost`. **`hand`** (#1600) is how many cards a "Discard your hand" cost throws away if the move is made now (Lion's Eye Diamond, Null Brooch, Slate of Ancestry). Every other discard names its cards in `params.discard_ids`; this one names none, because the engine refuses ids for it, so without this a bot reads the whole hand as free. It is absent for an empty hand, which pays the cost. **`energy`** ([ADR 0129](decisions/0129-energy-getting-and-paying-it.md) §7, CR 107.14) is the energy counters the move removes from the seat: a "Pay N {E}" activation's N, or N + X for "Pay X {E}" at the move's `x_value`, and on a cast the energy its alternative cost and its replicate payments charge (ADR 0129 PR 4). The params name no amount, so without it a bot reads Aethertorch Renegade's "Pay eight {E}" as free. The move is only offered when the seat has the energy.
  **Capped, twice.** Target and mode expansion is capped at 12 concrete moves per source card (`legal.Options.MaxExpansionPerSource`), so a spell with thirty legal targets ships twelve of them. For a "search your library for up to N" prompt, and for a `choose_cards` prompt, that budget is spread ACROSS pick sizes rather than spent smallest-first, so a card that fetches a pair still offers pairs when the library holds more matching cards than the cap (#544), and a "discard two unless you discard a creature card" prompt still offers pairs when most single cards break its rule (#624). On top of that the wire projection caps the whole list at 48 moves: past that it *degrades* rather than truncates, keeping the first move of every `(source, kind, targets_stack, has_targets, interacts, combat_interacts, combat_defender_only, value_only, answers_now)` tuple, with `answers_now`'s absent, `false` and `true` kept apart, and dropping only the alternatives. `targets_stack`, `has_targets`, `interacts`, `combat_interacts`, `combat_defender_only`, `value_only` and `answers_now` ride in that key, not just `(source, kind)`, so a capped board still keeps a modal card's counter mode alongside its non-counter mode, and an ability's targeted mode alongside its untargeted one, rather than silently keeping only one. The invariant a client may rely on is therefore **"every card that has a legal move is represented by at least one entry"** — never "this is the complete set of targets". Targeting UI reads `CardView.legal_targets`, not this field. Since [ADR 0122](decisions/0122-an-agent-at-the-table-a-local-mcp-seat.md) neither cap is silent: `legal_moves_truncated` says when the wire cap dropped an alternative, a [`legal_moves_request`](#legal_moves_request-client--server--adr-0122-61) returns the list before it, and [the cut report](#the-cut-report-adr-0122-62) says which cards the enumerator's own caps cut and by how much.
  **`value`** ([ADR 0122](decisions/0122-an-agent-at-the-table-a-local-mcp-seat.md) §6.2, omitempty): `{ kind, min?, max? }`, on a move whose answer is an open set the rules state rather than one point of it. Only two answers are: `kind: "card_name"` on every answer to a `choose_card_name` prompt, whose `params.card_name` may be any card name (CR 201.2) — the server validates a free one as it does a person's: trimmed, non-empty, at most 200 characters (`kind: "creature_card_name"` in its place on a prompt with `creature_card_name: true` (#6097): the name of any creature card, checked against the card database; no `value` at all on a prompt with a closed vocabulary (S8-03), whose answers are only the names offered); `kind: "word"` on every answer to a `choose_word` prompt (S8-35), whose `params.word` may be any answer the prompt takes (an artist the card database credits, or a letters-only word of its length); and `kind: "x"` on a `cast_spell` or `activate_ability` move whose `params.x_value` may be any whole number from `min` to `max`, both present. The move offers `max`. Every value in the set is accepted with the move's other `params` unchanged, which is why an X fixed by something else in the move — a target count, a "mana value X or less" target, a division, a sacrifice or tap count, a delve or waterbend payment sized to it — carries no `value`. Advice about the move, like `cost`; never part of the payload.
- **LegalActionsView** ([ADR 0105](decisions/0105-legal-action-highlights.md), #1789, omitempty): `GameView.legal_actions` is `{ pass?, sources?: { [instance_id]: { kinds, moves, abilities?, mana_abilities?, special_actions?, zones?, faces?, attack_targets?, exert_on_attack?, blocks?, cast_idle_hint?, truncated? } } }`, a per-card digest of the viewer's own legal moves. It is what the client's legal-action highlights read: which of your cards you can do something with right now, and what.
  **Built from the uncapped list.** The server folds the enumeration into the digest **before** the 48-move wire cap degrades `legal_moves`. One enumeration feeds both fields, so they cannot disagree about whether a card has a move. The digest also stays exact past the cap, down to the ability row: a board whose `legal_moves` keeps one move per `(source, kind, targets_stack, has_targets, interacts, combat_interacts, combat_defender_only, value_only, answers_now)` still lists every live ability ref, zone and face here.
  **Fields.** `pass` is `true` when the list holds a `pass_priority` move; a defender declaring blockers holds no priority and has none. `sources` is keyed by card instance ID; each entry says:
  - `kinds`: the distinct move kinds for the card, in enumeration order (`land`, `cast`, `activate`, `mana`, `special_action`, `attack`, `block`). Never `pass`, `choice`, `mulligan` or `opening_roll`; choice, mulligan and opening-roll answers are not digested, because their surfaces read `pending_choices`, the mulligan window and `opening_roll`.
  - `moves`: how many moves in the uncapped list involve the card.
  - `abilities`: the ADR 0093 `ref` of each live `activate_ability` row. It joins to `activated_abilities[].ref` or `zone_abilities[].ref` on the same card in the same frame.
  - `mana_abilities`: the same for `activate_mana_ability`, joining to `mana_abilities[].ref` or `zone_mana_abilities[].ref`. A basic land's intrinsic ability is `land:<colour>`.
  - `special_actions`: the live special-action kinds (`foretell`, `suspend`, `turn_face_up`, `plot`, and since S8-25 `cast_as`, `cast_as_chosen`, `play_as_basic_land`).
  - `zones`: the `from_zone` of each cast or land move (`hand`, `command`, `graveyard`, `exile`, `library`, `outside`, `battlefield`).
  - `faces`: the printed faces the card's cast moves cast (0 is the front).
  - `attack_targets`: the players, planeswalkers and battles the creature may attack.
  - `exert_on_attack` ([ADR 0130](decisions/0130-exert.md) §5, omitempty): `true` when the creature may be exerted as it attacks right now (CR 701.43d). The enumerator then offers each of its attacks twice, the plain `declare_attacker` and the same one with `"exert": true` (labelled "… and exert it (it won't untap during your next untap step)"), so this card's `moves` counts both. The client offers the choice from this field and never from oracle text.
  - `enlist_on_attack` (#5658, omitempty): the instance IDs of the creatures this creature may enlist as it attacks right now (CR 702.154a). The enumerator offers each of its attacks once more per listed creature, as a `declare_attacker` with `enlist: "<uuid>"`. The client offers the choice from this list and never from oracle text.
  - `blocks`: the attackers the creature may block. A grouped block (the two creatures a menace attacker takes, #750) is one move with the first blocker as its `source`, but every creature in the group gets an entry, and the move counts toward each one's `moves`.
  - `truncated` ([ADR 0122](decisions/0122-an-agent-at-the-table-a-local-mcp-seat.md) §6.2): the enumerator's cuts for this card, each `{ cap, omitted, at_least? }` as in [the cut report](#the-cut-report-adr-0122-62) (no `source`: the key is the card). Absent when nothing was cut, which is nearly every card. `moves` counts what survived the caps; this says the card has more, and a `legal_moves_request` naming the card returns them.
  - `cast_idle_hint` (#1918): present only when **every** cast move for the card carries an `idle_hint`, and set to the first one. The card is castable, but no cast it has would do anything right now. The client draws a muted ring and shows the hint as the tooltip. If any cast lacks the hint (Counterflux's targeted half with a spell to point at, say), this field is absent and the card highlights as an ordinary castable card.

  Every list is de-duplicated and in enumeration order. Sources are written in enumeration order too, not sorted by ID.
  **Own seat only, always**, by the same construction as `legal_moves`: the server builds one digest per seat into an unexported map, and `FilterViewFor` hands back only the viewer's own. The admin (empty viewer ID), spectators and replay readers get none, and the unfiltered `GameView` carries none. It reveals nothing `legal_moves` does not already give the same viewer.
  **Absent means "no information".** The field is present only while the seat owes a decision in which it can do something (priority, a combat declaration), and costs 0 bytes on every other frame. A frame whose only moves are choice or mulligan answers carries no digest either. A client must read an absent digest as "highlight nothing", never as "nothing is legal", and must not dim anything because of it. On the busiest four-player priority frame the tests measure, it is about 1.6–2.2 KB, against a 4 KiB budget (`TestLegalActionsFrameBudget`).
- **PendingChoiceView — #742 additions:** `kind` may be `choose_color` ("choose a color", CR 105.4). `color_options` carries the legal colours (a subset of `W`/`U`/`B`/`R`/`G` — "a color other than blue" is four entries; colorless is not a color and is offered by one prompt only, see #5650 below); the answer is `resolve_choice { choice_id, color }`. **#780:** such a prompt also carries `color_purpose` — `"mana"`, `"benefit"`, `"harm"`, `"filter"` or `"protect"` — the card's own declaration of what it will do with the colour it is handed. Public (it is a reading of the card's printed text) and present on `choose_color` only. It exists because every one of the five colours is a legal answer, so nothing else on the prompt distinguishes a good one. **#986:** it now drives three things rather than one — the bot seat's policy scores by it (`aiseat/heuristic`), the ORDER of `color_options` is ranked by it server-side (see the addendum below), and the client's picker WORDS itself from it (`colorPromptCopy` in `client/src/lib/manaPick.ts`): "Everything of the color you choose is hit, including your own permanents" for `harm`, "This produces mana of the color you choose" for `mana`. A prompt with no declared purpose keeps the neutral wording, and so does a purpose a client does not recognise — a card the catalog has not annotated must read as vague, never as the wrong question. A `mana_pick` may now carry `color_amounts?: { [color]: int }` — "N mana of any one color" (Gilded Lotus) is one pick that adds that many tokens of the picked colour, and the amount may differ per colour (Nyx Lotus adds your devotion to the colour you pick). A colour missing from the map adds one; the field is absent on ordinary picks. **#2558:** an "N mana of different colors" activation (Firemind Vessel) answered without colours up front queues ONE `mana_pick` that is answered N times: after each answer the entry stays in the queue under a NEW `id`, with the answered colour removed from `color_options` and named in `reason` ("… — color 2 of 2 (not white)"), and no mana is added until the last answer, when all N arrive together. Answering a colour already chosen is refused.
- **PendingChoiceView — ADR 0127 additions (automatic answers, #1961):** a prompt that can take a standing answer carries `auto_answer_key` (opaque, derived by the server: the catalog row that asked, then the prompt's kind and ordinal; a prompt asked from the branch of an answered one extends that one's key), `auto_answer_card` (the asking card's name) and `auto_answer_prompt` (the question) — the display copies the client keeps beside the rule in Settings. `asked_by_hand` (`"no_mana"`, `"empty_library"`, `"loop"`, `"undone"`, `"controlled"`, `"changed"` or `"hidden"`) marks a prompt that has a rule but is asked anyway, and says why: "Always pay" that auto-pay cannot cover (CR 118.3), "Always" with an empty library, the CR 732 loop notice, an automatic answer the chooser undid, a chooser another player controls ([ADR 0167](decisions/0167-controlling-another-players-turn-emrakul-the-promised-end.md) §4: the rule is theirs, the decision is not), or, for a remembered trigger order (#3016), a batch whose rows no longer match its key (`changed`) or one with a source now face down or in a hidden zone (`hidden`). Such a prompt is never answered automatically afterwards. All four are omitempty and **the chooser's alone**: `FilterViewFor` clears them for every other seat and spectators. **Covered** are a `pay_unless` paid in mana only, with no X or Phyrexian symbol, that guards no spell and is owed in no step; a `trigger_prompt` whose ability has no target clause, no modes and no trade and is not a miracle reveal; and a `confirm` with the default Yes / No labels and no `life_cost`. Every other prompt — ward, Mana Leak, an upkeep pay-or-else, echo, a discard or sacrifice payment, a waterbend, a targeted or modal trigger, a cast, a life payment, every pick, `commander_return` — has no key and is always asked.
- **Automatic answers** ([ADR 0127](decisions/0127-answering-repeated-prompts-for-you.md) §4, #1961): after every commit (an action, a bundle, a lobby step), the room answers, one commit each, every open prompt whose chooser is a human seat still in the game with a rule for its `auto_answer_key`, in queue order, while the opening roll and the mulligan are over and no `loop_notice` stands. Each answer is a commit of its own: its own `seq`, replay line and undo entry, stamped with the **chooser** and exempt from their undo budget, so the chooser may `undo` it while it is the top entry. Undoing it reopens the prompt with `asked_by_hand: "undone"`. Only the last frame is broadcast, so a client sees `seq` jump by one per automatic answer. "Always pay" pays only when auto-pay can cover the cost from the floating pool and the auto-tapper (with strict payment it spends real mana or nothing), and the prompt is asked by hand otherwise. An automatic answer is not a player decision, so it does not restart the CR 732 loop run. It works with no socket connected.
- **PendingChoiceView — a trigger's announcement in turn order (#7468):** a triggered ability's prompt (its "you may", modes, targets, or a doubler's additional taps) is left out of `pending_choices` while a player earlier in APNAP order still has one open, and an answer sent for it is refused. It appears once the earlier players have answered, and goes again if one of them gets another. See ADR 0018's 2026-12-23 amendment. While someone waits, GameView's `trigger_turns?: { choosing, waiting[] }` names the seat whose abilities are being announced and the seats after it in turn order; every viewer gets the same.
- **PendingChoiceView — #752 additions:** `trigger_prompt` and `pick_target` may carry `doubled_by?` and `doubled_by_name?`, identifying the public permanent whose effect caused this additional trigger under CR 603.2d. The fields are omitted when no trigger doubler applies; they do not change the choice response payload.
- **PendingChoiceView — ADR 0197 §10 additions (#2731):** a `trigger_prompt` may carry `no_gain?: true` when the ability that asks declares when "yes" helps and, on the board it resolves on, it does not (Arni Brokenbrow's new base power would be no higher than its own, or Arni has left). The client warns and the bot declines; the answer is still the player's, and both answers stay legal. The prompt of an activated ability's "you may" is otherwise the trigger's: `reason` is its question, `source` the ability's source, and its `auto_answer_key` names the activated row (`<catalog key>|activated|<label>`), covered when the row has no target clause and no modes.
- **PendingChoiceView — #4877 addition:** a `trigger_prompt` may carry `subject?: CardView`, the one card its question is about, when the asking ability declares it (`game.TriggerOptionalPrompt.ShowSubject`): the creature card Lazav, Dimir Mastermind would become a copy of, the creature that entered for Cream of the Crop, and (#7487) the card a "that card" or "it" means when it is the triggering event's: the card Currency Converter would exile after a discard, the creature Nightmare Shepherd, Brenard, Myrkul, Mimic Vat or Yedora would exile or return after it died (`effects.OptionalAboutIt`). It is set only while that card is face up in a public zone (graveyard, exile, battlefield, command zone), so it never shows what a viewer could not already see; a card in a hand or a library, or a face-down card, gives no `subject`, and the prompt reads as one without it. The client shows the card in the yes/no dialog so several prompts at once can be told apart. Additive and omitted on every other prompt; it does not change the response payload, and "yes" still acts on exactly that card. **#6715:** an `option_pick` may carry the same `subject?` when its card names the one permanent the question is about (`game.OptionPickPrompt.Subject`): the creature Liliana of the Dark Realms' −3 targets, asked "+X/+X or -X/-X". Same public-zone rule; the bot reads it to choose the sign by the creature's controller. **#6764:** Merrow Reejerey's and Gandalf the Grey's "tap or untap that permanent" carries it too, so the bot taps an opponent's permanent and untaps its own.
- **PendingChoiceView — #7552 addition:** "what does it attack?", asked for a creature put onto the battlefield attacking (CR 508.4), is an `option_pick` with `control_purpose: "attack"` (Arthur, Marigold Knight; Winota, Joiner of Forces) or an `entry_attack_target` (Kira Nerys, Firebrand). Each `pick_options` entry names its defender: `player` for a player, the one card in `cards` for a planeswalker or battle. The prompt carries the attacker as `subject`. A face-up card in a public zone goes to every seat, as above; one still in a library or a hand goes to the chooser alone, and only if the chooser has seen it. It is absent when the attacker does not exist yet (a token). The answer is unchanged.
- **PendingChoiceView — #7553 addition:** a "secretly choose an opponent" `option_pick` carries `control_purpose`: `"defense"` when the card then answers that player's attack on the chooser (Stalking Leonin, Guardian Archon), `"harm"` when it turns their spell back on them (Emissary of Grudges). It is a reading of the printed text, the same whoever is chosen. The answer itself is on no view and in no event until the reveal.
- **PendingChoiceView — #6764 addition:** a `retarget` prompt (CR 115.7) carries `retarget_item?: string`, the stack item whose target is changing, and `retarget_slot?: number`, which of its targets is asked about. The item is on the stack, so both are public. Additive and omitted on every other prompt; the response payload is unchanged. The bot reads them to weigh the new target against the one the item has now.
- **PendingChoiceView — #3817 addition:** a trigger's `pick_target` may carry `shared_target_key?`, an opaque string naming the trigger as card and ability (the source's catalog key, the triggered row and the clause asked; [ADR 0127](decisions/0127-answering-repeated-prompts-for-you.md), 2026-10-15 amendment). Every copy of one card shares it; two abilities or two clauses do not. The client offers "Same target for all N <card> triggers" over the prompts that share it and are for the same player. On the chooser's view only, and omitted for a trigger with no catalog identity or a face-down source. It does not change the response payload.
- **PendingChoiceView — #744 additions:** `kind: "coin_call"` carries `coins` (one by default), optional `allow_stop`, `wins` (wins so far), and `max_useful_wins` (a bot hint, zero means unspecified). The chooser answers `resolve_choice { choice_id, call: "heads" | "tails" | "stop" }`; `stop` is legal only when offered. One call covers every coin in that instruction. Illegal calls leave the prompt and random stream untouched. Undo rewinds the stream: changing the call changes the displayed faces, not whether those flips win.
- **PendingChoiceView — controlling another player ([ADR 0166](decisions/0166-controlling-another-player-word-of-command.md), CR 723):** a prompt owed by a player another player controls arrives with `chooser` set to the controller, who answers it, and `on_behalf_of` set to the player who owes it. The controller answers with the usual payload, sent as themselves; the server runs it as the controlled player, and refuses every action from the controlled player but `concede` (CR 723.5, 723.6). `kind: "controlled_play"` is Word of Command's forced play: `from_player` is the controlled player and `options` / `eligible` the one card, chosen from their hand. It blocks the table and holds Word of Command's resolution open. It is answered by a `cast_spell` sent with `player` set to the controlled player and `controlled_play` set to the prompt's id: the card is cast (or, a land, played) as that player during the resolution (CR 608.2g), ignoring the timing its type imposes, with mana from that player's lands and pool only, and nobody receives priority after it. `force_cast` is ignored. The other answer is `resolve_choice { choice_id }` with no cards, "it can't be played", refused with `bad_request` while the card can be played. The controller's `legal_moves` list every way of making the play, each carrying `controlled_play` (the prompt's id); the 48-move cap never folds these. **Cipher, paradigm, cascade and discover (#4243):** the same prompt carries their cast. For cascade (`may_cast_keyword: "cascade"`) and discover (`"discover"`) `options` is the one exiled card (a real card in exile, face up), and `accept_label` / `decline_label` word the two answers ("Cast it free" / "Put it on the bottom" or "Put it into your hand"); the decline is the keyword's own (the card goes where not casting it sends it, and the cards the walk passed over go to the bottom of the library). Cipher's and paradigm's copies are offered the way a `CopyAndCast` copy is. **Rebound, suspend, madness, exile-until, paid-or-else and free-or-hand (#4250):** the same prompt carries their cast, over the one real card on offer, with `may_cast_keyword` naming the rule (`rebound`, `suspend`, `madness`, `exile_until`, `paid_or_else`, `free_or_hand`) and `accept_label` / `decline_label` the two answers ("Leave it in exile", "Put it into your graveyard", "Put it on the bottom", "Put it into your hand", or the consequence a `paid_or_else` decline names). The card is in exile, or for `free_or_hand` from Ziatora's Envoy's look on top of the chooser's library, where the knower filter drops it from `options` and `eligible` for every other viewer. A madness cast is priced at the madness cost and a `paid_or_else` cast at the card's own cost, paid in the cast; the others are free. The decline is the keyword's own: the card stays in exile (rebound, suspend, the keeping exile-until form, paid-or-else, which then runs its "if you don't"), goes into its owner's graveyard (madness), to the bottom of the library with the cards the walk passed over (exile-until), or into the hand (free-or-hand). **Play a land or cast a spell from the top (#4697):** Ziatora's Envoy's "you may play a land or cast a spell with mana value N or less from the top of your library" over a card that gives more than one answer (a Town, land // sorcery Adventure, with a land drop left and an Adventure that fits; a modal double-faced card with a spell face that fits and a land face; a pathway, two land faces) is the same prompt under `may_cast_keyword` `play_or_free_or_hand`, with `accept_label` "Play or cast it" and `decline_label` "Put it into your hand". Besides the capped free cast of each spell face that fits, it takes a land play of each land face that can be played now: a `cast_spell` with `resolution_cast` set to the prompt's id and `face` naming the land face (`from_zone: "library"`). The land enters with that face up and uses the turn's land drop (CR 305.2b, 712.12); with no land drop left the play is refused with `bad_request` and the prompt stays open. The chooser's `legal_moves` list one such move per playable land face (`kind: "land"`, labelled "<source>: Play <face>") beside the casts and the decline. Declining puts the card into the hand. A card with one answer keeps the single prompt it had (`play_or_hand` or `free_or_hand`). **The exile forms (#6091):** Djinn of Wishes' "reveal the top card of your library. You may play that card without paying its mana cost. If you don't, exile it" asks the same three offers, uncapped, under `free_or_exile` (the free cast), `play_or_exile` (the land play, a `may_cast`) and `play_or_free_or_exile` (the combined offer, which takes the same land plays), each with `decline_label` "Exile it". Declining, or a free-cast grant that closes on the holder's next `pass_priority`, exiles the card from the library instead of putting it into the hand; everything else is as the hand form. The card is revealed, so these prompts are public. **An effect's own "you may cast it" (#4250, part 2):** the same prompt carries the casts a resolving spell or ability offers over cards it names, under `may_cast_keyword` `hand_cast` (a spell from the chooser's hand, free: Buster Sword, the Expertises, Aetherflux Conduit, The Great Synthesis), `free_cast` (a card in exile, a graveyard or a library, free: Etali, Torrential Gearhulk, Aetherworks Marvel, the Sieges, and the card Guile exiles instead of countering, #4286) or `paid_cast` (the same at the price its permission names: the card's mana cost, energy, or a discard). `options` may hold several cards; `decline_label` says where an uncast card stays ("Keep it in your hand", "Leave it in exile", "Leave it in the graveyard", "Put them on the bottom"). A hand card's options are the chooser's own hand, dropped from every other viewer's copy by the knower filter, and its casts in `legal_moves` are the free one only (`alternative_cost: "granted-cost"`, or the card's own claim): a hand candidate's `cast_spell` through the prompt is held to that claim whatever the client sends. "Cast a spell" offers are spent by the one cast; "any number" offers stay open after each cast until the chooser declines or none is left. A land is never on such an offer. **Out of another player's hand (#5457, Extract Brain):** a `free_cast` offer may name cards in ANOTHER seat's hand that the chooser has looked at, with `decline_label` "Leave it in their hand". Its `options` reach the chooser (and the hand's owner) and are dropped for every other viewer; its casts in `legal_moves` are `cast_spell` with `from_zone: "hand"` and the claim (`alternative_cost: "granted-cost"`), and the server finds the card in the hand that holds it. A `cast_spell` naming a card in a hand that is not the sender's is refused unless a permission of the sender's names that card and the cast claims it, so it is never cast at its printed cost and never after the offer closes. A revealed-hand pick with `pick_destination: "keep"` (Word of Command's) leaves the chosen card in the hand, and its hand was looked at by the chooser alone rather than revealed.
- **PendingChoiceView — casting a card while searching your library (#6216, CR 608.2g):** a `search_library` prompt carries `search_castable`, the cards of the searcher's own library they may cast right now because they are searching it ("While you're searching your library, you may cast this card from your library", Panglacial Wurm). Chooser-only, like `options`; absent while the search is undecided, asking which zones it searches, or searching another zone only. Each is cast with a `cast_spell` sent with `from_zone: "library"` and `search_cast` set to the prompt's id: the card is cast during the resolution with strict payment (`force_cast` and `paper_payment` are ignored; `auto_tap` may tap any mana source), ignoring the timing its type imposes, and nobody needs or receives priority for it. The search prompt then stays open with the card taken off its `options`, and is answered as usual. S9-13 (#6479): it also lists a card with **reverse miracle** (Sunimret: "If this card is on the bottom of your library as you begin searching it, you may cast it by paying its reverse miracle cost") when that card was the bottom card of the searcher's library as the search began and is still in it; the same `cast_spell` with `search_cast` casts it, and the server pays its reverse miracle cost (the alternative cost `reverse-miracle`) whatever `alternative_cost` says. From anywhere else the card costs its mana cost.
- **PendingChoiceView — activating an ability while searching your library (S10-17, #6479):** a `search_library` prompt carries `search_activatable`, chooser-only: rows `{ card, ability_index, label, return_options? }` for abilities of cards in the searcher's own library that read "Activate only while searching your library" (Panglacial Shinobi's library ninjutsu), among the cards the search can see. Each is activated with `activate_ability` carrying `search_activate: <the prompt's id>` (no priority needed, as `search_cast`), the `source_card_id` and `ability_index`, and, for a cost that shuffles or returns a permanent, one of `return_options` in `return_ids`; mana auto-taps with `auto_tap`. Refused with `this ability can be activated only while you're searching your library` outside such a search (an `activate_ability` without `search_activate` is refused the same way). The ability goes on the stack above the resolving item and the prompt stays open; a permanent of the searcher's shuffled into the searched library joins `options` when the search's criteria admit it.
- **PendingChoiceView — scrycast (S9-13, #6479, CR 608.2g):** a `scry` prompt over the chooser's own library carries `scry_castable`, the cards among those being scried that have scrycast (Biting Remark: "If you see this card while scrying, you may reveal it and cast it by paying {0}"). Chooser-only. Each is cast with `cast_spell` `{instance_id, from_zone: "library", scry_cast: "<the prompt's id>"}`; the server pays its scrycast cost (the alternative cost `scrycast`) whatever `alternative_cost` says, waives its type's timing (the cast is made during the resolution that is scrying), and refuses any other card or prompt. The spell goes on the stack (revealed), and the same prompt stays open with the card gone from its `options`. From anywhere else the card costs its mana cost. A fateseal is not a scry and carries none.
- **PendingChoiceView — casting a copy during a resolution (#2947, CR 707.12, CR 608.2g):** `kind: "resolution_cast"` is an effect that made copies of cards ("copy it. You may cast the copy") still resolving while its chooser decides. `options` and `eligible` are the copies still on offer, face up in exile or a graveyard; `reason` names the source. It blocks the table and holds the resolution open, and passing priority is refused while it is open. It is answered by a `cast_spell` sent with `resolution_cast` set to the prompt's id: the copy is cast during the resolution, at its offer's price, with strict payment (`force_cast` and `paper_payment` are ignored), and nobody needs or receives priority for it. Each cast takes its copy off the prompt; the prompt goes once none is left. The other answer is `resolve_choice { choice_id, card_ids: [] }`, "cast no more of them", which is always legal; any other card list is refused with `bad_request`. The chooser's `legal_moves` list every way of casting each copy, each carrying `resolution_cast` (the prompt's id), plus the decline; the 48-move cap never folds these.
- **PendingChoiceView — #804 additions (CR 732):** `kind: "loop_shortcut"` is the loop breaker's shortcut proposal, queued to the controller of the repeating ability at the moment `GameView.loop_notice` goes up. `reason` carries the ability's label (`"<card> — <ability>"`), `loop_count` is how many times it has already resolved this turn, and `loop_max_iterations` is the largest answer the engine accepts (1000). The chooser answers `resolve_choice { choice_id, iterations }` — the table then resolves that ability exactly `iterations` more times with the notice down and automatic passing live, and the breaker raises the notice and re-offers the prompt on the last of them. `iterations: 0` is "stop here": the prompt clears and the table stays exactly where the breaker left it, notice standing and automatic passing suspended. The dispatcher routes this kind **by the pending choice's `kind`**, since its whole payload is an integer whose most meaningful value is the zero value. Unlike the `loop_notice` it belongs to, this prompt **blocks the table** — `advance_step`, `pass_priority` and `pass_turn` are refused while it is open (ADR 0018 §6), because the shortcut is proposed with the loop's trigger still on the stack. It is never queued to a seat that has left or been eliminated.
- **Demonstrated loops — ADR 0193 additions (CR 732.2):** `GameView.loop_recording` (omitempty) is the loop a player is recording, has recorded or has proposed: `{ recorder, status, steps, stopping?, name?, net?, iteration?, max_iterations, count?, end?, shortened_by? }`. `status` is `"armed"` (#4736: asked for where the recorder could not begin, partway through a resolution or while another seat held priority; it begins at their next priority with nothing open, and `steps` is 0), `"recording"` (the iteration is being played by hand; `steps` counts the actions recorded so far, and `stopping: true` means the recorder asked to stop without priority, so the closure check runs at their next priority with nothing open), `"ready"` (it closed: `net` is one iteration's net change as a sentence, e.g. `"P1: +3 {C}, library -1"`, and `iteration` its steps, `[{ actor?, label }]`, for the propose modal) or `"proposed"` (`count` more iterations are proposed, `end` is `{ iteration, step }`, the current ending point, and `shortened_by` the seat that last moved it). `name` is the loop as the log names it, from the steps' public sources (`"Basalt Monolith ⇄ Rings of Brighthearth"`), and `max_iterations` the cap on `count` (1000). Public and identical for every viewer; it names no card in a hidden zone. Absent when no loop is recorded, and gone again after the replay, a discard or a cancel. **`kind: "loop_proposal"`** is CR 732.2b's question, queued to each other seat still in the game, one at a time in turn order after the proposer. It **blocks the table** like `loop_shortcut`. Its `loop_proposal` field is `{ proposer, name?, count, end, net?, steps: [{ actor?, label }], choice_points? }`: the iteration's steps in order (`label` reads as the log would, `"P1 activates Basalt Monolith"`), and `choice_points`, the indices of the steps that are the chooser's own — the places they may shorten to. It is answered with `resolve_loop_proposal`, not `resolve_choice`. The enumerator offers every seat an always-legal accept first and, to a seat that is not a bot, a shorten to its first choice point in iteration 1; a bot seat is offered only the accept. The four recording verbs are enumerated (move `kind: "loop"`) only for an agent seat (`is_agent`) holding priority: `loop_record_start`, then `loop_record_stop` (not while `stopping`) and `loop_record_cancel`, then `loop_propose` with counts 1, 10, 100 and 1000. The server accepts `loop_record_start` outside those windows too; the enumerator leaves it out there so a window with nothing else to do is not made a decision. `loop_propose` still needs priority with no prompt open (CR 732.2a): a ready recording whose recorder does not hold priority waits, and the client says "propose when you next hold priority". A bot seat never records. A replay writes one `loop` log line however many iterations it ran (`"P1 repeats Basalt Monolith ×500: P1: library -500"`, with `(shortened by …)` or `(stopped after k of N: <reason>)` when it ended early); the per-step lines of the replay are folded away, while the engine's events still fire, so triggers and tallies see every iteration.
- **PendingChoiceView — #568 additions (CR 608.2):** `kind: "option_pick"` is "choose one of the following", asked while a spell or ability RESOLVES and frequently addressed to a seat that is not the effect's controller — Torment of Hailfire's "lose 3 life unless that player sacrifices a nonland permanent of their choice or discards a card", and the pile a Fact or Fiction chooser takes. `pick_options` carries one entry per branch in the card's printed order: `{ label, cards?: CardView[], life_cost?: int, player?: uuid, mana_cost?: string }`.
- **Modes "that hasn't been chosen" — #1749 additions ([ADR 0097](decisions/0097-modes-that-havent-been-chosen.md)):** a `mode_pick` prompt may carry `mode_used_options?: string[]`, `mode_used_indexes?: int[]` and `mode_not_chosen?: "this_turn" | "ever"`. The two lists are the bullets this object's ability has ALREADY chosen ("choose one that hasn't been chosen this turn" — Gala Greeters, Monument to Endurance; "choose one that hasn't been chosen" — Silent Hallcreeper), in printed order, parallel to each other. They sit BESIDE `mode_options` / `mode_indexes` rather than inside them, so `mode_indexes` still means "what may be answered": a client merges the two by index to show every bullet, renders a used one disabled with "already chosen this turn" or "already chosen" (from `mode_not_chosen`), and never sends one — the server refuses it with `bad_request` and leaves the prompt open. A prompt's offer can SHRINK while it is open: when several instances of one ability are waiting at once, answering one takes its bullet off the others, and an instance left with nothing to choose is withdrawn from `pending_choices`. The same restriction on an activated ability shows on `activated_abilities[i].modes`: `modes.not_chosen` is `"this_turn"`, `"ever"` or (S8-27, "choose one that wasn't chosen during your last combat") `"last_combat"`, which `mode_not_chosen` also carries and a client words as "already chosen", and `modes.options[j].used: true` marks a bullet already chosen, read from the memory the activation gate refuses from — `activate_ability` naming a used bullet is `bad_request` with nothing paid. All the new fields are absent for every other modal card. A spell never carries them.
- **What each bullet does — #4674 ([ADR 0065's 2026-11-03 amendment](decisions/0065-modal-and-multi-target-clauses.md#amendment-2026-11-03-a-mode_pick-carries-its-bullets-and-the-heuristic-prices-them-4674)):** a `mode_pick` prompt may carry `mode_bullets?: ModeOptionView[]`, parallel to `mode_options` / `mode_indexes`: one entry per offered bullet, the shape of a modal card's `modes.options[i]` (`label`, `purpose?`, and for a targeted bullet `target_mode`, `legal_targets` and `clauses?`, each with its clause's `harmful` flag). The targets are the trigger's own, judged as the prompt is, so they are what the following `pick_target` offers. Only the chooser's copy carries it, as a card's `legal_targets` go only to the asking seat (#1172); it is absent for everyone else and for a prompt whose ability could not be found. It is for a bot's pricing; the browser does not read it.
- **An opponent chooses the mode — #5771 additions ([ADR 0065's 2026-11-19 amendment](decisions/0065-modal-and-multi-target-clauses.md#amendment-2026-11-19-an-opponent-chooses-the-mode-5771), CR 700.2e):** `CardView.modes.chosen_by_opponent?: bool` marks an "An opponent chooses one —" spell (Fatal Lore, Library of Lat-Nam, Misfortune). Its `cast_spell` names no `modes` and no `targets` (either is refused with `bad_request`); the client opens no mode picker. The server parks the cast before anything is paid and asks, in order: the caster which opponent, with an ordinary `option_pick` of seats (only when more than one could choose); that opponent the mode, with an ordinary `mode_pick` whose `mode_chosen_for?: string` names the caster and `mode_spell_name?: string` the spell (its card is still in the caster's hand while the cast waits; a spell is public from CR 601.2a); then the caster the chosen bullet's targets, one `pick_target` each with no `chosen_for`. The last answer pays and puts the spell on the stack. Only the named opponent can answer the `mode_pick` (an answer from anyone else, the caster included, is refused), and its `mode_bullets` are judged with that opponent as "that player". If that opponent leaves, the prompt passes to another opponent (CR 800.4g), never the caster; if the caster leaves, it is withdrawn. Both new prompt fields are absent on every trigger's own `mode_pick`.
- **Which mode a target is for — #7256 addition:** a modal trigger's `pick_target` prompt may carry `target_mode_label?: string`, the oracle bullet of the chosen mode the target is for (Venser, Fervent Forger's "Create two tokens that are copies of target permanent an opponent controls. …"). `reason` is only the target clause ("target permanent an opponent controls"), which does not say what happens to the pick. Absent for an ability with no modes and for a pick that is not a trigger's target.
- **Pawprint modes — #4786 additions ([ADR 0065, 2026-11-02 amendment](decisions/0065-modal-and-multi-target-clauses.md#amendment-2026-11-02-pawprint-modes-choose-up-to-five-p-worth-of-modes-4786), CR 700.2i):** `CardView.modes.pawprints?: int` is a pawprint spell's budget ("Choose up to five {P} worth of modes" is 5) and `modes.options[i].pawprints?: int` each bullet's printed {P}. A `cast_spell` whose `modes` spend more {P} than the budget, a repeated mode counted again, is refused with `bad_request` before anything is paid. `modes.max` is the budget too, since every bullet spends at least one {P}, and `modes.min` is 0. Both fields are printed text, so they are on the public copy. Absent for every other modal card; only a spell carries them.
- **Modes that total exactly N — S9-12 additions (#6479):** `CardView.modes.exact_total?: true` is "Choose any number of modes that total exactly 4" (Pick Your Poison). `modes.pawprints` is then the total and each `modes.options[i].pawprints` the number printed in brackets before the bullet ("[2]"), not a {P} count. A `cast_spell` whose chosen weights, a repeated mode counted again, add up to more or less than the total is refused with `bad_request` before anything is paid. `modes.min` is 1 and `modes.max` the total. Printed text, so on the public copy; absent for every other modal card.
- **Named-choice cost branches — S9-12 additions (#6479):** an either/or additional cost (`additional_cost.branches`, ADR 0100 §2) may be a named choice that pays nothing: Main Event Horizon's "choose A through M or N through Z" is two branches whose `label` is the choice and which carry no payment fields, both `payable`. The chosen index rides `cast_spell` as `cost_branch`, required as for any branched cost. No new field; the client's branch radio shows them as it shows any branch.
- **An offer's exile-a-permanent half — S9-12 additions (#6479):** `CardView.alternative_costs[i].exile_permanent_label?: string` and `exile_permanent_options?: LegalTargetsView` are an alternative cost's second, battlefield component (Lunar Hatchling's "Escape—{4}{G}{U}, Exile a land you control, Exile five other cards from your graveyard"), in the shape the additional cost's fields of the same names have. With that offer claimed, the picks ride `cast_spell` as `exile_permanent_ids`, beside the offer's own `alt_cost_ids`; a claim that names none, or a permanent the clause refuses, is `bad_request`. An offer nothing could pay is not listed. The options are the caster's own and are dropped from the public copy.
- **Blight X on an activated ability — S9-12 additions (#6479):** `ActivatedAbilityView.blight_x?: true` and `blight_x_max?: int` are "Blight X", "X can't be greater than the greatest toughness among creatures you control" (Blighted Nightmare). `demands_x` is set too, so the X prompt opens, held under `blight_x_max` (the viewer's greatest toughness now, absent at 0). The announced `x_value` is the number of -1/-1 counters, put on the one creature named in `blight_ids` out of `blight_options` (min 0, max 1: at X = 0 nothing is put and no creature is needed). An X above the ceiling, or X ≥ 1 with no creature, is `bad_request`.
- **Exclusive optional costs — S9-12 additions (#6479):** `CardView.optional_costs[i].exclusive_group?: string` marks optional costs of which one announcement may pay at most one: Traverse Valley's "Kicker—Forage" is two kicker offers in the group `forage` (exile three cards from your graveyard on `exile_ids`, or sacrifice a Food on `sacrifice_ids`). Either one kicks the spell and forages. A `cast_spell` whose `optional_costs` name two of one group is `bad_request`. Printed, so on the public copy; absent for every other cost.
- **A chosen-colour cost reduction — S9-12 additions (#6479):** `CardView.reduction_colors?: string[]` (on the cast surface, so per face) marks a spell a reduction of one coloured mana symbol of the caster's choice applies to (Lona, Tracker of the Known's "cost {W}, {U}, {B}, {R}, or {G} less"): the colours its mana cost requires, in W, U, B, R, G order. The client asks which and sends `cast_spell.reduction_color` (`"W"`, `"U"`, `"B"`, `"R"` or `"G"`); the auto-tap preview takes the same `reduction_color` query parameter. The reduction takes one mana of that colour off, or one generic mana when the cost requires none (CR 118.7b). Absent when no such reduction applies or the cost has one colour; with none sent the server takes the first colour the cost requires. Any other string is `bad_request`. The holder's own answer, dropped from the public copy.
- **What a discard keeps — #7242:** `PlayerView.hand_from_graveyard?: {card, playable?, returned_by?}[]` lists the cards in a seat's own hand that would still be of use in its graveyard, on the seat's own frame only (it names hand cards). `card` is the instance ID; `playable` is a land a standing permission would let the seat play from its graveyard (a Forest under Titania, Nature's Force; an "until end of turn" permission does not count); `returned_by` are the instance IDs of its other hand cards and of permanents it controls that declare a reanimation (a target entry's `reanimates`) whose target clause would take the card (Persist, Lord Windgrace's −3). A clause bounded by X or by a total is left out. The engine's own permission and target checks decide. Bot data: the client does not read it.
- **Ransom — S9-12 additions (#6479):** `PlayerView.ransoms?: {id, name, cost}[]` lists the cards a seat owns that sit in exile with a ransom on them (Frogkin Kidnapper's "Ransom that card. (Exile it. Its owner may pay {3} at any time to return it to their hand.)"), on the seat's own frame only. Paying is a special action, `special_action {kind: "ransom", card_id: id, strict: true, auto_tap: true}`, taken any time the owner has priority (split second does not stop it); the card goes from exile to its owner's hand. The ransom is the card's in that exile only: any move ends it. A payment for a card that is not the payer's, or not ransomed, is refused (`special action not offered`).
- **Escalate — #2126 (CR 702.120a):** `CardView.modes.escalate?: { label, mana_cost?, discard_cards?, tap_creatures?, tap_options?: string[], max_extra }` is the cost an escalate spell charges for EACH mode beyond the first. `mana_cost` joins the total the cast owes (CR 601.2f) once per extra mode, like a Spree bullet's cost; `discard_cards` cards ride `discard_ids` and `tap_creatures` untapped creatures ride `teamwork_ids`, `(modes - 1)` times the per-mode count each, in a cast the server validates to the exact length (a payment list of the wrong length is `bad_request`, and so is any mode count the caster cannot pay). `modes.max` is already clamped to `1 + max_extra`, the most extra modes the viewer can pay the discard or tap half for, so the picker never offers a count the server refuses; mana is not asked at announce (CR 601.2g). `tap_options` and `max_extra` are the asking seat's answer and are absent from a bystander's public copy, which keeps the printed `label`, `mana_cost`, `discard_cards` and `tap_creatures`. No new action field: nothing is sent for one mode. Absent on every other modal card.

  **`grants` and `grants_to` (#7554)** are the keyword a branch gives until end of turn and the instance IDs of the permanents that gain it, on a "gains your choice of reach, trample, or haste until end of turn" prompt (Shifting Ceratops). A hint a bot prices the branch by; the branch does the granting, and the client shows only `label`. Absent on every other option, and on a branch that gives no single keyword (Greater Morphling's "landwalk of your choice"). Public, as the permanents are. **`grants_stays` (#7834)** marks a `grants` branch whose keyword stays rather than ending with the turn: a keyword counter (CR 122.1b), as on The Night of the Doctor's "put your choice of a first strike, vigilance, or lifelink counter on it" and Aragorn, Company Leader's counter pick, and on every `effects.PutChosenCounterOn` pick whose kinds are all keyword counters (Ketria, T-45 Power Armor; #8336). Absent (false) on every other option.

  **`player` (#994, CR 800.4a)** is the SEAT a branch is about, and is present only on the prompts whose branches ARE players — "choose a player" / "choose an opponent" (#929) and True-Name Nemesis's as-enters sibling (#980). Absent on every other option. It exists because an option has to be able to name its subject: the engine re-checks an open prompt whenever the board moves under it, and a seat that carried its identity only as rendered text in `label` could not be matched back to a player, so a prompt went on offering somebody who had left the game. **An option list can therefore SHRINK while it is open** — a client holding an index across a broadcast must re-read the list rather than reuse the offset, and the server answers on the option, not the number. Public by CR 400.2, so unlike `cards` it rides no redaction and every viewer sees the same seats. A player-choosing prompt may also carry **`control_purpose` (#3615)**: `"harm"` when the rest of the card hurts the seat chosen (Myrkul's Edict's "that player sacrifices a creature") or `"benefit"` when it gives them something (Wishclaw Talisman, "an opponent draws a card"). It is the card's own reading, as on `entry_controller`, and is absent when the card does neither (who separates Fact or Fiction's piles). The bot reads it; the client does not. The chooser answers `resolve_choice { choice_id, option_index }` — the INDEX, because an option is a consequence and not always a set of cards. The dispatcher routes this kind **by the pending choice's `kind`**, since zero (the first option) is both the field's zero value and the commonest answer. Every option listed is one the engine will accept: legality is enforced when the prompt is queued, so an option the chooser cannot take is never offered, and the FIRST option is the one `legal_moves` marks `always_legal`. `life_cost` is the same declaration `confirm` makes (#547) — a client holding only this payload must be able to tell "lose 3 life" from "discard a card". This kind **blocks the table**: the effect that asked it is paused mid-resolution (ADR 0018 §6, 2026-09-18 amendment).

  **`mana_cost` (#2854, CR 118.12, 118.3)** is the mana a branch costs its chooser, as a cost string (`"{1}"`, `"{B}"`, `"{3}"`): Winter's Chill's "its controller may pay {1} or {2}" is three options — pay nothing, pay `{1}`, pay `{2}` — and Lim-Dûl's Hex's "unless they pay {B} or {3}" is the same shape. Absent on an option that costs no mana. Unlike `life_cost`, the SERVER pays it when the option is chosen, through the same payer as a `pay_unless` (the floating pool, then the auto-tapper; no spend-restricted mana), so the answer is still just `option_index`. An option the chooser cannot pay when the prompt is raised is **not listed**, and the free option is always first, so a seat with no mana sees one button. If the board moves before the answer and the chosen option can no longer be paid, the answer is refused (`bad_request`, "insufficient mana") with nothing paid, and the prompt stays open for another answer. `legal_moves` re-checks each costed option and lists it with `cost.mana`. The client shows the cost beside each option.

  **`council_vote` ([ADR 0146](decisions/0146-voting.md), #2143, CR 701.38)** marks an `option_pick` as one player's BALLOT in a vote (Council's Judgment, Plea for Power, Expropriate) and carries the vote so far: `{ controller, voter, zone?, options: string[], tally: int[], ballots?: [{ voter, option }], offered: int[], optional?, votes_left?, for_controller?: int[], for_opponents?: int[] }`. `options` are the vote's choices in printed order and `tally` the votes each has; `offered[i]` maps `pick_options[i]` to its index in `options`, and `-1` is the "Don't vote again" option of an extra vote the voter may decline (`optional`, CR 701.38d). `zone` (`"graveyard"`, [ADR 0146](decisions/0146-voting.md) second amendment of 2026-10-13, Custodi Squire) says the cards the options name are in that zone rather than on the battlefield; absent for a vote over permanents, words or players. `voter` is whose vote it is, and `chooser` on the prompt is who casts it: they differ only while Illusion of Choice is in effect ("you choose how each player votes this turn"), when the caster is asked each voter's ballot in turn and the log still names the voter. It is **public**: every seat receives the open ballot with its tally, which is how the table sees each vote as it is cast, and each ballot is also a `vote` log entry. The voter answers with `option_index` as for any option pick; the next voter's ballot follows in turn order. `for_controller` / `for_opponents` are the card's hints to a bot (how much the vote's controller, and an opponent of theirs, wants each option to win). This is not the sandbox `vote` of `start_vote` / `cast_vote` / `end_vote`: nobody may cast out of turn, change a ballot or end it. **A secret vote** ([ADR 0180](decisions/0180-secret-council.md), #2926, secret council) adds `secret: true`, `voted?: string[]` (the players who have cast a ballot so far), `abstain?` and `self_best?`. Its `tally` is all zeros and `ballots` holds only the **viewer's own** ballots (`FilterViewFor` puts them back per seat; a spectator and the admin get none), so no other seat's vote is on any wire until the last ballot is in. Each secret ballot is a `vote_secret` log entry naming the voter and not the option, and the end of the vote is one `votes_revealed` entry: `seat` the vote's controller, `card_id` the card, and `seats` / `votes` parallel, each voter and what they voted for (`"nothing"` for a vote for nothing). `abstain` is the label of the "vote for nothing" option of a vote for "up to one creature", which `offered` marks `-2`. `self_best` is a bot hint: the option naming the voter is the one the voter wants. A vote for "another player" simply does not offer the voter themselves. **A secret choice** (Prisoner's Dilemma, and the secret choice rounds of [ADR 0180](decisions/0180-secret-council.md)'s amendment of 2026-11-24, #5948: Itazura, Lingering Wick, The Toymaker's Trap, Gollum, Scheming Guide and Call to the Void) adds `choice: true` to a secret vote: the same hiding and the same per-seat `ballots`, worded as choosing. A round asks different players different questions, so `offered` on each prompt is only that ask's options (a subset of `options`), and an ask whose answer is a number is a **`pay_amount`** prompt (`resource: "none"`, `unit: "other"`, `no_max` for "a number 0 or greater") that carries the same `council_vote`; its ballot is `{ voter, option: -3, number }`, shown back to its own seat only. Each answer is a `vote_secret` log entry with `cause: "secret_choice"` ("Ann chose in secret (Itazura, Lingering Wick)"), and the reveal is one `votes_revealed` entry with `cause: "secret_choice"` whose `votes` name each answer, a number as its digits ("Choices revealed (Itazura, Lingering Wick): Bob chose 3, Cy chose 5"). A seat may not undo the answer that revealed a round (`undo_blocked: "secret_vote"`), as for a secret vote. A secret choice is not a vote: nothing "finishes voting". **A table agreement** (S7-28, #6479: "if each player in the game agrees", owner answer Q12 of `s82/GAP7PLAN.md`) adds `agreement: true` (with `choice: true`) to an open, non-secret `council_vote` whose `options` are `["Agree", "Decline"]`: each player in the game answers in turn order, the tally and `ballots` are public as they are given, and each answer is a `vote` log entry with `cause: "agreement"` and `choice` "Agree" or "Decline" ("Ann agreed (Card)", "Bob declined (Card)"). It is not a vote: no extra votes, no "whenever a player votes", nothing "finishes voting".

  **A villainous choice ([ADR 0018](decisions/0018-triggers-on-the-stack.md)'s 2026-10-13 amendment, #3140, CR 701.55)** is an `option_pick` of exactly two options addressed to the player who FACES the choice, never to the controller of the effect that asked. Both options are always offered (CR 701.55b lets a player pick an option they cannot carry out and perform as much as they can), so a client shows both and a bot's enumerator offers both. `pick_options[i].harm` (omitted when 0) is the card's hint of what that option costs the chooser besides life and mana, in cards (a card from hand is 1, a creature 2); `pick_options[i].life_cost` is the life it makes them lose. Both are hints for a bot choosing the lesser evil: the engine never reads them, and an option that would do nothing to this player right now arrives with both at 0. The controller's hand is never read into a hint. A player who faces the choice an additional time (CR 701.55c, The Valeyard) is asked again after each answer, one question at a time; several players are asked in turn order from the active player (CR 701.55d).

  **What a named option turns on (#7952, [ADR 0245](decisions/0245-what-a-named-option-turns-on.md))** is `pick_options[i].ability_rows` (the rows of `CardView.ability_rows`, purposes included), on the prompt of a permanent that says "as this enters, choose <A> or <B>": the abilities it has with that word and does not have without it. The server reads them off the gates the card's abilities already carry. A word that turns on only keywords, or something no row shows, has none, and neither does any other option prompt. Public: the permanent is face up on the battlefield and prints them. A bot prices the word by them; the client shows `label`.
  **What a branch gives up (#7496)** is `pick_options[i].sacrifices` (a card type, `"land"`: the chooser sacrifices one of its permanents of that type next, picked in its own prompt) and `pick_options[i].gives_source_to` (a seat: that player gains control of the permanent in the prompt's `source`). Custody Battle's upkeep carries one on each of its two options. Both are hints for a bot, which the engine never reads; each is omitted when it does not apply. They are public and neither names a card, so a face-down host stays hidden.

  **A venture ([ADR 0203](decisions/0203-the-initiative-and-dungeons.md), #4096, CR 701.49)** is an `option_pick` addressed to the venturing player, `reason` `"venture: choose the next room"` when two arrows lead on from their room, or `"venture: choose a dungeon"` when more than one dungeon may be entered. Each option names what it enters: **`room`** (the room's key, with **`dungeon`** the dungeon's key) on the first, **`dungeon`** alone on the second; `label` reads "Forge — Put two +1/+1 counters on target creature.". Both fields are public and absent on every other option. The answer is the ordinary `option_index`; the engine reads the room off the chosen option, and the prompt holds no closure, so a table waiting on it is a restore point.

  **A pile split is two prompts, not a kind.** Fact or Fiction sends a `choose_cards` prompt to the SPLITTER (an opponent) with `choose_min: 0` — an empty pile is a legal split — and, from its answer, an `option_pick` back to the controller whose two options each carry a pile in `cards`.

  **Redaction of a prompt's cards (#568, #549, PR #513).** One rule, applied to `options[]` and to every `pick_options[i].cards`. A viewer who is not a knower of a card does not receive it at all — it is dropped, not sent as a back, because a stable `instance_id` for a card in a hidden zone is a correlation handle. The CHOOSER keeps unknown cards as answerable backs only when the pool is their own material, or when it is another player's HAND (`discard_from_hand`, `revealed_hand_pick`), whose size is already public (CR 400.2). A prompt addressed to one seat over ANOTHER seat's library shows that seat only the cards a reveal made public — so a card of this family must reveal before it asks, and every printed one does. A client must therefore expect an option with a label and no `cards`, and keep its button live: that is the redaction working, not a missing render.

- **Public random outcomes — #744, #1480:** `log` kinds `roll` and `flip` aggregate one instruction into one entry, even when listeners emit other events between individual results. Rolls carry `sides` and `results: number[]`; flips carry `faces: ("heads" | "tails")[]`, and called flips also carry `call` and `wins` (omitted when zero). `text` is the complete rendered line. Results are public; source names retain normal knowledge filtering. No RNG keys, stream counters or source ordinals reach the gameplay view. A production start emits one source-less d20 entry per contender, then another per tied leader until one wins; these entries precede the first turn and therefore omit `turn`. Since [ADR 0121](decisions/0121-animated-dice.md) the opening roll also writes `opening_roll` and `starting_player` lines, all before any hand is dealt. `opening_roll` carries `label`: `"tie"` (`seats` tied on `results[0]` and roll again — "Alice and Carol tied with 17 and roll again"), `"won"` (`seat` won with `results[0]` and chooses — "Carol won the opening roll with 20"; no `results` when the others left before it rolled) or `"rolled_for"` (`seat`, the host, `-1` for the server admin, rolled for `seats` — "Bob rolled for Carol and Dave"). `starting_player` has `seat` the chooser and `target_seat` the seat chosen: "Carol chose to take the first turn", "Carol chose Bob to take the first turn". A `table_roll` line is a die or a coin rolled at the table for fun (`roll_table_die`, ADR 0121 §5), one line per roll and never grouped: `sides` (6 or 20) and `results`, or `faces` for a coin with no `sides`, and `roll_id`, the roll's number in this game (1 for the first). "Alice rolled a d20 at the table: 14", "Alice flipped a coin at the table: heads". An undo of an action made before the roll does not erase the line: the server writes it again after the restored history, under a new `seq` and the same `roll_id`, so a client keys the roll on `roll_id` and does not show it twice. The client shows their winner persistently during opening hands, shows fresh in-game outcomes in the reveal strip, silently primes reconnect history, and removes rewound cues on undo.
- **The planar die (ADR 0216 §4):** a planar roll is a `roll` entry with `planar_face` (`"blank"`, `"chaos"` or `"planeswalk"`) and no `sides` or `results`: the planar die has no number (CR 901.9d). The engine event behind it, `roll_die`, carries `planarFace` and no `amount`, so "whenever you roll one or more dice" triggers and no effect that reads a result counts it.
- **Changing a rolled die (S8-04, CR 706.2a, 706.2b):** between the roll and its `roll` entry, a permanent's printed reroll or increase/decrease (Monitor Monitor, Snickering Squirrel) is asked as an ordinary option pick (engine keys `dice/modify`, and `dice/modify-more` for the other dice of a "reroll one or more"); its first option passes, and a mana cost rides the option's `mana_cost`. Nothing new on the wire: the `roll` entry shows only each die's final result, and the engine's `die_modified` event is not logged.
- **Dice III (S9-03, #6479):** three more ordinary option picks in the dice flow, nothing else new on the wire. `dice/exchange` asks the roller, before any modifier, whether to exchange one die's natural result with a creature's base power or base toughness (Vedalken Squirrel-Whacker); its first option declines. `dice/reroll-stored` asks, one result at a time, which of a permanent's stored dice results to reroll (Centaur of Attention); its first option rolls the ones chosen (or none). Socketed Sprocketer's "use an installed result for a die you rolled" is one more option of the `dice/modify` pick. A die that The Big Idea turned into two six-sided dice is one `roll` entry showing their total. The stored results themselves are `CardView.stored_dice`.

- **`choose_color` with a colourless answer, and `protection[].kind` `"colorless"` (#5650, [ADR 0072](decisions/0072-protection.md) amendment 2026-11-12):** "protection from colorless or from the color of your choice" (Angelic Intervention) is one `choose_color` prompt whose `color_options` is the five colours followed by `"C"`; the answer is `resolve_choice { choice_id, color: "C" }`. It is ordered by `color_purpose` like a colour, and no other `choose_color` prompt carries `"C"`. No field is new: the client's picker already draws `C` for a `mana_pick`. A permanent with protection from colorless carries `protection: [{ "printed": "colorless", "kind": "colorless" }]`: a source matches when it has no colour (CR 105.2c).
- **PendingChoiceView.color_options order (2026-09-17, [ADR 0040](decisions/0040-mana-pipeline.md) addendum):** for a `mana_pick`, `color_options` is the source's printed colour set with the chooser's commander colour identity **listed first** (read from the chooser's commander wherever it is, so casting the commander does not change it), then the remaining colours, each group in printed (WUBRG) order. An "any color" source (Birds of Paradise, Treasure) under a mono-green commander sends `["G","W","U","B","R"]`. Nothing is narrowed away, except for a source whose printed text says "any color in your commander's color identity" (Command Tower, Arcane Signet, Commander's Sphere, Path of Ancestry), which sends only the identity's colours. Clients render the buttons in the order sent. Every listed colour is a legal answer. **#844 (CR 903.4f, 2026-09-17):** those four sources send NO `mana_pick` at all when the chooser has no commander, or a commander whose colour identity is colourless — the ability adds no mana, so there is nothing to pick. `color_options` is therefore never empty on a `mana_pick`; a client that receives an empty one should render no prompt. **#986 (2026-09-19, [ADR 0033](decisions/0033-ai-bot-seat.md) amendment):** a `choose_color` prompt's `color_options` is ordered too, by the prompt's own `color_purpose` — `harm` by what the opposition loses NET of what the chooser loses, `filter` by what the opponents have on the battlefield, `protect` by the greatest POWER among the creatures other seats control of that colour, and `mana` / `benefit` / undeclared by what the chooser already controls. Ties keep the list's own order (WUBRG, or the card's narrowed list). Every term is a count of permanents on the battlefield, so the order is public information and identical for every viewer, and it never narrows the list — all five (or all four of "a color other than blue") are still offered. One function does it, `legal.OrderColorOptionsLocked`, and the bot seat's move list is built from the same call, so the first button and the first enumerated answer are always the same colour. Clients render in the order sent, here as everywhere. A `choose_color`'s `color_options` is never empty either, and for a sharper reason than the `mana_pick` rule above: an unanswerable prompt BLOCKS, so a card that narrowed its list to nothing (`"C"` alone, a typo'd letter) would stall the table rather than ask a bad question. `normaliseColorOptions` now falls back to all five when the narrowing drops every entry — CR 105.4 says the answer is one of the five — and logs one warning per process naming the card bug.

S03 does not yet apply visibility filtering — every client receives every
card's contents, including opponents' hands. Per-connection visibility is
an S04 concern (ships alongside authentication).

Clients should treat every received snapshot as the new authoritative
state; no partial merge is needed.

---

## The draft socket (`/draft/{id}/ws`)

A booster draft ([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §5, #5438) has its own socket. It is
not a game socket: it carries no `snapshot`, `action` or `chat`, and a game
session cannot open it. The HTTP side is in
[lobby.md](lobby.md#drafts-post-draft-get-draftid-post-draftidjoin-start-leave-match).

Open `GET /draft/<draft id>/ws?token=<seat token>`. The token is the
one `POST /draft` or `POST /draft/{id}/join` returned. 401 without a
valid token, 403 for a token of another draft or a session that is not a
draft seat, 404 once the draft is gone. Frames use the
[envelope](#frame-envelope) above, with `v: 0`. `ping` and `pong` work as on
`/ws`.

A seat may hold several sockets (two tabs); each gets every frame. A seat
with no socket is **away**: its picks are made for it (below), and it comes
back to its seat and its picks by opening the socket again.

### `draft` (server → client)

The whole draft **as this seat may see it**. Sent first on connect and
again after every change. Treat each one as the new state; `seq` only
rises.

Views are not queued (#5698). A view still waiting to be written when the
next is made is replaced by it, so a slow link is sent fewer views, never
a stale one, and is not disconnected for falling behind. An `error` or a
`pong` can therefore arrive after a view made later than it.

```json
{
  "v": 0, "kind": "draft", "id": "…",
  "payload": {
    "id": "…", "name": "Friday draft",
    "set": "blb", "set_name": "Bloomburrow", "booster": "play",
    "mode": "pick_one", "seats": 8, "solo": false,
    "state": "picking", "seq": 12,
    "round": 1, "rounds": 3, "pick": 3, "picks_in_round": 14,
    "take": 1, "passing": "left",
    "pick_seconds": 60, "deadline": "2026-11-11T19:00:45Z", "now": "2026-11-11T19:00:02Z",
    "set_avg_win_rate": 54.1,
    "you": 0,
    "players": [
      { "seat": 0, "name": "Ian", "host": true, "connected": true, "picking": true, "picked": 2 },
      { "seat": 1, "name": "Bot 1", "bot": true, "connected": true, "picking": false, "picked": 3 }
    ],
    "pack": [ { "id": "c41", "scryfall_id": "…", "oracle_id": "…", "name": "Shoreline Looter",
                "set": "blb", "collector_number": "70", "rarity": "uncommon",
                "colors": ["U"], "color_identity": ["U"],
                "mana_cost": "{1}{U}", "mana_value": 2,
                "type_line": "Creature — Rat Rogue",
                "oracle_text": "Flying\nWhen this creature enters, draw a card.",
                "power": "2", "toughness": "1", "keywords": ["Flying"],
                "rating": { "source": "17lands", "value": 58.3, "tier": "B+", "games": 12345,
                            "avg_pick": 6.3, "avg_seen": 9.1, "set": "blb",
                            "format": "PremierDraft", "fetched": "2026-11-11" } } ],
    "picks": [ ]
  }
}
```

- A card's `color_identity` (#5704, additive, `omitempty`) is the printing's
  colour identity, W U B R G; it is absent when the identity is colourless.
  It is what colours a land, whose own `colors` are empty. The client draws
  a slight edge on each card from it, falling back to `colors` when it is
  absent.

- A card's `oracle_text`, `power`, `toughness` and `keywords` (#5848,
  additive, each `omitempty`) are what a screen shows on a large preview of
  the card. `oracle_text` is Scryfall's rules text, lines split by `\n`; a
  two-faced card whose top-level text is empty has its faces' texts joined
  with `\n//\n`. `power` and `toughness` are the printed values as Scryfall
  gives them (`"2"`, `"*"`, `"1+*"`), taken from the front face of a
  two-faced card, and absent for a card that has none (a non-creature).
  `keywords` is the keyword abilities the card itself prints (`["Flying",
  "Vigilance"]`), never ones it grants, and absent when it has none. A
  client treats all four as optional: an older server sends none.
- `set_avg_win_rate` (#5848, additive, `omitempty`) is the mean 17Lands
  games-in-hand win rate of the draft's set's rated cards, in percent, one
  decimal (`54.1`), the same scale as a `"17lands"` rating's `value`, so a
  client can show a card as "+3.2 against this set's average". It is the
  mean the `tier` grades and the bots' ratings are measured from, over the
  cards the set's 17Lands file keeps (500 or more games in hand each). It is
  a fact about the set, the same for every seat, and is sent in every view
  of the draft rather than on each card. It is absent for a cube draft, for
  a set with no 17Lands file and from an older server. A card whose rating
  came from another set (a reprint) is still read against the draft's set.
- `cube` is `true` for a draft of a saved card list ([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §8,
  #5441) and absent otherwise. `set` is then `""`, `set_name` is the cube's
  name and `booster` is `"cube"`: the packs are cut from the shuffled list,
  all one size, with no rarity slots. Nothing else about the view differs.
- `state` is `lobby` (seats are being taken), `picking`, or `done`.
- `mode` is `pick_one` or `pick_two`. `take` is how many cards the seat
  must take from the pack it holds now: 1, or 2 in pick two (1 when one
  card is left). 0 when the seat holds no pack.
- `round` is 1 to `rounds` (0 in the lobby), `pick` the pick number within
  the round, from 1, and `picks_in_round` how many picks the round has.
- `passing` is the direction packs pass this round: `left` in rounds one
  and three, `right` in round two (CR 905.1b). The player to a seat's left
  is the next higher `seat`, wrapping round.
- `deadline` is when the pick timer runs out, `now` the server's clock when
  the frame was built (count down from the difference, not from the
  viewer's own clock). Both absent outside `picking`.
- `you` is the viewer's seat. `players` has one entry per taken seat in
  the lobby and one per seat after the start. `picking` is true while that
  seat has not yet picked from the pack it holds; `picked` is how many
  cards it has drafted (a count, never the cards). `bot`, `host` are absent
  when false.
- `pack` is the pack the viewer holds, absent once they have picked from
  it and are waiting for the others. `picks` is the viewer's own picks in
  the order taken.
- Each card of `pack`, `picks` and `pool` carries a `rating` object
  ([ADR 0222](decisions/0222-formats-beyond-commander-standard-1v1-and-booster-draft.md)
  §7, amendment 2026-11-11, #5703): what a screen shows beside the card. It is
  absent for a basic land and from an older server, so a client treats it as
  optional. `source` is `"17lands"` or `"c2"`, and the two are not on one scale:
  - `"17lands"`: `value` is the card's games-in-hand win rate in percent, one
    decimal (58.3); `tier` is a letter grade ("A+" to "F") from where it ranks
    among the rated cards of its set; `games` is the sample behind it;
    `avg_pick` and `avg_seen` are the pick number it is taken at and last seen
    at on average; `set` is the set whose numbers they are (the card's own, or
    for a cube card or a reprint the most recent set that rated it); `format`
    is the 17Lands format and `fetched` the date the numbers were fetched. A
    screen showing one carries the credit "Card ratings from 17Lands" and links
    to 17lands.com.
  - `"c2"`: this server's own rating from the card's printed text, for a card
    17Lands has no win rate for. `value` is points on the draft bots' scale, one
    decimal (a two-mana 2/2 is about 2.7, a bomb is above 5). It has no `tier`
    and is not a win rate.
  The same numbers are what the bots draft by where 17Lands has the card (see
  `draft.RatingFromZ`). The rating is data about the card by name, public, and
  adds nothing about another seat (CR 905.1c).
- `pool` appears when `state` is `done`: the viewer's whole card pool
  (CR 905.1d). `done` means the picks are done; `phase` says what follows.
- `phase` is absent until `state` is `done`, then `building`, `rounds` or
  `finished` (#5440). `best_of` is the length of the draft's matches, 1 or
  3.
- `build` appears while `phase` is `building`:
  `{ "deadline", "now", "seconds", "untimed", "deck_min": 40, "submitted" }`.
  Count down from `deadline` minus `now`. `submitted` is true once the
  viewer has submitted a deck of their own. For an untimed build (#5700)
  `untimed` is true, `deadline` is absent and `seconds` is 0: show no
  countdown, and say the rounds begin when everyone has submitted. `untimed`
  is absent otherwise.
- `deck` is the viewer's own deck once they have one, submitted or built
  for them: `{ "main": ["c41", …], "basics": { "Forest": 9 } }`. `main`
  names cards of their `pool` by `id`; every pool card not in it is their
  sideboard (CR 100.4b). A basic land name in `basics` is one of Plains,
  Island, Swamp, Mountain and Forest.
- `play` appears once the rounds have begun:

  ```json
  { "round": 2, "rounds": 3,
    "matches": [ [ { "a": 0, "b": 3, "done": true, "winner": 0, "wins_a": 1, "wins_b": 0 },
                   { "a": 1, "b": 2, "done": true, "winner": 2, "wins_a": 0, "wins_b": 1, "coin": true } ],
                 [ { "a": 0, "b": 2, "done": false, "wins_a": 0, "wins_b": 0 },
                   { "a": 3, "b": 1, "done": false, "wins_a": 0, "wins_b": 0 } ] ],
    "standings": [ { "seat": 0, "wins": 1, "losses": 0, "draws": 0 } ],
    "yours": { "a": 0, "b": 2, "done": false, "wins_a": 0, "wins_b": 0 },
    "table": "…" }
  ```

  `matches` is every round so far, oldest first; `a` and `b` are seat
  numbers. `b` is absent and `bye` true for a seat sitting the round out.
  `winner` is absent for a draw. `coin` marks a match two bots did not
  play: its result was a coin toss. `yours` is the viewer's match of the
  round in play, and `table` the id of the limited table it is played at,
  sent to the two seats of that match only and absent until the table is
  open and once the match is over. `POST /draft/{id}/match` seats the
  viewer there. `standings` has one entry per seat; a bye counts for
  nothing.
- In `players`, `built` is true once that seat has a deck for the rounds.
- `invite` appears for the host while `state` is `lobby` and the draft is
  not `solo`: the code for `#/draft/<id>?invite=<code>`.
- A card's `id` names one card of this draft (two copies of a card have
  two ids). `scryfall_id` is the printing the image routes take.
  `mana_value` is computed from `mana_cost`; `basic` marks a basic land.

- **Draft-time text (#6102).** Conspiracy and Conspiracy: Take the Crown
  cards have text that works during the draft (CR 905.2), and the view shows
  what the rules make public, the same to every seat:
  - `reveals` (additive, `omitempty`) is every card a seat revealed as it
    drafted it, oldest first (CR 905.2b): `{ "seat": 2, "round": 1, "pick": 3,
    "card": { … }, "why"?: "Aether Searcher", "note"?: { … } }`. `why` names
    the card whose text revealed it when that is not the card itself; `note`
    is what was noted.
  - In `players`, `face_up` (additive, `omitempty`) is the cards that seat
    drafted face up that are still face up (CR 905.2c), and `notes` is every
    note it has made. A note is `{ "card": "Garbage Fire", "kind": "number",
    "number": 4 }`: `card` is the card it was noted for, `kind` one of
    `number`, `player` (`seat`), `name` (`name`), `types` and `color`
    (`values`), `removed` (`name`, `typeLine`, `values` the printed keywords,
    `faceDown`; a card removed face down has no name) and `guess` (`name`,
    `right`).
  - `actions` (additive, `omitempty`, the viewer's own) is the viewer's
    face-up cards it may use as it drafts the card it is picking now:
    `{ "card": "c12", "name": "Noble Banneret", "text": "…", "creature"?: true }`.
    A pick names those it uses in `draft_pick`'s `use`. A noting card turns
    face down once used; a removing card (Cogwork Grinder, Animus of
    Predation) stays face up, and the card it removes is not added to the
    pool.
  - `random`, `pack_size` (additive): the viewer must draft at random and
    can't look at its pack (Archdemon of Paliano); `pack` is absent.
    `add_pack` offers Lore Seeker's added pack on this pick. `looking` is
    the pack the viewer passed this step without drafting from it (Leovold's
    Operative, Agent of Acquisitions), its own to look at; `queued` is how
    many packs wait behind the one it holds (an added pack, Canal Dredger's
    last cards).
  The notes go with the seat's deck to each of its match tables, where the
  player's `draft_notes` carries them (see the game view).

**Hidden information (CR 905.1c).** No frame ever carries another seat's
pack or picks. The view is built per seat on the server; there is nothing
to filter on the client. The one exception is what the rules make public:
`reveals` and a seat's `face_up` cards (CR 905.2b, 905.2c).

### `draft_trade` (client → server)

```json
{ "v": 0, "kind": "draft_trade", "id": "…", "payload": { "trade": 1, "card": "c12" } }
```

Answers Deal Broker's open trade (#6102), the view's `trade`:
`{ "id", "broker", "stage": "reveal" | "offers" | "accept", "revealed"?, "offers"?: [{ "seat", "card" }], "act"? }`.
At `reveal` the drafter names a card of its pool or declines; at `offers`
each other seat names one card of its pool or declines; at `accept` the
drafter names a `seat` whose offer it takes, or declines. `decline: true`
declines. The revealed card is shown to every seat, an offer to the drafter
and to the seat that made it; `act` says the viewer must answer now. A trade
runs during the build and is declined if still open when the build ends. A
refusal is an `error` frame with code `draft_deck_refused`.

### `draft_action` (client → server)

```json
{ "v": 0, "kind": "draft_action", "id": "…", "payload": { "card": "c12", "seat": 3 } }
```

Turns one of the view's `look_actions` face down to look (#6102): Illusionary
Informant names a `seat`, whose next drafted card the viewer is shown;
Whispergear Sneak names a `pack`, one of the view's `pack_targets` (an
unopened pack, or one waiting in a seat's queue). What the viewer looks at
this way, and what Cogwork Spy shows it (the next card drafted from the pack
it was drafted from), is the view's `seen`: the viewer's own, `{ "why", "by",
"card"?, "cards"? }` (`cards` is a pack looked at). A pick whose pack holds a Spire Phantasm may send
`guess`, a card id of the pack it leaves (the view's `guess` offers it);
without one the rarest card left is guessed. The next card drafted from that
pack is revealed to everyone and the guess is noted (`guess` note, `right`).
A refusal is an `error` frame with code `draft_pick_refused`.

### `draft_choice` (client → server)

```json
{ "v": 0, "kind": "draft_choice", "id": "…", "payload": { "prompt": 3, "color": "B" } }
```

Answers one of the view's `prompts` (#6102): Regicide and Paliano, the High
City ask "the player to your right chooses a color, you choose another color,
then the player to your left chooses a third color". A prompt is
`{ "id": 3, "card": "Regicide", "for": 2, "chosen"?: ["G"], "options": ["W", "U", "B", "R"] }`:
the card, the seat that drafted it, the colours chosen so far and those left.
Only the seat asked now sees it; each colour chosen becomes a public `color`
note of the drafter's. A prompt does not hold up the picks; one still open
after the next pick step, and every one at the end of the draft, is answered
by the bot's rule. A refusal is an `error` frame with code
`draft_pick_refused`.

### `draft_pick` (client → server)

```json
{ "v": 0, "kind": "draft_pick", "id": "…", "payload": { "cards": ["c41"] } }
```

`cards` holds exactly `take` different card ids from the viewer's `pack`.
`use` (#6102, optional) names face-up cards of the viewer's pile it uses as
it drafts (CR 905.2c): each is the `card` of one of the view's `actions`,
used on the first card of the pick it may be used on (a creature card for
one marked `creature`). A use that cannot be made refuses the whole pick.
An action with `extra` makes the pick take that many more cards (Cogwork
Librarian, Leovold's Operative); one with `whole_pack` makes it take every
card of the pack (Agent of Acquisitions). `add_pack` (optional) adds a
booster pack after drafting a Lore Seeker, when the view offers `add_pack`.
`random` (optional) is the pick of a seat whose view says `random`
(Archdemon of Paliano): `cards` is then empty and the server drafts at
random; a use that does not fit the random cards is not made.
On success the seat's next `draft` frame shows the pick in `picks` and no
`pack`; when the last seat has picked, every pack passes and every seat
gets a new `draft` frame. A refusal is an `error` frame echoing the `id`,
with code `draft_pick_refused` (not picking, already picked, a card not in
the pack, the wrong number of cards) or `bad_request`.

### `draft_deck` (client → server)

```json
{ "v": 0, "kind": "draft_deck", "id": "…",
  "payload": { "main": ["c41", "c7"], "basics": { "Forest": 9, "Island": 8 } } }
```

The viewer's deck for the rounds, while `phase` is `building` (#5440).
`main` names cards of the viewer's `pool` by `id`, each at most once;
`basics` is how many of each basic land to add. The server runs the
limited deck check: at least 40 cards, every card that is not a basic land
from the pool and no more copies than the pool holds, any number of basic
lands (CR 100.2b). On success the seat's next `draft` frame carries the
`deck` and `build.submitted`; a seat may submit again until the rounds
begin. A refusal is an `error` frame echoing the `id`, with code
`draft_deck_refused` and a sentence for the player (too few cards, a card
that is not in the pool, decks are not being built) or `bad_request`.

### The pick timer and away seats

Each pick has `pick_seconds`. When it runs out, every seat that has not
picked takes the placeholder bot's pick for the pack it holds: a random
card. A seat with no socket is not waited on for the whole timer: it is
picked for 10 seconds into the pick. A bot seat picks at once.

### Closing

When a draft closes (idle, or its last person left) its sockets
are closed with code 1000 and reason `draft closed`. Do not redial.

---

## Connection lifecycle (v0)

1. Client opens WebSocket to `/ws`, authenticated as described under
   [Connection lifecycle (S04)](#connection-lifecycle-s04) above.
2. Server accepts, stages the initial `snapshot` frame, and admits the
   client to the room's broadcast set.
3. Client and server exchange `action` / `snapshot` / `chat` / `ping`
   frames until either side closes.
4. The socket closes. What happens next depends on the close CODE, not
   on whether the closure was "expected" — see the table below.

This section was a stub from before S04 added authentication, restated
here now that [ADR 0044](decisions/0044-surviving-a-deploy.md) (S33,
"surviving a deploy") gave the close path, the reconnect ladder, and
the rewind case above real behaviour to describe.

### Close codes: which ones redial

| Code | Sender | Meaning | Client behaviour |
|---|---|---|---|
| 1000 (normal closure) | `hub.EvictGame` ("game deleted"), a session revocation ("session revoked" — [ADR 0051](decisions/0051-user-database.md) decision 6), `hub.EvictAfterPanic` ("table closed after a server error" — [ADR 0244](decisions/0244-a-panic-costs-one-table.md); the table is saved), or `hub.EvictSeat` / `hub.EvictSpectator` ("removed from table" — the host, creator or admin removed this seat from an unstarted table, #2785, or an admin removed it from a started game, #3093, or the host, creator or an admin removed a spectator in any state, #3113; the client shows "You were removed from this table" and the redial would be refused) | The game is gone, or this credential no longer works. Nothing on the other end of a redial. | **Terminal.** `isTerminalClose` (`client/src/lib/ws.ts`) is true only for 1000. The client stops and renders an ended state; the backoff ladder never starts. |
| 1001 (going away) | `hub.Shutdown`, on every `systemctl restart` | The process is restarting. [ADR 0041](decisions/0041-game-persistence.md) persists and restores the room across it — the game is emphatically not gone. | **Reconnect.** Joins the same ladder as 1006. |
| 1006 (abnormal closure) | the browser, for any closure with no close frame — a network blip, a crash, or (from the browser's point of view) a rejected upgrade | Unknown cause; may or may not resolve itself. | **Reconnect.** |
| 1013 (try again later) | `Hub.ServeWS`, for a newcomer with no seat when the server is at its `CMDCTRL_MAX_WS_CONNECTIONS` cap ([ADR 0148](decisions/0148-capacity-limits-for-a-public-launch.md)), after one `error` frame with `code: "server_full"` | The server is full right now. A seated player and an admin are never refused, so a table mid-game is not affected. | **Reconnect** on the ordinary ladder; the connection banner says "The server is full right now" (`lib/serverFull.ts`) until a snapshot arrives. |
| 4001 | `hub.RebindUserSessions` ("admin mode changed" — [ADR 0112](decisions/0112-signed-in-home-player-mode-and-one-decks-page.md) §2 item 5), when an allowlisted person switches admin mode or it lapses | This socket's admin bit is now wrong. The server never flips it on a live connection; it closes the socket so the upgrade decides the binding again. | **Ask `GET /me` first**, then reconnect at once, or stop. A reconnect in player mode binds only the person's own seat or spectator session; anything else is refused at the upgrade, which the browser sees only as a 1006, so a blind redial would loop forever. After `/me` answers, the client reconnects when it is an admin or holds its own seat or spectator session for this game, and otherwise stops and goes to the Lobby ("Player mode is on; this table isn't yours"). If `/me` does not answer, it waits a rung of the backoff ladder and asks again, never dialling in between (`lib/ws.ts`, `CLOSE_ADMIN_MODE_CHANGED`). |

1001 and 1006 used to be indistinguishable in practice: `hub.Shutdown`
wrote the close frame and then called `Close()` immediately after, so
whether the browser observed 1001 or 1006 depended on a race between
that write reaching the peer and the FIN that followed it — the same
shutdown binary could produce either code from one deploy to the next.
`closeAndDrop` (`server/internal/ws/hub.go`, #518) now waits up to
`closeGracePeriod` (250ms) for the write to actually leave, or for the
peer's own close response to land, before tearing the connection down
— so a deploy is reliably 1001.

### Server full

A browser cannot read the body of a refused handshake, so a socket refused at the connection cap is **accepted**, sent a single frame, and closed with 1013:

```json
{ "v": 0, "kind": "error", "payload": { "code": "server_full", "message": "The server is full right now. Please try again in a few minutes." } }
```

The client matches `code`. The same code and sentence come back as an HTTP 503 from the lobby routes that would add load ([lobby.md](lobby.md#when-the-server-is-full-adr-0148)).

### The reconnect ladder

A close that is not terminal moves `ConnectionStatus` to `reconnecting`
and schedules a redial. `reconnectDelayMs(attempt)` (exported from
`client/src/lib/ws.ts`) is exponential backoff with half-jitter,
doubling from a `RECONNECT_BASE_MS` (500ms) nominal delay up to a
`RECONNECT_CAP_MS` ceiling (30s) — attempt *n*'s delay lands uniformly
in `[nominal/2, nominal]` where `nominal = min(cap, base * 2^n)`. There
is no cap on the number of *attempts*; the delay itself is what caps
the ladder's growth. Each socket open resets `reconnectAttempt` (the
store a "reconnecting (attempt N)" banner reads) back to 0.

**The dead-session check (#1475).** After `DEAD_SESSION_CHECK_AFTER_FAILURES`
(3) consecutive failed dials in one run, the client asks `GET /me` —
the cheapest authenticated route, echoing the principal — whether the
session it is holding is still good, once per run of failures. A
definite 401 moves `ConnectionStatus` to `session_ended`, a fifth and
final state, and the ladder stops for good: nothing further will make
a dead credential valid. Anything else the probe can report — a 5xx, a
network failure, a timeout — is treated as "still trying" and the
ladder is unaffected, because a server that is only restarting must
never be mistaken for a revoked session. The connection banner renders
`session_ended` as "Your session ended — sign in again", linking to
Login, or to My games (`GET /me/games`, `POST /me/games/{id}/session`)
for a signed-in identity.

### `seq` is non-decreasing only WITHIN a generation, and a change means rewind

Restated from the `snapshot` frame's field table above, because it is
part of the connection contract, not just a field note: `payload.seq`
is guaranteed monotonically non-decreasing only *within one restore
generation* (`payload.generation`). [ADR 0041](decisions/0041-game-persistence.md)
persists a room's state so it survives `systemctl restart`, but a
restore point is only ever written from a state with no live Go
continuations — a game that ran on through states that were never
restorable rewinds, on restart, to the last state that could be
rebuilt exactly. That restore point's `seq` can be — and after any
nontrivial game, usually is — lower than the `seq` a connected client
had already rendered. `payload.generation` names this: 0 for a room
that has never been rebuilt from disk, and incremented by one every
time it is. See [ADR 0044](decisions/0044-surviving-a-deploy.md)
decision 5.

A client tracks the generation of the last snapshot it rendered.
Within an unchanged generation, the ordinary guard applies: a `seq`
lower than the highest one already seen is a dropped or out-of-order
frame and is ignored. A **generation change is a different case
entirely** and bypasses that guard outright — the frame is accepted
and rendered regardless of its `seq`, because the server is not
reporting disorder, it is reporting that this room was just rebuilt
from an earlier point on purpose. The client discards whatever it was
tracking (its seq watermark, the rendered snapshot) and starts fresh
from the new frame.

**The rewind toast.** A generation change is not itself shown to the
player — most restores land at or after the last thing a connected
client had already rendered (a clean shutdown, or a game that never
walked into an unrestorable continuation), and that is not a rewind
worth mentioning. The toast fires only when the generation change
*and* the new `seq` is lower than the highest `seq` this client had
already rendered — a real rewind, visible cards or actions
disappearing from the board — with the exact copy:

> The table was restored to an earlier point after a server restart

See `client/src/lib/ws.ts` (`dispatchFrame`'s `"snapshot"` case) and
`client/src/lib/connectionBanner.ts` (`REWIND_NOTICE`).

---

## Out of scope for v0

Deferred to later sprints, typically requiring a new frame kind but no `v`
bump unless they turn out to be wire-breaking:

- **Lobby and game creation** (S04) — per-connection auth, create/join
  rooms, list active games.
- **Visibility filtering** (S04) — opponent hands should show counts, not
  contents. At S03 every client sees every card face-up.
- **Incremental deltas** — S03's choice is full-snapshot broadcast. Deltas
  can arrive as a new frame kind without breaking v0.
- **Spectator mode** (S11) — read-only connections.

### Auto-tap preview (S15)

`GET /games/{id}/auto-tap-preview?card=<uuid>&from_zone=<zone>&alternative_cost=<key>&optional_costs=<i>,<i>&modes=<i>,<i>&tap_ids=<uuid>,<uuid>&face=<int>&fuse=1&x=<int>&phyrexian=<int>&ability=<int>&targets=<kind>:<uuid>,...&exile_ids=<uuid>,...&waterbend_ids=<uuid>,...&exclude=<uuid>,<uuid>...`
returns a read-only projection of what the auto-tapper would do for
a given cast — the client uses it to render the `AutoTapPreviewModal`
before committing a `cast_spell` with `auto_tap: true`. No game state
mutates. Authorization: any seated player at the named game; spectators
and non-seated callers receive 403.

**The endpoint prices the ANNOUNCEMENT, not the card (#696).** Every
cast-shaped param below is passed straight into `game.CastSpellParams`
and handed to `game.Game.PriceCast`, the engine's one cast pricer, so
the preview and `CastSpell` charge the same thing. The client builds
them from the cast payload it is about to send (`castPreviewParams` in
`client/src/lib/castPreview.ts`); omitting one asks about a different
cast. The endpoint used to parse the card's printed cost and re-apply
the commander tax and the cost modifiers itself, which knew nothing
about the alternative cost claimed at announce, a granted permission's
flat override, the "spend mana as though any colour" fold, the optional
additional costs or the face — so it disabled "Auto-tap & cast" on
casts that would have gone through, and planned taps for casts that
would fail.

| Query param | Required | Notes |
|---|---|---|
| `card` | yes | Instance UUID of the card to plan for. |
| `from_zone` | no | The zone the cast comes out of — `hand` (the default), `command`, `graveyard`, `exile`, `library`, `outside` (the caller's own card outside the game). Decides the commander tax, which cost modifiers see the cast, and which granted permission prices it. Must match the `cast_spell` payload the confirm button will send. |
| `alternative_cost` | no | The CR 118.9 cost the cast claims (`flashback`, `overload`, `evoke`). Empty means the printed cost. A key the card does not offer from that zone is a 400 — the same refusal the cast itself gets. |
| `optional_costs` | no | Comma-separated positions in the card's `optional_costs` (ADR 0073), repeated once per payment for a multikicker, so a kicked cast is previewed at the kicked price. |
| `modes` | no | tap50 (#8213) — comma-separated positions in the card's `modes.options`, in announce order and repeated where a mode is chosen more than once, as the `cast_spell` payload's `modes`. Escalate's mana for each mode beyond the first (CR 702.120a) and each chosen Spree mode's own cost (CR 702.172a) join the total. The "Auto-tap & cast" retry sends the payload's modes. The X and Phyrexian pickers open before the mode pick and send none, so they read the no-mode price. A negative or non-integer entry is a 400. |
| `cost_branch` | no | ADR 0100 — the branch of an either/or additional cost being paid, an index into `additional_cost.branches`. Its `mana_cost` joins the total, so Lightning Axe previews at `{R}` with the discard branch and at `{5}{R}` with the mana one. Omitted on a card with branches, the quote carries no branch mana. |
| `tap_ids` | no | Comma-separated permanent UUIDs being tapped for convoke or waterbend. They pay part of the cost, and the plan must not tap them again for mana. |
| `delve_ids` | no | ADR 0100 — comma-separated graveyard card UUIDs exiled to delve (CR 702.66a). Each pays `{1}` of the generic, so the plan covers only the rest. The response's `delve_budget` is how many the announcement may name. |
| `loyalty_payments` | no | S82 GAP12 — the `cast_spell` `loyalty_payments` array as JSON (`[{"permanent_id":"<uuid>","amount":2}]`). Each loyalty point pays one mana of any colour, so the plan covers only the rest. The response's `loyalty_budget` is the most the announcement may spend. |
| `face` | no | The printed face being cast (ADR 0034). A modal DFC's back face has its own mana cost. Defaults to 0, the front. |
| `fuse` | no | tap53 (#8344) — `1` (or `true`) for a fused cast of a split card with fuse (ADR 0103, CR 702.102a), as `cast_spell`'s `fuse: true`: both halves' costs (CR 702.102c). Omitted, the preview prices the face asked for alone. Not a boolean is a 400. |
| `x` | no | Caller-supplied X value for spells with `{X}` in their cost. Defaults to 0. |
| `x_best` | no | #7578 — `1` asks for `x_best` in the response: the largest X the auto-tapper can pay for from the pool and the untapped sources (`game.AutoTapLargestX`, the same planner as `plan`), under `x_max`, scanning up from 0 to at most 64. The X picker asks once per prompt for its opening number, since it plans the payment once per X. Works on the `ability` branch too. Anything but a boolean is a 400. |
| `optional_best` | no | #7760 — `1` asks for `optional_best` in the response: for each optional cost with a mana part, how many times the auto-tapper can pay it (`game.AutoTapLargestOptionalPayments`, the same pricer and planner as `plan`). The cost picker asks for it while it is open. Cast branch only. Anything but a boolean is a 400. |
| `ability` | no | Price the card's CR 602 activated ability at this index instead of its cast cost. Every cast-shaped param above is ignored on this branch — an ability is not a cast — except `tap_ids`, which here names the permanents tapped for a TapOthers cost (#1422). #1405: priced by `Game.PriceActivation`, the function `ActivateCatalogAbility` charges, so board activation modifiers (Boom Scholar) and the ability's own cost clause (the channel lands, Dragonfire Blade) are in the plan and the `missing` list. No commander tax. |
| `targets` | no | #1405 for an `ability`, tap50 (#8213) for a cast — the targets the activation or cast announces, as comma-separated `card:<uuid>` / `player:<uuid>` entries. A price that reads the target (Dragonfire Blade's "{1} less for each color of the creature it targets") is previewed at that target's price. On a cast, a per-target surcharge (strive) is priced for that many targets, and a mana creature the cast targets is planned last (#7926). The "Auto-tap & cast" retry sends the cast payload's card and player targets. Omitted, the no-target price, which is what the activation charges when it names no target and what the X and Phyrexian pickers want, since they open before targeting. Any other kind, or a malformed UUID, is a 400. Slot and mode are not carried; no cost reads them. |
| `sacrifice_ids` / `discard_ids` | no | #1242 — the permanents and cards the cast names to its additional cost's sacrifice and discard. They do not change the price — except a per-sacrifice discount, which reads the sacrifice count (ADR 0100 §3: Torgaar, Famine Incarnate previews at `{B}{B}` with three `sacrifice_ids`); the plan must not ALSO spend them on mana (an Eldrazi Spawn offered to Village Rites, a Spirit Guide offered to Thrill of Possibility), exactly as `CastSpell`'s auto-tap will not. The same holds for `tap_ids`, which the plan now excludes too. ADR 0135 §4 (owner decision 3): a permanent named to a SACRIFICE may still be tapped for mana first (CR 601.2g before 601.2h), so a Llanowar Elves offered to Village Rites can pay part of the cost; no mana ability that sacrifices it is planned. |
| `alt_cost_ids` | no | ADR 0135 §4 — the permanents and cards the cast names to its alternative cost's card component, as on `cast_spell`. An emerge creature changes the PRICE (its mana value comes off the generic part), so Elder Deep-Fiend previews at `{1}{U}{U}` over a four-drop. The plan never spends a named card or permanent, except that one named to a sacrifice offer may tap for mana first, as with `sacrifice_ids`. |
| `exile_ids` / `waterbend_ids` | no | #1422, with `ability` only — the cards named to an "exile N cards" cost and the permanents tapped to waterbend, under the `activate_ability` payload's field names. With `ability`, `tap_ids` / `sacrifice_ids` / `discard_ids` name the activation's own TapOthers, sacrifice and discard payments. The plan never spends any of them, nor the ability's own source when its cost has `{T}` or sacrifices it: the preview excludes `game.ActivationAutoTapExclusions`, the set `ActivateCatalogAbility`'s auto-tap excludes, so it cannot plan Castle Vantress's own `{U}` for its `{2}{U}{U}, {T}` ability. Each waterbend tap also pays `{1}`, subtracted with `game.WaterbendReduced` before the Phyrexian strike, the activation's own order. |
| `exclude` | no | Comma-separated permanent UUIDs the auto-tapper must NOT consider — the lock-tap UI's reservation list. |
| `phyrexian` | no | #916 — how many of the cost's Phyrexian symbols the announcement will pay with 2 life each (CR 107.4f). Those symbols are struck before planning, exactly as the engine strikes them, so the plan and the `missing` breakdown describe the MANA the announcement still owes. Defaults to 0. Clamped to the number the cost prints rather than rejected: refusing a malformed announce is the announce gate's job, not a read-only preview's. |

Response shape:

```json
{
  "ok": true,
  "plan": ["<uuid>", "<uuid>"],
  "sources": [
    { "card_id": "<uuid>", "name": "Mountain", "zone": "battlefield", "tap": true },
    { "card_id": "<uuid>", "name": "Simian Spirit Guide", "zone": "hand", "exile": true }
  ],
  "missing": null,
  "cost": "{2}{R}{R}",
  "delve_budget": 0
}
```

**#7578:** `x_best`, sent only when the request has `x_best=1` and the
cost has `{X}`, is the largest X the auto-tapper can pay for right now,
priced like the rest of the response and never above `x_max`. Absent when
even X = 0 cannot be paid. The X picker opens at it until the player types
an X; it replaced a client-side count of untapped sources minus one, which
ignored the cost's pips, its `{X}` slots and sources that make more than
one mana.

**#7760:** `optional_best`, sent only when the request has
`optional_best=1`, is a list of `{"index": <i>, "best": <n>}`, one per
optional cost (ADR 0073) whose cost has a mana part, in index order. `best`
is the largest number of payments of cost `i`, up to its `max_times`, at
which the auto-tapper can fund the cast. The other announced choices
(`optional_costs`, `alternative_cost`, `x`, `phyrexian` and so on) are
held as given, except that costs in `i`'s exclusive group are dropped and
`i`'s own count is scanned from 0. A cost is left out when the cast can't be
funded even without it. The cost picker shows it as a hint and blocks
nothing: before this, a kicker the mana couldn't pay looked the same as one
it could, and a multikicker stepper climbed to its printed cap.

**ADR 0100:** `delve_budget` is how many graveyard cards the
announcement may exile to delve — `CastPrice.DelveBudget`, the same
number `cast_spell` refuses a longer `delve_ids` list against. It is
priced for the announcement as it stands (X, the claimed costs, the
convoke taps), so the client's delve picker reads its cap from here.
Absent (zero) for a card with no delve and on the `ability` branch.

**S82 GAP12 (#6479):** `loyalty_budget` is the most loyalty the
announcement may spend as mana of any colour — `CastPrice.LoyaltyBudget`,
the same number `cast_spell` refuses a larger `loyalty_payments` total
against: every symbol one loyalty may pay (coloured, hybrid, Phyrexian,
generic and the mana announced for X; never `{C}`, `{S}`, `{L}` or `{Z}`)
in the cost the taps and delve leave. Absent (zero) for a cast whose
permission grants no such payment and on the `ability` branch.

**#2581:** `x_max` is the spell's printed "X can't be greater than
<count>" (Open the Way's players in the game, Winter's Chill's snow
lands), counted now for the asking seat — the largest X `cast_spell`
accepts, and the same number as the card's own `x_max`. Absent for a
card with no printed ceiling and on the `ability` branch; present at 0
when X = 0 is the only announcement.

`ok` is true when the auto-tapper found a satisfying plan; `plan` is
the ordered list of source IDs the payment spends. **#1285:**
`sources` is the same list in the same order, DESCRIBED — a planned
source is no longer always an untapped permanent. `zone` is where it
is (`battlefield`, or `hand` for a Spirit Guide, #1228); `tap`,
`sacrifice` and `exile` say which components paying with it takes: a
land is `tap`, a Treasure `tap` + `sacrifice`, a Gold or an Eldrazi
Spawn `sacrifice` alone (#1242 — it is never tapped), a Spirit Guide
`exile`. `name` is the card's name; the preview is only answered for
the asking seat's own sources, so a hand card's name is the asker's
own information. A client should show every entry — the modal names
each card that leaves the hand — rather than looking the IDs up on
the battlefield, where a hand source is not. When `ok` is false, `plan`
is omitted and `missing` carries the unpaid mana symbols (same shape
as the `insufficient_mana` error frame's `missing` list). `cost` is
the cost string this cast PAYS — the claimed alternative cost, a
granted permission's override, or the card's printed cost when neither
applies — and the modal renders it next to the plan for context. The
commander tax and the cost modifiers are not folded into that string
(they are generic, and the string is Scryfall brace notation); `plan`
and `missing` are the authority on the total and are computed with
both. Errors: 400 on missing / malformed query params, and on a cast
the engine cannot price (an unclaimable `alternative_cost`, an unknown
`from_zone`, a face the card does not offer); 404 when the game or
card doesn't exist.

### Replay log (S11)

Every successful `Apply` on a Room appends one JSONL line to
`$CMDCTRL_DATA_DIR/replays/<game-id>.jsonl` (stored as `.jsonl.zst` once
a finished table has been quiet for an hour, #7511). Each line is a full
`SnapshotPayload` (the same shape broadcast over WS after an action),
in the order the server produced them. Consumers can stream the file
and re-derive the game timeline.

`GET /games/{id}/replay` returns the log as `application/x-ndjson`.
Authorization: admin or any seat (player / spectator) in this game,
and a signed-in person whose account held a seat in it, through any
session (the Tables page's History, ADR 0158 §1 item 3). Everyone but
the admin waits for the game to end and gets the log filtered for
their own seat (a spectator, the public view). The file does not record who
knew which card, so a filtered replay says no more than that person's live
frames did, and often less (#7948): cards come without their names, a log
line names only a revealed companion or a card its frame shows face up in a
public zone (not a commander in the command zone, which can be secret), and
otherwise reads "a card" and loses the fields that go with a name; a line of
a kind the server does not know keeps only who and when; and a
replacement-order prompt's rows are worded for its chooser alone. Returns
204 when no Apply has fired yet (empty replay). The
crash-recovery dump (single `<game-id>.json` file holding the
latest snapshot) is orthogonal — it exists for server restarts;
the replay log is the additive history.

**Annotations (S31 sub-PR 8).** A replay line may carry an optional
`annotation` object alongside `seq` and `game`. It exists because the
log is a stream of full snapshots: "what happened here" normally has
to be diffed back out of two consecutive lines, and some events are
worth saying outright. The field is written only on the replay /
crash-dump path — no WebSocket `snapshot` frame ever carries one.

```json
{
  "seq": 42,
  "game": { "...": "..." },
  "annotation": {
    "tag": "bot_improvisation",
    "seat": "8a2c0d8e-...",
    "seat_name": "Kess",
    "card": "Grim Tutor",
    "effect": "search my library, then lose 3 life",
    "text": "Grim Tutor: search my library, then lose 3 life (improvised — …)",
    "reason": "no catalog spec for this card",
    "steps": ["move_card", "change_life"]
  }
}
```

| Field | Type | Notes |
|---|---|---|
| `annotation.tag` | string | Grep handle. `"bot_improvisation"` is the only tag today — `grep bot_improvisation replays/*.jsonl` finds every bot improvisation in a game that went wrong. |
| `annotation.seat` / `seat_name` | string | The acting seat. |
| `annotation.card` / `effect` | string | The card played by hand and the intended effect, in the words the table was given. |
| `annotation.text` | string | The exact chat line broadcast, verbatim — the record is what the table was *told*, not a reconstruction. |
| `annotation.reason` | string | The policy's `Decision.Reason`. Always recorded here even when no client is showing reasoning. |
| `annotation.steps` | string[] | The wire action types the bundle applied, in order. |

Everything in an annotation is public information (it repeats the
chat line), so it is safe inside a replay artifact a player can
download.

---

### Granted cast permissions and the top of your library (S42)

Four additive changes, none of them breaking (`v` unchanged):

- **`cast_spell.from_zone` accepts `"library"`** — CR 401.5's "you may
  play lands and cast spells from the top of your library". Only the
  TOP card is ever legal, and only while something grants both the
  permission and the visibility; the server refuses anything else. The
  library is the caller's own for every card in the catalog, and since
  #1035 may be another seat's under a permission that names it — see
  the `from_zone: "library"` note below. `"hand"`, `"command"`,
  `"graveyard"` and `"exile"` are unchanged.
- **`castable_here` and `alternative_costs` on a graveyard or library
  card now include GRANTED permissions**, not only the ones a card's
  own text prints (ADR 0066). A card Snapcaster Mage gave flashback to
  renders the same cast affordance a Faithless Looting does, with the
  synthesised offer in its picker. The offer list is computed for the
  zone's OWNER and is public; `castable_here` is the VIEWER's own
  answer (#1055), which covers both the owner's printed cast and the
  case where somebody else holds the permission (#1022 below).
- **A disturb offer casts the card's BACK face** (#1855, [ADR 0107
  §4](decisions/0107-state-triggers-rebound-disturb-and-damage-prevention.md),
  CR 702.146a, 712.11a). A disturb card in its owner's graveyard is
  stamped front face up, as it sits there (CR 712.8a), with
  `castable_here`, `alternative_cost_required: true` and one
  `alternative_costs` entry, `{ key: "disturb", label: "Disturb {1}{U}",
  mana_cost: "{1}{U}" }`. That entry's `target_mode` / `legal_targets`
  are the BACK face's clause — a disturbed Aura's "enchant creature" —
  because the spell is the back face (CR 712.8c); the front face's own
  clause is not used. `cast_spell` claims it with `from_zone:
  "graveyard"`, `alternative_cost: "disturb"` and `face` 0 or 1: the
  server turns the card over itself, and refuses any other face. No new
  field.
- **An opponent's `library.cards` may now carry exactly one card** —
  the top one, when "play with the top card of your library revealed"
  (Oracle of Mul Daya, Courser of Kruphix) is in force and the viewer
  is a knower of it, or — since #1035 — when the viewer holds a cast
  permission over that library top whose grant carries CR 401.5's look
  (Xanathar, Guild Kingpin). Every other library card stays hidden,
  `count` stays public as before, and a one-shot "reveal the top two
  cards" does NOT open the zone: it makes those cards known without
  making them visible where they sit.

- **An exiled card a permission opens now carries the same announce
  surface a hand card does** (#978): `legal_targets`, `clauses`,
  `modes`, `additional_cost`, `tap_cost`, `target_cost_notes`,
  `phyrexian_symbols` and `alternative_costs`. It did not before,
  because those stamps walked hand, the command zone, the graveyard and
  the library top — all per-seat zones — and exile is a shared
  top-level one, so the client's cast chain had to fall back on
  heuristics for an impulse cast. The gate is the engine's own
  castability predicate (`CastPermissionForLocked`), the same one
  `cast_spell` validates with and the bot enumerator reads.

  **These fields are the GRANT HOLDER's alone.** A legal target set is
  narrowed by hexproof, shroud and "target opponent", so one seat's
  answer is not another's: every other viewer, spectators and admins
  included, gets the card and its public `exile_play` and none of the
  stamps. That is a per-viewer projection of a shared zone, which is
  new — everywhere else, "this stamp is yours" was implied by the zone
  being yours. A grant whose window has not OPENED yet (warp's
  `not_before_seq`) carries the grant and no stamps, because there is
  no cast to target for yet.

  A permission that names a `face` is read against THAT face's catalog
  entry, so a defeated Siege's back-face cast ships the back face's
  modes and target clause rather than the battle's — and so are
  `optional_costs` (ADR 0073), which ride the same key.

  `cant_cast` (ADR 0073 §7) reaches exile and the library top with
  them, because they reach the same stamping function: a permission
  opens a ZONE and a restriction shuts the cast anyway (CR 101.2).
  `castable_here` now respects it — a granted graveyard or library
  card the gate refuses is no longer marked a cast surface.

  Since #1474 it is also clear on a card whose exit an effect has
  paused on its owner's CR 903.9b prompt: a commander an effect is
  shuffling out of a graveyard into its owner's library, for example.
  (Since ADR 0115 an exile, Bojuka Bog's included, no longer pauses.) `cast_spell` refuses that
  card with the pending-prompt error until the owner answers, so the
  bit says the same. No field was added.

**A graveyard card somebody ELSE may cast is stamped for THEM (#1022).**
A `ScopeCards` permission names an object, not a pile — Wrexial's "you
may cast target instant or sorcery card from that player's graveyard" —
and until #1022 such a card reached the wire with nothing on it at all:
the per-seat walk asked "may the zone's owner cast this" and no other
question. The graveyard stamp is now **per holder**:

- the zone's owner gets the PUBLIC answer when the owner may cast the
  card at all (their own permission, or the card's printed flashback /
  escape), which is every case that existed before #1022;
- every OTHER seat that holds a permission over it gets its own copy of
  the stamps, computed for them and delivered on their frame alone —
  `FilterViewFor` drops them for every other viewer, the owner of the
  graveyard and spectators included. Until #1037 that was one seat (the
  first in seat order) and one set of stamps; see below.

**Every holder gets their own stamps (#1037), and the wire shape is
unchanged.** Until #1037 a `CardView` carried ONE seat's answer — the
graveyard took the first seat in seat order and exile the first live
permission — so a card two seats may both cast (a flashback on a card
in your own graveyard under somebody else's Wrexial-style grant, two
impulse grants over one exiled card) left the second holder with the
public zone, the public `exile_play` and no picker. The frame is built
per viewer already, so nothing on the wire had to grow: the server
computes each holder's answer, files it under their seat, and
`FilterViewFor` promotes exactly one.

- **The exported fields carry the answer that is PUBLIC.** Since #1055
  that is the half which is a fact about the CARD IN THIS ZONE rather
  than about a player: `alternative_costs`, `alternative_cost_required`,
  `modes`, `additional_cost`, `optional_costs`, `tap_cost`,
  `target_cost_notes`, `phyrexian_symbols` and `cant_cast`, computed for
  the pile's owner over public state, because a card in a graveyard is
  a card every player may pick up and read. For exile there is no owner,
  so nothing is public there but the grant.
- **A holder's answer replaces it, on their frame only.** Every field
  in the list above travels together, `castable_here` included.
- **`castable_here`, `legal_targets` and `clauses` are never in the
  public half** (#1055). All three answer "what may YOU announce" — the
  first one says so in its name, and the other two are narrowed by
  hexproof, shroud, protection and "target opponent", so one seat's set
  is not another's to read. A viewer with no answer of their own gets
  the card, its public price list, the public `exile_play`, and no cast
  surface.
- **`exile_play` is resolved for the viewer.** It stays PUBLIC and
  still names a seat, but a viewer who holds a permission over the card
  gets THEIR OWN grant rather than whichever live one came first — its
  `cost_override`, its `faces`, its `any_color`. A client that read
  somebody else's would render the wrong button for a cast it is
  allowed to make.
- **A non-knower gets neither.** The stamps name a card as loudly as
  its mana cost does, so the redaction runs first and a holder who
  cannot read the card keeps nothing.

**Reading `castable_here` on a card in somebody else's pile.** The bit
is YOURS (#1055). "The server marked it" IS "I may cast it", in every
pile and for every viewer, so both client readers (`castableFromZone`
for the zone browser, `libraryTopPlayable` for the library top) are
`card.castable_here === true` and nothing else. Until #1055 it was
public and carried the pile OWNER's answer, and each reader had to
pair it with "or `exile_play` names me" to find out which of the two
it was holding.

The engine reaches the same card through the same permission. CastSpell's
`from_zone: "graveyard"` resolves to the caster's own pile and, when the
card is not in it, to the pile it IS in — **only** under a permission
the caster holds (`castSourceZoneLocked`); the bot enumerator walks
every seat's graveyard once anything has granted anything, under the
same rule. A card's own text opens only its OWNER's graveyard, because
flashback, escape and Gravecrawler all print "your graveyard", and a
STANDING permission (Underworld Breach) is scoped the same way for the
same reason — `CastPermissionForLocked` says so now that anything can
ask it about another seat's pile.

**`from_zone: "library"` is the same sentence since #1035.** CR 401.5's
"the top card of your library" used to be checked against the HOLDER's
own library, which scoped every printed library clause by accident and
made a cross-seat permission open nothing at all. The position rule now
reads the library the CARD is in, so Xanathar, Guild Kingpin's "you may
play the top card of their library" is expressible: the cast path finds
the pile the card is in under a permission the caller holds, the
enumerator walks every seat's library TOP under a grant, and the view
stamps that seat's offers on the top card of the library it names. Two
rules ride with it:

- a STANDING library permission with no seat named is "YOUR library",
  exactly as a Breach is "your graveyard" — two Coursers of Kruphix do
  not play lands off each other's revealed top card;
- CR 401.5's other half, the LOOK, comes with the grant. "Play with the
  top card of your library revealed" and "you may look at the top card
  of your library" are per library and derived from the permanents its
  owner controls; "you may look at the top card of THEIR library" is
  per pair and granted by a resolution, so it rides the permission. A
  cross-seat grant without it opens nothing, and one with it puts that
  one card on the holder's wire — the second way an opponent's
  `library.cards` can carry exactly one entry.

`exile_play` is unchanged in name. It is now projected from the
per-player permission store rather than from a field on the card,
which is invisible on the wire. Its `face` key became `faces` in #719
— see below.

**`exile_play.until` and `exile_play.until_player` (#2559).** When the
grant ends: `"end_of_turn"`, `"end_of_next_turn"`, `"next_turn"`,
`"next_end_step"`, `"while_exiled"` or `"until_another"`, and the
player the window is counted against for the three that name one
(`until_player`, absent for the other three). Memory Vessel's grant is
`"next_turn"` counted against its activator, Rocco, Street Chef's
`"next_end_step"` counted against Rocco's controller, and both are held
by EVERY player over the cards they exiled themselves, so the table
reads each other's grants: the client labels a card another seat may
play ("Ana may play it until Bo's next turn") and counts a seat's
playable exile on its pile chip. A label only; whether the viewer may
play the card now is still `castable_here`. Absent when the window is
none of these, and a client that ignores it says "until end of turn".

**`exile_play.condition` and `exile_play.condition_unmet` (#3192).** A
CONDITIONAL grant ("during any turn you attacked with a token, you may
play that card", "if you control a Kavu") carries the printed clause as
`condition` and `condition_unmet: true` while it is false. The grant is
still public and the card is still exiled; the client withholds the play
button while `condition_unmet` is set (the cast would be refused), and
the per-holder `castable_here` is absent for the same reason. Both absent
for an unconditional grant.

**`exile_play.closes_on_pass` (#3490).** `true` on a grant the holder's
next pass of priority ends (`CastPermission.LapseOnPass`): the free casts
of rebound, suspend, discover and cascade ([ADR 0099](decisions/0099-discover.md)
§4). Passing is the decline there, and the card goes where its keyword
sends it. A client that passes on the holder's behalf must therefore not
pass while the viewer has a card in exile with `castable_here` and this
flag: the web client's auto-pass holds (`owesFreeCast`), and a manual
"next" still passes. Public, like the rest of the grant; absent on a grant
that outlasts a pass (impulse exile, warp, foretell).

**`closes_on_pass` on a hand card (#3625).** The hand twin: `true` on a card
in the viewer's own hand that a pass-closed free cast covers (`LapseStaysInHand`,
#3270: Buster Sword, Rishkar's Expertise), where the holder's next pass ends
the window and the card stays in hand. A hand grant is not an `exile_play`
block, so the flag rides the card itself. Per viewer, like `castable_here`;
absent for everyone else. The web client's `owesFreeCast` reads it together
with the granted free offer in `alternative_costs`.

**`exile_play.any_type` (#1573).** "Mana of any TYPE can be spent to
cast it" (Hostage Taker, Gonti, Night Minister, Outrageous Robbery) is
wider than `any_color`: colorless is a type and not a color (CR
106.1b), so a `{C}` in the cost is payable with any mana too. When it
is set, `any_color` is set alongside it, so a client that reads only
the older key still says "any colour". Both are labels only — the
prices in `cast_prices` and the `castable_here` bit already reflect
the fold, because the server prices every cast through the one
pricer. A Phyrexian symbol does not fold (#1589, CR 107.4f): under
either label it stays in the `cast_prices` string as printed —
`{1}{B/P}{B/P}`, not `{3}` — and still counts toward
`phyrexian_symbols`, so the cast may claim it for 2 life with
`phyrexian_life`. When it is paid with mana instead, any mana pays it.

**`phyrexian_granted` (ADR 0131, #2531, omitempty)** sits beside
`phyrexian_symbols` on `CardView`, on `alternative_costs[i]` and on
`activated_abilities[i]`. When the viewer controls a permanent that
lets them pay 2 life for each `{B}` in a cost (K'rrik, Son of
Yawgmoth), `phyrexian_symbols` counts those symbols too — it stays
the ceiling on `phyrexian_life` — and `phyrexian_granted` says how
many of them are the grant's rather than printed Phyrexian symbols.
It counts the `{B}` half of a hybrid symbol and never generic mana,
`{C}` or the black mana a "spend only black mana on X" clause adds.
The price in `mana_cost`, `cast_prices` and the activated-ability row
stays as printed. The server never pays a granted symbol with life
unless the action claims it with `phyrexian_life`, auto-tap included
(`auto_tap` plans the cost as mana), so a client asks only when mana
falls short and keeps an always-available "Pay life for {B}…" entry
for the player who wants it. The same claim works on `declare_attacker`
and `declare_attackers` for a `{B}` attack tax, and the bot's legal
moves carry it as `params.phyrexian_life` and `cost.phyrexian_life`.
Since PR 2 the pair is also on `mana_abilities[i]` (a mana ability's own
mana component, answered with `phyrexian_life` on `activate_mana_ability`)
and on a `pay_unless` entry of `pending_choices` (answered with
`phyrexian_life` on `resolve_choice`), counted for the chooser. A move
label for a payment that spends life now reads "paying N life instead of
mana", because the life may buy a printed `{B/P}` or a granted `{B}`.

**`alternative_costs` lists only offers the caster could pay (#695).**
An offer is stamped when its condition holds, when the caster's life
total is at least its `life` (CR 119.4 — exactly N still appears,
because paying down to zero is legal) and when the board holds enough
cards for its card component (CR 601.2b). `pay_options` is therefore
never present-and-empty any more: an offer with nothing to pay it is
not offered. Mana is deliberately NOT part of the filter — CR 601.2g
lets the caster tap for it after the cost is chosen, so an offer the
seat cannot currently afford is still shown and the auto-tapper is
what answers it. The same predicate decides what the bot enumerator
offers and what `cast_spell` accepts, so a rendered offer is one the
server will take.

**A sacrifice as the price (#1727).** An offer whose card component is
a sacrifice — Dread Return's "Flashback—Sacrifice three creatures",
Fireblast's "you may sacrifice two Mountains rather than pay this
spell's mana cost", Demon of Death's Gate's "pay 6 life and sacrifice
three black creatures" — carries `sacrifice_options` instead of
`pay_options`: the same `LegalTargetsView` the additional cost's
`sacrifice_options` is, built by the same function. Its `cards` are the
caster's OWN permanents that match the clause (CR 701.21a), in payment
order (tokens first, then lower mana value), and `min` == `max` is the
count. The client opens its sacrifice picker on it. The picks still
ride `cast_spell` as `alt_cost_ids` — they pay the offer, which
vanishes when the caster declines it — and never as `sacrifice_ids`,
which is the additional cost's list. The server demands exactly the
count, each permanent named once, each on the battlefield under the
caster's control and matching the clause, and refuses anything else
as `bad_request` with nothing paid; a permanent named to both
`alt_cost_ids` and `sacrifice_ids` is refused the same way (CR 118.3).
The permanents are sacrificed at CR 601.2h with the spell already on
the stack, so their dies triggers resolve first, and a countered spell
leaves them dead. An offer whose clause the caster's board cannot fill
is not stamped at all, which is how a flashback that cannot be paid
leaves its card not `castable_here`. Per viewer, like `pay_options`.

**A discard as the price (ADR 0135 §2, #2412).** An offer whose
`pay_options` cards are DISCARDED rather than exiled or returned —
retrace's land card, Snag's "You may discard a Forest card rather than
pay this spell's mana cost", Foil's "an Island card and another card",
The Infamous Cruelclaw's granted "by discarding a card" — carries
`discards: true` (public, with the rest of the printed offer). The
picks ride `alt_cost_ids` and are discarded at CR 601.2h with the spell
on the stack. An offer with a set rule (Foil) also carries
`pay_options.each_of`, in the shape the sacrifice picker reads: one
group per printed part with the cards that could fill it, and the picks
must fill every group with a different card. Two non-Island cards are
refused as `bad_request` with nothing paid, and an offer whose hand
cannot fill the groups is not stamped.

**A tap as the price (ADR 0135 §1, #2030).** An offer whose card half
TAPS permanents — Orim's Cure's "If you control a Plains, you may tap an
untapped creature you control rather than pay this spell's mana cost",
Battle Screech's "Flashback—Tap three untapped white creatures you
control", Zahid's "pay {3}{U} and tap an untapped artifact you control"
— carries `tap_options` instead of `pay_options` or `sacrifice_options`:
the block an ability's `tap_others_options` ships, the UNTAPPED
permanents the viewer controls that match, in payment order, with `min`
and `max` both the count. `pay_label` is the clause ("an untapped
creature you control"). The client opens the tap picker ("Tap <pay_label>
to cast <card>"), even when exactly the count is offered, and the picks
ride `alt_cost_ids`. They are tapped at CR 601.2h with the spell on the
stack. A cost does not target, so a hexproof creature is listed, and it
is not the {T} symbol, so a creature that arrived this turn is too (CR
302.6). A tapped, opponent's or non-matching permanent, the wrong count,
or a permanent also named in `tap_ids`, `teamwork_ids` or `conspire_ids` on the same cast
(CR 118.3) is refused as `bad_request` with nothing paid. The auto-tapper
never taps a named permanent for the offer's mana. An offer whose board
can't pay the count is not stamped. Per viewer, like `pay_options`.

**Counters as the price (#5390).** An offer that removes counters —
Quilled Greatwurm's "You may cast this card from your graveyard by
removing six counters from among creatures you control in addition to
paying its other costs" — carries the activated ability's counter block
on the offer itself, with the same field names: `counter_cost_n` (6),
`counter_cost_among` (true), `counter_cost_label` ("creatures you
control"), no `counter_cost_kind` (any kinds), and `counter_cost_options`,
the viewer's own matching permanents with the kinds they hold, most
counters first. It has no card component (`pay_options`,
`sacrifice_options` and `tap_options` are absent), and `mana_cost` is the
printed cost. The client opens its counter picker and the payment rides
`cast_spell` in activate_ability's words, never as `alt_cost_ids`:
`counter_source_ids` (one entry per part), `counter_counts` (the count
off each, totalling exactly `counter_cost_n`), and `counter_kind` when
every part is one kind or `counter_kinds`, one per part, when they
differ. The counters come off at CR 601.2h with the spell on the stack,
before any other board cost. A total other than N, a part naming more
counters than its permanent holds or a kind it doesn't hold, a
(permanent, kind) named twice, an opponent's or non-matching permanent,
or a counter payment on a cast that claims no such offer is refused as
`bad_request` with nothing paid. An offer whose board holds fewer than N
counters in all is not stamped (CR 118.3). `counter_cost_options` is
per viewer, like `pay_options`, and is stripped from a public pile; the
count, kind, clause and shape are printed and stay public with the
offer.

**X counters as the price (#5679, CR 107.3a / 107.3b).** A flashback that
removes X counters (Light Up the Night's "Flashback—{3}{R}, Remove X
loyalty counters from among planeswalkers you control. If you cast this
spell this way, X can't be 0.") is the same block with
`counter_cost_variable: true`: `counter_cost_n` is the floor (1),
`counter_cost_kind` the printed kind (`"loyalty"`) and `counter_cost_max`
the most the viewer could remove right now. The counters removed are the
spell's X, so the offer has `x_locked_at_zero: false` although its
`mana_cost` has no {X}. The client does not ask for X: it opens the
counter picker and sends the total of `counter_counts` as `x_value`. The
engine refuses a total that differs from `x_value` or is under the floor
as `bad_request`, with nothing paid. A viewer whose permanents hold no
such counter is not shown the offer.

**Awaken (ADR 0135 §3, #2411, CR 702.113).** An awaken offer is keyed
`awaken`, labelled as printed ("Awaken 4—{5}{B}{B}"), and adds a target:
its statement is the spell's own clauses followed by "target land you
control" (CR 702.113b: the land is a target only when the awaken cost is
paid). When that statement has more than one clause the offer carries
`clauses`, one `LegalTargetsView` per clause in printed order with its
own legal set, exactly as a card's `clauses` does (#764), and the client
walks them in order; a spell with no target of its own (Coastal
Discovery) has the land alone, in `legal_targets`. `clauses` is per
viewer and stripped from a public pile with `legal_targets`. The land
clause does not require a different object from the spell's own, so
Earthen Arms may name one land twice (CR 601.2c). `purpose.awaken_land`
is the N. A cast for the mana cost that names the land is refused as
`bad_request`, and so is an awaken cast that names no land. On
resolution the land gets its N +1/+1 counters first and then becomes a
0/0 Elemental creature with haste that is still a land, with no
duration.

**Emerge (ADR 0135 §4, #2416, CR 702.119).** An emerge offer is keyed
`emerge` and labelled as printed ("Emerge {5}{U}{U}", or "Emerge from
artifact {5}{B}{B}" for CR 702.119b's variant). It is a sacrifice of one
permanent, so it carries `sacrifice_options` (`min` == `max` == 1) and
`pay_label` ("a creature", "an artifact"), and two more fields:
`reduces_by_mana_value: true`, and `sacrifice_prices`, keyed by the
instance IDs in `sacrifice_options`, each `{ mana_value, price }`: the
candidate's mana value (a token that isn't a copy is 0) and the mana the
cast owes with it sacrificed ("{1}{U}{U}" over a four-drop), priced by
the server's one pricer, commander tax and the board's cost modifiers
included. The reduction comes off the generic part only (CR 118.7a),
after any increase and never below {0} (CR 601.2f); `mana_cost` stays
the printed emerge cost. `sacrifice_prices` is per viewer and stripped
from a public pile with `sacrifice_options`. The pick rides `cast_spell`
as `alt_cost_ids`, exactly one permanent. The auto-tap preview
(`GET /games/{id}/auto-tap-preview`) takes
the same pick as `alt_cost_ids` on its query string, so its `cost`,
`plan` and `missing` are for the reduced price. A permanent named to any
sacrifice cost on a cast (`alt_cost_ids` under a sacrifice offer, or
`sacrifice_ids`) may still be tapped for mana by the auto-tapper before
it is sacrificed (CR 601.2g before 601.2h), but no mana ability that
sacrifices it is planned. The sacrifice happens at CR 601.2h with the
spell on the stack, and the stack item's paid-cost record keeps the
objects the alternative cost paid with (`PaidCost.AltCostObjects`, kept
by a CR 707.10 copy and by the permanent the spell becomes).

**Harmonize (#3931, CR 702.180, ADR 0135 amendment 2026-10-16).** A
harmonize offer is keyed `harmonize`, labelled as printed ("Harmonize
{5}{R}{R}"), and claimable only from the graveyard (`from_zone`
`graveyard`), where flashback is. Its card half taps UP TO one untapped
creature the viewer controls, so it carries `tap_options` with `min` 0
and `max` 1 (tapping none is a legal payment, and the offer is stamped
with no creature to tap), `pay_label` ("up to one untapped creature you
control"), `reduces_by_power: true`, and `tap_prices`, keyed by the
instance IDs in `tap_options`, each `{ power, price }`: the creature's
power, clamped at zero, and the mana the cast owes with it tapped, priced
by the server's one pricer. The reduction comes off the generic part, and
off an announced {X} once the printed generic is gone (CR 601.2f), never
below {0}; `mana_cost` stays the printed harmonize cost. `tap_prices` is
per viewer and stripped from a public pile with `tap_options`. The pick
rides `cast_spell` as `alt_cost_ids`, none or one creature; the auto-tap
preview takes it the same way and prices the reduced cost. The creature
is tapped at CR 601.2h with the spell on the stack, may have arrived this
turn (CR 302.6), and is never tapped for the spell's mana. A tapped,
opponent's or non-creature permanent, or two creatures, is refused as
`bad_request` with nothing paid. A spell cast this way is exiled any time
it would leave the stack. An effect that grants harmonize (Songcrafter
Mage) stamps the same offer, priced at the card's mana cost.

**What a flip could hit (#7585, CR 708.8).** A face-down offer (morph,
megamorph, disguise) carries `turned_up_targets`: the instance IDs the
card's own "when this is turned face up" trigger could target now. They are
not targets of the cast. The field is absent for a card with no such trigger
and for one with nothing to target, and is stripped from a public pile with
`legal_targets`. The bots read it to weigh the face-down cast against the
face-up one.

**What the flip costs (#7635, CR 702.37e, 702.168d).** The same offer carries
`turn_up_cost`: the mana printed as the card's morph, megamorph or disguise
cost, in brace notation (`"{3}{G}{G}"`). It is not part of this cast's price.
It is absent when the cost is not mana. It is sent wherever the offer is, so
never for a card the viewer may not see.

## Optional additional costs and the cast gate (S42, ADR 0073)

Two additive fields on `CardView` and one on `cast_spell`, both
readable by every client that ignores them.

- **`cast_spell.optional_costs`** (`[]int`, omitted when empty) is the
  CR 601.2b announcement of which optional additional costs the caster
  is paying — kicker, multikicker, buyback (#664). They are POSITIONS
  in the card's `optional_costs`, not keys, because a position is what
  the server's paid record holds. **Paying one N times is naming its
  index N times**: a Wolfbriar Elemental kicked three times sends
  `[0, 0, 0]`, which is how multikicker (CR 702.33d) announces its
  count without a second field. The server normalises the list to
  ascending order, so two clients that picked the same costs in
  different orders produce the same announcement.

  The MANA half of a claimed cost joins the total at CR 601.2f, after
  the alternative-cost swap and the commander tax and before the cost
  modifiers. The CARD half rides the existing flat `discard_ids` /
  `sacrifice_ids` lists, walked against one ordered payment plan — the
  mandatory additional cost first, then each claimed optional cost in
  index order. A claim the card does not offer, or one naming a
  once-only cost twice, is a rejected cast rather than an ignored
  field.

- **`CardView.optional_costs`** is the offer side: `index`, `key`
  (`"kicker"`, `"multikicker"`, `"buyback"`), the printed `label`, the
  `mana_cost`, `max_times` (1 for kicker and buyback, the multikicker
  cap above that — which is what turns the client's checkbox into a
  stepper), and the card-shaped halves `discard_cards` and
  `sacrifice_options` in the same shape `additional_cost` gives them.
  A present-and-empty `sacrifice_options` means the offer cannot be
  taken right now (a Constant Mists with no land), exactly as it does
  for a mandatory cost.
  **`x_min`** (#3232, omitted at 0) is the floor on the announced
  `x_value` while this offer is paid, for a kicker whose `mana_cost`
  contains {X} (Thieving Skydiver's "Kicker {X}. X can't be 0" is 1).
  The client asks for X once such an offer is chosen and opens the
  picker at the floor; the server refuses a cast under it, and refuses a
  non-zero `x_value` when the offer is not chosen.

  `key` is not unique on a card. "Kicker {R} and/or {W}" (CR 702.33b,
  #2153) is two offers that both carry `key: "kicker"`, each with
  `max_times` 1 and its own `label` and `mana_cost`; claim either, both
  (`[0, 1]`) or neither by `index`. No field was added for it.

  Unlike `alternative_costs` these COMPOSE with the radio list: an
  alternative cost replaces the mana cost and an optional one adds to
  whichever cost is being paid, so the client renders them as toggles
  inside the same picker rather than as a prompt of their own.

- **`CardView.cant_cast`** is the printed clause that stops the card
  being cast from the zone it is in right now (#760) — "Each player
  can't cast more than one spell each turn", "Cast this spell only if
  you control a legendary creature or planeswalker". Absent, which is
  nearly always, means nothing refuses the cast. Since #1316 the same
  bit and the same clause also cover a per-player ban a resolved spell
  GRANTED with a duration ("Until your next turn, your opponents can't
  cast spells from anywhere other than their hands", Avatar's Wrath) —
  the source card is often gone (exiled) by the time the ban is read,
  which is exactly why it is stored rather than derived; the clause
  itself is unaffected and still travels as plain text.

  It is the STAMP of the one announce-time cast gate that `CastSpell`
  and the bot enumerator both call, so a card carrying it is one the
  server WILL refuse: grey it and show the clause rather than
  dispatching `cast_spell` and surfacing a toast. `castable_here` is
  cleared alongside it. PUBLIC — a Rule of Law on the battlefield is
  visible to everyone, and the clause is printed on a card in a public
  zone — which since #1055 `castable_here` is NOT: the clause is a fact
  about the card, the bit is an answer about you. Cleared with the rest
  of the cost surface on the non-knower redaction, because a
  legendary-sorcery clause says more about a face-down card than its
  mana cost does.

  A cast that races the stamp (the board changed between the snapshot
  and the click) comes back as `bad_request` with the clause in the
  message.

**`exile_play.face` became `exile_play.faces` (#719, CR 715.4).** The
field says which printed faces a grant opens, and it had to stop being
a single `omitempty` integer for the reason the trap below names: zero
is both "this grant does not speak about faces" and a real face index,
and an adventure card's creature half — the one half CR 715.4 opens
from exile — IS face 0. A list says "none" by being absent and "face
0" by being `[0]`. Absent still means the card's own layout decides,
which is what `faces` and `layout` already tell the client. Present
means those faces and no other; every grant anything declares today
names exactly one. Breaking within `v` only in the sense that a reader
of the old key sees nothing rather than something wrong — the field
was advisory, because the server settles the face from the grant
rather than from the request.

### Gift (#1267, ADR 0089)

Gift (CR 702.174) is one more optional cost, keyed `"gift"`, whose
payment is choosing an opponent rather than paying anything. Three
additive fields; a client that ignores them never promises a gift and
casts every gift card as its printed ungifted spell.

- **`cast_spell.assist_player`** ([ADR 0150](decisions/0150-other-players-pay-any-player-offers-and-assist.md) §4, CR 702.132a; player ID string, omitted when nobody is asked) is the player the caster asks to help pay the generic mana of a spell with assist. Refused (`bad_request`) on a spell without assist, on a forced cast, when it names the caster or a player who has left, and when the total cost has no generic part. The card's cast surface offers it as `assist: { max, players }` (per viewer: `max` is the generic part of the total cost for the default announcement, commander tax and cost modifiers included; `players` every other player still in the game). A cast with it is validated in full and then **parked** before anything is tapped, paid or moved: the helper gets a `pay_amount` with `resource: "mana"`, `unit: "assist"`, `min` 0 and `max` the smaller of the generic and what their pool and untapped sources can make, plus `assist: { caster, spell, spell_name, mana_cost?, generic }` (public on every seat's view). The helper answers `resolve_choice { choice_id, amount }`; an amount they can't fund now is refused with the prompt kept. The answer casts the spell again with that much of its generic paid from the helper's pool, then their auto-tapper, and the rest from the caster, both payments planned before either is made (CR 601.2h): if either side is short nothing is paid and the caster gets an `effect_error` log line. A helper who leaves pays 0 and the cast goes on unassisted; a caster who leaves has the prompt withdrawn. A helper who could pay nothing is not asked. The stack item's `paid` records `assistedBy` and `assistPaid`. **`cancel_assist { choice_id? }`** (player-scoped) withdraws the caster's own parked request; nothing was paid, so the cast is simply not made. Bots answer 0 and never ask.
- **`cast_spell.gift_opponent`** (player ID string, omitted when no
  gift is promised) is the opponent the gift is promised to. It rides
  WITH the gift offer's index in `optional_costs`: required exactly
  when that index is announced, and a rejected cast — never an ignored
  field — when sent without it, when it names the caster, or when it
  names a player who has left the game.

- **`OptionalCostView`** gains `chooses_opponent` (true on a gift
  offer) and `opponent_options` (the player IDs the gift may be
  promised to — every other player still in the game; absent on a
  gift offer means nobody is left and the offer cannot be taken). It
  also gains the target-clause trio `target_mode` / `legal_targets` /
  `clauses`, in exactly the shape `alternative_costs` gives cleave: the
  clause the spell has WHEN THIS COST IS PAID (CR 702.174m — Long
  River's Pull's promised "target spell", Wear Down's two targets,
  Valley Rally's target that only a promised cast has). Absent when
  paying the cost leaves the card's own clause alone, which is every
  buyback and most kickers. **#1716:** not only gift — a kicker,
  teamwork or blight offer carries the trio too when paying it widens
  the clause (Bloodchief's Thirst's kicked "target creature or
  planeswalker", Too Evil to Stay Dead's teamwork lifting "mana value 4
  or less"). No new field; a client that already takes its clause from
  the first ticked offer carrying one needs no change. Per viewer, like
  every legal set.

- **`OptionalCostView.paid_set_targets`** (S10-15, #6479:
  `{ costs: [int, ...], sets: [{ target_mode?, legal_targets?, clauses? }, ...] }`)
  is the clause for each COMBINATION of several offers paid together,
  for a card whose brackets rewrite one clause jointly (Cleaver Blow's
  multicleave: "Destroy target [nonblack] creature [with mana value 3 or
  less] [an opponent controls]"). `costs` are offer indices; `sets[m]` is
  the clause when exactly the costs whose bit is set in `m` are announced
  (bit k is `costs[k]`), so `sets[0]` is the printed clause. It rides the
  first offer in `costs` only, and while it is present no offer carries
  its own trio. A client that ignores it takes the card's own clause,
  which the server refuses for a cast whose brackets widen it. Per viewer.

- **`StackItemView.gift_to`** (player ID string) is who a spell on the
  stack promised its gift to; absent when it promised none. Public: a
  responder needs it, because a promised Long River's Pull counters
  any spell and an unpromised one only a creature spell.

### Teamwork and blight (#1703, ADR 0073 amendment 2026-09-28)

Two more optional costs, keyed `"teamwork"` (CR 702.194a) and `"blight"`
(CR 701.68a), announced by index in `optional_costs` like a kicker. What
is new is only what the caster names while paying. All four fields are
additive; a client that ignores them never announces either cost and casts
the card unpaid.

- **`cast_spell.teamwork_ids`** (`["<uuid>", ...]`) are the creatures tapped
  for an announced teamwork cost: any number of the caster's untapped
  creatures whose total **effective** power (`power` on the card view) is at
  least the teamwork number. Summoning-sick creatures may pay — this is not
  the `{T}` symbol. Refused, never ignored, when sent without the teamwork
  index; refused with `the tapped creatures' total power is below the
  teamwork number` when they fall short (including none named); a tapped
  creature, an opponent's creature, a repeat or a creature also in `tap_ids`
  is `bad_request`. The creatures are tapped with the spell on the stack and
  are never spent by `auto_tap`.

- **`cast_spell.conspire_ids`** (`["<uuid>", "<uuid>"]`, #5688, CR 702.78a) are
  the two untapped creatures tapped for an announced conspire cost (an
  `optional_costs` entry whose `key` is `conspire`, Raiding Schemes' grant),
  each sharing a colour with the spell: the cards of that entry's
  `tap_others_options`. Two per conspire cost announced, so four when two
  Raiding Schemes give the spell two costs and both are paid (CR 702.78b). It
  is a list apart from `teamwork_ids`, so a spell whose own cost taps
  permanents there (New Blood, teamwork, escalate's taps, a replicate cost
  that taps) can be conspired too, with different permanents: one named on
  both lists, or also in `tap_ids`, is `bad_request` with nothing paid, as is
  the list sent without the conspire index. `tap_others_options` on the
  conspire entry is not narrowed by the spell's own cost; the client leaves
  out what the cast already taps. The creatures are tapped with the spell on
  the stack, are never spent by `auto_tap`, and the auto-tap preview accepts
  `conspire_ids` on its query string. Additive: a cast that pays conspire and
  nothing else on `teamwork_ids` may still name the two creatures there, as
  clients before #5688 do.

- **`cast_spell.blight_ids`** (`["<uuid>"]`, exactly one) is the creature an
  announced blight puts its N -1/-1 counters on — a creature the caster
  controls. One that dies of the counters is a legal choice and still pays.
  The counters are a COST: a replacement worded "if an effect would put"
  (Doubling Season) does not apply (CR 614.16); one that names no effect
  (Winding Constrictor, Vizier of Remedies) does.

- **`OptionalCostView`** gains `teamwork` (N) with `teamwork_options` (the
  viewer's untapped creatures; present-and-empty when their positive powers
  together do not reach N, so the client greys the toggle), and `blight` (N)
  with `blight_options` (the viewer's creatures; present-and-empty when they
  control none, CR 701.68b).

- The auto-tap preview (`GET /games/{id}/auto-tap-preview`) accepts
  `teamwork_ids` and `blight_ids` on its query string, with the meaning above:
  the creatures they name are not planned for mana.

- **Blight X** (#2174, CR 701.68a / 107.3a): "As an additional cost to cast
  this spell, blight X" (Soul Immolation) ships as `additional_cost:
  { blight_x: true, blight_x_max, blight_options, demands_x: true, label }`.
  The announced `x_value` is the number of -1/-1 counters, put on the ONE
  creature named in `blight_ids` (at X = 0 the creature may be omitted).
  `blight_x_max` is the greatest toughness among the viewer's creatures —
  absent at 0 — and an `x_value` above it is refused. Additive within
  schema v7.

## One list of cast prices, and the printed cost's place in it (#1012, #1015)

One additive field on `CardView`, and a sharper meaning for two that
were already there. A client that ignores the new one behaves exactly
as it did.

- **`CardView.alternative_cost_required`** (bool, omitted when false)
  says the PRINTED mana cost is not one of the prices this cast may
  claim out of the zone the card is sitting in, so the caster must name
  one of `alternative_costs`. A Faithless Looting in the graveyard is
  castable at its flashback cost and at nothing else (CR 702.34a), and
  a card whose zone a PERMISSION prices — a Snapcaster'd instant, a
  library top under Bolas's Citadel — is the same shape.

  Absent, which is every ordinary hand cast, every command-zone cast
  and a Gravecrawler whose graveyard permission carries no price,
  means the printed cost is on the menu as usual. This field is a
  ZONE-and-payability answer only — see the `printed_cost_timing_closed`
  amendment below for the orthogonal "is now the moment" question.

  Read it in the cost picker: the "its mana cost" row is not an option
  the player declined, it is one the card does not offer from here, so
  it is DROPPED rather than greyed, and the picker's default becomes
  the first offer. Before this field the client inferred the answer
  from the shape of the offer list, which is right for the two common
  cards and wrong for a Gravecrawler under an Underworld Breach, where
  the printed cost and the granted escape cost are both live.

  Stamped and stripped with `alternative_costs`: it is only meaningful
  beside the list it qualifies, so a bystander who gets no offers for
  an exiled card gets no flag either, and a non-knower's redaction
  clears it.

- **`castable_here` is now derived from the price list and the cast
  gate, and from nothing else** (#1015). It used to be set the moment
  a card's own text or a permission opened the zone, and never revisited
  when the offers that followed came back EMPTY — so an escape card in
  a graveyard too small to pay for it rendered a cast button with no
  offer behind it and the announce path refused the click with
  "an alternative cost must be claimed to cast this card from here".
  The bit is now `no cant_cast && at least one claimable price`, which
  covers the #978 gate case as a special case of the same sentence.

  Unchanged: it is never set on a hand or command-zone card (both are
  cast surfaces for everything in them), and exile keys its button off
  `exile_play`. The bit was still PUBLIC after #1015; #1055 below is
  where it stopped being.

## A search option that casts from the graveyard (#7147)

One additive field on `CardView`. A client that ignores it behaves exactly
as it did.

- **`CardView.casts_from_graveyard`** (bool, omitted when false) marks a
  `search_library` option its owner may cast from the graveyard by its own
  text: flashback, escape, or "you may cast this card from your graveyard".
  Dread Return carries it, Zombify does not. Only the searcher is sent the
  options. The heuristic bot reads it when the search puts the card into its
  graveyard (`Config.PriceGraveyardSearch`, docs/bot.md). Computed on every
  view, never stored, so no snapshot change.

## What a searched card does in the graveyard (#7566)

Two additive fields. A client that ignores them behaves exactly as it did.

- **`CardView.graveyard_uses`** (int, omitted when zero) counts what a
  `search_library` option does while in a graveyard beside a cast: each
  activated or triggered ability that functions there (Hellspark Elemental's
  unearth, Bloodghast's landfall return) and dredge. Set beside
  `casts_from_graveyard`, on the options only the searcher is sent.
- **`PurposeView.death_payoff_creature_cards`** (bool, omitted when false)
  marks a `death_payoff` row that also fires when a creature card is put
  into a graveyard from anywhere but the battlefield: Syr Konrad, the Grim.

The heuristic bot reads both when a search puts the card into its graveyard
(`Config.GraveyardPickByUse`, docs/bot.md). Computed on every view, never
stored, so no snapshot change.

## A card that leaves the graveyard, and a look's bin (#7643's audit)

One more additive field, and two old ones in one more place. A client that
ignores them behaves exactly as it did.

- **`CardView.leaves_graveyard`** (bool, omitted when false): the card's own
  text takes it out of a graveyard as soon as it is put there. Worldspine
  Wurm and the Incarnations shuffle themselves into their owner's library;
  Kozilek, Butcher of Truth, Emrakul, the Aeons Torn and Ulamog, the Infinite
  Gyre shuffle the whole graveyard in. That trigger is no longer counted in
  `graveyard_uses`. Bone Rattler's exile pays out (four Skeletons), so it is
  still a use and does not set the field.
- The options of a look into the chooser's own library (`choose_cards`, the
  ones that already carry `purpose` and `ability_rows` since #7411) now carry
  `casts_from_graveyard`, `graveyard_uses` and `leaves_graveyard` too, so a
  look that puts the rest into the graveyard (Forbidden Alchemy, Professor
  Onyx's +1) can price what it bins.

The heuristic reads them as `Config.LookBinsByUse` and
`Config.GraveyardLeaversWorthless` (docs/bot.md). Computed on every view,
never stored, so no snapshot change.

## A hand card's flashback cost (#6639)

One additive field on `CardView`. A client that ignores it behaves exactly
as it did.

- **`CardView.flashback_cost`** (string, omitted when empty) is the printed
  flashback cost (CR 702.34a) of a card in a HAND, in `mana_cost`'s brace
  notation: Strike It Rich in hand carries `"{2}{R}"`. In hand that cost is
  not an offer (it is claimable only from a graveyard), so
  `alternative_costs` leaves it out; this says the card is a cast again once
  it is there. It is read off the catalog's `flashback` alternative cost,
  and only a cost that is mana alone crosses: Cabal Therapy's
  "Flashback—Sacrifice a creature" and Conflagrate's discard do not. It is
  printed on the card, so a viewer shown the card reads it too, and an
  unknown card never carries it. Absent in every other zone, where the
  offer itself is the answer. The heuristic bot credits a cast from hand
  with what the graveyard cast keeps (`Config.PriceHandFlashback`,
  docs/bot.md). Computed on every view, never stored, so no snapshot change.
- **`CardView.flashback_life`** (int, omitted when zero; #7242) is the life
  the same flashback cost pays beside its mana. A flashback that is mana and
  life and nothing else now crosses too: Deep Analysis in hand carries
  `flashback_cost` `"{1}{U}"` and `flashback_life` `3`. Set only beside
  `flashback_cost`, stripped with it from a face-down card, and computed on
  every view, so no snapshot change. The heuristic credits such a flashback
  only while its life is below the bot's (`Config.DiscardSeesGraveyard`).

## A hand card's jump-start and retrace costs, and a graveyard's dredge (#6639, #6900)

Three additive fields on `CardView`. A client that ignores them behaves
exactly as it did.

- **`CardView.jump_start_cost`** and **`CardView.retrace_cost`** (strings,
  omitted when empty) are `flashback_cost`'s siblings for a card in a HAND
  with jump-start (CR 702.133a) or retrace (CR 702.81a): the mana of the
  graveyard cast, which is the card's own mana cost (Risk Factor carries
  `jump_start_cost` `"{2}{R}"`, Monstrify `retrace_cost` `"{3}{G}"`). Both
  casts also discard a card as a cost (jump-start any card, retrace a land
  card); the field says the card is a cast again once it is in the
  graveyard, at the price of another card. Read off the catalog's
  `jump-start` and `retrace` alternative costs; a cost that asks for more
  than the mana and the discard does not cross. Printed on the card, so a
  viewer shown the card reads it too, and an unknown card never carries
  it. Absent in every other zone.
- **`CardView.dredge`** (int, omitted when zero) is N on a card in a
  GRAVEYARD with dredge N of its own (CR 702.52a): Moldervine Cloak carries
  `2`. A graveyard is public, so every viewer reads it. A dredge another
  permanent grants (The Necrobloom's lands) is not the card's own and is
  not counted. Absent in every other zone. This is not the
  `optional_replacement` prompt's `dredge`, which says what one offered
  dredge mills.

The heuristic bot reads all three (`Config.PriceHandRecastDiscard`,
`Config.ExileReadsDredge`, docs/bot.md). Computed on every view, never
stored, so no snapshot change.

## The cost picker's own clock: `printed_cost_timing_closed` and `timing_closed` (#1686, 2026-09-28)

Two additive fields, and a fix to a HAND-zone gap the ones above never
covered: before this, `castStampsFor` (the function behind
`alternative_costs`, `alternative_cost_required` and everything else
in this section) was called for a card in HAND with a hard-coded
`nil` permission — a hand's own printed text never needed one before
S42's granted permissions existed, since CR 601.2 already opens the
hand. Miracle (#1665) is the first keyword that grants a HAND-zone
offer (`CastPermission{Zone: hand, AltCostKey: "miracle", Timing:
flash}`), and under a `nil` grant `CastOffersForLocked` refuses a
`RequiresGrant` offer outright — so a live miracle grant was invisible
on the wire, in EVERY zone. Fixed by looking the permission up for
hand and the command zone exactly as the graveyard and library
branches already did; nothing changes for a card with no grant, which
stays every card that isn't a live miracle.

With the grant now visible, the second gap: `alternative_cost_required`
and the offer LIST are a ZONE-and-payability answer, deliberately
blind to timing (CR 307.1) — the exile strip's informational
`cast_prices` badge reads the same list while a sorcery is between
windows on purpose (#1389), so it must not go empty just because now
is not the moment. A live miracle grant needed a genuinely SECOND
signal: it opens its own claim at instant speed (CR 608.2g) and says
nothing about the printed one, which stays whatever timing the card
prints — a sorcery for Terminus. Drawn on another player's turn (or,
just as often, in the card's own owner's DRAW step — sorcery speed
needs a MAIN phase, and the draw step is not one), the printed claim
is closed while the miracle claim stays open, and before this pair of
fields the picker had no way to tell the two apart.

- **`CardView.printed_cost_timing_closed`** (bool, omitted when false)
  says the printed mana cost IS one of the prices this cast may claim
  (`alternative_cost_required` is false) but the engine will refuse it
  RIGHT NOW for timing. Stamped only when the card also carries at
  least one entry in `alternative_costs` — the picker never opens over
  a card with nothing else to offer, so a plain sorcery gains no stamp
  here regardless of the step, and the overwhelming majority of cards
  in every frame are untouched.
- **`AlternativeCostView.timing_closed`** (bool, omitted when false) is
  the same question asked of ONE offer: the engine will refuse this
  specific claim right now even though its zone and payability both
  check out. Every S22 keyword (overload, evoke, cleave, flashback,
  escape, warp) answers to the card's own printed timing or a wider
  per-player grant the same way the printed cost does, so this stays
  false for them; miracle's claim is the one with a clock of its own
  independent of the card's.
- **Two instances of one keyword** (#3938, [ADR 0066](decisions/0066-granted-cast-and-play-permissions.md)
  decision 3 as amended 2026-10-16). A card that prints flashback and is
  granted flashback (Lier, Past in Flames) carries both in
  `alternative_costs`: the printed one under `"flashback"`, the granted one
  under `"flashback/granted"`, each with its own `mana_cost` and `label`.
  `cast_spell`'s `alternative_cost` names either one. The spell on the stack
  records `"flashback"` for both.

Both are derived from `game.CastTimingOpenLocked`, under the grant
narrowed to the specific claim being asked about
(`CastPermission.ForClaim`) — the same narrowing `CastSpell` applies
before its own timing check, so the picker and the announce path
cannot disagree. Both are public, the same reasoning
`ActivatedAbilityView.timing_closed` already gives: whose turn it is,
what is on the stack and the battlefield's own grants are all public
facts.

**Read them in the cost picker, and nowhere else.** `printedCostCastableNow`
and `castableAlternativeCostsOf` (`targeting.ts`) are the two new
readers; `printedCostClaimable` and `alternativeCostsOf` are
unchanged and still answer the zone-and-payability question alone,
because the zone browser's button label and `canCastFromHand`'s
tooltip both want that question specifically — a card whose sorcery
window happens to be shut right now is not "uncastable from this
zone", and conflating the two would print the wrong sentence in a
tooltip that already has the right one from `legal_moves`.

Additive on the wire (`v` unchanged): a client that ignores both
fields behaves exactly as it did before this amendment, for every
card that doesn't carry a granted alternative cost with its own clock
— which today is every card except a live miracle.

## `castable_here` is the viewer's own answer (#1055, 2026-09-21)

One narrowing on `CardView`, additive in the `omitempty` sense — the
field goes out on FEWER frames, never on more, so a reader that already
falls back to `false` for an absent bit needs no change and `v` does
not move.

**`castable_here` now means "YOU may cast this from here", on every
frame.** It is stamped only for a seat that may actually make the cast
— the pile's owner for a printed flashback or escape, the holder of a
`CastPermission` over the card for a granted one, both of them on their
own frames when both are true — and is absent for everybody else,
spectators and admins included.

It used to be public and to carry the PILE OWNER's answer, which is two
different sentences depending on the card: "the owner may cast this",
which is not a statement about the viewer at all, and "YOU may cast
this" on a card the viewer held a grant over. Both client readers
therefore had to read a PAIR — the bit, and whether the (also public)
`exile_play` named this viewer — to answer the only question they
actually had. That is the S48 [#891](https://github.com/krakenhavoc/cmd_and_ctrl/issues/891)
shape: a field whose NAME is a statement about the viewer and whose
VALUE was a statement about somebody else.

**What stays public, and why.** The line is "is this a fact about the
card in this zone, or about a player". A card in a graveyard, or on top
of a revealed library, is a card every player may pick up and read, so
what it prints stays on every viewer's copy: `alternative_costs` and
`alternative_cost_required`, `modes`, `additional_cost`,
`optional_costs`, `tap_cost`, `target_cost_notes`, `phyrexian_symbols`
and `cant_cast`. They are computed for the pile's owner, over public
state — an escape offer is priced by the size of a graveyard everybody
can count.

`legal_targets` and `clauses` go with `castable_here` instead: hexproof,
shroud, protection and "target opponent" all narrow a target set by WHO
IS ASKING, so one seat's list is not another's to read. The server has
said exactly that about a spectator since #978; this is the same
sentence applied to the bystander a public stamp used to reach.

**For a client.** Both readers collapse to the bit:
`castableFromZone(card, zoneKind)` and `libraryTopPlayable(zone)` no
longer take the viewer's or the owner's seat. `exile_play` keeps its
own job — it is public, it names the seat the permission was granted
to, and the impulse button reads it for the grant's face, cost and
label — but it is no longer part of ANSWERING whether this viewer may
cast. A face swap (`cardAsFace`) replaces `castable_here` with the
chosen face's own, along with the rest of the announce surface — see
the per-face section below.

**The hand and the command zone answer per viewer too (#1166,
2026-09-21).** The same narrowing, on the two zones #1055 left alone.
The command zone is PUBLIC — every seated player is a knower of every
card in it — and nothing stripped it, so a commander with a target
clause put its owner's `legal_targets` on all four frames for a cast
CR 903.4 gives one seat. A REVEALED hand card (Thoughtseize, Telepathy)
is the same shape with a narrower audience. Both are routed through the
same per-viewer promotion every other cast surface uses now, so
`legal_targets` and `clauses` reach the hand or command zone's OWNER
and nobody else. `castable_here` was never involved: the server only
ever sets it for a graveyard or a library top, because every card in a
hand or a command zone is a cast candidate and an always-true flag
would be noise. A hand is still not a public zone, so a revealed card
also drops the cost-shaped announce fields on a non-owner's frame —
see the section below, which is where that rule now lives.

## Announce data per castable face (#992, 2026-09-21)

**`faces[i]` carries the same announce block `CardView` does.** A card
can be TWO castable objects (ADR 0034): a modal DFC's faces are
independently playable (CR 712.11b), and CR 715.3 lets an adventure
card's caster choose the creature or the Adventure. The wire carried
exactly one announce block — for the face that is UP, which for a card
in hand is always face 0 — so a client that let the player pick the
other half had to CLEAR it, because the front's answers are actively
wrong attached to the back. A targeted Adventure half (Stomp, Petty
Theft, Swift End) therefore reached `cast_spell` with no target picker
ever opening.

Each entry of `faces` now carries, with the same keys and the same
meanings they have on the card: `target_mode`, `legal_targets`,
`clauses`, `modes`, `additional_cost`, `optional_costs`, `tap_cost`,
`alternative_costs`, `alternative_cost_required`, `target_cost_notes`,
`phyrexian_symbols`, `cant_cast` and `castable_here`.

- **Only on a face a cast may actually choose.** That is
  `game.CastableFaces` — both halves of a modal DFC and of an adventure
  card, the front alone of a transform card — narrowed by a grant that
  NAMES faces, because CR 715.4's Adventure permission opens the
  creature and no other. On every other face the fields are simply
  absent, which reads correctly as "this half announces nothing". A
  single-faced card ships no `faces` at all, so this costs the ~33,000
  ordinary oracle IDs nothing.
- **The per-viewer split travels down with it.** `castable_here`,
  `legal_targets` and `clauses` answer "what may YOU announce" for a
  face exactly as for a card, so they reach one seat's frame; the rest
  of the block is public on a public zone under the same rule as above.
- **`exile_play` stays on the CARD.** A permission is granted over an
  object, not over a face of one; which face it opens is expressed by
  `exile_play.faces` and by which faces carry a block at all.
- **For a client.** `cardAsFace(card, i)` swaps `faces[i]`'s block in
  rather than clearing the card's, and the rest of the cast chain is
  unchanged — it reads `target_mode` and `legal_targets` off the card
  it was handed, which after a face pick is the face. `zone_abilities`
  and `zone_mana_abilities` are still cleared rather than swapped:
  cycling is an ability of the CARD IN HAND (CR 702.29a), not of a
  face being cast, and so is a Spirit Guide's "Exile this card from
  your hand: Add {R}" (#1228).

Additive: a reader that ignores the new keys behaves exactly as it did.

- **`alternative_costs` is `game.CastOffersForLocked`'s answer**, the
  same list the bot enumerator walks and `cast_spell` validates against
  (#673). The view used to build its own, and the two disagreed twice:
  the offer a permission synthesised was stamped first and then
  OVERWRITTEN wholesale by the card's printed set, so a card that both
  prints and is granted a price showed only the printed one; and the
  precedence between them was stated in two places. Both are now one
  read, so the picker and the move list are the same set by
  construction. A granted key the card also prints is dropped rather
  than listed twice, which is the precedence
  `resolveAlternativeCostLocked` applies at announce. Since #5081 an
  offer with no card type left under the per-type permission it is cast
  under (a bestow cast once Muldrotha's enchantment is spent this turn)
  is not listed, as `cast_spell` refuses it. No field changed.

## A hand's public announce half, and the face that opens a zone (#1169, #1171, 2026-09-21)

Two narrowings on `CardView` and `faces[i]`, both in the `omitempty`
direction that is safe — a field goes out on fewer frames, never on
more — so `v` does not move.

**A revealed hand card carries four announce fields and no more
(#1169).** A hand is not a public zone the way a graveyard is: a
revealed card (Thoughtseize, Telepathy) is ONE card the viewer has
been shown, not a pile they may read. What a non-owner gets on it is
`target_mode`, `additional_cost`, `optional_costs` and `cant_cast` —
the fields that are not cost-shaped: a printed prompt shape, two
printed clauses whose pickers read the public battlefield, and a Rule
of Law everybody can see on the battlefield anyway. Everything else in
the announce block — `modes`, `alternative_costs`,
`alternative_cost_required`, `tap_cost`, `phyrexian_symbols`,
`target_cost_notes`, plus the three that were never public anywhere —
reaches the hand's OWNER and nobody else.

That is what the wire already did for the card, with two gaps this
closes:

- **`faces[i]` is narrowed the same way.** #992 publishes the announce
  block per castable face; the hand's narrowing was a list of field
  names in the per-viewer filter and never reached a face at all, so a
  knower of a revealed adventure card or modal DFC read its owner's
  whole per-face price list. An offer with a pitch cost (Force of
  Will's "exile a blue card from your hand") carries `pay_options`,
  which is a list of instance IDs out of the hand the viewer was shown
  exactly one card of.
- **`optional_costs` stays, deliberately.** It was never in that list —
  it was added after it (ADR 0073) and nobody updated it — and it is
  printed text with a public picker, so it is allowlisted rather than
  quietly dropped.

The rule is an ALLOWLIST now, in the one function that knows the field
list (`castStamps.publicIn`), so an announce field added to the wire
tomorrow is private in a hand until somebody decides otherwise. A
client reading these fields off somebody else's hand card should not:
they describe a cast only that seat may announce.

**`castable_here` and the price list answer for every castable FACE
(#1171).** "Which zones does this card's own text open" is asked of
every face a cast may choose — `game.CardCastableFromAnyFace`, the
predicate the bot's legal-move enumerator reads — and no longer of the
card's bare `oracle_id`, which is face 0's catalog entry (ADR 0034
keys a back face `<oracle_id>#N`).

Nothing on the wire changes for a single-faced card, or for any card
in the catalog today. It changes for the first card whose BACK face
prints flashback, escape or a Gravecrawler-shaped permission: such a
card was a legal move the server would have accepted and a card with
no announce stamps at all on the wire — no `castable_here`, no price
list, no target clause. **For a client:** the answer for a multi-face
card is the union over the card's block and its `faces[i]` blocks —
the front half of a card whose BACK opens the graveyard is not a cast
surface and the back half is, so a zone browser that reads the card's
`castable_here` alone will not offer a cast the server would accept.
This client's does (#1173, via the shared `castableFaces` walk in
`client/src/lib/faces.ts`), and hands the face picker the face the
union answered yes on rather than defaulting it to the front.

## A public announce field's nested legal sets are still per viewer (#1172, 2026-09-22)

One more narrowing, one level in, in the same safe direction — fields
go out on fewer frames, never on more — so `v` does not move.

`modes` and `alternative_costs` stay PUBLIC on a public pile, for the
reason the #1055 section gives: a card in a graveyard or on a revealed
library top is a card every player may pick up and read, and "choose
two of three" and "Overload {4}{R}" are what it prints. Each of them
carried board-derived lists of its own, computed for the seat the stamp
was built for and shipped inside the public field to everybody:

| field | what it is | who it now reaches |
| --- | --- | --- |
| `modes[i].legal_targets` | the bullet's legal set right now | the asking seat |
| `modes[i].clauses` | the bullet's per-clause legal sets (#764) | the asking seat |
| `alternative_costs[i].legal_targets` | the clause the spell has when this price is paid | the asking seat |
| `alternative_costs[i].pay_options` | the cards that can pay the cost's card-shaped half | the asking seat |
| `alternative_costs[i].sacrifice_options` | the permanents that can pay a sacrifice price (#1727) | the asking seat |
| everything else in both blocks | printed text: prompt, min / max, labels, `target_mode`, keys, costs, `x_locked_at_zero`, `phyrexian_symbols` | every viewer of the pile |

The rule that decides a row is the #1055 rule one level down: **does
this field come off the printed CARD, or off the board for one
PLAYER.** Hexproof, shroud, protection and "target opponent" narrow a
target set by who is asking, and "a blue card in your hand" / "the
cards in your graveyard" name one seat's cards — so a bystander reading
either was reading the pile owner's answer out of a field whose name
says it is theirs, which is the S48 [#891](https://github.com/krakenhavoc/cmd_and_ctrl/issues/891)
shape.

**The nested fields ride the same per-seat split as the top-level
ones.** There is no new mechanism and nothing new on the wire: the
public projection (`castStamps.publicIn`) copies the two blocks and
drops the four lists, and `FilterViewFor` promotes the asking seat's
whole `CastSurfaceView` — nested lists included — over the top. The
copy is load-bearing: the public half and the seat's own half come out
of ONE `castStampsFor` call and share the pointer and the slice header,
so blanking in place would take the sets off the owner's frame too.
`faces[i]` is narrowed identically, because a face's block is the same
type. In a HAND the parents are dropped wholesale already (#1169), so
nothing nested survives there either.

**For a client.** Nothing to change, and that is the point: every
reader takes a `CardView` out of the viewer's own snapshot, so
`modes[i].legal_targets` was already the viewer's own answer whenever
the viewer was the caster. A reader that finds a targeted-looking
bullet with no `legal_targets` must treat it as a bullet it cannot
open a picker for — never as a free-form prompt over the whole board —
which is what `beginForModes` already does.

## An ability row's charged cost, alongside its printed one (#1190, #1191, 2026-09-22)

One additive field, on each of the two ability rows that carry a mana
component. A client that ignores it behaves exactly as it did.

Since #1184 (S601.2f) an activated ability's mana cost can be modified
by a permanent someone else controls — Boom Scholar's "Exhaust
abilities of other permanents you control cost {2} less to activate"
— and `Game.AbilityManaCostForEffect` is what the engine actually
charges and what `internal/legal` checks affordability against. The
menu row kept stamping only the PRINTED string
(`activated_abilities[i].mana_cost` / `mana_abilities[i].mana_cost`),
so a discounted ability's row and its real price could disagree — the
gap Boom Scholar shipped as two declared caveats while #1184 closed.

- **`activated_abilities[i].charged_mana_cost`** and
  **`mana_abilities[i].charged_mana_cost`** (both `omitempty`) are what
  the engine will actually charge for the ability's mana component
  right now, rendered from the same `ParsedCost` the payment path
  charges (`ParsedCost.String()`, the CR 601.2f pass's own renderer)
  rather than a second copy of the printed string. CR 605.1a makes a
  mana ability an activated ability, so #1191 gave the CR 605 half the
  same pass through `Game.ManaAbilityManaCostForEffect` and the same
  field name — one shape, two owners, exactly as the counter-cost and
  sacrifice-cost fields already are.

  Present whenever the ability's `mana_cost` is, and **equal** to it
  when no cost modifier on the battlefield reaches this ability, which
  is nearly every activation in the game — a pre-#1190 client that
  only ever read `mana_cost` sees no discounted card differently than
  it always has. Absent when the printed cost could not be priced (an
  unparseable string, or a modifier that itself errors), in which case
  a client falls back to `mana_cost` exactly as it did before this
  field existed.

  **A client shows `charged_mana_cost` in the row where it showed
  `mana_cost`, and `mana_cost` as a tooltip only when the two strings
  differ.** There is no cost arithmetic on the client side — the
  server is still the one pricer, in one direction only, the same
  discipline `target_cost_notes` and `phyrexian_symbols` already hold
  to.

  Since #1319 a CR 116.2 special action's cost can be modified the
  same way — Ranar the Ever-Watchful's "The first card you foretell
  each turn costs {0} to foretell" — and `special_actions[i].charged_cost`
  (`omitempty`, present whenever `cost` is) is the same field, one
  more owner: `Game.SpecialActionManaCostForEffect` runs the printed
  `cost` through the identical CR 601.2f pass, keyed off
  `CostModifier.SpecialActions` rather than `.Activations`, so a
  modifier written for one family can never discount the other. A
  client reads `charged_cost` in the row exactly as it reads
  `charged_mana_cost`, `cost` as the tooltip only when they differ.

- **`activated_abilities[i].target_charged_mana_costs`** (#1296,
  `omitempty`, [ADR 0020](decisions/0020-activated-abilities.md)
  amendment 2026-09-24) is `{ "<target id>": "<charged cost>" }` — what
  the mana component costs if the ability targets each of its
  `legal_targets` (a card instance ID or a player ID), valued as
  `charged_mana_cost` is (`""` is free). It exists for an ability whose
  PRICE reads its target: Dragonfire Blade's "Equip {4}. This ability
  costs {1} less to activate for each color of the creature it
  targets", Ghostfire Blade's "{2} less if it targets a colorless
  creature". CR 602.2b runs 601.2c (targets) before 601.2f (the total
  cost), so such an ability has no single price, and
  `charged_mana_cost` on its row is the price with no target chosen —
  the printed cost for a reduction, an honest upper bound for a client
  that ignores the new field. Present only when the price reads the
  target AND the ability is one target clause with one pick and no
  modes (every printed card of the family); each entry is priced by the
  same `Game.AbilityManaCostForTargetsForEffect` the payment charges. A
  target whose price could not be computed is left out. The client
  shows the range in the menu row's hint ("{2}–{4} depending on the
  target") and each price with its targets in the targeting banner,
  because an equip's one click is also its confirm.

- **`activate_ability`'s `strict` / `auto_tap`** (#1296). The server
  has always read both on the catalog path (`ability_index`) and, with
  neither set, taken the sandbox posture: spend what the pool covers
  and, if it does not cover the cost, waive the charge and mark it paid
  on paper. The client stamped its `gameplay.strictMana` setting only
  on `cast_spell`, so every activated ability a player clicked was
  paper-paid whatever the setting said — an equip onto Vivi Ornitier
  with an empty pool was free (the report). A client with strict mana
  on now sends `strict: true, auto_tap: true` on every catalog
  `activate_ability`: the engine taps lands for the shortfall, as it
  does for every bot activation, special action and attack tax, and
  refuses with `insufficient_mana` ("insufficient mana to activate
  that ability", no `card_id` — the cast-only override toast stays
  away) when the board cannot pay. Strict mana off is unchanged.

- **The `{S}` (snow) round trip.** `ParsedCost.String()` is a full
  renderer — `{X}` × `XSlots`, then the generic component, then each
  colored requirement (a hybrid's options joined by `/`, `/P` for
  Phyrexian, the numeric alternative for `{2/W}`) — and needed one
  parser fix to be honest about snow: `{S}` and `{C}` used to parse to
  the identical `ColorRequirement{Options: {"C"}}`, so a cost with both
  ("`{1}{S}{C}`") had two indistinguishable colorless requirements and
  no way to print one back as `{S}`. `ColorRequirement` now carries a
  `Snow` bit per symbol (`ParsedCost.HasSnow` is unchanged — still the
  cost-level "at least one" flag its existing readers use), so
  `ParseCost(s).String() == s` for every shape `ParseCost` accepts,
  snow included.

## `castable_here` answers CR 307.1 too (#1195, 2026-09-22)

No new field, no field removed, `v` unmoved. What changed is the third
input to one bit.

Since #1015 `castable_here` has been "no `cant_cast` and at least one
claimable price", derived in one place. It said nothing about TIMING,
and the announce path always has: a sorcery in a graveyard under a
flashback grant is refused with `ErrSorcerySpeedRequired` in an
opponent's end step, and a bot is offered no move for it. The bit
therefore went out `true` on frames where the button behind it did not
work, and `false` on a board where a Vedalken Orrery had opened the
cast.

It is now the same bit plus `game.CastTimingOpenLocked` — the one
CR 307.1 read `CastSpell` and the bot enumerator already share (#1195,
[ADR 0066](decisions/0066-granted-cast-and-play-permissions.md)'s
2026-09-22 amendment). That predicate folds the card's own timing
(instant, or flash), the granted permission's `Timing` override, the
per-player "you may cast spells as though they had flash" grants
(Vedalken Orrery, Leyline of Anticipation, Emergence Zone) and, last,
the per-player restrictions (Teferi, Time Raveler), because CR 101.2
says "can't" beats "can".

**For a client.** Two things follow, and both are things a client
should have been doing anyway:

- **`castable_here` is a right-NOW bit, not a property of the card.**
  It already moved with the graveyard's size (#1015) and with the
  viewer (#1055); it now also moves with the step and with the board.
  A client that caches it across frames will render a stale button.
  Every snapshot carries the current answer.
- **It is still not a reason.** `cant_cast` is the printed clause that
  BANS a cast ("Each player can't cast more than one spell each
  turn") and is what a toast should quote. "Not at this timing" is an
  ordinary state of nearly every sorcery on nearly every frame, so it
  is a `false` here and never a clause there — the two are separate
  reads for that reason, and folding the second into `cant_cast` would
  have put a refusal clause on half the cards in play.

Unchanged: the bit is never set on a hand or command-zone card, exile
keys its button off `exile_play`, and the per-viewer narrowing of
#1055 stands — each holder's stamp is computed for that holder, so two
seats that disagree about timing are told different things about the
same card, which is what the rules say.


## Casting from exile: `castable_here` and `cast_prices` (#1389, 2026-09-24)

Additive, `v` unmoved. Two answers reach the frame of a seat that holds
a LIVE cast permission over a card in `exile`, for the client's
castable-from-exile strip beside the hand.

- **`castable_here` is now stamped in exile too.** Same bit, same
  meaning as in a graveyard: "YOU may cast this from here right now" —
  no `cant_cast`, a claimable price, and `game.CastTimingOpenLocked`
  (so a plotted card is `false` outside its owner's main phase, and a
  sorcery is `false` in an end step). A LAND under a "you may play it"
  grant (Breeches) is answered by the land rule instead — the owner's
  main phase, an empty stack, a land drop left — and a land under a
  cast-only grant (Ragavan) is never `true` (CR 305.1). The note in
  #1195 that "exile keys its button off `exile_play`" is retired:
  `exile_play` still names the grant's holder, its face and its
  `not_before_seq`, and `castable_here` is the "now" half.
- **`cast_prices`** is a new `CastPriceView[]` on the cast surface
  (card and castable faces), exile only:

  ```
  { alternative_cost?: string, label?: string, cost: string, life?: number, printed?: boolean }
  ```

  One entry per price the cast may claim, **cheapest first**. `cost` is
  the total AFTER every CR 601.2f cost modifier, computed by
  `game.PriceCastForEffect` — the pricer `CastSpell`, the auto-tap
  preview and the bot enumerator share — so it is the number the
  auto-tapper will tap for. It is never empty: a free cast reads
  `"{0}"`. `alternative_cost` is the key the cast sends to claim that
  price (`"foretell"`, a granted `"flashback"`), empty for the path
  that claims none — the printed cost, or a permission's own flat
  price (airbend's `{2}`, a plotted card's `{0}`). `printed` is true
  when the price IS the card's printed mana cost, untouched; the client
  draws no badge for it. Priced with no targets and X = 0, as the
  auto-tap preview's first readout is.

  | Mechanic | `cast_prices[0].cost` | `printed` | when `castable_here` |
  |---|---|---|---|
  | impulse exile | the printed cost | yes | the card's own timing |
  | airbend | `{2}` | only on a card that prints `{2}` | the card's own timing |
  | warp | the printed cost | yes | from `not_before_seq` |
  | plot | `{0}` | no | a later turn, owner's main phase, empty stack |
  | foretell | the foretell cost, `alternative_cost: "foretell"` | no | a later turn |
  | adventure (CR 715.4) | the creature half's printed cost | yes | the creature's timing |
  | prepare (ADR 0090) | the prepare spell's printed cost | yes | the spell's timing |
  | ADR 0066 grants | per the grant | per the grant | per the grant |

  Cascade, discover, rebound, suspend, madness and hideaway cast during
  resolution rather than under a lingering permission, so they never
  reach the strip (the keyword casts ask a `resolution_cast`, #4243,
  #4250).

**Whose answer it is (#1055).** Both are per viewer and ride the same
per-seat carrier as `legal_targets`: the holder's frame gets them and
nobody else's does, spectators and admin frames included. A cost
modifier can be scoped to one player, so one seat's price is not
another's. Both are cleared on the non-knower redaction, so a
face-down FORETOLD card still reads as a card back with no price to
anybody but its owner — the foretell cost would name the card.

**Before the window opens.** A warp, plot or foretell grant on the turn
it was made is not live, so the holder gets the public `exile_play`
(with `not_before_seq`) and neither `castable_here` nor
`cast_prices`: the engine would not accept the cast at any price. The
client shows such a card dimmed with a "next turn" hint and no badge.

## `cast_prices` in the command zone (#2202, 2026-10-04)

Additive, `v` unmoved. `cast_prices` is stamped on the cards in a
seat's own **command zone** too, for the commander's price tag in the
client's castable-from-other-zones strip. Same shape and meaning as in
exile: what `game.PriceCastForEffect` will charge for a cast with
`from_zone: "command"`, cheapest first, priced with no targets and
X = 0. The cost carries the commander tax (CR 903.8, `{2}` per earlier
cast from the command zone) and every CR 601.2f cost modifier on top
of it, so a taxed commander under a Medallion reads `{2}{G}` + `{4}`
tax − `{1}` = `{5}{G}`. `printed` is true only when there is no tax and
no modifier moved the cost; the client draws no tag for that price.

Per viewer, like the exile prices: the commander's owner gets them and
nobody else does, spectators included. `castable_here` is still never
stamped in the command zone; whether a commander can be cast now is the
legal-move digest's answer (`legal_actions`, zone `"command"`), as it
was before.

## A land's `castable_here` is the land-play rule in every zone (#1407, 2026-09-24)

A narrowing, no new field, `v` unmoved. #1389 answered a LAND in exile
by the land-play rule; the graveyard and the library top still asked
the spell rules, so a land a play permission opens there (Courser of
Kruphix, Oracle of Mul Daya, a Crucible of Worlds) stayed `true` after
the turn's land drop was spent, and the click came back
`ErrLandDropUnavailable`.

For a land in a graveyard, on a library top or in exile, `castable_here`
is now `true` exactly when `cast_spell`'s land branch would accept the
play: the viewer's own main phase with an empty stack (CR 305.1), a
land drop left (CR 305.2, `game.LandPlayOpenForEffect`), something
opening the zone (a permission, or the card's own text), and no
cast-only grant (Realmwalker, Ragavan — CR 305.1 strands the
land). No timing statement reaches it: a Vedalken Orrery does not open
a land drop and Dosan does not shut one. A spell in the same zone is
unchanged. The client reads the bit and nothing else, so the zone
browser's button and the library-top affordance follow with no client
change.

## Granted abilities and ability refs (ADR 0093, #754, 2026-09-24)

Additive, `v` unmoved. An effect can give ANOTHER permanent an ability
(CR 113.10) — Cryptolith Rite's "Creatures you control have '{T}: Add
one mana of any color.'" — and the ability is the recipient's: its
controller activates it, `{T}` taps the recipient, and CR 302.6 reads
the recipient's summoning sickness. Three things reach the wire.

- **`ref` on every ability row.** Each `activated_abilities[i]`,
  `zone_abilities[i]`, `mana_abilities[i]` and `zone_mana_abilities[i]`
  carries `ref: string`, the row's stable name:
  - `own:<i>` — the permanent's own ability, counted in its full
    declared list (a designation gate opening does not renumber it);
  - `land:<colour>` — a CR 305.6 intrinsic land ability (`land:G`);
  - `grant:<bundle>:<i>:<n>` — ability `i` of the `n`th instance of a
    granted bundle;
  - `borrow:<key>:<i>:<n>` — the `n`th lent instance of row `i` of a
    catalog list, on a permanent that "has all activated abilities of"
    another object (ADR 0155); `borrow:land:<colour>:<n>` for a lent
    CR 305.6 land ability. Two identical lenders lend two instances;
  - `alt-equip:<ref>` — the twin of the equip row named `<ref>`, paid
    with an alternative cost instead of its own ("you may pay {0} rather
    than pay the equip cost of the first equip ability you activate each
    turn", Kíli the Resourceful, #4475). Its `index` is `1048576` plus
    the mirrored row's index, its `mana_cost` is the alternative, and its
    label says so. It is present only while the alternative is open to
    the viewer, and it comes after every other row.

  Granted rows always come AFTER the permanent's own and intrinsic rows,
  and borrowed rows after the granted ones, so a grant or a borrow
  appearing never renumbers an existing row; one vanishing can renumber
  later ones. `activate_ability` and
  `activate_mana_ability` accept `ref` beside `ability_index` and check
  it against the row at that index BEFORE anything is validated or
  paid. A mismatch is refused with `that ability is no longer at that
  position — the board changed`, and the next snapshot carries fresh
  refs. An absent `ref` is accepted as before. The bot's legal moves
  carry `ref` in their `params`, so a seat that sends a move back
  unaltered sends it too.
- **`granted_by: {id, name}` on a granted row.** Absent on the
  permanent's own and intrinsic rows. `name` is the grantor's name when
  it is on the battlefield. A client's left-click counts a usable
  granted activated row like any other row: it activates it when it is
  the card's one usable row, and opens the ability popover when the
  card has two or more. A granted mana row goes to the mana picker, and
  the click never picks a silent default between two mana abilities
  (ADR 0093 Decision 8, as ADR 0117 §1 and its 2026-10-04 amendment
  amend it).
- **`borrowed_from: {id, name}` on a borrowed row** (ADR 0155 Decision
  10). The lender: the object the row was read off, by id and printed
  name. Absent on every row that is not lent. When the lender sits in a
  hand or a library it reaches only the viewers who may see it there
  (#3202): a library top revealed to the table (Conspicuous Snoop) is
  everyone's, a top only its owner may look at is the owner's, and a
  hand card is its owner's and each seat it was revealed to; every
  other viewer gets the row without it. `unautomated_lenders` follows
  the same rule. A borrowed row's `granted_by` names the
  borrowing permanent, and its `label` reads the lender's name as the
  borrower's (CR 201.5b): Necrotic Ooze's lent "{T}: Mana Elf gains you 1
  life." is "{T}: Necrotic Ooze gains you 1 life." A row from a borrow
  that allows each ability once each turn is `exhausted` once used.
- **`unautomated_lenders: [{id, name}]` on the CardView** (ADR 0155 owner
  decision 2). The objects a permanent "has all activated abilities of"
  that the catalog has no entry for. They lend nothing, so no row carries
  them; the menu draws one disabled "<name>: not automated" line each so
  the player knows to resolve the ability by hand. A token, a face-down
  object and a basic land (whose CR 305.6 mana ability is lent) are never
  listed, nor is a lender in a hand or a library. Absent when empty, and
  cleared with the ability rows for a viewer who cannot see the card.
  Public, so it rides every viewer's snapshot.
- **`granted_abilities: [{text, source_id?, source_name?}]` on the
  CardView.** The printed text of every ability another effect gave the
  permanent — layer-6 grants, and a copy's CR 707.9a grant (Phantasmal
  Image's sacrifice trigger), which has no `source_id`, and one line per
  borrowing effect, its printed clause ("Has all activated abilities of
  all creature cards in all graveyards."). This is the only
  place a granted TRIGGER, which has no row, is visible. Public, and
  cleared with the ability rows for a viewer who cannot see the card
  (a face-down permanent's non-controllers).

Identical grants are not merged: two grantors give two rows, each
labelled with its grantor (CR 113.2c; the working default until the
owner settles ADR 0093's open presentation question).

## Exchanged text boxes (ADR 0160, #2779, 2026-10-13)

Additive, `v` unmoved. CR 612.5: Exchange of Words, and Deadpool,
Trading Card's entry choice, swap the rules text of two creatures.

- **`text_box_from: string` on the CardView.** The name of the object
  whose text box this permanent has, when it is not its own. Its
  `abilities`, `ability_rows`, `activated_abilities`, `mana_abilities`,
  `auto` and `token_text` already describe that text; its name, type
  line, P/T, mana cost and colours are its own. The printed oracle text
  a client fetches by `scryfall_id` is therefore NOT what the permanent
  does, and the inspector says so. Absent when the permanent has its own
  text. Public, and cleared with the ability rows for a viewer who
  cannot see the card.
- **`exchanges_text: true` on a `copy_target` PendingChoiceView.** The
  pick is the creature to exchange text boxes with ("As Deadpool enters,
  you may exchange his text box and another creature's"), not the object
  to copy. Same `options[]`, same `{choice_id, card_ids}` answer, and an
  empty list still declines (he keeps his own text). Absent on every
  other prompt.
- **`copy_use` on a `copy_target` PendingChoiceView** (#5457). What the
  pick is for when nothing is entering as a copy. `"tokens"` (Esix,
  Fractal Bloom: "you may instead choose a creature other than Esix and
  create that many tokens that are copies of that creature"): the prompt
  is asked inside a token creation, the pick is the creature the tokens
  will copy, and an empty list creates the tokens as they were. Same
  `options[]` and the same `{choice_id, card_ids}` answer.
  `"exile_copied"` and then `"exile_other"` (The Mimeoplasm: "you may
  exile two creature cards from graveyards. If you do, it enters as a
  copy of one of those cards with a number of additional +1/+1 counters
  on it equal to the power of the other card") are two prompts over one
  paused entry: the first pick is the card to copy, the second prompt's
  `options[]` are the candidates left and its pick is the other card.
  Both cards are exiled when the second is answered; an empty list on
  either prompt exiles nothing and the permanent enters as itself.
  Absent for the ordinary enters-as-a-copy pick.

## Changed words (ADR 0160 amendment, #2779, 2026-10-15)

Additive, `v` unmoved. CR 612.2: Glamerdye, Sleight of Mind, Magical
Hack and the rest replace every instance of one colour word, basic land
type or creature type in one object's text.

- **`text_changes: string[]` on the CardView.** One line per word the
  object's text now reads differently, `"<printed> → <now>"`, colours
  as English words and first, then basic land types, then creature
  types: `["black → blue", "Swamp → Island"]`. The type line and
  `abilities` already read the new words (a Forest changed to an Island
  shows `Island` and taps for blue; swampwalk shows as islandwalk); the
  printed oracle text a client fetches by `scryfall_id` still prints
  the old ones, and the inspector says so. Set on a permanent and on a
  spell on the stack. Absent when nothing changed. Public, and cleared
  with the ability rows for a viewer who cannot see the card.
- The choice of words rides two ordinary `option_pick` prompts (the
  word to replace, then the new word; a creature type uses the
  `choose_creature_type` prompt twice). No new prompt kind.

## Abilities any player may activate (ADR 0106 §1, #1793, 2026-10-01)

Additive, `v` unmoved. CR 602.2 lets an ability say who may activate
it, and "Any player may activate this ability" (Xantcha, Sleeper Agent,
Feral Hydra, Excavation) says everyone.

- **`any_player: true` on the `activated_abilities[i]` row.** Absent on
  every other row. A non-controller may send `activate_ability` for that
  row (`ability_index` and `ref` as usual); the server refuses any other
  row of a permanent the caller does not control with `game: caller does
  not control this card`. The activator pays the cost from their own
  pool, hand and board (CR 602.1a), the ability on the stack is theirs
  (CR 602.2a, 113.8), and "you" in its text is the activator (CR 109.5).
- **`opponents_only: true` / `owner_only: true` on the row** (2026-10-07,
  #1947). "Only your opponents may activate this ability" (Clergy of the
  Holy Nimbus) and "Only this creature's owner may activate this ability"
  (Personal Incarnation). Additive, absent on every other row. The
  server refuses the controller on an opponents-only row, and anyone but
  the owner on an owner-only one, with `game: caller does not control
  this card`. The row rides the per-seat copy below exactly as an
  `any_player` row does; the controller's own opponents-only row, and a
  thief's owner-only row, are the client's to grey from the card's
  `controller` and `owner`. `purpose` is never declared on these rows.
- **`grantor_only: true` and `activator` on a granted row** (2026-10-09,
  #1947). "Only you may activate this ability" inside an ability another
  effect granted (Martyrdom). `activator` is the player ID of the one
  player who may activate it: the "you" of the granting effect, whoever
  controls the permanent now. Additive, absent on every other row. The
  server refuses anyone else, the permanent's controller included, with
  `game: caller does not control this card`. The row rides the per-seat
  copy as an `any_player` row does; the client opens it to the viewer
  whose ID is `activator` and greys it for everyone else.
- **`defending_player_only: true` on the row** (2026-11-25, #6170). "Only
  the player this creature is attacking may activate this ability"
  (Capricopian). Additive, absent on every other row. The server refuses
  everyone but the seat the card's `attacking_target` names (a player,
  not a planeswalker or battle), the controller included, with `game:
  caller does not control this card`, and so everyone while the creature
  is not attacking a player. The row rides the per-seat copy as an
  `any_player` row does; the client opens it to that seat and greys it
  for everyone else.
- **Each seat's copy is stamped for that seat.** For a seat that does
  not control the permanent, every `any_player` row is computed with that
  seat as the activator: `charged_mana_cost`, `life_cost`,
  `condition_unmet`, `timing_closed`, `exhausted`, `cant_activate`, and
  the cost-option lists (`sacrifice_options`, `discard_cost_options`, …)
  out of that seat's own board and hand. A hand-read list reaches its
  own seat alone, through the #1369 per-seat carrier; spectators get the
  controller's public row. The other rows on that copy are the
  controller's public ones.
- **`purpose: {draws?, controller_loses_life?}` on such a row.** What the
  row buys an activator who does not control the permanent, declared by
  the catalog (ADR 0106 §1 decision 8). The bot reads it; a client may
  ignore it. Since ADR 0126 the field is the one `purpose` object below,
  and may appear on any row; `controller_loses_life` is still declared
  on `any_player` rows alone.
- **The digest.** `legal_actions.sources` (ADR 0105) is built from the
  viewer's own move list, so another player's permanent appears there,
  for the viewer alone, exactly when the viewer may activate one of its
  `any_player` rows right now: `{"kinds": ["activate"], "abilities":
  ["own:0"], …}`. The move's `label` names the controller ("Xantcha,
  Sleeper Agent (controlled by Alice): …").
- **The log.** `activate_across` is a new `log` kind: "Bob activated
  Alice's Xantcha, Sleeper Agent", with `target_seat` the controller.
  An activation by the permanent's own controller is not narrated, as
  before.
- **`any_player: true` on a `mana_abilities[i]` row** (2026-10-16,
  #1864). The CR 605 list's own "Any player may activate this ability"
  (Mana Cache). Additive, absent on every other row. A non-controller
  may send `activate_mana_ability` for that row; the server refuses any
  other mana row of a permanent the caller does not control with `game:
  caller does not control this card`. The activator pays the cost (a
  self-form counter cost removes the counter from the source whoever
  controls it), the mana goes into the activator's pool, and the row's
  `condition_unmet` is read with the activator as "their". The row rides
  the per-seat copy exactly as an `any_player` activated row does, the
  digest lists it under `mana_abilities` (`{"kinds": ["mana"],
  "mana_abilities": ["own:0"], …}`), and the activation is an
  `activate_across` log line. A mana activation by the controller stays
  off the log.
- **Opponents' artifacts, as though you controlled them** (2026-12-09,
  S82 GAP11 seam S11-13, #6479). The Fearsome Flock's LEVEL 4+ "You may
  activate abilities of artifacts your opponents control as though you
  control them". No new field: a seat holding the permission gets the
  per-seat copy of every artifact an opponent controls, and in it every
  activated and mana row that is not already `any_player` (or another
  named activator) is marked `any_player: true`, meaning "the viewer may
  activate this row", as Piracy's land rows are (with no restriction on
  the mana). The seat sends the ordinary `activate_ability` /
  `activate_mana_ability`; it pays the costs, sacrifice-this included
  (CR 609.4), the stack item and the mana are its own, and the digest
  lists the moves as it does any `any_player` row. A permanent's own
  controller's view is unchanged.
- **`chosen_player: true` on a `mana_abilities[i]` row, and the
  `mana_pick_for_player` choice** (2026-11-27, #6101). "Choose a player.
  That player adds one mana of any color they choose." (Spectral
  Searchlight). Additive, absent on every other row and kind; `v`
  unmoved, no snapshot change beyond the new kind string.
  - The row publishes no `color_options`. `activate_mana_ability` takes
    `chosen_player`?: `"<seat uuid>"`, any player still in the game, the
    activator included; absent is the activator. It is refused with
    `bad_request` on any other row (and beside `player_ability`), with
    `game: player not found` for a player not in the game, and with
    `bad_request` beside `color` / `colors` when it names someone else.
    All before anything is paid.
  - Choosing yourself is an ordinary activation: a `color` named up front
    is produced at once, otherwise a `mana_pick` follows.
  - Choosing anyone else pays the cost and queues one PendingChoiceView of
    `kind` `mana_pick_for_player` for that player: `chooser` is the
    chosen player, `from_player` the activator, `source` the permanent,
    `color_options` the five colours (the chooser's commander identity
    first). It is answered with `resolve_choice {choice_id, color}`, by
    the chooser only, and the mana goes into the chooser's pool. It
    blocks the table as a `mana_pick` does (the ability has not finished
    resolving); a chosen player who leaves the game takes it with them
    and nothing is added. The legal-move enumerator offers the chooser
    one answer per colour; the bot seat scores them as a `mana_pick`.
  - The auto-tapper never activates such a row.

## Abilities from a library, and any-time rows (S82 GAP12, #6479, 2026-12-10)

Additive, `v` unmoved. Two cards make a library card's own activated
ability something a player can use: _____ ("{1}: This card's name becomes
the card name of your choice. Activate anywhere, anytime.") and Stroopwafel
Cafe (the top card of each library is a Food artifact with "{2}, {T},
Sacrifice this artifact: You gain 3 life", activated from the top of the
library, read as owner answer Q34 in `docs/rulings/un-readings.md`).

- **`PlayerView.library_abilities`** (`CardView[]`, optional): this seat's
  library cards with at least one row that works from the library (CR
  113.6), each with its rows on `zone_abilities`, the same rows a hand or
  graveyard card carries. Owner-only (CR 108.4): every other frame,
  spectators' included, has none. In instance-ID order, never library
  order, so it says nothing about where in the library a card is. The
  library zone itself is unchanged. A "while searching your library" row
  (library ninjutsu) is the search prompt's and puts no card here.
- **`any_time: true` on an ability row** (`activated_abilities[i]` or
  `zone_abilities[i]`): the row may be activated without holding priority
  ("Activate anywhere, anytime"; Q34's "any time you could activate a mana
  ability", which in C2 is any time the game is active). `activate_ability`
  with that row's `ability_index` skips the priority check; everything else
  (zone, owner, costs, targets, split second) is judged as for any row.
  The activator receives priority afterwards when another seat held it (CR
  117.3c), and a card activated from a hand or a library is revealed (CR
  602.2a). The legal-move list also offers library rows to the priority
  holder.
- **`graveyard_self: true` on an ability row**: the cost puts the source
  card into its owner's graveyard (from the top of a library; Q34's reading
  of "Sacrifice this artifact"). Advisory, like `bottom_self`: the source is
  the payment, so nothing rides the payload.
- **_____'s `choose_card_name` prompt** is answered with the name of a
  card in the Oracle card reference (CR 201.4); any other name is refused
  with `invalid_param` and the prompt stays open, and its `name_options`
  leave such names out. No new field: the prompt is the ordinary one.

## Declared purpose: what a spell or an ability does (ADR 0126 §6, 2026-10-06)

Additive, `v` unmoved, no snapshot change. A `purpose` object says what
a card, a mode, an alternative cost or an ability does, as printed
amounts. It is declared by hand on the card file in the catalog, like
the completeness mark, and never derived from oracle text at run time.
The engine never reads it: it is there for the heuristic bot, which
reads the view and nothing else (ADR 0033 §3), and could not otherwise
tell Wrath of God from Divination. A client may ignore it. A card or
row that declares nothing has no `purpose` key at all.

A card on the stack carries `purpose` too, and (#6657) an
`alternative_costs` list of `{ key, label, purpose }` for each
alternative cost whose cast declares one, and nothing else: an
overloaded Damn or Cyclonic Rift on the stack names its claimed cost in
`stack_items[i].alt_cost`, and that offer's `purpose` is the wipe it
does, which the card's own one-target `purpose` does not say.
A modal spell on the stack also carries `modes` (#8390): the prompt, the
printed bounds and each option's `label` and `purpose`, with no legal
sets, when at least one option declares a purpose. `stack_items[i].modes`
names the options chosen, so an Austere Command that chose both creature
bullets reads as the wipe it is, though the card itself declares no
`purpose`.

A face-up card in exile carries `purpose` too (#6712), as a hand card
does, because a seat casts from there (Arcane Bombardment's copies, an
adventure, an impulse draw). A face-down exile loses it to the
redaction with the rest of its text. So does every face-up graveyard
card, for every seat, with its `ability_rows`
([#6699](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6699); #7024
sent the purpose of a card that casts from there): a graveyard is public,
and a seat choosing what Sun Titan returns or what Diluvian Primordial
casts reads what each card does. Additive.

The options of a prompt that looks at library cards (`choose_cards` and
its sibling picks: Dragonlord Ojutai's "put one of them into your hand", a
hideaway) carry `purpose` and `ability_rows`, as a hand card does
([#7411](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7411)); a
library search's options have carried `purpose` since #6634, and a
`surveil`'s carry `ability_rows` (not `purpose`) since
[#7331](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7331), because
that prompt also chooses what goes to the graveyard. A look's
options also carry `legal_targets`, what the card could target now if the
chooser cast it ([#7147](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7147));
a search's do not. The library
zone itself carries none of them. The options are redacted as before: a viewer
who does not know a card is not sent it. A pick over any other zone is
unchanged, because that zone's own card says it. Additive.

```json
"purpose": {
  "draws": 2, "controller_loses_life": 2, "discards": 1, "lands": 2,
  "tutors": 1, "self_mill_tutor": 1, "tokens": 2, "energy": 2,
  "sweep": {"matches": "creatures", "how": "destroy", "amount": 3,
            "amount_is_x": true, "opponents_only": true, "partial": true},
  "death_payoff": true,
  "discard_payoff": {"types": ["island", "pirate", "vehicle"],
                     "tokens": 1, "counters": 1, "damage_each_opponent": 1},
  "landfall_payoff": {"draws": 1, "life_gain": 1, "tokens": 1, "mana": 1,
                      "counters": 1, "energy": 1, "damage_each_opponent": 1}
}
```

Every field is omitted when zero.

| Field | Meaning | Example |
|---|---|---|
| `draws` | cards its controller draws (on an `any_player` row, the activator) | Night's Whisper 2 |
| `draws_is_x` | on a card or a spell's mode: its controller draws the X the cast announces, so `draws` stays absent (#6593) | Pull from Tomorrow, Sphinx's Revelation |
| `draws_counted` | on a card, a spell's mode or an activated row: what a draw counted at resolution counts, so `draws` stays absent: `creatures` (a card for each creature its controller controls), `greatest_power_non_human` (the greatest power among its non-Human creatures) (#6593), `greatest_power` (the greatest power among its creatures: Garruk, Primal Hunter's −3, #6790) `sacrificed_power` (the power of the creature an activated row's cost sacrifices: Greater Good, #6790) `creatures_with_plus_one_counter` (its creatures with a +1/+1 counter: Armorcraft Judge, #6655) `opponents_lost_life` (its controller's opponents who lost life this turn: Kaito, Bane of Nightmares' 0, #7620) or `subtype_you_control` (the permanents of `draw_count_subtype` its controller controls, the entering card among them: Champion of Dusk, #8385) | Shamanic Revelation `creatures` |
| `draw_count_subtype` | beside `draws_counted` `subtype_you_control`: the subtype it counts (#8385) | Champion of Dusk `Vampire` |
| `mana_counted` | on a card: what a spell that only adds mana, one amount for each, counts as it resolves: `creatures` (its controller's), `creature_cards_in_your_graveyard` or `creatures_of_subtype` (every creature of `mana_count_subtype` on the battlefield). With none it does nothing, so the bot gives the card up first (#7242) | Battle Hymn, Songs of the Damned, Brightstone Ritual (`Goblin`) |
| `pile_split` | on a card or a spell's mode: the cards it reveals for an opponent to split into two piles, one of which goes to its controller's hand (#6593) | Fact or Fiction 5 |
| `controller_loses_life` | life the source's controller loses; `any_player` activated rows (ADR 0106), and `your_first_main` (#7654) and `your_upkeep` (#8168) triggered rows only | Xantcha 2, Black Market Connections 6, Phyrexian Arena 1 |
| `untaps_lands` | an activated row that untaps every land its controller controls (#6713) | Beledros Witherbloom |
| `untaps_targets` | an activated row whose whole effect untaps its targets (#7627) | Tezzeret the Seeker's +1, Tyvar, Jubilant Brawler's +1 |
| `self_mills` | an activated row whose effect mills its controller's own library that many cards; a mill paid as a cost is the move's `mill` (#7175) | Skola Grovedancer 1 |
| `shields_controller` | a flash permanent that keeps combat damage from killing its controller the turn it enters (#7116) | Selfless Squire |
| `strips_protection` | an activated row that takes hexproof, indestructible or shroud from the opponents' permanents until end of turn (#7112) | Shadowspear |
| `loses_life_target_mana_value` | its controller loses life equal to its target's mana value on resolution (#6713) | Feed the Swarm |
| `damages_controller` | the damage it deals its controller, or the life its controller loses, on resolution (#7056) | Ashes to Ashes 5 |
| `enters_removes_creature` | on a creature card, and on a graveyard row that returns it (encore, unearth): the creatures an opponent controls its enters trigger destroys or exiles (#7040) | Ravenous Chupacabra 1 |
| `enters_destroys` | on a permanent card: the card types of the one target its enters trigger destroys, comma-separated (`"artifact"`, `"enchantment"`, `"artifact,enchantment"`); a trigger with a condition or another effect declares nothing (#7716) | Loran of the Third Path `"artifact,enchantment"`, Manic Vandal `"artifact"` |
| `enters_steals`, `enters_steals_up_to_x` | on a permanent card, or in its `kicked`: the card types of the one target its enters trigger takes control of for good or for as long as its controller controls it, comma-separated; with the flag, only a target of mana value X or less, X the cast's ([#7654](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7654)) | Master Thief `"artifact"`, Thieving Skydiver kicked `"artifact"` up to X |
| `enters_returns_to_hand` | on a permanent card: the card types its enters trigger returns from its controller's graveyard to their hand, comma-separated, `"permanent"` or `"card"`; a narrower clause (a mana value, a subtype, a kicker) declares nothing (#6655) | Eternal Witness `"card"`, Archaeomancer `"instant,sorcery"` |
| `enters_draws_with` | on a permanent card: what its controller must control for its enters trigger to draw a card, `"creature_power_4"` or `"artifact"`; any other condition declares nothing (#6655) | Garruk's Uprising `"creature_power_4"`, Scholar of Stars `"artifact"` |
| `enters_treasures_per` | on a permanent card: the card types its enters trigger makes one Treasure for each of among its controller's opponents' permanents, comma-separated (#6655) | Dockside Extortionist `"artifact,enchantment"`, Smaug, Wicked Worm `"artifact"` |
| `enters_reanimates` | on a creature card: the card types its enters trigger returns from its controller's graveyard to the battlefield; a narrower clause (a mana value, a subtype, an opponent's graveyard) declares nothing (#7900) | Phyrexian Delver, Metamorphosis Fanatic `"creature"` |
| `enters_reanimates_loses_life` | beside `enters_reanimates`: its controller then loses life equal to the returned card's mana value (#7900) | Phyrexian Delver |
| `enters_reanimates_any_graveyard` | beside `enters_reanimates`: its target may be a card in any graveyard, not only its controller's (#8238) | Necromancy |
| `power_counts_creatures` | a creature whose power is the number of creatures its controller controls, so the tokens it makes as it attacks add to its damage (#6723) | Adeline, Resplendent Cathar |
| `size_counts` | `"land"` or `"artifact"`: a creature whose power and toughness are each the number of such permanents its controller controls; `"graveyard_creature"`: the number of creature cards in its controller's graveyard ([#7730](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7730)); `"all_graveyards_creature"`: the number in all graveyards (Lhurgoyf's toughness is one more); `"hand"`: the number of cards in its controller's hand ([#7617](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7617)); `"land_and_graveyard_land"`: its controller's lands plus the land cards in its graveyard ([#8292](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8292)); off the battlefield its `power` and `toughness` are absent, so a reader counts them ([#6699](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6699)) | Lumra, Bellow of the Woods `"land"`, Master of Etherium `"artifact"`, Old Stickfingers `"graveyard_creature"`, Mortivore `"all_graveyards_creature"`, Psychosis Crawler `"hand"`, Multani, Yavimaya's Avatar `"land_and_graveyard_land"` |
| `surveils_then_returns_creature` | on a spell: it surveils, then returns a creature card its controller picks from their own graveyard to the battlefield, so a card the surveil bins can be the one returned ([#7331](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7331)). Not priced on its own | Charnel Serenade, Concoct |
| `needs_land_types` | on a spell: the land types, space separated, one of which a land its controller controls must have for the spell to do anything ([#7442](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7442)) | Corrupt `"Swamp"`, March from Velis Vel every nonbasic type |
| `discards_hand` | on a spell or a mode: its controller always discards their whole hand as it resolves, so `discards` stays absent ([#7634](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7634)). Not declared on a "may", nor on a spell that pays for the size of the hand | Windfall, Wheel of Fortune |
| `draws_if_discards` | `draws` happen only if its controller discards `discards`, which it may decline: a "you may discard N. If you do, draw M" ([#8026](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8026)). With fewer cards than that in hand, nothing is discarded or drawn | Thrilling Discovery, Pursue the Past |
| `targets_spell` | every target clause of the spell picks from the stack ([#6699](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6699)); read off its target statement, not declared | Absorb, Mana Drain |
| `storm` | how many storm triggers the spell has (CR 702.40, [#8330](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8330)), each a copy for every other spell cast before it this turn; read off its rows, not declared | Grapeshot, Elemental Eruption |
| `upkeep_damage_each_player_grows` | the counters it puts on itself in its controller's upkeep before dealing damage equal to its counters to each player, its controller among them (#6793) | Descent into Avernus 2 |
| `steals` | on an instant, a sorcery or an Aura: its controller gains control of its target permanent for good, so the permanent leaves the game with its owner ([#7022](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7022)). On the card only; a steal until end of turn declares `threatens` on its target entry | Entrancing Melody, Blatant Thievery, Mind Control |
| `free_cast_top`, `free_cast_max_mana_value` | on an activated row that looks at one card off the library for each permanent of this subtype its controller controls, and lets them cast one of that mana value or less free ([#7041](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7041)) | Perception Bobblehead `"Bobblehead"`, 3 |
| `free_cast_top_count` | on an activated row that looks at this many cards off the top of the library and lets its controller cast one free, of mana value `free_cast_max_mana_value` or less when that is set, any otherwise ([#7941](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7941)) | Aetherworks Marvel 6 |
| `free_cast_from_hand_max_mv` | on a card: as the spell resolves, its controller may cast one spell of at most this mana value free from their hand ([#7974](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7974)). Not an amount | Rishkar's Expertise 5, Yahenni's Expertise 3 |
| `free_with_commander` | on a card: the spell costs no mana while its controller controls a commander (#7974). `alternative_costs` offers that cost only while one is out, and this says so before then. Not an amount | Flawless Maneuver, Fierce Guardianship |
| `draw_step_draws` | on a triggered row: each player draws this many additional cards in their own draw step (#7974). Not an amount | Howling Mine 1, Font of Mythos 2 |
| `reveals_top_drains` | on a triggered row: it reveals the top card of its controller's library, puts it into their hand, and each opponent loses life equal to its mana value ([#7953](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7953)) | Yuriko, the Tiger's Shadow |
| `free_play_exiled` | on an activated row, or the mode it is activated with: its controller may play one exiled card free ([#6665](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6665)). `"source"` for a card exiled with the row's own source, else the counter on an opponent's exiled card | Lobelia, Defender of Bag End `"source"`, Dauthi Voidwalker `"void"` |
| `puts_creature_from_hand_or_top` | on an activated row: it puts a creature card from its controller's hand or the top of their library onto the battlefield ([#6665](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6665)) | Eladamri, Korvecdal |
| `exiles_host` | an Aura's activated row that exiles the creature it enchants, which it does not target ([#7081](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7081)). On an activated row only | Redemption Arc, Cooped Up |
| `removes_by_exile` | its removal of its target permanent exiles it, or takes it without it dying another way (#6850: into a library, into a Treasure), which indestructible and regeneration do not answer and which sets off no death trigger (#6789); also on an activated row's purpose | Deadly Rollick, Swords to Plowshares, Chaos Warp, Vraska, Betrayal's Sting's −2 |
| `survive_needs_gift` | its `survive` answer holds only when its gift was promised (#6789) | Dawn's Truce |
| `survive_blinks_self` | on an activated `survive` row: it exiles its own source and returns it at once, so an item that targets the creature misses it and an untargeted sweep does not (#8241) | Aethergeode Miner, Flickering Spirit |
| `destroys_target` | a loyalty ability that destroys its single target permanent (#6715); a loyalty row declares no `answers` (ADR 0142) | Ob Nixilis Reignited's −3 |
| `stuns_target` | an activated row whose whole effect taps its single target and puts that many stun counters on it (#7620) | Kaito, Bane of Nightmares' −2 2 |
| `removes_by_bounce` | its removal of its target permanent returns it to its owner's hand, which indestructible does not answer; kept apart from `removes_by_exile` because the card is not lost (#7088); on a card, or on a modal spell's bounce mode | Into the Roil, Repulse; Cryptic Command's bounce mode |
| `each_player_draws_x` | each player, its controller among them, draws the X the move announces, so `draws` stays absent (#6714) | Folio of Fancies |
| `each_player_reanimates` | how many creature cards each player, its controller among them, puts from their own graveyard onto the battlefield, each choosing their own (#7579). On the card only | Exhume 1, Crypt Champion 1 |
| `each_player_reanimates_max_mv` | the greatest mana value a card `each_player_reanimates` returns may have; absent for no limit (#7579) | Crypt Champion 3 |
| `each_player_draws` | each player, its controller among them, draws this many cards, a printed number, so `draws` stays absent (#7764) | Temple Bell (1), Kwain, Itinerant Meddler (1, #8310), Vision Skeins (2) |
| `discards` | cards its controller discards on resolution (a discard paid as a cost is `additional_cost`'s) | Faithless Looting 2 |
| `entry_counters` | reliable own-entry clauses as `{kind, amount?, amount_is_x?, amount_per_kick?}`; fixed `amount`, the announced X when `amount_is_x` is true, or `amount_per_kick` counters for each time the spell was kicked (Everflowing Chalice's charge counter, #7811). Projected from shared unconditional constructors; absent for board-dependent/conditional counts. Describes printed entry only, without other replacement effects (#4322) | Kalonian Hydra: `[{"kind":"+1/+1","amount":4}]`; Mikaeus, the Lunarch and Hydroid Krasis: `[{"kind":"+1/+1","amount_is_x":true}]` |
| `land_entry` | a land's own catalog entry: `tapped` for an unconditional self-tap replacement, `untapped` when it has no own replacements, `pay_life` when its only own replacement is "you may pay N life; if you don't, it enters tapped" (the shocklands, #6625); absent for other conditional or unknown entry. Other permanents' replacements are not predicted (#4317) | Path of Ancestry, Command Tower |
| `land_entry_other_lands_at_most` | a fastland's "enters tapped unless you control N or fewer other lands": N, with `land_entry` absent, since the board decides; it enters untapped while its controller controls N or fewer other lands ([#6654](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6654)) | Spirebluff Canal 2 |
| `land_entry_unless_land_types` | a checkland's or a Castle's "enters tapped unless you control an Island or a Swamp": the land types it names, space-separated, with `land_entry` absent, since the board decides; it enters untapped while its controller controls a land of one of those types ([#6775](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6775)) | Drowned Catacomb `"Island Swamp"` |
| `land_entry_other_lands_at_least` | a slowland's "enters tapped unless you control N or more other lands": N, with `land_entry` absent; it enters untapped once its controller controls N other lands ([#6775](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6775)) | Deserted Beach 2 |
| `land_entry_basics_at_least` | a battle land's "enters tapped unless you control N or more basic lands": N, with `land_entry` absent; it enters untapped once its controller controls N basic lands ([#6765](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6765)) | Prairie Stream 2 |
| `land_entry_reveals_land_types` | a reveal land's "you may reveal a Swamp or Mountain card from your hand; if you don't, this land enters tapped": the land types it names, space-separated, with `land_entry` absent, since the hand decides; it can enter untapped while its controller's hand holds another card of one of them ([#7612](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7612)) | Foreboding Ruins `Swamp Mountain` |
| `fetches_lands`, `fetch_life` | a fetch land's own row sacrifices it to put N lands onto the battlefield: N, and the life the row costs (absent for none). On the card because a `search_library` choice's `options` carry no `ability_rows` ([#7224](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7224)) | Prismatic Vista 1, 1; Fabled Passage 1; Myriad Landscape 2 |
| `needs_attackers` | an activated row reads only the creatures attacking as it resolves, and does nothing while none is (Tidal Flats; #7573): no creature attacking or blocking |
| `needs_exiled_card` | an activated row only moves cards exiled with its source, and does nothing while none is (Currency Converter, Synod Sanctum; #7459): no card in exile whose `exiled_with` is the source |
| `self_return` | a triggered or activated row returns its own card from its owner's graveyard: `{to, mana?, life?}`, `to` being `hand` or `battlefield`, and `mana` and `life` the whole price of one return (absent for a free one). Only on a return that needs nothing but a land drop, an upkeep or that price ([#7242](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7242)) | Bloodghast `{"to": "battlefield"}`; Master of Death `{"to": "hand", "life": 1}`; Reassembling Skeleton `{"to": "battlefield", "mana": "{1}{B}"}` |
| `empty_when` | the board on which an activated row does nothing ([#7613](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7613)). `without_combat`: it only makes its own source a creature until end of turn, and that creature can neither attack nor block this turn, or it is one already. `under_own_copy`: it makes its source a copy, and an earlier such activation of the same source is still on the stack. `on_noncreature`: it only puts +1/+1 counters on a target that is no creature. `without_hand`: it only draws, then discards as many, with no other card in hand. On a spell card, `without_targets` alone ([#8414](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8414)): every target clause is "up to" and the whole effect is on what they pick, so cast with no target it does nothing | Cactus Preserve; Lazav, the Multifarious; Ozolith, the Shattered Spire; Geier Reach Sanitarium; Finale of Promise |
| `target_mills` | an activated row's whole effect is that its target player mills that many cards (#7613) | Nephalia Drownyard 3 |
| `each_opponent_mills` | on a card (its spell or enters effect) or an activated row: each opponent of its controller mills this many cards, a printed number ([#7655](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7655)) | Fractured Sanity 14 |
| `each_opponent_mills_counted` | the same mill at a count taken as it resolves, so `each_opponent_mills` stays absent: `cards_in_their_hand` (the milled opponent's own hand) or `cards_in_your_hand` (its controller's) (#7655) | Folio of Fancies; The Water Crystal |
| `mill_plan` | the card wants cards milled from an opponent: it mills in bulk or turn after turn, or is paid or sized by the cards there (#7613) | Bruvac the Grandiloquent, Consuming Aberration |
| `exiled_card_for_token` | beside `needs_exiled_card`: the row puts one such card into its owner's graveyard and makes a token for it, a Treasure for a land card and a 2/2 creature for any other (2026-12-23, #6665) | Currency Converter |
| `creature_at_devotion` | a God's "as long as your devotion to <colours> is less than N, it isn't a creature": `{colors, threshold}`, the colour letters (`"BR"` for a two-colour God, one symbol counting once) and N ([#6659](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6659)) | Heliod, Sun-Crowned `{"colors": "W", "threshold": 5}` |
| `returns_land_on_entry` | the printed mandatory return of a land you control on entry (#4317) | Simic Growth Chamber |
| `yes_spell_tax` | an optional triggered row's yes makes every spell its chooser casts this turn cost N more generic mana (Academy Loremaster, 2; #7574) |
| `lands` | land cards it puts onto the battlefield | Harrow 2 |
| `lands_untapped` | how many of those `lands` enter untapped, so their mana can be spent the turn it resolves ([ADR 0136](decisions/0136-planning-the-turns-mana.md) §2). Never more than `lands`; absent when they enter tapped. A land with its own enters-tapped clause still enters tapped | Harrow 2, Nature's Lore 1 |
| `refunds_lands` | the N of its "untap up to N lands", on a spell or a permanent's enters trigger: mana back once it resolves, for as many of its controller's lands as are tapped by then ([#6767](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6767), [ADR 0136](decisions/0136-planning-the-turns-mana.md)) | Frantic Search 3, Snap 2, Peregrine Drake 5 |
| `lands_from_hand` | those `lands` are put from its controller's own hand, so they need a land card there ([#7081](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7081)). Never without `lands` | Growth Spiral, Walking Atlas |
| `tutors` | cards it searches out to hand or to the top of the library | Demonic Tutor 1 |
| `searches_library` | true on an instant or sorcery whose own printed instruction is "Search your library …", whatever it does with the card ([#6696](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6696)). Neither `lands` nor `tutors` says so: some of those come off the top of the library. Not set for a search only one mode, a condition or an activated ability makes, nor for another player's search. A card's own purpose only. Not an amount | Harrow, Demonic Tutor |
| `tutors_onto_battlefield` | how many of those `tutors` it puts onto the battlefield rather than into the hand ([#6665](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6665)). Never more than `tutors` | Kuldotha Forgemaster's row 1 |
| `tutors_land_to_hand` | how many of those `tutors` can find nothing but a land card and put it into the hand ([#7632](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7632)). Absent for a search that can also find another kind of card, that puts the land on top of the library or onto the battlefield, or that the cast itself may not make. With `tutors_onto_battlefield`, never more than `tutors` | Sylvan Scrying 1, Cultivate 1, a landcycling row 1 |
| `reveals_lands_to_hand` | how many cards from the top of its controller's library it reveals, putting every land card among them into the hand ([#8056](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8056)). Not a search: it may find no land. Absent for a reveal whose lands go elsewhere or that takes another kind of card | Mulch 4 |
| `self_mill_tutor` | cards it searches out into the graveyard | Entomb 1 |
| `tokens` | tokens it creates for its controller | Big Score 2 |
| `creature_tokens` | how many of `tokens` are creature tokens, which trigger "whenever a creature enters" rows ([#3165](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3165)) | Dragon Fodder 2 |
| `tokens_counted` | on a triggered row that `fires` on `self_dies`, `self_attacks` or `your_upkeep` (Mycoloth, [#7618](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7618)), or an activated row of the controller's own: what of its source counts the creature tokens it creates, each `creature_token_power`/`creature_token_toughness`, so `tokens` stays absent ([#6917](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6917)): `source_plus_one_counters` (its +1/+1 counters), `source_counters` (every counter on it, of any kind) or `source_power` (its power), or, on an activated row only, `lands_you_control` (the lands its controller controls, [#7912](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7912)); on the card itself only, `x` (the X its spell was cast with, [#8015](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8015)) | Hangarback Walker's dies trigger `source_plus_one_counters`, 1/1; Twitching Doll's sacrifice row `source_counters`, 2/2; Elenda, the Dusk Rose's dies trigger `source_power`, 1/1; Garruk, Primal Hunter's −6 `lands_you_control`, 6/6; Secure the Wastes `x`, 1/1 |
| `creature_token_keywords` | beside `creature_token_power`/`creature_token_toughness`: each creature token's keyword abilities, comma separated and lowercase ([#7011](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7011)). The bot prices a token with a declared body as a creature of that body | Migratory Route `flying` (four 1/1 Birds) |
| `face_down` | the face-down 2/2 creatures it puts onto the battlefield under its controller's control: a manifest or a cloak ([#7916](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7916)). They are not tokens, so `tokens` and `creature_tokens` don't count them. A removal's face-down 2/2 for its target's controller is the target entry's `returns.face_down`. The bot prices each one as a 2/2 creature token's body | Mastery of the Unseen's `{3}{W}` manifest 1 |
| `becomes_monarch` | the row makes its controller the monarch (CR 725, [#8104](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8104)). Declared by every "When this enters, you become the monarch" row. The bot prices the cast at the crown its attacks are priced by, while it is not the monarch | Court of Locthwain, Regal Behemoth |
| `cant_lose_at_life` | on the card: the spell's fateful hour stops its controller losing the game this turn when they have this much life or less as it resolves ([#8286](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8286)). The engine reads the life on resolution; this only tells the bot what the cast buys. The bot casts it at that life or less while an opponent can still make it lose life this turn | Courageous Resolve 5 |
| `takes_initiative` | the row makes its controller take the initiative (CR 726, [#8332](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8332)). Declared by every "When this enters, you take the initiative" row. The bot prices the cast at the crown its attacks are priced by, while it doesn't hold the initiative | Undermountain Adventurer, Seasoned Dungeoneer |
| `tokens_per_controlled` | on a triggered or activated row: a lowercase creature subtype whose count under its controller's control is the number of creature tokens it creates, counted at resolution, so `tokens` stays absent (#3165) | Krenko, Mob Boss `goblin` |
| `energy` | energy counters it gives its controller ([ADR 0129](decisions/0129-energy-getting-and-paying-it.md) §7) | Glimmer of Genius 2 |
| `sweep` | present on a board wipe; see below | Wrath of God |
| `picked_removal` | on a card: a spell that removes ONE permanent nobody targets, chosen as it resolves: `{matches, how, by, not_yours}`, `matches` and `how` in `sweep`'s vocabulary (`how` never `damage` or `minus`), `by` `vote` (each player votes, CR 701.38) or `controller`, `not_yours` for "a permanent you don't control" ([#6921](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6921)) | Council's Judgment `{"matches": "nonland_permanents", "how": "exile", "by": "vote", "not_yours": true}` |
| `sacrifice_payoff` | on a triggered row, or an activated row, that asks "you may sacrifice …" as it resolves: what one sacrifice buys, `{damage_at_power, destroys_nonland, destroys_creature_or_planeswalker, tokens, populate, draws, subtype_anthem_counters, anthem_subtype, returns_target, damage, damage_to, destroys_creature, counters, draws_at_power, mills_at_power}` ([#6984](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6984), [#7081](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7081)); `returns_target` is the row's own graveyard target returning to the battlefield ([#7470](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7470)); `damage` is fixed damage, `damage_to` narrows it or `damage_at_power` to `creature` or `opponent_or_planeswalker` (absent: any target), `destroys_creature` is a creature an opponent controls, `counters` are +1/+1 counters on the source ([#7668](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7668)); `draws_at_power` and `mills_at_power` count the sacrificed creature's power in cards ([#7804](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7804)) | Ziatora, the Incinerator `{"damage_at_power": true, "tokens": 3}`, Skyfisher Spider `{"destroys_nonland": true}`, Chitterspitter `{"subtype_anthem_counters": 1, "anthem_subtype": "squirrel"}`, Grist, the Hunger Tide's −2 `{"destroys_creature_or_planeswalker": true}`, Spirit-Sister's Call `{"returns_target": true}`, Bolg of the North `{"damage_at_power": true, "damage_to": "creature"}`, Harvester Troll `{"counters": 2}`, Altar of the Wretched `{"draws_at_power": true, "mills_at_power": true}` |
| `death_payoff` | on a triggered row: it pays out whenever a creature its controller controls dies; the row's other amounts (`lose_life_each_opponent`, `damage_each_opponent`, `life_gain`, a target entry's `life_loss`) are what one death does ([ADR 0241](decisions/0241-how-often-a-trigger-fires.md#amendment-2026-12-15-what-one-death-does)) | Blood Artist |
| `death_payoff_any_creature` | on a `death_payoff` row: it also fires when a creature another player controls dies ("whenever another creature dies"), what one death does unchanged (#6595) | Blood Artist, Falkenrath Noble |
| `lose_life_each_opponent` | on a triggered row with `death_payoff` or `fires`: the life each opponent loses on one firing (#6610); on a mode: the life each opponent loses (#6665) | Zulaport Cutthroat 1 |
| `discard_payoff` | on a triggered row: it pays out whenever its controller discards a card it matches; see below | Mary Read and Anne Bonny |
| `landfall_payoff` | on a triggered row: it pays out whenever a land enters under its controller's control; see below ([#3072](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3072)) | Tatyova, Benthic Druid |
| `creature_enter_payoff` | on a triggered row: it pays out whenever a creature enters under its controller's control; the same fields as `landfall_payoff`, per creature (#3165), and `creature_subtype`; one with no amount pays what the row's own `targets` declare (Coercive Recruiter's `threatens`, #7317) | Purphoros, God of the Forge |
| `life_gain_payoff` | on a triggered row: it pays out whenever its controller gains life; the same fields as `landfall_payoff`, per life-gain event, not per point (CR 119.9), and never `life_gain` (#4979) | Heliod, Sun-Crowned |
| `fires` | on a triggered row: how often it fires, once per event: `your_upkeep`, `opponent_upkeep` (each upkeep of each opponent of its controller, [#7617](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7617): Sheoldred, Whispering One), `each_upkeep` (every player's upkeep, #7617: Woebringer Demon), `your_first_main` (the beginning of its controller's first main phase, [#7654](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7654): Black Market Connections), `opponent_draw` (each card an opponent draws), `opponent_second_draw` (each opponent's second card in a turn, [#7974](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7974): Faerie Mastermind), `combat_damage_to_player` (each player its controller's creatures deal combat damage to), `creature_enters`, `life_gain`, `self_attacks` (each time its source attacks, [#6608](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6608)), `you_attack`, `you_attack_player` (once for each player its controller attacks, [#7638](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7638): Horizon Explorer), `self_dies` (once, when its source dies, [#6712](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6712): Kokusho, the Evening Star's drain), `self_leaves` (once, when its source leaves the battlefield by any way, [#7737](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7737): Reveillark's return), `creature_attacks` (each creature its controller attacks with, [#6724](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6724): Hellrider) `player_attacks` (once each combat any player attacks with at least `attackers_at_least` creatures, [#6922](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6922): Aurelia, the Law Above), `counters_on_self` (each time one or more +1/+1 counters are put on its source, [#7618](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7618): Herd Baloth's Beast), `you_surveil` (each time its controller surveils, [#7150](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7150): Dimir Spybug's counter), `your_combat` (once at the beginning of combat on its controller's turn, [#6809](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6809): Hakbal of the Surging Soul's explore), `your_end_step` (once at the beginning of each of its controller's end steps, [#7331](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7331): Mirko's return), `opponent_sacrifice` (each permanent an opponent of its controller sacrifices, [#7023](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7023): Bloodroot Apothecary's poison), `you_draw` (each card its controller draws, #7080: Wizard Class's level 3), `opponent_artifact_dies` (each artifact an opponent controls put into a graveyard from the battlefield, #7080: Party Dude's level 2), `becomes_level` (once, when its Class becomes the level that gates it, [#7080](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7080): Wizard Class's two draws), `you_cast` (each spell of `cast_spells`' kind its controller casts, #7080: Stormchaser's Talent's Otters), `your_nontoken_creature_dies` (each nontoken creature its controller controls that dies, itself included, [#7952](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7952): Phenomenon Investigators' Believe), `opponent_creature_dies` (each creature an opponent of its controller controls that dies, [#7477](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7477): Yahenni, Undying Partisan; Sangromancer's `life_gain` 3, [#7692](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7692)), `opponent_nontoken_creature_dies` (each nontoken creature an opponent of its controller controls that dies, [#8305](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8305): Overseer of the Damned's 2/2 Zombie), `nontoken_creature_dies` (each nontoken creature that dies, whoever controls it; such a row may declare `controller_loses_life`, what one death costs its controller, [#8441](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8441): Life Insurance), `opponent_search` (each time an opponent of its controller searches their own library, [#6696](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6696): Archivist of Oghma) or `opponent_loses_life` (each life loss of an opponent of its controller, damage included, [#8011](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8011): Exquisite Blood). The row's other fields are what one firing does. Not an amount: `Priced` ignores it ([ADR 0241](decisions/0241-how-often-a-trigger-fires.md), #6595) | Thopter Spy Network |
| `attackers_at_least` | on a `player_attacks` row: how many creatures a player must attack with to fire it (#6922). Not an amount | Aurelia, the Law Above's 3 and 5 |
| `attacker_min_power` | on a `you_attack` or `you_attack_player` row: the power an attacking creature (one attacking that player) needs to fire it ([#7638](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7638)). Not an amount | Bitter Work 4 |
| `once_per_turn` | on a row with `fires`: it fires at most once each turn, on the first event (#7080). Not an amount | Gourmand's Talent's level-2 Raccoon ("for the first time each turn") |
| `entering_counters` | on a `creature_enters` row: the +1/+1 counters it puts on the entering creature (#6595) | Tribute to the World Tree |
| `entering_damage` | on a `creature_enters` row: the damage its source deals to the entering creature (#7183) | Marauding Raptor |
| `entry_power_damage` | on a triggered row: whenever a creature enters under its controller's control, that creature's power in damage to any target. `subtype` limits it to creatures of that type and the source itself; `others` leaves the source out (#7381). Not an amount | Warstorm Surge `{}`; Terror of the Peaks `{"others": true}`; Pyrogoyf `{"subtype": "lhurgoyf"}` |
| `copies_creature` | on a `self_attacks` row: one firing creates a token copy of another creature its controller controls, `nontoken` or of a `subtype` (#7381). Not an amount | Satya, Aetherflux Genius `{"nontoken": true}` |
| `draws_at_power` | on a `creature_enters` row: it draws its `draws` for a creature with at least this power and puts its `entering_counters` on any other (#6595) | Tribute to the World Tree |
| `lose_life_that_much` | on a `life_gain` row: its target opponent loses as much life as its controller gained (#6595) | Sanguine Bond |
| `gain_life_that_much` | on an `opponent_loses_life` row: its controller gains as much life as that opponent lost (#8011) | Exquisite Blood, Bloodthirsty Conqueror |
| `drawer_loses_life` | on an `opponent_draw` row: the opponent whose draw fired it loses this much life (#6626) | Sheoldred, the Apocalypse |
| `drawer_any_player` | on an `opponent_draw` row with `drawer_loses_life`: it fires on every player's draw, its controller's too (#6610). Not an amount | Spiteful Visions |
| `reflects_damage_of` | on a triggered row: each creature of this subtype its controller controls deals the damage it is dealt to any target that isn't one (#6610). Not an amount | Wrathful Raptors `dinosaur` |
| `player_sacrifices` | on an `opponent_upkeep` or `each_upkeep` row: the player whose upkeep it is sacrifices one permanent of this kind, their choice (#7617). Only `"creature"` so far; an edict on a narrower class declares nothing. Not an amount | Sheoldred, Whispering One |
| `sacrificed_without` | on a triggered row: its source is sacrificed while its controller controls no other permanent whose type line has all these words, space separated and lowercase (#7617). Needs no `fires`. Not an amount | Covetous Dragon `"artifact"`, Dandân `"island"`, Ronom Serpent `"snow land"` |
| `own_return_draws` | on a triggered row with `fires`: one firing lets its controller return one nonland permanent they own to their hand, and they draw this many cards only if they do (#7952). Never counted in `draws`; `Priced` ignores it | Phenomenon Investigators' Doubt 1 |
| `sacrificer_poison` | on an `opponent_sacrifice` row: the opponent whose sacrifice fired it gets this many poison counters (#7023) | Bloodroot Apothecary 2 |
| `cast_spells` | on a `you_cast` row: the kind of spell it fires on, `instant_or_sorcery`, `noncreature`, `legendary`, `treasure_paid` (mana from a Treasure was spent to cast it), or since #6696 `artifact`, `creature`, `enchantment` or `historic` (CR 700.6), or since [#7331](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7331) `colorless_creature`; absent is any spell (#7080). Not an amount | Stormchaser's Talent, Vedalken Archmage `"artifact"` |
| `manifests` | on a row with `fires`: the cards one firing manifests from the top of its controller's library, each a face-down 2/2 creature and no token (CR 701.40a, [#7331](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7331)) | Ugin's Mastery `{"fires": "you_cast", "cast_spells": "colorless_creature", "manifests": 1}` |
| `damage_each_opponent_cast_mv` | on a `you_cast` row: one firing deals each opponent the cast spell's mana value (#7080). `Priced` ignores this and the four fields below | Alchemist's Talent's level 3 |
| `target_counters` | on a row with `fires`: the +1/+1 counters one firing puts on one target creature its controller controls (#7080) | Wizard Class's level 3 |
| `graveyard_return` | on a `becomes_level`, a `self_leaves` or a `self_dies` row (the dying card itself is not one of them, #7615), or inside `turned_face_up` (#7975): `{kind, cards, to_hand, max_power}`, up to `cards` cards of `kind` (`creature`, `artifact`, `instant_or_sorcery`, `noncreature_nonland_permanent`, or `card` for any card, in `turned_face_up` and to hand only) from its controller's graveyard, to the battlefield or the hand (#7080); `max_power`, when present, is the most power a returned creature card may have (#7737) | Cleric Class's level 3; Reveillark's leave trigger `{creature, 2, max_power 2}`; Undead Butler's dies trigger `{creature, 1, to_hand}`; Den Protector's `turned_face_up` `{card, 1, to_hand}` |
| `copies_token` | on a `becomes_level` row: a copy of a token its controller controls (#7080) | Caretaker's Talent's level 2 |
| `treasure_extra_mana` | in `level_adds` only: the additional mana each of its controller's Treasures makes (#7080) | Alchemist's Talent's level 2 |
| `sacrificed_noncreature_token` | on an `opponent_sacrifice` row: it fires only for a noncreature token (#7023). Not an amount | Bloodroot Apothecary |
| `doubles_plus_one_counters` | on a card: +1/+1 counters put on its controller's creatures are doubled (#6595) | Branching Evolution |
| `doubles_damage_to_chosen` | on a card: a source's damage to the player its `chosen_player_id` names, or to a permanent that player controls, is doubled ([#8217](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8217)) | Sawhorn Nemesis |
| `doubles_tokens` | on a card: tokens created under its controller's control are doubled ([#7654](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7654)) | Parallel Lives, Anointed Procession, Doubling Season |
| `extra_plus_one_counters` | on a card: each time one or more +1/+1 counters would be put on a permanent its controller controls, that many plus this many are put instead ([#7736](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7736)) | Kami of Whispered Hopes, 1 |
| `equip_cost` | on an Equipment card, wherever it is: the mana cost of its own equip ability (CR 702.6a), projected from the ability and never declared ([#7736](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7736)) | Swiftfoot Boots, `{1}` |
| `top_of_library_play` | on a card, wherever it is: what its standing permission lets its controller play from the top of their library (CR 401.5), projected from the permission and never declared ([#8393](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8393)). `lands`: a land on top may be played. `spells`: a spell on top may be cast when it has one of the card types in `types` (space-separated; absent is any spell; `colorless` and `noncreature` are words of their own) and, with `creature_types`, one of those creature types. `narrow`: the permission has a clause these fields do not say (historic, snow, a rarity, a keyword, a chosen type), so fewer cards qualify | Mystic Forge `{"spells": true, "types": "artifact colorless"}`; Future Sight `{"lands": true, "spells": true}` |
| `creature_entry_counters` | on a card: the +1/+1 counters each nontoken creature its controller casts can enter with because of it (riot's counter, #6595; Grumgully, the Generous's additional counter on each other non-Human creature, #6655) | Rhythm of the Wild, Grumgully |
| `opponents_creatures_shrink` | on a card: the toughness its static ability takes from every creature its controller's opponents control while it is on the battlefield, so a reader can see that a small creature would die as it enters ([#7150](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7150)). Absent on a permanent that lost its abilities, and on a static that reaches only some of those creatures | Elesh Norn, Grand Cenobite 2 |
| `cast_payoff` | on a triggered row: it pays out whenever its controller casts a spell of a kind, and says what it pays per cast: `spells` (`noncreature`, `instant_or_sorcery`, or absent for any spell), `min_mana_value`, `damage_each_opponent`, `lose_life_each_opponent` ([#6610](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6610)), `free_cast` (each such cast may cast another spell free) and `from_hand` (only a spell cast from hand pays) ([#7622](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7622)) | Kessig Flamebreather `{"spells": "noncreature", "damage_each_opponent": 1}`; Y'shtola, Night's Blessed `{"spells": "noncreature", "min_mana_value": 3, "damage_each_opponent": 2}` |
| `graveyard_leave_payoff` | on a triggered row: it hurts each opponent whenever cards leave its controller's graveyard, and says how much per trigger: `damage_each_opponent`, `lose_life_each_opponent`, `creature_cards` when only creature cards count, `once_per_batch` when cards leaving together are one trigger ([#6767](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6767)). Absent on a row that works only at some level or on some turn | Syr Konrad, the Grim `{"creature_cards": true, "damage_each_opponent": 1}` |
| `exiles_target_graveyard` | on a triggered or activated row: it exiles the whole graveyard of the player it targets (#6767). Not declared for a spell or a mode | Bojuka Bog, Tormod's Crypt |
| `pump` | on a triggered or activated row: `{power, toughness, keywords, cant_be_blocked, one_of}` it gives its own source until end of turn ([ADR 0130](decisions/0130-exert.md), amendment of 2026-10-07). `one_of` is "gains your choice of": one of these keywords, picked as the ability resolves ([#7554](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7554)), Shifting Ceratops `["reach", "trample", "haste"]` | an exert self-pump |
| `extra_combat` | additional combat phases it adds | Combat Celebrant 1 |
| `extra_combat_attackers` | who attacks in those phases ([#8287](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8287)): `attacked`, the creatures that attacked this turn, which it untaps, `vigilant`, the creatures untapped as it resolves, which it gives vigilance, or `untapped`, every creature its controller controls, which it untaps ([#8300](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8300)), or `each_combat`, the creatures that attacked this turn, which it untaps at the beginning of each combat this turn (#8300). Absent when not declared | Overpowering Attack `attacked`; Resurgence `vigilant`; Aggravated Assault's row `untapped`; Full Throttle `each_combat` |
| `extra_turns` | extra turns its controller takes after this one (CR 500.7). The caster's own turns; "target player takes an extra turn" is a [target entry](#target-entries-adr-0126-amendment-of-2026-10-08). Left off a card whose extra turn ends in a loss ([ADR 0188](decisions/0188-skipped-turns-and-turn-bound-effects.md) Decision 10, #3566) | Capture of Jingzhou 1 |
| `skips_turns` | next turns its controller skips (CR 614.10), priced as a turn lost. Refused on an any-player activated row ([ADR 0188](decisions/0188-skipped-turns-and-turn-bound-effects.md) Decision 10, #3566) | Magosi, the Waterveil's third ability 1 |
| `prevent_combat_damage_to_self` | on a triggered or activated row: it prevents all combat damage that would be dealt to its source this turn | Oketra's Avenger |
| `damage_to_creature` | damage it deals to one target creature | Glorybringer 4 |
| `damage_each_opponent` | damage it deals to each opponent | Resolute Survivors 1 |
| `damage_each_opponent_power` | on a `self_dies` or `self_attacks` row: it deals each opponent damage equal to its source's power, as it died ([#7141](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7141)) or as the row resolves ([#7638](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7638)). Not an amount: `Priced` ignores it | Flaming Tyrannosaurus, Giggling Skitterspike |
| `damage_defender_per_type` | on a `self_attacks` row: the lowercase type whose permanents under the defending player's control are the damage it deals that player ([#8234](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8234)). `Priced` ignores it | Generous Plunderer `artifact` |
| `damage_each_opponent_per_type` | on a `self_attacks` row: the lowercase subtype whose permanents under its controller's control are the damage it deals to each opponent ([#7638](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7638)). `Priced` ignores it | Dáin of the Ancient Halls `dwarf` |
| `damage_defender` | on a `creature_attacks` row: the damage one firing deals the player the attacking creature attacks ([#6724](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6724)) | Hellrider 1 |
| `counter_anthem` | on a `creature_attacks` row: `{kind, threshold, pump}`, each firing puts one `kind` counter on the row's source, and with `threshold` or more on it every creature its controller controls gets `pump` ([#6724](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6724)). Not an amount: `Priced` ignores it | Beastmaster Ascension `{kind: quest, threshold: 7, pump: {power: 5, toughness: 5}}` |
| `standing_grant` | on a card: `{pump, tokens_only, opponents_lose_flying}`, what the permanent's unconditional static abilities give each creature its controller controls while it stays, or each creature token with `tokens_only`; `opponents_lose_flying` when the opponents' creatures lose flying and can't have it ([#6724](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6724)). Not an amount: `Priced` ignores it | Echoing Assault `{pump: {keywords: [menace]}, tokens_only: true}`; Archetype of Imagination `{pump: {keywords: [flying]}, opponents_lose_flying: true}` |
| `halves_life` | on a `combat_damage_to_player` row: the player its source hits loses half their life, rounded up ([#6791](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6791)). Not an amount: `Priced` ignores it | Shredder, Shadow Master |
| `attacker_counters` | on a `combat_damage_to_player` row: the +1/+1 counters one firing puts on each attacking creature its controller controls ([#6724](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6724)). `Priced` ignores it | Drana, Liberator of Malakir 1 |
| `lose_life_each_opponent_counted` | on a `combat_damage_to_player` row: each opponent loses life counted as the row resolves, and this names what is counted, `creature_cards_in_your_graveyard` ([#7631](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7631)). Not an amount: `Priced` ignores it | Black Widow, Daring Operative |
| `life_gain` | life its controller gains | Resolute Survivors 1 |
| `awaken_land` | on an alternative cost only: the N of "Awaken N—[cost]", the +1/+1 counters it puts on a land its controller controls as that land becomes a 0/0 Elemental creature with haste ([ADR 0135](decisions/0135-alternative-costs-that-tap-discard-awaken-and-emerge.md) §3). The spell's own `purpose` still applies | Ruinous Path 4 |
| `extra_land_drops` | on the card only: the additional lands its controller may play, on each of their turns for a permanent and this turn for an instant or sorcery ([#2678](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2678)). On a permanent it is the same number as the static the engine runs | Oracle of Mul Daya 1 |
| `landfall_extra_triggers` | on the card only: how many additional times a landfall trigger of a permanent its controller controls triggers. It is the same doubling as the static the engine runs ([#3146](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3146)) | Ancient Greenwarden 1 |
| `untaps_tapped_entries` | what its controller would have enter tapped that is untapped at once, so a land is mana that turn: `permanents` on a triggered row, `lands` on the card of a permanent whose replacement has them enter untapped ([#7631](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7631)). Not an amount: `Priced` ignores it | Amulet of Vigor `permanents`; Horizon Explorer `lands` |
| `instant_sorcery_extra_triggers` | on the card only: how many additional times a triggered ability of a permanent its controller controls triggers when casting an instant or sorcery causes it to. It is the same doubling as the static the engine runs ([#6610](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6610)) | Veyran, Voice of Duality 1 |
| `death_extra_triggers` | on the card only: how many additional times a triggered ability of a permanent its controller controls triggers when a creature dying causes it to, the same doubling as the static the engine runs (#6610) | Teysa Karlov 1 |
| `extra_loyalty_activations` | on the card or an activated row of the controller's own: how many more times this turn each planeswalker its controller controls may activate a loyalty ability, as though none had been activated ([#4191](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4191)). The engine's own record is per player, so a planeswalker that comes under that player's control later in the turn has it too | The Chain Veil's {4}, {T} row 1 |
| `impulse` | cards it exiles from the top of its controller's library that its controller may play this turn ([#2480](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2480)). Not a draw: the card is lost unless it is played that turn | Professional Face-Breaker 1 |
| `doubles_team_counters` | on an activated row of the controller's own, or a triggered row that `fires` on `self_attacks` ([#6921](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6921)): it doubles the +1/+1 counters on each creature its controller controls, once, the amount counted from the board (#6595) | Bristly Bill, Spine Sower's {3}{G}{G} row; Kalonian Hydra's attack trigger |
| `team_counters` | on an activated row of the controller's own, a `death_payoff` trigger or a trigger that `fires` on `your_combat` ([#6809](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6809)) or `life_gain` ([#7080](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7080)): the +1/+1 counters it puts on each creature its controller controls (of `team_subtype` when set), to stay, the creatures counted from the board ([#6665](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6665)) | Leyline of Abundance's {6}{G}{G} row 1; Hakbal of the Surging Soul's combat trigger 1 on each `Merfolk` |
| `team_counters_source_power` | on a trigger that `fires` on `your_combat` only: it puts +1/+1 counters equal to its source's power on each creature its controller controls, its source among them; `team_counters` is then absent, and a reader takes the power from the view (2026-12-24, [#7692](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7692)) | Ouroboroid |
| `returns_lands_to_hand` | on a card only: the spell returns up to this many land cards from its controller's graveyard to their hand; how many it finds is the graveyard's (2026-12-23, [#6764](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6764)) | Life from the Loam 3 |
| `lands_from_graveyard` | on an activated row of the controller's own only: it puts every land card in its controller's graveyard onto the battlefield, the amount counted from the graveyard ([#6809](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6809)) | Aftermath Analyst's {3}{G} row |
| `returns_source` | on an activated row of a card in its controller's graveyard: the row puts that card, or token copies of it, onto the battlefield ([#7009](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7009)): `battlefield` (for good), `unearth` (with haste, exiled at the next end step) or `encore` (a hasty token copy per opponent, sacrificed at the next end step). `battlefield` also on a triggered row that returns its card from the graveyard for no cost ([#7637](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7637)). On a `self_dies` row: `noncreature`, the card its own death puts back onto the battlefield as a noncreature permanent ([#7141](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7141)). Not an amount: `Priced` ignores it | Skeleton Crew and Bloodghast's landfall `battlefield`; every unearth card `unearth`; every encore card `encore`; Enduring Curiosity `noncreature` |
| `returns_dying` | on a triggered row of a permanent: which of its controller's creatures it returns to the battlefield as they die ([#8176](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8176)): `nonflying`, each nontoken creature they control without flying. Not an amount: `Priced` ignores it | Luminous Broodmoth `nonflying` |
| `graveyard_team_with` | on the card: while it is in its controller's graveyard and they control a land of this type (lower case), creatures they control have a keyword ([#7141](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7141)). Not an amount: `Priced` ignores it | Brawn `forest` |
| `graveyard_team_keyword` | on the card, beside `graveyard_team_with`: the keyword that clause gives, in lower case ([#8057](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8057)) | Brawn `trample`, Anger `haste` |
| `discards_unless_nonbasic` | on an activated row: how many cards it has its controller discard unless the land returned for its cost had a nonbasic land type ([#8057](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8057)). Not in `discards`, which is a discard the row always makes | Wonderscape Sage 1 |
| `exiles_discard` | on a triggered row: it exiles each card its controller discards from their graveyard ([#7242](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7242)): `may` (the controller chooses) or `always` | Currency Converter, Bag of Holding |
| `team_base_x` | on an activated row of the controller's own only: it sets each creature its controller controls to base power and toughness X/X until end of turn, X the activation's announced X ([#6693](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6693)) | Mirror Entity's {X} row |
| `team_base_x_hand` | beside `team_base_x` only: that X is the number of cards in its controller's hand as the row resolves, not an announced X ([#6665](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6665)) | Jolrael, Mwonvuli Recluse's {4}{G}{G} row |
| `each_opponent_discards` | on an activated row of the controller's own only: how many cards each opponent of its controller discards, with no target ([#6665](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6665)). A target player's discard is that row's `targets` entry | Tinybones, Bauble Burglar's {3}{B}, {T} row 1 |
| `next_spell_for_life` | on an activated row of the controller's own only: its controller may pay life equal to the mana value of the next spell they cast this turn rather than its mana cost ([#6665](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6665)) | Marshland Bloodcaster's {1}{B}, {T} row |
| `next_spell_reduces`, `next_spell_reduces_per`, `next_spell_reduces_instant_sorcery` | on an activated row of the controller's own only: the generic mana the next spell its controller casts this turn costs less, plus one for each permanent they control of the subtype `next_spell_reduces_per` names; with `next_spell_reduces_instant_sorcery`, only an instant or sorcery ([#7896](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7896)). A bot prices the row by the card in hand it lets it cast | Kaza, Roil Chaser's {T} row (per `Wizard`) |
| `source_counters` | on an activated row of the controller's own: the +1/+1 counters it puts on its own source, to stay ([#5083](https://github.com/krakenhavoc/cmd_and_ctrl/issues/5083)). A counter put on a target is not here, and a pump until end of turn is `pump`. On a `death_payoff` trigger: the counters one death puts on the row's own source ([#7141](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7141)) | Hangarback Walker's {1}, {T} row 1; Elenda, the Dusk Rose's "whenever another creature dies" row 1 |
| `team_pump` | on an activated row of the controller's own, on the card (a spell's effect or a permanent's enters effect, [#6594](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6594)), on a spell's mode ([#6610](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6610)), or on a triggered row with `fires` `self_attacks` ([#6608](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6608)) or `you_attack` ([#8217](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8217)): what it gives each creature its controller controls until end of turn, with no target, in `pump`'s fields ([#4320](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4320)). A benefit with printed amounts, on a row whose whole effect it is; `pump` is what a row gives its own source | Purphoros, God of the Forge's {2}{R} row `{"power": 1}`; Overrun `{"power": 3, "toughness": 3, "keywords": ["trample"]}`; Akroma's Will's first mode `{"keywords": ["flying", "vigilance", "double strike"]}` |
| `team_pump_min_power` | `team_pump` reaches only the creatures with at least this power as it resolves ([#6608](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6608)) | Goreclaw, Terror of Qal Sisma's attack trigger: `team_pump` `{"power": 1, "toughness": 1, "keywords": ["trample"]}`, `team_pump_min_power` 4, `fires` `self_attacks` |
| `team_pump_subtype` | `team_pump` reaches only the creatures with this creature subtype ([#6723](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6723)) | Edgar Markov's attack trigger: `team_pump` `{"power": 1, "toughness": 1}`, `team_pump_subtype` `Vampire`, `fires` `self_attacks` |
| `team_pump_except_subtype` | `team_pump` reaches only the creatures WITHOUT this creature subtype; never beside `team_pump_subtype` ([#7155](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7155)) | Return of the Wildspeaker's second mode: `team_pump` `{"power": 3, "toughness": 3}`, `team_pump_except_subtype` `Human` |
| `team_pump_others` | `team_pump` leaves out the row's own source ([#8217](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8217)) | Salvation Colossus's attack trigger: `team_pump` `{"power": 2, "toughness": 2, "keywords": ["indestructible"]}`, `team_pump_others`, `fires` `you_attack` |
| `team_pump_per_creature` | `team_pump`'s power and toughness are per creature its controller controls as it resolves ([#6594](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6594)) | Craterhoof Behemoth: `team_pump` `{"power": 1, "toughness": 1, "keywords": ["trample"]}` with this |
| `lose_life_each_opponent_x` | on a spell: each opponent loses X life, X the cast's announced X ([#6594](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6594)) | Exsanguinate |
| `subtype_drain` | on a permanent: as it enters, each opponent loses X life, X the permanents of this subtype its controller controls (it among them), and its controller gains the life lost ([#8385](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8385)) | Malakir Bloodwitch `Vampire` |
| `gain_life_x` | on a spell: its controller gains X life, X the cast's announced X ([#7087](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7087)). On the card only | Sphinx's Revelation, Overrule |
| `halves_x` | beside `draws_is_x` or `gain_life_x`, on the card only: those amounts are half the announced X, rounded down ([#7138](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7138)) | Hydroid Krasis |
| `counter_refunds_mana` | on a counterspell: its controller later adds mana equal to the countered spell's mana value, so the reader multiplies the flag by that spell's mana value ([#6657](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6657)). On the card only | Mana Drain |
| `counter_unless_pays` | on a counterspell: the generic mana the countered spell's controller may pay to keep it, so the reader can tell whether the caster can pay now ([#6717](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6717)). On the card only | Spell Pierce 2, Mana Leak 3 |
| `resolution_mana` | on an activated row of the controller's own only: `{resolution, mana}`, the mana it adds on one numbered resolution of it this turn, counting the one resolving, as printed symbols ([#4980](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4980)). Such a row also carries `resolved_this_turn`, how many times this permanent's row has resolved this turn: the engine's own count, per object (CR 400.7), absent at zero, and not counting an activation still on the stack. Public | Soulbright Seeker's {R} row `{"resolution": 3, "mana": "{R}{R}{R}{R}"}` |
| `scry` | cards its controller scries (CR 701.22a), a rider beside the main effect ([#4978](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4978), [ADR 0126](decisions/0126-bots-that-play-their-decks.md) amendment of 2026-11-05). Not on a triggered row; a permanent's enters trigger declares it on the card | Preordain 2 |
| `surveil` | cards an untargeted instant's controller surveils as it resolves (CR 701.25a), read with the `you_surveil` rows it sets off ([#7150](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7150), [ADR 0241](decisions/0241-how-often-a-trigger-fires.md)). On the card only. Not an amount: `Priced` ignores it | Mission Briefing 2 |
| `learn` | times its controller learns (CR 701.48a), a rider (#4978) | Field Trip 1 |
| `discover` | the N of the discover it does (CR 701.57a), a rider (#4978) | Daring Discovery 4 |
| `amass` | the N of "amass [subtype] N" (CR 701.47a), a rider (#4978) | Eternal Skylord's enters effect 2 |
| `ring_tempts` | times the Ring tempts its controller (CR 701.54a), a rider (#4978) | Claim the Precious 1 |
| `populate` | times it populates (CR 701.36a), a rider (#7041) | Cayth, Famed Mechanist's populate bullet 1 |
| `proliferate` | times it proliferates (CR 701.34a), a rider (#7041) | Cayth, Famed Mechanist's proliferate bullet 1 |
| `forces_opponents_attack` | on an activated row: the creatures its controller's opponents control attack this turn if able (#7041); only the active player's can, so it does nothing on its controller's turn | Bident of Thassa |
| `returns_goaded_to_opponent` | on a spell: it returns a creature card from an opponent's graveyard to the battlefield under that opponent's control, goaded and unable to attack its caster ([#7939](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7939)) | Immortal Obligation |
| `flash_cleanup_sacrifice` | true on a card that may be cast as though it had flash and is sacrificed at the next cleanup step when it was ([#3712](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3712)). Read off the catalog, not declared by hand. The bot holds an instant-speed cast for its own main phase unless the permanent does something before cleanup | Necromancy, Lightning Reflexes |
| `kicked` | on the card only: a purpose, in these same fields, for what the card does ONLY when its kicker is paid, added to the fields above on a cast whose `optional_costs` is non-empty and on no other. Declared only on a card with exactly one optional cost, a kicker. Not an amount of this purpose, so a purpose that declares only `kicked` is not priced on an unkicked cast ([ADR 0126](decisions/0126-bots-that-play-their-decks.md), amendment of 2026-10-15, [#3762](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3762)) | Waterspout Elemental: a partial creature bounce and `skips_turns: 1` |
| `kicked_each` | beside `kicked`, on a card whose one optional cost is a multikicker: `kicked` is what EACH kick does, added once for each paid kick. Its `graveyard_return` (one creature card to the battlefield) is then allowed off a Class level row ([#7823](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7823)) | Wolfbriar Elemental: a 2/2 Wolf per kick; Marshal's Anthem: a creature card back per kick |
| `turned_face_up` | on the card only: a purpose for what turning the permanent face up does (CR 708.8), read by the price of the `turn_face_up` special action. A face-down permanent has no text (CR 708.2a), so this is the only field its controller is sent for it, and a viewer who may not look at its face is sent no `purpose` at all. Not an amount of this purpose (same amendment) | Unstable Hulk: `skips_turns: 1` and `pump` (+6/+6, `trample`), the pump priced by the attack it enables this turn ([#3776](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3776)). Hooded Hydra: `entry_counters`, the printed number of +1/+1 counters it gets as it is turned face up, read off the catalog's own replacement and left out when the number is counted then ([#7635](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7635)) |
| `targets` | what happens to each target, one entry per target clause; see [Target entries](#target-entries-adr-0126-amendment-of-2026-10-08) | Sign in Blood |
| `answers` | on an activated row, on a card, a spell's mode or an alternative cost (since #2877, which a cast's `value_only` reads), and `["remove"]` on a triggered row: what it can do in response, as a list of the names below ([ADR 0142](decisions/0142-declared-answers-on-catalog-abilities.md)). `["value"]` is a declared "answers nothing", so a reader can tell it from a row that declares none. Not an amount: a purpose with only `answers` prices nothing | Albino Troll `["survive"]`, Hexproof Hydra `["protect"]` |
| `saves` | on an activated row that declares `survive` or `protect`, when it covers more than its own source: `{matches, partial?}`, the class of its controller's permanents it covers, named as a sweep's `matches` is (`creatures`, …). `partial` is set when the row covers only some of that class (creature tokens, creatures with counters). Absent for a row that covers only its source. Additive (#2939 gap 3). Not an amount: a purpose with only `answers` and `saves` prices nothing | Selfless Spirit `{"matches":"creatures"}`, Ainok Strike Leader `{"matches":"creatures","partial":true}` |

An amount is the printed number. A card whose amount is X, or is
counted at resolution ("draw a card for each creature you control"),
does not declare it.

A row in `zone_abilities` carries its `purpose` too. Cycling declares
`draws: 1`, and typecycling and transmute `tutors: 1`
([#2457](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2457)), so
a `discard_self` row with one of them is a card that can turn itself
into another card from its owner's hand.

`sweep` describes the permanents a wipe removes:

- `matches`: `creatures`, `nonland_permanents`, `artifacts`,
  `enchantments`, `artifacts_and_enchantments`, `all_permanents`,
  `creatures_mana_value_3_or_less`, `creatures_mana_value_4_or_greater`,
  `attacking_creatures` (the creatures attacking as it resolves, every
  seat's: none outside combat), `creatures_power_4_or_greater` (power
  as it resolves), `colored_mana_value_x_or_less` (each permanent that's
  one or more colors with mana value at most the activation's X: Ugin,
  the Spirit Dragon's −X, #7789).
- `how`: `destroy`, `exile`, `bounce` (to the owners' hands), `damage`,
  `minus` (−N/−N) or `sacrifice`.
- `amount`: the damage or the N, for `damage` and `minus`. Absent with
  `amount_is_x`, when the amount is the spell's or ability's X.
- `amount_counted`: the amount is a count taken as it resolves (#6703),
  and `amount`, when present, is added to it: `subtype_you_control`
  (the permanents its controller controls with `count_subtype`, Olivia's
  Wrath `Vampire`), `target_power` (the power of the creature it
  targets, Showstopping Surprise), `artifact_creatures_you_control`
  (Battle of Wolf 359), `domain` (the basic land types among its
  controller's lands, Planar Despair), `card_types_in_your_graveyard`
  (the card types among the cards in its controller's graveyard, Deluge
  of Doom), `permanent_cards_in_your_graveyard` (Terror Tide) or
  `counters_on_source` (the counters on the ability's source, Mount
  Keralia's pressure counters, #8082). No X is announced for it.
- `count_subtype`: the subtype a `subtype_you_control` count counts, or
  several joined by commas, a permanent with any of them counted once
  (Swarmyard Massacre, `Insect,Rat,Spider,Squirrel`, #7974).
- `spares_subtype`: permanents with this subtype are spared (Olivia's
  Wrath's "each non-Vampire creature", #6703), or with any of several
  joined by commas (Whelming Wave, #7974).
- `spares_target`: the creature it targets is spared ("each other
  creature", Showstopping Surprise, #6703).
- `damages_opponents`: with `how` `damage`, the sweep deals the same amount
  to each opponent of its controller too (Chandra's Ignition, #7655). Only
  for an amount that is X or counted; a printed one is
  `damage_each_opponent`. A sweep that also hits its controller ("each
  player") doesn't carry it.
- `defending_player`: on a `self_attacks` row, only what the defending
  player of that attack controls is removed (Swathcutter Giant, #7499).
  `opponents_only` comes with it. The class and `spares_keyword` are then
  the whole set, even with `partial`, which stays for a reader that knows
  neither field.
- `spares_keyword`: creatures with this keyword are spared by the
  sweep: Scalding Salamander's `defending_player` sweep, and since #8191
  any sweep, such as Earthquake's and Earth's "each creature without
  flying". Sent with `partial`, which stays for a reader that doesn't know
  the field. With it, the class less the keyword's holders is the whole
  set.
- `only_keyword` (#8100): only permanents of the class with this keyword
  are removed (Whiptongue Hydra's and Whirlwind's "destroy all creatures
  with flying"). Sent with `partial`, which stays for a reader that
  doesn't know the field. With it, the class and the keyword are the
  whole set.
- `spares_counter` (#8368): permanents with at least one counter of this
  kind are spared (Oblivion Stone's "each nonland permanent without a fate
  counter on it" is `fate`). Sent with `partial`, which stays for a reader
  that doesn't know the field. With it, the class less those permanents is
  the whole set.
- `opponents_only`: only permanents its controller's opponents control
  ("creatures your opponents control", "target player controls").
- `min_x` (#8025): the sweep happens only when the announced X is at
  least this (Martial Coup's and White Sun's Twilight's "If X is 5 or
  more, destroy all other creatures"). Absent for a sweep with no floor.
- `partial`: some permanents of the class are spared by a condition
  `matches` does not name (nonwhite, without flying, power 4 or
  greater), so `matches` is an upper bound.
- `keeps_one_of_each_type` (2026-12-23, #7399): each affected player
  keeps one permanent of each permanent type they control and sacrifices
  the rest (Liliana, Dreadhorde General's −9). It comes with `how`
  `sacrifice`, `matches` `all_permanents` and `partial`, so a reader that
  does not know it still reads an upper bound.
- `returns` (2026-12-24, [#7682](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7682)):
  what the sweep gives the players whose permanents it takes, its
  controller among them. Each amount is given for each permanent removed, to
  the player who controlled it: `creature_tokens` of `token_power` /
  `token_toughness` with `token_keywords` (comma separated; Rampage of the
  Clans 1 at 3/3, March of Souls 1 at 1/1 `flying`), `draws` (Martyr's Cry
  1) and `lands`, the basic lands that player may put onto the battlefield
  (Settle the Wreckage 1). With `per_player` each player who controls a
  permanent of the class is given them once instead (Fade from History 1 at
  2/2). `total_power_counters` comes with `per_player`: the one token is a
  0/0 with +1/+1 counters equal to the total power of the creatures its
  controller lost (Oversimplify). Absent when the sweep gives nothing back,
  or gives by a count these fields can't say.

`answers` ([ADR 0142](decisions/0142-declared-answers-on-catalog-abilities.md))
lists what an activated row can do in response, in this order. Each
name has a tier, fixed by the server and never declared: a **stack**
answer can matter against any item on the stack, and sets the move's
`interacts`; a **combat** answer changes a fight, and sets
`combat_interacts`. On a spell (the card, a mode, an alternative cost;
#2877) the tiers set nothing: a cast declared exactly `["value"]` sets
`value_only`, and any other cast stays an instant. Since #4734 every
cast, activation and mana move whose answers are something other than
`["value"]` and do not include `remove` also carries `answers_now`,
whether one of its answers matches the window now (see LegalMoveView).

| Name | Tier | Means |
|---|---|---|
| `protect` | stack | puts a permanent of yours out of reach of what targets it: hexproof, shroud, protection, "can't be countered". No help against a sweep |
| `survive` | stack | keeps a permanent of yours on the battlefield, or brings it back, whatever removes it, a sweep included: regenerate, indestructible, phase out, a blink, returning itself to hand, granting persist or undying |
| `pump` | stack | raises power or toughness: +N/+N, +1/+1 counters, monstrosity, adapt, a base power and toughness until end of turn |
| `prevent` | stack | prevents or redirects damage, or sets a damage shield |
| `remove` | stack | removes, destroys, damages or shrinks other permanents with no target |
| `sac_outlet` | stack | lets its controller sacrifice a creature at will |
| `restrict` | stack | stops what an opponent may do next: can't cast, can't activate |
| `graveyard` | stack | exiles cards from graveyards, which answers a reanimation or regrowth trigger: "exile each opponent's graveyard", "exile all graveyards". Split from `restrict` (#4734) |
| `combat_grant` | combat | grants a combat keyword or permission: flying, menace, trample, haste, lifelink, vigilance, reach, first strike, double strike, deathtouch, "can't be blocked", "can block an additional creature" |
| `animate` | combat | becomes a creature until end of turn: a creature land, a Vehicle, crew |
| `makes_blocker` | combat | creates creature tokens at instant speed |
| `value` | — | answers nothing; always alone |

`discard_payoff` (ADR 0126's amendment of 2026-10-06) says which
discarded cards a triggered row pays on, and what it pays for each one:

- `any`: every card its controller discards ("a card", "one or more
  cards"). Otherwise `types` lists the card types and subtypes it pays
  on, lowercase as printed (`["island", "pirate", "vehicle"]`); a card
  with any one of them on its type line matches. A payoff has one of the
  two, never both.
- `tokens`: tokens it creates for its controller per card (Mary Read's
  tapped Treasure).
- `counters`: +1/+1 counters it puts on its source per card (Marauding
  Mako).
- `damage_each_opponent`: damage its source deals to each opponent per
  card (Glint-Horn Buccaneer).
- `draws`: on an activated row that makes its controller discard, and on
  no other: cards the row draws on top of its own `draws` when a matching
  card is among the discarded, once however many match (Lord Windgrace's
  +2 and a land, #7242).

It rides on `ability_rows[i].purpose` with the rest of the row, so a
hidden hand card and a face-down permanent never carry one.

`landfall_payoff` ([#3072](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3072))
says what a "Landfall — Whenever a land you control enters" row pays its
controller for each land, as printed amounts:

- `draws`: cards its controller draws (Tatyova 1).
- `life_gain`: life its controller gains (Tatyova and Courser of
  Kruphix 1).
- `tokens`: tokens it creates for its controller (Tireless Tracker's
  Clue, Rampaging Baloths' Beast).
- `mana`: mana it adds, which empties at the end of the step (Lotus
  Cobra 1).
- `counters`: +1/+1 counters it puts on its source (Undergrowth
  Champion).
- `energy`: energy counters its controller gets (Architect of the
  Untamed 1).
- `damage_each_opponent`: damage its source deals to each opponent
  (Sabotender 1).
- `mills`: cards its controller mills (Icetill Explorer 1; Valakut
  Exploration's exile of its top card 1, #6790,
  [#6696](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6696)). Not a
  payoff; a bot counts it, with `draws`, against the cards left in its
  library.
- `mills_playable`: the cards `mills` counts are exiled and its
  controller may play them (Valakut Exploration, #7367). The library
  still loses them; a bot keeps them as it keeps a card it draws.
- `team_counters`, `team_subtype`: +1/+1 counters it puts on each
  creature its controller controls with that creature subtype, or on
  each one when `team_subtype` is absent (Avenger of Zendikar 1 on each
  `Plant`, [#6658](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6658)).
- `doubles_counters`: it doubles the +1/+1 counters on its source
  (Mossborn Hydra, [#7135](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7135)).
- `cost`: generic mana its controller may pay for each payout; the payout
  is had only if it is paid (Seer's Sundial 2, #7135).
- `land_subtype`: only a land with this subtype triggers the row
  (Titania, Nature's Force `Forest`, #7135). Never on
  `creature_enter_payoff` or `life_gain_payoff`.
- `creature_subtype`: only a creature with this subtype triggers the row
  (Coercive Recruiter `Pirate`,
  [#7317](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7317)). On
  `creature_enter_payoff` only.
- `token_power`, `token_toughness`, `token_keywords`: each token's printed
  body, when every token `tokens` counts is a creature with that one body
  (Omnath, Locus of Rage 5 and 5; Emeria Angel 1, 1 and `flying`,
  [#7684](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7684)).
  Keywords are lowercase and comma separated. All three are absent for a
  token that is not a creature, or when the board decides which token it is
  (Scute Swarm). A `token_power` of 0 is absent beside a `token_toughness`
  (Nesting Dragon's 0/2 Egg).

A payoff conditioned on the lands (Field of the Dead) declares none. It
rides on `ability_rows[i].purpose` like `discard_payoff`.

Where it rides:

- **`CardView.purpose`**: the spell's resolution, or a permanent's
  enters effect. On the hand, the battlefield, the command zone, the
  stack, and a face-up exile or graveyard card. Public on a
  card the viewer can see, and cleared with `ability_rows` for a viewer
  who cannot, so an opponent's hand card and a face-down object never
  carry one.
- **`modes.options[i].purpose`**: one bullet of a modal spell or
  ability (Farewell's "Exile all creatures."). A modal card declares its
  purposes here rather than on the card.
- **`alternative_costs[i].purpose`**: what the spell does when cast for
  that cost, where that differs from the card's own (overload turns
  Cyclonic Rift into a bounce sweep).
- **`activated_abilities[i].purpose`**: an activated row's own (a loot,
  Nevinyrral's Disk). It is no longer only on `any_player` rows.
- **`ability_rows[i].purpose`**: a triggered or activated row's, on the
  tile's row list (`death_payoff` on Blood Artist's trigger,
  `discard_payoff` on Mary Read and Anne Bonny's).

**`ability_rows[i].exert`** ([ADR 0130](decisions/0130-exert.md),
amendment of 2026-10-07) marks a triggered row as one of exert's:
`"linked"` on the "when you do" trigger linked to "You may exert this
creature as it attacks", and `"payoff"` on "Whenever you exert a
creature". Absent on every other row. The heuristic prices an exert by
these rows' purposes; a client may ignore it.

**`ability_rows[i].sacrifice_outlet`** (#6610) is `true` on an activated
row whose whole cost is sacrificing one creature, perhaps with life
("Sacrifice a creature:", Carrion Feeder). The server reads it off the
cost; it is bot data a client may ignore.

**`ability_rows[i].locks_opponents_on_your_turn`** (#6696) is `true` on
the static row "Your opponents can't cast spells during your turn"
(Dragonlord Dromoka, Grand Abolisher, Voice of Victory): every spell, on
its controller's turn, with no other condition. A narrower lock, or one
with a condition (Conqueror's Flail, only while attached), leaves it out.
It is bot data a client may ignore.

**`ability_rows[i].stops_deaths`**
([ADR 0241](decisions/0241-how-often-a-trigger-fires.md), amendment of
2026-12-23) is on a static row that sends creatures elsewhere when they
would die, or keeps their deaths from triggering anything:
`{ "whose": "all" | "opponents" | "yours", "nontoken_only"?: true }`.
`whose` is relative to the row's controller: Rest in Peace and
Hushbringer are `all`, Leyline of the Void and Kalitas `opponents`,
Forbidden Crypt `yours`. With `nontoken_only`, tokens still die. It is an
upper bound: a narrower clause ("black or red") is only in the label. A
row that acts on its own card alone does not carry it. This turn's effects
are `exile_if_creatures_die` and `exiled_if_it_dies` instead. Additive, `v`
unmoved, no snapshot change; a client may ignore it.

**`ability_rows[i].damaged_payoff`** (#7099) is `true` on a triggered row
that pays its controller whenever its own object is dealt damage (Boros
Reckoner, an enrage creature), and absent on a row that costs them (Jackal
Pup) or that only combat damage sets off. Additive, `v` unmoved, no snapshot
change; it is bot data a client may ignore.

**`ability_rows[i].discounts`** (#7614) is on a static row that makes its
controller's spells cheaper:
`{ "amount": 2, "type_words"?: "Creature", "color"?: "B", "min_power"?: 4, "colorless"?: true }`.
A spell matches when it has every part that is set; `type_words` are
space-separated type-line words, any one of which is enough, and
`colorless` (#8288) is a spell with no colour (Ugin, the Ineffable; a
devoid spell matches). The amount is
generic mana (CR 118.7a). Only a discount these fields say exactly is
declared (Goreclaw, Goblin Electromancer); any other row has the label
alone. **`purpose.affinity_for`** is a spell's own affinity (CR 702.41a):
the type word of the permanents that each take {1} off it ("Artifact").
**`landfall_payoff.mills_others`** is the cards a target player or each
opponent mills per land (Hedron Crab, Ruin Crab). What a cast costs now is
still the move's own cost. Additive, `v` unmoved, no snapshot change; a
client may ignore all three.

**`ability_rows[i].grants_keywords`** ([#7901](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7901))
is on a static row that gives other creatures keywords
(`StaticAbility.GrantsKeywords`, ADR 0242): `["lifelink"]` on Whip of
Erebos's "Creatures you control have lifelink.", on the card in hand as on
the battlefield. `keyword_grants` still says which creatures it reaches now.
Additive, `v` unmoved, no snapshot change; it is bot data a client may
ignore.

**`ability_rows[i].enters`** (#7637) is `true` on a triggered row that
triggers only as its own object enters ("When this creature enters", Gray
Merchant of Asphodel), so on a permanent already on the battlefield it is
spent. Additive, `v` unmoved, no snapshot change; it is bot data a client may
ignore.

**`ability_rows[i].host_trigger`** (#7669) is, on an Equipment's triggered
row, the event of the equipped creature it waits for: `"attacks"` (Sword of
the Animist) or `"combat_damage"` (Sword of Fire and Ice). The label says
only what the trigger does. The server reads it off the events the row
watches; it is absent on every other row, additive, and bot data a client
may ignore.
**`ability_rows[i].enters_treasures`** (#7871) is on an `enters` row: how
many untapped Treasures it is sure to make for its controller (Prosperous
Innkeeper `1`). A row that makes them tapped, that asks, targets or has a
condition, or that makes a number the board decides (Dockside
Extortionist) leaves it out. **`ability_rows[i].death_treasures`**
(judged84) is the same count on a death-payoff row: the untapped Treasures
it is sure to make each time it resolves (Pitiless Plunderer `1`).
**`ability_rows[i].chaos`** (#8337) is `true` on a plane's chaos ability
(CR 311.7): the triggered row the planar die's chaos face, or a resolving
"chaos ensues", triggers (Academy at Tolaria West's "discard your hand").
The server reads it off the events the row watches; it is absent on every
other row, additive, `v` unmoved, no snapshot change, and bot data a client
may ignore.
**`ability_rows[i].taps_artifacts`** is on a
static row that makes artifacts enter tapped, Treasures included: `"all"`
(Root Maze) or `"opponents"`, relative to the row's controller (Kismet,
Blind Obedience). Additive, `v` unmoved, no snapshot change; both are bot
data a client may ignore.

**`ability_rows[i].spent`** (#7619) is `true` on a triggered row of a
permanent on the battlefield that has had its one chance to trigger: it
triggers only as its object is cast, enters or is turned face up (Cloud of
Faeries, Ainok Survivalist). It is absent off the battlefield, and a face-down
permanent lists no rows, so it says nothing about one. Additive, `v` unmoved,
no snapshot change; it is bot data a client may ignore.

The modes and the offers are public with their labels, which say the
same thing in words, and hidden exactly when those are.

### Target entries (ADR 0126, amendment of 2026-10-08)

Additive, `v` unmoved, no snapshot change. Every amount above is the
**controller's**. `targets` says what happens **to each target** the
statement names, one entry per target clause, so a card whose value
depends on whom it is aimed at can say so: "Target player draws two
cards" gives two cards to whoever the move picks, which may be an
opponent.

```json
"purpose": {
  "targets": [{"slot": 0, "draws": 2, "life_loss": 2}]
}
```

| Field | Meaning | Example |
|---|---|---|
| `slot` | the target clause the entry describes, its index in the statement this `purpose` rides on (the card's own clause list, a mode's, an alternative cost's or an ability row's). It is the `slot` a move's `targets[i]` names, and on a modal cast `targets[i].mode` says which chosen bullet's statement that is. Always sent | 0 |
| `draws` | cards the target player draws | Sign in Blood 2 |
| `draws_is_x` | the target player draws the announced X ([#7959](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7959)); `draws` is then absent | Blue Sun's Zenith, Braingeyser |
| `discards` | cards the target player discards on resolution | Prismari Command's loot 2 |
| `extra_turns` | extra turns the target player takes after this one (CR 500.7); a bot aims it at itself ([ADR 0188](decisions/0188-skipped-turns-and-turn-bound-effects.md) Decision 10, #3566) | Time Warp 1, Time Stretch 2 |
| `tokens` | tokens the target player creates | Prismari Command's Treasure 1 |
| `life_gain` | life the target player gains | |
| `life_loss` | life the target player loses (not damage) | Sign in Blood 2 |
| `life_loss_per_controlled` | the target player loses 1 life for each permanent of this lowercase subtype the row's controller controls, counted as it resolves ([#7584](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7584)); `life_loss` is then absent | Ishkanah, Grafwidow `"spider"` |
| `damage` | damage dealt to the target, player or permanent | Lightning Bolt 3 |
| `damage_is_x` | the damage dealt to the target is the announced X (#1944); `damage` is then absent | Chandra, Awakened Inferno's −X |
| `damage_divided_evenly` | beside `damage_is_x`: the X is divided evenly, rounded down, among every target the move names, so each takes X divided by their number, and none at all with more targets than X ([#7960](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7960)) | Fireball |
| `damage_per_tapped` | the damage dealt to the target is this many times the number of permanents the cast's "tap any number" cost taps, the length of its `teamwork_ids` (#3961); `damage` is then absent | Burn at the Stake 3 |
| `damage_kicked` | the damage dealt to the target instead of `damage` on a cast that pays the card's one optional cost, its kicker (#7780); absent when the kicker adds no damage | Burst Lightning 2, kicked 4 |
| `reanimates` | the spell puts the picked graveyard card onto the battlefield under its caster's control (#3161); the bot prices the pick as the permanent it becomes, whoever owns the graveyard | Reanimate, Animate Dead |
| `lesser_power` | beside `reanimates`: the picked creature card's power must be less than the row's source's ([#7331](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7331)) | Mirko, Obsessive Theorist |
| `reanimates_for_turn` | beside `reanimates`: the returned card gains haste and is exiled at the beginning of the next end step ([#7901](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7901)). A bot prices the pick as the creature it is for one turn, as unearth is priced | Whip of Erebos |
| `exiles` | the effect exiles the picked graveyard card (#4559); the bot prices the pick by what the exile takes away, its own card as one its graveyard loses and an opponent's as one their recursion loses | Lion Sash, Scavenging Ooze |
| `exile_grows` | beside `exiles`: `"permanent"` or `"creature"`, the card type an exiled pick must have for the effect to put a +1/+1 counter on its source (#4559); absent when the exile grows nothing | Lion Sash `"permanent"`, Scavenging Ooze `"creature"` |
| `exile_counter_at` | beside `exiles`: the mana value an exiled pick must reach for the effect to put a +1/+1 counter on the token it makes ([#6763](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6763)); absent when the pick's mana value changes nothing | Summoner's Sending 4 |
| `exile_lends` | beside `exiles`: the exiled card's activated abilities are lent to permanents of the row's controller while it stays exiled (ADR 0155, [#7588](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7588)), an object: `cards`, the type a pick must have to lend (`"creature"` or `"land"`; absent when every pick lends); `to`, the permanents that gain them (`"source"`, `"foods"`, `"creatures"` or `"countered_creatures"`); `new`, how many more such permanents the same effect makes. Absent when the exile lends nothing | Hazel's Brewmaster `{cards: "creature", to: "foods", new: 1}`, Myr Welder `{to: "source"}` |
| `returns` | what the target's **controller** is given when the target is removed (#2679), or when a target spell is countered (#7977), an object below; absent when nothing comes back | Rapid Hybridization's 3/3, Swan Song's 2/2 Bird |
| `phases_out` | `true` when the clause phases the picked permanent out until its controller's next untap step (CR 702.26, [#6788](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6788)). A bot prices the pick by the turns it is gone, not as removal. Only on a clause that can pick a permanent, beside no other change to it | Teferi, Master of Time's −3 |
| `flickers` | `true` when the clause exiles the picked permanent and returns it to the battlefield (CR 400.7, [#7086](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7086)). A bot prices the pick as removal only on a token, which can't come back (CR 111.7). Only on a clause that can pick a permanent, beside no other change to it | Eldrazi Confluence's second mode |
| `makes_token_copy` | `true` when the clause creates a token for its controller that is a plain copy of the picked permanent (CR 707.2, [#7575](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7575)), so it is legendary when that permanent is, and the legend rule (CR 704.5j) takes it from a player who already has one. Also on the red "copy with haste" spells, whose exception only adds haste, an end-step sacrifice or exile, or the artifact type, and on Aggressive Biomancy, whose copies only gain an ability ([#8072](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8072)). Absent on a copy with any other exception, and on a modal card's mode. Only on a clause that can pick a permanent, beside no other change to it | Stolen Identity, Rite of Replication, Electroduplicate |
| `taps` | `"tap"` when all the clause does to the picked permanent is tap it, `"tap_or_untap"` when its controller chooses ([#7627](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7627)). A bot prices the pick by the block or the attack the tap stops, not as removal. Only on a clause that can pick a permanent, beside no other change to it | Gustcloak Cavalier `"tap"`, Merrow Reejerey `"tap_or_untap"` |
| `sacrifices` | the kind of permanent the picked player sacrifices one of, of their choice ([#7629](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7629)). A bot prices the player by the permanent that costs them least. Only on a clause that can pick a player | Archon of Cruelty `"creature or planeswalker"` |
| `flickers_later` | `true` when the clause exiles the picked permanent and returns it at a later step, not at once ([#7877](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7877)). A bot prices the pick by the turns it is gone, and a token, which never comes back (CR 111.7), as removal. Only on a clause that can pick a permanent, beside no other change to it (`flickers` included) | The Eternal Wanderer's +1 |
| `copies` | `true` when the clause copies the picked spell or ability on the stack for the row's controller (CR 707.10, [#6758](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6758)). A bot prices the pick by what the copy does, not as a counter of its own spell. Only on a clause that picks from the stack, beside no other change to it | Stella Lee, Twincast, Strionic Resonator |
| `threatens` | `true` when the row's controller gains control of the picked permanent until end of turn, untaps it and gives it haste ([#7025](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7025)). A bot prices the pick by what it does for the bot this turn, not as removal | Act of Treason, Coercive Recruiter |
| `to_hand` | `true` when the clause puts the picked graveyard card, or a duplicate of it, into the row's controller's hand ([#7071](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7071)). A bot prices the pick by what the card is worth in its hand, whoever owns the graveyard | Bind to Secrecy |
| `returns_within_experience` | `true` when the clause puts the picked graveyard card onto the battlefield if its mana value is at most its controller's experience counters, and into their hand otherwise ([#6699](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6699)) | Meren of Clan Nel Toth |
| `casts_free` | `true` when the row's controller may cast the picked graveyard card free as the ability resolves ([#6699](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6699)). A bot prices the pick by what the spell does | Diluvian Primordial |
| `casts_this_turn` | `true` when the row's controller may cast the picked graveyard card this turn, paying for it ([#6699](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6699)). Worth nothing to a bot that cannot pay | Dire Fleet Daredevil |
| `animates` | `true` when the clause makes the picked permanent a creature until end of turn whose power and toughness are `pump`'s, with `pump`'s keywords ([#6665](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6665)). `pump` then carries the new creature's size, not an addition to one. Only beside `until_end_of_turn` `"benefit"`, on a clause that can pick a permanent. A bot prices the row by the attack the animated permanent makes | Llanowar Loamspeaker, with `pump` `{"power": 3, "toughness": 3, "keywords": ["haste"]}` |
| `until_end_of_turn` | `"benefit"` or `"harm"`: which way a change to the picked permanent that ends with the turn cuts for that permanent's controller (#4302). A bot aims a benefit at its own permanent and a harm at an opponent's, and prices it by what it does this turn | Heliod, Sun-Crowned's lifelink `"benefit"`, Vilis's -1/-1 `"harm"` |
| `pump` | that change in printed amounts, beside `until_end_of_turn`: `power` and `toughness` added (negative for a harm), the `keywords` a benefit grants (`protection` for protection from a quality chosen at resolution), and `cant_be_blocked: true` for "can't be blocked this turn" (#4312), and `cant_block: true` for a harm's "can't block this turn" ([#4977](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4977)), which an opt-in bot price (`PriceCantBlock`) reads as the attack it opens before blockers rather than as removal; `one_of` on a benefit for "gains your choice of" these keywords (#7554, Golem Artisan); absent for an amount counted at resolution (+X/+X) with nothing else printed. A spell or a mode declares the same entry (#4312). Beside a `lasting` `"benefit"` and no `until_end_of_turn` it is the +1/+1 and keyword counters the change puts on the pick ([#8250](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8250)) | Heliod `{"keywords": ["lifelink"]}`, Vilis `{"power": -1, "toughness": -1}`, Rogue's Passage `{"cant_be_blocked": true}`, Daring Discovery `{"cant_block": true}`, Giant Growth `{"power": 3, "toughness": 3}`, Gift of the Viper `{"power": 1, "toughness": 1, "keywords": ["reach", "deathtouch"]}` |
| `lasting` | `"benefit"` or `"harm"`: which way a change to the picked permanent that does not end with the turn (a counter, a type) cuts for that permanent's controller ([#6757](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6757)). A bot reads an opponent's item that declares a benefit on its creature as no removal threat; never beside damage, an exile or a removal's gift. A bot prices its own pick with one as a mark, not as removal ([#7635](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7635)) | Omo, Queen of Vesuva's everything counters `"benefit"` on both slots; Bounty Board's bounty counter `"harm"` |
| `pump_power_is_x`, `pump_toughness_is_x` | beside a `"benefit"`: the power, or the toughness, the change adds is the spell's or ability's announced X, the move's `x_value` ([#4976](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4976)). `pump` then carries no amount on that side, and is absent when nothing else is printed. An X the text counts at resolution ("where X is the number of Elves") sends neither | Tyvar's Stand both, with `pump` `{"keywords": ["hexproof", "indestructible"]}`; Hatred `pump_power_is_x` alone |
| `bites` | the picked creature deals damage equal to its power to the move's picks in the other slots, and is that damage's source ([#6700](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6700)); declared on the biter's slot. A bot prices the other pick by the biter's power, deathtouch and the recipient's protection (CR 702.16e), and the biter as unharmed | Bite Down's slot 0 `true` |
| `biter_counters` | beside `bites`: the +1/+1 counters the biter gets before it bites ([#8308](https://github.com/krakenhavoc/cmd_and_ctrl/issues/8308)), so a bot prices the bite at the grown power | Archdruid's Charm's second bullet, slot 0 `1` |

`returns` holds printed amounts, each omitted when zero:

| Field | Meaning | Example |
|---|---|---|
| `creature_tokens` | creature tokens the target's controller creates | Rapid Hybridization, Beast Within, Stroke of Midnight 1 |
| `token_power`, `token_toughness` | each such token's printed power and toughness | 3 and 3; Stroke of Midnight 1 and 1 |
| `life_equal_to_power` | the target's controller gains life equal to the target's power, counted at resolution | Swords to Plowshares |
| `lands` | land cards the target's controller may put onto the battlefield | Path to Exile, Assassin's Trophy 1 |
| `lands_untapped` | how many of those enter untapped | Assassin's Trophy 1 |
| `face_down` | face-down 2/2 creatures the target's controller puts onto the battlefield (a manifest, a manifest dread; [#6724](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6724)) | Reality Shift, Unwanted Remake 1 |
| `draws` | cards the target's controller draws for it ([#7977](https://github.com/krakenhavoc/cmd_and_ctrl/issues/7977)) | Arcane Denial 2 |
| `treasures` | Treasure tokens the target's controller creates (#7977) | An Offer You Can't Refuse 2 |

Every amount but `slot` is omitted when zero, and `targets` is absent
when there are none. A clause with no entry says nothing about its
target. A `purpose` holding only `targets` is still sent. The server
refuses at boot an entry whose `slot` is not one of its statement's
clauses, one that names a slot twice or says nothing, a player amount on
a clause that cannot target a player, and `damage` on a clause that can
target neither a player nor a permanent, and a `returns` on a clause
that cannot target a permanent or a spell (a counter's clause may carry
one since #7977: Swan Song's Bird, Arcane Denial's cards), creature tokens with no printed
toughness, or more untapped lands than lands. An amount is the printed
number: Blaze's X declares no entry. `damage_to_creature` above stays
for a row whose target is picked later, where no move names it.

## An equip row says it is one (#2449, 2026-10-07)

Additive, `v` unmoved.

- **`equip: true` on an `activated_abilities[i]` row** that is a CR
  702.6 equip ability: the row `effects.EquipAbility` builds, the same
  bit Leonin Shikari reads (#1208). Absent on every other row.

It is bot data. A bot's policy reads it to tell an equip from any other
"target creature you control" row, because moving an Equipment between
two of its own creatures buys only what the new host gains, and a free
equip priced like a pump was moved back and forth forever (#2449). The
client does not read it. Public with the row.

## Reconfigure rows identify both halves (#4321, 2026-10-25)

Additive, `v` unmoved. `reconfigure: true` on an activated ability row
copies the engine's reconfigure flag. Both the attach and unattach rows
carry it; the attach row names a target and the unattach row names none.
It is public bot data, like `equip`, and absent on other rows. The client
carries the optional field without using it. Reconfigure stays distinct
from equip, including for effects that change equip timing.

## A Class's level row says what the level adds (#7080, 2026-12-21)

Additive, `v` unmoved.

- **`level_adds` on an `activated_abilities[i]` row** that is a Class's
  "{cost}: Level N" (CR 716.2a): the declared `purpose` of each triggered
  ability the card gates at exactly level N
  (`game.ClassLevelPurposesPtr`). Gourmand's Talent's "{2}{G}: Level 2"
  carries `{fires: "life_gain", once_per_turn: true, tokens: 1,
  creature_tokens: 1, creature_token_power: 3, creature_token_toughness:
  3}`. Absent on every other row, and when the level's abilities declare
  no purpose.

It is bot data: a gated ability is not one of the permanent's rows until
its level is reached, so this is where a policy reads what the level-up
buys. The client does not read it. Public with the row.

Since #7080's second slice, a "When this Class becomes level N" trigger
is in its level's `level_adds` too, with `fires: "becomes_level"`: Wizard
Class's "{2}{U}: Level 2" carries `{fires: "becomes_level", draws: 2}`.
Gourmand's Talent's "{3}{G}: Level 3" carries `{fires: "life_gain",
once_per_turn: true, team_counters: 1}`.

Since its third slice, a level's "whenever you cast" trigger is there with
`fires: "you_cast"` and `cast_spells` (`instant_or_sorcery`,
`noncreature`, `legendary`, or absent for any spell): Stormchaser's
Talent's "{5}{U}: Level 3" carries `{fires: "you_cast", cast_spells:
"instant_or_sorcery", tokens: 1, creature_tokens: 1, …}`.

Since its fourth slice (2026-12-23), `level_adds` also carries what some
statics of the level do: `treasure_extra_mana` (Alchemist's Talent's level
2) and `extra_land_drops` (Druid Class's level 2). A second field on the
same row, **`level_anthems`**, lists each declared anthem the level turns on
in `anthems`' shape (`{power, toughness, creatures}`), with the creatures it
would reach now: Paladin Class's level 2, Caretaker's Talent's level 3,
Ninja Teen's level 2. Absent when the level has none and off the
battlefield.

## A self-untap row says it is one (#2500, 2026-10-08)

Additive, `v` unmoved.

- **`untap_self: true` on an `activated_abilities[i]` row** whose whole
  effect is untapping its own source: Basalt Monolith's "{3}: Untap",
  Grim Monolith's "{4}: Untap". Declared by hand on the card file
  (`game.ActivatedAbility.UntapSelf`). Absent on every other row.

It is bot data. With the source's `mana_abilities` on the same card, a
policy can tell a self-untap that nets mana from one that only trades it,
and the heuristic prices the latter below passing so a Monolith is not
untapped in a loop (#2500). The client does not read it. Public with the
row.

## Schema evolution rules

- **Breaking changes** bump `v` and require updating both server and client
  in lockstep. Keep breaking changes rare.
- **Additive changes within a version** (new optional fields, new error
  codes) are allowed and do not bump `v`. Readers ignore unknown fields.
- **Removing a field** is always breaking. Don't do it without a `v` bump.
- **`omitempty` on a numeric or boolean field is a trap.** Go's zero value
  is indistinguishable from "unset" on the wire, so `omitempty` silently
  deletes a meaningful `0` / `false`. Only use it where the zero genuinely
  carries no information. Emitting such a field *more* often — dropping
  `omitempty`, or widening it from a Go zero-check to a real condition — is
  **not** breaking and does not bump `v`, because readers already fall back
  to the zero value for an absent field. Narrowing it is breaking.
  `battle_x` / `battle_y` (#29) are the worked example: they now go out for
  every battlefield card and no others, so "absent" states a fact about the
  zone instead of accidentally encoding two different things.
- Each version of this document lives at `docs/protocol.md`; previous
  versions are preserved in git history and can be retrieved by commit hash
  when diagnosing issues with old deployments.

---

## References

- RFC 6455 — The WebSocket Protocol
- [ADR 0001 — WebSocket library](decisions/0001-ws-library.md)
- [ADR 0011 — Mana pool, cost model, and auto-tapper](decisions/0011-mana-pool-and-auto-tapper.md)
- [ADR 0012 — Continuous effects + layer system (CR 613)](decisions/0012-layer-system.md)
- Sprint S03 — [action protocol + state deltas](https://github.com/krakenhavoc/cmd_and_ctrl/issues/3)
- `server/internal/protocol/` — Go source of truth for wire types
- `server/internal/actions/` — action type catalog and dispatch
