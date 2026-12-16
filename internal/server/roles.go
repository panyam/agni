package server

import (
	"net/http"
	"net/http/httputil"
	"net/url"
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
	webapiconnect.DesignServiceFreezeDesignProcedure,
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
	webapiconnect.LibraryServiceCreateLibraryProcedure,
	webapiconnect.LibraryServiceUpdateLibraryProcedure,
	webapiconnect.LibraryServiceDeleteLibraryProcedure,
	webapiconnect.LibraryServiceImportLibraryFilesProcedure,
	webapiconnect.LibraryServiceLinkLibraryProcedure,
	webapiconnect.LibraryServiceUnlinkLibraryProcedure,
	webapiconnect.LibraryServiceSyncLibraryProcedure,
	webapiconnect.RuleSetServiceCreateRuleSetProcedure,
	webapiconnect.RuleSetServiceUpdateRuleSetProcedure,
	webapiconnect.RuleSetServiceDeleteRuleSetProcedure,
	webapiconnect.RuleSetServiceImportRuleSetFilesProcedure,
	webapiconnect.RuleSetServiceLinkRuleSetProcedure,
	webapiconnect.RuleSetServiceUnlinkRuleSetProcedure,
	webapiconnect.RuleSetServiceSyncRuleSetProcedure,
	webapiconnect.PackDraftServiceCreatePackDraftProcedure,
	webapiconnect.PackDraftServiceUpdatePackDraftProcedure,
	webapiconnect.PackDraftServiceDeletePackDraftProcedure,
	webapiconnect.PackDraftServiceTryPackDraftProcedure,
	webapiconnect.PackDraftServiceCommitPackDraftProcedure,
	webapiconnect.LexiconServiceCreateLexiconProcedure,
	webapiconnect.LexiconServiceUpdateLexiconProcedure,
	webapiconnect.LexiconServiceDeleteLexiconProcedure,
	webapiconnect.LexiconServiceCreateLexiconAssignmentProcedure,
	webapiconnect.LexiconServiceUpdateLexiconAssignmentProcedure,
	webapiconnect.LexiconServiceDeleteLexiconAssignmentProcedure,
	webapiconnect.LexiconServiceBatchUpdateLexiconAssignmentsProcedure,
	webapiconnect.LexiconServiceCreateLexiconKeyProcedure,
	webapiconnect.LexiconServiceUpdateLexiconKeyProcedure,
	webapiconnect.LexiconServiceDeleteLexiconKeyProcedure,
	webapiconnect.LexiconServiceBatchUpdateLexiconKeysProcedure,
	webapiconnect.BomMappingServiceCreateBomMappingProcedure,
	webapiconnect.BomMappingServiceUpdateBomMappingProcedure,
	webapiconnect.BomMappingServiceDeleteBomMappingProcedure,
	webapiconnect.PartListServiceCreatePartListProcedure,
	webapiconnect.PartListServiceDeletePartListProcedure,
	webapiconnect.PartListServiceCreateApprovedPartProcedure,
	webapiconnect.PartListServiceUpdateApprovedPartProcedure,
	webapiconnect.PartListServiceDeleteApprovedPartProcedure,
	webapiconnect.PartListServiceBatchUpdateApprovedPartsProcedure,
	webapiconnect.SymbolPackServiceCreateSymbolPackProcedure,
	webapiconnect.SymbolPackServiceUpdateSymbolPackProcedure,
	webapiconnect.SymbolPackServiceDeleteSymbolPackProcedure,
	webapiconnect.SymbolPackServiceImportSymbolPackFilesProcedure,
	webapiconnect.SymbolPackServiceCreateSymbolProcedure,
	webapiconnect.SymbolPackServiceUpdateSymbolProcedure,
	webapiconnect.SymbolPackServiceDeleteSymbolProcedure,
	webapiconnect.SymbolPackServiceBatchUpdateSymbolsProcedure,
	webapiconnect.ModuleServiceCreateModuleProcedure,
	webapiconnect.ModuleServiceUpdateModuleProcedure,
	webapiconnect.ModuleServiceDeleteModuleProcedure,
	webapiconnect.RuleSetEdgeClassServiceCreateRuleSetEdgeClassProcedure,
	webapiconnect.RuleSetEdgeClassServiceUpdateRuleSetEdgeClassProcedure,
	webapiconnect.RuleSetEdgeClassServiceDeleteRuleSetEdgeClassProcedure,
	webapiconnect.RuleSetEdgeClassServiceBatchUpdateRuleSetEdgeClassesProcedure,
	webapiconnect.RuleSetGroupKindServiceCreateRuleSetGroupKindProcedure,
	webapiconnect.RuleSetGroupKindServiceUpdateRuleSetGroupKindProcedure,
	webapiconnect.RuleSetGroupKindServiceDeleteRuleSetGroupKindProcedure,
	webapiconnect.RuleSetGroupKindServiceBatchUpdateRuleSetGroupKindsProcedure,
	webapiconnect.RuleSetAssertServiceCreateRuleSetAssertProcedure,
	webapiconnect.RuleSetAssertServiceUpdateRuleSetAssertProcedure,
	webapiconnect.RuleSetAssertServiceDeleteRuleSetAssertProcedure,
	webapiconnect.RuleSetAssertServiceBatchUpdateRuleSetAssertsProcedure,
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
	webapiconnect.ProjectServiceCreateSeriesProcedure,
	webapiconnect.ProjectServiceUpdateSeriesProcedure,
	webapiconnect.ProjectServiceDeleteSeriesProcedure,
	webapiconnect.SnapshotServiceUploadBlobsProcedure,
	webapiconnect.SnapshotServiceUpdateSnapshotProcedure,
	webapiconnect.SnapshotServiceDeleteSnapshotProcedure,
	// PrepareSnapshot makes parts, which a serve replica never does (agni issue 2628).
	webapiconnect.SnapshotServicePrepareSnapshotProcedure,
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

// ServeOnly sits in front of a replica run as --role serve, which takes no writes: a write it took
// would start preparation it never runs. With ingest nil it refuses every write in WriteProcedures
// with FAILED_PRECONDITION, through Connect's own error writer so every protocol reads it. With
// ingest set (--ingest-url, agni issue 2372) it passes each write and each webhook in HookPaths on
// to that URL instead, streaming the body both ways, so a route that sends every path to the serve
// replicas still lands writes on ingest. Everything else goes to next.
func ServeOnly(next http.Handler, ingest *url.URL) http.Handler {
	errs := connect.NewErrorWriter()
	refused := connect.NewError(connect.CodeFailedPrecondition, errServeOnly)
	var proxy http.Handler
	if ingest != nil {
		proxy = ingestProxy(ingest)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		write := slices.Contains(WriteProcedures, r.URL.Path)
		switch {
		case proxy != nil && (write || slices.Contains(HookPaths, r.URL.Path)):
			proxy.ServeHTTP(w, r)
		case write && errs.IsSupported(r):
			_ = errs.Write(w, r, refused)
		default:
			next.ServeHTTP(w, r)
		}
	})
}

// ingestProxy passes a request on to ingest as it came, with its headers, cookies and body, and sets
// X-Forwarded-For, X-Forwarded-Host and X-Forwarded-Proto, so the ingest role checks the caller as
// it would have had the request reached it directly. FlushInterval -1 streams the answer back as it
// comes, and the request body streams through without being held, so an upload costs the serve
// replica no memory. It sets no timeout of its own, so a write that waits on its preparation waits as
// long as ingest lets it.
func ingestProxy(ingest *url.URL) http.Handler {
	return &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(ingest)
			pr.Out.Host = pr.In.Host
			pr.SetXForwarded()
		},
		FlushInterval: -1,
	}
}

type serveOnlyError struct{}

func (serveOnlyError) Error() string {
	return "this agni serve runs --role serve and takes no writes; send them to the ingest role"
}

var errServeOnly = serveOnlyError{}
