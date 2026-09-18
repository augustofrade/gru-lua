package gru

import (
	"fmt"

	"github.com/Shopify/go-lua"
	"github.com/augustofrade/gru-lua/gru/definitions"
	"github.com/augustofrade/gru-lua/gru/internal/luautil"
)

func NewRuntimeModule() definitions.GruModule {
	module := definitions.NewModule("runtime", "Provides direct access to the runtime")

	module.FunctionBuilder("version", "Current version of the Gru runtime", runtimeVersion).
		ReturnsString().
		Register()

	module.FunctionBuilder("on_error", "Set function as callback to be triggered on runtime errors", runtimeOnError).
		Param("callback_fn", "fun(err: string)", "Function to be executed on runtime error. Provides the error message").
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
