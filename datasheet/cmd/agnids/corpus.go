package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/datasheet/corpus"
	"github.com/panyam/agni/datasheet/dsservice"
	"github.com/panyam/agni/datasheet/folder"
	"github.com/panyam/agni/internal/fileurl"
	"github.com/panyam/agni/internal/storeurl"
)

// publishCmd publishes a draft from the corpus's store by MPN (agni issues 747, 749). It is the
// scripted form of the workbench's PublishDraft. It validates the draft and refuses one that fails,
// listing every problem. It also refuses a draft whose MPN another published file already seeds.
// Otherwise it writes <mpn>.textproto and the index. The draft is kept as the start of the next
// edit.
func publishCmd() *cobra.Command {
	var dir, maker string
	c := &cobra.Command{
		Use:   "publish <mpn>",
		Short: "Validate a draft and make it the published spec for its MPN",
		Long: `Publish the draft for an MPN from a corpus's store, where the workbench saves drafts, into
the same corpus's published specs, where checks and PartSpecService read them, and record it in the
index (` + corpus.IndexFile + `).

A draft is saved without validation so work is never lost, and no check reads one. Publishing runs
param.Validate and refuses a draft that fails it, listing every problem. A part number can have an
entry per maker: publishing a maker's draft replaces that maker's published spec, and a new maker's
goes in a file of its own. --manufacturer picks the draft when a part number has drafts from several
makers.

  agnids publish LM1117 --corpus params/`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := openCorpusURL(cmd.Context(), dir, true)
			if err != nil {
				return err
			}
			p, err := newDraftStore(c).Publish(cmd.Context(), args[0], maker)
			var refused *dsservice.PublishRefused
			if errors.As(err, &refused) {
				var b strings.Builder
				b.WriteString(refused.Reason)
				for _, pr := range refused.Problems {
					fmt.Fprintf(&b, "\n  [%s] %s", pr.Kind, pr.Message)
				}
				return errors.New(b.String())
			}
			if err != nil {
				return err
			}
			verb := "published"
			if p.Replaced {
				verb = "republished"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s; index generation %d\n", verb, args[0], p.Generation)
			return nil
		},
	}
	c.Flags().StringVar(&dir, "corpus", "", "the corpus holding the draft and the published specs, a folder or a bucket prefix such as s3://<bucket>/<prefix> (required)")
	c.Flags().StringVar(&maker, "manufacturer", "", "the maker whose draft to publish, when the part number has drafts from several")
	return c
}

// mergeMuxCmd merges a pin-mux reference into the corpus's published spec for its MPN (agni issue
// 1200). The reference is kept as its own file. A team holding a mux table then publishes one file
// per MPN rather than hand-merging the table into the spec.
func mergeMuxCmd() *cobra.Command {
	var dir string
	var replace bool
	c := &cobra.Command{
		Use:   "merge-mux <mux.yaml>",
		Short: "Merge a pin-mux table into the published spec for its MPN",
		Long: `Merge a pin-mux reference, a PartSpec in YAML holding only pins and their alternates, into the
spec a corpus publishes for the same MPN, and record it in the index (` + corpus.IndexFile + `).

Each reference pin joins the published pin it describes by id, else by a designator they share in a
package, else by name. A joined pin adds the reference's alternates to its own, skipping any name it
already lists, so two partial tables for one part both land and merging a table twice changes
nothing. With --replace it takes the reference's alternates in place of its own, which is how a
revised table removes a function the revision removed. A joined pin's name, prov and id stay as
published. A reference pin that joins nothing is added, and needs a prov. The merged spec replaces
the file that already seeds the MPN, and must pass param.Validate like any publication. An MPN the
corpus does not seed yet is published from the reference alone.

  agnids merge-mux kw47.pin_mux.yaml --corpus params/
  agnids merge-mux kw47-rev-b.pin_mux.yaml --corpus params/ --replace`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := openCorpusURL(cmd.Context(), dir, true)
			if err != nil {
				return err
			}
			mux, err := os.ReadFile(args[0]) // #nosec G304 -- the reference file the user named
			if err != nil {
				return err
			}
			p, err := writePromoted(cmd.Context(), c, func(fsys fs.FS, prev *corpus.Index) (*corpus.Promoted, error) {
				return corpus.MergeMux(mux, param.PinMuxMerge{Replace: replace}, fsys, prev)
			})
			if err != nil {
				return err
			}
			verb := "published"
			if p.Replaces {
				verb = "merged into"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s for %s; index generation %d\n", verb, p.File, p.Spec.GetMpn(), p.Index.Generation)
			return nil
		},
	}
	c.Flags().StringVar(&dir, "corpus", "", "the corpus holding the published specs, a folder or a bucket prefix (required)")
	c.Flags().BoolVar(&replace, "replace", false, "replace a joined pin's alternates rather than adding to them, for a revised table")
	return c
}

// openCorpusURL opens the corpus value names, a folder or a bucket prefix (agni issue 2481). A bare
// path, or a file:// URL with a relative path, is a folder on this machine. existing refuses a folder
// that is not there, so a mistyped path is an error rather than a new, empty corpus.
func openCorpusURL(ctx context.Context, value string, existing bool, opts ...storeurl.Option) (*storeurl.Corpus, error) {
	if value == "" {
		return nil, fmt.Errorf("--corpus is required")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if dir, isFile := strings.CutPrefix(value, "file://"); isFile || !strings.Contains(value, "://") {
		if !isFile {
			dir = value
		}
		abs, err := filepath.Abs(fileurl.Path(dir))
		if err != nil {
			return nil, err
		}
		if fi, err := os.Stat(abs); existing && (err != nil || !fi.IsDir()) {
			return nil, fmt.Errorf("--corpus %q is not a directory", value)
		}
		value = fileurl.FromPath(abs)
	}
	return storeurl.OpenCorpus(ctx, "corpus", value, opts...)
}

// indexCmd rebuilds a corpus's index from its files. The files are the source of truth. Run it after
// editing a published spec by hand. A corpus repository's CI runs it with --check to catch an edit
// that skipped the rebuild.
func indexCmd() *cobra.Command {
	var check bool
	c := &cobra.Command{
		Use:   "index <corpus>",
		Short: "Rebuild a corpus's index from its spec files, or check that it is current",
		Long: `Walk a published corpus, validate every spec as LoadSet does, and rewrite its index
(` + corpus.IndexFile + `). The generation advances only when the entries changed. A file that does not
validate, or two files claiming one MPN, fail the rebuild and leave the index as it was.
The corpus's listing (` + folder.IndexFile + `) is optional. When there is one, a listing that does not
parse, a row with no pdf, or a pdf listed twice fails the rebuild too.

With --check, write nothing and exit non-zero when the index is missing or does not match the files,
listing each MPN that differs.

  agnids index params/
  agnids index params/ --check`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir := args[0]
			c, err := openCorpusURL(cmd.Context(), dir, true)
			if err != nil {
				return err
			}
			fsys, err := c.FS(cmd.Context())
			if err != nil {
				return err
			}
			if err := checkListing(fsys); err != nil {
				return err
			}
			version, err := versionOrNone(cmd.Context(), c, corpus.IndexFile)
			if err != nil {
				return err
			}
			prev, err := readIndex(fsys)
			if err != nil {
				return err
			}
			next, changed, err := corpus.Refresh(fsys, prev)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if check {
				if prev == nil {
					return fmt.Errorf("%s has no %s; run `agnids index %s`", dir, corpus.IndexFile, dir)
				}
				if changed {
					return fmt.Errorf("%s is stale; run `agnids index %s`:\n  %s", corpus.IndexFile, dir, strings.Join(corpus.Diff(prev, next), "\n  "))
				}
				fmt.Fprintf(out, "%s is current: %d specs, generation %d\n", corpus.IndexFile, len(next.Entries), next.Generation)
				return nil
			}
			if !changed {
				fmt.Fprintf(out, "%s unchanged: %d specs, generation %d\n", corpus.IndexFile, len(next.Entries), next.Generation)
				return nil
			}
			if err := writeIndex(cmd.Context(), c, next, version); err != nil {
				return err
			}
			fmt.Fprintf(out, "%s updated: %d specs, generation %d\n", corpus.IndexFile, len(next.Entries), next.Generation)
			for _, d := range corpus.Diff(prev, next) {
				fmt.Fprintf(out, "  %s\n", d)
			}
			return nil
		},
	}
	c.Flags().BoolVar(&check, "check", false, "write nothing, and exit non-zero when the index is missing or stale")
	return c
}

// readIndex reads the corpus's index, treating a corpus never indexed as having none.
func readIndex(fsys fs.FS) (*corpus.Index, error) {
	ix, err := corpus.Read(fsys)
	if errors.Is(err, corpus.ErrNoIndex) {
		return nil, nil
	}
	return ix, err
}

// checkListing refuses a corpus whose listing, index.yaml, a server could not key: one that does not
// parse, a row with no pdf, or a pdf listed twice. A corpus with no listing passes, since the listing
// is optional (agni issue 2536). PutListing refuses the same rows from the workbench.
func checkListing(fsys fs.FS) error {
	data, err := fs.ReadFile(fsys, folder.IndexFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("%s: %w", folder.IndexFile, err)
	}
	rows, err := folder.ParseIndex(data)
	if err != nil {
		return err
	}
	if err := folder.CheckListing(rows); err != nil {
		return fmt.Errorf("%s: %w", folder.IndexFile, err)
	}
	return nil
}
