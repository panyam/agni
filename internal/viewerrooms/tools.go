package viewerrooms

import (
	"strings"
	"unicode"

	viewerpb "github.com/panyam/agni/gen/go/agni/v1/viewer"
	"github.com/panyam/mcpkit/experimental/ext/rooms"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// toolPrefix starts every page tool's name, so an agent can tell the viewer's tools from agni's
// analysis tools on the same server.
const toolPrefix = "viewer_"

// descriptions holds the tools/list text for each ViewerPageService method. Generated descriptors
// have no comments, so the text is written here. TestEveryPageMethodIsATool fails on a method
// without one.
var descriptions = map[string]string{
	"GetLocation": "Where an open viewer tab is now: its design, sheet, view and focused verdict, query or trace, and the sheet views open beside the canvas. Changes nothing.",
	"ApplyLocation": "Move an open viewer tab to a location, as following a link would. Pass url (a viewer link, such as the one an answer from check, trace or query carries) or location (only the fields to change). " +
		"Returns where the tab landed and whether a verdict it named was found.",
	"LocateVerdict": "Focus one verdict in an open viewer tab and draw its proof. id is the verdict id from check; rule and subjects let a tab that has not run that rule ask it.",
	"SelectFinding": "Focus one finding of the tab's last check run, as clicking its row does. subject is a net name or reference designator.",
	"LocateEntity":  "Highlight a net, component or pin in an open viewer tab, as clicking a query result does, and zoom to it. kind is net, component or pin; pin is set only for a pin. " +
		"With no sheet, a tab whose sheet doesn't draw it opens the first sheet that does, and the location returned names that sheet. One no sheet draws is an error.",
	"ShowSheet": "Open one sheet of the design in an open viewer tab. sheet is a sheet id, as GetLocation reports. " +
		"view names an open sheet view to show it in, as GetLocation lists them; empty shows it on the canvas.",
	"OpenSheetView": "Open a sheet view beside the canvas of an open viewer tab, showing one sheet, such as the board beside the schematic. " +
		"Returns the new view's id. A view follows what the reader selects, and a selection event names the view it was made in.",
	"ShowAnswer": "Show your answer to the reader of an open viewer tab, under the box they ask in. text is plain text, at most 2000 characters. " +
		"entities (kind net, component or pin) are at most 20 things the answer points at, which the reader clicks to highlight. Moves nothing.",
	"Propose": "Offer the reader of an open viewer tab a next step to accept or dismiss, such as adding a pull-up. action says the step in plain text. " +
		"Returns a proposal id at once. The reader's choice arrives later as the event page.proposal_answered, with proposal, choice (accepted or dismissed) and action, " +
		"through next_request or the room's events. Accepting does nothing by itself; act on the choice.",
	"CloseSheetView": "Close one sheet view of an open viewer tab. view is its id, as OpenSheetView returned it or GetLocation lists it. Returns closed false for an id that names no open view.",
}

// toolNote ends every page tool's description, saying how a call picks its tab.
const toolNote = " design names the design the tab shows, as mount/path, or as designs/{design} or designs/{design}@{rev} for one the server stores. A call goes to the tab named by page (list_pages lists them), " +
	"else the tab of that design the reader looked at last, among the tabs whose reader turned on \"let my agents drive this tab\"."

// ToolDecls returns the page tools for the bridge to declare. There is one per ViewerPageService
// method, named viewer_<method in snake_case>. Each takes the request message's fields and the
// design. A tool is read-only when its method is marked NO_SIDE_EFFECTS.
func ToolDecls() []rooms.PageToolDecl {
	sd := viewerpb.File_agni_v1_viewer_page_proto.Services().ByName("ViewerPageService")
	ms := sd.Methods()
	out := make([]rooms.PageToolDecl, 0, ms.Len())
	for i := range ms.Len() {
		m := ms.Get(i)
		name := string(m.Name())
		out = append(out, rooms.PageToolDecl{
			Name:        ToolName(name),
			Description: descriptions[name] + toolNote,
			InputSchema: ToolSchema(m.Input()),
			ReadOnly:    readOnly(m),
		})
	}
	return out
}

// EventProposalAnswered is the page event a tab emits when its reader accepts or dismisses a
// proposal that an agent made with viewer_propose. Its data is a ProposalAnswered.
const EventProposalAnswered = "page.proposal_answered"

// EventDecls returns the page events for the bridge to declare, beside the bridge's own room.ask and
// page.selection_changed. A tab declares the same, with its payload schema built by
// web/src/toolschema.ts, and the bridge refuses a declaration that differs.
func EventDecls() []rooms.PageEventDecl {
	return []rooms.PageEventDecl{{
		Name: EventProposalAnswered,
		Description: "The reader accepted or dismissed a proposal an agent made with viewer_propose. proposal is its id, " +
			"choice is accepted or dismissed, and action is what the proposal said.",
		PayloadSchema: MessageSchema((&viewerpb.ProposalAnswered{}).ProtoReflect().Descriptor()),
	}}
}

// ToolName is a method's tool: GetLocation is viewer_get_location.
func ToolName(method string) string {
	var b strings.Builder
	b.WriteString(toolPrefix)
	for i, r := range method {
		if unicode.IsUpper(r) {
			if i > 0 {
				b.WriteByte('_')
			}
			r = unicode.ToLower(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}

func readOnly(m protoreflect.MethodDescriptor) bool {
	o, _ := m.Options().(*descriptorpb.MethodOptions)
	return o.GetIdempotencyLevel() == descriptorpb.MethodOptions_NO_SIDE_EFFECTS
}

// ToolSchema returns a page tool's input schema. It is the request message's schema plus a required
// design field. The bridge maps design to the room, and the tab drops it before decoding the
// request.
func ToolSchema(md protoreflect.MessageDescriptor) map[string]any {
	s := MessageSchema(md)
	s["properties"].(map[string]any)["design"] = map[string]any{"type": "string"}
	s["required"] = []any{"design"}
	return s
}

// MessageSchema returns the JSON Schema of a message as protojson writes it. It follows the mapping
// that mcpkit#1609 sets out for protogen. Properties go under their JSON names, 64-bit integers are
// strings, bytes are base64, enums go by name, and the well-known types take their own JSON forms
// (wellKnown). Nothing is required, since proto3 has no required fields and these protos have no
// field_behavior. web/src/toolschema.ts does the same walk over protobuf-es descriptors, and both
// are held to testdata/viewer_tools.json.
func MessageSchema(md protoreflect.MessageDescriptor) map[string]any {
	return messageSchema(md, map[protoreflect.FullName]bool{})
}

func messageSchema(md protoreflect.MessageDescriptor, visiting map[protoreflect.FullName]bool) map[string]any {
	if s, ok := wellKnown[md.FullName()]; ok {
		return s()
	}
	if visiting[md.FullName()] {
		return map[string]any{"type": "object"}
	}
	visiting[md.FullName()] = true
	defer delete(visiting, md.FullName())
	props := map[string]any{}
	fs := md.Fields()
	for i := range fs.Len() {
		f := fs.Get(i)
		props[f.JSONName()] = fieldSchema(f, visiting)
	}
	return map[string]any{"type": "object", "properties": props}
}

func fieldSchema(f protoreflect.FieldDescriptor, visiting map[protoreflect.FullName]bool) map[string]any {
	switch {
	case f.IsMap():
		return map[string]any{"type": "object", "additionalProperties": valueSchema(f.MapValue(), visiting)}
	case f.IsList():
		return map[string]any{"type": "array", "items": valueSchema(f, visiting)}
	}
	return valueSchema(f, visiting)
}

// valueSchema returns the schema of one value of f, such as a list's element or a map's value.
func valueSchema(f protoreflect.FieldDescriptor, visiting map[protoreflect.FullName]bool) map[string]any {
	switch f.Kind() {
	case protoreflect.BoolKind:
		return map[string]any{"type": "boolean"}
	case protoreflect.StringKind:
		return map[string]any{"type": "string"}
	case protoreflect.BytesKind:
		return map[string]any{"type": "string", "contentEncoding": "base64"}
	case protoreflect.Int32Kind, protoreflect.Sint32Kind, protoreflect.Sfixed32Kind, protoreflect.Uint32Kind, protoreflect.Fixed32Kind:
		return map[string]any{"type": "integer"}
	case protoreflect.Int64Kind, protoreflect.Sint64Kind, protoreflect.Sfixed64Kind, protoreflect.Uint64Kind, protoreflect.Fixed64Kind:
		return map[string]any{"type": "string"}
	case protoreflect.FloatKind, protoreflect.DoubleKind:
		return map[string]any{"type": "number"}
	case protoreflect.EnumKind:
		vs := f.Enum().Values()
		names := make([]any, vs.Len())
		for i := range vs.Len() {
			names[i] = string(vs.Get(i).Name())
		}
		return map[string]any{"type": "string", "enum": names}
	case protoreflect.MessageKind, protoreflect.GroupKind:
		return messageSchema(f.Message(), visiting)
	}
	return map[string]any{}
}

// wellKnown lists the types that protojson writes in a JSON form of their own rather than as their
// fields. A wrapper is its bare value, Struct is any object, and a Timestamp is an RFC 3339 string.
var wellKnown = map[protoreflect.FullName]func() map[string]any{
	"google.protobuf.Timestamp":   func() map[string]any { return map[string]any{"type": "string", "format": "date-time"} },
	"google.protobuf.Duration":    func() map[string]any { return map[string]any{"type": "string"} },
	"google.protobuf.FieldMask":   func() map[string]any { return map[string]any{"type": "string"} },
	"google.protobuf.Struct":      func() map[string]any { return map[string]any{"type": "object"} },
	"google.protobuf.Value":       func() map[string]any { return map[string]any{} },
	"google.protobuf.ListValue":   func() map[string]any { return map[string]any{"type": "array"} },
	"google.protobuf.Any":         func() map[string]any { return map[string]any{"type": "object"} },
	"google.protobuf.BoolValue":   func() map[string]any { return map[string]any{"type": "boolean"} },
	"google.protobuf.StringValue": func() map[string]any { return map[string]any{"type": "string"} },
	"google.protobuf.BytesValue":  func() map[string]any { return map[string]any{"type": "string", "contentEncoding": "base64"} },
	"google.protobuf.Int32Value":  func() map[string]any { return map[string]any{"type": "integer"} },
	"google.protobuf.UInt32Value": func() map[string]any { return map[string]any{"type": "integer"} },
	"google.protobuf.Int64Value":  func() map[string]any { return map[string]any{"type": "string"} },
	"google.protobuf.UInt64Value": func() map[string]any { return map[string]any{"type": "string"} },
	"google.protobuf.FloatValue":  func() map[string]any { return map[string]any{"type": "number"} },
	"google.protobuf.DoubleValue": func() map[string]any { return map[string]any{"type": "number"} },
}
