package wrapped

import "time"

func Demo(year int) Wrapped {
	at := func(month time.Month, day, hour int) time.Time {
		return time.Date(year, month, day, hour, 12, 0, 0, time.UTC)
	}

	return Wrapped{
		Year:          year,
		Organization:  "Acme Inc.",
		Timezone:      "UTC",
		TokenReadOnly: true,
		GeneratedAt:   time.Now().UTC(),
		Applications: Apps{
			Total: 7, CreatedThisYear: 3, Environments: 15,
			Frameworks: []Count{{"laravel", 4}, {"laravel-go", 2}, {"next", 1}},
			Regions:    []Count{{"us-east-2", 5}, {"eu-central-1", 2}},
			Newest:     &Named{Name: "wrapped", At: at(time.December, 17, 10)},
		},
		Deployments: Deploys{
			Total: 1284, Succeeded: 1201, Failed: 71, SuccessRate: 0.944,
			TotalMinutes: 2411, AverageSeconds: 112,
			Fastest:       &Moment{Application: "landing", Environment: "production", Message: "Fix typo in hero", Branch: "main", Seconds: 34, At: at(time.April, 2, 11)},
			Slowest:       &Moment{Application: "api", Environment: "production", Message: "Upgrade to Laravel 13", Branch: "main", Seconds: 611, At: at(time.March, 18, 16)},
			First:         &Moment{Application: "api", Environment: "staging", Message: "Happy new year", Branch: "develop", Seconds: 98, At: at(time.January, 2, 9)},
			Last:          &Moment{Application: "wrapped", Environment: "production", Message: "Ship it", Branch: "main", Seconds: 87, At: at(time.December, 17, 19)},
			ByMonth:       [12]int{61, 74, 132, 118, 96, 88, 79, 102, 141, 127, 153, 113},
			ByWeekday:     [7]int{21, 248, 291, 263, 239, 187, 35},
			ByHour:        [24]int{12, 6, 3, 1, 0, 0, 2, 9, 28, 71, 104, 121, 88, 97, 132, 141, 125, 96, 61, 48, 38, 30, 27, 23},
			PeakHour:      15,
			BusiestDay:    &DayCount{Date: "2026-09-24", Count: 37},
			LongestStreak: 23, ActiveDays: 241, FridayDeploys: 187, LateNight: 22, FixCommits: 403,
			TopApplications: []Count{{"api", 512}, {"dashboard", 341}, {"landing", 198}, {"worker", 133}, {"wrapped", 41}},
			TopBranches:     []Count{{"main", 902}, {"develop", 288}},
			TopDeployers:    []Count{{"Taylor", 488}, {"Abigail", 371}, {"Steve", 240}},
		},
		Infrastructure: Infra{
			Available: true, NewThisYear: 3,
			Databases: []Count{{"neon_serverless_postgres", 3}, {"laravel_mysql", 1}},
			Caches:    []Count{{"laravel_valkey", 2}},
		},
		Facts: Facts{
			WeekendDeploys:  56,
			EarlyBird:       &Moment{Application: "api", Environment: "production", Message: "Morning hotfix", Branch: "main", Seconds: 71, At: time.Date(year, time.May, 6, 5, 48, 0, 0, time.UTC)},
			NightOwl:        &Moment{Application: "worker", Environment: "production", Message: "please work", Branch: "main", Seconds: 140, At: time.Date(year, time.August, 14, 3, 27, 0, 0, time.UTC)},
			Holidays:        []Count{{"Christmas", 2}, {"New Year's Day", 1}},
			LongestBreak:    &Break{From: "2026-07-11", To: "2026-07-27", Days: 15},
			CleanRun:        142,
			RecoveryMinutes: 23,
			MostFailedApp:   &Count{"dashboard", 29},
			TopWords:        []Count{{"checkout", 87}, {"dashboard", 64}, {"cache", 51}, {"queue", 40}, {"tests", 33}},
			TopEmoji:        []Count{{"🚀", 41}, {"🐛", 18}, {"🔥", 9}},
			LazyCommits:     97,
			ShortestMessage: "wip",
			LongestMessage:  1438,
			Reverts:         12,
			UniqueBranches:  64,
			LongestBranch:   "feature/checkout-refactor-with-new-payment-flow",
			UniqueAuthors:   6,
			HoursBetween:    6.8,
			BusiestHour:     &HourSpan{Date: "2026-09-24", Hour: 15, Count: 11},
		},
		Persona: Persona{"friday", "Friday Deployer", "Rules are for other people. Friday, 5 PM, straight to production."},
	}
}
