# mountset

This file covers how agni serves mounts: the folder, GitHub, bucket and SharePoint mounts goapplib's
registry holds, and the host paths the engine reads through.

- **A GitHub commit past the cap is a lazy mount** (agni 1877). goapplib's `WithLazyPastLimits` lists
  the tree and downloads nothing, and `Lazy(m)` reports it (a snapshot with no manifest). A commit
  under the cap is snapshotted whole, as before.
- **A runtime bucket or drive mount is a snapshot.** `CreateMount` pins each file at the version it
  had then, so a blob added later is not in `FS`, `ProposeDesigns` or `AddDesigns`' reads. Code that
  must see the source as it is now goes through `Table.Readers` (`Resolve`, `List`, `Fetch`), as
  linked artifacts and `IngestMount` do (agni 2268). A `--mount` folder reads the disk live, so a
  test over one cannot catch this.
- **Read a mount's files through `Table.FS(m)`, never `os.DirFS(Root(m))`.** `Root` is "" for a lazy
  mount, since its view holds only what was read. `FS` lists from the tree and fetches one file on
  open. Discovery (`liveTrees`) and the config resolver go through it.
- **`Resolve` fetches before it answers on a lazy mount.** A file comes with the folder it sits in,
  since a KiCad schematic opens its sheets off disk, or alone when that folder passes the cap. A
  folder past the cap is `ErrResourceExhausted`, and `Err` names `--mount-max-bytes`.
- **Don't build a lazy mount's whole view.** `HostPath` on its root fetches the repo the mount was made
  lazy to avoid, so `CreateMount` and startup skip it.
- **agni serve reads designs through `Table.Served`** (agni 864). Each mount is an `fs.FS` that reads
  as `Resolve` does: a folder opens as an `os.Root`, so a link out of it is refused, a path runs
  into an archive, and a lazy mount fetches a file's folder first. A mount keeps one `fs.FS` per
  version, so an archive's index survives between reads.
- **A stamp of an archive member is its archive's stamp** (agni 2724). `Workspace.Stamp` answers a
  member's size and its archive file's modification time, and `formats.Touched` records the archive
  through `archivefs.Beneath`. Stat a member through the served `fs.FS` only when no stamp will do,
  since each stat walks into the archive and opens the mount's folder.
- **agnids sees only what agni serve fetched** from a lazy mount, since it opens the uploads
  read-only (#1880).
- **`Table.CanRead` is the one place a grant is checked** (agni 1889, 1896). It hands goapplib the
  caller's subject and `Caller.Claims`. The claims are `oidc:group:` and `github:org:` values that
  sign-in wrote into the token's scopes, and `authgate.Claims` drops any other scope. agnids passes
  grants only with `--connections-key`, since it builds no connections service without one.
- **An import reads through a mount over the importer's own connection** (agni 2036). `ImportMount`
  sets `ConnectionOwner`, so only they can open it. `List` and `Find` leave it out, and the import
  deletes it once it has read the commit. A server with `--auth` off keeps connections under
  `AnonymousOwner`. `CreateMount` still refuses a person's connection, since a runtime mount is
  everyone's (agni 1778). The service's guard skips an imported artifact, so everyone reads it.
- **A write grant is checked in `mayWrite` alone** (agni 1910). It asks a connections service built
  from the `--grant-write` grants alone, so a caller no grant names is refused, and no subject means no write.
  A bucket mount with no connection writes as the server, as `--uploads` signs. `WriteFiles` checks
  every file's `IfMatch`/`IfAbsent` before it writes any, so a stale publish writes nothing (agni 2006).
- **A blob event moves a design only with `Default: true`** on its change, since a bucket has no
  ref. The Azure tests skip unless `AZURITE_BLOB_URL` is set. `hack/test_stores.sh` starts Azurite,
  and the bearer path needs https, so goapplib tests it with a TLS fake.
