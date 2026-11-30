# internal/archivefs

Archives read as folders, for the host filesystem and any `fs.FS`. `docsite/content/guide/running-the-server.md`'s "Kept reads" says what a server keeps.

- **A kept archive never holds its file open** (agni 1972). `reopener` opens it while the archive is indexed, a member is open, or a tar or 7z decodes, and closes it after the last reader. Windows can't delete or replace an open file, and the `windows` CI job fails on any test whose `t.TempDir()` still holds one.
- **A member read must be closed.** An unclosed member keeps the archive's file open.
- **A nested archive is kept only while its outer one is.** `expanded.archive` compares the parent it was opened from, skipped at the top level, since a base such as `fstest.MapFS` can't be compared with `==`.
- **A tar or a solid 7z decodes whole on its first member read**, into the decoded tier (`tar.go`), which lets go a minute after the last read.
