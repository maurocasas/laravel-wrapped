package wrapped

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/task"

	"app/cloud"
)

const (
	maxEnvironments        = 60
	maxPagesPerEnvironment = 25
)

type Wrapped struct {
	Year           int       `json:"year"`
	Organization   string    `json:"organization"`
	Timezone       string    `json:"timezone"`
	TokenReadOnly  bool      `json:"tokenReadOnly"`
	GeneratedAt    time.Time `json:"generatedAt"`
	Applications   Apps      `json:"applications"`
	Deployments    Deploys   `json:"deployments"`
	Infrastructure Infra     `json:"infrastructure"`
	Facts          Facts     `json:"facts"`
	Persona        Persona   `json:"persona"`
	Truncated      bool      `json:"truncated"`
}

type Apps struct {
	Total           int     `json:"total"`
	CreatedThisYear int     `json:"createdThisYear"`
	Environments    int     `json:"environments"`
	Frameworks      []Count `json:"frameworks"`
	Regions         []Count `json:"regions"`
	Newest          *Named  `json:"newest"`
}

type Deploys struct {
	Total           int       `json:"total"`
	Succeeded       int       `json:"succeeded"`
	Failed          int       `json:"failed"`
	SuccessRate     float64   `json:"successRate"`
	TotalMinutes    float64   `json:"totalMinutes"`
	AverageSeconds  float64   `json:"averageSeconds"`
	Fastest         *Moment   `json:"fastest"`
	Slowest         *Moment   `json:"slowest"`
	First           *Moment   `json:"first"`
	Last            *Moment   `json:"last"`
	ByMonth         [12]int   `json:"byMonth"`
	ByWeekday       [7]int    `json:"byWeekday"`
	ByHour          [24]int   `json:"byHour"`
	PeakHour        int       `json:"peakHour"`
	BusiestDay      *DayCount `json:"busiestDay"`
	LongestStreak   int       `json:"longestStreak"`
	ActiveDays      int       `json:"activeDays"`
	FridayDeploys   int       `json:"fridayDeploys"`
	LateNight       int       `json:"lateNight"`
	FixCommits      int       `json:"fixCommits"`
	TopApplications []Count   `json:"topApplications"`
	TopBranches     []Count   `json:"topBranches"`
	TopDeployers    []Count   `json:"topDeployers"`
}

type Infra struct {
	Available   bool    `json:"available"`
	Databases   []Count `json:"databases"`
	Caches      []Count `json:"caches"`
	NewThisYear int     `json:"newThisYear"`
}

type Count struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type Named struct {
	Name string    `json:"name"`
	At   time.Time `json:"at"`
}

type Moment struct {
	Application string    `json:"application"`
	Environment string    `json:"environment"`
	Message     string    `json:"message"`
	Branch      string    `json:"branch"`
	Seconds     float64   `json:"seconds"`
	At          time.Time `json:"at"`
}

type DayCount struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type Persona struct {
	Key         string `json:"key"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type target struct {
	app cloud.Application
	env cloud.Environment
}

// Build reads the organization's year from Laravel Cloud. Only read endpoints are called...
func Build(ctx context.Context, client *cloud.Client, year int, loc *time.Location) (Wrapped, error) {
	w := Wrapped{Year: year, Timezone: loc.String(), GeneratedAt: time.Now().UTC()}

	var (
		org   cloud.Organization
		token cloud.Token
		apps  []cloud.Application
	)
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			org, err = client.Organization(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			token, err = client.Token(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			apps, err = client.Applications(ctx)
			return err
		},
	)
	if err != nil {
		return w, err
	}

	w.Organization = org.Name
	w.TokenReadOnly = token.IsReadOnly()
	w.Applications = summarizeApps(apps, year)

	start := time.Date(year, 1, 1, 0, 0, 0, 0, loc)
	end := start.AddDate(1, 0, 0)

	var targets []target
	for _, app := range apps {
		for _, env := range app.Environments {
			targets = append(targets, target{app, env})
		}
	}
	if len(targets) > maxEnvironments {
		targets = targets[:maxEnvironments]
		w.Truncated = true
	}

	pages, err := task.Map(ctx, targets, 3, func(ctx context.Context, t target) ([]cloud.Deployment, error) {
		return client.Deployments(ctx, t.env.ID, start, maxPagesPerEnvironment)
	})
	if err != nil {
		return w, err
	}

	entries := flatten(targets, pages, start, end, loc)
	w.Deployments = summarizeDeploys(entries)
	w.Facts = summarizeFacts(entries)
	w.Infrastructure = infrastructure(ctx, client, year)
	w.Persona = persona(w.Deployments)

	return w, nil
}

func summarizeApps(apps []cloud.Application, year int) Apps {
	s := Apps{Total: len(apps)}
	frameworks := map[string]int{}
	regions := map[string]int{}

	for _, app := range apps {
		s.Environments += len(app.Environments)
		frameworks[cmp.Or(app.Framework, "otro")]++
		regions[app.Region]++

		if app.CreatedAt.Year() == year {
			s.CreatedThisYear++
			if s.Newest == nil || app.CreatedAt.After(s.Newest.At) {
				s.Newest = &Named{Name: app.Name, At: app.CreatedAt}
			}
		}
	}

	s.Frameworks = top(frameworks, 6)
	s.Regions = top(regions, 6)

	return s
}

func summarizeDeploys(entries []entry) Deploys {
	s := Deploys{}
	apps := map[string]int{}
	branches := map[string]int{}
	people := map[string]int{}
	days := map[string]int{}
	var timed int
	var totalSeconds float64

	for _, e := range entries {
		d, at := e.deployment, e.at

		s.Total++
		s.ByMonth[at.Month()-1]++
		s.ByWeekday[at.Weekday()]++
		s.ByHour[at.Hour()]++
		days[at.Format(time.DateOnly)]++
		apps[e.app]++

		if d.BranchName != "" {
			branches[d.BranchName]++
		}
		if author := d.Author(); author != "" {
			people[author]++
		}
		if at.Weekday() == time.Friday {
			s.FridayDeploys++
		}
		if at.Hour() < 5 {
			s.LateNight++
		}
		if isFix(d.CommitMessage) {
			s.FixCommits++
		}

		moment := Moment{
			Application: e.app,
			Environment: e.env,
			Message:     firstLine(d.CommitMessage),
			Branch:      d.BranchName,
			Seconds:     d.Duration().Seconds(),
			At:          at,
		}
		if s.First == nil || at.Before(s.First.At) {
			s.First = &moment
		}
		if s.Last == nil || at.After(s.Last.At) {
			s.Last = &moment
		}

		switch {
		case d.Succeeded():
			s.Succeeded++
		case d.Failed():
			s.Failed++
		}

		if d.Succeeded() && moment.Seconds > 0 {
			timed++
			totalSeconds += moment.Seconds
			if s.Fastest == nil || moment.Seconds < s.Fastest.Seconds {
				s.Fastest = &moment
			}
			if s.Slowest == nil || moment.Seconds > s.Slowest.Seconds {
				s.Slowest = &moment
			}
		}
	}

	if finished := s.Succeeded + s.Failed; finished > 0 {
		s.SuccessRate = float64(s.Succeeded) / float64(finished)
	}
	if timed > 0 {
		s.AverageSeconds = totalSeconds / float64(timed)
	}
	s.TotalMinutes = totalSeconds / 60
	s.PeakHour = indexOfMax(s.ByHour[:])
	s.ActiveDays = len(days)
	s.LongestStreak = longestStreak(days)
	s.TopApplications = top(apps, 5)
	s.TopBranches = top(branches, 5)
	s.TopDeployers = top(people, 5)

	for day, n := range days {
		if s.BusiestDay == nil || n > s.BusiestDay.Count || (n == s.BusiestDay.Count && day < s.BusiestDay.Date) {
			s.BusiestDay = &DayCount{Date: day, Count: n}
		}
	}

	return s
}

// Databases and caches are optional: a token scoped without their permissions still gets a Wrapped...
func infrastructure(ctx context.Context, client *cloud.Client, year int) Infra {
	databases, dbErr := client.Databases(ctx)
	caches, cacheErr := client.Caches(ctx)
	if dbErr != nil && cacheErr != nil {
		return Infra{}
	}

	s := Infra{Available: true}
	dbTypes := map[string]int{}
	for _, d := range databases {
		dbTypes[d.Type]++
		if d.CreatedAt.Year() == year {
			s.NewThisYear++
		}
	}
	cacheTypes := map[string]int{}
	for _, c := range caches {
		cacheTypes[c.Type]++
		if c.CreatedAt.Year() == year {
			s.NewThisYear++
		}
	}

	s.Databases = top(dbTypes, 5)
	s.Caches = top(cacheTypes, 5)

	return s
}

func persona(d Deploys) Persona {
	share := func(n int) float64 {
		if d.Total == 0 {
			return 0
		}
		return float64(n) / float64(d.Total)
	}

	switch {
	case d.Total == 0:
		return Persona{"zen", "Maestro zen", "Ni un deploy en todo el año. Si no se toca, no se rompe."}
	case share(d.LateNight) >= 0.15:
		return Persona{"owl", "Búho nocturno", "Tus mejores deploys salen cuando el resto del mundo duerme."}
	case share(d.FridayDeploys) >= 0.2:
		return Persona{"friday", "Deploy de viernes", "Las reglas son para otros. Viernes, 17 hs, a producción."}
	case d.Total >= 1000:
		return Persona{"machine", "Máquina de deploys", "Push to deploy no es una feature, es tu estilo de vida."}
	case d.SuccessRate >= 0.98 && d.Total >= 20:
		return Persona{"surgeon", "Cirujano", "Casi ningún deploy fallido. Precisión quirúrgica."}
	case d.LongestStreak >= 10:
		return Persona{"streak", "Constancia pura", "Deployaste días seguidos sin parar. Disciplina de hierro."}
	case share(d.FixCommits) >= 0.4:
		return Persona{"firefighter", "Bombero", "Fix, fix, fix. Apagaste todos los incendios del año."}
	default:
		return Persona{"artisan", "Artesano", "Deploys a ritmo propio, con cariño y sin apuro."}
	}
}

func top(counts map[string]int, n int) []Count {
	list := make([]Count, 0, len(counts))
	for name, c := range counts {
		if name != "" {
			list = append(list, Count{name, c})
		}
	}

	slices.SortFunc(list, func(a, b Count) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), strings.Compare(a.Name, b.Name))
	})

	return list[:min(n, len(list))]
}

func longestStreak(days map[string]int) int {
	dates := make([]time.Time, 0, len(days))
	for day := range days {
		t, _ := time.Parse(time.DateOnly, day)
		dates = append(dates, t)
	}
	slices.SortFunc(dates, time.Time.Compare)

	best, run := 0, 0
	for i, d := range dates {
		if i > 0 && d.Sub(dates[i-1]) == 24*time.Hour {
			run++
		} else {
			run = 1
		}
		best = max(best, run)
	}

	return best
}

func indexOfMax(values []int) int {
	best := 0
	for i, v := range values {
		if v > values[best] {
			best = i
		}
	}

	return best
}

func isFix(message string) bool {
	m := strings.ToLower(message)

	return strings.Contains(m, "fix") || strings.Contains(m, "hotfix") || strings.Contains(m, "bug")
}

func firstLine(message string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(message), "\n")
	if runes := []rune(line); len(runes) > 90 {
		return string(runes[:87]) + "..."
	}

	return line
}
