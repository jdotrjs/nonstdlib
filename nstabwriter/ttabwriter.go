package nstabwriter

import (
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
)

type Config struct {
	MinWidth int
	TabWidth int
	Padding  int
	PadChar  byte
	Flags    uint
}

var DefaultConfigs = Config{
	MinWidth: 4,
	TabWidth: 8,
	Padding:  1,
	PadChar:  ' ',
	Flags:    0,
}

func Default() *tabwriter.Writer {
	return New(os.Stdout, DefaultConfigs)
}

func DefaultToString() (*tabwriter.Writer, func() string) {
	builder := &strings.Builder{}
	tw := New(builder, DefaultConfigs)
	return tw, func() string {
		tw.Flush()
		return builder.String()
	}
}

func New(tgt io.Writer, cfg Config) *tabwriter.Writer {
	return tabwriter.NewWriter(tgt, cfg.MinWidth, cfg.TabWidth, cfg.Padding, cfg.PadChar, cfg.Flags)
}

func PrintMap[K comparable, V any](m map[K]V) string {
	return PrintMapCustom(m)
}

func PrintMapCustom[K comparable, V any](m map[K]V, cfg ...string) string {
	tw, toString := DefaultToString()
	header := ""
	if len(cfg) > 1 {
		header = "\t" + cfg[1]
	}
	if len(cfg) > 0 {
		header = cfg[0] + header + "\n"
	}
	fmt.Fprint(tw, header)
	for k, v := range m {
		fmt.Fprintf(tw, "%v\t%v\n", k, v)
	}
	if len(m) == 0 && len(cfg) > 2 {
		fmt.Fprintf(tw, "%s\t%s", cfg[2], cfg[2])
	}
	return toString()

}
