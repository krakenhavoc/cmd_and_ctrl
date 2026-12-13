package bot

// schedule.go is /c2-schedule (ADR 0215 §2, slice 7 of #3321): schedule
// a table from Discord, list your upcoming ones, cancel one.
//
//	/c2-schedule new name date time [zone] [players] [length]
//	/c2-schedule list
//	/c2-schedule cancel table
//
// The bot is a thin client of the server's /scheduled routes. It calls
// them with its admin session and ?as_discord_id=<the invoker>; the
// server refuses unless that Discord id has an account the sign-up gate
// admits, and caps that account exactly as if the person had used the
// site (gap 4). Times are read in the zone given, or the zone of the
// person's last scheduled table, and every reply shows them as Discord
// timestamps, which each reader sees in their own zone (§8).

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // IANA zones on a host with no zoneinfo

	"github.com/bwmarrin/discordgo"
)

// CmdSchedule is the command's name.
const CmdSchedule = "c2-schedule"

// The subcommands.
const (
	scheduleNew    = "new"
	scheduleList   = "list"
	scheduleCancel = "cancel"
)

// scheduleDays is how far ahead the date autocomplete offers: the
// server's limit (schedule.MaxAhead).
const scheduleDays = 30

// commonZones are offered when the zone option is empty or matches; any
// other IANA name typed in full is accepted too.
var commonZones = []string{
	"UTC",
	"Europe/London", "Europe/Dublin", "Europe/Lisbon", "Europe/Paris", "Europe/Berlin", "Europe/Madrid",
	"Europe/Rome", "Europe/Amsterdam", "Europe/Brussels", "Europe/Stockholm", "Europe/Oslo", "Europe/Copenhagen",
	"Europe/Helsinki", "Europe/Warsaw", "Europe/Prague", "Europe/Vienna", "Europe/Zurich", "Europe/Athens",
	"Europe/Istanbul", "Europe/Kyiv", "Europe/Moscow",
	"America/New_York", "America/Toronto", "America/Chicago", "America/Denver", "America/Phoenix",
	"America/Los_Angeles", "America/Vancouver", "America/Anchorage", "America/Halifax", "America/St_Johns",
	"America/Mexico_City", "America/Bogota", "America/Lima", "America/Santiago", "America/Sao_Paulo",
	"America/Argentina/Buenos_Aires", "Pacific/Honolulu",
	"Asia/Tokyo", "Asia/Seoul", "Asia/Shanghai", "Asia/Hong_Kong", "Asia/Taipei", "Asia/Singapore",
	"Asia/Manila", "Asia/Bangkok", "Asia/Jakarta", "Asia/Kolkata", "Asia/Dubai", "Asia/Jerusalem",
	"Australia/Perth", "Australia/Adelaide", "Australia/Brisbane", "Australia/Sydney", "Australia/Melbourne",
	"Pacific/Auckland", "Africa/Johannesburg", "Africa/Lagos", "Africa/Cairo", "Africa/Nairobi",
}

// scheduleCommand is the command's definition.
func scheduleCommand() *discordgo.ApplicationCommand {
	minPlayers, minLen := float64(2), float64(120)
	return &discordgo.ApplicationCommand{
		Name:        CmdSchedule,
		Description: "Schedule a cmd_and_ctrl table for later, list yours, or cancel one.",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Name:        scheduleNew,
				Description: "Schedule a table. People reserve seats on its page or with Interested on its event.",
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Options: []*discordgo.ApplicationCommandOption{
					{Name: "name", Description: "The table's name.", Type: discordgo.ApplicationCommandOptionString, Required: true, MaxLength: 80},
					{Name: "date", Description: "The day, YYYY-MM-DD.", Type: discordgo.ApplicationCommandOptionString, Required: true, Autocomplete: true, MaxLength: 10},
					{Name: "time", Description: "The start, such as 19:30 or 7:30pm.", Type: discordgo.ApplicationCommandOptionString, Required: true, MaxLength: 8},
					{Name: "zone", Description: "Your time zone, such as Europe/London. Leave out for your last one.", Type: discordgo.ApplicationCommandOptionString, Autocomplete: true, MaxLength: 64},
					{
						Name: "players", Description: "Players, you included (2 to 4, default 4).", Type: discordgo.ApplicationCommandOptionInteger,
						MinValue: &minPlayers, MaxValue: 4,
					},
					{
						Name: "length", Description: "About how long, in hours (2, 3 or 4; default 3).", Type: discordgo.ApplicationCommandOptionInteger,
						Choices: []*discordgo.ApplicationCommandOptionChoice{
							{Name: "2 hours", Value: 120}, {Name: "3 hours", Value: 180}, {Name: "4 hours", Value: 240},
						},
						MinValue: &minLen, MaxValue: 240,
					},
				},
			},
			{
				Name:        scheduleList,
				Description: "Your upcoming scheduled tables, and the ones you reserved.",
				Type:        discordgo.ApplicationCommandOptionSubCommand,
			},
			{
				Name:        scheduleCancel,
				Description: "Cancel a table you scheduled.",
				Type:        discordgo.ApplicationCommandOptionSubCommand,
				Options: []*discordgo.ApplicationCommandOption{
					{Name: "table", Description: "Which one.", Type: discordgo.ApplicationCommandOptionString, Required: true, Autocomplete: true, MaxLength: 100},
				},
			},
		},
	}
}

// --- the server's side --------------------------------------------------------

// SchedulePlan is a plan as GET /scheduled and the write routes answer
// it: the part the bot shows.
type SchedulePlan struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Host      string `json:"host"`
	StartsAt  int64  `json:"starts_at"`
	Players   int    `json:"players"`
	Status    string `json:"status"`
	OpenSeats int    `json:"open_seats"`
	Waitlist  int    `json:"waitlist"`
	IsHost    bool   `json:"is_host"`
	You       *struct {
		State string `json:"state"`
	} `json:"you"`
}

// ScheduleList is GET /scheduled.
type ScheduleList struct {
	Plans    []SchedulePlan `json:"plans"`
	LastZone string         `json:"last_zone"`
}

// ScheduleDraft is POST /scheduled's body.
type ScheduleDraft struct {
	Name          string `json:"name"`
	StartsAt      int64  `json:"starts_at"`
	Zone          string `json:"zone"`
	Players       int    `json:"players,omitempty"`
	LengthMinutes int    `json:"length_minutes,omitempty"`
}

// ScheduleError is a refusal from the server, with its message, which
// is written for the person.
type ScheduleError struct {
	Status  int
	Message string
}

func (e *ScheduleError) Error() string { return e.Message }

// scheduleCall sends one /scheduled request as discordID ("" for the
// bot's own view, /c2-games) and decodes a 2xx answer into out.
func (c *ServerClient) scheduleCall(ctx context.Context, method, path, discordID string, payload, out any) error {
	var body []byte
	if payload != nil {
		var err error
		if body, err = json.Marshal(payload); err != nil {
			return err
		}
	}
	u := c.baseURL + path
	if discordID != "" {
		u += "?as_discord_id=" + url.QueryEscape(discordID)
	}
	resp, err := c.doAuthorized(ctx, func(token string) (*http.Response, error) {
		req, err := http.NewRequestWithContext(ctx, method, u, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := c.http.Do(req)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrServerUnreachable, err)
		}
		return resp, nil
	})
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusUnauthorized {
		return ErrUnauthorized
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&e)
		if e.Error == "" {
			e.Error = "The game server refused that."
		}
		return &ScheduleError{Status: resp.StatusCode, Message: e.Error}
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// ListSchedule is GET /scheduled as discordID ("" for the bot's view).
func (c *ServerClient) ListSchedule(ctx context.Context, discordID string) (ScheduleList, error) {
	var out ScheduleList
	err := c.scheduleCall(ctx, http.MethodGet, "/scheduled", discordID, nil, &out)
	return out, err
}

// CreateSchedule is POST /scheduled as discordID.
func (c *ServerClient) CreateSchedule(ctx context.Context, discordID string, d ScheduleDraft) (SchedulePlan, error) {
	var out SchedulePlan
	err := c.scheduleCall(ctx, http.MethodPost, "/scheduled", discordID, d, &out)
	return out, err
}

// CancelSchedule is DELETE /scheduled/{id} as discordID.
func (c *ServerClient) CancelSchedule(ctx context.Context, discordID, id string) (SchedulePlan, error) {
	var out SchedulePlan
	err := c.scheduleCall(ctx, http.MethodDelete, "/scheduled/"+url.PathEscape(id), discordID, nil, &out)
	return out, err
}

// --- the command ------------------------------------------------------------

// scheduleOptions is the subcommand and its options.
func scheduleOptions(data discordgo.ApplicationCommandInteractionData) (string, []*discordgo.ApplicationCommandInteractionDataOption) {
	if len(data.Options) == 0 {
		return "", nil
	}
	return data.Options[0].Name, data.Options[0].Options
}

func intOption(opts []*discordgo.ApplicationCommandInteractionDataOption, name string) int {
	for _, o := range opts {
		if o.Name == name && o.Type == discordgo.ApplicationCommandOptionInteger {
			return int(o.IntValue())
		}
	}
	return 0
}

// handleSchedule runs /c2-schedule.
func (h *Handler) handleSchedule(ctx context.Context, s *discordgo.Session, i *discordgo.InteractionCreate,
	data discordgo.ApplicationCommandInteractionData) {
	_ = s.InteractionRespond(i.Interaction, h.scheduleReply(ctx, i, data))
}

// scheduleReply is /c2-schedule's answer, split from the response so it
// can be tested without a live session.
func (h *Handler) scheduleReply(ctx context.Context, i *discordgo.InteractionCreate,
	data discordgo.ApplicationCommandInteractionData) *discordgo.InteractionResponse {
	who := invokerID(i)
	if who == "" {
		return ephemeralResponse("Run this in the server, not in a DM.")
	}
	sub, opts := scheduleOptions(data)
	switch sub {
	case scheduleNew:
		return h.scheduleNew(ctx, who, opts)
	case scheduleList:
		return h.scheduleListReply(ctx, who)
	case scheduleCancel:
		plan, err := h.client.CancelSchedule(ctx, who, strings.TrimSpace(stringOption(opts, "table")))
		if err != nil {
			return ephemeralResponse(scheduleErrorMessage(err))
		}
		return ephemeralResponse(fmt.Sprintf("Cancelled **%s**. The people on its list are told.", plan.Name))
	}
	return ephemeralResponse("Unknown subcommand.")
}

func (h *Handler) scheduleNew(ctx context.Context, who string, opts []*discordgo.ApplicationCommandInteractionDataOption) *discordgo.InteractionResponse {
	zone := strings.TrimSpace(stringOption(opts, "zone"))
	if zone == "" {
		if l, err := h.client.ListSchedule(ctx, who); err == nil {
			zone = l.LastZone
		}
	}
	if zone == "" {
		return ephemeralResponse("Which time zone? Give `zone`, such as Europe/London or America/New_York.")
	}
	at, err := parseScheduleTime(stringOption(opts, "date"), stringOption(opts, "time"), zone)
	if err != nil {
		return ephemeralResponse(err.Error())
	}
	plan, err := h.client.CreateSchedule(ctx, who, ScheduleDraft{
		Name: strings.TrimSpace(stringOption(opts, "name")), StartsAt: at.UnixMilli(), Zone: zone,
		Players: intOption(opts, "players"), LengthMinutes: intOption(opts, "length"),
	})
	if err != nil {
		return ephemeralResponse(scheduleErrorMessage(err))
	}
	link := scheduledURL(h.cfg.ClientBaseURL, plan.ID)
	return &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Embeds: []*discordgo.MessageEmbed{{
				Title: "Scheduled: " + plan.Name,
				Description: fmt.Sprintf("<t:%d:F> (<t:%d:R>) · %d players · hosted by %s\nReserve a seat: %s",
					plan.StartsAt/1000, plan.StartsAt/1000, plan.Players, plan.Host, link),
				Color: 0x5865F2,
			}},
			AllowedMentions: &discordgo.MessageAllowedMentions{},
		},
	}
}

func (h *Handler) scheduleListReply(ctx context.Context, who string) *discordgo.InteractionResponse {
	l, err := h.client.ListSchedule(ctx, who)
	if err != nil {
		return ephemeralResponse(scheduleErrorMessage(err))
	}
	mine := ownPlans(l.Plans)
	if len(mine) == 0 {
		return ephemeralResponse("You have no upcoming scheduled tables. Run `/c2-schedule new` to schedule one.")
	}
	var b strings.Builder
	b.WriteString("**Your scheduled tables:**\n")
	for _, p := range mine {
		role := "host"
		if !p.IsHost && p.You != nil {
			role = p.You.State
		}
		fmt.Fprintf(&b, "• **%s** — <t:%d:F> · %s · %s\n", p.Name, p.StartsAt/1000, role, scheduledURL(h.cfg.ClientBaseURL, p.ID))
	}
	return ephemeralResponse(b.String())
}

// ownPlans are the upcoming plans the person hosts or is on the list of.
func ownPlans(all []SchedulePlan) []SchedulePlan {
	var out []SchedulePlan
	for _, p := range all {
		if p.Status != "scheduled" && p.Status != "open" {
			continue
		}
		if p.IsHost || (p.You != nil && p.You.State != "removed" && p.You.State != "lapsed") {
			out = append(out, p)
		}
	}
	return out
}

// scheduledURL is the plan's page on the site.
func scheduledURL(clientBase, id string) string {
	return strings.TrimRight(clientBase, "/") + "/#/scheduled/" + id
}

// scheduleErrorMessage is what a refusal says to the person.
func scheduleErrorMessage(err error) string {
	var se *ScheduleError
	if errors.As(err, &se) {
		return se.Message
	}
	return inviteErrorMessage(err)
}

// parseScheduleTime reads date (YYYY-MM-DD) and clock (19:30, 7:30pm,
// 7pm) in zone.
func parseScheduleTime(date, clock, zone string) (time.Time, error) {
	loc, err := time.LoadLocation(strings.TrimSpace(zone))
	if err != nil || strings.TrimSpace(zone) == "" {
		return time.Time{}, fmt.Errorf("`%s` isn't a time zone I know. Use a name such as Europe/London", zone)
	}
	day, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(date), loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("the date is YYYY-MM-DD, such as 2026-12-18")
	}
	hh, mm, ok := parseClock(clock)
	if !ok {
		return time.Time{}, fmt.Errorf("the time is like 19:30 or 7:30pm")
	}
	return time.Date(day.Year(), day.Month(), day.Day(), hh, mm, 0, 0, loc), nil
}

func parseClock(s string) (int, int, bool) {
	s = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), " ", ""))
	pm, am := strings.HasSuffix(s, "pm"), strings.HasSuffix(s, "am")
	s = strings.TrimSuffix(strings.TrimSuffix(s, "pm"), "am")
	hs, ms, found := strings.Cut(s, ":")
	if !found {
		ms = "0"
	}
	h, err1 := strconv.Atoi(hs)
	m, err2 := strconv.Atoi(ms)
	if err1 != nil || err2 != nil || m < 0 || m > 59 {
		return 0, 0, false
	}
	switch {
	case pm || am:
		if h < 1 || h > 12 {
			return 0, 0, false
		}
		h %= 12
		if pm {
			h += 12
		}
	case h < 0 || h > 23:
		return 0, 0, false
	}
	return h, m, true
}

// --- autocomplete -----------------------------------------------------------

// scheduleAutocomplete answers the focused option of /c2-schedule.
func (h *Handler) scheduleAutocomplete(ctx context.Context, i *discordgo.InteractionCreate,
	data discordgo.ApplicationCommandInteractionData) []*discordgo.ApplicationCommandOptionChoice {
	_, opts := scheduleOptions(data)
	var name, typed string
	for _, o := range opts {
		if o.Focused {
			name, typed = o.Name, strings.TrimSpace(o.StringValue())
		}
	}
	switch name {
	case "date":
		return dateChoices(h.clock(), typed)
	case "zone":
		last := ""
		if l, err := h.client.ListSchedule(ctx, invokerID(i)); err == nil {
			last = l.LastZone
		}
		return zoneChoices(typed, last)
	case "table":
		l, err := h.client.ListSchedule(ctx, invokerID(i))
		if err != nil {
			return nil
		}
		var out []*discordgo.ApplicationCommandOptionChoice
		for _, p := range l.Plans {
			if !p.IsHost || p.Status != "scheduled" {
				continue
			}
			if typed != "" && !strings.Contains(strings.ToLower(p.Name), strings.ToLower(typed)) {
				continue
			}
			label := fmt.Sprintf("%s — %s UTC", p.Name, time.UnixMilli(p.StartsAt).UTC().Format("Mon 2 Jan 15:04"))
			out = append(out, &discordgo.ApplicationCommandOptionChoice{Name: cutLabel(label), Value: p.ID})
		}
		return out
	}
	return nil
}

// dateChoices are the next scheduleDays days from now, those matching
// what was typed, at most 25 (Discord's limit).
func dateChoices(now time.Time, typed string) []*discordgo.ApplicationCommandOptionChoice {
	var out []*discordgo.ApplicationCommandOptionChoice
	for d := 0; d <= scheduleDays && len(out) < 25; d++ {
		day := now.AddDate(0, 0, d)
		value := day.Format("2006-01-02")
		label := value + " (" + day.Format("Mon 2 Jan") + ")"
		if typed != "" && !strings.Contains(strings.ToLower(label), strings.ToLower(typed)) {
			continue
		}
		out = append(out, &discordgo.ApplicationCommandOptionChoice{Name: label, Value: value})
	}
	return out
}

// zoneChoices is last first when nothing is typed, then the common zones
// matching what was typed; a full IANA name typed is offered as is.
func zoneChoices(typed, last string) []*discordgo.ApplicationCommandOptionChoice {
	seen := map[string]bool{}
	var out []*discordgo.ApplicationCommandOptionChoice
	add := func(z string) {
		if z == "" || seen[z] || len(out) >= 25 {
			return
		}
		seen[z] = true
		out = append(out, &discordgo.ApplicationCommandOptionChoice{Name: z, Value: z})
	}
	if typed == "" {
		add(last)
	} else if _, err := time.LoadLocation(typed); err == nil && strings.Contains(typed, "/") {
		add(typed)
	}
	q := strings.ToLower(strings.ReplaceAll(typed, " ", "_"))
	matches := make([]string, 0, len(commonZones))
	for _, z := range commonZones {
		if q == "" || strings.Contains(strings.ToLower(z), q) {
			matches = append(matches, z)
		}
	}
	sort.Strings(matches)
	for _, z := range matches {
		add(z)
	}
	return out
}

func cutLabel(s string) string {
	if r := []rune(s); len(r) > 100 {
		return string(r[:100])
	}
	return s
}

// withScheduled adds the upcoming scheduled tables to /c2-games' answer.
func withScheduled(resp *discordgo.InteractionResponse, plans []SchedulePlan, clientBase string) *discordgo.InteractionResponse {
	var b strings.Builder
	for _, p := range plans {
		if p.Status != "scheduled" {
			continue
		}
		fmt.Fprintf(&b, "• **%s** — <t:%d:F> · %d of %d seats open", p.Name, p.StartsAt/1000, p.OpenSeats, max(0, p.Players-1))
		if p.Waitlist > 0 {
			fmt.Fprintf(&b, " · %d waiting", p.Waitlist)
		}
		fmt.Fprintf(&b, " · %s\n", scheduledURL(clientBase, p.ID))
	}
	if b.Len() == 0 || resp == nil || resp.Data == nil {
		return resp
	}
	content := resp.Data.Content
	if strings.HasPrefix(content, "No games right now") {
		content = "No games right now."
	}
	resp.Data.Content = strings.TrimRight(content, "\n") + "\n\n**Scheduled:**\n" + b.String()
	return resp
}
