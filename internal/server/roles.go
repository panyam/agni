package server

import (
	"net/http"
	"slices"

	"connectrpc.com/connect"

	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// WriteProcedures are the rpcs that change the store's designs, packs, mounts, connections, projects
// and snapshots, or write into a mount's source, and the blob uploads a write reads (agni issue
// 2331). Reports and reviews stay with the serve role: they store a check's answer and change no
// design. A deployment that runs agni serve's ingest and serve roles
// apart routes them to ingest, and a serve replica refuses them. The chart's ingress routes them by
// these paths, which deploy/helm_test.go holds it to.
var WriteProcedures = []string{
	webapiconnect.DesignServiceCreateDesignProcedure,
	webapiconnect.DesignServiceUpdateDesignProcedure,
	webapiconnect.DesignServiceDeleteDesignProcedure,
	webapiconnect.DesignServiceUpdateArtifactProcedure,
	webapiconnect.DesignServiceBatchUpdateArtifactsProcedure,
	webapiconnect.DesignServiceImportDesignFilesProcedure,
	webapiconnect.DesignServiceAddDesignsProcedure,
	webapiconnect.DesignServiceDeleteArtifactProcedure,
	webapiconnect.DesignServiceLinkArtifactProcedure,
	webapiconnect.DesignServiceUnlinkArtifactProcedure,
	webapiconnect.DesignServiceSyncDesignProcedure,
	webapiconnect.DesignServiceImportDesignProcedure,
	webapiconnect.PackServiceCreatePackProcedure,
	webapiconnect.PackServiceUpdatePackProcedure,
	webapiconnect.PackServiceDeletePackProcedure,
	webapiconnect.PackServiceImportPackFilesProcedure,
	webapiconnect.PackServiceLinkPackProcedure,
	webapiconnect.PackServiceUnlinkPackProcedure,
	webapiconnect.PackServiceSyncPackProcedure,
	webapiconnect.WorkspaceServiceCreateMountProcedure,
	webapiconnect.WorkspaceServiceDeleteMountProcedure,
	webapiconnect.WorkspaceServiceCreateMountWebhookProcedure,
	webapiconnect.WorkspaceServiceWriteMountFilesProcedure,
	webapiconnect.ConnectionServiceCreateConnectionProcedure,
	webapiconnect.ConnectionServiceDeleteConnectionProcedure,
	webapiconnect.ConnectionServiceRotateConnectionProcedure,
	webapiconnect.ProjectServiceCreateProjectProcedure,
	webapiconnect.ProjectServiceUpdateProjectProcedure,
	webapiconnect.ProjectServiceDeleteProjectProcedure,
	webapiconnect.SnapshotServiceUploadBlobsProcedure,
	webapiconnect.SnapshotServiceUpdateSnapshotProcedure,
	webapiconnect.SnapshotServiceDeleteSnapshotProcedure,
}

// HookPaths are where the sources a server follows tell it they changed: GitHub's push webhooks,
// Microsoft Graph's notifications and Event Grid's (agni issues 1726, 2268). They start syncs, so
// they reach the ingest role too.
var HookPaths = []string{"/hooks/github", "/hooks/msgraph", "/hooks/azure"}

// IngestOnlyFlags are agni serve's flags that start writes: following sources, ingesting,
// bootstrapping and the webhooks' secrets. --role serve refuses them typed on the command line, and
// skips them in its --config, so one serve.yaml starts every role (agni issues 2331 and 2374). The
// chart's tests read the same list.
var IngestOnlyFlags = []string{"ingest-mount", "poll", "bootstrap", "github-webhook-secret", "msgraph-client-state", "azure-event-secret"}

// ServeOnly refuses every write in WriteProcedures with FAILED_PRECONDITION, through Connect's own
// error writer so every protocol reads it, and passes everything else to next. A replica run as
// --role serve sits behind it: a write it took would start preparation it never runs.
func ServeOnly(next http.Handler) http.Handler {
	errs := connect.NewErrorWriter()
	refused := connect.NewError(connect.CodeFailedPrecondition, errServeOnly)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if slices.Contains(WriteProcedures, r.URL.Path) && errs.IsSupported(r) {
			_ = errs.Write(w, r, refused)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type serveOnlyError struct{}

func (serveOnlyError) Error() string {
	return "this agni serve runs --role serve and takes no writes; send them to the ingest role"
}

var errServeOnly = serveOnlyError{}
