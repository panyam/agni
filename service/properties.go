package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"google.golang.org/protobuf/proto"
)

// PropertyService answers what a snapshot's entities are claimed to be, and why (agni issue 2420).
// Like LexiconService it is built from the CheckService of the same host, since comparing two reads
// runs that service's catalog over the same loader, corpus and projects.
type PropertyService struct {
	webapiconnect.UnimplementedPropertyServiceHandler
	checks *CheckService
}

// NewPropertyService returns the property questions over checks' loader, catalog and projects.
func NewPropertyService(checks *CheckService) *PropertyService {
	return &PropertyService{checks: checks}
}

// claimModel reads a snapshot's model as a rule reads it, so a claim backed by a datasheet shows that
// evidence. No claim reads the copper, so the board is not read.
func (s *PropertyService) claimModel(ctx context.Context, name string) (Snap, check.Model, error) {
	ctx, snap, err := s.checks.projects.Snapshot(ctx, name)
	if err != nil {
		return Snap{}, nil, err
	}
	b, err := buildModelEntry(ctx, LoaderOr(snap, s.checks.loader), snap.Netlist, snap.Board, snap.Overlay, s.checks.specs, SkipBoard, nil)
	if err != nil {
		return Snap{}, nil, err
	}
	return snap, b.model, nil
}

// ExplainEntity returns one entity's claims with their layers, and the agreement between its claims
// of different kinds. A net also gets its roles.
func (s *PropertyService) ExplainEntity(ctx context.Context, req *webapi.ExplainEntityRequest) (*webapi.ExplainEntityResponse, error) {
	sub := req.GetSubject()
	if sub.GetRef() == "" {
		return nil, fmt.Errorf("%w: ExplainEntity needs a subject with a ref", ErrInvalidArgument)
	}
	switch sub.GetKind() {
	case "net", "pin", "component":
	default:
		return nil, fmt.Errorf("%w: ExplainEntity explains a net, a pin or a component, not %q", ErrInvalidArgument, sub.GetKind())
	}
	if sub.GetKind() == "pin" && sub.GetPin() == "" {
		return nil, fmt.Errorf("%w: a pin subject needs its pin", ErrInvalidArgument)
	}
	snap, m, err := s.claimModel(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	layers := newLayerReader(snap)
	resp := &webapi.ExplainEntityResponse{}
	var props []*ir.Property
	switch sub.GetKind() {
	case "net":
		n, err := findNet(m.Nets(), sub.GetRef())
		if err != nil {
			return nil, err
		}
		resp.Subject = &checkspb.Subject{Kind: "net", Ref: n.GetName(), NetId: n.GetId()}
		for _, r := range n.GetRoles() {
			resp.Roles = append(resp.Roles, proto.Clone(r).(*ir.NetRole))
		}
		props = m.NetClaims(n)
	case "component":
		c, err := findComponent(m, sub.GetRef())
		if err != nil {
			return nil, err
		}
		resp.Subject = &checkspb.Subject{Kind: "component", Ref: c.GetRefDes()}
		props = c.GetProperties()
	case "pin":
		c, err := findComponent(m, sub.GetRef())
		if err != nil {
			return nil, err
		}
		des, err := findPin(m, c.GetRefDes(), sub.GetPin())
		if err != nil {
			return nil, err
		}
		resp.Subject = &checkspb.Subject{Kind: "pin", Ref: c.GetRefDes(), Pin: des}
		props = pinClaims(c, des)
	}
	resp.Claims = layers.claims(props)
	resp.Agreements = agreements(props)
	return resp, nil
}

// findComponent resolves a ref_des. A ref_des the design lacks is NOT_FOUND.
func findComponent(m check.Model, ref string) (*ir.Component, error) {
	for _, c := range m.Components() {
		if c.GetRefDes() == ref {
			return c, nil
		}
	}
	for _, c := range m.Components() {
		if strings.EqualFold(c.GetRefDes(), ref) {
			return c, nil
		}
	}
	return nil, fmt.Errorf("%w: no component %q", ErrNotFound, ref)
}

// findPin resolves a pin by its designator or its datasheet name through check.LookupPin, as trace
// and the IO-map rules do. A spelling that names several pins is INVALID_ARGUMENT, with them.
func findPin(m check.Model, ref, spelled string) (string, error) {
	l := check.LookupPin(m, ref, spelled)
	switch l.Kind {
	case check.PinFound:
		return l.Designator, nil
	case check.PinAmbiguous:
		return "", fmt.Errorf("%w: %s pin %q names %d pins: %s", ErrInvalidArgument, ref, spelled, len(l.Candidates), strings.Join(l.Candidates, ", "))
	case check.PinNoPinList:
		return "", fmt.Errorf("%w: the read gave %s no pins", ErrNotFound, ref)
	}
	return "", fmt.Errorf("%w: %s has no pin %q", ErrNotFound, ref, spelled)
}

// pinClaims are a pin's claims as its component holds them.
func pinClaims(c *ir.Component, designator string) []*ir.Property {
	for _, pp := range c.GetPinProperties() {
		if pp.GetDesignator() == designator {
			return pp.GetProperties()
		}
	}
	return nil
}

// agreements compares each compared key among props, in classify.ComparedKeys order.
func agreements(props []*ir.Property) []*webapi.ClaimAgreement {
	var out []*webapi.ClaimAgreement
	for _, key := range classify.ComparedKeys {
		ag, ok := classify.Agree(props, key)
		if !ok {
			continue
		}
		a := &webapi.ClaimAgreement{Key: key, Agrees: ag.Agrees(), Kinds: int32(ag.Kinds)}
		for _, p := range ag.Claims {
			a.Producers = append(a.Producers, p.GetSource().GetProducer())
		}
		if !ag.Agrees() {
			a.First, a.Second = ag.A.GetSource().GetProducer(), ag.B.GetSource().GetProducer()
			a.Statement = classify.DescribeClaim(ag.A) + ", and " + classify.DescribeClaim(ag.B)
		}
		out = append(out, a)
	}
	return out
}

// layerReader names the layer of each claim of one snapshot. A claim's origin says builtin,
// conventions, intent, datasheet or a format. One convention wins for a read, so "conventions" means
// the tier that convention came from.
type layerReader struct {
	convention string
	tier       webapi.ClaimLayer
}

func newLayerReader(snap Snap) layerReader {
	conv, src := conventionOf(snap)
	return layerReader{convention: conv.GetName(), tier: conventionLayer(src)}
}

// conventionLayer maps the tier a convention came from onto a claim layer.
func conventionLayer(src webapi.LexiconSource) webapi.ClaimLayer {
	switch src {
	case webapi.LexiconSource_LEXICON_SOURCE_SERVER:
		return webapi.ClaimLayer_CLAIM_LAYER_SERVER
	case webapi.LexiconSource_LEXICON_SOURCE_LIBRARY:
		return webapi.ClaimLayer_CLAIM_LAYER_LIBRARY
	case webapi.LexiconSource_LEXICON_SOURCE_PROJECT:
		return webapi.ClaimLayer_CLAIM_LAYER_PROJECT
	case webapi.LexiconSource_LEXICON_SOURCE_DESIGN:
		return webapi.ClaimLayer_CLAIM_LAYER_DESIGN
	case webapi.LexiconSource_LEXICON_SOURCE_REQUEST:
		return webapi.ClaimLayer_CLAIM_LAYER_REQUEST
	}
	return webapi.ClaimLayer_CLAIM_LAYER_UNSPECIFIED
}

// layer names the layer that made p, and the layer's document where it has one.
func (l layerReader) layer(p *ir.Property) (webapi.ClaimLayer, string) {
	src := p.GetSource()
	if strings.HasPrefix(src.GetProducer(), "infer:") {
		return webapi.ClaimLayer_CLAIM_LAYER_INFERRED, ""
	}
	switch src.GetOrigin() {
	case classify.OriginBuiltin, "":
		return webapi.ClaimLayer_CLAIM_LAYER_BUILTIN, ""
	case classify.OriginConventions:
		return l.tier, l.convention
	case classify.OriginIntent:
		return webapi.ClaimLayer_CLAIM_LAYER_INTENT, ""
	case classify.OriginDatasheet:
		return webapi.ClaimLayer_CLAIM_LAYER_DATASHEET, strings.TrimPrefix(src.GetProducer(), "datasheet:")
	}
	return webapi.ClaimLayer_CLAIM_LAYER_FORMAT, src.GetOrigin()
}

func (l layerReader) claims(props []*ir.Property) []*webapi.Claim {
	out := make([]*webapi.Claim, 0, len(props))
	for _, p := range props {
		layer, name := l.layer(p)
		out = append(out, &webapi.Claim{Property: proto.Clone(p).(*ir.Property), Layer: layer, LayerName: name, Counts: classify.Counts(p)})
	}
	return out
}
