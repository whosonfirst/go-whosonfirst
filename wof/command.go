package wof

import (
	"context"
	"strings"

	"github.com/aaronland/go-roster/v2"
)

// Command runs a wof subcommand with the supplied command-line arguments.
type Command interface {
	// Run runs the subcommand using 'args', the command-line arguments that follow the command name.
	Run(context.Context, []string) error
}

// registry maps URI schemes to Command initialization functions.
var registry = roster.NewRegistry[Command]()

// CommandInitializationFunc is a function used to create a Command from a URI.
type CommandInitializationFunc = roster.Factory[Command]

// MustRegisterCommand is like RegisterCommand but panics if registration fails.
func MustRegisterCommand(ctx context.Context, scheme string, fn CommandInitializationFunc) {

	err := RegisterCommand(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterCommand registers 'fn' as the function used to create Command instances for 'scheme'.
func RegisterCommand(ctx context.Context, scheme string, fn CommandInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewCommand returns a new Command for 'uri', using the initialization function registered for its scheme.
func NewCommand(ctx context.Context, uri string) (Command, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the sorted list of registered command schemes, each formatted as "scheme://".
func Schemes() []string {
	return registry.Schemes(context.Background())
}

// Commands returns the names of the registered commands, which are their schemes with any "://" removed.
func Commands() []string {

	schemes := Schemes()
	commands := make([]string, len(schemes))

	for i, s := range schemes {
		commands[i] = strings.Replace(s, "://", "", 1)
	}

	return commands
}
