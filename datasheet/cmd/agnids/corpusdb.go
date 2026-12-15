package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/datasheet/corpusdb"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/service"
)

// corpusCmd moves a corpus between a folder, the interchange format, and --store (agni issue 2537).
func corpusCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "corpus",
		Short: "Load a corpus folder into --store, or write the store's corpus out as a folder",
	}
	c.AddCommand(corpusImportCmd(), corpusExportCmd(), corpusDeleteCmd())
	return c
}

// corpusFlags are the flags import and export share.
type corpusFlags struct {
	store, answers                          string
	s3Endpoint, gcsEndpoint, azblobEndpoint string
}

func (f *corpusFlags) add(c *cobra.Command) {
	c.Flags().StringVar(&f.store, "store", "", "agni serve's --store, such as sqlite:///srv/agni.db or postgres://agni@db/agni, which holds the corpus (required)")
	c.Flags().StringVar(&f.answers, "answers-store", "", "agni serve's --answers-store, where each doc-IR is a part. Needed when the corpus holds a doc-IR, since one never goes in --store")
	c.Flags().StringVar(&f.s3Endpoint, "s3-endpoint", "", "the S3 API an s3:// folder reads, for an S3-compatible store such as MinIO. Empty is AWS")
	c.Flags().StringVar(&f.gcsEndpoint, "gcs-endpoint", "", "the Cloud Storage API a gs:// folder reads. Empty is Google's")
	c.Flags().StringVar(&f.azblobEndpoint, "azblob-endpoint", "", "the Blob service an azblob:// folder reads, with {account} for the storage account")
}

func (f *corpusFlags) opts() []storeurl.Option {
	return []storeurl.Option{storeurl.WithEndpoints(f.s3Endpoint, f.gcsEndpoint), storeurl.WithAzBlobEndpoint(f.azblobEndpoint)}
}

// openStoreCorpus opens the corpus --store holds, with its doc-IR in --answers-store when f names
// one. close releases both.
func openStoreCorpus(ctx context.Context, f corpusFlags) (*corpusdb.Corpus, func() error, error) {
	if f.store == "" {
		return nil, nil, fmt.Errorf("--store is required")
	}
	st, _, err := storeurl.Open(f.store, "")
	if err != nil {
		return nil, nil, err
	}
	c, err := corpusdb.Open(ctx, st.Sub(corpusdb.Kind))
	if err != nil {
		_ = st.Close()
		return nil, nil, err
	}
	if f.answers == "" {
		return c, st.Close, nil
	}
	parts, closeParts, err := storeurl.OpenParts(ctx, f.answers, f.opts()...)
	if err != nil {
		_ = st.Close()
		return nil, nil, err
	}
	c.WithParts(parts, service.BlobRefsIn(storeurl.ServiceRecords{Store: st.Sub(service.BlobRefsKind)}))
	return c, func() error { return errors.Join(closeParts(), st.Close()) }, nil
}

func corpusImportCmd() *cobra.Command {
	var f corpusFlags
	c := &cobra.Command{
		Use:   "import <folder>",
		Short: "Load a corpus folder into --store",
		Long: `Load a corpus folder, the layout agnids serve --corpus keeps, into --store: its published
specs, its drafts, its listing (index.yaml) and what the workbench derived. The folder must load
whole, and its index must match its specs, so run agnids index over it first after a hand edit.
The store must hold no corpus yet. The folder may be a bucket prefix.

  agnids corpus import params/ --store sqlite:///srv/agni.db
  agnids corpus import s3://agni/datasheets --store postgres://agni@db/agni`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			src, err := openCorpusURL(ctx, args[0], true, f.opts()...)
			if err != nil {
				return err
			}
			fsys, err := src.FS(ctx)
			if err != nil {
				return err
			}
			c, closeStore, err := openStoreCorpus(ctx, f)
			if err != nil {
				return err
			}
			defer closeStore()
			if err := c.Import(ctx, fsys); err != nil {
				return fmt.Errorf("%s: %w", args[0], err)
			}
			specs, gen, err := c.List(ctx)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "imported %s: %d specs, generation %d\n", args[0], len(specs), gen)
			return nil
		},
	}
	f.add(c)
	return c
}

func corpusExportCmd() *cobra.Command {
	var f corpusFlags
	c := &cobra.Command{
		Use:   "export <folder>",
		Short: "Write the corpus --store holds out as a corpus folder",
		Long: `Write the corpus in --store as a corpus folder, the layout agnids corpus import reads, so a
team can keep it in git, review it in a PR or check it in CI. The folder must be empty or absent.
It may be a bucket prefix.

  agnids corpus export params/ --store sqlite:///srv/agni.db`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			dst, err := openCorpusURL(ctx, args[0], false, f.opts()...)
			if err != nil {
				return err
			}
			fsys, err := dst.FS(ctx)
			if err != nil {
				return err
			}
			es, err := fs.ReadDir(fsys, ".")
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			for _, e := range es {
				// The folder driver keeps its write locks in a dot folder.
				if !strings.HasPrefix(e.Name(), ".") {
					return fmt.Errorf("%s is not empty; export writes a whole corpus, so name an empty folder", args[0])
				}
			}
			c, closeStore, err := openStoreCorpus(ctx, f)
			if err != nil {
				return err
			}
			defer closeStore()
			files := 0
			if err := c.Export(ctx, func(p string, data []byte) error {
				files++
				_, err := dst.Put(ctx, p, data, mounts.AnyVersion)
				return err
			}); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "exported %d files to %s\n", files, args[0])
			return nil
		},
	}
	f.add(c)
	return c
}

// importOnce loads the corpus at folder into kept when kept holds none yet (agni issue 2537). A folder
// holding nothing, such as a bucket prefix nobody wrote, loads nothing, so a later start can still
// import it.
func importOnce(ctx context.Context, kept *corpusdb.Corpus, folder string, notes io.Writer, opts ...storeurl.Option) error {
	empty, err := kept.Empty(ctx)
	if err != nil || !empty {
		return err
	}
	src, err := openCorpusURL(ctx, folder, false, opts...)
	if err != nil {
		return err
	}
	fsys, err := src.FS(ctx)
	if err != nil {
		return err
	}
	es, err := fs.ReadDir(fsys, ".")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if !slices.ContainsFunc(es, func(e fs.DirEntry) bool { return !strings.HasPrefix(e.Name(), ".") }) {
		return nil
	}
	if err := kept.Import(ctx, fsys); err != nil {
		return err
	}
	specs, gen, err := kept.List(ctx)
	if err != nil {
		return err
	}
	fmt.Fprintf(notes, "note: imported the corpus at %s into --store: %d specs, generation %d\n", folder, len(specs), gen)
	return nil
}

func corpusDeleteCmd() *cobra.Command {
	var store string
	c := &cobra.Command{
		Use:   "delete",
		Short: "Delete the corpus --store holds",
		Long: `Delete every record of the corpus in --store: its specs, drafts, listing and derived files, and
the references that keep its doc-IR parts, so agni serve's sweep collects them. Pushed datasheets and
their pages stay. Export it first to keep a copy.

  agnids corpus delete --store postgres://agni@db/agni`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if store == "" {
				return fmt.Errorf("--store is required")
			}
			st, _, err := storeurl.Open(store, "")
			if err != nil {
				return err
			}
			defer st.Close()
			if err := st.Records.DeleteDir(cmd.Context(), corpusdb.Kind); err != nil {
				return err
			}
			// The doc-IR parts' references go too, so agni serve's sweep collects the parts.
			if err := st.Records.DeleteDir(cmd.Context(), service.BlobRefsKind+"/"+corpusdb.Kind); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "deleted the corpus in --store")
			return nil
		},
	}
	c.Flags().StringVar(&store, "store", "", "agni serve's --store, which holds the corpus (required)")
	return c
}
