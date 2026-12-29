# Time

> Module path: `gru.time`

Time-related helpers.

Run `gru modules time` for documentation through the CLI.

## Custom Types

### GruTime

Object which represents an instant in time.

Properties:

- `year: fun(): integer`: Year of the time table.
- `month: fun(): integer`: Month of the time table.
- `day: fun(): integer`: Day of the time table.
- `unix: fun(): integer`: Unix epoch time of the table.
- `date_only: fun(): string`: Date formated as `YYYY-MM-DD`.
- `time_only: fun(): string`: Time formated as `hh:mm:ss`.
- `datetime: fun(): string`: Date and time formated as `YYYY-MM-DD hh:mm:ss`.
- `RFC3339: fun(): string`: Date and time in RFC3339 format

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
