package core

import (
	"fmt"
	"io"

	"charm.land/glamour/v2"
)

// printMarkdown writes md to w: rendered with glamour when w is a TTY, else
// raw. w is stdout for Huh and stderr inside How's menu.
func printMarkdown(p Process, w io.Writer, tty bool, md string) error {
	if !tty {
		_, err := fmt.Fprintln(w, md)
		return err
	}
	r, err := glamour.NewTermRenderer(glamour.WithStandardStyle("dark"))
	if err != nil {
		return err
	}
	out, err := r.Render(md)
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, out)
	return err
}
