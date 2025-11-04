package models

// Task represents a task in the task management system
// @gometa:cli command=task
// @gometa:cli subcommands=create,list,update,delete
type Task struct {
	// ID is the unique identifier
	// @gometa:cli flag=id type=string
	ID string `json:"id"`

	// Title is the task title
	// @gometa:cli flag=title type=string required=true
	Title string `json:"title"`

	// Description is the task description
	// @gometa:cli flag=description type=string
	Description string `json:"description"`

	// Priority is the task priority (1-5)
	// @gometa:cli flag=priority type=int default=3
	Priority int `json:"priority"`

	// Done indicates if the task is completed
	// @gometa:cli flag=done type=bool
	Done bool `json:"done"`
}
