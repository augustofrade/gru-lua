package gru

import (
	"time"

	"github.com/Shopify/go-lua"
	"github.com/augustofrade/gru-lua/gru/definitions"
	"github.com/augustofrade/gru-lua/gru/internal/luautil"
)

func NewTimeModule() definitions.GruModule {
	module := definitions.NewModule("time", "Time related operations")

	module.HasCustomType("GruTime", "Table with useful time-related functions").
		Prop("year", "func(): integer", "Year of the time table").
		Prop("month", "func(): integer", "Month of the time table").
		Prop("day", "func(): integer", "Day of the time table").
		Prop("date_only", "func(): string", "Date formated as YYYY-MM-DD").
		Prop("time_only", "func(): string", "Time formated as hh:mm:ss").
		Prop("datetime", "func(): string", "Date and time formated as YYYY-MM-DD hh:mm:ss").
		Prop("RFC3339", "func(): string", "Date and time in RFC3339 format").
		Prop("unix", "func(): integer", "Unix epoch time of the table")

	module.FunctionBuilder("sleep", "Sleeps for <duration> seconds", timeSleep).
		NumberParam("seconds", "Duration in seconds").
		Register()

	module.FunctionBuilder("now", "Returns the current local time", timeNow).
		Returns("GruTime").
		Register()

	return module
}

func timeSleep(l *lua.State) int {
	secs, valid := l.ToNumber(1)
	if !valid {
		return luautil.PushError(l, "Expected number or a string convertible to a number")
	}

	time.Sleep(time.Duration(secs) * time.Second)
	return 0
}

func timeFrom(l *lua.State) {
	// TODO: implement function that can receive ("YYYY-MM-DD hh?:mm?:ss?"), (YYYY, MM, DD, hh?, mm?, ss?)
	// params with ? are optional
}

func timeNow(l *lua.State) int {
	return pushTimeTimeTable(l, time.Now())
}

func pushTimeTimeTable(l *lua.State, t time.Time) int {
	return luautil.NewObjectTable().
		Function("year", func(l *lua.State) int {
			l.PushInteger(t.Year())
			return 1
		}).
		Function("month", func(l *lua.State) int {
			m := int(t.Month())
			l.PushInteger(m)
			return 1
		}).
		Function("day", func(l *lua.State) int {
			l.PushInteger(t.Day())
			return 1
		}).
		Function("date_only", func(l *lua.State) int {
			l.PushString(t.Format(time.DateOnly))
			return 1
		}).
		Function("time_only", func(l *lua.State) int {
			l.PushString(t.Format(time.TimeOnly))
			return 1
		}).
		Function("datetime", func(l *lua.State) int {
			l.PushString(t.Format(time.DateTime))
			return 1
		}).
		Function("RFC3339", func(l *lua.State) int {
			l.PushString(t.Format(time.RFC3339))
			return 1
		}).
		Function("unix", func(l *lua.State) int {
			l.PushInteger(int(t.Unix()))
			return 1
		}).
		Push(l)
}
