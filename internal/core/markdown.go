package core

import (
	"fmt"
	"io"
	"os"

	"charm.land/glamour/v2"
	"charm.land/glamour/v2/styles"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/term"
)

// printMarkdown writes md to w: rendered with glamour when w is a TTY, else
// raw. w is stdout for Huh and stderr inside How's menu.
func printMarkdown(p Process, w io.Writer, tty bool, md string) error {
	if !tty {
		_, err := fmt.Fprintln(w, md)
		return err
	}
	out, color := styled(p, w, tty)
	style := p.getenv("GLAMOUR_STYLE")
	switch {
	case !color: // NO_COLOR, with any value, as no-color.org says
		style = styles.NoTTYStyle
	case style != "":
	// Without colors (TERM=dumb) either style does; the query would stall
	// such a terminal 2 s per try and print its escape codes.
	case colorprofile.Env(p.Env) <= colorprofile.ASCII, p.Dark == nil || p.Dark(w):
		style = styles.DarkStyle
	default:
		style = styles.LightStyle
	}
	width := 80 // glamour's default; it pads every line to the width
	if f, ok := w.(*os.File); ok {
		if cols, _, err := term.GetSize(f.Fd()); err == nil && cols < width {
			width = cols
		}
	}
	r, err := glamour.NewTermRenderer(glamour.WithStylePath(style), glamour.WithWordWrap(width))
	if err != nil {
		return fmt.Errorf("GLAMOUR_STYLE: %w", err)
	}
	rendered, err := r.Render(md)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, rendered)
	return err
}

// DarkBackground asks the terminal behind w for its background color, and
// says dark when it can't tell.
func DarkBackground(w io.Writer) bool {
	f, ok := w.(*os.File)
	// Query and read the reply through w itself: stdin may be a pipe
	// (pbpaste | huh), but a terminal's fds are all open read-write. Checked
	// on a pty with lipgloss v2.1.1; (stdin, w) fails there.
	return !ok || lipgloss.HasDarkBackground(f, f)
}
