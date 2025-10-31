package models

// TypesTest demonstrates various Go type patterns
type TypesTest struct {
	// Basic types
	String  string
	Int     int
	Float   float64
	Bool    bool

	// Pointer types
	StringPtr  *string
	IntPtr     *int
	StructPtr  *User

	// Slice types
	StringSlice []string
	IntSlice    []int
	StructSlice []*User

	// Map types
	StringMap      map[string]string
	IntMap         map[string]int
	InterfaceMap   map[string]interface{}

	// Interface type
	Any interface{}

	// Channel types
	Chan chan int

	// Function type
	Fn func() error

	// Embedded struct type
	Embedded struct {
		ID int
	}
}

// User is a referenced type
type User struct {
	ID int
}
