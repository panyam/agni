from agni.v1.checks import checks_pb2 as _checks_pb2
from agni.v1.geom import geom_pb2 as _geom_pb2
from agni.v1.geom import geom_board_pb2 as _geom_board_pb2
from agni.v1.geom import geom_packed_pb2 as _geom_packed_pb2
from agni.v1.ir import ir_pb2 as _ir_pb2
from google.protobuf import field_mask_pb2 as _field_mask_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class SheetFormat(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    SHEET_FORMAT_UNSPECIFIED: _ClassVar[SheetFormat]
    SHEET_FORMAT_PACKED: _ClassVar[SheetFormat]
    SHEET_FORMAT_SVG: _ClassVar[SheetFormat]
    SHEET_FORMAT_NATIVE: _ClassVar[SheetFormat]

class SymbolSource(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    SYMBOL_SOURCE_UNSPECIFIED: _ClassVar[SymbolSource]
    SYMBOL_SOURCE_GLYPH: _ClassVar[SymbolSource]
    SYMBOL_SOURCE_FAITHFUL: _ClassVar[SymbolSource]

class TraceOutcome(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    TRACE_OUTCOME_UNSPECIFIED: _ClassVar[TraceOutcome]
    TRACE_OUTCOME_ROUTED: _ClassVar[TraceOutcome]
    TRACE_OUTCOME_NO_ROUTE: _ClassVar[TraceOutcome]
    TRACE_OUTCOME_UNRESOLVED: _ClassVar[TraceOutcome]
SHEET_FORMAT_UNSPECIFIED: SheetFormat
SHEET_FORMAT_PACKED: SheetFormat
SHEET_FORMAT_SVG: SheetFormat
SHEET_FORMAT_NATIVE: SheetFormat
SYMBOL_SOURCE_UNSPECIFIED: SymbolSource
SYMBOL_SOURCE_GLYPH: SymbolSource
SYMBOL_SOURCE_FAITHFUL: SymbolSource
TRACE_OUTCOME_UNSPECIFIED: TraceOutcome
TRACE_OUTCOME_ROUTED: TraceOutcome
TRACE_OUTCOME_NO_ROUTE: TraceOutcome
TRACE_OUTCOME_UNRESOLVED: TraceOutcome

class SheetRef(_message.Message):
    __slots__ = ("id", "name", "parent_id")
    ID_FIELD_NUMBER: _ClassVar[int]
    NAME_FIELD_NUMBER: _ClassVar[int]
    PARENT_ID_FIELD_NUMBER: _ClassVar[int]
    id: str
    name: str
    parent_id: str
    def __init__(self, id: _Optional[str] = ..., name: _Optional[str] = ..., parent_id: _Optional[str] = ...) -> None: ...

class GetSummaryRequest(_message.Message):
    __slots__ = ("snapshot", "layout", "read_mask", "nets", "ref_des")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    LAYOUT_FIELD_NUMBER: _ClassVar[int]
    READ_MASK_FIELD_NUMBER: _ClassVar[int]
    NETS_FIELD_NUMBER: _ClassVar[int]
    REF_DES_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    layout: str
    read_mask: _field_mask_pb2.FieldMask
    nets: _containers.RepeatedScalarFieldContainer[str]
    ref_des: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, snapshot: _Optional[str] = ..., layout: _Optional[str] = ..., read_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ..., nets: _Optional[_Iterable[str]] = ..., ref_des: _Optional[_Iterable[str]] = ...) -> None: ...

class GetSummaryResponse(_message.Message):
    __slots__ = ("name", "source_format", "component_count", "net_count", "undrawn", "layout", "sheets", "native_available", "available_layouts", "content_hash", "unexpanded_hierarchy", "design", "hierarchy_note", "drawing_note", "flatten_reads_more", "back_annotated_note", "unnumbered_parts")
    NAME_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FORMAT_FIELD_NUMBER: _ClassVar[int]
    COMPONENT_COUNT_FIELD_NUMBER: _ClassVar[int]
    NET_COUNT_FIELD_NUMBER: _ClassVar[int]
    UNDRAWN_FIELD_NUMBER: _ClassVar[int]
    LAYOUT_FIELD_NUMBER: _ClassVar[int]
    SHEETS_FIELD_NUMBER: _ClassVar[int]
    NATIVE_AVAILABLE_FIELD_NUMBER: _ClassVar[int]
    AVAILABLE_LAYOUTS_FIELD_NUMBER: _ClassVar[int]
    CONTENT_HASH_FIELD_NUMBER: _ClassVar[int]
    UNEXPANDED_HIERARCHY_FIELD_NUMBER: _ClassVar[int]
    DESIGN_FIELD_NUMBER: _ClassVar[int]
    HIERARCHY_NOTE_FIELD_NUMBER: _ClassVar[int]
    DRAWING_NOTE_FIELD_NUMBER: _ClassVar[int]
    FLATTEN_READS_MORE_FIELD_NUMBER: _ClassVar[int]
    BACK_ANNOTATED_NOTE_FIELD_NUMBER: _ClassVar[int]
    UNNUMBERED_PARTS_FIELD_NUMBER: _ClassVar[int]
    name: str
    source_format: str
    component_count: int
    net_count: int
    undrawn: _containers.RepeatedCompositeFieldContainer[_geom_pb2.UndrawnPlacement]
    layout: str
    sheets: _containers.RepeatedCompositeFieldContainer[SheetRef]
    native_available: bool
    available_layouts: _containers.RepeatedScalarFieldContainer[str]
    content_hash: str
    unexpanded_hierarchy: _containers.RepeatedCompositeFieldContainer[_ir_pb2.UnexpandedHierarchy]
    design: _ir_pb2.Design
    hierarchy_note: str
    drawing_note: str
    flatten_reads_more: bool
    back_annotated_note: str
    unnumbered_parts: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, name: _Optional[str] = ..., source_format: _Optional[str] = ..., component_count: _Optional[int] = ..., net_count: _Optional[int] = ..., undrawn: _Optional[_Iterable[_Union[_geom_pb2.UndrawnPlacement, _Mapping]]] = ..., layout: _Optional[str] = ..., sheets: _Optional[_Iterable[_Union[SheetRef, _Mapping]]] = ..., native_available: _Optional[bool] = ..., available_layouts: _Optional[_Iterable[str]] = ..., content_hash: _Optional[str] = ..., unexpanded_hierarchy: _Optional[_Iterable[_Union[_ir_pb2.UnexpandedHierarchy, _Mapping]]] = ..., design: _Optional[_Union[_ir_pb2.Design, _Mapping]] = ..., hierarchy_note: _Optional[str] = ..., drawing_note: _Optional[str] = ..., flatten_reads_more: _Optional[bool] = ..., back_annotated_note: _Optional[str] = ..., unnumbered_parts: _Optional[_Iterable[str]] = ...) -> None: ...

class GetSheetRequest(_message.Message):
    __slots__ = ("snapshot", "sheet", "layout", "format", "symbols", "layers", "layers_only", "first_layers")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    SHEET_FIELD_NUMBER: _ClassVar[int]
    LAYOUT_FIELD_NUMBER: _ClassVar[int]
    FORMAT_FIELD_NUMBER: _ClassVar[int]
    SYMBOLS_FIELD_NUMBER: _ClassVar[int]
    LAYERS_FIELD_NUMBER: _ClassVar[int]
    LAYERS_ONLY_FIELD_NUMBER: _ClassVar[int]
    FIRST_LAYERS_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    sheet: str
    layout: str
    format: SheetFormat
    symbols: SymbolSource
    layers: _containers.RepeatedScalarFieldContainer[str]
    layers_only: bool
    first_layers: FirstLayers
    def __init__(self, snapshot: _Optional[str] = ..., sheet: _Optional[str] = ..., layout: _Optional[str] = ..., format: _Optional[_Union[SheetFormat, str]] = ..., symbols: _Optional[_Union[SymbolSource, str]] = ..., layers: _Optional[_Iterable[str]] = ..., layers_only: _Optional[bool] = ..., first_layers: _Optional[_Union[FirstLayers, _Mapping]] = ...) -> None: ...

class FirstLayers(_message.Message):
    __slots__ = ("chosen", "hidden")
    CHOSEN_FIELD_NUMBER: _ClassVar[int]
    HIDDEN_FIELD_NUMBER: _ClassVar[int]
    chosen: bool
    hidden: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, chosen: _Optional[bool] = ..., hidden: _Optional[_Iterable[str]] = ...) -> None: ...

class GetSheetResponse(_message.Message):
    __slots__ = ("packed", "svg", "board_layers", "board_stack", "layer_sheets", "geometry_key", "keys_key")
    PACKED_FIELD_NUMBER: _ClassVar[int]
    SVG_FIELD_NUMBER: _ClassVar[int]
    BOARD_LAYERS_FIELD_NUMBER: _ClassVar[int]
    BOARD_STACK_FIELD_NUMBER: _ClassVar[int]
    LAYER_SHEETS_FIELD_NUMBER: _ClassVar[int]
    GEOMETRY_KEY_FIELD_NUMBER: _ClassVar[int]
    KEYS_KEY_FIELD_NUMBER: _ClassVar[int]
    packed: _geom_packed_pb2.PackedSheet
    svg: str
    board_layers: _containers.RepeatedCompositeFieldContainer[_geom_packed_pb2.BoardLayerRow]
    board_stack: _geom_packed_pb2.BoardStackView
    layer_sheets: _containers.RepeatedCompositeFieldContainer[_geom_packed_pb2.PackedSheet]
    geometry_key: str
    keys_key: str
    def __init__(self, packed: _Optional[_Union[_geom_packed_pb2.PackedSheet, _Mapping]] = ..., svg: _Optional[str] = ..., board_layers: _Optional[_Iterable[_Union[_geom_packed_pb2.BoardLayerRow, _Mapping]]] = ..., board_stack: _Optional[_Union[_geom_packed_pb2.BoardStackView, _Mapping]] = ..., layer_sheets: _Optional[_Iterable[_Union[_geom_packed_pb2.PackedSheet, _Mapping]]] = ..., geometry_key: _Optional[str] = ..., keys_key: _Optional[str] = ...) -> None: ...

class GetBoardCatalogRequest(_message.Message):
    __slots__ = ("snapshot",)
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    def __init__(self, snapshot: _Optional[str] = ...) -> None: ...

class GetBoardCatalogResponse(_message.Message):
    __slots__ = ("board_layers", "geometry_key", "keys_key", "layer_stats")
    class LayerStatsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: _geom_packed_pb2.PayloadStats
        def __init__(self, key: _Optional[str] = ..., value: _Optional[_Union[_geom_packed_pb2.PayloadStats, _Mapping]] = ...) -> None: ...
    BOARD_LAYERS_FIELD_NUMBER: _ClassVar[int]
    GEOMETRY_KEY_FIELD_NUMBER: _ClassVar[int]
    KEYS_KEY_FIELD_NUMBER: _ClassVar[int]
    LAYER_STATS_FIELD_NUMBER: _ClassVar[int]
    board_layers: _containers.RepeatedCompositeFieldContainer[_geom_packed_pb2.BoardLayerRow]
    geometry_key: str
    keys_key: str
    layer_stats: _containers.MessageMap[str, _geom_packed_pb2.PayloadStats]
    def __init__(self, board_layers: _Optional[_Iterable[_Union[_geom_packed_pb2.BoardLayerRow, _Mapping]]] = ..., geometry_key: _Optional[str] = ..., keys_key: _Optional[str] = ..., layer_stats: _Optional[_Mapping[str, _geom_packed_pb2.PayloadStats]] = ...) -> None: ...

class GetBoardLayersRequest(_message.Message):
    __slots__ = ("geometry_key", "layers", "stack_data")
    GEOMETRY_KEY_FIELD_NUMBER: _ClassVar[int]
    LAYERS_FIELD_NUMBER: _ClassVar[int]
    STACK_DATA_FIELD_NUMBER: _ClassVar[int]
    geometry_key: str
    layers: _containers.RepeatedScalarFieldContainer[str]
    stack_data: bool
    def __init__(self, geometry_key: _Optional[str] = ..., layers: _Optional[_Iterable[str]] = ..., stack_data: _Optional[bool] = ...) -> None: ...

class GetBoardLayersResponse(_message.Message):
    __slots__ = ("layer_sheets", "stack_data")
    LAYER_SHEETS_FIELD_NUMBER: _ClassVar[int]
    STACK_DATA_FIELD_NUMBER: _ClassVar[int]
    layer_sheets: _containers.RepeatedCompositeFieldContainer[_geom_packed_pb2.PackedSheet]
    stack_data: _geom_packed_pb2.BoardStackView
    def __init__(self, layer_sheets: _Optional[_Iterable[_Union[_geom_packed_pb2.PackedSheet, _Mapping]]] = ..., stack_data: _Optional[_Union[_geom_packed_pb2.BoardStackView, _Mapping]] = ...) -> None: ...

class GetBoardKeysRequest(_message.Message):
    __slots__ = ("keys_key", "layers", "stack")
    KEYS_KEY_FIELD_NUMBER: _ClassVar[int]
    LAYERS_FIELD_NUMBER: _ClassVar[int]
    STACK_FIELD_NUMBER: _ClassVar[int]
    keys_key: str
    layers: _containers.RepeatedScalarFieldContainer[str]
    stack: bool
    def __init__(self, keys_key: _Optional[str] = ..., layers: _Optional[_Iterable[str]] = ..., stack: _Optional[bool] = ...) -> None: ...

class GetBoardKeysResponse(_message.Message):
    __slots__ = ("layer_keys", "board_stack", "stack_keys")
    LAYER_KEYS_FIELD_NUMBER: _ClassVar[int]
    BOARD_STACK_FIELD_NUMBER: _ClassVar[int]
    STACK_KEYS_FIELD_NUMBER: _ClassVar[int]
    layer_keys: _containers.RepeatedCompositeFieldContainer[LayerKeys]
    board_stack: _geom_packed_pb2.BoardStackView
    stack_keys: _geom_packed_pb2.BoardStackKeys
    def __init__(self, layer_keys: _Optional[_Iterable[_Union[LayerKeys, _Mapping]]] = ..., board_stack: _Optional[_Union[_geom_packed_pb2.BoardStackView, _Mapping]] = ..., stack_keys: _Optional[_Union[_geom_packed_pb2.BoardStackKeys, _Mapping]] = ...) -> None: ...

class GetBoardFeaturesRequest(_message.Message):
    __slots__ = ("geometry_key", "layers", "parts")
    GEOMETRY_KEY_FIELD_NUMBER: _ClassVar[int]
    LAYERS_FIELD_NUMBER: _ClassVar[int]
    PARTS_FIELD_NUMBER: _ClassVar[int]
    geometry_key: str
    layers: _containers.RepeatedScalarFieldContainer[str]
    parts: bool
    def __init__(self, geometry_key: _Optional[str] = ..., layers: _Optional[_Iterable[str]] = ..., parts: _Optional[bool] = ...) -> None: ...

class GetBoardFeaturesResponse(_message.Message):
    __slots__ = ("features", "outline", "units_per_mm", "parts")
    FEATURES_FIELD_NUMBER: _ClassVar[int]
    OUTLINE_FIELD_NUMBER: _ClassVar[int]
    UNITS_PER_MM_FIELD_NUMBER: _ClassVar[int]
    PARTS_FIELD_NUMBER: _ClassVar[int]
    features: _containers.RepeatedCompositeFieldContainer[_geom_packed_pb2.BoardFeature]
    outline: _containers.RepeatedCompositeFieldContainer[_geom_pb2.Polyline]
    units_per_mm: float
    parts: _containers.RepeatedCompositeFieldContainer[BoardFeaturePart]
    def __init__(self, features: _Optional[_Iterable[_Union[_geom_packed_pb2.BoardFeature, _Mapping]]] = ..., outline: _Optional[_Iterable[_Union[_geom_pb2.Polyline, _Mapping]]] = ..., units_per_mm: _Optional[float] = ..., parts: _Optional[_Iterable[_Union[BoardFeaturePart, _Mapping]]] = ...) -> None: ...

class BoardFeaturePart(_message.Message):
    __slots__ = ("ref_des", "side", "length_mm", "width_mm", "courtyard_length_mm", "courtyard_width_mm", "height_mm")
    REF_DES_FIELD_NUMBER: _ClassVar[int]
    SIDE_FIELD_NUMBER: _ClassVar[int]
    LENGTH_MM_FIELD_NUMBER: _ClassVar[int]
    WIDTH_MM_FIELD_NUMBER: _ClassVar[int]
    COURTYARD_LENGTH_MM_FIELD_NUMBER: _ClassVar[int]
    COURTYARD_WIDTH_MM_FIELD_NUMBER: _ClassVar[int]
    HEIGHT_MM_FIELD_NUMBER: _ClassVar[int]
    ref_des: str
    side: str
    length_mm: float
    width_mm: float
    courtyard_length_mm: float
    courtyard_width_mm: float
    height_mm: float
    def __init__(self, ref_des: _Optional[str] = ..., side: _Optional[str] = ..., length_mm: _Optional[float] = ..., width_mm: _Optional[float] = ..., courtyard_length_mm: _Optional[float] = ..., courtyard_width_mm: _Optional[float] = ..., height_mm: _Optional[float] = ...) -> None: ...

class LayerKeys(_message.Message):
    __slots__ = ("layer", "keys")
    LAYER_FIELD_NUMBER: _ClassVar[int]
    KEYS_FIELD_NUMBER: _ClassVar[int]
    layer: str
    keys: _geom_packed_pb2.PackedKeys
    def __init__(self, layer: _Optional[str] = ..., keys: _Optional[_Union[_geom_packed_pb2.PackedKeys, _Mapping]] = ...) -> None: ...

class HighlightSheetRequest(_message.Message):
    __slots__ = ("snapshot", "sheet", "layout", "symbols", "format", "specs", "layers")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    SHEET_FIELD_NUMBER: _ClassVar[int]
    LAYOUT_FIELD_NUMBER: _ClassVar[int]
    SYMBOLS_FIELD_NUMBER: _ClassVar[int]
    FORMAT_FIELD_NUMBER: _ClassVar[int]
    SPECS_FIELD_NUMBER: _ClassVar[int]
    LAYERS_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    sheet: str
    layout: str
    symbols: SymbolSource
    format: SheetFormat
    specs: _containers.RepeatedCompositeFieldContainer[_geom_packed_pb2.HighlightSpec]
    layers: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, snapshot: _Optional[str] = ..., sheet: _Optional[str] = ..., layout: _Optional[str] = ..., symbols: _Optional[_Union[SymbolSource, str]] = ..., format: _Optional[_Union[SheetFormat, str]] = ..., specs: _Optional[_Iterable[_Union[_geom_packed_pb2.HighlightSpec, _Mapping]]] = ..., layers: _Optional[_Iterable[str]] = ...) -> None: ...

class HighlightSheetResponse(_message.Message):
    __slots__ = ("packed", "svg", "layer_highlights")
    PACKED_FIELD_NUMBER: _ClassVar[int]
    SVG_FIELD_NUMBER: _ClassVar[int]
    LAYER_HIGHLIGHTS_FIELD_NUMBER: _ClassVar[int]
    packed: _geom_packed_pb2.PackedHighlight
    svg: str
    layer_highlights: _containers.RepeatedCompositeFieldContainer[_geom_packed_pb2.PackedHighlight]
    def __init__(self, packed: _Optional[_Union[_geom_packed_pb2.PackedHighlight, _Mapping]] = ..., svg: _Optional[str] = ..., layer_highlights: _Optional[_Iterable[_Union[_geom_packed_pb2.PackedHighlight, _Mapping]]] = ...) -> None: ...

class GetBoardGeometryRequest(_message.Message):
    __slots__ = ("snapshot", "max_bytes", "page_token")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    MAX_BYTES_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    max_bytes: int
    page_token: str
    def __init__(self, snapshot: _Optional[str] = ..., max_bytes: _Optional[int] = ..., page_token: _Optional[str] = ...) -> None: ...

class GetBoardMeshesRequest(_message.Message):
    __slots__ = ("snapshot", "max_triangles", "max_bytes", "page_token")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    MAX_TRIANGLES_FIELD_NUMBER: _ClassVar[int]
    MAX_BYTES_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    max_triangles: int
    max_bytes: int
    page_token: str
    def __init__(self, snapshot: _Optional[str] = ..., max_triangles: _Optional[int] = ..., max_bytes: _Optional[int] = ..., page_token: _Optional[str] = ...) -> None: ...

class GetBoardMeshesResponse(_message.Message):
    __slots__ = ("meshes", "simplified", "blocks", "unread", "triangles", "next_page_token")
    MESHES_FIELD_NUMBER: _ClassVar[int]
    SIMPLIFIED_FIELD_NUMBER: _ClassVar[int]
    BLOCKS_FIELD_NUMBER: _ClassVar[int]
    UNREAD_FIELD_NUMBER: _ClassVar[int]
    TRIANGLES_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    meshes: _containers.RepeatedCompositeFieldContainer[_geom_board_pb2.ModelMesh]
    simplified: _containers.RepeatedScalarFieldContainer[str]
    blocks: _containers.RepeatedScalarFieldContainer[str]
    unread: _containers.RepeatedCompositeFieldContainer[_geom_board_pb2.UnreadModel]
    triangles: int
    next_page_token: str
    def __init__(self, meshes: _Optional[_Iterable[_Union[_geom_board_pb2.ModelMesh, _Mapping]]] = ..., simplified: _Optional[_Iterable[str]] = ..., blocks: _Optional[_Iterable[str]] = ..., unread: _Optional[_Iterable[_Union[_geom_board_pb2.UnreadModel, _Mapping]]] = ..., triangles: _Optional[int] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class GetBoardGeometryResponse(_message.Message):
    __slots__ = ("board", "next_page_token")
    BOARD_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    board: _geom_board_pb2.BoardGeometry
    next_page_token: str
    def __init__(self, board: _Optional[_Union[_geom_board_pb2.BoardGeometry, _Mapping]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class GetLayoutReportRequest(_message.Message):
    __slots__ = ("snapshot", "symbols")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    SYMBOLS_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    symbols: SymbolSource
    def __init__(self, snapshot: _Optional[str] = ..., symbols: _Optional[_Union[SymbolSource, str]] = ...) -> None: ...

class GetLayoutReportResponse(_message.Message):
    __slots__ = ("report",)
    REPORT_FIELD_NUMBER: _ClassVar[int]
    report: ConversionReport
    def __init__(self, report: _Optional[_Union[ConversionReport, _Mapping]] = ...) -> None: ...

class TraceDesignRequest(_message.Message):
    __slots__ = ("snapshot", "to", "hops")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    FROM_FIELD_NUMBER: _ClassVar[int]
    TO_FIELD_NUMBER: _ClassVar[int]
    HOPS_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    to: TraceEndpoint
    hops: int
    def __init__(self, snapshot: _Optional[str] = ..., to: _Optional[_Union[TraceEndpoint, _Mapping]] = ..., hops: _Optional[int] = ..., **kwargs) -> None: ...

class TraceEndpoint(_message.Message):
    __slots__ = ("ref_des", "pin")
    REF_DES_FIELD_NUMBER: _ClassVar[int]
    PIN_FIELD_NUMBER: _ClassVar[int]
    ref_des: str
    pin: str
    def __init__(self, ref_des: _Optional[str] = ..., pin: _Optional[str] = ...) -> None: ...

class ReachablePinsRequest(_message.Message):
    __slots__ = ("snapshot", "hops")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    FROM_FIELD_NUMBER: _ClassVar[int]
    HOPS_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    hops: int
    def __init__(self, snapshot: _Optional[str] = ..., hops: _Optional[int] = ..., **kwargs) -> None: ...

class ReachablePinsResponse(_message.Message):
    __slots__ = ("reason", "radius", "pins", "rails")
    FROM_FIELD_NUMBER: _ClassVar[int]
    REASON_FIELD_NUMBER: _ClassVar[int]
    RADIUS_FIELD_NUMBER: _ClassVar[int]
    PINS_FIELD_NUMBER: _ClassVar[int]
    RAILS_FIELD_NUMBER: _ClassVar[int]
    reason: str
    radius: int
    pins: _containers.RepeatedCompositeFieldContainer[ReachablePin]
    rails: _containers.RepeatedCompositeFieldContainer[ReachedRail]
    def __init__(self, reason: _Optional[str] = ..., radius: _Optional[int] = ..., pins: _Optional[_Iterable[_Union[ReachablePin, _Mapping]]] = ..., rails: _Optional[_Iterable[_Union[ReachedRail, _Mapping]]] = ..., **kwargs) -> None: ...

class ReachablePin(_message.Message):
    __slots__ = ("end", "depth")
    END_FIELD_NUMBER: _ClassVar[int]
    DEPTH_FIELD_NUMBER: _ClassVar[int]
    end: TraceEnd
    depth: int
    def __init__(self, end: _Optional[_Union[TraceEnd, _Mapping]] = ..., depth: _Optional[int] = ...) -> None: ...

class ReachedRail(_message.Message):
    __slots__ = ("net", "depth", "pins")
    NET_FIELD_NUMBER: _ClassVar[int]
    DEPTH_FIELD_NUMBER: _ClassVar[int]
    PINS_FIELD_NUMBER: _ClassVar[int]
    net: str
    depth: int
    pins: int
    def __init__(self, net: _Optional[str] = ..., depth: _Optional[int] = ..., pins: _Optional[int] = ...) -> None: ...

class TraceDesignResponse(_message.Message):
    __slots__ = ("trace",)
    TRACE_FIELD_NUMBER: _ClassVar[int]
    trace: Trace
    def __init__(self, trace: _Optional[_Union[Trace, _Mapping]] = ...) -> None: ...

class Trace(_message.Message):
    __slots__ = ("to", "outcome", "reason", "radius", "crossings", "nets")
    FROM_FIELD_NUMBER: _ClassVar[int]
    TO_FIELD_NUMBER: _ClassVar[int]
    OUTCOME_FIELD_NUMBER: _ClassVar[int]
    REASON_FIELD_NUMBER: _ClassVar[int]
    RADIUS_FIELD_NUMBER: _ClassVar[int]
    CROSSINGS_FIELD_NUMBER: _ClassVar[int]
    NETS_FIELD_NUMBER: _ClassVar[int]
    to: TraceEnd
    outcome: TraceOutcome
    reason: str
    radius: int
    crossings: _containers.RepeatedCompositeFieldContainer[TraceCross]
    nets: _containers.RepeatedCompositeFieldContainer[TraceNet]
    def __init__(self, to: _Optional[_Union[TraceEnd, _Mapping]] = ..., outcome: _Optional[_Union[TraceOutcome, str]] = ..., reason: _Optional[str] = ..., radius: _Optional[int] = ..., crossings: _Optional[_Iterable[_Union[TraceCross, _Mapping]]] = ..., nets: _Optional[_Iterable[_Union[TraceNet, _Mapping]]] = ..., **kwargs) -> None: ...

class TraceEnd(_message.Message):
    __slots__ = ("endpoint", "pin_name", "net", "sheet_ids")
    ENDPOINT_FIELD_NUMBER: _ClassVar[int]
    PIN_NAME_FIELD_NUMBER: _ClassVar[int]
    NET_FIELD_NUMBER: _ClassVar[int]
    SHEET_IDS_FIELD_NUMBER: _ClassVar[int]
    endpoint: TraceEndpoint
    pin_name: str
    net: str
    sheet_ids: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, endpoint: _Optional[_Union[TraceEndpoint, _Mapping]] = ..., pin_name: _Optional[str] = ..., net: _Optional[str] = ..., sheet_ids: _Optional[_Iterable[str]] = ...) -> None: ...

class TraceCross(_message.Message):
    __slots__ = ("ref_des", "enter_pin", "exit_pin", "from_net", "to_net", "paired")
    REF_DES_FIELD_NUMBER: _ClassVar[int]
    CLASS_FIELD_NUMBER: _ClassVar[int]
    ENTER_PIN_FIELD_NUMBER: _ClassVar[int]
    EXIT_PIN_FIELD_NUMBER: _ClassVar[int]
    FROM_NET_FIELD_NUMBER: _ClassVar[int]
    TO_NET_FIELD_NUMBER: _ClassVar[int]
    PAIRED_FIELD_NUMBER: _ClassVar[int]
    ref_des: str
    enter_pin: str
    exit_pin: str
    from_net: str
    to_net: str
    paired: bool
    def __init__(self, ref_des: _Optional[str] = ..., enter_pin: _Optional[str] = ..., exit_pin: _Optional[str] = ..., from_net: _Optional[str] = ..., to_net: _Optional[str] = ..., paired: _Optional[bool] = ..., **kwargs) -> None: ...

class TraceNet(_message.Message):
    __slots__ = ("name", "stubs", "stubs_elided", "bus_like", "sheet_ids")
    NAME_FIELD_NUMBER: _ClassVar[int]
    STUBS_FIELD_NUMBER: _ClassVar[int]
    STUBS_ELIDED_FIELD_NUMBER: _ClassVar[int]
    BUS_LIKE_FIELD_NUMBER: _ClassVar[int]
    SHEET_IDS_FIELD_NUMBER: _ClassVar[int]
    name: str
    stubs: _containers.RepeatedCompositeFieldContainer[TraceStub]
    stubs_elided: int
    bus_like: bool
    sheet_ids: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, name: _Optional[str] = ..., stubs: _Optional[_Iterable[_Union[TraceStub, _Mapping]]] = ..., stubs_elided: _Optional[int] = ..., bus_like: _Optional[bool] = ..., sheet_ids: _Optional[_Iterable[str]] = ...) -> None: ...

class WalkDesignRequest(_message.Message):
    __slots__ = ("snapshot", "kind", "hops", "through", "goal")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    FROM_FIELD_NUMBER: _ClassVar[int]
    KIND_FIELD_NUMBER: _ClassVar[int]
    HOPS_FIELD_NUMBER: _ClassVar[int]
    THROUGH_FIELD_NUMBER: _ClassVar[int]
    GOAL_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    kind: str
    hops: int
    through: _containers.RepeatedScalarFieldContainer[str]
    goal: WalkGoal
    def __init__(self, snapshot: _Optional[str] = ..., kind: _Optional[str] = ..., hops: _Optional[int] = ..., through: _Optional[_Iterable[str]] = ..., goal: _Optional[_Union[WalkGoal, _Mapping]] = ..., **kwargs) -> None: ...

class WalkGoal(_message.Message):
    __slots__ = ("kind", "at", "to", "hops")
    KIND_FIELD_NUMBER: _ClassVar[int]
    AT_FIELD_NUMBER: _ClassVar[int]
    TO_FIELD_NUMBER: _ClassVar[int]
    HOPS_FIELD_NUMBER: _ClassVar[int]
    kind: str
    at: str
    to: TraceEndpoint
    hops: int
    def __init__(self, kind: _Optional[str] = ..., at: _Optional[str] = ..., to: _Optional[_Union[TraceEndpoint, _Mapping]] = ..., hops: _Optional[int] = ...) -> None: ...

class WalkGoalAnswer(_message.Message):
    __slots__ = ("kind", "at", "to", "outcome", "reason", "radius", "routes")
    KIND_FIELD_NUMBER: _ClassVar[int]
    AT_FIELD_NUMBER: _ClassVar[int]
    TO_FIELD_NUMBER: _ClassVar[int]
    OUTCOME_FIELD_NUMBER: _ClassVar[int]
    REASON_FIELD_NUMBER: _ClassVar[int]
    RADIUS_FIELD_NUMBER: _ClassVar[int]
    ROUTES_FIELD_NUMBER: _ClassVar[int]
    kind: str
    at: str
    to: TraceEnd
    outcome: TraceOutcome
    reason: str
    radius: int
    routes: _containers.RepeatedCompositeFieldContainer[WalkRoute]
    def __init__(self, kind: _Optional[str] = ..., at: _Optional[str] = ..., to: _Optional[_Union[TraceEnd, _Mapping]] = ..., outcome: _Optional[_Union[TraceOutcome, str]] = ..., reason: _Optional[str] = ..., radius: _Optional[int] = ..., routes: _Optional[_Iterable[_Union[WalkRoute, _Mapping]]] = ...) -> None: ...

class WalkRoute(_message.Message):
    __slots__ = ("crossings", "nets", "ends_at", "note")
    CROSSINGS_FIELD_NUMBER: _ClassVar[int]
    NETS_FIELD_NUMBER: _ClassVar[int]
    ENDS_AT_FIELD_NUMBER: _ClassVar[int]
    NOTE_FIELD_NUMBER: _ClassVar[int]
    crossings: _containers.RepeatedCompositeFieldContainer[TraceCross]
    nets: _containers.RepeatedCompositeFieldContainer[TraceNet]
    ends_at: str
    note: str
    def __init__(self, crossings: _Optional[_Iterable[_Union[TraceCross, _Mapping]]] = ..., nets: _Optional[_Iterable[_Union[TraceNet, _Mapping]]] = ..., ends_at: _Optional[str] = ..., note: _Optional[str] = ...) -> None: ...

class WalkDesignResponse(_message.Message):
    __slots__ = ("walk",)
    WALK_FIELD_NUMBER: _ClassVar[int]
    walk: Walk
    def __init__(self, walk: _Optional[_Union[Walk, _Mapping]] = ...) -> None: ...

class Walk(_message.Message):
    __slots__ = ("kind", "radius", "reason", "nets", "boundary", "elided", "goal")
    FROM_FIELD_NUMBER: _ClassVar[int]
    KIND_FIELD_NUMBER: _ClassVar[int]
    RADIUS_FIELD_NUMBER: _ClassVar[int]
    REASON_FIELD_NUMBER: _ClassVar[int]
    NETS_FIELD_NUMBER: _ClassVar[int]
    BOUNDARY_FIELD_NUMBER: _ClassVar[int]
    ELIDED_FIELD_NUMBER: _ClassVar[int]
    GOAL_FIELD_NUMBER: _ClassVar[int]
    kind: str
    radius: int
    reason: str
    nets: _containers.RepeatedCompositeFieldContainer[WalkNet]
    boundary: _containers.RepeatedCompositeFieldContainer[WalkBoundary]
    elided: _containers.RepeatedCompositeFieldContainer[WalkElided]
    goal: WalkGoalAnswer
    def __init__(self, kind: _Optional[str] = ..., radius: _Optional[int] = ..., reason: _Optional[str] = ..., nets: _Optional[_Iterable[_Union[WalkNet, _Mapping]]] = ..., boundary: _Optional[_Iterable[_Union[WalkBoundary, _Mapping]]] = ..., elided: _Optional[_Iterable[_Union[WalkElided, _Mapping]]] = ..., goal: _Optional[_Union[WalkGoalAnswer, _Mapping]] = ..., **kwargs) -> None: ...

class WalkNet(_message.Message):
    __slots__ = ("hop", "net", "entered", "ended", "also_entered")
    HOP_FIELD_NUMBER: _ClassVar[int]
    NET_FIELD_NUMBER: _ClassVar[int]
    ENTERED_FIELD_NUMBER: _ClassVar[int]
    ENDED_FIELD_NUMBER: _ClassVar[int]
    ALSO_ENTERED_FIELD_NUMBER: _ClassVar[int]
    hop: int
    net: TraceNet
    entered: TraceCross
    ended: str
    also_entered: _containers.RepeatedCompositeFieldContainer[TraceCross]
    def __init__(self, hop: _Optional[int] = ..., net: _Optional[_Union[TraceNet, _Mapping]] = ..., entered: _Optional[_Union[TraceCross, _Mapping]] = ..., ended: _Optional[str] = ..., also_entered: _Optional[_Iterable[_Union[TraceCross, _Mapping]]] = ...) -> None: ...

class WalkBoundary(_message.Message):
    __slots__ = ("ref_des", "hop", "net", "reason")
    REF_DES_FIELD_NUMBER: _ClassVar[int]
    CLASS_FIELD_NUMBER: _ClassVar[int]
    HOP_FIELD_NUMBER: _ClassVar[int]
    NET_FIELD_NUMBER: _ClassVar[int]
    REASON_FIELD_NUMBER: _ClassVar[int]
    ref_des: str
    hop: int
    net: str
    reason: str
    def __init__(self, ref_des: _Optional[str] = ..., hop: _Optional[int] = ..., net: _Optional[str] = ..., reason: _Optional[str] = ..., **kwargs) -> None: ...

class WalkElided(_message.Message):
    __slots__ = ("hop", "nets")
    HOP_FIELD_NUMBER: _ClassVar[int]
    NETS_FIELD_NUMBER: _ClassVar[int]
    hop: int
    nets: int
    def __init__(self, hop: _Optional[int] = ..., nets: _Optional[int] = ...) -> None: ...

class ListWalkKindsRequest(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class ListWalkKindsResponse(_message.Message):
    __slots__ = ("kinds",)
    KINDS_FIELD_NUMBER: _ClassVar[int]
    kinds: _containers.RepeatedCompositeFieldContainer[WalkKind]
    def __init__(self, kinds: _Optional[_Iterable[_Union[WalkKind, _Mapping]]] = ...) -> None: ...

class WalkKind(_message.Message):
    __slots__ = ("name", "title", "summary")
    NAME_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    SUMMARY_FIELD_NUMBER: _ClassVar[int]
    name: str
    title: str
    summary: str
    def __init__(self, name: _Optional[str] = ..., title: _Optional[str] = ..., summary: _Optional[str] = ...) -> None: ...

class TraceStub(_message.Message):
    __slots__ = ("ref_des", "pin")
    REF_DES_FIELD_NUMBER: _ClassVar[int]
    PIN_FIELD_NUMBER: _ClassVar[int]
    CLASS_FIELD_NUMBER: _ClassVar[int]
    ref_des: str
    pin: str
    def __init__(self, ref_des: _Optional[str] = ..., pin: _Optional[str] = ..., **kwargs) -> None: ...

class ConversionReport(_message.Message):
    __slots__ = ("components",)
    COMPONENTS_FIELD_NUMBER: _ClassVar[int]
    components: _containers.RepeatedCompositeFieldContainer[ComponentReport]
    def __init__(self, components: _Optional[_Iterable[_Union[ComponentReport, _Mapping]]] = ...) -> None: ...

class ComponentReport(_message.Message):
    __slots__ = ("ref_des", "symbol", "device_class", "cell", "kind", "label")
    REF_DES_FIELD_NUMBER: _ClassVar[int]
    SYMBOL_FIELD_NUMBER: _ClassVar[int]
    DEVICE_CLASS_FIELD_NUMBER: _ClassVar[int]
    CELL_FIELD_NUMBER: _ClassVar[int]
    KIND_FIELD_NUMBER: _ClassVar[int]
    LABEL_FIELD_NUMBER: _ClassVar[int]
    ref_des: str
    symbol: str
    device_class: str
    cell: str
    kind: str
    label: str
    def __init__(self, ref_des: _Optional[str] = ..., symbol: _Optional[str] = ..., device_class: _Optional[str] = ..., cell: _Optional[str] = ..., kind: _Optional[str] = ..., label: _Optional[str] = ...) -> None: ...

class LocateSubjectsRequest(_message.Message):
    __slots__ = ("snapshot", "subjects", "board")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    SUBJECTS_FIELD_NUMBER: _ClassVar[int]
    BOARD_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    subjects: _containers.RepeatedCompositeFieldContainer[_checks_pb2.Subject]
    board: bool
    def __init__(self, snapshot: _Optional[str] = ..., subjects: _Optional[_Iterable[_Union[_checks_pb2.Subject, _Mapping]]] = ..., board: _Optional[bool] = ...) -> None: ...

class LocateSubjectsResponse(_message.Message):
    __slots__ = ("subjects", "board_follow")
    SUBJECTS_FIELD_NUMBER: _ClassVar[int]
    BOARD_FOLLOW_FIELD_NUMBER: _ClassVar[int]
    subjects: _containers.RepeatedCompositeFieldContainer[SubjectSheets]
    board_follow: BoardFollow
    def __init__(self, subjects: _Optional[_Iterable[_Union[SubjectSheets, _Mapping]]] = ..., board_follow: _Optional[_Union[BoardFollow, _Mapping]] = ...) -> None: ...

class BoardFollow(_message.Message):
    __slots__ = ("side", "layers")
    SIDE_FIELD_NUMBER: _ClassVar[int]
    LAYERS_FIELD_NUMBER: _ClassVar[int]
    side: str
    layers: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, side: _Optional[str] = ..., layers: _Optional[_Iterable[str]] = ...) -> None: ...

class SubjectSheets(_message.Message):
    __slots__ = ("subject", "sheet_ids", "locate_reason", "board_side", "board_layers")
    SUBJECT_FIELD_NUMBER: _ClassVar[int]
    SHEET_IDS_FIELD_NUMBER: _ClassVar[int]
    LOCATE_REASON_FIELD_NUMBER: _ClassVar[int]
    BOARD_SIDE_FIELD_NUMBER: _ClassVar[int]
    BOARD_LAYERS_FIELD_NUMBER: _ClassVar[int]
    subject: _checks_pb2.Subject
    sheet_ids: _containers.RepeatedScalarFieldContainer[str]
    locate_reason: _checks_pb2.LocateReason
    board_side: str
    board_layers: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, subject: _Optional[_Union[_checks_pb2.Subject, _Mapping]] = ..., sheet_ids: _Optional[_Iterable[str]] = ..., locate_reason: _Optional[_Union[_checks_pb2.LocateReason, str]] = ..., board_side: _Optional[str] = ..., board_layers: _Optional[_Iterable[str]] = ...) -> None: ...

class MeasureNetLengthsRequest(_message.Message):
    __slots__ = ("snapshot", "nets", "reference", "add_partners")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    NETS_FIELD_NUMBER: _ClassVar[int]
    REFERENCE_FIELD_NUMBER: _ClassVar[int]
    ADD_PARTNERS_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    nets: _containers.RepeatedScalarFieldContainer[str]
    reference: str
    add_partners: bool
    def __init__(self, snapshot: _Optional[str] = ..., nets: _Optional[_Iterable[str]] = ..., reference: _Optional[str] = ..., add_partners: _Optional[bool] = ...) -> None: ...

class MeasureNetLengthsResponse(_message.Message):
    __slots__ = ("rows", "unmatched", "has_board", "reference_missing", "unpaired")
    ROWS_FIELD_NUMBER: _ClassVar[int]
    UNMATCHED_FIELD_NUMBER: _ClassVar[int]
    HAS_BOARD_FIELD_NUMBER: _ClassVar[int]
    REFERENCE_MISSING_FIELD_NUMBER: _ClassVar[int]
    UNPAIRED_FIELD_NUMBER: _ClassVar[int]
    rows: _containers.RepeatedCompositeFieldContainer[NetLengthRow]
    unmatched: _containers.RepeatedScalarFieldContainer[str]
    has_board: bool
    reference_missing: bool
    unpaired: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, rows: _Optional[_Iterable[_Union[NetLengthRow, _Mapping]]] = ..., unmatched: _Optional[_Iterable[str]] = ..., has_board: _Optional[bool] = ..., reference_missing: _Optional[bool] = ..., unpaired: _Optional[_Iterable[str]] = ...) -> None: ...

class NetLengthRow(_message.Message):
    __slots__ = ("net", "length_mm", "vias", "layers", "chain", "through", "chain_length_mm", "chain_vias", "skew_mm", "delay_ps", "barrel_mm", "chain_barrel_mm")
    NET_FIELD_NUMBER: _ClassVar[int]
    LENGTH_MM_FIELD_NUMBER: _ClassVar[int]
    VIAS_FIELD_NUMBER: _ClassVar[int]
    LAYERS_FIELD_NUMBER: _ClassVar[int]
    CHAIN_FIELD_NUMBER: _ClassVar[int]
    THROUGH_FIELD_NUMBER: _ClassVar[int]
    CHAIN_LENGTH_MM_FIELD_NUMBER: _ClassVar[int]
    CHAIN_VIAS_FIELD_NUMBER: _ClassVar[int]
    SKEW_MM_FIELD_NUMBER: _ClassVar[int]
    DELAY_PS_FIELD_NUMBER: _ClassVar[int]
    BARREL_MM_FIELD_NUMBER: _ClassVar[int]
    CHAIN_BARREL_MM_FIELD_NUMBER: _ClassVar[int]
    net: str
    length_mm: float
    vias: int
    layers: _containers.RepeatedCompositeFieldContainer[LayerLength]
    chain: _containers.RepeatedScalarFieldContainer[str]
    through: _containers.RepeatedScalarFieldContainer[str]
    chain_length_mm: float
    chain_vias: int
    skew_mm: float
    delay_ps: float
    barrel_mm: float
    chain_barrel_mm: float
    def __init__(self, net: _Optional[str] = ..., length_mm: _Optional[float] = ..., vias: _Optional[int] = ..., layers: _Optional[_Iterable[_Union[LayerLength, _Mapping]]] = ..., chain: _Optional[_Iterable[str]] = ..., through: _Optional[_Iterable[str]] = ..., chain_length_mm: _Optional[float] = ..., chain_vias: _Optional[int] = ..., skew_mm: _Optional[float] = ..., delay_ps: _Optional[float] = ..., barrel_mm: _Optional[float] = ..., chain_barrel_mm: _Optional[float] = ...) -> None: ...

class LayerLength(_message.Message):
    __slots__ = ("layer", "length_mm")
    LAYER_FIELD_NUMBER: _ClassVar[int]
    LENGTH_MM_FIELD_NUMBER: _ClassVar[int]
    layer: str
    length_mm: float
    def __init__(self, layer: _Optional[str] = ..., length_mm: _Optional[float] = ...) -> None: ...

class PartRef(_message.Message):
    __slots__ = ("hash", "size", "type", "encodings")
    HASH_FIELD_NUMBER: _ClassVar[int]
    SIZE_FIELD_NUMBER: _ClassVar[int]
    TYPE_FIELD_NUMBER: _ClassVar[int]
    ENCODINGS_FIELD_NUMBER: _ClassVar[int]
    hash: str
    size: int
    type: str
    encodings: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, hash: _Optional[str] = ..., size: _Optional[int] = ..., type: _Optional[str] = ..., encodings: _Optional[_Iterable[str]] = ...) -> None: ...

class BoardLayerParts(_message.Message):
    __slots__ = ("layer", "geometry", "keys", "features", "stats", "copper")
    LAYER_FIELD_NUMBER: _ClassVar[int]
    GEOMETRY_FIELD_NUMBER: _ClassVar[int]
    KEYS_FIELD_NUMBER: _ClassVar[int]
    FEATURES_FIELD_NUMBER: _ClassVar[int]
    STATS_FIELD_NUMBER: _ClassVar[int]
    COPPER_FIELD_NUMBER: _ClassVar[int]
    layer: str
    geometry: PartRef
    keys: PartRef
    features: PartRef
    stats: _geom_packed_pb2.PayloadStats
    copper: PartRef
    def __init__(self, layer: _Optional[str] = ..., geometry: _Optional[_Union[PartRef, _Mapping]] = ..., keys: _Optional[_Union[PartRef, _Mapping]] = ..., features: _Optional[_Union[PartRef, _Mapping]] = ..., stats: _Optional[_Union[_geom_packed_pb2.PayloadStats, _Mapping]] = ..., copper: _Optional[_Union[PartRef, _Mapping]] = ...) -> None: ...

class BoardPartCatalog(_message.Message):
    __slots__ = ("geometry_key", "keys_key", "board_layers", "layers", "stack", "stack_keys", "outline", "footprints", "units_per_mm", "net_index", "drills", "placements")
    GEOMETRY_KEY_FIELD_NUMBER: _ClassVar[int]
    KEYS_KEY_FIELD_NUMBER: _ClassVar[int]
    BOARD_LAYERS_FIELD_NUMBER: _ClassVar[int]
    LAYERS_FIELD_NUMBER: _ClassVar[int]
    STACK_FIELD_NUMBER: _ClassVar[int]
    STACK_KEYS_FIELD_NUMBER: _ClassVar[int]
    OUTLINE_FIELD_NUMBER: _ClassVar[int]
    FOOTPRINTS_FIELD_NUMBER: _ClassVar[int]
    UNITS_PER_MM_FIELD_NUMBER: _ClassVar[int]
    NET_INDEX_FIELD_NUMBER: _ClassVar[int]
    DRILLS_FIELD_NUMBER: _ClassVar[int]
    PLACEMENTS_FIELD_NUMBER: _ClassVar[int]
    geometry_key: str
    keys_key: str
    board_layers: _containers.RepeatedCompositeFieldContainer[_geom_packed_pb2.BoardLayerRow]
    layers: _containers.RepeatedCompositeFieldContainer[BoardLayerParts]
    stack: PartRef
    stack_keys: PartRef
    outline: PartRef
    footprints: PartRef
    units_per_mm: float
    net_index: PartRef
    drills: PartRef
    placements: PartRef
    def __init__(self, geometry_key: _Optional[str] = ..., keys_key: _Optional[str] = ..., board_layers: _Optional[_Iterable[_Union[_geom_packed_pb2.BoardLayerRow, _Mapping]]] = ..., layers: _Optional[_Iterable[_Union[BoardLayerParts, _Mapping]]] = ..., stack: _Optional[_Union[PartRef, _Mapping]] = ..., stack_keys: _Optional[_Union[PartRef, _Mapping]] = ..., outline: _Optional[_Union[PartRef, _Mapping]] = ..., footprints: _Optional[_Union[PartRef, _Mapping]] = ..., units_per_mm: _Optional[float] = ..., net_index: _Optional[_Union[PartRef, _Mapping]] = ..., drills: _Optional[_Union[PartRef, _Mapping]] = ..., placements: _Optional[_Union[PartRef, _Mapping]] = ...) -> None: ...

class BoardFeatureSet(_message.Message):
    __slots__ = ("layer", "features")
    LAYER_FIELD_NUMBER: _ClassVar[int]
    FEATURES_FIELD_NUMBER: _ClassVar[int]
    layer: str
    features: _containers.RepeatedCompositeFieldContainer[_geom_packed_pb2.BoardFeature]
    def __init__(self, layer: _Optional[str] = ..., features: _Optional[_Iterable[_Union[_geom_packed_pb2.BoardFeature, _Mapping]]] = ...) -> None: ...

class BoardOutline(_message.Message):
    __slots__ = ("paths",)
    PATHS_FIELD_NUMBER: _ClassVar[int]
    paths: _containers.RepeatedCompositeFieldContainer[_geom_pb2.Polyline]
    def __init__(self, paths: _Optional[_Iterable[_Union[_geom_pb2.Polyline, _Mapping]]] = ...) -> None: ...

class BoardFootprints(_message.Message):
    __slots__ = ("parts",)
    PARTS_FIELD_NUMBER: _ClassVar[int]
    parts: _containers.RepeatedCompositeFieldContainer[BoardFeaturePart]
    def __init__(self, parts: _Optional[_Iterable[_Union[BoardFeaturePart, _Mapping]]] = ...) -> None: ...

class SheetPartCatalog(_message.Message):
    __slots__ = ("layout", "symbols", "sheets", "design_name", "undrawn", "back_annotated", "index")
    LAYOUT_FIELD_NUMBER: _ClassVar[int]
    SYMBOLS_FIELD_NUMBER: _ClassVar[int]
    SHEETS_FIELD_NUMBER: _ClassVar[int]
    DESIGN_NAME_FIELD_NUMBER: _ClassVar[int]
    UNDRAWN_FIELD_NUMBER: _ClassVar[int]
    BACK_ANNOTATED_FIELD_NUMBER: _ClassVar[int]
    INDEX_FIELD_NUMBER: _ClassVar[int]
    layout: str
    symbols: SymbolSource
    sheets: _containers.RepeatedCompositeFieldContainer[SheetPart]
    design_name: str
    undrawn: _containers.RepeatedCompositeFieldContainer[_geom_pb2.UndrawnPlacement]
    back_annotated: _containers.RepeatedCompositeFieldContainer[_geom_pb2.BackAnnotatedPlacement]
    index: PartRef
    def __init__(self, layout: _Optional[str] = ..., symbols: _Optional[_Union[SymbolSource, str]] = ..., sheets: _Optional[_Iterable[_Union[SheetPart, _Mapping]]] = ..., design_name: _Optional[str] = ..., undrawn: _Optional[_Iterable[_Union[_geom_pb2.UndrawnPlacement, _Mapping]]] = ..., back_annotated: _Optional[_Iterable[_Union[_geom_pb2.BackAnnotatedPlacement, _Mapping]]] = ..., index: _Optional[_Union[PartRef, _Mapping]] = ...) -> None: ...

class SheetPart(_message.Message):
    __slots__ = ("id", "name", "parent_id", "packed", "stats")
    ID_FIELD_NUMBER: _ClassVar[int]
    NAME_FIELD_NUMBER: _ClassVar[int]
    PARENT_ID_FIELD_NUMBER: _ClassVar[int]
    PACKED_FIELD_NUMBER: _ClassVar[int]
    STATS_FIELD_NUMBER: _ClassVar[int]
    id: str
    name: str
    parent_id: str
    packed: PartRef
    stats: _geom_packed_pb2.PayloadStats
    def __init__(self, id: _Optional[str] = ..., name: _Optional[str] = ..., parent_id: _Optional[str] = ..., packed: _Optional[_Union[PartRef, _Mapping]] = ..., stats: _Optional[_Union[_geom_packed_pb2.PayloadStats, _Mapping]] = ...) -> None: ...

class GetPartsRequest(_message.Message):
    __slots__ = ("snapshot", "board", "sheets")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    BOARD_FIELD_NUMBER: _ClassVar[int]
    SHEETS_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    board: BoardPartsKind
    sheets: SheetPartsKind
    def __init__(self, snapshot: _Optional[str] = ..., board: _Optional[_Union[BoardPartsKind, _Mapping]] = ..., sheets: _Optional[_Union[SheetPartsKind, _Mapping]] = ...) -> None: ...

class BoardPartsKind(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class SheetPartsKind(_message.Message):
    __slots__ = ("layout", "symbols")
    LAYOUT_FIELD_NUMBER: _ClassVar[int]
    SYMBOLS_FIELD_NUMBER: _ClassVar[int]
    layout: str
    symbols: SymbolSource
    def __init__(self, layout: _Optional[str] = ..., symbols: _Optional[_Union[SymbolSource, str]] = ...) -> None: ...

class GetPartsResponse(_message.Message):
    __slots__ = ("board", "sheets", "tokens")
    class TokensEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    BOARD_FIELD_NUMBER: _ClassVar[int]
    SHEETS_FIELD_NUMBER: _ClassVar[int]
    TOKENS_FIELD_NUMBER: _ClassVar[int]
    board: BoardPartCatalog
    sheets: SheetPartCatalog
    tokens: _containers.ScalarMap[str, str]
    def __init__(self, board: _Optional[_Union[BoardPartCatalog, _Mapping]] = ..., sheets: _Optional[_Union[SheetPartCatalog, _Mapping]] = ..., tokens: _Optional[_Mapping[str, str]] = ...) -> None: ...
