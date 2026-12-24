package model

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// openai.go is the second transport, and it exists because the first
// one costs money. It speaks POST /v1/chat/completions — the shape
// Ollama, LM Studio, llama.cpp's server and vLLM all expose — so a
// deployment can point the bot at a model running on its own hardware
// and never touch a hosted API.
//
// anthropic.go's doc says the swap point is "implement Client with
// the SDK and delete this file". This is that seam used in the other
// direction: a second implementation of a two-method interface, under
// the same constraints as the first — raw net/http (server/go.mod
// keeps its dependencies few on purpose), no
// streaming, no tools, no retries, and ctx is the deadline that
// matters.
//
// # What is deliberately NOT sent
//
// Prompt caching is Anthropic-specific. There is no
// OpenAI-compatible equivalent of a cache breakpoint, so Block.Cache
// is dropped rather than translated into something that looks like
// it: the system blocks are flattened into one system message, and
// the cache fields of Usage come back ZERO rather than guessed. A
// local deployment's metrics then say, truthfully, that it paid no
// cache reads — which is also why the cost arithmetic in ADR 0033 §5
// does not apply to it (there is no per-token cost to account for).
//
// Nothing else Anthropic-shaped travels either: no cache_control, no
// `thinking` block, no output_config.effort. Several of these servers
// are strict about unknown fields and answer 400, and a model that
// has never heard of "effort" loses nothing by not being asked for
// it.
//
// # Thinking is off by default, and that is a deadline decision
//
// Turning thinking off takes TWO fields, not one, and both were
// measured against a real host: Ollama 0.34.0 running qwen3:14b, on
// POST /v1/chat/completions. Sending Ollama's native `think: false`
// on that endpoint does NOTHING — the model still thinks, `content`
// comes back empty, `finish_reason` is `length`, and the thinking
// text is sitting in `message.reasoning`. The field that endpoint
// actually honours is `reasoning_effort`; `"none"` was verified to
// suppress thinking (a valid `{"index": 1}` answer in 7 output
// tokens). So this client sends BOTH: `think: false`, kept because
// older or newer Ollama builds and other OpenAI-compatible servers
// (LM Studio, llama.cpp, vLLM) may honour it, and
// `reasoning_effort: "none"`, which is what actually works on the
// endpoint this was tested against. Either field turning thinking off
// is enough; sending both costs nothing on a server that ignores one
// of them.
//
// Without this, a hybrid-thinking model — qwen3 among them — inside a
// 2-to-20 second budget spends the whole budget on thinking tokens
// and answers nothing. The funnel scores that as a malformed reply
// and plays the heuristic's move: a seat labelled `assisted` playing
// Layer B on every window, which is the failure this whole tier
// system exists to prevent. So the default is off, and
// Request.Thinking == "adaptive" is what turns it back on — sending
// `think: true` and omitting `reasoning_effort` so the model uses its
// own default effort.
//
// A server that rejects either unknown field can be told to stop
// sending both with CMDCTRL_OPENAI_SEND_THINK=0.
//
// # Thinking on, as an experiment (#2196)
//
// CMDCTRL_BOT_THINK=1 (and boteval's --think) sets the decision
// profiles to "adaptive" with a reply budget in the thousands
// (Config.WithThinking). Measured on Ollama 0.35.1 with
// qwen3.6:35b-a3b: `think: true` with the json_schema below WORKS —
// the thinking lands in `message.reasoning`, unconstrained, and
// `content` is the schema-constrained JSON, written after it. The
// failure ADR 0052 §7 names is unchanged: thinking that reaches
// max_tokens leaves `content` empty with finish_reason "length", which
// is a malformed reply. The answer is only ever read from `content`;
// Response.Reasoning is recorded (its length goes into the decision
// record and the trace) and never parsed.
//
// A server that returns the thinking INLINE, as a leading
// `<think>…</think>` block in `content`, has that block moved into
// Response.Reasoning, so a brace in the model's draft is never read as
// its answer.
//
// # The reply is constrained to the listed moves (#2196)
//
// A move-pick request (Request.Choices non-empty) carries
// `response_format: json_schema` whose `index` is an integer enum of
// exactly the listed indices and whose `move` is a string enum of their
// labels, in that order, then `why`. A server that applies the schema
// as a grammar — Ollama does — cannot emit a number that is not on the
// list, which was half of qwen3.6:35b-a3b's replies on the probe's
// window before this. ADR 0052 §7 designs the same field with a
// scratchpad before the index; this is the constraint without the
// scratchpad.
//
// A server that 400s on `response_format` gets the same request once
// more without it, and if that one succeeds the client stops sending
// the schema for the rest of its life (SchemaRefused). The reply is
// then exactly what it was before #2196, and ResolveAnswer's label
// check still covers it.
//
// # The deadline is the real hazard
//
// ADR 0033 §10 gives `assisted` a 2s hard deadline, sized for a
// hosted cheap model. A 7B model on consumer hardware will blow that
// routinely, and the funnel's designed response — fall back to Layer
// B — would then fire on every single window: heuristic play wearing
// the "assisted" label, which is exactly the silent downgrade
// aiseat/tier.go forbids. So the deadline is configurable per
// deployment (CMDCTRL_BOT_MAX_THINK, wired in main.go), the local
// transport gets a larger default, and a call that runs out of time
// is logged as a TIMEOUT rather than folded into the generic failure
// count — see Stats.ModelTimeouts.

const (
	// openAIDefaultPath is appended to an endpoint that names only a
	// host or an API root.
	openAIChatPath = "/chat/completions"
	openAIAPIRoot  = "/v1"
	// defaultOpenAIEndpoint is a stock Ollama on the same machine.
	// It is what CMDCTRL_OPENAI_ENDPOINT=1 means, and the value to
	// override when the model runs on another box on the LAN.
	defaultOpenAIEndpoint = "http://localhost:11434" + openAIAPIRoot + openAIChatPath
	// openAIDefaultBudget is this transport's own HTTP timeout when
	// the caller supplies no deadline. Generous next to the
	// Anthropic client's because the machine answering is usually
	// under the same desk.
	openAIDefaultBudget = 120 * time.Second
)

// OpenAIClient calls an OpenAI-compatible /v1/chat/completions
// endpoint. It is the local-LLM transport, and it is equally happy
// talking to a hosted provider that speaks the same shape.
type OpenAIClient struct {
	// Endpoint is the chat-completions URL. A bare host
	// ("http://localhost:11434") or an API root
	// ("http://localhost:1234/v1") is completed for you. Required.
	Endpoint string
	// APIKey is sent as `Authorization: Bearer`. EMPTY IS LEGAL and
	// is the common case: a local server usually authenticates
	// nobody. This is the one behavioural difference from the
	// Anthropic client, where an empty key means "no transport".
	APIKey string
	// Label names the transport in logs and in the startup banner.
	// Empty reports "openai-compatible".
	Label string
	// OmitThink stops this client from sending the `think` field AND
	// the `reasoning_effort` field, for a server strict enough to
	// reject one of them. The cost of setting it is that a
	// hybrid-thinking model goes back to thinking, which on a tight
	// deadline means no answer — see the file comment.
	OmitThink bool
	// HTTP is the client used for the call. Nil builds one with a
	// conservative timeout; the per-call deadline that actually
	// matters comes from ctx.
	HTTP *http.Client

	// schemaRefused latches once the server has answered a request
	// carrying response_format with a 400 and the same request
	// without it with a 2xx. See the file comment.
	schemaRefused atomic.Bool
}

// maxCompletionModels remembers, for the life of the process, which
// endpoint and model refused max_tokens and took max_completion_tokens
// instead. It is package-level, not a field of OpenAIClient, because the
// own-key path builds a fresh client for every Test press and every time
// a seat re-reads its key (modelkeys.Service.clientFor), and the answer
// belongs to the provider and model, not to one client. See Complete.
var maxCompletionModels sync.Map // maxCompletionKey -> struct{}

type maxCompletionKey struct{ endpoint, model string }

// SchemaRefused reports whether this server refused the json_schema
// response_format, so the client has stopped sending it.
func (c *OpenAIClient) SchemaRefused() bool { return c != nil && c.schemaRefused.Load() }

// Env vars this transport reads. Named for the wire shape rather
// than for any one server, because the whole point is that four of
// them speak it.
const (
	// EnvOpenAIEndpoint turns this transport ON. Unset means the
	// server has no local model and NewOpenAIClient returns nil.
	EnvOpenAIEndpoint = "CMDCTRL_OPENAI_ENDPOINT"
	// EnvOpenAIKey is optional — see OpenAIClient.APIKey.
	EnvOpenAIKey = "CMDCTRL_OPENAI_API_KEY"
	// EnvOpenAISendThink set to a falsey value stops the client
	// sending `think` AND `reasoning_effort` — see
	// OpenAIClient.OmitThink.
	EnvOpenAISendThink = "CMDCTRL_OPENAI_SEND_THINK"
)

// NewOpenAIClient builds the transport from the environment, and
// returns nil when CMDCTRL_OPENAI_ENDPOINT is unset. A nil Client is
// not an error anywhere in this package: it is how a deployment
// without a local model falls through to the Anthropic client, or to
// no model at all.
//
// The variable being SET is what enables the transport, and that is
// deliberate: defaulting it on would make the model tiers report
// themselves available on every server, pointed at a port with
// nothing behind it. Set it to a URL, or to "1" for a stock Ollama on
// this machine (defaultOpenAIEndpoint).
func NewOpenAIClient() *OpenAIClient {
	endpoint := strings.TrimSpace(os.Getenv(EnvOpenAIEndpoint))
	if endpoint == "" {
		return nil
	}
	switch strings.ToLower(endpoint) {
	case "1", "true", "yes", "on", "default", "localhost", "ollama":
		endpoint = defaultOpenAIEndpoint
	}
	c := &OpenAIClient{
		Endpoint: endpoint,
		APIKey:   strings.TrimSpace(os.Getenv(EnvOpenAIKey)),
	}
	// Sending `think: false` and `reasoning_effort: "none"` is the
	// default because a hybrid-thinking model on a deadline is a model
	// that does not answer. The escape hatch is for a server that
	// rejects one of the fields.
	if raw := strings.TrimSpace(strings.ToLower(os.Getenv(EnvOpenAISendThink))); raw != "" {
		switch raw {
		case "0", "false", "no", "off":
			c.OmitThink = true
		}
	}
	return c
}

// Name identifies the transport.
func (c *OpenAIClient) Name() string {
	if c != nil && c.Label != "" {
		return c.Label
	}
	return "openai-compatible"
}

// URL is the fully-qualified chat-completions endpoint this client
// will POST to. Exported because the boot log should say exactly
// where the bot is dialling — a typo'd port is otherwise a per-window
// warning and nothing else.
func (c *OpenAIClient) URL() string {
	return openAIChatURL(c.Endpoint)
}

// openAIChatURL completes a configured endpoint. The four servers
// this targets are configured by their users in three different ways
// — bare host, API root, or the full path — and guessing correctly is
// worth more than insisting on one of them.
func openAIChatURL(endpoint string) string {
	e := strings.TrimRight(strings.TrimSpace(endpoint), "/")
	switch {
	case e == "":
		return ""
	case strings.HasSuffix(e, openAIChatPath):
		return e
	case strings.HasSuffix(e, openAIAPIRoot):
		return e + openAIChatPath
	default:
		return e + openAIAPIRoot + openAIChatPath
	}
}

// --- wire types ----------------------------------------------------

type openAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	// Reasoning and ReasoningContent are where a thinking model's
	// chain-of-thought lands when the endpoint sends it back
	// separately from Content — which is exactly what happened when
	// `think: false` was ignored: Content came back empty and the
	// thinking was here. Ollama 0.34 with qwen3 uses `reasoning`;
	// other servers use `reasoning_content`; whichever is non-empty
	// goes into Response.Reasoning.
	//
	// They are DECODE-ONLY: `omitempty` keeps them off the wire on
	// the way out, and nothing parses them for an answer. They exist
	// so that failure is visible — to a log, to a decision trace and
	// to `boteval probe` — instead of silently discarded.
	Reasoning        string `json:"reasoning,omitempty"`
	ReasoningContent string `json:"reasoning_content,omitempty"`
}

type openAIRequest struct {
	Model    string          `json:"model"`
	Messages []openAIMessage `json:"messages"`
	// Exactly one of MaxTokens and MaxCompletionTokens is sent. Newer
	// OpenAI models refuse max_tokens and want the other; the client
	// switches once a server says so (see Complete).
	MaxTokens           int `json:"max_tokens,omitempty"`
	MaxCompletionTokens int `json:"max_completion_tokens,omitempty"`
	// Temperature and Seed are Request's own, absent when nil. Pointers,
	// because 0 is a value to send.
	Temperature *float64 `json:"temperature,omitempty"`
	Seed        *int64   `json:"seed,omitempty"`
	// Think is Ollama's hybrid-thinking switch. A POINTER because
	// the difference between "false" and "absent" is the whole
	// point: false turns a thinking model off, absent leaves it on.
	//
	// Measured against a real host (Ollama 0.34.0, qwen3:14b) this
	// field is IGNORED on POST /v1/chat/completions: the model kept
	// thinking, content came back empty, finish_reason was "length".
	// It is kept anyway — older/newer Ollama builds and other
	// OpenAI-compatible servers may still honour it — alongside
	// ReasoningEffort below, which is the field that actually turned
	// thinking off on the endpoint this was tested against.
	Think *bool `json:"think,omitempty"`
	// ReasoningEffort is the field /v1/chat/completions actually
	// honours on Ollama. "none" was verified to suppress thinking
	// (a valid, short answer came back). Empty omits the field,
	// which leaves the model at its own default effort — used when
	// Request.Thinking == "adaptive".
	ReasoningEffort string `json:"reasoning_effort,omitempty"`
	// ResponseFormat constrains a move-pick reply to the listed moves.
	// Nil on an improvisation call and once the server has refused it.
	ResponseFormat *openAIResponseFormat `json:"response_format,omitempty"`
}

type openAIResponseFormat struct {
	Type       string           `json:"type"`
	JSONSchema openAIJSONSchema `json:"json_schema"`
}

type openAIJSONSchema struct {
	Name   string           `json:"name"`
	Strict bool             `json:"strict"`
	Schema choiceSchemaBody `json:"schema"`
}

// choiceSchemaBody is a JSON Schema object for the reply. It is a
// struct rather than a map because a grammar-constrained server emits
// properties in the order the schema lists them, and Go marshals a
// struct's fields in declaration order and a map's keys sorted.
type choiceSchemaBody struct {
	Type                 string            `json:"type"`
	Properties           choiceSchemaProps `json:"properties"`
	Required             []string          `json:"required"`
	AdditionalProperties bool              `json:"additionalProperties"`
}

// choiceSchemaProps is the reply's properties in emission order: the
// number, then the label it names, then the reason.
type choiceSchemaProps struct {
	Index schemaEnum[int]    `json:"index"`
	Move  schemaEnum[string] `json:"move"`
	Why   schemaString       `json:"why"`
}

type schemaEnum[T int | string] struct {
	Type string `json:"type"`
	Enum []T    `json:"enum"`
}

type schemaString struct {
	Type string `json:"type"`
}

// choiceFormat is the response_format for a move-pick request: the
// listed indices and nothing else, and the listed labels, each once.
// Nil when there is nothing to constrain to.
func choiceFormat(choices []Choice) *openAIResponseFormat {
	if len(choices) == 0 {
		return nil
	}
	idx := make([]int, 0, len(choices))
	labels := make([]string, 0, len(choices))
	seen := make(map[string]bool, len(choices))
	for _, c := range choices {
		idx = append(idx, c.Index)
		// Two untapped Mountains are two moves with one label. An
		// enum lists a value once.
		if !seen[c.Label] {
			seen[c.Label] = true
			labels = append(labels, c.Label)
		}
	}
	return &openAIResponseFormat{
		Type: "json_schema",
		JSONSchema: openAIJSONSchema{
			Name:   "move_choice",
			Strict: true,
			Schema: choiceSchemaBody{
				Type: "object",
				Properties: choiceSchemaProps{
					Index: schemaEnum[int]{Type: "integer", Enum: idx},
					Move:  schemaEnum[string]{Type: "string", Enum: labels},
					Why:   schemaString{Type: "string"},
				},
				Required: []string{"index", "move", "why"},
			},
		},
	}
}

type openAIChoice struct {
	Index        int           `json:"index"`
	Message      openAIMessage `json:"message"`
	FinishReason string        `json:"finish_reason"`
}

type openAIUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	// PromptTokensDetails.CachedTokens is the server's own
	// prefix-cache hit count. Ollama reports it; it is how a
	// deployment can tell whether the static system block is being
	// re-prefilled on every window (four seats thrashing one KV
	// slot) or reused.
	PromptTokensDetails struct {
		CachedTokens int `json:"cached_tokens"`
	} `json:"prompt_tokens_details"`
}

type openAIResponse struct {
	Model   string         `json:"model"`
	Choices []openAIChoice `json:"choices"`
	Usage   openAIUsage    `json:"usage"`
	Error   *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

// Complete makes one chat-completions call.
func (c *OpenAIClient) Complete(ctx context.Context, req Request) (Response, error) {
	if c == nil || strings.TrimSpace(c.Endpoint) == "" {
		return Response{}, ErrNoClient
	}
	body := openAIRequest{Model: req.Model, Temperature: req.Temperature, Seed: req.Seed}
	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = 256
	}
	if _, ok := maxCompletionModels.Load(maxCompletionKey{c.URL(), req.Model}); ok {
		body.MaxCompletionTokens = maxTokens
	} else {
		body.MaxTokens = maxTokens
	}
	if !c.OmitThink {
		// "" and "disabled" both mean off, which is the default for
		// this transport: the alternative is a model that spends the
		// whole deadline thinking and answers nothing. "adaptive" is
		// the caller explicitly asking for it back.
		//
		// Both fields are sent when thinking should be off: `think`
		// for a server that honours it, `reasoning_effort` for one
		// that (like Ollama's /v1 endpoint, measured) does not. When
		// thinking should stay on, `think: true` is sent and
		// ReasoningEffort is left empty so the model keeps its own
		// default effort.
		adaptive := req.Thinking == ThinkingAdaptive
		think := adaptive
		body.Think = &think
		if !adaptive {
			body.ReasoningEffort = "none"
		}
	}
	// The static blocks become ONE system message. The cache
	// breakpoint is dropped, not translated: see the file comment.
	if sys := flattenBlocks(req.System); sys != "" {
		body.Messages = append(body.Messages, openAIMessage{Role: "system", Content: sys})
	}
	body.Messages = append(body.Messages, openAIMessage{Role: "user", Content: req.User})
	if !c.schemaRefused.Load() {
		body.ResponseFormat = choiceFormat(req.Choices)
	}

	resp, err := c.post(ctx, body)
	var apiErr *APIError
	if errors.As(err, &apiErr) && body.MaxTokens > 0 && refusesMaxTokens(apiErr) {
		// The newer OpenAI models refuse max_tokens and want
		// max_completion_tokens. Ask once more with that instead; only
		// a success proves it, so only a success is remembered for this
		// model. The retry replaces body either way, so a schema retry
		// below carries the same field.
		retry := body
		retry.MaxTokens, retry.MaxCompletionTokens = 0, body.MaxTokens
		body = retry
		if resp, err = c.post(ctx, body); err == nil {
			maxCompletionModels.Store(maxCompletionKey{c.URL(), req.Model}, struct{}{})
		}
	}
	if body.ResponseFormat != nil && errors.As(err, &apiErr) && apiErr.Status == http.StatusBadRequest {
		// The schema may be what the server refused. Ask once more
		// without it; only a success proves that, so only a success
		// stops it being sent.
		body.ResponseFormat = nil
		if resp, err = c.post(ctx, body); err == nil {
			c.schemaRefused.Store(true)
		}
	}
	return resp, err
}

// refusesMaxTokens reports whether a 400 says the server does not take
// max_tokens, as opposed to any other 400.
func refusesMaxTokens(e *APIError) bool {
	if e == nil || e.Status != http.StatusBadRequest {
		return false
	}
	msg := strings.ToLower(e.Kind + " " + e.Message)
	return strings.Contains(msg, "max_tokens") &&
		(strings.Contains(msg, "max_completion_tokens") || strings.Contains(msg, "unsupported"))
}

// post makes one HTTP round trip and decodes it.
func (c *OpenAIClient) post(ctx context.Context, body openAIRequest) (Response, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return Response{}, fmt.Errorf("openai: marshal request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL(), bytes.NewReader(raw))
	if err != nil {
		return Response{}, fmt.Errorf("openai: build request: %w", err)
	}
	httpReq.Header.Set("content-type", "application/json")
	if c.APIKey != "" {
		httpReq.Header.Set("authorization", "Bearer "+c.APIKey)
	}

	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: openAIDefaultBudget}
	}
	resp, err := hc.Do(httpReq)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			return Response{}, err
		}
		// The local case makes this the LIKELY error rather than an
		// exotic one: the model server is simply not running yet.
		return Response{}, fmt.Errorf("%w: %v", ErrOutage, err)
	}
	defer func() { _ = resp.Body.Close() }()

	payload, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Response{}, fmt.Errorf("openai: read response: %w", err)
	}
	var out openAIResponse
	if jerr := json.Unmarshal(payload, &out); jerr != nil && resp.StatusCode/100 == 2 {
		return Response{}, fmt.Errorf("openai: decode response: %w", jerr)
	}
	if resp.StatusCode/100 != 2 {
		e := &APIError{Status: resp.StatusCode, Provider: "openai"}
		if out.Error != nil {
			e.Kind, e.Message = out.Error.Type, out.Error.Message
		} else {
			e.Message = strings.TrimSpace(string(payload))
		}
		return Response{}, e
	}
	if len(out.Choices) == 0 {
		return Response{}, fmt.Errorf("openai: reply had no choices")
	}
	// Whichever of the two reasoning fields the server used, it goes
	// into Response.Reasoning so the failure this file is about — a
	// thinking model that filled its budget with reasoning and left
	// Content empty — is visible in a log instead of just showing up
	// as FallbackMalformed with no explanation.
	msg := out.Choices[0].Message
	reasoning := msg.Reasoning
	if reasoning == "" {
		reasoning = msg.ReasoningContent
	}
	text := msg.Content
	if inline, rest, ok := splitInlineThink(text); ok {
		if reasoning == "" {
			reasoning = inline
		}
		text = rest
	}
	return Response{
		Text:       text,
		Model:      out.Model,
		StopReason: out.Choices[0].FinishReason,
		Reasoning:  reasoning,
		Usage: Usage{
			InputTokens:        out.Usage.PromptTokens,
			OutputTokens:       out.Usage.CompletionTokens,
			CachedPromptTokens: out.Usage.PromptTokensDetails.CachedTokens,
			// Cache reads and writes stay ZERO. This endpoint has no
			// prompt cache to report, and a fabricated number here
			// would corrupt the one measurement the funnel's cost
			// argument rests on.
		},
	}, nil
}

// splitInlineThink takes a leading `<think>…</think>` block off a
// reply, for a server that sends a thinking model's reasoning inline
// rather than in a field of its own. ok is false when the reply does
// not start with one. An unclosed block is all reasoning and no
// answer: the budget ran out mid-thought.
func splitInlineThink(content string) (reasoning, rest string, ok bool) {
	const open, closeTag = "<think>", "</think>"
	s := strings.TrimLeft(content, " \t\r\n")
	if !strings.HasPrefix(s, open) {
		return "", content, false
	}
	s = s[len(open):]
	end := strings.Index(s, closeTag)
	if end < 0 {
		return strings.TrimSpace(s), "", true
	}
	return strings.TrimSpace(s[:end]), strings.TrimSpace(s[end+len(closeTag):]), true
}

// flattenBlocks joins the system blocks into one message. Order is
// preserved; the Cache flag is ignored, because there is nothing on
// this wire to place a breakpoint with.
func flattenBlocks(blocks []Block) string {
	parts := make([]string, 0, len(blocks))
	for _, b := range blocks {
		if s := strings.TrimSpace(b.Text); s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, "\n\n")
}
