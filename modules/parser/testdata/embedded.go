package models

// Address represents a physical address
type Address struct {
	Street string
	City   string
	State  string
	ZIP    string
}

// Person represents a person
type Person struct {
	Name    string
	Address // Embedded
}

// Employee represents an employee
type Employee struct {
	Person     // Embedded
	EmployeeID string
	Department string
}
