package models

// This file contains intentional syntax errors for error scenario testing

type BrokenStruct struct {
	Name string
	// Missing closing brace below
	MissingBrace map[string]string
