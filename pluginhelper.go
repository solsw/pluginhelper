package pluginhelper

import (
	"fmt"
	"plugin"
)

// Value looks up symName in p and returns the symbol as T.
// For an exported variable, use a pointer to its declared type.
// For an exported function, use its function signature.
//
//	count, err := Value[*int](p, "Count")     // var Count int
//	run, err := Value[func() error](p, "Run") // func Run() error
func Value[T any](p *plugin.Plugin, symName string) (T, error) {
	symbol, err := p.Lookup(symName)
	if err != nil {
		var zero T
		return zero, err
	}
	t, ok := symbol.(T)
	if !ok {
		return t, fmt.Errorf("symbol %s has wrong type: %T", symName, symbol)
	}
	return t, nil
}

// ValuePath opens the plugin at path and looks up symName using [Value].
// As with Value, use a pointer type for a variable and a function signature for a function.
func ValuePath[T any](path, symName string) (T, error) {
	p, err := plugin.Open(path)
	if err != nil {
		var zero T
		return zero, err
	}
	return Value[T](p, symName)
}
