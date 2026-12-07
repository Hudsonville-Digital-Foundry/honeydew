package feature_test

import (
	"encoding/json/v2"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"honeydew/mcp"
	"honeydew/models"
	"honeydew/tests"
)

// ask calls an MCP tool and returns what it says and whether that's an error.
func ask(t *testing.T, c *laraveltest.Client, token, tool string, arguments map[string]any) (string, bool) {
	t.Helper()
	response := c.WithToken(token).PostJSON("/mcp", map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": tool, "arguments": arguments},
	}).AssertOK()
	var answer struct {
		Result struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError"`
		} `json:"result"`
	}
	tests.Must(t, json.Unmarshal([]byte(response.Body), &answer))
	if len(answer.Result.Content) == 0 {
		t.Fatalf("%s answered %s", tool, response.Body)
	}

	return answer.Result.Content[0].Text, answer.Result.IsError
}

func TestClaudeCanLookAfterTheHouse(t *testing.T) {
	c := tests.New(t)
	owner, _ := tests.Household(t, c)
	cabin := tests.House(t, c, "Cabin")
	token, err := mcp.Personal(c.Context(), owner, "Claude")
	tests.Must(t, err)
	do := func(tool string, arguments map[string]any) map[string]any {
		t.Helper()
		text, failed := ask(t, c, token, tool, arguments)
		if failed {
			t.Fatalf("%s failed: %s", tool, text)
		}
		var answer map[string]any
		_ = json.Unmarshal([]byte(text), &answer)

		return answer
	}

	room := do("save_room", map[string]any{"name": "Attic", "floor": "attic"})["id"]
	thing := do("save_thing", map[string]any{"name": "Skylight", "place_id": room, "maker": "Velux", "facts": []any{map[string]any{"label": "Size", "value": "M06"}}})["id"]
	do("save_thing", map[string]any{"id": thing, "model": "GGL", "facts": []any{map[string]any{"label": "Blind", "value": "DKL"}}})
	found, err := model.Query[models.Thing]().First(c.Context())
	tests.Must(t, err)
	if *found.Maker != "Velux" || *found.Model != "GGL" || len(found.Facts.V) != 2 || found.PlaceID == nil {
		t.Errorf("changing one field left %+v", found)
	}

	care := do("save_upkeep", map[string]any{"name": "Clean the skylight", "thing_id": thing, "every": 1, "unit": "years"})["id"]
	do("complete_upkeep", map[string]any{"id": care, "cost_cents": 500})
	job := do("save_job", map[string]any{"name": "Build the nook", "place_id": room, "add_steps": []string{"Insulate"}, "tags": []string{"DIY", "diy "}})
	do("complete_job", map[string]any{"id": job["job"].(map[string]any)["id"]})
	do("add_note", map[string]any{"title": "Saw a wasp", "happened_on": "2026-06-01"})
	entries, err := model.Query[models.Entry]().OrderBy("id").Get(c.Context())
	tests.Must(t, err)
	if len(entries) != 3 || *entries[0].RecordedBy != "Olive" {
		t.Errorf("the timeline has %+v", entries)
	}

	plan := do("save_plan", map[string]any{"name": "Nook", "place_id": room, "items": []any{map[string]any{"id": "w", "kind": "wall", "x": 0, "y": 0, "x2": 96}}})
	do("save_plan", map[string]any{"id": plan["id"], "version": 0, "items": []any{}})
	if text, failed := ask(t, c, token, "save_plan", map[string]any{"id": plan["id"], "version": 0, "items": []any{}}); !failed || !strings.Contains(text, "changed somewhere else") {
		t.Errorf("a stale plan was answered with %q", text)
	}
	for _, tool := range []string{"house_overview", "list_todo", "list_timeline", "list_catalog", "list_plans"} {
		do(tool, nil)
	}
	for tool, id := range map[string]any{"get_room": room, "get_thing": thing, "get_plan": plan["id"]} {
		do(tool, map[string]any{"id": id})
	}
	do("add_from_catalog", map[string]any{"pick": "Pothos", "place_id": room})
	do("save_person", map[string]any{"name": "Pat", "trade": "Roofer"})
	if text, _ := ask(t, c, token, "search", map[string]any{"query": "skylight blind"}); !strings.Contains(text, "Blind: DKL") {
		t.Errorf("search said %s", text)
	}

	for tool, arguments := range map[string]map[string]any{
		"save_thing": {"name": ""},
		"get_thing":  {"id": thing, "house_id": cabin.ID},
		"get_room":   {"id": 9999},
		"add_note":   {"title": "Tomorrow", "happened_on": "2999-01-01"},
		"save_job":   {"name": "Elsewhere", "thing_id": thing, "house_id": cabin.ID},
	} {
		if text, failed := ask(t, c, token, tool, arguments); !failed {
			t.Errorf("%s with %v succeeded: %s", tool, arguments, text)
		}
	}
}

func TestAnAppConnectsThroughOAuthOnce(t *testing.T) {
	c := tests.New(t)
	owner, _ := tests.Household(t, c)
	list := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}
	back, verifier := "https://claude.test/callback?x=1", strings.Repeat("v", 64)

	if asked := c.NewBrowser().PostJSON("/mcp", list).AssertUnauthorized().Header.Get("WWW-Authenticate"); !strings.Contains(asked, "/.well-known/oauth-protected-resource") {
		t.Errorf("WWW-Authenticate is %q", asked)
	}
	c.PostJSON("/oauth/register", map[string]any{"redirect_uris": []string{"http://evil.test/"}}).AssertStatus(400)
	client := c.PostJSON("/oauth/register", map[string]any{"client_name": "Claude", "redirect_uris": []string{back}}).AssertCreated().JSON[struct {
		ID string `json:"client_id"`
	}]()

	query := url.Values{
		"response_type": {"code"}, "client_id": {client.ID}, "redirect_uri": {back}, "state": {"xyz"},
		"code_challenge": {mcp.Challenge(verifier)}, "code_challenge_method": {"S256"},
	}
	c.ActingAs(owner).Get("/oauth/authorize?" + query.Encode()).AssertOK().AssertInertia("Connect")
	decision := map[string]any{"client_id": client.ID, "redirect_uri": "https://evil.test/", "challenge": mcp.Challenge(verifier), "state": "xyz", "approve": true}
	c.ActingAs(owner).PostJSON("/oauth/authorize", decision).AssertStatus(400)
	decision["redirect_uri"] = back
	approved := c.ActingAs(owner).WithoutRedirects().PostJSON("/oauth/authorize", decision)
	location, err := url.Parse(approved.Header.Get("Location") + approved.Header.Get("X-Inertia-Location"))
	tests.Must(t, err)
	if location.Host != "claude.test" || location.Query().Get("state") != "xyz" || location.Query().Get("x") != "1" {
		t.Fatalf("approval went to %s", location)
	}

	trade := func(form url.Values) *webtest.Response {
		return c.NewBrowser().PostBody("/oauth/token", "application/x-www-form-urlencoded", []byte(form.Encode()))
	}
	code := url.Values{
		"grant_type": {"authorization_code"}, "code": {location.Query().Get("code")}, "client_id": {client.ID},
		"redirect_uri": {back}, "code_verifier": {"wrong"},
	}
	trade(code).AssertStatus(400)
	code.Set("code_verifier", verifier)
	type tokens struct {
		Access  string `json:"access_token"`
		Refresh string `json:"refresh_token"`
	}
	first := trade(code).AssertOK().JSON[tokens]()
	trade(code).AssertStatus(400)
	c.NewBrowser().WithToken(first.Access).PostJSON("/mcp", list).AssertOK()

	refresh := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {first.Refresh}, "client_id": {client.ID}}
	second := trade(refresh).AssertOK().JSON[tokens]()
	trade(refresh).AssertStatus(400)
	c.NewBrowser().WithToken(first.Access).PostJSON("/mcp", list).AssertUnauthorized()
	c.NewBrowser().WithToken(second.Access).PostJSON("/mcp", list).AssertOK()
}
