package context

// Key represents a typed key for type-safe context access.
//
// Using typed keys instead of raw strings provides compile-time type safety
// and prevents runtime type assertion errors. Keys are generic and enforce
// the type of values that can be stored and retrieved.
//
// Example:
//
//	var ParserOutputKey = NewKey[[]StructDef]("parser.output")
//	ctx.SetTyped(ParserOutputKey, parsedStructs)
//	structs := ctx.GetTyped(ParserOutputKey)  // Type-safe, no assertion needed
type Key[T any] struct {
	name string
}

// NewKey creates a new typed key with the given name.
//
// The type parameter T specifies the type of values that can be stored
// with this key, providing compile-time type safety.
//
// Example:
//
//	var UserKey = NewKey[*User]("current.user")
//	var CountKey = NewKey[int]("item.count")
func NewKey[T any](name string) Key[T] {
	return Key[T]{name: name}
}

// String returns the key's name for logging and debugging.
func (k Key[T]) String() string {
	return k.name
}

// SetTyped stores a value in the context using a typed key.
//
// This provides type-safe storage without the need for type assertions
// when retrieving the value.
//
// Example:
//
//	var ConfigKey = NewKey[*Config]("app.config")
//	SetTyped(ctx, ConfigKey, cfg)
func SetTyped[T any](c *Context, key Key[T], value T) {
	c.Set(key.name, value)
}

// GetTyped retrieves a value from the context using a typed key.
//
// Returns the value and true if found, or the zero value and false if not found.
// No type assertion is needed because the key enforces the type.
//
// Example:
//
//	var ConfigKey = NewKey[*Config]("app.config")
//	cfg, ok := GetTyped(ctx, ConfigKey)
//	if !ok {
//	    log.Fatal("config not found")
//	}
func GetTyped[T any](c *Context, key Key[T]) (T, bool) {
	val, ok := c.Get(key.name)
	if !ok {
		var zero T
		return zero, false
	}
	typed, ok := val.(T)
	if !ok {
		var zero T
		return zero, false
	}
	return typed, true
}

// HasTyped checks if a typed key exists in the context.
//
// Example:
//
//	if HasTyped(ctx, ParserOutputKey) {
//	    // Process parser output
//	}
func HasTyped[T any](c *Context, key Key[T]) bool {
	return c.Has(key.name)
}

// DeleteTyped removes a value from the context using a typed key.
//
// Example:
//
//	DeleteTyped(ctx, TempDataKey)
func DeleteTyped[T any](c *Context, key Key[T]) {
	c.Delete(key.name)
}
