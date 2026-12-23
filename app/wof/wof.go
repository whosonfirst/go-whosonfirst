package wof

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/whosonfirst/go-whosonfirst/v5/wof"
)

// usage prints the registered commands and exits with status 0.
func usage() {

	fmt.Println("Usage: wof [CMD] [OPTIONS]")
	fmt.Println("Valid commands are:")

	for _, cmd := range wof.Commands() {
		fmt.Printf("* %s\n", cmd)
	}

	os.Exit(0)
}

// Run executes the "wof" command named by the first command line argument, passing it the remaining arguments.
// It prints usage and exits if no command, "-h" or an unknown command is given.
func Run(ctx context.Context) error {

	if len(os.Args) < 2 {
		usage()
	}

	cmd := os.Args[1]

	if cmd == "-h" {
		usage()
	}

	if !strings.Contains(cmd, "://") {
		cmd += "://"
	}

	c, err := wof.NewCommand(ctx, cmd)

	if err != nil {
		usage()
	}

	args := make([]string, 0)

	if len(os.Args) > 2 {
		args = os.Args[2:]
	}

	err = c.Run(ctx, args)

	if err != nil {
		return fmt.Errorf("Failed to run '%s' command, %w", cmd, err)
	}

	return nil
}
