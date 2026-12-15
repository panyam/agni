package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"

	"github.com/panyam/agni/mountset"
	"github.com/panyam/goapplib/storage/mounts"
)

// openCmd serves ONE design and prints the URL that shows it.
//
// It exists because the CLI and the viewer disagreed about where you are standing. Every other
// command assumes the working directory is where your netlist lives (`agni check board.edn`), and
// the viewer assumed the opposite. You started a server, gave it a mount, then navigated a browse
// tree to find the file you were already pointing at. `agni serve` from a design directory did not
// even start, because its assets are not there (agni issue 462).
//
// It composes the same server as `serve`, through runViewer, so the two cannot drift into
// answering differently about the same design.
func openCmd() *cobra.Command {
	var addr, webDir, marksDir string
	c := &cobra.Command{
		Use:   "open <design>",
		Short: "Serve one design and print the URL that shows it",
		Long: "open starts the viewer for a single design and prints its URL, so a board can be\n" +
			"looked at from the directory it lives in. It binds loopback on a free port unless\n" +
			"--addr says otherwise, and it serves ONLY the design named (and its project, where it\n" +
			"has one). Ctrl-C stops it.\n\n" +
			"It also prints ready-made agni check and agni trace lines against this server. Each\n" +
			"carries --mount, because each process mints its own mounts and a second agni would not\n" +
			"know this one's. agni check <design> --server self reads and serves a design in one process.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Resolve the design the way every other command does, so a declared COMPANION opens as its
			// design's entry rather than as itself. The URL is built from what was READ, not from what
			// was typed, or the page would show a different design from the one named.
			ws, err := workspace()
			if err != nil {
				return err
			}
			src, err := newDesignResolver(ws).Resolve(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			u, err := mounts.ParseURI(src.NetlistURI)
			if err != nil {
				return err
			}
			m, ok := mountset.Find(ws.Mounts(), u.Mount)
			if !ok {
				return fmt.Errorf("%s resolved to mount %q, which this run has no root for", args[0], u.Mount)
			}
			if err := refuseTooBroadRoot(m.Source); err != nil {
				return err
			}
			if addr == "" {
				port, err := freePort()
				if err != nil {
					return err
				}
				addr = net.JoinHostPort("127.0.0.1", port)
			}

			view := "/mounts/" + u.Mount + "/" + u.Path + "/view"
			if marksDir == "" {
				if marksDir, err = defaultMarksDir(m.Source); err != nil {
					return err
				}
			}
			return runViewer(cmd, viewerOpts{
				addr:        addr,
				webDir:      webDir,
				extraMounts: []mounts.Mount{m},
				banner: func(urls []string, _ int) {
					openBanner(cmd.ErrOrStderr(), urls[0], m, src.NetlistURI, view)
				},
				requireViewer: true,
				designCache:   defaultDesignCache,
				marksDir:      marksDir,
			})
		},
	}
	c.Flags().StringVar(&addr, "addr", "", "address to listen on; empty picks a free port on loopback, which is what keeps two open runs from colliding and keeps a design directory off the network")
	c.Flags().StringVar(&marksDir, "marks-dir", "", "folder to keep this design's marks and acknowledgements in. Defaults to one folder per project under your user state folder ($XDG_STATE_HOME/agni/marks, ~/.local/state/agni/marks on Linux, the user config folder's agni/marks elsewhere), so marks survive a restart with no setup")
	c.Flags().StringVar(&webDir, "web-dir", "", "directory holding the viewer's own assets; see agni serve --help. Defaults to "+defaultWebDir+", then web_dir in the nearest agni.yaml, then "+envWebDir)
	return c
}

// refuseTooBroadRoot rejects serving a mount rooted at the home directory or a filesystem root.
//
// `open` mints a mount for the design it was given, rooted at the enclosing project or at the file's
// own directory (cliWorkspace.mint), so the root is bounded for every ordinary argument. `agni open .`
// in a directory that is neither is the exception, and from $HOME it would put a home directory on an
// HTTP listener.
//
// It refuses rather than warning, and offers no override. A warning is read after the fact, and
// someone pastes a --force flag from a forum without reading the sentence above it. Naming a design,
// or a narrower directory, is not a hardship.
func refuseTooBroadRoot(root string) error {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil // not resolvable is not this check's business; the reader will fail on its own terms
	}
	abs = filepath.Clean(abs)
	if abs == filepath.Dir(abs) {
		return fmt.Errorf("refusing to serve %s: that is a filesystem root. Name a design, or a directory that holds one", abs)
	}
	if home, err := os.UserHomeDir(); err == nil && filepath.Clean(home) == abs {
		return fmt.Errorf("refusing to serve %s: that is your home directory, and serving it would put all of it on an HTTP listener. Name a design, or a directory that holds one", abs)
	}
	return nil
}

// freePort asks the kernel for a port nobody is using.
//
// Binding :0 and reading back the assignment races with anything else doing the same. The race is
// worth taking here. The alternative is a fixed default, and 8080 is the very port where a
// developer already has a server. A collision at this scale is a retry, where a fixed port is a
// daily annoyance.
func freePort() (string, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", fmt.Errorf("finding a free port: %w", err)
	}
	defer l.Close()
	_, port, err := net.SplitHostPort(l.Addr().String())
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(port), nil
}

// openBanner prints the design's own URL and a check command that works when pasted. `open` exists
// to give you those two.
//
// serveURLs ends its addresses with a slash, and both the view path and --server want a bare
// origin. A doubled slash is cosmetic in a browser and is NOT cosmetic in --server, which
// concatenates rather than joins.
//
// The check line includes --mount. Mounts are minted PER PROCESS, so a second agni knows nothing of
// the mount this server minted. It refuses the URI outright and says to pass --mount. With --mount
// printed, the line runs when pasted rather than only illustrating.
func openBanner(w io.Writer, rawURL string, m mounts.Mount, designURI, viewPath string) {
	base := strings.TrimSuffix(rawURL, "/")
	fmt.Fprintf(w, "%s%s\n", base, viewPath)
	fmt.Fprintf(w, "\ncheck it against this server:\n  agni check --mount %s=%s %s --verdicts --server %s\n",
		m.Name, m.Source, designURI, base)
	// The trace line is printed for the same reason as the check line. --server needs a mount the
	// operator declared. This process minted its own mount, so a hand-built command naming another
	// mount gives exactly the mismatch the flag's server check exists to catch. One process mints
	// the mount and serves it, so a command it writes out cannot disagree with it.
	//
	// This line kept saying --url-base for a release after the check line above it moved to --server.
	// That is worse than a stale doc, because the line is generated for someone to copy (agni issue
	// 636). TestOpenBannerNamesNoRemovedFlag stops the pair drifting again.
	fmt.Fprintf(w, "\ntrace a signal on it:\n  agni trace --mount %s=%s %s --from <ref.pin> --to <ref.pin> --server %s\n",
		m.Name, m.Source, designURI, base)
	fmt.Fprintf(w, "\nCtrl-C to stop.\n")
}

// defaultMarksDir is where `agni open` keeps a project's marks with no flag (agni issue 1594): one
// folder per project root under the user's state folder. The folder is named by a hash of the
// root's absolute path, since `open` names its mount after the project, and two projects of one
// name elsewhere on the disk must not share marks.
func defaultMarksDir(root string) (string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	base := os.Getenv("XDG_STATE_HOME")
	if base == "" {
		if runtime.GOOS == "linux" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", fmt.Errorf("finding a folder for marks: %w; pass --marks-dir", err)
			}
			base = filepath.Join(home, ".local", "state")
		} else if base, err = os.UserConfigDir(); err != nil {
			return "", fmt.Errorf("finding a folder for marks: %w; pass --marks-dir", err)
		}
	}
	h := sha256.Sum256([]byte(filepath.Clean(abs)))
	return filepath.Join(base, "agni", "marks", hex.EncodeToString(h[:8])), nil
}
