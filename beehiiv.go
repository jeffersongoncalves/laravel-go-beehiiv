// Package beehiiv is a beehiiv API v2 client for Laravel for Go: publications, subscriptions,
// posts, segments, automations and the referral program.
package beehiiv

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// ArgumentError is a missing required argument (or publication id); nothing was sent.
type ArgumentError struct{ Message string }

func (e *ArgumentError) Error() string { return "beehiiv: " + e.Message }

// APIError is a refused call: message (or the first error's title), the HTTP status and the
// whole JSON body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return "beehiiv: " + e.Message }

// Result is an API answer.
type Result = map[string]any

// M is a JSON object of attributes.
type M = map[string]any

// Config holds the package settings.
type Config struct {
	// APIURL is BEEHIIV_API_URL, default https://api.beehiiv.com/v2.
	APIURL string
	// APIKey is BEEHIIV_API_KEY, sent as a bearer token.
	APIKey string
	// PublicationID is BEEHIIV_PUBLICATION_ID, the publication calls use unless given another.
	PublicationID string
	// DefaultLimit is BEEHIIV_DEFAULT_LIMIT, the page size of list calls, default 10.
	DefaultLimit int
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{APIURL: "https://api.beehiiv.com/v2", DefaultLimit: 10}
}

// Beehiiv is the API client.
type Beehiiv struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Beehiiv {
	cfg := DefaultConfig()
	for _, c := range configure {
		c(&cfg)
	}
	return &Beehiiv{configure: configure, config: cfg}
}

// WithConfig returns a client for cfg (for use without registering the package).
func WithConfig(cfg Config) *Beehiiv { return &Beehiiv{config: cfg} }

// Register reads BEEHIIV_*.
func (b *Beehiiv) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIURL = env.String("BEEHIIV_API_URL", cfg.APIURL)
	cfg.APIKey = env.String("BEEHIIV_API_KEY", "")
	cfg.PublicationID = env.String("BEEHIIV_PUBLICATION_ID", "")
	cfg.DefaultLimit = env.Int("BEEHIIV_DEFAULT_LIMIT", cfg.DefaultLimit)
	for _, c := range b.configure {
		c(&cfg)
	}
	b.config = cfg
	app.Services(b)
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Beehiiv { return laravel.ServicesOf[*Beehiiv](ctx) }

// Publication returns a client for another publication.
func (b *Beehiiv) Publication(id string) *Beehiiv {
	cfg := b.config
	cfg.PublicationID = id
	return &Beehiiv{config: cfg}
}

func (b *Beehiiv) http() *httpclient.Client {
	return httpclient.BaseURL(strings.TrimRight(b.config.APIURL, "/")).AcceptJSON().Token(b.config.APIKey)
}

func decode(res *httpclient.Response, err error) (Result, error) {
	if err != nil {
		return nil, err
	}
	var body Result
	_ = json.Unmarshal(res.Body, &body)
	if res.Failed() {
		e := &APIError{Status: res.Status, Message: fmt.Sprintf("beehiiv API error (HTTP %d).", res.Status), Body: body}
		if m, ok := body["message"].(string); ok {
			e.Message = m
		} else if errs, ok := body["errors"].([]any); ok && len(errs) > 0 {
			if first, ok := errs[0].(map[string]any); ok {
				if title, ok := first["title"].(string); ok {
					e.Message = title
				}
			}
		}
		return nil, e
	}
	return body, nil
}

// Get reads a path.
func (b *Beehiiv) Get(ctx context.Context, path string, query url.Values) (Result, error) {
	return decode(b.http().Query(query).Get(ctx, path))
}

// Post writes to a path.
func (b *Beehiiv) Post(ctx context.Context, path string, body any) (Result, error) {
	return decode(b.http().JSON(body).Post(ctx, path))
}

// Put replaces at a path.
func (b *Beehiiv) Put(ctx context.Context, path string, body any) (Result, error) {
	return decode(b.http().JSON(body).Put(ctx, path))
}

// Delete deletes at a path.
func (b *Beehiiv) Delete(ctx context.Context, path string) (Result, error) {
	return decode(b.http().Delete(ctx, path))
}

// path is /publications/<id><suffix>.
func (b *Beehiiv) path(suffix string) (string, error) {
	if b.config.PublicationID == "" {
		return "", &ArgumentError{Message: "A publication ID is required. Use Publication(id) or set BEEHIIV_PUBLICATION_ID."}
	}
	return "/publications/" + b.config.PublicationID + suffix, nil
}

func (b *Beehiiv) getIn(ctx context.Context, suffix string, query url.Values) (Result, error) {
	path, err := b.path(suffix)
	if err != nil {
		return nil, err
	}
	return b.Get(ctx, path, query)
}

// page adds limit (default DefaultLimit) unless filters set it.
func (b *Beehiiv) page(filters url.Values) url.Values {
	query := url.Values{"limit": {strconv.Itoa(b.config.DefaultLimit)}}
	for k, v := range filters {
		query[k] = v
	}
	return query
}

func require(attributes M, key, message string) error {
	if v, ok := attributes[key]; !ok || v == nil || v == "" {
		return &ArgumentError{Message: message}
	}
	return nil
}

// Publications lists every publication the key can see.
func (b *Beehiiv) Publications(ctx context.Context) (Result, error) {
	return b.Get(ctx, "/publications", nil)
}

// CurrentPublication returns the current publication.
func (b *Beehiiv) CurrentPublication(ctx context.Context) (Result, error) {
	return b.getIn(ctx, "", nil)
}

// Segments lists segments.
func (b *Beehiiv) Segments(ctx context.Context) (Result, error) {
	return b.getIn(ctx, "/segments", nil)
}

// Segment returns one segment.
func (b *Beehiiv) Segment(ctx context.Context, id string) (Result, error) {
	return b.getIn(ctx, "/segments/"+id, nil)
}

// Automations lists automations.
func (b *Beehiiv) Automations(ctx context.Context) (Result, error) {
	return b.getIn(ctx, "/automations", nil)
}

// Automation returns one automation.
func (b *Beehiiv) Automation(ctx context.Context, id string) (Result, error) {
	return b.getIn(ctx, "/automations/"+id, nil)
}

// ReferralProgram returns the referral program.
func (b *Beehiiv) ReferralProgram(ctx context.Context) (Result, error) {
	return b.getIn(ctx, "/referral_program", nil)
}

// Subscriptions is /subscriptions. Filters: email, status, tier, cursor, expand[], limit.
func (b *Beehiiv) Subscriptions() Subscriptions { return Subscriptions{b} }

// Posts is /posts. Filters: status, cursor, limit.
func (b *Beehiiv) Posts() Posts { return Posts{b} }

// Subscriptions manages subscriptions.
type Subscriptions struct{ b *Beehiiv }

// List lists subscriptions.
func (s Subscriptions) List(ctx context.Context, filters url.Values) (Result, error) {
	return s.b.getIn(ctx, "/subscriptions", s.b.page(filters))
}

// Get returns one subscription.
func (s Subscriptions) Get(ctx context.Context, id string) (Result, error) {
	return s.b.getIn(ctx, "/subscriptions/"+id, nil)
}

// Create subscribes; attributes needs email (reactivate_existing, send_welcome_email...).
func (s Subscriptions) Create(ctx context.Context, attributes M) (Result, error) {
	if err := require(attributes, "email", `The "email" attribute is required.`); err != nil {
		return nil, err
	}
	path, err := s.b.path("/subscriptions")
	if err != nil {
		return nil, err
	}
	return s.b.Post(ctx, path, attributes)
}

// Update changes a subscription.
func (s Subscriptions) Update(ctx context.Context, id string, attributes M) (Result, error) {
	path, err := s.b.path("/subscriptions/" + id)
	if err != nil {
		return nil, err
	}
	return s.b.Put(ctx, path, attributes)
}

// Delete deletes a subscription.
func (s Subscriptions) Delete(ctx context.Context, id string) (Result, error) {
	path, err := s.b.path("/subscriptions/" + id)
	if err != nil {
		return nil, err
	}
	return s.b.Delete(ctx, path)
}

// Posts manages posts.
type Posts struct{ b *Beehiiv }

// List lists posts.
func (p Posts) List(ctx context.Context, filters url.Values) (Result, error) {
	return p.b.getIn(ctx, "/posts", p.b.page(filters))
}

// Get returns one post.
func (p Posts) Get(ctx context.Context, id string) (Result, error) {
	return p.b.getIn(ctx, "/posts/"+id, nil)
}

// Create creates a post; attributes needs title.
func (p Posts) Create(ctx context.Context, attributes M) (Result, error) {
	if err := require(attributes, "title", `The "title" attribute is required.`); err != nil {
		return nil, err
	}
	path, err := p.b.path("/posts")
	if err != nil {
		return nil, err
	}
	return p.b.Post(ctx, path, attributes)
}

// Delete deletes a post.
func (p Posts) Delete(ctx context.Context, id string) (Result, error) {
	path, err := p.b.path("/posts/" + id)
	if err != nil {
		return nil, err
	}
	return p.b.Delete(ctx, path)
}
