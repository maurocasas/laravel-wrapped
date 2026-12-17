package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestTheHomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Home").AssertProp("year", 2026)
}

func TestAWrappedIsBuiltFromTheCloudAPI(t *testing.T) {
	client := tests.New(t)
	fakeCloud(client, httpclienttest.JSON(token("application.view", "environment.view")))

	client.Post("/wrapped", url.Values{"token": {"secret-token"}, "timezone": {"America/Argentina/Buenos_Aires"}}).
		AssertOK().
		AssertInertia("Wrapped").
		AssertProp("wrapped.organization", "Acme").
		AssertProp("wrapped.tokenReadOnly", true).
		AssertProp("wrapped.applications.total", 1).
		AssertProp("wrapped.deployments.total", 3).
		AssertProp("wrapped.deployments.succeeded", 2).
		AssertProp("wrapped.deployments.failed", 1).
		AssertProp("wrapped.deployments.fridayDeploys", 1).
		AssertProp("wrapped.deployments.longestStreak", 2).
		AssertProp("wrapped.deployments.topDeployers.0.name", "Taylor").
		AssertProp("wrapped.infrastructure.available", false)
}

func TestTheTokenIsSentToCloudAsABearerToken(t *testing.T) {
	client := tests.New(t)
	cloud := fakeCloud(client, httpclienttest.JSON(token("application.view")))

	client.WithoutRedirects().
		Post("/wrapped", url.Values{"token": {"secret-token"}}).
		AssertRedirectContains("/wrapped/")

	cloud.AssertSent(func(r *httpclienttest.Request) bool {
		return r.HasHeader("Authorization", "Bearer secret-token")
	})
}

func TestAWriteTokenIsFlagged(t *testing.T) {
	client := tests.New(t)
	fakeCloud(client, httpclienttest.JSON(token("application.view", "application.delete")))

	client.Post("/wrapped", url.Values{"token": {"secret-token"}}).
		AssertProp("wrapped.tokenReadOnly", false)
}

func TestAnInvalidTokenShowsAnError(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("cloud.laravel.com/*", httpclienttest.JSON(map[string]string{"message": "Unauthenticated."}).WithStatus(401))

	client.Post("/wrapped", url.Values{"token": {"bad"}}).AssertInvalid("token")
}

func TestTheTokenIsRequired(t *testing.T) {
	client := tests.New(t)

	client.Post("/wrapped", url.Values{}).AssertInvalid("token")
}

func TestAnUnknownWrappedIsNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/wrapped/nope").AssertStatus(404)
}

func fakeCloud(client *laraveltest.Client, tokenResponse httpclienttest.Answer) *httpclienttest.Fake {
	return httpclienttest.New(client).
		Respond("cloud.laravel.com/api/meta/organization", httpclienttest.JSON(map[string]any{
			"data": map[string]any{"id": "org_1", "type": "organizations", "attributes": map[string]any{"name": "Acme", "slug": "acme"}},
		})).
		Respond("cloud.laravel.com/api/meta/token", tokenResponse).
		Respond("cloud.laravel.com/api/applications*", httpclienttest.JSON(map[string]any{
			"data": []any{map[string]any{
				"id": "app_1", "type": "applications",
				"attributes":    map[string]any{"name": "Shop", "slug": "shop", "region": "us-east-1", "framework": "laravel-go", "created_at": "2026-02-10T10:00:00Z"},
				"relationships": map[string]any{"environments": map[string]any{"data": []any{map[string]any{"id": "env_1", "type": "environments"}}}},
			}},
			"included": []any{map[string]any{"id": "env_1", "type": "environments", "attributes": map[string]any{"name": "production", "status": "running", "created_at": "2026-02-10T10:00:00Z"}}},
			"links":    map[string]any{"next": nil},
		})).
		Respond("cloud.laravel.com/api/environments/env_1/deployments*", httpclienttest.JSON(map[string]any{
			"data": []any{
				deployment("dep_3", "deployment.succeeded", "2026-12-05T18:00:00Z", "2026-12-05T18:02:00Z", "Fix checkout"),
				deployment("dep_2", "build.failed", "2026-12-04T15:00:00Z", "2026-12-04T15:01:00Z", "Add cart"),
				deployment("dep_1", "deployment.succeeded", "2026-03-01T15:00:00Z", "2026-03-01T15:01:30Z", "Initial"),
				deployment("dep_0", "deployment.succeeded", "2025-12-30T15:00:00Z", "2025-12-30T15:01:30Z", "Last year"),
			},
			"included": []any{map[string]any{"id": "user_1", "type": "users", "attributes": map[string]any{"name": "Taylor"}}},
			"links":    map[string]any{"next": nil},
		})).
		Respond("cloud.laravel.com/*", httpclienttest.JSON(map[string]string{"message": "Forbidden"}).WithStatus(403))
}

func token(abilities ...string) map[string]any {
	return map[string]any{"data": map[string]any{"name": "wrapped", "abilities": abilities}}
}

func deployment(id, status, started, finished, message string) map[string]any {
	return map[string]any{
		"id": id, "type": "deployments",
		"attributes": map[string]any{
			"status": status, "branch_name": "main", "commit_hash": "abc", "commit_message": message,
			"commit_author": nil, "started_at": started, "finished_at": finished,
		},
		"relationships": map[string]any{"initiator": map[string]any{"data": map[string]any{"id": "user_1", "type": "users"}}},
	}
}
