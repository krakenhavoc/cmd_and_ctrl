package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/decisionlog"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/model"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/botarena"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/gamestally"
)

// arena.go is `boteval arena`: N headless bot-vs-bot games and the
// report block ADR 0052 asks every Part 2 PR to carry.
//
// The subcommand's job is resolution and artifacts — turning flags
// and environment into a botarena.Config, and turning the results
// into files somebody can read next week. The playing is all in
// internal/botarena.
//
// Artifacts go under <out>/<RFC3339 start>/, one directory per run,
// so two runs never overwrite each other and a directory listing is a
// history:
//
//	summary.json   the whole Summary, machine-readable
//	summary.md     the report block, for pasting into a PR
//	games.jsonl    one full GameResult per line, WRITTEN AS EACH GAME
//	               ENDS (a ten-game model run is an hour; a harness
//	               that writes nothing until the end is one a Ctrl-C
//	               destroys). OPERATOR-ONLY: a stalled game carries a
//	               dump of every seat's legal moves, so the file names
//	               castable cards in all four hands.
//	decisions/     per-game decision logs, when --decision-log is on
//	replays/       per-game replay JSONL, when --replays is on — and
//	               games/ and restore/ beside it, which ws.Room writes
//	               off the same root
//
// The run directory is 0700 and games.jsonl is 0600, the modes ADR
// 0052 gives the decision log, because they hold the same class of
// aggregated hidden information.

// localDefaultMaxThink mirrors cmd/server/main.go. A self-hosted
// model cannot answer a Commander window in the tier's 2s default, so
// a run against a local endpoint that did not say otherwise would
// measure nothing but timeouts — every window falling back to the
// heuristic under the model tier's name.
const localDefaultMaxThink = 20 * time.Second

// arenaFlags is the parsed command line. It is its own type, and
// parsing is its own function, so that the resolution rules (env
// fallbacks, the local think default, deck/seat arity) are testable
// without a model endpoint or a 600 MiB dump.
type arenaFlags struct {
	// seats are the contestants, one per chair: a tier, or the
	// arena-only heuristic-baseline (ADR 0126 §1). Deck and Name are
	// filled in by config.
	seats    []botarena.SeatSpec
	decks    []string
	names    []string
	games    int
	seed     uint64
	rotate   bool
	lockstep bool // one goroutine, seat by seat: botarena.Config.Lockstep (#1503)
	turns    int
	life     int
	wall     time.Duration
	stall    time.Duration
	maxThink time.Duration
	// think and maxTokens are the thinking experiment (#2196): the
	// model seats think before they answer, with this reply budget.
	think     bool
	maxTokens int
	// temperature is the model seats' sampling temperature; nil sends
	// none.
	temperature *float64
	// blockGrace is the declare-blockers hold. 0 or less is OFF; see
	// config, where it has to be spelled negative for the arena.
	blockGrace time.Duration
	// minThink is the runner's MinThink; 0, the default, is no pacing.
	minThink  time.Duration
	modelID   string
	frontier  string
	endpoint  string
	out       string
	decLog    bool
	decMode   string
	decMaxMiB int64
	replays   bool
	dump      string
	note      string
	printMD   bool
	printJSON bool
	autopass  bool
	pressure  bool
	// oracleText installs the dump's Oracle text as game.OracleRulesText,
	// as cmd/server does (#7942).
	oracleText bool
	// planechase turns the table's Planechase option on (ADR 0216), with
	// the dump's planar rows as the communal planar deck.
	planechase bool
	// format is the table's format (--format), "" for Commander.
	format string
	// twoHeadedGiant plays every game as a Two-Headed Giant table
	// (ADR 0248, #8521): --seats' first two specs one team, the last two
	// the other.
	twoHeadedGiant bool
	// archenemy is the table's Archenemy option (ADR 0231): 0 off, -1 a
	// random seat, 1..seats the chair that plays the archenemy, with the
	// dump's schemes as its scheme deck.
	archenemy int
	// emperor plays every game as an Emperor table (ADR 0250, #8523).
	emperor bool
	// star plays every game as a Star table (ADR 0252, #8524).
	star bool
	// emperorTeamSize and emperorTeams are an Emperor run's layout (CR
	// 809.6, ADR 0250 §12); zero is two teams of three.
	emperorTeamSize, emperorTeams int
	// tally is --no-tally and --tally-dir: where the run's games are
	// counted (#8662).
	tally tallyFlags

	// needsModel and needsIndex are conclusions parse drew, kept so
	// the caller does not re-derive them.
	needsModel bool
	needsIndex bool
	// thinkDefaulted records that a default deadline was applied (the
	// local 20s, or 120s on a --think run), so the run can say so out
	// loud exactly once.
	thinkDefaulted bool
}

func parseArenaFlags(args []string, out io.Writer) (*arenaFlags, error) {
	fs := flag.NewFlagSet("arena", flag.ContinueOnError)
	fs.SetOutput(out)
	seats := fs.String("seats", "", "comma-separated contestants, one per chair: a tier, heuristic-baseline (the heuristic frozen before S66), heuristic-rampcurve (today's heuristic with #5084's ramp curve for a land search that sacrifices its source on), heuristic-sourcecounters (today's heuristic with #5083's pricing of a row's +1/+1 counter on its own source on), heuristic-freespecials (today's heuristic letting a special action spend a held answer's mana), heuristic-shieldlifeonly (today's heuristic holding a shield against lethal life damage alone), heuristic-millsfree (today's heuristic taking a you-may-mill prompt or a self-mill row whatever its library holds), heuristic-lifeproxystack (today's heuristic adding the life-payment proxy on top of a declared payoff), heuristic-threatenremoval (today's heuristic pricing a threaten as removal), heuristic-blindswap (today's heuristic taking an offer at the value of the new thing alone), heuristic-idlefree (today's heuristic leaving a free team counter or a recurred sacrifice unused), heuristic-noclampdraws (today's heuristic pricing Skullclamp's equip onto a creature it kills at its old price, as before #3615 judged19), heuristic-tappedrocksac (today's heuristic charging a tapped mana rock its own row sacrifices at its tapped value, as before #7149), heuristic-clampanyhost (today's heuristic pricing a clamp's equip onto a creature it does not kill at the flat price, as before #7146), heuristic-playerpickharm (today's heuristic pricing a player pick as plain harm to the opponent, whoever gains, as before #7148), heuristic-killfreetax (today's heuristic counting every creature in an all-in swing whatever the defending seat's attack tax and the window's attack offers, as before #7121), heuristic-sweepsfreesaves (today's heuristic pricing its own destroy or damage sweep as if an opponent's free save, Selfless Spirit, kept nothing, as before #7123), heuristic-landuntapsasremoval (today's heuristic pricing an ability that untaps target lands, Magus of the Candelabra, with its opposing land picks as removal, as before #7134), heuristic-nolandrefunds (today's heuristic planning a turn as if a spell that untaps lands, Frantic Search, gave no mana back, as before #6767), heuristic-drawspastnextturn (today's heuristic drawing a library that covered the next turn's clock under it, as before #7174), heuristic-stealsdoomed (today's heuristic stealing from the opponent it kills this turn), heuristic-owncastlifefree (today's heuristic not counting the life its own Teval takes for a cast), heuristic-preconrowsflat (today's heuristic pricing an exile of an enchanted creature flat and a land put from hand without one in hand), heuristic-blindpicks (today's heuristic aiming a trigger's or a copy's damage without the damage beside it), heuristic-unusedrows (today's heuristic pricing Kuldotha Forgemaster, Dauthi Voidwalker, Eladamri, Korvecdal, Lobelia and Marshland Bloodcaster at the flat activation price), heuristic-blockerpick (today's heuristic answering a blocker of its attacker with a removal card whatever its best held pick is worth, as before #6767's blocker slice), heuristic-doomblockers (today's heuristic pricing a pick at a blocker of its attacker that combat kills at nothing even when removing it saves the attacker or lets a trampler's lethal damage through, as before #6767's fix to #7099), heuristic-opensonstack (today's heuristic casting held removal for the attack its pick opens with its own spell still on the stack, as before #6767's stack slice), heuristic-freefights (today's heuristic taking a may-fight prompt as free value and Summoner's Sending's exile without its counter, as before #6763), heuristic-idlefreevalue (today's heuristic leaving Steel Overseer's free end-step tap at the flat price and a haste Equipment off a summoning-sick creature, as before #7150), heuristic-copypickflat (today's heuristic pricing a trigger's pick among its own permanents for a token copy, Satya's or Hazel's, at the flat own-permanent price, as before #3615 judged22), heuristic-walkerkillnet (today's heuristic pricing damage that kills an opposing commander planeswalker at what the commander's return leaves, as before #7296), heuristic-switchpickflat (today's heuristic pricing a power and toughness switch's targets, Inversion Behemoth's, at the flat prices, as before #7295), heuristic-impulsepickraw (today's heuristic pricing a 'you may play it this turn' pick, Florian's, at the tutor price whether or not it can play the card, as before #7294), heuristic-walkershareonly (today's heuristic with a block that keeps its planeswalker alive priced by the share of loyalty it keeps), heuristic-equipfollowsentry (today's heuristic moving its Equipment off an attacker onto a creature that just entered), heuristic-doomedtapwaits (today's heuristic holding a tap row of a permanent the stack is about to destroy until the stack resolves), heuristic-deathtokensfree (today's heuristic with a block that kills an attacker paid in full, whatever tokens its death makes), heuristic-clampdeathblind (today's heuristic with a block that ignores the cards a clamped blocker's death draws), heuristic-blocksweepblind (today's heuristic with a block that ignores the sweeper it will cast next turn), heuristic-pumpcountersflat (today's heuristic pricing a counter at an opponent's Overrun or Dread Return at its mana value, as before #7203), heuristic-nosalvage (today's heuristic pricing Pongify at its own creature that an opponent's removal on the stack already takes at the creature lost, as before #7206), heuristic-salvageoveranswer (today's heuristic salvaging its own commander the stack takes, Pongify at it, while it holds a counter castable at that removal, as before #7324), heuristic-blindpunishers (today's heuristic pricing an each-player draw, Folio of Fancies, without the life its own per-draw punishers, Scrawling Crawler, take from the opponents, as before #6724), heuristic-nopayoffengines (today's heuristic pricing removal at an opposing creature-enter or cast payoff, Purphoros or Guttersnipe, by its body alone, as before #7211), heuristic-commandercap (today's heuristic capping removal at an opposing commander at its tax and one turn of its combat power, whatever engine it is, as before #7212), heuristic-dorksattack (today's heuristic attacking with a mana creature whatever casts its mana pays for this turn, as before #7191), heuristic-saversattack (today's heuristic attacking with Mother of Runes and every creature whose {T} saves one, as before #7538), heuristic-counteroffersfree (today's heuristic taking an opponent's Orzhov Advokist or Noble Heritage counters by their counters alone, whatever attacks the rider bars), heuristic-grantsanywhere (today's heuristic pricing a pump or evasion grant by its attack at every seat, whether or not its creature can still attack there once the grant is paid); also heuristic-fixedlife (today's heuristic reading its chump and danger life bars as totals tuned for 40 life whatever the table started on, as before #7192), and heuristic-fixedreserve (today's heuristic keeping a body home under 25 life whatever the table started on, as before #7192's reserve slice); also heuristic-ownremovalflat (today's heuristic pricing an undeclared destroy or exile row's pick of its own permanent, Seal of Cleansing at its own Arcane Signet, at the flat own-permanent price, as before #3615 judged27); also heuristic-castignoresward (today's heuristic casting at an opponent's permanent whose ward it cannot pay after the cast, Pongify at Hulking Raptor, as before #3615 judged27); also heuristic-sparerockdearest (today's heuristic cashing in a mana rock once its other sources cover the hand's single dearest card, even with a mana rock in hand to cast, as before #7276), heuristic-handrockanycast (today's heuristic holding a spare mana rock for any castable mana rock in hand, even one that makes less mana, as before #7412), heuristic-ownfightflat (today's heuristic fighting two of its own creatures with no payoff for the damage, Wayta at Pantlaza, as before #7274), heuristic-enrageunread (today's heuristic reading an 'Enrage:' row as no payoff for Wayta's fight, and fighting at the flat price under one, as before #3615 data41), heuristic-ownflickerflat (today's heuristic pricing a flicker of its own permanent flat, Eldrazi Confluence at its own tapped Endbringer, as before #7274), heuristic-idlekeywordgrant (today's heuristic granting its own creature first strike after its combat, Boros Reckoner in main 2, as before #7274), heuristic-fuelprintedonly (today's heuristic pricing a card in hand a cost would spend by its own purpose alone, Cyclonic Rift by its single-target bounce, as before #7204), heuristic-overkilluncapped (today's heuristic charging an all-in attacker for every point past the kill, uncapped), heuristic-opptopflat (today's heuristic leaving the card on top of an opponent's library unpriced when it orders it, as before #3615 judged38), heuristic-lookattopflat (today's heuristic leaving a look_at_top order unpriced, so Ponder or Spy Network leaves the order alone, as before #3615 data52), heuristic-keeponeflat (today's heuristic pricing a keep-one-of-each sweep, Liliana, Dreadhorde General's −9, as half of every permanent, as before #3615 judged37), heuristic-equipascreature (today's heuristic keeping the ordinary price of an equip by an Equipment that is itself a creature and falls off at once, as before #3615 judged37), heuristic-fightbulletflat (today's heuristic pricing a modal fight bullet's other pick as removed whatever the powers, as before #7456); also heuristic-heldcounterblind (today's heuristic putting Omo's second everything counter on a land that already has one, as before #7536), heuristic-rockfundsnothing (today's heuristic pricing a late mana rock in a turn plan below zero even when the plan's other cast spends its mana, as before #7484), heuristic-shockpaysblind (today's heuristic paying a shockland's life for a hand card whose spell has no target, as before #3615 judged36), heuristic-clamptokenbody (today's heuristic charging a token Skullclamp kills its whole body, as before #7364), heuristic-tapxflat (today's heuristic pricing Myr Battlesphere's tap-X pick flat, so it taps no Myr, as before #7365), heuristic-counterbulletflat (today's heuristic pricing a modal +1/+1 counter bullet at an opponent's creature as removal, Dromoka's Command's counter on their creature, as before #7347), heuristic-replacementlisted (today's heuristic taking the listed order on a damage replacement-order prompt, two Giselas doubling before halving, as before #7460), heuristic-playerbulletdamage (today's heuristic pricing a modal life-gain bullet's player pick as damage, Inscription of Abundance's life at an opponent, as before #7451), heuristic-payuntapped (today's heuristic paying Mana Vault's upkeep {4} to untap a Vault already untapped, as before #7425), heuristic-handswapblind (today's heuristic exiling a full hand for Wheel of Potential's three cards, as before #7530), heuristic-destroyrestnone (today's heuristic keeping nothing from Duneblast's \"choose up to one creature; destroy the rest\", as before data51), heuristic-clashtop (today's heuristic leaving every card it reveals in a clash on top of its library, as before data51), heuristic-specialoverramp (today's heuristic suspending Watcher of Hours over Arcane Signet the mana can't pay beside it, as before judged46), heuristic-ninjaholdopen (today's heuristic holding a Ninja for ninjutsu only beside an attacker some opponent cannot block at all, not one its blockers would only die blocking, as before #7352), heuristic-casualtynocopy (today's heuristic pricing a casualty cast without the copy it makes, as before #7719), heuristic-freeexileself (today's heuristic leaving a row that exiles its own source from the battlefield uncharged for that source, as before #3615 judged44), heuristic-preventshieldharm (today's heuristic pricing a prevention shield's pick of an opponent's permanent, or of an opponent, as harm by its threat, as before #7448), heuristic-destroyreadscost (today's heuristic reading a destroy row's cost as something it does to its pick, so Seal of Cleansing's sacrifice cost keeps an indestructible pick priced, as before #3615 judged42), heuristic-freecreaturesac (today's heuristic leaving a nontoken creature's own undeclared self-sacrifice row, Whisperwood Elemental's, uncharged for the creature, as before #3615 judged42), heuristic-countpickflat (today's heuristic pricing a target-opponent pick whose X counts what that opponent controls, Carpet of Flowers' Islands, at the ordinary target price, as before #3615 judged41), heuristic-untapuntapped (today's heuristic pricing an untap row's pick of a permanent already untapped, Kiora's Follower at an untapped Chasm Skulker, at the flat activation price, as before #3615 judged39), heuristic-modepickdamage (today's heuristic pricing an undeclared bullet's player pick on a modal row declared value as damage, Survivor's Med Kit's RadAway at the leader, as before #7421), heuristic-noshroudwindow (today's heuristic keeping the instant bar on removal aimed at a creature an equip on the stack is about to give shroud or hexproof, as before #3615 judged33), heuristic-equipleavesfresh (today's heuristic letting a haste Equipment move off a creature that entered this turn before the attack, as before #3615 judged33's second fix), heuristic-racekeepsextras (today's heuristic keeping every creature outside a committed race's swing home, even one that can't block and nothing blocks, as before #3615 judged40), heuristic-zeroxdamage (today's heuristic pricing an X-damage row with no counters to pay X by its targets, as before #3615 judged40's second fix), heuristic-doomedcastbody (today's heuristic pricing a creature cast its own Marauding Raptor kills as it enters as if the body stays, as before #3615 judged44's #7461 fix), heuristic-flatleaderboost (today's heuristic giving the threat leader the whole removal boost however small or large its lead, as before #7213), heuristic-activatenow (today's heuristic taking a free instant-speed activation that gives nothing usable this turn in its own main phase, as before #7217), heuristic-lostkeepscards (today's heuristic with its creature cards kept home when the next swing kills either way), heuristic-declinedrawsfree (today's heuristic with a declined land offer's draw unread), heuristic-walkerlandsflat (today's heuristic with a planeswalker's cast priced by its body and loyalty alone), heuristic-clampequipped (today's heuristic charging the creature a clamp kills the keywords and pump its own Equipment grants, as before #7243), heuristic-clamptempkept (today's heuristic charging a clamped creature for the keywords it has only until end of turn), heuristic-clampwholeloss (today's heuristic charging a clamped creature its whole body and a card spent), heuristic-clampdeathsfree (today's heuristic giving no credit for a clamp's draws when its host goes to a sacrifice), heuristic-impulsenomana (today's heuristic pricing an impulse as a whole card while a land drop is open, with no mana to cast it), heuristic-librarypickflat (today's heuristic pricing a library look's pick into hand by its worth on the board), heuristic-tutorflat (today's heuristic pricing a tutor's pick without reading the board, as before #7411), heuristic-entombbest (today's heuristic taking the best board piece in a search that puts it into the graveyard), heuristic-entombhand (today's heuristic pricing a card searched into the graveyard over the best creature there, with reanimation seen only in hand and no Syr Konrad payoff, as before #7566), heuristic-bouncelandflat (today's heuristic giving a searched bounce land no credit for the land it returns), heuristic-manifestdiscards (today's heuristic pricing a creature card manifested from hand as a discard), heuristic-destroyanotherflat (today's heuristic reading Noxious Gearhulk's \"destroy another target\" as removal that reaches an indestructible creature, as before #3615 judged23), heuristic-searchcolorsnow (today's heuristic reading a land search's colour need from the hand, the command zone and the battlefield only, as before #7184's second fix), heuristic-searchnextuntapped (today's heuristic giving a searched land's next-turn unlock only to a land that enters untapped, as before #7184's third fix); also heuristic-searchentryraw (today's heuristic reading a searched land's entry from its own land_entry only, a battle land with no basics out priced as untapped, as before #7266), heuristic-crownblind (today's heuristic attacking without reading who holds the monarch or the initiative, as before #7225), heuristic-crownunguarded (today's heuristic blocking without the monarch or the initiative it keeps, as before #7226), heuristic-noreturnedcards (today's heuristic with a graveyard return priced by the card's body or mana value), heuristic-delveflat (today's heuristic paying a delve spell in mana whenever it can, as before #7318), heuristic-clockflat (today's heuristic with a commander's removal capped at its tax until its next hit kills), heuristic-tokenengineflat (today's heuristic with an opposing token maker about to kill the bot priced as its body), heuristic-giftatthreat (today's heuristic with a gift to a chosen opponent aimed at the biggest threat), heuristic-foreignexileflat (today's heuristic pricing a pick that puts another player's exiled cards onto the battlefield under its control, Oblivion Sower's lands, at the flat choose_cards price, as before #6764), heuristic-nolifeguard (today's heuristic holding a counterspell at its ordinary share while an opponent's next creature kills it through that opponent's creature-enter payoffs, Impact Tremors and Purphoros, as before #6770's life guard), heuristic-nomassgoad (today's heuristic pricing a mass goad, Disrupt Decorum, at the flat proxy, as before #7154), heuristic-nolordanthems (today's heuristic pricing removal at a lord by its body, without what its anthem gives, as before #7214), heuristic-hitblind (today's heuristic pricing an attack at a player by its damage alone, without the attacker's own combat-damage-to-a-player triggers, as before #7351), heuristic-emptyedicts (today's heuristic pricing a modal edict bullet at a player with nothing to sacrifice as a player pick, as before data35), heuristic-filterlandsnone (today's heuristic counting a filter land in an opening hand as no land beside a land that pays it, as before data35), heuristic-mvanimateflat (today's heuristic pricing Karn, the Great Creator's +1 pick as removal, as before judged32), heuristic-putzerobody (today's heuristic pricing a Walking Ballista put from hand as its cast at X=0, as before judged32), heuristic-convertflat (today's heuristic pricing a pick that sends an exiled card to its owner's graveyard for a token, Currency Converter's Treasure or 2/2 Rogue, at the flat choose_cards price, as before #6764's convert slice), heuristic-sacpickflat (today's heuristic pricing a sacrifice it chooses among its own creatures without the death payoffs it keeps, as before #7241), heuristic-sacengineflat (today's heuristic pricing a keep pick, Promise of Loyalty's, as a give-up and a sacrifice of its own engine by its body, as before #7401), heuristic-leftovertreasures (today's heuristic letting a move whose payment cracks a Treasure clear the leftover window's bar, as before #3615 judged24), heuristic-doomedreborn (today's heuristic giving the dying-anyway bar to a permanent made after the item that dooms it, as before #7372), heuristic-treasurekeptfromramp (today's heuristic keeping a Treasure from a leftover mana rock or land-ramp cast, as before #7360), heuristic-rampsacscreatures (today's heuristic sacrificing an Eldrazi Scion for a leftover mana rock or land-ramp cast, as before #7443), heuristic-castmvflat (today's heuristic pricing Kaervek's cast-mana-value damage at the generic target price, keeping the commander floor when creature-enter damage on the stack already kills it, and without near-tie grading, as before #7213's tie slice), heuristic-notieboost (today's heuristic with #7213's near-tie grading off), heuristic-searchdestblind (today's heuristic pricing a searched land as if it entered the battlefield as its own text says, wherever the search puts it, as before #7184's fourth fix), heuristic-searchnodrop (today's heuristic reading a searched land's next-turn unlock without next turn's land drop from the hand, as before #7184's fifth fix), heuristic-copylandflat (today's heuristic with Copy Land copying the first land offered), heuristic-sylvanflat (today's heuristic pricing Sylvan Library's pick as a discard and paying life for a land it can't play this turn, as before #7302), heuristic-sparerockcapped (today's heuristic reading a mana rock as spare once its other sources cover its hand's dearest card capped at RampWantCap, as before #7265), heuristic-restackgrants (today's heuristic activating a combat grant with no picks again while its own activation of it is on the stack, as before #7353), heuristic-reservebyattackers (today's heuristic counting only the creatures offered an attack toward the attack reserve, as before #3615 judged28's Config.ReserveCountsBlockers), heuristic-paysfromtarget (today's heuristic paying a move with the self-sacrificing mana creature it targets, an Eldrazi Spawn, and charging nothing for a creature its payment cracks, as before #7264), heuristic-holdsonceoffered (today's heuristic letting a hold set aside a cast offered once, such as a suspended card's free cast, as before #7269), heuristic-computedmanablind (today's heuristic reading a mana row whose output is computed, the Tron lands and Gaea's Cradle, as one mana of no colour, as before #7249), heuristic-landgiveupflat (today's heuristic pricing every one-mana land it gives up alike, whatever colours it makes, as before #7258), heuristic-blindtheircards (today's heuristic pricing a free cast of an opponent's card as an unknown card, as before #7270), heuristic-searchlandfallblind (today's heuristic not counting the later landfall of a searched fetch or bounce land, as before #7224), heuristic-counterbodyonly (today's heuristic pricing the permanent a counter saves or stops by its board value alone, as before #7204), heuristic-foodlifeblind (today's heuristic leaving Foods out of the life gain a payoff counts and eating them at the flat price, as before #7080), heuristic-spendsbeforeswing (today's heuristic spending, heads-up, the mana of a taxed attack that does not kill before combat, as before #7210), heuristic-drawpickharm (today's heuristic pricing an undeclared \"target player draws\" pick as harm to the opponent, as before #7472), heuristic-foodlifenow (today's heuristic pricing a Food's life at its life now, whatever the opposing boards, as before #7475), heuristic-copypaysblind (today's heuristic paying Aurora Shifter's {E}{E} whatever it could copy, as before #7532), heuristic-wardkeywordonly (today's heuristic reading a bare ward keyword as a ward with no cost, as before #7534), heuristic-resuspects (today's heuristic pricing a suspect at a creature already suspected by its body, as before #7534), heuristic-chumpovertrade (today's heuristic chumping the biggest attacker at a low total though the same creature could trade with another and nothing kills it, as before #7502), heuristic-sacgrantblind (today's heuristic pricing a sacrifice pick without the keywords and anthems the creature gives the bot's others, as before #7498), heuristic-attackersweepblind (today's heuristic pricing an attack without the creatures the attacker's own trigger kills at that seat, as before #7499), heuristic-lowlifepickblind (today's heuristic choosing a trigger's target at low life without the ward's drain or the next lethal attack, as before #7500), heuristic-noexert (today's heuristic with ADR 0130's exert pricing off), heuristic-noplan (today's heuristic with ADR 0136's turn plan off), heuristic-notemporary (today's heuristic with #4302's pricing of a change until end of turn off), heuristic-noidleanswers (today's heuristic with #4318's defensive-row prices off), heuristic-noreconfigure (today's heuristic with reconfigure pricing off), heuristic-nooutnumber (today's heuristic with #4316's late-attacker loss pricing off), heuristic-nolandorder (today's heuristic with #4317's land-drop ordering off) heuristic-noentrycounters (today's heuristic with #4322's entry-counter body pricing off), heuristic-nomodepicks (today's heuristic with #4674's mode_pick pricing off), heuristic-nogrants (today's heuristic with #4312's grant saves and evasion grants off), heuristic-nomanasink (today's heuristic with #4559's mana sink ordering and graveyard exile pricing off) or heuristic-sparetokens (today's heuristic with #4991's spare-token sacrifice price on); also heuristic-nosparemana (today's heuristic with #5085's spare mana-rock sacrifice price off), and heuristic-noriders (today's heuristic with #4978's scry, learn, discover, amass and Ring prices off); also heuristic-noresolutionmana (today's heuristic with #4980's price of Soulbright Seeker's third-resolution mana off); also heuristic-triggermana (today's heuristic with #4770's count of triggered mana in the turn plan on); also heuristic-xpumps (today's heuristic with #4976's price of a pump of the announced X on); also heuristic-cantblock (today's heuristic with #4977's price of \"can't block\" by the attack it opens on); also heuristic-nohastetap (today's heuristic with #4324's price of haste by the {T} ability it unlocks off); also heuristic-attacktokensflat (today's heuristic not pricing the tokens an attack trigger counts off its source, #7381); also heuristic-powerunlockflat (today's heuristic pricing a counter pick without its trigger's power check, #7380); also heuristic-landbeforebestpayoff (today's heuristic playing the land before a landfall payoff it casts anyway, #7379); also heuristic-pingsspendbody (today's heuristic firing a creature's +1/+1 counters at a player short of a kill, data37), heuristic-edictpickflat (today's heuristic taking the first listed permanent on a sacrifice pick, as before #7551 for Rootcast Apprenticeship's and every other effects.SacrificeChoice); also heuristic-noteampumps (today's heuristic with #4320's team-pump price off); also heuristic-walkersolo (today's heuristic pricing each attacker at a planeswalker alone, as before #7332); also heuristic-nostackdoom and heuristic-noidlepumps (today's heuristic with one of #3615's prices off: removal at what the stack already kills, a toughness pump with nothing to stop); also heuristic-noutilitybodies (today's heuristic with #3615's floor under a creature cast with ability rows off); also heuristic-nolethaltrim (today's heuristic with #3615's trim of an all-in swing to one seat and no overkill off); also heuristic-nocounterrelevance (today's heuristic with #3615's price of a counter by what the countered spell does to the bot off); also heuristic-noattackersweeps (today's heuristic reading Aetherize's sweep as every opposing creature, as before #3615); also heuristic-nowastedtargets (today's heuristic with #3615's price of a spell's pick that removes nothing, an indestructible permanent or one picked twice, off); also heuristic-nostackremoval (today's heuristic reading only declared damage and exiles on the stack as removal on removal); also heuristic-tutorweight1 (today's heuristic pricing a tutored card at one card drawn, as before #3615's pass 5); also heuristic-nodiscardsources (today's heuristic with #3615's price of a land in a discard by the mana sources rather than the untapped mana off); also heuristic-notaxbeforemain (today's heuristic with #3615's weighing of an opponent's mana tax in its own upkeep or draw step against the turn's casts off); also heuristic-nochoicepicks (today's heuristic with #3615's pending-choice prices (untap picks, piles, surveil, sacrifice loss, scry by sources) off); also heuristic-noscrysources (today's heuristic with #3615's price of a scried card by the mana sources the bot will have when it draws it off); also heuristic-nosacrificeloss (today's heuristic with #3615's price of a sacrificed permanent by what losing it for good costs off); also heuristic-nosurveil (today's heuristic with #3615's price of a surveil as a scry into the graveyard off); also heuristic-nopiles (today's heuristic with #3615's price of a pile split and the pick of a pile by what each pile is worth off); also heuristic-nountappicks (today's heuristic with #3615's price of a free untap pick by the lands it untaps off); also heuristic-nothreatdamage (today's heuristic pricing attack damage at the flat rate whoever it hits); also heuristic-nocommanderfirst (today's heuristic pricing the commander's first cast like a recast, as before #3615); also heuristic-noblockcurve (today's heuristic pricing a desperate block's saved damage at the flat DesperateDamage (Config.BlockLifeCurve false)); also heuristic-nostrikeorder (today's heuristic with #3615's damage-step order for an attack's blockers off); also heuristic-nogiftprice (today's heuristic with #3615's price of a promised gift by what it gives its recipient off); also heuristic-racefreekills (today's heuristic with the race's refusal of a swing that hands the defender a free kill off); also heuristic-racespendsfree (today's heuristic with the race's preference for the swing that gives away the fewest free kills off); also heuristic-pumpsearly (today's heuristic pricing a team pump before blocks, as before #6598); also heuristic-blockbodies (today's heuristic pricing a block by its creatures' bodies alone, as before #6611 (Config.BlockTradesByCard false)); also heuristic-noblockersathome (today's heuristic pricing an attacker without what it is worth on defence until its next untap, as before #6608 (Config.AttackKeepsBlockers false)); also heuristic-attackblocked (today's heuristic choosing an attacker's seat without preferring one that cannot block it, as before #6609); also heuristic-noplayerchoices (today's heuristic with #3615's answer to a choose-a-player prompt by what it does to the seat chosen off); also heuristic-nodrawcount (today's heuristic pricing a draw of X, of a count or of a pile split by its mana value, and every drawn card at a full card, as before #6593); also heuristic-noengines (today's heuristic pricing a planeswalker's cast with no loyalty and a sacrifice-outlet Altar as a mana source, as before #6595); also heuristic-noyield (today's heuristic pricing an engine permanent's cast without what its declared rows and counter statics yield over the next turns, as before #6595's second slice), heuristic-blockkillbody (today's heuristic pricing the attacker a block kills without what its engine rows would yield, Esper Sentinel as a 1/1, as before #7141); also heuristic-nofinishers (today's heuristic with #6594's price of a team-pump cast, Overrun or Craterhoof, by the attack and the kill it makes off); also heuristic-nolethalsearch (today's heuristic with #6610's search for a kill this turn across several cards and combat off); also heuristic-nodeathdrains (today's heuristic with #6610's and #6595's death drains off: in the kill search, the outlet's sacrifices, a drain trigger's target and the drain yields); also heuristic-fullaurahost (today's heuristic pricing a buff Aura on its own creature at the host's whole worth, as before #6612); also heuristic-noholdremoval (today's heuristic casting instant removal whenever it clears the bar, as before #6596); also heuristic-noholdup (today's heuristic without #6596's mana held up for an instant and its price of a shield spell by what it saves); also heuristic-noeotdraws (today's heuristic casting a draw instant whenever it clears the bar, as before #6593's hold for the end step before its turn); also heuristic-noloyaltyeot (today's heuristic leaving a plus loyalty ability unused in an end step, as before #6681); also heuristic-noflashhold (today's heuristic casting a flash creature whenever it clears the bar, as before #6680's hold for the opponents' turns); also heuristic-nodiscardorder (today's heuristic with #6592's cheapest-first order of the hand for the cleanup discard off); also heuristic-nokeepmana (today's heuristic paying each cast from every mana source, with #6677's and #6678's locks on a held instant's colours, mana creatures and utility lands off); also heuristic-noidlecrew (today's heuristic crewing a Vehicle with no attack or block left this turn, as before #6615); also heuristic-nocrewattacks (today's heuristic pricing a crew before attackers at the flat activation price, not by the crewed Vehicle's attack); also heuristic-nokeepanswers (today's heuristic spending its only instant answer on whatever clears the bar, as before #6626); also heuristic-nolandtempo (today's heuristic pricing the land drop without this turn's mana, as before #6625); also heuristic-keepscrewed (today's heuristic keeping a hand whose lands cast none of its spells when the mulligan costs a card, as before #6653) and heuristic-nolandcolours (today's heuristic choosing between land drops without the colours its hand needs, as before #6654); also heuristic-noattackpumps and heuristic-nocrackbacktrample (today's heuristic with #6608's crack-back blind to an opponent's attack-trigger pump, or counting a trampler through in full); also heuristic-blindgoad (today's heuristic with the crack-back blind to goad: a creature it must attack with counted as a blocker at home, an opponent's creature it goaded counted as attacking it, as before #7170), heuristic-regoad (today's heuristic pricing a goad at a creature it already goaded at that creature's body, as before #7253); also heuristic-nonextkill (today's heuristic pricing attack damage without what it does toward next turn's kill, as before #6609's second slice); also heuristic-racefocusfirst (today's heuristic sending the two-turn race at the first seat in focus order that races, as before #6609's race slice); also heuristic-nowalkerattacks (today's heuristic never attacking a planeswalker, as before #6633); also heuristic-keepwipes (today's heuristic keeping a wipe in hand at its mana value when it would hit its own board, as before #6636); also heuristic-paysupkeep (today's heuristic paying every upkeep cost of its own it can, as before #6635); also heuristic-emptyactivations (today's heuristic making an activation whose only result is a loss, Hourglass of the Lost at X = 0 or a token its own Marauding Raptor kills, as before #7183), heuristic-fogignorescantcast (today's heuristic counting a held Fog stamped cant_cast, Riot Control under Dragonlord Dromoka, as one it can cast, as before #7252), heuristic-copyemptyvat (today's heuristic activating a row that copies a card exiled with its source while none is, Mimic Vat with nothing imprinted, as before #7439); also heuristic-tappedfetch (today's heuristic pricing a searched land that enters tapped like one that does not, as before #6634); also heuristic-searchlandflat (today's heuristic pricing a searched shockland like an untapped dual and a searched land's unlock by this turn's mana only, as before #7184); also heuristic-flatfocus, heuristic-nofreeblocks, heuristic-nodeathattacks, heuristic-notokentrades and heuristic-attritionfocus (today's heuristic with one of round 6's attack prices off: the focus bonus sized by the attacker's damage (#6608), a blocker that lives stopping the whole attack, an attacker's death triggers, a defender's token at its share, the attrition plan's open seat first (#6609)), and heuristic-noround6attacks (all five off); also heuristic-nowide (today's heuristic pricing attackers one at a time only, as before #6640); also heuristic-nowipereserve (today's heuristic pricing a wipe by what it removes now only, as before #6658); also heuristic-nocounterthreat (today's heuristic pricing a counter on an opponent's spell at the flat CounterValue, as before #6657); also heuristic-nocommanderrows (today's heuristic reading its commander without the ability rows and purpose the command zone carries, as before #6659); also heuristic-nogoddevotion (today's heuristic pricing a God's cast as its printed creature body whatever its devotion, as before #6659's God slice); also heuristic-notriggerorder (today's heuristic taking the declared order of its own simultaneous triggers, as before #6676); also heuristic-notriggertargets (today's heuristic pricing its own trigger's target as every opposing permanent removed, as before #6679); also heuristic-nosweepcounts (today's heuristic reading a counted sweep's amount, Olivia's Wrath's Vampires or Showstopping Surprise's target's power, as the move's X, as before #6703); also heuristic-noattacktokens (today's heuristic leaving a \"whenever you attack\" row's tokens, Adeline's Humans, out of the all-in kill check, as before #6723); also heuristic-removalonstack (today's heuristic releasing held instant removal for any opponent's spell or ability on the stack, as before #6691); also heuristic-nosweepdrains (today's heuristic pricing a sweep without the opponents' death drains it sets off, as before #6712); also heuristic-nosweepplan (today's heuristic ordering its turn plan with a sweep as before #6710: a drawing creature cast before its own wipe, and a wipe put off by the two-turn rock comparison); also heuristic-freexlife (today's heuristic leaving the life a sweep's X pays (Toxic Deluge) free, as before #6711); also heuristic-freeresolutionlife (today's heuristic leaving the life a spell's resolution takes free (Reanimate's mana value, Ashes to Ashes's 5, a gifted token under Purphoros), as before #7056 and #7057); also heuristic-nofreebeforehold (today's heuristic passing a main phase it holds mana in without activating its planeswalker, as before #7060); also heuristic-noenterremoval (today's heuristic pricing Ravenous Chupacabra's cast and Lamentation's encore without their enters trigger's removal, as before #7040); also heuristic-flatclasslevels (today's heuristic pricing a Class's level-up at the flat activation price, as before #7080); also heuristic-noclasseffects (today's heuristic leaving a Class level's one-shot trigger and team counters out of its level-up price, as before #7080's second slice); also heuristic-noclasscasts (today's heuristic leaving a Class level that fires on each spell cast at the flat level-up price, as before #7080's third slice); also heuristic-noactivatedpumps (today's heuristic leaving its own activated team pump, Purphoros's {2}{R}, out of the all-in kill check, as before #7058); also heuristic-castonownstack (today's heuristic casting with only its own items on the stack, as before #6696); also heuristic-castonownfetch (today's heuristic casting with only its own land search, a cracked fetch land, on the stack, as before #7015); also heuristic-undeclaredcounters (today's heuristic pricing a +1/+1 counter pick declared neither Beneficial nor Harmful, Tenured Inkcaster's, as removal, as before #7098); also heuristic-landpickcreatures (today's heuristic letting a creature land win a Beneficial land pick, Omo's everything counter on Forest Dryad, as before #7098's land slice); also heuristic-restun (today's heuristic pricing a stun at a creature already tapped and stunned as removal, as before #7099); also heuristic-nocopyretargets (today's heuristic pricing a copy's new target as a plain pick, its own permanent and a creature the copy cannot kill included, as before #7099's copy slice); also heuristic-nocombatdoom (today's heuristic pricing a pick at an opposing creature this combat's damage already kills as removal, as before #7099's combat slice); also heuristic-wholesagas (today's heuristic pricing removal at an opposing Saga as a whole permanent whatever its lore, as before #6719's Saga slice); also heuristic-noleftoverdiscards (today's heuristic holding a cast with a discard cost, Thrill of Possibility, to the normal bar in the end step before its turn, as before #6756); also heuristic-reshield (today's heuristic making a regeneration shield again after one resolved against the same threats, as before #6757); also heuristic-flatcounters (today's heuristic pricing a counter without what it saves: removal already aimed at its target, a late mana rock, an empty-handed table's next draws, a pay-unless counter its target's caster cannot pay, as before #6717); also heuristic-nopairblocks (today's heuristic declaring one blocker at a time without the double block that kills, as before #6701); also heuristic-noblockpunish (today's heuristic blocking to kill without the attacking player's death triggers, Grave Pact's edicts and drains, as before #6701); also heuristic-noblocksaves (today's heuristic pricing a block's kill of an attacker its controller can make indestructible for free, Selfless Spirit, at the whole kill, as before #6701's last window); also heuristic-nodrawladder (today's heuristic holding an X draw, Pull from Tomorrow, for the end step at its largest X alone, as before #6770); also heuristic-nopowersweeps (today's heuristic reading Elspeth, Sun's Champion's −3 as every creature, partially, as before #6788); also heuristic-nocopies (today's heuristic pricing a copy of its own spell as a counter of it and a copy of an ability at nothing, as before #6758); also heuristic-walkermisuse (today's heuristic looting away a card it could cast first and pricing Teferi's phase-out as removal, as before #6788's second slice); also heuristic-nooneshotcasts (today's heuristic charging a one-shot permanent's cast, Lotus Petal's, the card in hand, as before #6666); also heuristic-upkeepactivations (today's heuristic spending mana on an activation in its own upkeep or draw step, as before #6700), heuristic-answerstriggers (today's heuristic casting in its own upkeep or draw step in response to untargeted triggers, as before #6719); also heuristic-fullsurvive (today's heuristic pricing a survive row on its own creature at the whole creature even for a keyword counter it already has or against an exile sweep, as before #6789); also heuristic-leftoveranswers (today's heuristic letting leftover mana spend a removal card, as before #6696); also heuristic-noopenfree (today's heuristic holding an attack at a seat with nothing that can block it to the pass bar, as before #6795); also heuristic-nobounceoff (today's heuristic pricing an attack that bounces off a blocker at nothing and its attack triggers uncounted, as before #6795's bounce-off price); also heuristic-instantcounterbar (today's heuristic holding a counter at a spell aimed at it to the instant bar, as before #6657's bar); also heuristic-noninjutsu (today's heuristic pricing a ninjutsu row at the flat activation price, as before #6808); also heuristic-benefitthreats (today's heuristic reading an opponent's item that declares a benefit on its creature as removal, as before #6757); also heuristic-nobites (today's heuristic pricing a bite, Bite Down, as removal of both picks blind to the biter's power and the recipient's protection, as before #6700); also heuristic-landfalldecks (today's heuristic playing a land whose landfall draws and mills empty its library, as before #6696); also heuristic-earlydeaths (today's heuristic sacrificing a blocker before combat damage while an opposing team-counter death payoff grows the attackers still to hit it, as before #6700); also heuristic-searchdecks (today's heuristic casting a land search or cracking a fetch whose lands and landfall empty its library, as before #6696's search slice); also heuristic-nocommanderengine (today's heuristic pricing the commander in the two-turn rock comparison like any other card, as before #6655); also heuristic-sinkspendsheld (today's heuristic letting a mana sink spend the mana a held card needs, as before #6770); also heuristic-noeotdrawroom (today's heuristic pricing a draw held for the end step before its turn as if its cards met this turn's cleanup, as before #6770); also heuristic-noattackbouncehold (today's heuristic keeping no mana open for an attackers-only sweep against a lethal attack, as before #6770); also heuristic-rocksnoland (today's heuristic keeping a land in hand at the discard floor beside a mana rock its sources cast, as before #6768's Frantic Search slice); also heuristic-nokillguard (today's heuristic holding a counterspell at its ordinary share while its next swing already kills the one opponent left, as before #6770's kill guard); also heuristic-attackerpick (today's heuristic answering an attacker at it with a removal card whatever its best held pick is worth, as before #6767's in-combat slice); also heuristic-nostacksweeps (today's heuristic pricing removal at a permanent a sweep on the stack already takes at full value, as before #7070); also heuristic-noopponentamps (today's heuristic pricing removal at an opponent's damage amplifier by its body alone, as before #7073); also heuristic-noreanimateblocker (today's heuristic pricing a reanimation without the lethal commander its pick would block, as before #7071); also heuristic-auraasbody (today's heuristic pricing a counter at an opponent's Aura spell by the Aura's body, as before #7072); also heuristic-norampfirst (today's heuristic casting a small creature, or removal at one, over a mana rock or ramp spell on its turns 2 and 3, as before the owner's decision of 2026-12-21 on #6655 and #6625); also heuristic-freerowsinks (today's heuristic reading an activation with no stamped cost as free when it holds up mana, as before #7083) and heuristic-instantspendsheld (today's heuristic spending a held card's mana at instant speed or on an opponent's tax, as before #7084), and heuristic-instantshrinksx (today's heuristic spending a held X draw's mana at instant speed however few cards the spend is worth, as before #6770's held_xdraw.go); also heuristic-noattackersave (today's heuristic pricing removal at an attacker by its body alone, whatever lethal damage it stops, as before #7089) and heuristic-nolifesave (today's heuristic holding a draw instant through a lethal attack its life gain would survive, as before #7087), and heuristic-nostacklifesave (today's heuristic reading only combat damage, not a burn spell or drain on the stack, in that test), and heuristic-noevasivesave (today's heuristic leaving an opponent's declare attackers step unread for that credit while it has any untapped creature, even one that can block none of the attackers); also heuristic-oldpayofforder (today's heuristic casting its own land spell, Three Visits, before a landfall payoff it casts that turn, and keeping a payoff behind the land drop whenever the mana left would not pay for the turn's biggest other card, as before lands7's #6765 slice); also heuristic-landfallplain (today's heuristic reading a landfall row that declares doubles_counters, cost or land_subtype, Mossborn Hydra, Seer's Sundial and Titania, Nature's Force, as no landfall row, as before #7135); also heuristic-oldbottoms (today's heuristic pricing the London mulligan's bottom pick card by card at the discard's price, as before Config.OpeningBottom); also heuristic-floodbottoms (today's heuristic keeping a London mulligan's fifth land over its second spell and paying the bottom's colour cover for each needed colour kept, as before Config.OpeningBottomSpells); also heuristic-rampnocover (today's heuristic keeping a London mulligan's fourth land at a land drop's floor beside the ramp it keeps, so Swords to Plowshares goes to the bottom under Sol Ring and four lands, as before #6768), heuristic-rampflatfloor (today's heuristic keeping every piece of ramp in a London mulligan's bottom pick at one land drop's floor, so Sol Ring goes to the bottom under a Talisman, as before #3615 bot28), heuristic-shipfastmana (today's heuristic counting only lands for a one-land hand's floor once the mulligan costs a card, so one land, Sol Ring and Arcane Signet go back, as before #3615 bot28); also heuristic-noedictengines (today's heuristic pricing a counter at an opponent's Grave Pact by the enchantment's body, as before #6696's edict-engine price); also heuristic-drawspasthorizon (today's heuristic pricing a card drawn past its hand at a quarter of a card however short its library is, and its landfall draws at a card each, as before #7124); also heuristic-exileplaysflat (today's heuristic counting Valakut Exploration's exiled card as a card the library horizon loses, as before #7367); also heuristic-killwipefirst (today's heuristic casting a kill line's sweep of its own creatures in the order found, its swept creatures' cast payoffs counted for every spell after it, as before #6610's closeout1 slice), heuristic-krasisbody (today's heuristic pricing Hydroid Krasis by its body without its half-X draw, as before #7138); also heuristic-modepumpflat (today's heuristic pricing a cast whose announced mode pumps the team, Return of the Wildspeaker's +3/+3, at the mana-value proxy, as before #7155); also heuristic-hideawaysearch (today's heuristic pricing a hideaway's face-down exile, Evercoat Ursine's, at the library tutor price, as before #7147); also heuristic-exileputflat (today's heuristic pricing a pick that puts an own exiled card onto the battlefield, Winter's, at the flat choose_cards price, as before #3615 judged21); also heuristic-countersummaryblind (today's heuristic reading an undeclared +1/+1 counter pick from its \"put\" wording only, so Heliod's counter goes on Heliod while it is not a creature, as before #3615 judged31), heuristic-countereachblind (today's heuristic leaving an undeclared \"+1/+1 counter on each of up to two target creatures\" pick unread, so Rishkar's counters are priced as removal, as before #7431); also heuristic-becomecopyflat (today's heuristic pricing a \"becomes a copy of\" pick among its own permanents flat, so Sunfrill Imitator copies the first Dinosaur offered, as before #7315); also heuristic-tapkeepsattacker (today's heuristic charging a tapper's own {T} as the blocker for the attacker it taps, and letting a tap-only row pick its own permanent, as before #7319); also heuristic-modebulletsblind (today's heuristic pricing a modal trigger's bullet that declares no purpose at nothing, Black Market Connections' card and 3/2, as before #7306); also heuristic-landlesscasts (today's heuristic casting a spell that needs a land of a type it controls none of, March from Velis Vel), heuristic-copyzerobody (today's heuristic pricing a token copy of Walking Ballista, a 0/0 that dies, as a body, as before #7286); also heuristic-crackanswers (today's heuristic cracking a one-shot answer, Seal of Cleansing, free in a leftover window, as before #6719), heuristic-noblockershields (today's heuristic leaving a Fog that also makes blockers, Arachnogenesis, out of its shields, as before #6770), heuristic-noselfattacktokens (today's heuristic leaving the tokens a creature's own attack makes, Ainok Strike Leader's Goblins, out of the kill check, as before #7205), heuristic-flatattachhosts (today's heuristic pricing a first equip flat on every host and a buff Aura by its host's size, as before #7205), heuristic-hastemovefree (today's heuristic not charging a haste Equipment's move the mana its equip costs, as before #7283), heuristic-lookpurposeflat (today's heuristic pricing a library look's cards without what they declare they do, as before #7411), heuristic-noshrinkdeaths (today's heuristic not reading a creature a -N/-N kills as a death, as before #7086); also heuristic-attackbouncelethal (today's heuristic holding Aetherize against a lethal attack only, not for the board it returns, as before #6770), heuristic-loyaltyflat (today's heuristic pricing every loyalty counter the same, usable or not, as before #6665), heuristic-targetloops (today's heuristic picking the same target of its own prompt however often it has this turn, as before data42), heuristic-racekeepsforcers (today's heuristic keeping an attacker outside a committed race's swing home when it would force a block it survives at the race's seat, as before judged47), heuristic-raceholdsreserve (today's heuristic racing on a next-turn kill that rests on one attacker while a reserve no crack-back needs stays home, as before #7413), heuristic-reserveoverwalkerkill (today's heuristic keeping the attack reserve's last creature home even when it certainly kills an opponent's planeswalker, as before #7284), heuristic-deathtriggerblind (today's heuristic with a block that does not count the opposing death triggers in what a combat takes, as before #6791), heuristic-chumpnextturn (today's heuristic with a creature card kept home that must chump the next swing for less, as before #6791), heuristic-keepflood (today's heuristic keeping five lands and two spells on the free mulligan whatever the spells cost, as before #7480) and heuristic-taxflat (today's heuristic weighing a draw-step tax against every card its mana casts at the card's price, without Carpet of Flowers' mana, as before #7501) and heuristic-sisterreturnfree (today's heuristic leaving Spirit-Sister's Call's sacrifice for its target unpriced, as before data50) and heuristic-landtypefirst (today's heuristic naming March from Velis Vel's first land type, as before #7442), heuristic-controltaxpaid (today's heuristic sacrificing a land every upkeep to Custody Battle, whatever creature it keeps, as before #7496), heuristic-drawfitflat (today's heuristic pricing its next draw without the lands in its hand or what it can reach, as before #7331), heuristic-attritionfreecommander (today's heuristic counting a commander it can cast again as no loss in an attrition exchange, as before #7544), heuristic-keywordchoiceflat (today's heuristic paying a flat price for a keyword of its choice and taking the first, Shifting Ceratops' reach, as before #7554), heuristic-racegangblind (today's heuristic racing against a defender that misses a gang block on the attacker worth most, as before #7545), heuristic-racenotrades (today's heuristic racing against a defender that never trades a cheaper blocker for an attacker, as before #7544), heuristic-castenterflat (today's heuristic pricing a creature spell without the bot's own creature-enter triggers it fires, as before #7317), heuristic-noteamgrowth (today's heuristic reading an opposing commander's next hit at its current power, without the team growth its seat's activated rows pay for), heuristic-strandpick (today's heuristic casting Dire Fleet Daredevil whether or not the spell it exiles can still be paid for this turn, as before #7322), heuristic-putlandshare (today's heuristic pricing a land put from hand by the average its landfall rows pay over the bot's lands, as before #6764), heuristic-topuncastable (today's heuristic putting an uncastable card over the only land it holds when it orders its library's top, as before #6764), heuristic-idlecostskept (today's heuristic keeping a Clue, a Map, floating mana, a copy of its own trigger and energy that nothing else can use, as before #7150), heuristic-landbeforediscard (today's heuristic playing its land before an ability that would discard it for cards, as before #6765), heuristic-oldlandchoice (today's heuristic without #6765's which-land rules), heuristic-nodraingain (today's heuristic pricing a devotion drain without the life it gains, as before #6699), heuristic-freereturnlife (today's heuristic with the life a trigger takes for the card it returns free, as before #6699), heuristic-takesreanimationtarget (today's heuristic returning a creature card to hand whatever reanimation spell it holds, as before #6699), heuristic-noreturnaftermath (today's heuristic with those three off) (e.g. assisted,heuristic,heuristic,heuristic)")
	decks := fs.String("decks", "", "comma-separated curated deck ids, one per chair; empty deals the synthetic battle deck, exert-battle its exert variant (ADR 0130 §9), monolith-battle one with the two Monoliths (#2500), answers-battle one with ten Basalt Gargoyles and eight Selfless Spirits (#2939), tricks-battle one with pump, shrink and protection spells, Mother of Runes and a Rogue's Passage (#4312), and thopter-battle a mono-blue deck led by Sai, Master Thopterist with Ornithopters, Memnites, Hangarback Walkers, Burnished Harts and Mind Stones (#4991), and ghast-battle a black-green deck with Crypt Ghasts and Zendikar Resurgents (#4770), and xpumps-battle a red and green deck with Tyvar's Stand, Mishra's Command, Primal Might and Kessig Wolf Run (#4976); also cantblock-battle, the battle deck with four Daring Discovery and four Untimely Malfunction (#4977); also haste-battle, the battle deck with Expedite, Hanweir Battlements and creatures with a {T} ability (#4981); also taps-battle, the battle deck with four each of Pressure Point, Repel the Darkness, Hithlain Knots and Downpour (#9479)")
	names := fs.String("names", "", "comma-separated tally names, one per chair; empty tallies each chair under its tier")
	games := fs.Int("games", 10, "how many games to play")
	seed := fs.Uint64("seed", 1, "seed of the first game; game i uses seed+i")
	rotate := fs.Bool("rotate", false, "move each contestant one chair along per game, so turn order cancels")
	lockstep := fs.Bool("lockstep", false, "play each game on one goroutine, seat by seat, so the same --seed replays the same games move for move (default: one goroutine per seat, as a live table runs; the seed then fixes the deals, not the games)")
	turns := fs.Int("turn-budget", 60, "stop a game that has not ended by this turn")
	startLife := fs.Int("starting-life", 0, "each seat's starting life; 0 is the arena's 40, whatever the decks' format (use 20 for Standard and Limited decks)")
	wall := fs.Duration("wall", 30*time.Minute, "per-game wall clock")
	stall := fs.Duration("stall", 0, "declare a stall after this long with no committed move (default 3×max-think+15s)")
	maxThink := fs.Duration("max-think", 0, "model tiers' per-window deadline (default: $CMDCTRL_BOT_MAX_THINK, or 20s against a local endpoint, 120s with --think)")
	think := fs.Bool("think", false, "let the model seats THINK before they answer (default: $CMDCTRL_BOT_THINK); an experiment, see docs/bot.md")
	maxTokens := fs.Int("max-tokens", 0, "the model seats' reply budget in tokens (default: $CMDCTRL_BOT_MAX_TOKENS, else 128/256, or 8000 with --think)")
	modelID := fs.String("model", "", "routine model id (default: $CMDCTRL_BOT_MODEL)")
	frontier := fs.String("frontier-model", "", "escalated model id (default: $CMDCTRL_BOT_FRONTIER_MODEL, else --model)")
	endpoint := fs.String("endpoint", "", "OpenAI-compatible endpoint (default: $CMDCTRL_OPENAI_ENDPOINT)")
	out2 := fs.String("out", "", "directory for the run's artifacts; empty prints the report and writes nothing")
	decLog := fs.Bool("decision-log", false, "write a per-game decision log under <out>/decisions (operator-only: see docs/bot.md)")
	decMode := fs.String("decision-log-mode", "", "escalated (default) | all | model")
	decMaxMiB := fs.Int64("decision-log-max-mib", 0, "cap on one game's decision log in MiB: 0 is the default 256, a negative value lifts the cap (a long big-board game's last turns, its slowest, are what the default drops)")
	replays := fs.Bool("replays", false, "write per-game replays under <out>: replays/<id>.jsonl (~320 MiB per four-seat game) plus games/<id>.json, a full authoritative-state marshal rewritten on every committed move, and restore/<id>.json while a game is live")
	blockGrace := fs.Duration("block-grace", aiseat.DefaultConfig().BlockGrace, "how long an attacking bot holds its pass in declare-blockers while a defender is still declaring blockers; 0 or less turns it off, which is faster and (since #1279) loses no blocks")
	temperature := fs.String("temperature", "", "the model seats' sampling temperature, 0 to 2 (default: $CMDCTRL_BOT_TEMPERATURE, else none is sent)")
	minThink := fs.Duration("min-think", 0, "hold every bot decision to at least this long, as a live table's bot speed does (700ms at normal); 0 is no pacing. A seat whose only legal move is to pass is never held (#2898). Needs goroutine seats: --lockstep ignores it")
	dump := fs.String("dump", "", "Scryfall bulk dump, needed by curated decks (default: $CMDCTRL_SCRYFALL_DUMP)")
	note := fs.String("note", "", "free-form note recorded in the report (model quantisation, what is being tested)")
	printMD := fs.Bool("md", false, "print the Markdown report to stdout (the default when neither --md nor --json is given)")
	printJSON := fs.Bool("json", false, "print the summary as JSON to stdout")
	oracleText := fs.Bool("oracle-text", false, "install the dump's Oracle text as the live server does (game.OracleRulesText, #7942), so smart auto-pass's readings of a spell's text (#7334, #7357, #7396, #7540) are measured; the text also feeds the engine, so it can change games: compare runs with the same setting. Needs --dump")
	format := fs.String("format", "", "the table's format (ADR 0222 §1): empty for Commander, or a format name such as oathbreaker (ADR 0249), whose games need decks of that format")
	emperor := fs.Bool("emperor", false, "play every game as an Emperor table (CR 809, ADR 0250): six seats, the first three specs one team and the last three the other in every game, the middle chair of each its emperor (--rotate swaps the teams' sides and turns the emperor's chair), pressure recorded, and the team tally and teammate fire in the report")
	star := fs.Bool("star", false, "play every game as a Star table (ADR 0252): five seats, each player's enemies the two not beside them, a player winning once both are out; --rotate turns the five specs round the table, pressure recorded, and the Star tally (how games ended, attacks at enemies against allies) in the report")
	emperorTeamSize := fs.Int("emperor-team-size", 0, "with --emperor, the players on each team (CR 809.6, ADR 0250 §12): 3 to 5; 0 is CR 809.1's three. --seats then lists the teams in runs of this size")
	emperorTeams := fs.Int("emperor-teams", 0, "with --emperor, how many teams (CR 809.6): 2 or 3, at most ten seats in all; 0 is two")
	twoHeadedGiant := fs.Bool("two-headed-giant", false, "play every game as a Two-Headed Giant table (CR 810, ADR 0248): four seats, the first two specs one team and the last two the other in every game (--rotate swaps the teams' sides and chairs), pressure recorded, and the team tally and teammate fire in the report")
	planechase := fs.Bool("planechase", false, "play every game as a Planechase table (ADR 0216): the table's Planechase option on, and the communal planar deck drawn from the dump's planes and phenomena, as the live server does. Needs --dump")
	archenemy := fs.Int("archenemy", 0, "play every game as an Archenemy table (ADR 0231): 0 off, -1 a random seat, or the 1-based chair that is the archenemy (with --rotate every contestant takes it in turn), its scheme deck dealt from the dump's schemes as the live server does. Needs --dump")
	pressure := fs.Bool("pressure", false, "record per-seat pressure (#8030): each turn's attacks, damage, life loss, removal and targeting by source and victim seat, beside both threat reads' leader, in games.jsonl; `boteval pressure` sums it")
	autopass := fs.Bool("autopass", false, "measure smart auto-pass (#4734 slice 8): read every priority window through the browser's rule at the default settings and report stops, passes, false stops and missed answers by window kind")
	// One line per variant, off the --seats line above: every bot change edits
	// that one, and two of them in flight always conflict.
	for _, v := range []string{
		"heuristic-without:<Switch> or heuristic-with:<Switch> (today's heuristic with any heuristic.Config switch off or on; join several with +)",
		"heuristic-copyasremoval (today's heuristic pricing a pick a token copies among other players' permanents as removal)",
		"heuristic-commanderkillcap (today's heuristic pricing a commander its combat damage kills at a removal target's cap)",
		"heuristic-tutorwipeblind (today's heuristic pricing a tutored wipe without the seats its deaths kill through the bot's death drains, as before #6610)",
		"heuristic-nosacrificekills (today's heuristic making its main-phase drain kills without the tokens the deaths make or the checks that the deaths happen, as before #6610)",
		"heuristic-blockignoresselfsave (today's heuristic crediting a block the whole kill of an attacker that can save itself for free, Yahenni's sacrifice-a-creature indestructible, as before #7477)",
		"heuristic-blockbarsblind (today's heuristic letting any untapped creature block an attacker that can't be blocked by creatures with power 2 or less, as before #7550)",
		"heuristic-attackbarsblind (today's heuristic letting a creature block an attacker its blocker-side rule refuses, Sidar Kondo's can't block creatures with power 2 or less, as before #8392)",
	} {
		fs.Lookup("seats").Usage += ", " + v
	}
	var tally tallyFlags
	tally.register(fs)
	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	a := &arenaFlags{
		games: *games, seed: *seed, rotate: *rotate, lockstep: *lockstep, turns: *turns, life: *startLife, wall: *wall,
		stall: *stall, maxThink: *maxThink, think: *think, maxTokens: *maxTokens, blockGrace: *blockGrace, minThink: *minThink, out: *out2,
		decLog: *decLog, decMode: *decMode, decMaxMiB: *decMaxMiB,
		replays: *replays, note: *note, printMD: *printMD, printJSON: *printJSON, autopass: *autopass, pressure: *pressure, oracleText: *oracleText,
		planechase: *planechase, format: *format, twoHeadedGiant: *twoHeadedGiant, archenemy: *archenemy, emperor: *emperor, star: *star,
		emperorTeamSize: *emperorTeamSize, emperorTeams: *emperorTeams,
		tally: tally,
	}
	var err error
	if a.seats, err = parseSeats(*seats); err != nil {
		return nil, err
	}
	if a.decks, err = parseDecks(*decks, len(a.seats)); err != nil {
		return nil, err
	}
	if a.names, err = parseNames(*names, len(a.seats)); err != nil {
		return nil, err
	}
	for _, t := range a.seats {
		if t.Tier.NeedsModel() {
			a.needsModel = true
		}
	}
	for _, d := range a.decks {
		if !botarena.IsSynthetic(d) {
			a.needsIndex = true
		}
	}
	// A model seat wants the deck PROFILE too, which is built from
	// the same index; without it the prompt carries card names only.
	a.needsIndex = a.needsIndex || (a.needsModel && anyDeck(a.decks))
	// --oracle-text reads its text from the same index.
	a.needsIndex = a.needsIndex || a.oracleText
	// --planechase reads its planar deck from the same index.
	a.needsIndex = a.needsIndex || a.planechase
	// --archenemy deals its scheme deck from the same index.
	a.needsIndex = a.needsIndex || a.archenemy != 0
	if a.archenemy < -1 || a.archenemy > len(a.seats) {
		return nil, fmt.Errorf("--archenemy %d: want 0 (off), -1 (random) or a chair 1..%d", a.archenemy, len(a.seats))
	}

	a.endpoint = firstNonEmpty(*endpoint, os.Getenv(model.EnvOpenAIEndpoint))
	a.modelID = firstNonEmpty(*modelID, os.Getenv("CMDCTRL_BOT_MODEL"))
	a.frontier = firstNonEmpty(*frontier, os.Getenv("CMDCTRL_BOT_FRONTIER_MODEL"))
	a.dump = firstNonEmpty(*dump, os.Getenv("CMDCTRL_SCRYFALL_DUMP"))
	if a.maxThink == 0 {
		if d, derr := time.ParseDuration(strings.TrimSpace(os.Getenv("CMDCTRL_BOT_MAX_THINK"))); derr == nil && d > 0 {
			a.maxThink = d
		}
	}
	if err := a.resolveThinking(); err != nil {
		return nil, err
	}
	if a.temperature, err = temperatureFlag(*temperature); err != nil {
		return nil, err
	}
	switch {
	case a.endpoint != "" && a.maxThink == 0 && a.think:
		a.maxThink, a.thinkDefaulted = model.DefaultThinkingMaxThink, true
	case a.endpoint != "" && a.maxThink == 0:
		a.maxThink, a.thinkDefaulted = localDefaultMaxThink, true
	}
	if _, merr := decisionlog.ParseMode(a.decMode); merr != nil {
		return nil, merr
	}
	if a.games < 1 {
		return nil, fmt.Errorf("--games must be at least 1, got %d", a.games)
	}
	if (a.decLog || a.replays) && a.out == "" {
		return nil, errors.New("--decision-log and --replays need somewhere to write: pass --out DIR")
	}
	if a.printMD && a.printJSON {
		return nil, errors.New("--md and --json are mutually exclusive")
	}
	if !a.printMD && !a.printJSON {
		a.printMD = true
	}
	return a, nil
}

// resolveThinking fills --think and --max-tokens from the environment
// when the flags left them unset, and names the reply budget a thinking
// run will actually use, so the report records it rather than a zero.
func (a *arenaFlags) resolveThinking() error {
	think, maxTokens, err := thinkingFlags(a.think, a.maxTokens)
	if err != nil {
		return err
	}
	a.think, a.maxTokens = think, maxTokens
	return nil
}

func parseSeats(s string) ([]botarena.SeatSpec, error) {
	fields := splitList(s)
	if len(fields) == 0 {
		return nil, errors.New("--seats is required (e.g. --seats heuristic,heuristic)")
	}
	out := make([]botarena.SeatSpec, 0, len(fields))
	for _, f := range fields {
		spec, err := botarena.ParseContestant(f)
		if err != nil {
			return nil, err
		}
		out = append(out, spec)
	}
	return out, nil
}

// parseDecks returns one deck id per seat. An empty list deals the
// synthetic battle deck to everyone, which is what the ungated tests
// and a quick smoke run want. A partial list is refused rather than
// padded: a run where two seats hold curated decks and two hold
// vanilla bears is not a measurement of anything, and silently
// producing one is worse than an error message.
func parseDecks(s string, seats int) ([]string, error) {
	fields := splitList(s)
	if len(fields) == 0 {
		return make([]string, seats), nil
	}
	if len(fields) != seats {
		return nil, fmt.Errorf("--decks has %d entries for %d seats; give one per seat or none at all", len(fields), seats)
	}
	return fields, nil
}

// parseNames returns one tally name per seat, or all-empty for "tally
// each chair under its tier".
//
// It exists for the run where every chair is the SAME tier and the
// thing being compared is something else — four heuristic seats on
// four curated decks, or two configurations of `assisted`. Without it
// that run collapses into a single row that says "heuristic won 25%
// of a four-seat table", which is arithmetic rather than a finding.
func parseNames(s string, seats int) ([]string, error) {
	fields := splitList(s)
	if len(fields) == 0 {
		return make([]string, seats), nil
	}
	if len(fields) != seats {
		return nil, fmt.Errorf("--names has %d entries for %d seats; give one per seat or none at all", len(fields), seats)
	}
	return fields, nil
}

func splitList(s string) []string {
	out := []string{}
	for _, f := range strings.Split(s, ",") {
		if f = strings.TrimSpace(f); f != "" {
			out = append(out, f)
		}
	}
	return out
}

func anyDeck(d []string) bool {
	for _, s := range d {
		if !botarena.IsSynthetic(s) {
			return true
		}
	}
	return false
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if t := strings.TrimSpace(v); t != "" {
			return t
		}
	}
	return ""
}

// config turns parsed flags into the arena's configuration. idx and
// client are passed in rather than resolved here so that the
// expensive halves (a 600 MiB dump, a live endpoint) stay out of the
// tests.
func (a *arenaFlags) config(idx *cards.Index, client model.Client, dl *decisionlog.Logger, runDir string, log *slog.Logger) botarena.Config {
	seats := make([]botarena.SeatSpec, 0, len(a.seats))
	for i, spec := range a.seats {
		spec.Deck, spec.Name = a.decks[i], a.names[i]
		seats = append(seats, spec)
	}
	cfg := botarena.Config{
		Seats: seats, Games: a.games, Seed: a.seed, Rotate: a.rotate, Lockstep: a.lockstep,
		TurnBudget: a.turns, Wall: a.wall, Stall: a.stall, StartingLife: a.life,
		Index: idx, Client: client, MaxThink: a.maxThink, Think: a.think, MaxTokens: a.maxTokens,
		Temperature: a.temperature,
		Models:      tiers.Models{Routine: a.modelID, Frontier: a.frontier},
		DecisionLog: dl, Log: log, Autopass: a.autopass, Pressure: a.pressure,
		Planechase: a.planechase, Format: game.Format(a.format), TwoHeadedGiant: a.twoHeadedGiant, Archenemy: a.archenemy, Emperor: a.emperor, Star: a.star,
		EmperorTeamSize: a.emperorTeamSize, EmperorTeams: a.emperorTeams,
	}
	// botarena.Config.Runner's zero BlockGrace means "production's
	// 4s", so an operator asking for none has to be spelled with a
	// negative duration — otherwise `--block-grace 0` would turn
	// itself back on.
	cfg.Runner.BlockGrace = a.blockGrace
	cfg.Runner.MinThink = a.minThink
	if a.blockGrace <= 0 {
		cfg.Runner.BlockGrace = -1
	}
	if a.replays && runDir != "" {
		cfg.ReplayDir = runDir
	}
	return cfg
}

func runArena(args []string) int {
	out := os.Stdout
	a, err := parseArenaFlags(args, os.Stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		fmt.Fprintf(os.Stderr, "boteval arena: %v\n", err)
		return 2
	}
	progress := io.Writer(out)
	if a.printJSON {
		progress = os.Stderr
	}

	// A model tier with no endpoint is refused rather than quietly
	// downgraded — the same rule the lobby applies to a tier whose
	// model is unavailable. An `assisted` seat with a nil client
	// plays Layer A + B and reports itself as `assisted`, so the run
	// would produce a heuristic's win rate under a model's name.
	var client model.Client
	if a.needsModel {
		// The second return is the chat-completions URL the transport
		// resolved, not an error — it is reported rather than dropped
		// so that "no endpoint is configured" is never printed at an
		// operator who did set one, and so a typo'd endpoint shows up
		// here rather than as a per-window warning an hour in.
		c, url := buildClient(a.endpoint)
		if c == nil || url == "" {
			if a.endpoint != "" {
				fmt.Fprintf(os.Stderr, "boteval arena: --endpoint %q did not resolve to a chat-completions URL\n", a.endpoint)
				return 2
			}
			fmt.Fprintf(os.Stderr, "boteval arena: a model tier was asked for but no endpoint is configured: pass --endpoint or set %s\n", model.EnvOpenAIEndpoint)
			return 2
		}
		say(progress, "model endpoint: %s\n", url)
		if a.modelID == "" {
			fmt.Fprintln(os.Stderr, "boteval arena: a model tier was asked for but no model id is configured: pass --model or set CMDCTRL_BOT_MODEL")
			return 2
		}
		client = c
		if a.thinkDefaulted {
			say(progress, "bot think deadline raised to %s for the local model transport; pass --max-think to choose your own\n", a.maxThink)
		}
		if a.think {
			say(progress, "THINKING IS ON: the model seats think before every answer, reply budget %d tokens, deadline %s\n", a.maxTokens, a.maxThink)
		}
		if a.maxThink < 5*time.Second {
			say(progress, "WARNING: --max-think %s is short for a self-hosted model; windows that overrun it play the HEURISTIC's move under the model tier's name\n", a.maxThink)
		}
	}

	var idx *cards.Index
	if a.needsIndex {
		if idx = loadIndex(progress, a.dump); idx == nil && anyDeck(a.decks) {
			fmt.Fprintln(os.Stderr, "boteval arena: curated decks need a Scryfall dump: pass --dump or set CMDCTRL_SCRYFALL_DUMP")
			return 2
		}
	}
	if a.oracleText {
		if idx == nil {
			fmt.Fprintln(os.Stderr, "boteval arena: --oracle-text needs a Scryfall dump: pass --dump or set CMDCTRL_SCRYFALL_DUMP")
			return 2
		}
		installOracleText(idx)
		say(progress, "oracle text: installed from the dump, as the live server does (#7942)\n")
	}
	if a.planechase {
		if idx == nil {
			fmt.Fprintln(os.Stderr, "boteval arena: --planechase needs a Scryfall dump: pass --dump or set CMDCTRL_SCRYFALL_DUMP")
			return 2
		}
		installPlanarCards(idx)
		say(progress, "planechase: on, with the dump's planes as the communal planar deck (ADR 0216)\n")
	}
	if a.archenemy != 0 {
		if idx == nil {
			fmt.Fprintln(os.Stderr, "boteval arena: --archenemy needs a Scryfall dump: pass --dump or set CMDCTRL_SCRYFALL_DUMP")
			return 2
		}
		installSchemeCards(idx)
		say(progress, "archenemy: chair %d, with the dump's schemes as the scheme deck (ADR 0231)\n", a.archenemy)
	}

	started := time.Now().UTC()
	runDir := ""
	if a.out != "" {
		if runDir, err = createArenaRunDir(a.out, started); err != nil {
			fmt.Fprintf(os.Stderr, "boteval arena: %v\n", err)
			return 1
		}
	}

	var dl *decisionlog.Logger
	if a.decLog {
		dl, err = decisionlog.New(decisionlog.Options{Dir: filepath.Join(runDir, "decisions"), Mode: decisionlog.Mode(a.decMode), MaxBytesPerGame: decisionLogMaxBytes(a.decMaxMiB)})
		if err != nil {
			fmt.Fprintf(os.Stderr, "boteval arena: %v\n", err)
			return 1
		}
		say(progress, "DECISION LOG IS ON: %s — operator-only; it aggregates every seat's own view of a game and must never be attached to a bug report.\n", dl.Dir())
	}

	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	cfg := a.config(idx, client, dl, runDir, log)
	cfg.Note = a.note
	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "boteval arena: %v\n", err)
		return 2
	}

	// Ctrl-C stops between games rather than killing the process, so
	// an interrupted run still writes the summary of what it played.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var jsonl *os.File
	if runDir != "" {
		if jsonl, err = createGamesJSONL(runDir); err != nil {
			fmt.Fprintf(os.Stderr, "boteval arena: %v\n", err)
			return 1
		}
		defer func() { _ = jsonl.Close() }()
		say(progress, "games.jsonl IS OPERATOR-ONLY: a stalled game's entry dumps every seat's legal moves, so the file names castable cards in every hand at the table; never attach it to a bug report.\n")
	}

	say(progress, "arena: %d games, seats [%s], seed %d, rotation %s, schedule %s\n",
		a.games, strings.Join(contestantNames(a.seats), ", "), a.seed, onOff(a.rotate), botarena.Schedule(a.lockstep))
	// The operator's --games is never changed for them; the run says
	// what the seating will actually be, and the report keeps the
	// histogram.
	if w := botarena.ChairBalanceWarning(len(a.seats), a.games, a.rotate); w != "" {
		say(progress, "WARNING: %s\n", w)
	}

	enc := (*json.Encoder)(nil)
	if jsonl != nil {
		enc = json.NewEncoder(jsonl)
	}
	played := 0
	sum, runErr := botarena.Run(ctx, cfg, func(r botarena.GameResult) {
		played++
		verdict := "no single survivor"
		if w := r.WinnerLabel(); w != "" {
			verdict = w + " won"
		}
		if r.Stalled {
			verdict = "STALLED"
		}
		say(progress, "  game %d/%d seed %d: %s at turn %d in %s\n",
			played, a.games, r.Seed, verdict, r.Turns, r.Elapsed.Round(time.Millisecond))
		if enc != nil {
			if eerr := enc.Encode(r); eerr != nil {
				fmt.Fprintf(os.Stderr, "boteval arena: writing games.jsonl: %v\n", eerr)
			}
			_ = jsonl.Sync()
		}
	})
	exit := arenaExit(runErr)
	if exit != 0 {
		fmt.Fprintf(os.Stderr, "boteval arena: %v\n", runErr)
	}

	md := sum.Markdown()
	if runDir != "" {
		if werr := os.WriteFile(filepath.Join(runDir, "summary.md"), []byte(md), 0o644); werr != nil {
			fmt.Fprintf(os.Stderr, "boteval arena: %v\n", werr)
		}
		blob, merr := json.MarshalIndent(sum, "", "  ")
		if merr == nil {
			merr = os.WriteFile(filepath.Join(runDir, "summary.json"), blob, 0o644)
		}
		if merr != nil {
			fmt.Fprintf(os.Stderr, "boteval arena: %v\n", merr)
		}
	}
	if a.printMD {
		say(out, "\n%s", md)
	}
	if a.printJSON {
		blob, merr := json.MarshalIndent(sum, "", "  ")
		if merr != nil {
			fmt.Fprintf(os.Stderr, "boteval arena: %v\n", merr)
		} else {
			say(out, "%s\n", blob)
		}
	}
	if runDir != "" {
		say(progress, "\nartifacts: %s\n", runDir)
	}
	a.tally.record(os.Stderr, "arena", a.tallyEntry(played))
	return exit
}

// tallyEntry is the run's line in the games tally (#8662).
func (a *arenaFlags) tallyEntry(played int) gamestally.Entry {
	tool := "arena"
	if a.pressure {
		tool = "arena-pressure"
	}
	return gamestally.Entry{
		Date:  time.Now(),
		Tool:  tool,
		Rev:   tallyRev(),
		Table: a.tableKind(),
		Seats: len(a.seats),
		Games: played,
		Note:  strings.Join(contestantNames(a.seats), " "),
	}
}

// tableKind names the run's table for the tally: its variant, else its
// format, else commander.
func (a *arenaFlags) tableKind() string {
	var kinds []string
	switch {
	case a.twoHeadedGiant:
		kinds = append(kinds, "two-headed-giant")
	case a.emperor:
		kinds = append(kinds, "emperor")
	case a.star:
		kinds = append(kinds, "star")
	}
	if a.archenemy != 0 {
		kinds = append(kinds, "archenemy")
	}
	if a.planechase {
		kinds = append(kinds, "planechase")
	}
	if a.format != "" {
		kinds = append(kinds, a.format)
	}
	if len(kinds) == 0 {
		return "commander"
	}
	return strings.Join(kinds, "+")
}

// arenaExit is the process's answer to "did this run do what it was
// asked to".
//
// A Ctrl-C is the operator's own decision and is not a failure: the
// run stops between games and the summary describes what it played.
// Anything else is, EVEN WHEN games were played — a run whose sixth
// game could not be started measured six-tenths of what was asked
// for, and a script that reads exit 0 off it will file the report as
// if it were whole. The summary is still written either way: the
// games that played are the evidence.
func arenaExit(runErr error) int {
	if runErr == nil || errors.Is(runErr, context.Canceled) {
		return 0
	}
	return 1
}

// createGamesJSONL opens the run's games.jsonl at 0600.
//
// A stalled game's GameResult carries a StallDump that enumerates
// every seat's legal moves, and the cast moves are enumerated from
// each hand — so the file names castable cards in all four hands.
// That is the same aggregated-hidden-information class ADR 0052
// protects the decision log with, and this is the file an operator
// would reach for when reporting a stall.
func createGamesJSONL(dir string) (*os.File, error) {
	return os.OpenFile(filepath.Join(dir, "games.jsonl"), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
}

func createArenaRunDir(root string, started time.Time) (string, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", err
	}
	base := started.UTC().Format(time.RFC3339Nano)
	for n := 1; ; n++ {
		name := base
		if n > 1 {
			name = fmt.Sprintf("%s-%d", base, n)
		}
		dir := filepath.Join(root, name)
		// 0700: the run directory holds games.jsonl (stall dumps that
		// name every seat's hand), and with --decision-log or
		// --replays it holds whole-table state as well. Same mode ADR
		// 0052 gives the decision log, for the same reason.
		if err := os.Mkdir(dir, 0o700); err == nil {
			return dir, nil
		} else if !errors.Is(err, os.ErrExist) {
			return "", err
		}
	}
}

func contestantNames(seats []botarena.SeatSpec) []string {
	out := make([]string, 0, len(seats))
	for _, s := range seats {
		out = append(out, s.Contestant())
	}
	return out
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

// decisionLogMaxBytes turns --decision-log-max-mib into the logger's
// per-game byte cap: 0 keeps decisionlog's default, a negative value
// lifts the cap.
func decisionLogMaxBytes(mib int64) int64 {
	if mib < 0 {
		return -1
	}
	return mib << 20
}
