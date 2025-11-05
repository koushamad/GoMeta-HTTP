// This is a placeholder golden file for CLI command generation
// It will be updated once the actual CLI generator is implemented
// Run with -update flag to regenerate: go test -tags=e2e -update ./e2e/...

package cli

import (
	"github.com/urfave/cli/v2"
)

// TaskCommand creates the CLI command for Task operations
func TaskCommand() *cli.Command {
	return &cli.Command{
		Name:  "task",
		Usage: "Task management commands",
		Subcommands: []*cli.Command{
			taskCreateCommand(),
			taskListCommand(),
			taskUpdateCommand(),
			taskDeleteCommand(),
		},
	}
}

func taskCreateCommand() *cli.Command {
	return &cli.Command{
		Name:  "create",
		Usage: "Create a new task",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "title",
				Usage:    "Task title",
				Required: true,
			},
			&cli.StringFlag{
				Name:  "description",
				Usage: "Task description",
			},
			&cli.IntFlag{
				Name:  "priority",
				Usage: "Task priority (1-5)",
				Value: 3,
			},
		},
		Action: func(c *cli.Context) error {
			// Implementation pending
			return nil
		},
	}
}

func taskListCommand() *cli.Command {
	return &cli.Command{
		Name:  "list",
		Usage: "List all tasks",
		Action: func(c *cli.Context) error {
			// Implementation pending
			return nil
		},
	}
}

func taskUpdateCommand() *cli.Command {
	return &cli.Command{
		Name:  "update",
		Usage: "Update an existing task",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "id",
				Usage:    "Task ID",
				Required: true,
			},
		},
		Action: func(c *cli.Context) error {
			// Implementation pending
			return nil
		},
	}
}

func taskDeleteCommand() *cli.Command {
	return &cli.Command{
		Name:  "delete",
		Usage: "Delete a task",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "id",
				Usage:    "Task ID",
				Required: true,
			},
		},
		Action: func(c *cli.Context) error {
			// Implementation pending
			return nil
		},
	}
}
