package luautil

import (
	"fmt"

	"github.com/Shopify/go-lua"
	"github.com/augustofrade/gru-lua/gru/definitions"
)

// Gets the length of the table at index of stack
//
// ({ "a", "b" }, ...)
//
// GetTableLength(1) -> 2
func GetTableLength(l *lua.State, index int) int {
	l.Length(index)
	length, _ := l.ToInteger(-1)
	l.Pop(1)

	return length
}

// Gets table values. Expect all values to be of the string type.
func GetTableStringValues(l *lua.State) (*[]string, error) {
	values := make([]string, 0)

	i := 1
	for {
		l.RawGetInt(1, i)
		if l.IsNil(-1) {
			// end of the table
			l.Pop(1)
			break
		}

		if l.IsString(-1) {
			val, _ := l.ToString(-1)
			values = append(values, val)
		} else {
			return nil, fmt.Errorf("")
		}
		l.Pop(1)
		i++
	}

	return &values, nil
}

// Checks whether the table at index is an array table with consistent numerical indexes.
// Throws a runtime error if encounters an absent index
//
// { "orange", "apple", 1, true } -> true
//
// { [1] = 2, [2] = 3, [3] = 4 } -> true
//
// { [1] = 2, [3] = 4, [5] = 6 } -> false
//
// { 1, 2, nil, 3 } -> runtime error
func IsArrayTable(l *lua.State, index int) bool {
	length := GetTableLength(l, index)
	if length == 0 {
		return false
	}

	count := 0

	// Prevents errors from relative indexes (ex: -1) with the following required PushNil()
	absIndex := l.AbsIndex(index)

	l.PushNil()
	for l.Next(absIndex) {
		if l.TypeOf(-2) != lua.TypeNumber {
			// key is not a number
			l.Pop(1)
			return false
		}

		key, _ := l.ToInteger(-2)
		if key < 1 || key > length {
			l.Pop(1)
			return false
		}

		count++
		l.Pop(1)
	}

	return count == length
}

// TODO: Not used
func IsKeyedTable(l *lua.State, index int, expectedType lua.Type) bool {
	length := GetTableLength(l, index)
	if length == 0 {
		return false
	}

	// Prevents errors from relative indexes (ex: -1) with the following required PushNil()
	absIndex := l.AbsIndex(index)
	l.PushNil()
	for l.Next(absIndex) {
		if l.TypeOf(-2) != lua.TypeString {
			// key is not a string
			l.Pop(1)
			return false
		}

		if expectedType != 0 && l.TypeOf(-1) != expectedType {
			// value is not of the expected optional passed type
			l.Pop(1)
			return false
		}

		l.Pop(1)
	}

	return true
}

func IsTableEmpty(l *lua.State, index int) bool {
	absIndex := l.AbsIndex(index)
	l.PushNil()
	if l.Next(absIndex) {
		l.Pop(2)
		return false
	}

	return true
}

func TableHasKey(l *lua.State, index int, key string) bool {
	absIndex := l.AbsIndex(index)
	l.Field(absIndex, key)
	hasKey := !l.IsNil(-1)
	l.Pop(1)
	return hasKey
}

// Returns table at index either as []string for "arrays" or map[string]any for keyed tables
func LuaTableToGo(l *lua.State, index int) any {
	if IsArrayTable(l, index) {
		length := GetTableLength(l, index)
		result := make([]any, 0, length)

		for i := 1; i <= length; i++ {
			l.RawGetInt(index, i)
			result = append(result, LuaValueToGo(l, -1))
			l.Pop(1)
		}

		return result
	}

	// Prevents errors from relative indexes (ex: -1) with the following required PushNil()
	absIndex := l.AbsIndex(index)

	result := map[string]any{}
	l.PushNil()
	for l.Next(absIndex) {
		key, _ := l.ToString(-2)
		result[key] = LuaValueToGo(l, -1)
		l.Pop(1)
	}

	return result
}

// Lua implementation of GruModuleCustomType,
// responsible only for pushing functions and props to a custom type table,
// does not handle code generation.
type LuaGruCustomType struct {
	functions  map[string]definitions.LuaInteropFunc
	properties map[string]any
}

func NewObjectTable() *LuaGruCustomType {
	return &LuaGruCustomType{
		functions:  map[string]definitions.LuaInteropFunc{},
		properties: map[string]any{},
	}
}

func (ct *LuaGruCustomType) Function(name string, fn definitions.LuaInteropFunc) *LuaGruCustomType {
	ct.functions[name] = fn
	return ct
}

func (ct *LuaGruCustomType) Prop(name string, v any) *LuaGruCustomType {
	ct.properties[name] = v
	return ct
}

// Pushes the table with its functions and props onto the stack
func (ct *LuaGruCustomType) Push(l *lua.State) int {
	l.CreateTable(0, len(ct.functions))

	for name, fn := range ct.functions {
		l.PushGoFunction(lua.Function(fn))
		// tbl[name] = fn
		l.SetField(-2, name)
	}

	for name, v := range ct.properties {
		PushValue(l, v)
		// tbl[name] = v
		l.SetField(-2, name)
	}

	return 1
}
