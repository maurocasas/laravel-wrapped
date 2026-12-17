package cloud

import (
	"context"
	"errors"
	"net/http"
	"time"

	"go.laravel.com/httpclient"
)

const baseURL = "https://cloud.laravel.com/api"

var (
	ErrUnauthorized = errors.New("cloud: the token is invalid or expired")
	ErrForbidden    = errors.New("cloud: the token lacks a required permission")
)

type Client struct {
	http *httpclient.Client
}

func New(token string) *Client {
	return &Client{
		http: httpclient.BaseURL(baseURL).
			Token(token).
			AcceptJSON().
			Timeout(20*time.Second).
			Retry(4, time.Second, 2*time.Second, 5*time.Second).
			RetryWhen(isTransient).
			TotalTimeout(90 * time.Second).
			EnsureSuccessful(),
	}
}

func (c *Client) Organization(ctx context.Context) (Organization, error) {
	doc, err := get[document[Organization]](ctx, c, "/meta/organization")

	return doc.Data.Attributes, err
}

func (c *Client) Token(ctx context.Context) (Token, error) {
	doc, err := get[struct {
		Data Token `json:"data"`
	}](ctx, c, "/meta/token")

	return doc.Data, err
}

func (c *Client) Applications(ctx context.Context) ([]Application, error) {
	var apps []Application

	err := c.paginate(ctx, "/applications?include=environments", func(p page[ApplicationAttributes]) bool {
		envs := map[string]Environment{}
		for _, inc := range p.Included {
			if inc.Type == "environments" {
				envs[inc.ID] = Environment{ID: inc.ID, Name: inc.Attributes.Name, Status: inc.Attributes.Status, CreatedAt: inc.Attributes.CreatedAt}
			}
		}

		for _, res := range p.Data {
			app := Application{ID: res.ID, ApplicationAttributes: res.Attributes}
			for _, ref := range res.Relationships["environments"].Data {
				if env, ok := envs[ref.ID]; ok {
					app.Environments = append(app.Environments, env)
				}
			}
			apps = append(apps, app)
		}

		return true
	})

	return apps, err
}

// Deployments come back newest first, so paging stops once a page is entirely older than since...
func (c *Client) Deployments(ctx context.Context, environmentID string, since time.Time, maxPages int) ([]Deployment, error) {
	var deployments []Deployment
	pages := 0

	err := c.paginate(ctx, "/environments/"+environmentID+"/deployments?include=initiator", func(p page[DeploymentAttributes]) bool {
		pages++

		initiators := map[string]string{}
		for _, inc := range p.Included {
			if inc.Type == "users" {
				initiators[inc.ID] = inc.Attributes.Name
			}
		}

		recent := false
		for _, res := range p.Data {
			d := Deployment{ID: res.ID, EnvironmentID: environmentID, DeploymentAttributes: res.Attributes}
			if ref := res.Relationships["initiator"].Data; len(ref) > 0 {
				d.Initiator = initiators[ref[0].ID]
			}
			if d.StartedAt != nil && !d.StartedAt.Before(since) {
				recent = true
			}
			deployments = append(deployments, d)
		}

		return recent && pages < maxPages
	})

	return deployments, err
}

func (c *Client) Databases(ctx context.Context) ([]Database, error) {
	var databases []Database

	err := c.paginate(ctx, "/databases/clusters", func(p page[Database]) bool {
		for _, res := range p.Data {
			databases = append(databases, Database{Name: res.Attributes.Name, Type: res.Attributes.Type, CreatedAt: res.Attributes.CreatedAt})
		}

		return true
	})

	return databases, err
}

func (c *Client) Caches(ctx context.Context) ([]Cache, error) {
	var caches []Cache

	err := c.paginate(ctx, "/caches", func(p page[Cache]) bool {
		for _, res := range p.Data {
			caches = append(caches, Cache{Name: res.Attributes.Name, Type: res.Attributes.Type, CreatedAt: res.Attributes.CreatedAt})
		}

		return true
	})

	return caches, err
}

func (c *Client) paginate[A any](ctx context.Context, url string, each func(page[A]) bool) error {
	for url != "" {
		p, err := get[page[A]](ctx, c, url)
		if err != nil {
			return err
		}

		if !each(p) || p.Links.Next == nil {
			return nil
		}

		url = *p.Links.Next
	}

	return nil
}

func get[T any](ctx context.Context, c *Client, url string) (T, error) {
	v, err := c.http.GetJSON[T](ctx, url)

	if status, ok := errors.AsType[*httpclient.StatusError](err); ok {
		switch status.Response.Status {
		case http.StatusUnauthorized:
			return v, ErrUnauthorized
		case http.StatusForbidden:
			return v, ErrForbidden
		}
	}

	return v, err
}

func isTransient(err error, attempt int) bool {
	if _, ok := errors.AsType[*httpclient.ConnectionError](err); ok {
		return true
	}

	status, ok := errors.AsType[*httpclient.StatusError](err)

	return ok && (status.Response.Status == http.StatusTooManyRequests || status.Response.Status >= 500)
}
