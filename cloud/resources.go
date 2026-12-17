package cloud

import (
	"encoding/json"
	"strings"
	"time"
)

type Organization struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type Token struct {
	Name      string     `json:"name"`
	Abilities []string   `json:"abilities"`
	ExpiresAt *time.Time `json:"expires_at"`
}

// IsReadOnly reports whether every ability only views resources...
func (t Token) IsReadOnly() bool {
	if len(t.Abilities) == 0 {
		return false
	}

	for _, ability := range t.Abilities {
		if !strings.HasSuffix(ability, ".view") {
			return false
		}
	}

	return true
}

type ApplicationAttributes struct {
	Name       string    `json:"name"`
	Slug       string    `json:"slug"`
	Region     string    `json:"region"`
	Framework  string    `json:"framework"`
	Language   string    `json:"language"`
	CreatedAt  time.Time `json:"created_at"`
	Repository *struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
}

type Application struct {
	ID string
	ApplicationAttributes
	Environments []Environment
}

type Environment struct {
	ID        string
	Name      string
	Status    string
	CreatedAt time.Time
}

type DeploymentAttributes struct {
	Status        string     `json:"status"`
	BranchName    string     `json:"branch_name"`
	CommitHash    string     `json:"commit_hash"`
	CommitMessage string     `json:"commit_message"`
	CommitAuthor  *string    `json:"commit_author"`
	StartedAt     *time.Time `json:"started_at"`
	FinishedAt    *time.Time `json:"finished_at"`
}

type Deployment struct {
	ID            string
	EnvironmentID string
	Initiator     string
	DeploymentAttributes
}

func (d Deployment) Succeeded() bool {
	return d.Status == "deployment.succeeded"
}

func (d Deployment) Failed() bool {
	switch d.Status {
	case "build.failed", "deployment.failed", "failed":
		return true
	}

	return false
}

func (d Deployment) Duration() time.Duration {
	if d.StartedAt == nil || d.FinishedAt == nil {
		return 0
	}

	return d.FinishedAt.Sub(*d.StartedAt)
}

func (d Deployment) Author() string {
	if d.CommitAuthor != nil && *d.CommitAuthor != "" {
		return *d.CommitAuthor
	}

	return d.Initiator
}

type Database struct {
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}

type Cache struct {
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
}

type document[A any] struct {
	Data resource[A] `json:"data"`
}

type page[A any] struct {
	Data     []resource[A] `json:"data"`
	Included []included    `json:"included"`
	Links    struct {
		Next *string `json:"next"`
	} `json:"links"`
}

type resource[A any] struct {
	ID            string                  `json:"id"`
	Type          string                  `json:"type"`
	Attributes    A                       `json:"attributes"`
	Relationships map[string]relationship `json:"relationships"`
}

type included struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	Attributes struct {
		Name      string    `json:"name"`
		Status    string    `json:"status"`
		CreatedAt time.Time `json:"created_at"`
	} `json:"attributes"`
}

// A relationship's data is an object for to-one links and an array for to-many links...
type relationship struct {
	Data refs `json:"data"`
}

type ref struct {
	ID   string `json:"id"`
	Type string `json:"type"`
}

type refs []ref

func (r *refs) UnmarshalJSON(data []byte) error {
	switch {
	case string(data) == "null":
		*r = nil
		return nil
	case len(data) > 0 && data[0] == '{':
		var one ref
		if err := json.Unmarshal(data, &one); err != nil {
			return err
		}
		*r = refs{one}
		return nil
	}

	var many []ref
	if err := json.Unmarshal(data, &many); err != nil {
		return err
	}
	*r = many

	return nil
}
