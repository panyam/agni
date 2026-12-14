// TODO: rename this module to your own path, e.g. github.com/yourorg/agni-overlay.
module github.com/panyam/agni/examples/extension-template

go 1.27.5

// TODO: pin a published engine version once you copy this module OUT of the agni repo,
// e.g. require github.com/panyam/agni v1.2.3
require github.com/panyam/agni v0.0.0

require (
	cloud.google.com/go/compute/metadata v0.10.0 // indirect
	connectrpc.com/connect v1.21.1 // indirect
	github.com/alecthomas/participle/v2 v2.1.4 // indirect
	github.com/andybalholm/brotli v1.2.7 // indirect
	github.com/bodgit/plumbing v1.3.0 // indirect
	github.com/bodgit/sevenzip v1.6.5 // indirect
	github.com/bodgit/windows v1.0.1 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/fernet/fernet-go v0.0.0-20240119011108-303da6aec611 // indirect
	github.com/golang-jwt/jwt/v5 v5.3.1 // indirect
	github.com/hashicorp/golang-lru/v2 v2.0.7 // indirect
	github.com/jaqx0r/filterexpression v0.0.3 // indirect
	github.com/klauspost/compress v1.20.2 // indirect
	github.com/panyam/goapplib v0.8.35 // indirect
	github.com/panyam/goapplib/storage v0.8.35 // indirect
	github.com/panyam/gocurrent v0.1.5 // indirect
	github.com/panyam/goutils v0.1.17 // indirect
	github.com/panyam/jaala v0.1.115 // indirect
	github.com/panyam/oneauth v0.4.1 // indirect
	github.com/panyam/protokit v0.4.1 // indirect
	github.com/pierrec/lz4/v4 v4.1.28 // indirect
	github.com/spf13/afero v1.15.0 // indirect
	github.com/stangelandcl/ppmd v0.1.1 // indirect
	github.com/ulikunitz/xz v0.5.15 // indirect
	go.opentelemetry.io/otel v1.48.0 // indirect
	go.opentelemetry.io/otel/trace v1.48.0 // indirect
	go4.org v0.0.0-20260112195520-a5071408f32f // indirect
	golang.org/x/crypto v0.60.0 // indirect
	golang.org/x/oauth2 v0.38.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

// TODO: DELETE this replace when you host the overlay outside the agni repo. It only exists so
// the in-repo template builds against the engine working tree (no release tag needed here).
replace github.com/panyam/agni => ../..
