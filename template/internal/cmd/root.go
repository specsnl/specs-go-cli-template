// Package cmd is the [[ .ProjectName ]] command tree.
//
// # No os.Exit here
//
// Commands return errors; main prints them and turns them into the exit code.
// os.Exit skips deferred cleanup, so calling it inside a command would leave
// writers unflushed.
package cmd

[[ if .RunsCommands -]]
import (
	"github.com/spf13/cobra"

	"[[ .GoModule ]]/internal/infra"
)
[[- else -]]
import "github.com/spf13/cobra"
[[- end ]]

const flagVersion = "version"

// Execute builds the command tree and runs it against the process's arguments
// and streams.
func Execute() error {
	return NewRootCmd().Execute()
}

[[- if .RunsCommands ]]

// deps is what the commands reach outside the process. NewRootCmd passes the
// real ones; the tests pass fakes. Add a field here, not a global, for the next
// thing a test has to replace: the environment, a clock, an HTTP client.
type deps struct {
	// runner runs other programs; nil runs them as processes on the command's
	// streams.
	runner infra.Runner
}

// runnerFor is the Runner a command runs its programs through.
func (d deps) runnerFor(cmd *cobra.Command) infra.Runner {
	if d.runner != nil {
		return d.runner
	}

	return infra.ExecRunner{Stdin: cmd.InOrStdin(), Stdout: cmd.OutOrStdout(), Stderr: cmd.ErrOrStderr()}
}
[[- end ]]

// NewRootCmd builds the [[ .ProjectName ]] root command, with every subcommand
// attached.
//
// Exported because a test drives the tree the way main does — build it, point
// cmd.SetOut/SetErr at buffers, execute — and that is the only way to assert
// what reaches each stream.
func NewRootCmd() *cobra.Command {
[[- if .RunsCommands ]]
	return newRootCmd(deps{})
}

// newRootCmd builds the tree on d. Hand d to every command that reaches outside
// the process, e.g. newSyncCmd(d), and run programs through d.runnerFor(cmd).
func newRootCmd(d deps) *cobra.Command {
[[- end ]]
	cmd := &cobra.Command{
		Use:   "[[ .ProjectName ]]",
		Short: "[[ .ProjectDescription | trimSuffix "." ]]",

		// Without SilenceUsage every runtime failure appends the full usage block
		// after the message. Usage helps with a bad flag, not with a failed run.
		SilenceUsage: true,

		// Without SilenceErrors Cobra prints its own "Error: ..." line in addition
		// to main's. main owns the single print.
		SilenceErrors: true,

		// The root has a RunE only so that --version has somewhere to be handled.
		// Without the flag it prints the help. Args stays nil so Cobra's legacy
		// validator keeps rejecting an unknown subcommand rather than silently
		// showing help for it.
		RunE: func(cmd *cobra.Command, _ []string) error {
			if version, _ := cmd.Flags().GetBool(flagVersion); version {
				writeVersion(cmd.OutOrStdout(), true)

				return nil
			}

			return cmd.Help()
		},
	}

	// Local, not persistent: --version answers for the binary, not for a
	// subcommand.
	//
	// Reimplemented rather than enabled with cmd.Version, because Cobra's
	// built-in flag renders through its own template. Going through writeVersion
	// is what keeps --version and `version --dont-prettify` byte-identical.
	cmd.Flags().Bool(flagVersion, false, "Print the version and exit (same as: version --dont-prettify)")

	cmd.AddCommand(
		newVersionCmd(),
	)

	return cmd
}
