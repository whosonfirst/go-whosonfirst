package writer

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	wof_writer "github.com/whosonfirst/go-writer/v3"
)

// ForkRequiredError is returned by `PullRequestWriter.Close` when a fork has to be created and that isn't permitted.
type ForkRequiredError struct {
	// Source is the repository to be forked, as "{OWNER}/{REPO}".
	Source string
	// Account is the user or organization which needs the fork.
	Account string
}

func (e *ForkRequiredError) Error() string {
	return fmt.Sprintf("%s needs a fork of %s. Use the -gh-fork flag (or fork=true parameter) to allow one to be created", e.Account, e.Source)
}

// forkAllower is implemented by writers which return `ForkRequiredError`.
type forkAllower interface {
	AllowFork(*ForkRequiredError)
}

// CloseWriter closes 'wr'. Each time that requires a fork the user is asked for permission to create it, and if
// given 'wr' is closed again.
func CloseWriter(ctx context.Context, wr wof_writer.Writer) error {

	for {

		err := wr.Close(ctx)

		var fork_err *ForkRequiredError

		if !errors.As(err, &fork_err) {
			return err
		}

		allower, ok := wr.(forkAllower)

		if !ok {
			return err
		}

		_, repo, _ := strings.Cut(fork_err.Source, "/")
		question := fmt.Sprintf("Create a fork of %s in %s? (A fork of it with another name would be renamed to %s.)", fork_err.Source, fork_err.Account, repo)

		yes, confirm_err := confirm(question)

		if confirm_err != nil {
			return fmt.Errorf("Failed to ask for permission to fork %s, %w", fork_err.Source, confirm_err)
		}

		if !yes {
			return err
		}

		allower.AllowFork(fork_err)
	}
}

// confirm asks the user a yes or no question. It is a variable so that tests can answer.
var confirm = confirmOnTerminal

// confirm_mutex prevents concurrent questions from being interleaved.
var confirm_mutex sync.Mutex

// confirmOnTerminal writes 'question' to STDERR and reads the answer from STDIN. The answer is no if STDIN is not a terminal.
func confirmOnTerminal(question string) (bool, error) {

	confirm_mutex.Lock()
	defer confirm_mutex.Unlock()

	info, err := os.Stdin.Stat()

	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false, nil
	}

	fmt.Fprintf(os.Stderr, "%s [y/N] ", question)

	answer, err := bufio.NewReader(os.Stdin).ReadString('\n')

	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}

	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes", nil
}
