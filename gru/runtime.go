package gru

import (
	"fmt"
	"time"

	"github.com/Shopify/go-lua"
	"github.com/augustofrade/gru-lua/gru/definitions"
	"github.com/augustofrade/gru-lua/gru/internal/luautil"
)

var benchmarkStartTime *time.Time = nil

func NewRuntimeModule() definitions.GruModule {
	module := definitions.NewModule("runtime", "Provides direct access to the runtime")

	module.FunctionBuilder("version", "Current version of the Gru runtime", runtimeVersion).
		ReturnsString().
		Register()

	module.FunctionBuilder("on_error", "Set function as callback to be triggered on runtime errors", runtimeOnError).
		Param("callback_fn", "fun(err: string)", "Function to be executed on runtime error. Provides the error message").
		Register()

	module.FunctionBuilder("benchmark_execution",
		"Benchmarks execution time of the program from the point in time it's called until the end of the execution.",
		runtimeBenchmarkExecution).
		ReturnsNil().
		Register()

	return module
}

func runtimeVersion(l *lua.State) int {
	l.PushString(fmt.Sprintf("v%s", CurrentBuildVersion))
	return 1
}

func runtimeOnError(l *lua.State) int {
	if !l.IsFunction(1) {
		return luautil.ErrorResult(l, "Expected a function")
	}

	l.PushValue(1)
	l.SetField(lua.RegistryIndex, errorCallbackRegistryKey)
	return 0
}

func handleRuntimeError(l *lua.State, err error) {
	// pushes to the top of the stack the value of errorCallbackRegistryKey error callback at lua.RegistryIndex table
	l.Field(lua.RegistryIndex, errorCallbackRegistryKey)
	if l.IsFunction(-1) { // if an error callback was defined by the user, call it...
		l.PushString(err.Error())
		l.ProtectedCall(1, 0, 0)
	} else {
		fmt.Println(err)
		l.Pop(1)
	}
}

func runtimeBenchmarkExecution(l *lua.State) int {
	now := time.Now()
	benchmarkStartTime = &now
	return 0
}

func handleRuntimeExecutionBenchmark() {
	if benchmarkStartTime != nil {
		fmt.Printf("Finished execution in %v\n", time.Since(*benchmarkStartTime))
	}
}
