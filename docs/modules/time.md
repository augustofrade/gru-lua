# Time

> Module path: `gru.time`

Time-related helpers.

Run `gru modules time` for documentation through the CLI.

### GruTime

Object which represents an instant in time.

Properties:

- `year: func(): integer`: Year of the time table.
- `month: func(): integer`: Month of the time table.
- `day: func(): integer`: Day of the time table.
- `unix: func(): integer`: Unix epoch time of the table.
- `date_only: func(): string`: Date formated as `YYYY-MM-DD`.
- `time_only: func(): string`: Time formated as `hh:mm:ss`.
- `datetime: func(): string`: Date and time formated as `YYYY-MM-DD hh:mm:ss`.
- `RFC3339: func(): string`: Date and time in RFC3339 format

## Functions

### sleep(seconds: number) -> nil

Pauses the execution for the provided number of seconds.

Errors:

- The argument is not a number or a string convertible to a number.

Example:

```lua
gru.time.sleep(1)
```

### now() -> GruTime

Returns the current local time.

Example:

```lua
local now = gru.time.now()
local year = now.year() -- or now:year()

print("Today is " .. now.datetime())
```
