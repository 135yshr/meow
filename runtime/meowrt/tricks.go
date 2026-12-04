package meowrt

import (
	"fmt"
	"sync"
)

var (
	methodRegistry   = map[string]map[string]func(...Value) Value{}
	methodRegistryMu sync.RWMutex
)

// RegisterMethod registers a method for a named type.
func RegisterMethod(typeName, methodName string, fn func(...Value) Value) {
	methodRegistryMu.Lock()
	defer methodRegistryMu.Unlock()
	if methodRegistry[typeName] == nil {
		methodRegistry[typeName] = map[string]func(...Value) Value{}
	}
	methodRegistry[typeName][methodName] = fn
}

// LookupMethod returns the method function for a type, if registered.
func LookupMethod(typeName, methodName string) (func(...Value) Value, bool) {
	methodRegistryMu.RLock()
	defer methodRegistryMu.RUnlock()
	if methods, ok := methodRegistry[typeName]; ok {
		if fn, ok := methods[methodName]; ok {
			return fn, true
		}
	}
	return nil, false
}

// HasMethod reports whether a method is groomed onto k: onto its own type, or,
// for a variant, onto the sum kitty it belongs to.
func HasMethod(k *Kitty, methodName string) bool {
	if _, ok := LookupMethod(k.TypeName, methodName); ok {
		return true
	}
	if k.Sum != "" {
		_, ok := LookupMethod(k.Sum, methodName)
		return ok
	}
	return false
}

// ClearMethods removes all registered methods from the registry.
func ClearMethods() {
	methodRegistryMu.Lock()
	defer methodRegistryMu.Unlock()
	methodRegistry = map[string]map[string]func(...Value) Value{}
}

// DispatchMethod calls a method on a value by looking up the method registry.
// Errors propagate as Furball values.
func DispatchMethod(obj Value, methodName string, args ...Value) Value {
	if f, ok := obj.(*Furball); ok {
		return f
	}
	if f := propagate(args...); f != nil {
		return f
	}
	typeName := ""
	sum := ""
	if k, ok := obj.(*Kitty); ok {
		typeName = k.TypeName
		sum = k.Sum
	}
	if typeName == "" {
		return &Furball{Message: fmt.Sprintf("Hiss! cannot call method %s on non-%s value, nya~", methodName, Word("kitty"))}
	}
	fn, ok := LookupMethod(typeName, methodName)
	if !ok && sum != "" {
		// A method groomed onto a sum kitty belongs to every variant of it.
		typeName = sum
		fn, ok = LookupMethod(sum, methodName)
	}
	if !ok {
		return &Furball{Message: fmt.Sprintf("Hiss! no method %s for type %s, nya~", methodName, typeName)}
	}
	allArgs := make([]Value, 0, len(args)+1)
	allArgs = append(allArgs, obj)
	allArgs = append(allArgs, args...)
	return fn(allArgs...)
}
