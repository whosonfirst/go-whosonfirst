package commands

import (
	"context"
	"sort"
	"strings"

	"github.com/aaronland/go-roster/v2"
)

// Command is a wof-spelunker-index subcommand.
type Command interface {
	// Run executes the command with the supplied command line arguments.
	Run(context.Context, []string) error
}

// CommandInitializationFunc is a function defined by individual command package and used to create
// an instance of that command
type CommandInitializationFunc = roster.Factory[Command]

// registry maps command names (used as URI schemes) to Command initialization functions.
var registry = roster.NewRegistry[Command]()

// RegisterCommand registers 'init_func' as the function used to create `Command` instances for 'scheme'.
func RegisterCommand(ctx context.Context, scheme string, init_func CommandInitializationFunc) error {
	return registry.Register(ctx, scheme, init_func)
}

// NewCommand returns a new `Command` instance for 'cmd', a command name registered by `RegisterCommand`.
func NewCommand(ctx context.Context, cmd string) (Command, error) {

	if !strings.Contains(cmd, "://") {
		cmd = cmd + "://"
	}

	return registry.New(ctx, cmd)
}

// Commands returns the list of command that have been registered.
func Commands() []string {

	commands := []string{}

	for _, scheme := range registry.Schemes(context.Background()) {
		commands = append(commands, strings.TrimSuffix(scheme, "://"))
	}

	sort.Strings(commands)
	return commands
}
