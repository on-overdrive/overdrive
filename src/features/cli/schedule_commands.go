package cli

import (
	"slices"
	"strings"
	"time"
)

// Recurrence kinds, the same as those the schedules feature accepts.
const (
	recurrenceOnce   = "once"
	recurrenceDaily  = "daily"
	recurrenceWeekly = "weekly"
)

// localMomentLayout is accepted by --at besides RFC 3339.
const localMomentLayout = "2006-01-02 15:04"

// weekdayNames are indexed like time.Weekday, Sunday first.
var weekdayNames = []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

func (operation *commands) listSchedules(current *call) (any, error) {
	if err := current.parse(0); err != nil {
		return nil, err
	}
	return operation.ports.Schedules.List()
}

// scheduleFlags are the flags `schedule create` and `schedule update` share.
type scheduleFlags struct {
	project, bot, title, prompt, agent, profile, at, daily, weekly, time *string
}

func declareScheduleFlags(current *call) scheduleFlags {
	declare := func(name string) *string { return current.flags.String(name, "", "") }
	return scheduleFlags{
		project: declare("project"), bot: declare("bot"), title: declare("title"), prompt: declare("prompt"),
		agent: declare("agent"), profile: declare("profile"), at: declare("at"),
		daily: declare("daily"), weekly: declare("weekly"), time: declare("time"),
	}
}

// apply changes the schedule with the flags that were typed.
func (flags scheduleFlags) apply(current *call, schedule *Schedule) error {
	if current.given("title") {
		schedule.Title = *flags.title
	}
	if current.given("prompt") {
		schedule.Prompt = current.text(*flags.prompt)
	}
	if current.given("profile") {
		schedule.ContextProfileIdentifier = *flags.profile
	}

	chosen := 0
	for _, name := range []string{"at", "daily", "weekly"} {
		if current.given(name) {
			chosen++
		}
	}
	if chosen > 1 {
		return usage(current.name + ": choose one of --at, --daily and --weekly")
	}
	switch {
	case current.given("at"):
		moment, err := parseMoment(*flags.at)
		if err != nil {
			return usage(current.name + ": --at takes \"2006-01-02 15:04\" or an RFC 3339 date")
		}
		schedule.Recurrence, schedule.At, schedule.TimeOfDay, schedule.Weekdays = recurrenceOnce, &moment, "", nil
	case current.given("daily"):
		schedule.Recurrence, schedule.At, schedule.TimeOfDay, schedule.Weekdays = recurrenceDaily, nil, *flags.daily, nil
	case current.given("weekly"):
		weekdays, err := parseWeekdays(*flags.weekly)
		if err != nil {
			return err
		}
		schedule.Recurrence, schedule.At, schedule.Weekdays = recurrenceWeekly, nil, weekdays
	}
	if current.given("time") {
		if schedule.Recurrence == recurrenceOnce {
			return usage(current.name + ": --time goes with daily or weekly runs")
		}
		schedule.TimeOfDay = *flags.time
	}
	return nil
}

func (operation *commands) createSchedule(current *call) (any, error) {
	flags := declareScheduleFlags(current)
	if err := current.parse(0); err != nil {
		return nil, err
	}
	var schedule Schedule
	if err := flags.apply(current, &schedule); err != nil {
		return nil, err
	}
	if schedule.Recurrence == "" {
		return nil, usage("schedule create: choose --at, --daily or --weekly")
	}
	projectID, err := operation.scheduledProject(current, flags)
	if err != nil {
		return nil, err
	}
	schedule.ProjectID = projectID
	if schedule.ProviderIdentifier, err = operation.chooseAgent(current, *flags.agent); err != nil {
		return nil, err
	}
	if err := operation.askBeforeSchedule(current, actionSchedule, schedule); err != nil {
		return nil, err
	}
	return operation.ports.Schedules.Save(schedule)
}

// askBeforeSchedule asks the user before an agent starts later, or now, from a
// schedule: nobody is in front of it then, and the sandbox it gets is the one of
// that day.
func (operation *commands) askBeforeSchedule(current *call, action Action, schedule Schedule) error {
	if !current.caller.Confined {
		return nil
	}
	projects, err := operation.ports.Projects.List()
	if err != nil {
		return err
	}
	project := schedule.ProjectID
	for _, candidate := range projects {
		if candidate.ID == schedule.ProjectID {
			project = candidate.Name
		}
	}
	return operation.askWhenConfined(current, Question{
		Action: action, Subject: schedule.Title, ProjectID: schedule.ProjectID,
		Detail: strings.Join([]string{project, schedule.ProviderIdentifier, schedule.moments()}, " · ") + "\n\n" + schedule.Prompt,
	})
}

// moments tells when a schedule runs, as its flags do.
func (schedule Schedule) moments() string {
	switch schedule.Recurrence {
	case recurrenceOnce:
		if schedule.At == nil {
			return recurrenceOnce
		}
		return schedule.At.Local().Format(localMomentLayout)
	case recurrenceWeekly:
		days := make([]string, 0, len(schedule.Weekdays))
		for _, day := range schedule.Weekdays {
			if day >= 0 && day < len(weekdayNames) {
				days = append(days, weekdayNames[day])
			}
		}
		return recurrenceWeekly + " " + strings.Join(days, ",") + " " + schedule.TimeOfDay
	default:
		return schedule.Recurrence + " " + schedule.TimeOfDay
	}
}

// scheduledProject is the project a new schedule works in: the folder of
// the bot it wakes, or the project chosen.
func (operation *commands) scheduledProject(current *call, flags scheduleFlags) (string, error) {
	if *flags.bot == "" {
		project, err := operation.findProject(current, *flags.project)
		return project.ID, err
	}
	if *flags.project != "" {
		return "", usage("schedule create: choose --bot or --project, not both")
	}
	if operation.ports.Bots == nil {
		return "", usage("schedule create: bots are not available")
	}
	return operation.ports.Bots.ProjectOf(*flags.bot)
}

// updateSchedule changes the typed fields. Saving a schedule enables it again.
func (operation *commands) updateSchedule(current *call) (any, error) {
	flags := declareScheduleFlags(current)
	if err := current.parse(1); err != nil {
		return nil, err
	}
	schedule, err := operation.findSchedule(current)
	if err != nil {
		return nil, err
	}
	if err := flags.apply(current, &schedule); err != nil {
		return nil, err
	}
	if current.given("project") {
		project, err := operation.findProject(current, *flags.project)
		if err != nil {
			return nil, err
		}
		schedule.ProjectID = project.ID
	}
	if current.given("agent") {
		if schedule.ProviderIdentifier, err = operation.chooseAgent(current, *flags.agent); err != nil {
			return nil, err
		}
	}
	if err := operation.askBeforeSchedule(current, actionSchedule, schedule); err != nil {
		return nil, err
	}
	return operation.ports.Schedules.Save(schedule)
}

func (operation *commands) enableSchedule(current *call) (any, error) {
	return operation.onSchedule(current, func(schedule Schedule) error {
		if err := operation.askBeforeSchedule(current, actionSchedule, schedule); err != nil {
			return err
		}
		return operation.ports.Schedules.SetEnabled(schedule.ID, true)
	})
}

func (operation *commands) disableSchedule(current *call) (any, error) {
	return operation.onSchedule(current, func(schedule Schedule) error {
		return operation.ports.Schedules.SetEnabled(schedule.ID, false)
	})
}

func (operation *commands) runSchedule(current *call) (any, error) {
	if err := current.parse(1); err != nil {
		return nil, err
	}
	schedule, err := operation.findSchedule(current)
	if err != nil {
		return nil, err
	}
	if err := operation.askBeforeSchedule(current, actionScheduleRun, schedule); err != nil {
		return nil, err
	}
	if err := operation.ports.Schedules.RunNow(schedule.ID); err != nil {
		return nil, err
	}
	// A run that creates no task reports why on the schedule.
	current.positionals = []string{schedule.ID}
	return operation.findSchedule(current)
}

func (operation *commands) deleteSchedule(current *call) (any, error) {
	return operation.onSchedule(current, func(schedule Schedule) error { return operation.ports.Schedules.Delete(schedule.ID) })
}

func (operation *commands) onSchedule(current *call, change func(schedule Schedule) error) (any, error) {
	if err := current.parse(1); err != nil {
		return nil, err
	}
	schedule, err := operation.findSchedule(current)
	if err != nil {
		return nil, err
	}
	if err := change(schedule); err != nil {
		return nil, err
	}
	return done{OK: true}, nil
}

func (operation *commands) findSchedule(current *call) (Schedule, error) {
	reference := current.positional(0)
	if reference == "" {
		return Schedule{}, usage(current.name + ": name the scheduled task")
	}
	schedules, err := operation.ports.Schedules.List()
	if err != nil {
		return Schedule{}, err
	}
	return matchReference("scheduled task", reference, schedules,
		func(schedule Schedule) string { return schedule.ID },
		func(schedule Schedule) []string { return []string{schedule.Title} })
}

// parseMoment reads a local date and time, or an RFC 3339 one.
func parseMoment(value string) (time.Time, error) {
	if moment, err := time.ParseInLocation(localMomentLayout, value, time.Local); err == nil {
		return moment, nil
	}
	return time.Parse(time.RFC3339, value)
}

// parseWeekdays reads "mon,thu" into weekday numbers.
func parseWeekdays(value string) ([]int, error) {
	weekdays := []int{}
	for _, name := range strings.Split(value, ",") {
		day := slices.Index(weekdayNames, strings.ToLower(strings.TrimSpace(name)))
		if day < 0 {
			return nil, usage("--weekly takes days such as mon,thu")
		}
		if !slices.Contains(weekdays, day) {
			weekdays = append(weekdays, day)
		}
	}
	return weekdays, nil
}
