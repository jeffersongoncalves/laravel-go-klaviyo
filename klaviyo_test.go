package klaviyo_test

import (
	"errors"
	"net/url"
	"reflect"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-klaviyo"
)

func client() *klaviyo.Client {
	cfg := klaviyo.DefaultConfig()
	cfg.APIKey = "pk_x"
	return klaviyo.WithConfig(cfg)
}

func TestCallsTheAPI(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{klaviyo.New()}})
	http := httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{"data": map[string]any{"id": "01H"}}))
	ctx := app.Context()
	c := client()

	if _, err := c.Profiles().List(ctx, url.Values{"filter": {`equals(email,"ann@acme.com")`}}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.RemoveProfilesFromList(ctx, "L1", "P1", "P2"); err != nil {
		t.Fatal(err)
	}
	value := 99.9
	if _, err := c.CreateEvent(ctx, "Placed Order", "ann@acme.com", map[string]any{"order_id": "42"}, &value); err != nil {
		t.Fatal(err)
	}

	sent := http.Sent()
	if sent[0].URL != "https://a.klaviyo.com/api/profiles/?filter=equals%28email%2C%22ann%40acme.com%22%29" ||
		!sent[0].HasHeader("Authorization", "Klaviyo-API-Key pk_x") || !sent[0].HasHeader("revision", "2024-10-15") {
		t.Errorf("sent[0] = %s %v", sent[0].URL, sent[0].Header)
	}
	members, _ := sent[1].JSON[map[string]any]()
	if sent[1].Method != "DELETE" || !reflect.DeepEqual(members, map[string]any{"data": []any{
		map[string]any{"type": "profile", "id": "P1"}, map[string]any{"type": "profile", "id": "P2"}}}) {
		t.Errorf("sent[1] = %s %v", sent[1].Method, members)
	}
	event, _ := sent[2].JSON[map[string]any]()
	attributes := event["data"].(map[string]any)["attributes"].(map[string]any)
	metric := attributes["metric"].(map[string]any)["data"].(map[string]any)["attributes"].(map[string]any)
	if metric["name"] != "Placed Order" ||
		!reflect.DeepEqual(attributes["properties"], map[string]any{"order_id": "42", "value": 99.9}) ||
		!strings.HasSuffix(attributes["time"].(string), "Z") {
		t.Errorf("event = %v", attributes)
	}
}

func TestReportsErrors(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{})
	httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{
		"errors": []any{map[string]any{"code": "invalid", "detail": "Invalid email address"}}}).WithStatus(400))

	_, err := client().CreateProfile(app.Context(), map[string]any{"email": "x"})
	var api *klaviyo.APIError
	if !errors.As(err, &api) || api.Status != 400 || api.Message != "Klaviyo API error (400): Invalid email address" {
		t.Errorf("err = %v", err)
	}
}
