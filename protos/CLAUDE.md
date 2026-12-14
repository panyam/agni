# protos

This file covers the proto toolchain and how to regenerate code after a proto change.

- The toolchain is Go 1.27.5 and `buf` 1.61.
- **Both protoc plugins are pinned as `tool` directives in `go.mod` and invoked via `go tool`.** Their versions are data, so only `buf` itself has to be on your PATH.
- **After ANY proto change run `make proto` (Go), `make proto-web` (the TypeScript client, which the viewer imports, and the datasheets workbench), `make proto-py` (Python), `make proto-java` (Java) AND `make proto-rust` (Rust).** `make proto-check` fails the gate if any of them is stale. The C++ client generates at build time and has nothing to regenerate.
- **A new webapi service joins two hand-kept lists**: `clients/python/src/agni/services.py` (`test_every_webapi_service_is_in_the_table` fails without it) and the TS `Client` in `clients/ts/src/client.ts`. **A new rpc that changes something** goes in `server.WriteProcedures` (`internal/server/roles.go`) and the chart's `agni.ingestPaths`, or in `servedWrites` when the serve role keeps it. `TestEveryWriteRPCHasARole` and `TestTheChartSplitsIngestFromServeWhenAsked` fail otherwise (agni 2331).
- **A message only the server keeps, which no RPC carries, goes in `protos/agni/v1/store`** (Go package `storepb`, agni 2451). Every client generator skips that folder through `CLIENT_PROTO_SKIP` in the Makefile and the TS and datasheet web `gen` scripts, so the clients never carry it.
- **A service is its own Connect handler** (agni 2448). `protoc-gen-connect-go` runs with `simple=true`, so a new rpc needs only its service method, with the proto's request and response types. An rpc that answers `google.protobuf.Empty` returns `*emptypb.Empty`. A Go client call takes the message and returns the message, with no `connect.NewRequest` or `.Msg`, and headers go through `connect.NewClientContext`. A Connect server codes a service's errors with `connectcode.Interceptor` and its own table, passed as the handler's last option.
- **`geom` has lean structs** (agni 2314). `buf.gen.lean.yaml` writes `gen/go/agni/v1/geom/lean`, plain Go structs that hold `Point` and `BBox` by value, and `leanpb` to convert. A value field at (0,0) is not written, so a new `Point` or `BBox` field where unset means something else gets `[(protokit.core.v1.field) = {nullable: true}]`, as `TrackSegment.mid` has. `protos/protokit/` copies protokit's options proto, and `TestProtokitOptionsMatchThePinnedModule` keeps it equal to the version `go.mod` pins.
- `make proto` and `make proto-check` set `GOTOOLCHAIN` to the Go version in `go.mod` for their Go generation. `protoc-gen-go` formats comments with the Go running it, so a newer Go rewrites comments in untouched generated files (agni 994). A `buf generate` typed by hand gets no such pin.
- The Python half uses buf's REMOTE plugins pinned by version, so it needs network. `pyproject.toml`'s `protobuf>=` floor moves with the plugin version.
- The Rust half (`clients/rust/buf.gen.rust.yaml`) uses REMOTE plugins, and `clients/rust/Cargo.toml` pins prost, tonic and pbjson to the versions they write for.
- The Java half (`clients/java/buf.gen.java.yaml`) uses REMOTE plugins too. `clients/java/build.gradle.kts` pins protobuf-java and grpc-java to the plugins' versions, so move them together.
- **The protos are TWO buf modules in one workspace**, declared in the root `buf.yaml`. One is the engine's `protos/`. The other is the datasheet producer's `datasheet/protos/` (`doc`, `derive`, `candidate`, `dsapi`).
- The datasheet module generates into `datasheet/gen/go` and imports `param.proto` and `workspace.proto` through the workspace. `make proto` runs both modules.
- The datasheet half is generated from the repo ROOT. Its `go tool` plugins resolve against the go.mod of the directory buf runs in, and only the root go.mod pins them.
- The TS step reads the whole workspace, and the workbench still builds from `web/`. The Python client reads `protos/` alone, since it is the engine's client.
- **A `Deprecated:` paragraph in a proto comment reaches the generated Go**, and the gate's
  staticcheck flags every caller (SA1019). A caller that must keep calling until the removal trigger,
  such as a parity test, takes `//lint:ignore SA1019 <reason>`. `architecture/web-services.md` has
  the policy (agni 2420).
- **Removing a field before agni has public clients** skips the deprecation release. Scope a `breaking.ignore_only` in the root `buf.yaml` to the rule IDs and the one file, reserve the number and name, and take the ignore out at the next release tag. `proto-check` passes `--exclude-imports`, or the datasheet module re-checks the engine's imported protos where the ignore does not reach. `docsite/content/build/compatibility.md` has the rule (agni 1660).
