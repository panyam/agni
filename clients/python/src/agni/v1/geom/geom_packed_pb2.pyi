from agni.v1.geom import geom_pb2 as _geom_pb2
from agni.v1.geom import geom_board_pb2 as _geom_board_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class HighlightShape(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    HIGHLIGHT_SHAPE_UNSPECIFIED: _ClassVar[HighlightShape]
    HIGHLIGHT_SHAPE_OUTLINE: _ClassVar[HighlightShape]
    HIGHLIGHT_SHAPE_BOUNDING_RECT: _ClassVar[HighlightShape]
    HIGHLIGHT_SHAPE_BOUNDING_CIRCLE: _ClassVar[HighlightShape]
    HIGHLIGHT_SHAPE_PATH: _ClassVar[HighlightShape]
    HIGHLIGHT_SHAPE_HATCH: _ClassVar[HighlightShape]
HIGHLIGHT_SHAPE_UNSPECIFIED: HighlightShape
HIGHLIGHT_SHAPE_OUTLINE: HighlightShape
HIGHLIGHT_SHAPE_BOUNDING_RECT: HighlightShape
HIGHLIGHT_SHAPE_BOUNDING_CIRCLE: HighlightShape
HIGHLIGHT_SHAPE_PATH: HighlightShape
HIGHLIGHT_SHAPE_HATCH: HighlightShape

class PrimitiveKey(_message.Message):
    __slots__ = ("primitive", "ref_des", "net", "pin", "net_id", "bus_id", "placement")
    PRIMITIVE_FIELD_NUMBER: _ClassVar[int]
    REF_DES_FIELD_NUMBER: _ClassVar[int]
    NET_FIELD_NUMBER: _ClassVar[int]
    PIN_FIELD_NUMBER: _ClassVar[int]
    NET_ID_FIELD_NUMBER: _ClassVar[int]
    BUS_ID_FIELD_NUMBER: _ClassVar[int]
    PLACEMENT_FIELD_NUMBER: _ClassVar[int]
    primitive: int
    ref_des: str
    net: str
    pin: str
    net_id: str
    bus_id: str
    placement: int
    def __init__(self, primitive: _Optional[int] = ..., ref_des: _Optional[str] = ..., net: _Optional[str] = ..., pin: _Optional[str] = ..., net_id: _Optional[str] = ..., bus_id: _Optional[str] = ..., placement: _Optional[int] = ...) -> None: ...

class PinRef(_message.Message):
    __slots__ = ("ref_des", "pin")
    REF_DES_FIELD_NUMBER: _ClassVar[int]
    PIN_FIELD_NUMBER: _ClassVar[int]
    ref_des: str
    pin: str
    def __init__(self, ref_des: _Optional[str] = ..., pin: _Optional[str] = ...) -> None: ...

class HighlightSpec(_message.Message):
    __slots__ = ("components", "nets", "pins", "net_ids", "bus_ids", "color", "alpha", "shape", "stroke_scale")
    COMPONENTS_FIELD_NUMBER: _ClassVar[int]
    NETS_FIELD_NUMBER: _ClassVar[int]
    PINS_FIELD_NUMBER: _ClassVar[int]
    NET_IDS_FIELD_NUMBER: _ClassVar[int]
    BUS_IDS_FIELD_NUMBER: _ClassVar[int]
    COLOR_FIELD_NUMBER: _ClassVar[int]
    ALPHA_FIELD_NUMBER: _ClassVar[int]
    SHAPE_FIELD_NUMBER: _ClassVar[int]
    STROKE_SCALE_FIELD_NUMBER: _ClassVar[int]
    components: _containers.RepeatedScalarFieldContainer[str]
    nets: _containers.RepeatedScalarFieldContainer[str]
    pins: _containers.RepeatedCompositeFieldContainer[PinRef]
    net_ids: _containers.RepeatedScalarFieldContainer[str]
    bus_ids: _containers.RepeatedScalarFieldContainer[str]
    color: str
    alpha: float
    shape: HighlightShape
    stroke_scale: float
    def __init__(self, components: _Optional[_Iterable[str]] = ..., nets: _Optional[_Iterable[str]] = ..., pins: _Optional[_Iterable[_Union[PinRef, _Mapping]]] = ..., net_ids: _Optional[_Iterable[str]] = ..., bus_ids: _Optional[_Iterable[str]] = ..., color: _Optional[str] = ..., alpha: _Optional[float] = ..., shape: _Optional[_Union[HighlightShape, str]] = ..., stroke_scale: _Optional[float] = ...) -> None: ...

class PackedHighlight(_message.Message):
    __slots__ = ("groups",)
    class Group(_message.Message):
        __slots__ = ("color", "alpha", "primitives", "shape")
        COLOR_FIELD_NUMBER: _ClassVar[int]
        ALPHA_FIELD_NUMBER: _ClassVar[int]
        PRIMITIVES_FIELD_NUMBER: _ClassVar[int]
        SHAPE_FIELD_NUMBER: _ClassVar[int]
        color: str
        alpha: float
        primitives: _containers.RepeatedScalarFieldContainer[int]
        shape: HighlightShape
        def __init__(self, color: _Optional[str] = ..., alpha: _Optional[float] = ..., primitives: _Optional[_Iterable[int]] = ..., shape: _Optional[_Union[HighlightShape, str]] = ...) -> None: ...
    GROUPS_FIELD_NUMBER: _ClassVar[int]
    groups: _containers.RepeatedCompositeFieldContainer[PackedHighlight.Group]
    def __init__(self, groups: _Optional[_Iterable[_Union[PackedHighlight.Group, _Mapping]]] = ...) -> None: ...

class TextRun(_message.Message):
    __slots__ = ("text", "kind")
    class Kind(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
        __slots__ = ()
        KIND_PLAIN: _ClassVar[TextRun.Kind]
        KIND_OVERBAR: _ClassVar[TextRun.Kind]
        KIND_SUBSCRIPT: _ClassVar[TextRun.Kind]
        KIND_SUPERSCRIPT: _ClassVar[TextRun.Kind]
    KIND_PLAIN: TextRun.Kind
    KIND_OVERBAR: TextRun.Kind
    KIND_SUBSCRIPT: TextRun.Kind
    KIND_SUPERSCRIPT: TextRun.Kind
    TEXT_FIELD_NUMBER: _ClassVar[int]
    KIND_FIELD_NUMBER: _ClassVar[int]
    text: str
    kind: TextRun.Kind
    def __init__(self, text: _Optional[str] = ..., kind: _Optional[_Union[TextRun.Kind, str]] = ...) -> None: ...

class PackedLabel(_message.Message):
    __slots__ = ("x", "y", "text", "height", "rotation_deg", "justify", "color", "max_width", "runs", "group", "mirror", "width", "font_family", "kind", "ref_des")
    X_FIELD_NUMBER: _ClassVar[int]
    Y_FIELD_NUMBER: _ClassVar[int]
    TEXT_FIELD_NUMBER: _ClassVar[int]
    HEIGHT_FIELD_NUMBER: _ClassVar[int]
    ROTATION_DEG_FIELD_NUMBER: _ClassVar[int]
    JUSTIFY_FIELD_NUMBER: _ClassVar[int]
    COLOR_FIELD_NUMBER: _ClassVar[int]
    MAX_WIDTH_FIELD_NUMBER: _ClassVar[int]
    RUNS_FIELD_NUMBER: _ClassVar[int]
    GROUP_FIELD_NUMBER: _ClassVar[int]
    MIRROR_FIELD_NUMBER: _ClassVar[int]
    WIDTH_FIELD_NUMBER: _ClassVar[int]
    FONT_FAMILY_FIELD_NUMBER: _ClassVar[int]
    KIND_FIELD_NUMBER: _ClassVar[int]
    REF_DES_FIELD_NUMBER: _ClassVar[int]
    x: int
    y: int
    text: str
    height: int
    rotation_deg: int
    justify: str
    color: str
    max_width: int
    runs: _containers.RepeatedCompositeFieldContainer[TextRun]
    group: int
    mirror: bool
    width: int
    font_family: str
    kind: str
    ref_des: str
    def __init__(self, x: _Optional[int] = ..., y: _Optional[int] = ..., text: _Optional[str] = ..., height: _Optional[int] = ..., rotation_deg: _Optional[int] = ..., justify: _Optional[str] = ..., color: _Optional[str] = ..., max_width: _Optional[int] = ..., runs: _Optional[_Iterable[_Union[TextRun, _Mapping]]] = ..., group: _Optional[int] = ..., mirror: _Optional[bool] = ..., width: _Optional[int] = ..., font_family: _Optional[str] = ..., kind: _Optional[str] = ..., ref_des: _Optional[str] = ...) -> None: ...

class PackedImage(_message.Message):
    __slots__ = ("x", "y", "w", "h", "mime", "data", "rotation_deg", "mirror")
    X_FIELD_NUMBER: _ClassVar[int]
    Y_FIELD_NUMBER: _ClassVar[int]
    W_FIELD_NUMBER: _ClassVar[int]
    H_FIELD_NUMBER: _ClassVar[int]
    MIME_FIELD_NUMBER: _ClassVar[int]
    DATA_FIELD_NUMBER: _ClassVar[int]
    ROTATION_DEG_FIELD_NUMBER: _ClassVar[int]
    MIRROR_FIELD_NUMBER: _ClassVar[int]
    x: int
    y: int
    w: int
    h: int
    mime: str
    data: bytes
    rotation_deg: int
    mirror: bool
    def __init__(self, x: _Optional[int] = ..., y: _Optional[int] = ..., w: _Optional[int] = ..., h: _Optional[int] = ..., mime: _Optional[str] = ..., data: _Optional[bytes] = ..., rotation_deg: _Optional[int] = ..., mirror: _Optional[bool] = ...) -> None: ...

class PackedSheet(_message.Message):
    __slots__ = ("sheet_id", "layout_version", "origin_x", "origin_y", "vertices", "primitives", "font_family", "group_colors", "background_color", "images", "group_alphas", "key_columns", "label_columns", "units_per_mm", "layer", "runs", "label_runs")
    SHEET_ID_FIELD_NUMBER: _ClassVar[int]
    LAYOUT_VERSION_FIELD_NUMBER: _ClassVar[int]
    ORIGIN_X_FIELD_NUMBER: _ClassVar[int]
    ORIGIN_Y_FIELD_NUMBER: _ClassVar[int]
    VERTICES_FIELD_NUMBER: _ClassVar[int]
    PRIMITIVES_FIELD_NUMBER: _ClassVar[int]
    FONT_FAMILY_FIELD_NUMBER: _ClassVar[int]
    GROUP_COLORS_FIELD_NUMBER: _ClassVar[int]
    BACKGROUND_COLOR_FIELD_NUMBER: _ClassVar[int]
    IMAGES_FIELD_NUMBER: _ClassVar[int]
    GROUP_ALPHAS_FIELD_NUMBER: _ClassVar[int]
    KEY_COLUMNS_FIELD_NUMBER: _ClassVar[int]
    LABEL_COLUMNS_FIELD_NUMBER: _ClassVar[int]
    UNITS_PER_MM_FIELD_NUMBER: _ClassVar[int]
    LAYER_FIELD_NUMBER: _ClassVar[int]
    RUNS_FIELD_NUMBER: _ClassVar[int]
    LABEL_RUNS_FIELD_NUMBER: _ClassVar[int]
    sheet_id: str
    layout_version: int
    origin_x: int
    origin_y: int
    vertices: bytes
    primitives: bytes
    font_family: str
    group_colors: _containers.RepeatedScalarFieldContainer[str]
    background_color: str
    images: _containers.RepeatedCompositeFieldContainer[PackedImage]
    group_alphas: _containers.RepeatedScalarFieldContainer[float]
    key_columns: PackedKeys
    label_columns: PackedLabels
    units_per_mm: float
    layer: str
    runs: _containers.RepeatedCompositeFieldContainer[PackedRun]
    label_runs: _containers.RepeatedCompositeFieldContainer[PackedRun]
    def __init__(self, sheet_id: _Optional[str] = ..., layout_version: _Optional[int] = ..., origin_x: _Optional[int] = ..., origin_y: _Optional[int] = ..., vertices: _Optional[bytes] = ..., primitives: _Optional[bytes] = ..., font_family: _Optional[str] = ..., group_colors: _Optional[_Iterable[str]] = ..., background_color: _Optional[str] = ..., images: _Optional[_Iterable[_Union[PackedImage, _Mapping]]] = ..., group_alphas: _Optional[_Iterable[float]] = ..., key_columns: _Optional[_Union[PackedKeys, _Mapping]] = ..., label_columns: _Optional[_Union[PackedLabels, _Mapping]] = ..., units_per_mm: _Optional[float] = ..., layer: _Optional[str] = ..., runs: _Optional[_Iterable[_Union[PackedRun, _Mapping]]] = ..., label_runs: _Optional[_Iterable[_Union[PackedRun, _Mapping]]] = ...) -> None: ...

class SheetIndex(_message.Message):
    __slots__ = ("sheet_ids", "root", "wire_ids", "components", "pins", "nets", "buses", "drawn_nets", "placements")
    SHEET_IDS_FIELD_NUMBER: _ClassVar[int]
    ROOT_FIELD_NUMBER: _ClassVar[int]
    WIRE_IDS_FIELD_NUMBER: _ClassVar[int]
    COMPONENTS_FIELD_NUMBER: _ClassVar[int]
    PINS_FIELD_NUMBER: _ClassVar[int]
    NETS_FIELD_NUMBER: _ClassVar[int]
    BUSES_FIELD_NUMBER: _ClassVar[int]
    DRAWN_NETS_FIELD_NUMBER: _ClassVar[int]
    PLACEMENTS_FIELD_NUMBER: _ClassVar[int]
    sheet_ids: _containers.RepeatedScalarFieldContainer[str]
    root: str
    wire_ids: bool
    components: _containers.RepeatedCompositeFieldContainer[SheetIndexEntry]
    pins: _containers.RepeatedCompositeFieldContainer[SheetIndexPin]
    nets: _containers.RepeatedCompositeFieldContainer[SheetIndexEntry]
    buses: _containers.RepeatedCompositeFieldContainer[SheetIndexEntry]
    drawn_nets: _containers.RepeatedScalarFieldContainer[str]
    placements: _containers.RepeatedCompositeFieldContainer[SheetIndexPlacement]
    def __init__(self, sheet_ids: _Optional[_Iterable[str]] = ..., root: _Optional[str] = ..., wire_ids: _Optional[bool] = ..., components: _Optional[_Iterable[_Union[SheetIndexEntry, _Mapping]]] = ..., pins: _Optional[_Iterable[_Union[SheetIndexPin, _Mapping]]] = ..., nets: _Optional[_Iterable[_Union[SheetIndexEntry, _Mapping]]] = ..., buses: _Optional[_Iterable[_Union[SheetIndexEntry, _Mapping]]] = ..., drawn_nets: _Optional[_Iterable[str]] = ..., placements: _Optional[_Iterable[_Union[SheetIndexPlacement, _Mapping]]] = ...) -> None: ...

class SheetIndexPlacement(_message.Message):
    __slots__ = ("ref_des", "sheet", "x", "y")
    REF_DES_FIELD_NUMBER: _ClassVar[int]
    SHEET_FIELD_NUMBER: _ClassVar[int]
    X_FIELD_NUMBER: _ClassVar[int]
    Y_FIELD_NUMBER: _ClassVar[int]
    ref_des: str
    sheet: int
    x: int
    y: int
    def __init__(self, ref_des: _Optional[str] = ..., sheet: _Optional[int] = ..., x: _Optional[int] = ..., y: _Optional[int] = ...) -> None: ...

class SheetIndexEntry(_message.Message):
    __slots__ = ("key", "sheets")
    KEY_FIELD_NUMBER: _ClassVar[int]
    SHEETS_FIELD_NUMBER: _ClassVar[int]
    key: str
    sheets: _containers.RepeatedScalarFieldContainer[int]
    def __init__(self, key: _Optional[str] = ..., sheets: _Optional[_Iterable[int]] = ...) -> None: ...

class SheetIndexPin(_message.Message):
    __slots__ = ("ref_des", "pin", "sheets")
    REF_DES_FIELD_NUMBER: _ClassVar[int]
    PIN_FIELD_NUMBER: _ClassVar[int]
    SHEETS_FIELD_NUMBER: _ClassVar[int]
    ref_des: str
    pin: str
    sheets: _containers.RepeatedScalarFieldContainer[int]
    def __init__(self, ref_des: _Optional[str] = ..., pin: _Optional[str] = ..., sheets: _Optional[_Iterable[int]] = ...) -> None: ...

class PackedRun(_message.Message):
    __slots__ = ("start", "count")
    START_FIELD_NUMBER: _ClassVar[int]
    COUNT_FIELD_NUMBER: _ClassVar[int]
    start: int
    count: int
    def __init__(self, start: _Optional[int] = ..., count: _Optional[int] = ...) -> None: ...

class PackedKeys(_message.Message):
    __slots__ = ("strings", "records")
    STRINGS_FIELD_NUMBER: _ClassVar[int]
    RECORDS_FIELD_NUMBER: _ClassVar[int]
    strings: _containers.RepeatedScalarFieldContainer[str]
    records: bytes
    def __init__(self, strings: _Optional[_Iterable[str]] = ..., records: _Optional[bytes] = ...) -> None: ...

class PackedLabels(_message.Message):
    __slots__ = ("strings", "records", "runs", "fonts", "kinds", "ref_des")
    STRINGS_FIELD_NUMBER: _ClassVar[int]
    RECORDS_FIELD_NUMBER: _ClassVar[int]
    RUNS_FIELD_NUMBER: _ClassVar[int]
    FONTS_FIELD_NUMBER: _ClassVar[int]
    KINDS_FIELD_NUMBER: _ClassVar[int]
    REF_DES_FIELD_NUMBER: _ClassVar[int]
    strings: _containers.RepeatedScalarFieldContainer[str]
    records: bytes
    runs: _containers.RepeatedCompositeFieldContainer[PackedLabelRuns]
    fonts: _containers.RepeatedCompositeFieldContainer[PackedLabelFont]
    kinds: _containers.RepeatedScalarFieldContainer[int]
    ref_des: _containers.RepeatedScalarFieldContainer[int]
    def __init__(self, strings: _Optional[_Iterable[str]] = ..., records: _Optional[bytes] = ..., runs: _Optional[_Iterable[_Union[PackedLabelRuns, _Mapping]]] = ..., fonts: _Optional[_Iterable[_Union[PackedLabelFont, _Mapping]]] = ..., kinds: _Optional[_Iterable[int]] = ..., ref_des: _Optional[_Iterable[int]] = ...) -> None: ...

class PackedLabelFont(_message.Message):
    __slots__ = ("label", "font_family")
    LABEL_FIELD_NUMBER: _ClassVar[int]
    FONT_FAMILY_FIELD_NUMBER: _ClassVar[int]
    label: int
    font_family: str
    def __init__(self, label: _Optional[int] = ..., font_family: _Optional[str] = ...) -> None: ...

class PackedLabelRuns(_message.Message):
    __slots__ = ("label", "runs")
    LABEL_FIELD_NUMBER: _ClassVar[int]
    RUNS_FIELD_NUMBER: _ClassVar[int]
    label: int
    runs: _containers.RepeatedCompositeFieldContainer[TextRun]
    def __init__(self, label: _Optional[int] = ..., runs: _Optional[_Iterable[_Union[TextRun, _Mapping]]] = ...) -> None: ...

class PayloadStats(_message.Message):
    __slots__ = ("bytes", "vertices", "primitives", "labels")
    BYTES_FIELD_NUMBER: _ClassVar[int]
    VERTICES_FIELD_NUMBER: _ClassVar[int]
    PRIMITIVES_FIELD_NUMBER: _ClassVar[int]
    LABELS_FIELD_NUMBER: _ClassVar[int]
    bytes: int
    vertices: int
    primitives: int
    labels: int
    def __init__(self, bytes: _Optional[int] = ..., vertices: _Optional[int] = ..., primitives: _Optional[int] = ..., labels: _Optional[int] = ...) -> None: ...

class BoardLayerRow(_message.Message):
    __slots__ = ("name", "kind", "side", "color", "svg_selector", "groups", "thickness", "hidden_by_default")
    NAME_FIELD_NUMBER: _ClassVar[int]
    KIND_FIELD_NUMBER: _ClassVar[int]
    SIDE_FIELD_NUMBER: _ClassVar[int]
    COLOR_FIELD_NUMBER: _ClassVar[int]
    SVG_SELECTOR_FIELD_NUMBER: _ClassVar[int]
    GROUPS_FIELD_NUMBER: _ClassVar[int]
    THICKNESS_FIELD_NUMBER: _ClassVar[int]
    HIDDEN_BY_DEFAULT_FIELD_NUMBER: _ClassVar[int]
    name: str
    kind: str
    side: str
    color: str
    svg_selector: str
    groups: _containers.RepeatedScalarFieldContainer[int]
    thickness: str
    hidden_by_default: bool
    def __init__(self, name: _Optional[str] = ..., kind: _Optional[str] = ..., side: _Optional[str] = ..., color: _Optional[str] = ..., svg_selector: _Optional[str] = ..., groups: _Optional[_Iterable[int]] = ..., thickness: _Optional[str] = ..., hidden_by_default: _Optional[bool] = ...) -> None: ...

class BoardStackView(_message.Message):
    __slots__ = ("rows", "summary", "disagrees", "drills", "outline_tris", "units_per_mm", "bodies", "body_color", "default_body_color", "board_look", "total_mm")
    ROWS_FIELD_NUMBER: _ClassVar[int]
    SUMMARY_FIELD_NUMBER: _ClassVar[int]
    DISAGREES_FIELD_NUMBER: _ClassVar[int]
    DRILLS_FIELD_NUMBER: _ClassVar[int]
    OUTLINE_TRIS_FIELD_NUMBER: _ClassVar[int]
    UNITS_PER_MM_FIELD_NUMBER: _ClassVar[int]
    BODIES_FIELD_NUMBER: _ClassVar[int]
    BODY_COLOR_FIELD_NUMBER: _ClassVar[int]
    DEFAULT_BODY_COLOR_FIELD_NUMBER: _ClassVar[int]
    BOARD_LOOK_FIELD_NUMBER: _ClassVar[int]
    TOTAL_MM_FIELD_NUMBER: _ClassVar[int]
    rows: _containers.RepeatedCompositeFieldContainer[BoardStackRow]
    summary: str
    disagrees: bool
    drills: _containers.RepeatedCompositeFieldContainer[BoardDrillSpan]
    outline_tris: _containers.RepeatedScalarFieldContainer[float]
    units_per_mm: float
    bodies: _containers.RepeatedCompositeFieldContainer[BoardPartBody]
    body_color: str
    default_body_color: str
    board_look: BoardLook
    total_mm: float
    def __init__(self, rows: _Optional[_Iterable[_Union[BoardStackRow, _Mapping]]] = ..., summary: _Optional[str] = ..., disagrees: _Optional[bool] = ..., drills: _Optional[_Iterable[_Union[BoardDrillSpan, _Mapping]]] = ..., outline_tris: _Optional[_Iterable[float]] = ..., units_per_mm: _Optional[float] = ..., bodies: _Optional[_Iterable[_Union[BoardPartBody, _Mapping]]] = ..., body_color: _Optional[str] = ..., default_body_color: _Optional[str] = ..., board_look: _Optional[_Union[BoardLook, _Mapping]] = ..., total_mm: _Optional[float] = ...) -> None: ...

class BoardStackKeys(_message.Message):
    __slots__ = ("bodies", "drills")
    BODIES_FIELD_NUMBER: _ClassVar[int]
    DRILLS_FIELD_NUMBER: _ClassVar[int]
    bodies: _containers.RepeatedCompositeFieldContainer[BoardBodyKey]
    drills: _containers.RepeatedCompositeFieldContainer[BoardDrillNets]
    def __init__(self, bodies: _Optional[_Iterable[_Union[BoardBodyKey, _Mapping]]] = ..., drills: _Optional[_Iterable[_Union[BoardDrillNets, _Mapping]]] = ...) -> None: ...

class BoardBodyKey(_message.Message):
    __slots__ = ("part_class", "color")
    PART_CLASS_FIELD_NUMBER: _ClassVar[int]
    COLOR_FIELD_NUMBER: _ClassVar[int]
    part_class: str
    color: str
    def __init__(self, part_class: _Optional[str] = ..., color: _Optional[str] = ...) -> None: ...

class BoardDrillNets(_message.Message):
    __slots__ = ("net",)
    NET_FIELD_NUMBER: _ClassVar[int]
    net: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, net: _Optional[_Iterable[str]] = ...) -> None: ...

class BoardLook(_message.Message):
    __slots__ = ("mask", "mask_over_copper", "pad_finish", "silk")
    MASK_FIELD_NUMBER: _ClassVar[int]
    MASK_OVER_COPPER_FIELD_NUMBER: _ClassVar[int]
    PAD_FINISH_FIELD_NUMBER: _ClassVar[int]
    SILK_FIELD_NUMBER: _ClassVar[int]
    mask: str
    mask_over_copper: str
    pad_finish: str
    silk: str
    def __init__(self, mask: _Optional[str] = ..., mask_over_copper: _Optional[str] = ..., pad_finish: _Optional[str] = ..., silk: _Optional[str] = ...) -> None: ...

class BoardPartBody(_message.Message):
    __slots__ = ("ref_des", "side", "outline", "height_mm", "part_class", "color", "drawn_height_mm", "height_defaulted", "models")
    REF_DES_FIELD_NUMBER: _ClassVar[int]
    SIDE_FIELD_NUMBER: _ClassVar[int]
    OUTLINE_FIELD_NUMBER: _ClassVar[int]
    HEIGHT_MM_FIELD_NUMBER: _ClassVar[int]
    PART_CLASS_FIELD_NUMBER: _ClassVar[int]
    COLOR_FIELD_NUMBER: _ClassVar[int]
    DRAWN_HEIGHT_MM_FIELD_NUMBER: _ClassVar[int]
    HEIGHT_DEFAULTED_FIELD_NUMBER: _ClassVar[int]
    MODELS_FIELD_NUMBER: _ClassVar[int]
    ref_des: str
    side: str
    outline: _containers.RepeatedScalarFieldContainer[float]
    height_mm: float
    part_class: str
    color: str
    drawn_height_mm: float
    height_defaulted: bool
    models: _containers.RepeatedCompositeFieldContainer[BodyModel]
    def __init__(self, ref_des: _Optional[str] = ..., side: _Optional[str] = ..., outline: _Optional[_Iterable[float]] = ..., height_mm: _Optional[float] = ..., part_class: _Optional[str] = ..., color: _Optional[str] = ..., drawn_height_mm: _Optional[float] = ..., height_defaulted: _Optional[bool] = ..., models: _Optional[_Iterable[_Union[BodyModel, _Mapping]]] = ...) -> None: ...

class BodyModel(_message.Message):
    __slots__ = ("mesh", "transform")
    MESH_FIELD_NUMBER: _ClassVar[int]
    TRANSFORM_FIELD_NUMBER: _ClassVar[int]
    mesh: str
    transform: _containers.RepeatedScalarFieldContainer[float]
    def __init__(self, mesh: _Optional[str] = ..., transform: _Optional[_Iterable[float]] = ...) -> None: ...

class BoardDrillSpan(_message.Message):
    __slots__ = ("layer_from", "layer_to", "xy", "diameter", "net", "top_mm", "bottom_mm", "slot_length", "slot_deg")
    LAYER_FROM_FIELD_NUMBER: _ClassVar[int]
    LAYER_TO_FIELD_NUMBER: _ClassVar[int]
    XY_FIELD_NUMBER: _ClassVar[int]
    DIAMETER_FIELD_NUMBER: _ClassVar[int]
    NET_FIELD_NUMBER: _ClassVar[int]
    TOP_MM_FIELD_NUMBER: _ClassVar[int]
    BOTTOM_MM_FIELD_NUMBER: _ClassVar[int]
    SLOT_LENGTH_FIELD_NUMBER: _ClassVar[int]
    SLOT_DEG_FIELD_NUMBER: _ClassVar[int]
    layer_from: str
    layer_to: str
    xy: _containers.RepeatedScalarFieldContainer[float]
    diameter: _containers.RepeatedScalarFieldContainer[float]
    net: _containers.RepeatedScalarFieldContainer[str]
    top_mm: float
    bottom_mm: float
    slot_length: _containers.RepeatedScalarFieldContainer[float]
    slot_deg: _containers.RepeatedScalarFieldContainer[float]
    def __init__(self, layer_from: _Optional[str] = ..., layer_to: _Optional[str] = ..., xy: _Optional[_Iterable[float]] = ..., diameter: _Optional[_Iterable[float]] = ..., net: _Optional[_Iterable[str]] = ..., top_mm: _Optional[float] = ..., bottom_mm: _Optional[float] = ..., slot_length: _Optional[_Iterable[float]] = ..., slot_deg: _Optional[_Iterable[float]] = ...) -> None: ...

class BoardStackRow(_message.Message):
    __slots__ = ("name", "kind", "layer", "thickness", "thickness_mm", "material", "color", "top_mm", "bottom_mm", "thickness_defaulted", "supplied", "epsilon_r", "loss_tangent")
    NAME_FIELD_NUMBER: _ClassVar[int]
    KIND_FIELD_NUMBER: _ClassVar[int]
    LAYER_FIELD_NUMBER: _ClassVar[int]
    THICKNESS_FIELD_NUMBER: _ClassVar[int]
    THICKNESS_MM_FIELD_NUMBER: _ClassVar[int]
    MATERIAL_FIELD_NUMBER: _ClassVar[int]
    COLOR_FIELD_NUMBER: _ClassVar[int]
    TOP_MM_FIELD_NUMBER: _ClassVar[int]
    BOTTOM_MM_FIELD_NUMBER: _ClassVar[int]
    THICKNESS_DEFAULTED_FIELD_NUMBER: _ClassVar[int]
    SUPPLIED_FIELD_NUMBER: _ClassVar[int]
    EPSILON_R_FIELD_NUMBER: _ClassVar[int]
    LOSS_TANGENT_FIELD_NUMBER: _ClassVar[int]
    name: str
    kind: str
    layer: str
    thickness: str
    thickness_mm: float
    material: str
    color: str
    top_mm: float
    bottom_mm: float
    thickness_defaulted: bool
    supplied: _containers.RepeatedScalarFieldContainer[str]
    epsilon_r: float
    loss_tangent: float
    def __init__(self, name: _Optional[str] = ..., kind: _Optional[str] = ..., layer: _Optional[str] = ..., thickness: _Optional[str] = ..., thickness_mm: _Optional[float] = ..., material: _Optional[str] = ..., color: _Optional[str] = ..., top_mm: _Optional[float] = ..., bottom_mm: _Optional[float] = ..., thickness_defaulted: _Optional[bool] = ..., supplied: _Optional[_Iterable[str]] = ..., epsilon_r: _Optional[float] = ..., loss_tangent: _Optional[float] = ...) -> None: ...

class BoardFeature(_message.Message):
    __slots__ = ("kind", "layer", "net", "ref_des", "pin", "ax", "ay", "bx", "by", "cx", "cy", "width", "radius", "length", "size_x", "size_y", "rotation_deg", "shape", "drill", "lands", "from_layer", "to_layer", "area", "pour", "drill_slot", "corner_radius", "outline", "paths")
    class Kind(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
        __slots__ = ()
        KIND_UNSPECIFIED: _ClassVar[BoardFeature.Kind]
        KIND_TRACK: _ClassVar[BoardFeature.Kind]
        KIND_ARC: _ClassVar[BoardFeature.Kind]
        KIND_PAD: _ClassVar[BoardFeature.Kind]
        KIND_VIA: _ClassVar[BoardFeature.Kind]
        KIND_POUR: _ClassVar[BoardFeature.Kind]
        KIND_COURTYARD: _ClassVar[BoardFeature.Kind]
    KIND_UNSPECIFIED: BoardFeature.Kind
    KIND_TRACK: BoardFeature.Kind
    KIND_ARC: BoardFeature.Kind
    KIND_PAD: BoardFeature.Kind
    KIND_VIA: BoardFeature.Kind
    KIND_POUR: BoardFeature.Kind
    KIND_COURTYARD: BoardFeature.Kind
    KIND_FIELD_NUMBER: _ClassVar[int]
    LAYER_FIELD_NUMBER: _ClassVar[int]
    NET_FIELD_NUMBER: _ClassVar[int]
    REF_DES_FIELD_NUMBER: _ClassVar[int]
    PIN_FIELD_NUMBER: _ClassVar[int]
    AX_FIELD_NUMBER: _ClassVar[int]
    AY_FIELD_NUMBER: _ClassVar[int]
    BX_FIELD_NUMBER: _ClassVar[int]
    BY_FIELD_NUMBER: _ClassVar[int]
    CX_FIELD_NUMBER: _ClassVar[int]
    CY_FIELD_NUMBER: _ClassVar[int]
    WIDTH_FIELD_NUMBER: _ClassVar[int]
    RADIUS_FIELD_NUMBER: _ClassVar[int]
    LENGTH_FIELD_NUMBER: _ClassVar[int]
    SIZE_X_FIELD_NUMBER: _ClassVar[int]
    SIZE_Y_FIELD_NUMBER: _ClassVar[int]
    ROTATION_DEG_FIELD_NUMBER: _ClassVar[int]
    SHAPE_FIELD_NUMBER: _ClassVar[int]
    DRILL_FIELD_NUMBER: _ClassVar[int]
    LANDS_FIELD_NUMBER: _ClassVar[int]
    FROM_LAYER_FIELD_NUMBER: _ClassVar[int]
    TO_LAYER_FIELD_NUMBER: _ClassVar[int]
    AREA_FIELD_NUMBER: _ClassVar[int]
    POUR_FIELD_NUMBER: _ClassVar[int]
    DRILL_SLOT_FIELD_NUMBER: _ClassVar[int]
    CORNER_RADIUS_FIELD_NUMBER: _ClassVar[int]
    OUTLINE_FIELD_NUMBER: _ClassVar[int]
    PATHS_FIELD_NUMBER: _ClassVar[int]
    kind: BoardFeature.Kind
    layer: str
    net: str
    ref_des: str
    pin: str
    ax: int
    ay: int
    bx: int
    by: int
    cx: int
    cy: int
    width: int
    radius: float
    length: float
    size_x: int
    size_y: int
    rotation_deg: float
    shape: str
    drill: int
    lands: _containers.RepeatedCompositeFieldContainer[ViaLand]
    from_layer: str
    to_layer: str
    area: float
    pour: _geom_board_pb2.CopperShape
    drill_slot: _geom_board_pb2.DrillSlot
    corner_radius: int
    outline: _containers.RepeatedCompositeFieldContainer[_geom_pb2.Point]
    paths: _containers.RepeatedCompositeFieldContainer[_geom_pb2.Polyline]
    def __init__(self, kind: _Optional[_Union[BoardFeature.Kind, str]] = ..., layer: _Optional[str] = ..., net: _Optional[str] = ..., ref_des: _Optional[str] = ..., pin: _Optional[str] = ..., ax: _Optional[int] = ..., ay: _Optional[int] = ..., bx: _Optional[int] = ..., by: _Optional[int] = ..., cx: _Optional[int] = ..., cy: _Optional[int] = ..., width: _Optional[int] = ..., radius: _Optional[float] = ..., length: _Optional[float] = ..., size_x: _Optional[int] = ..., size_y: _Optional[int] = ..., rotation_deg: _Optional[float] = ..., shape: _Optional[str] = ..., drill: _Optional[int] = ..., lands: _Optional[_Iterable[_Union[ViaLand, _Mapping]]] = ..., from_layer: _Optional[str] = ..., to_layer: _Optional[str] = ..., area: _Optional[float] = ..., pour: _Optional[_Union[_geom_board_pb2.CopperShape, _Mapping]] = ..., drill_slot: _Optional[_Union[_geom_board_pb2.DrillSlot, _Mapping]] = ..., corner_radius: _Optional[int] = ..., outline: _Optional[_Iterable[_Union[_geom_pb2.Point, _Mapping]]] = ..., paths: _Optional[_Iterable[_Union[_geom_pb2.Polyline, _Mapping]]] = ...) -> None: ...

class ViaLand(_message.Message):
    __slots__ = ("layer", "size")
    LAYER_FIELD_NUMBER: _ClassVar[int]
    SIZE_FIELD_NUMBER: _ClassVar[int]
    layer: str
    size: int
    def __init__(self, layer: _Optional[str] = ..., size: _Optional[int] = ...) -> None: ...
