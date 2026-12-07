package beehiiv_test

import (
	"errors"
	"net/url"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-beehiiv"
)

func newApp(t *testing.T, publication string) (*laraveltest.Client, *httpclienttest.Fake) {
	t.Helper()
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{beehiiv.New()}}, laraveltest.Env(map[string]string{
		"BEEHIIV_API_KEY":        "key",
		"BEEHIIV_PUBLICATION_ID": publication,
	}))
	return client, httpclienttest.New(client)
}

func TestPublicationEndpoints(t *testing.T) {
	client, fake := newApp(t, "pub_1")
	fake.Respond("*", httpclienttest.JSON(map[string]any{"data": []any{}}))
	ctx := client.Context()
	b := beehiiv.From(ctx)
	for _, call := range []func() (beehiiv.Result, error){
		func() (beehiiv.Result, error) {
			return b.Subscriptions().List(ctx, url.Values{"email": {"a@b.c"}, "expand[]": {"stats"}})
		},
		func() (beehiiv.Result, error) {
			return b.Subscriptions().Create(ctx, beehiiv.M{"email": "a@b.c", "send_welcome_email": true})
		},
		func() (beehiiv.Result, error) { return b.Publication("pub_2").Posts().Get(ctx, "post_9") },
		func() (beehiiv.Result, error) { return b.ReferralProgram(ctx) },
		func() (beehiiv.Result, error) { return b.Publications(ctx) },
	} {
		if _, err := call(); err != nil {
			t.Fatal(err)
		}
	}

	sent := fake.Sent()
	want := []string{
		"https://api.beehiiv.com/v2/publications/pub_1/subscriptions?email=a%40b.c&expand%5B%5D=stats&limit=10",
		"https://api.beehiiv.com/v2/publications/pub_1/subscriptions",
		"https://api.beehiiv.com/v2/publications/pub_2/posts/post_9",
		"https://api.beehiiv.com/v2/publications/pub_1/referral_program",
		"https://api.beehiiv.com/v2/publications",
	}
	for i, u := range want {
		if sent[i].URL != u {
			t.Errorf("sent[%d] = %s, want %s", i, sent[i].URL, u)
		}
	}
	if sent[0].Header.Get("Authorization") != "Bearer key" {
		t.Errorf("auth = %q", sent[0].Header.Get("Authorization"))
	}
	if !strings.Contains(string(sent[1].Body), `"send_welcome_email":true`) {
		t.Errorf("create = %s", sent[1].Body)
	}
}

func TestErrors(t *testing.T) {
	client, fake := newApp(t, "")
	fake.Respond("*", httpclienttest.JSON(map[string]any{"errors": []any{map[string]any{"title": "Invalid email"}}}).WithStatus(400))
	ctx := client.Context()
	b := beehiiv.From(ctx)
	var arg *beehiiv.ArgumentError
	if _, err := b.Segments(ctx); !errors.As(err, &arg) {
		t.Errorf("no publication = %v", err)
	}
	if _, err := b.Publication("p").Posts().Create(ctx, beehiiv.M{}); !errors.As(err, &arg) {
		t.Errorf("no title = %v", err)
	}
	var apiErr *beehiiv.APIError
	if _, err := b.Publication("p").Subscriptions().Create(ctx, beehiiv.M{"email": "x"}); !errors.As(err, &apiErr) ||
		apiErr.Status != 400 || apiErr.Message != "Invalid email" {
		t.Errorf("create = %v", err)
	}
	if len(fake.Sent()) != 1 {
		t.Errorf("sent %d requests, want 1", len(fake.Sent()))
	}
}
