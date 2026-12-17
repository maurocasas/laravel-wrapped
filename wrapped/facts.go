package wrapped

import (
	"slices"
	"strings"
	"time"
	"unicode"

	"app/cloud"
)

type Facts struct {
	WeekendDeploys  int       `json:"weekendDeploys"`
	EarlyBird       *Moment   `json:"earlyBird"`
	NightOwl        *Moment   `json:"nightOwl"`
	Holidays        []Count   `json:"holidays"`
	LongestBreak    *Break    `json:"longestBreak"`
	CleanRun        int       `json:"cleanRun"`
	RecoveryMinutes float64   `json:"recoveryMinutes"`
	MostFailedApp   *Count    `json:"mostFailedApp"`
	TopWords        []Count   `json:"topWords"`
	TopEmoji        []Count   `json:"topEmoji"`
	LazyCommits     int       `json:"lazyCommits"`
	ShortestMessage string    `json:"shortestMessage"`
	LongestMessage  int       `json:"longestMessage"`
	Reverts         int       `json:"reverts"`
	UniqueBranches  int       `json:"uniqueBranches"`
	LongestBranch   string    `json:"longestBranch"`
	UniqueAuthors   int       `json:"uniqueAuthors"`
	HoursBetween    float64   `json:"hoursBetween"`
	BusiestHour     *HourSpan `json:"busiestHour"`
}

type Break struct {
	From string `json:"from"`
	To   string `json:"to"`
	Days int    `json:"days"`
}

type HourSpan struct {
	Date  string `json:"date"`
	Hour  int    `json:"hour"`
	Count int    `json:"count"`
}

type entry struct {
	app        string
	env        string
	envID      string
	deployment cloud.Deployment
	at         time.Time
}

var holidays = map[string]string{
	"01-01": "New Year's Day",
	"02-14": "Valentine's Day",
	"12-24": "Christmas Eve",
	"12-25": "Christmas",
	"12-31": "New Year's Eve",
}

var lazyMessages = []string{"wip", "fix", "fixes", "test", "testing", "asdf", "update", "updates", "changes", "minor", "tmp", "temp", "stuff", "cambios", "arreglos", "prueba"}

var stopwords = strings.Fields(`the and for with from into that this are was not but you your our use add adds added
	merge branch pull request main master into of to in on at by an it is be as or
	de la el los las del que con por para en un una se al lo y o a su sus mas más es`)

func flatten(targets []target, pages [][]cloud.Deployment, start, end time.Time, loc *time.Location) []entry {
	var entries []entry

	for i, deployments := range pages {
		t := targets[i]
		for _, d := range deployments {
			if d.StartedAt == nil || d.StartedAt.Before(start) || !d.StartedAt.Before(end) {
				continue
			}
			entries = append(entries, entry{app: t.app.Name, env: t.env.Name, envID: t.env.ID, deployment: d, at: d.StartedAt.In(loc)})
		}
	}

	slices.SortFunc(entries, func(a, b entry) int { return a.at.Compare(b.at) })

	return entries
}

func summarizeFacts(entries []entry) Facts {
	f := Facts{}
	if len(entries) == 0 {
		return f
	}

	holidayCounts := map[string]int{}
	words := map[string]int{}
	emoji := map[string]int{}
	branches := map[string]bool{}
	authors := map[string]bool{}
	failures := map[string]int{}
	hours := map[HourSpan]int{}
	failedAt := map[string]time.Time{}
	var recoveries []float64
	run := 0

	for _, e := range entries {
		d, at := e.deployment, e.at
		message := strings.TrimSpace(firstLine(d.CommitMessage))

		if at.Weekday() == time.Saturday || at.Weekday() == time.Sunday {
			f.WeekendDeploys++
		}
		if name, ok := holidays[at.Format("01-02")]; ok {
			holidayCounts[name]++
		}

		moment := Moment{Application: e.app, Environment: e.env, Message: message, Branch: d.BranchName, Seconds: d.Duration().Seconds(), At: at}
		if at.Hour() >= 5 && (f.EarlyBird == nil || minuteOfDay(at) < minuteOfDay(f.EarlyBird.At)) {
			f.EarlyBird = &moment
		}
		if f.NightOwl == nil || nightScore(at) > nightScore(f.NightOwl.At) {
			f.NightOwl = &moment
		}

		hours[HourSpan{Date: at.Format(time.DateOnly), Hour: at.Hour()}]++

		if d.BranchName != "" {
			branches[d.BranchName] = true
			if len(d.BranchName) > len(f.LongestBranch) {
				f.LongestBranch = d.BranchName
			}
		}
		if author := d.Author(); author != "" {
			authors[author] = true
		}

		switch {
		case d.Failed():
			run = 0
			failures[e.app]++
			if _, pending := failedAt[e.envID]; !pending {
				failedAt[e.envID] = at
			}
		case d.Succeeded():
			run++
			f.CleanRun = max(f.CleanRun, run)
			if since, pending := failedAt[e.envID]; pending {
				recoveries = append(recoveries, at.Sub(since).Minutes())
				delete(failedAt, e.envID)
			}
		}

		if message == "" {
			continue
		}

		lower := strings.ToLower(message)
		if slices.Contains(lazyMessages, strings.Trim(lower, ".!")) || len([]rune(message)) <= 3 {
			f.LazyCommits++
		}
		if f.ShortestMessage == "" || len([]rune(message)) < len([]rune(f.ShortestMessage)) {
			f.ShortestMessage = message
		}
		f.LongestMessage = max(f.LongestMessage, len([]rune(strings.TrimSpace(d.CommitMessage))))
		if strings.Contains(lower, "revert") {
			f.Reverts++
		}
		for _, word := range strings.FieldsFunc(lower, func(r rune) bool { return !unicode.IsLetter(r) }) {
			if len([]rune(word)) >= 3 && !slices.Contains(stopwords, word) {
				words[word]++
			}
		}
		for _, r := range d.CommitMessage {
			if isEmoji(r) {
				emoji[string(r)]++
			}
		}
	}

	f.Holidays = top(holidayCounts, len(holidays))
	f.TopWords = top(words, 5)
	f.TopEmoji = top(emoji, 3)
	f.UniqueBranches = len(branches)
	f.UniqueAuthors = len(authors)
	f.LongestBreak = longestBreak(entries)

	if worst := top(failures, 1); len(worst) > 0 {
		f.MostFailedApp = &worst[0]
	}
	if len(recoveries) > 0 {
		var total float64
		for _, m := range recoveries {
			total += m
		}
		f.RecoveryMinutes = total / float64(len(recoveries))
	}
	if span := entries[len(entries)-1].at.Sub(entries[0].at); len(entries) > 1 {
		f.HoursBetween = span.Hours() / float64(len(entries)-1)
	}
	for span, n := range hours {
		if f.BusiestHour == nil || n > f.BusiestHour.Count || (n == f.BusiestHour.Count && span.Date < f.BusiestHour.Date) {
			f.BusiestHour = &HourSpan{Date: span.Date, Hour: span.Hour, Count: n}
		}
	}

	return f
}

func longestBreak(entries []entry) *Break {
	var best *Break

	for i := 1; i < len(entries); i++ {
		prev, next := dayOf(entries[i-1].at), dayOf(entries[i].at)
		days := int(next.Sub(prev).Hours()/24) - 1
		if days > 0 && (best == nil || days > best.Days) {
			best = &Break{From: prev.Format(time.DateOnly), To: next.Format(time.DateOnly), Days: days}
		}
	}

	return best
}

func dayOf(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func minuteOfDay(t time.Time) int {
	return t.Hour()*60 + t.Minute()
}

// Deploys between midnight and 5am count as later than 23:59 of the day before...
func nightScore(t time.Time) int {
	m := minuteOfDay(t)
	if t.Hour() < 5 {
		m += 24 * 60
	}

	return m
}

func isEmoji(r rune) bool {
	return unicode.Is(unicode.So, r) && r >= 0x1F000 || (r >= 0x2600 && r <= 0x27BF)
}
