package tcobra

import (
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/jdotrjs/nonstdlib/set"
)

// GetSetFlags returns a set of all flasg that have been set on a cobra.Command
func GetSetFlags(cmd *cobra.Command) set.Set[string] {
	setFlags := set.New[string]()
	cmd.Flags().Visit(func(flag *pflag.Flag) {
		setFlags.Add(flag.Name)
	})
	return setFlags
}
