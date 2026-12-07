// Package klaviyo is a Klaviyo API client for Laravel for Go: profiles, lists and list
// membership, events, campaigns, flows, metrics, segments and templates (JSON:API, revisioned).
package klaviyo

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/httpclient"
)

// Config is the client config, read from KLAVIYO_* env vars.
type Config struct {
	// APIKey (KLAVIYO_API_KEY) is the private API key.
	APIKey string
	// APIRevision (KLAVIYO_API_REVISION) is the revision header, default 2024-10-15.
	APIRevision string
	// BaseURL (KLAVIYO_BASE_URL), default https://a.klaviyo.com/api.
	BaseURL string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{APIRevision: "2024-10-15", BaseURL: "https://a.klaviyo.com/api"}
}

// APIError is a call Klaviyo refused: "Klaviyo API error (<status>): <first error detail>", the
// HTTP status and the whole body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return e.Message }

// Client is the package and the client.
type Client struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Client {
	c := &Client{configure: configure, config: DefaultConfig()}
	for _, f := range configure {
		f(&c.config)
	}
	return c
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Client { return &Client{config: cfg} }

// Register reads KLAVIYO_* and installs the client.
func (c *Client) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIKey = env.String("KLAVIYO_API_KEY", "")
	cfg.APIRevision = cmp.Or(env.String("KLAVIYO_API_REVISION", ""), cfg.APIRevision)
	cfg.BaseURL = cmp.Or(env.String("KLAVIYO_BASE_URL", ""), cfg.BaseURL)
	for _, f := range c.configure {
		f(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered client.
func From(ctx context.Context) *Client { return laravel.ServicesOf[*Client](ctx) }

// Request is any call; query may be nil, body is sent as JSON when not nil.
func (c *Client) Request(ctx context.Context, method, path string, query url.Values, body any) (map[string]any, error) {
	req := httpclient.BaseURL(strings.TrimRight(c.config.BaseURL, "/")).AcceptJSON().
		Header("Authorization", "Klaviyo-API-Key "+c.config.APIKey).
		Header("revision", c.config.APIRevision)
	if len(query) > 0 {
		req = req.Query(query)
	}
	if body != nil {
		req = req.JSON(body)
	}
	res, err := req.Send(ctx, method, path)
	if err != nil {
		return nil, err
	}
	data, _ := res.JSON[map[string]any]()
	if res.Failed() {
		detail := res.Text()
		if errs, ok := data["errors"].([]any); ok && len(errs) > 0 {
			if first, ok := errs[0].(map[string]any); ok {
				if d, ok := first["detail"].(string); ok {
					detail = d
				}
			}
		}
		return nil, &APIError{Status: res.Status, Message: fmt.Sprintf("Klaviyo API error (%d): %s", res.Status, detail), Body: data}
	}
	return data, nil
}

// Resource is one collection (/profiles/, /lists/, ...): list and get.
type Resource struct {
	client *Client
	name   string
}

// List lists the collection; query holds filter, sort, page[cursor], fields[...], ...
func (r Resource) List(ctx context.Context, query url.Values) (map[string]any, error) {
	return r.client.Request(ctx, http.MethodGet, "/"+r.name+"/", query, nil)
}

// Get returns one item.
func (r Resource) Get(ctx context.Context, id string) (map[string]any, error) {
	return r.client.Request(ctx, http.MethodGet, "/"+r.name+"/"+id+"/", nil, nil)
}

func (c *Client) Profiles() Resource  { return Resource{c, "profiles"} }
func (c *Client) Lists() Resource     { return Resource{c, "lists"} }
func (c *Client) Events() Resource    { return Resource{c, "events"} }
func (c *Client) Campaigns() Resource { return Resource{c, "campaigns"} }
func (c *Client) Flows() Resource     { return Resource{c, "flows"} }
func (c *Client) Metrics() Resource   { return Resource{c, "metrics"} }
func (c *Client) Segments() Resource  { return Resource{c, "segments"} }
func (c *Client) Templates() Resource { return Resource{c, "templates"} }

// CreateProfile creates a profile; attributes: email, first_name, properties, ...
func (c *Client) CreateProfile(ctx context.Context, attributes map[string]any) (map[string]any, error) {
	return c.Request(ctx, http.MethodPost, "/profiles/", nil,
		map[string]any{"data": map[string]any{"type": "profile", "attributes": attributes}})
}

// UpdateProfile updates a profile's attributes.
func (c *Client) UpdateProfile(ctx context.Context, id string, attributes map[string]any) (map[string]any, error) {
	return c.Request(ctx, http.MethodPatch, "/profiles/"+id+"/", nil,
		map[string]any{"data": map[string]any{"type": "profile", "id": id, "attributes": attributes}})
}

// CreateList creates a list.
func (c *Client) CreateList(ctx context.Context, name string) (map[string]any, error) {
	return c.Request(ctx, http.MethodPost, "/lists/", nil,
		map[string]any{"data": map[string]any{"type": "list", "attributes": map[string]any{"name": name}}})
}

// DeleteList deletes a list.
func (c *Client) DeleteList(ctx context.Context, id string) (map[string]any, error) {
	return c.Request(ctx, http.MethodDelete, "/lists/"+id+"/", nil, nil)
}

func members(profileIDs []string) map[string]any {
	data := []map[string]any{}
	for _, id := range profileIDs {
		data = append(data, map[string]any{"type": "profile", "id": id})
	}
	return map[string]any{"data": data}
}

// AddProfilesToList adds profiles to a list.
func (c *Client) AddProfilesToList(ctx context.Context, listID string, profileIDs ...string) (map[string]any, error) {
	return c.Request(ctx, http.MethodPost, "/lists/"+listID+"/relationships/profiles/", nil, members(profileIDs))
}

// RemoveProfilesFromList removes profiles from a list.
func (c *Client) RemoveProfilesFromList(ctx context.Context, listID string, profileIDs ...string) (map[string]any, error) {
	return c.Request(ctx, http.MethodDelete, "/lists/"+listID+"/relationships/profiles/", nil, members(profileIDs))
}

// CreateEvent tracks metric for the profile with email, now; a non-nil value (revenue) joins
// properties.
func (c *Client) CreateEvent(ctx context.Context, metric, email string, properties map[string]any, value *float64) (map[string]any, error) {
	props := map[string]any{}
	for k, v := range properties {
		props[k] = v
	}
	if value != nil {
		props["value"] = *value
	}
	return c.Request(ctx, http.MethodPost, "/events/", nil, map[string]any{"data": map[string]any{
		"type": "event",
		"attributes": map[string]any{
			"metric":     map[string]any{"data": map[string]any{"type": "metric", "attributes": map[string]any{"name": metric}}},
			"profile":    map[string]any{"data": map[string]any{"type": "profile", "attributes": map[string]any{"email": email}}},
			"properties": props,
			"time":       date.Now(ctx).UTC().Format(time.RFC3339),
		},
	}})
}

// UpdateFlow sets a flow's status: draft, manual or live.
func (c *Client) UpdateFlow(ctx context.Context, id, status string) (map[string]any, error) {
	return c.Request(ctx, http.MethodPatch, "/flows/"+id+"/", nil,
		map[string]any{"data": map[string]any{"type": "flow", "id": id, "attributes": map[string]any{"status": status}}})
}
