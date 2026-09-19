# Runtime

> Module path: `gru.runtime`

Runtime metadata and error hook helper.

Run `gru modules runtime` for documentation through the CLI.

## Functions

### version() -> string

Returns the current Gru runtime build string.

Example:

```lua
print(gru.runtime.version())
```

### on_error(callback: function(err: string)) -> nil

Registers a callback to be triggered on runtime errors. The callback function receives the runtime error as argument.

Errors:

- The argument is not a function.

Example:

```lua
gru.runtime.on_error(function(err)
  print("Program crashed: " .. err)
end)
```

### benchmark_execution() -> nil

Benchmarks execution time of the program from the point in time it's called until the end of the execution.

Example:

```lua
gru.runtime.benchmark_execution()

-- do stuff...
-- EOF

-- "Finished execution in 500ms"
```
