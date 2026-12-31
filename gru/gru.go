package gru

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Shopify/go-lua"
	"github.com/augustofrade/gru-lua/gru/definitions"
)

var (
	CurrentBuildVersion = "unknown"
	CurrentBuildDate    = "N/A"
)

var _l *lua.State

var RegisteredModules = make([]definitions.GruModule, 0)

const errorCallbackRegistryKey = "gru.runtime.on_error"

// Inits the VM with all default Lua and Gru libraries
func initGru() {
	_l = lua.NewState()

	lua.OpenLibraries(_l)

	setArgv(_l)

	InitDefaultModules()
	RegisterDefaultModules()
}

// Handles a Lua file
func DoFile(file *string) {
	initGru()

	if err := prependScriptDirToPackagePath(*file); err != nil {
		handleRuntimeError(_l, err)
		return
	}

	if err := lua.DoFile(_l, *file); err != nil {
		handleRuntimeError(_l, err)
	}
	handleRuntimeExecutionBenchmark()
}

// Evalutes the passed Lua code
func Evalute(code *string) {
	initGru()

	if err := lua.DoString(_l, *code); err != nil {
		handleRuntimeError(_l, err)
	}
	handleRuntimeExecutionBenchmark()
}

// Sets all default Go Gru modules into a module sice.
func InitDefaultModules() {
	RegisteredModules = []definitions.GruModule{
		NewAssertModule(),
		NewColorsModule(),
		NewJsonModule(),
		NewTimeModule(),
		NewPathModule(),
		NewRuntimeModule(),
		NewZipModule(),
		NewEnvModule(),
		NewFsModule(),
		NewHttpModule(),
	}
}

// Registers all default Gru modules into Lua tables accessed through the default "gru" global table.
func RegisterDefaultModules() {
	// gru table
	_l.NewTable()

	for _, module := range RegisteredModules {
		RegisterGruModule(module)
	}

	_l.SetGlobal("gru")
}

// Registers a new Gru module alongside all its functions as Lua tables and functions
func RegisterGruModule(module definitions.GruModule) {
	_l.NewTable()
	for _, function := range module.Functions {
		_l.PushGoFunction(lua.Function(function.Implementation))
		// sets the function (top of stack) as value of function.Name key
		// table[function.Name] = GoFunction
		//
		_l.SetField(-2, function.Name)
	}
	// all functions have been popped from the stack,
	// therefore the top of the stack is the module Lua table
	// gruTable[module.Name] = moduleTable
	_l.SetField(-2, module.Name)
}

// Shopify's go-lua doesn't handle argv automatically
func setArgv(l *lua.State) {
	args := os.Args[1:]
	l.CreateTable(0, len(args))
	for i, v := range args {
		l.PushString(v)
		l.RawSetInt(-2, i+1)
	}
	l.SetGlobal("arg")
}

// Lua resolves require()s by the CWD instead of the directory of the executed file.
// This prepends the directory of the file to the VM state, specifying it so imports don't break
// when calling a file from a directory other than the CWD.
func prependScriptDirToPackagePath(file string) error {
	absFile, err := filepath.Abs(file)
	if err != nil {
		return err
	}

	dir := filepath.Dir(absFile)

	setupPackagePath := fmt.Sprintf(`package.path = %q .. package.path`,
		filepath.Join(dir, "?.lua")+";"+filepath.Join(dir, "?", "init.lua")+";")

	// "Injects" the package.path line into the VM state
	return lua.DoString(_l, setupPackagePath)
}
