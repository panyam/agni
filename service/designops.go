package service

import (
	"context"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// WithOperationOf has the writes that start a design's preparation name its operation in their
// answer, through of, which is Preparer.OperationOf on a host that prepares (agni issue 2318). It
// returns s.
func (s *DesignService) WithOperationOf(of func(design string) string) *DesignService {
	s.opOf = of
	return s
}

// operationOf is the operation a write to design just joined, or "".
func (s *DesignService) operationOf(design string) string {
	if s.opOf == nil {
		return ""
	}
	return s.opOf(design)
}

// BatchUpdateArtifacts applies several UpdateArtifact requests to one design in one write, and names
// the preparation it started.
func (s *DesignService) BatchUpdateArtifacts(ctx context.Context, req *webapi.BatchUpdateArtifactsRequest) (*webapi.BatchUpdateArtifactsResponse, error) {
	resp, err := s.batchUpdateArtifacts(ctx, req)
	if err == nil {
		resp.Operation = s.operationOf(req.GetParent())
	}
	return resp, err
}

// ImportDesignFiles groups a folder's files into artifacts and writes them, and names the
// preparation it started.
func (s *DesignService) ImportDesignFiles(ctx context.Context, req *webapi.ImportDesignFilesRequest) (*webapi.ImportDesignFilesResponse, error) {
	resp, err := s.importDesignFiles(ctx, req)
	if err == nil {
		resp.Operation = s.operationOf(req.GetParent())
	}
	return resp, err
}

// ImportDesign copies one commit of a repo into a stored design, and names the preparation it
// started.
func (s *DesignService) ImportDesign(ctx context.Context, req *webapi.ImportDesignRequest) (*webapi.ImportDesignResponse, error) {
	resp, err := s.importDesign(ctx, req)
	if err == nil {
		resp.Operation = s.operationOf(resp.GetDesign().GetName())
	}
	return resp, err
}

// SyncDesign brings a design's followed artifacts to their sources' versions, and names the
// preparation it started, if it changed anything.
func (s *DesignService) SyncDesign(ctx context.Context, req *webapi.SyncDesignRequest) (*webapi.SyncDesignResponse, error) {
	resp, err := s.syncDesign(ctx, req)
	if err == nil {
		resp.Operation = s.operationOf(req.GetName())
	}
	return resp, err
}
