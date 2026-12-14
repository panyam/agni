from protokit.core.v1 import options_pb2 as _options_pb2
from agni.v1.geom import geom_pb2 as _geom_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class BoardGeometry(_message.Message):
    __slots__ = ("design_ref", "unit_nm", "layers", "outline", "placements", "nets", "zones", "texts", "graphics", "padstacks", "stackup", "unread_models", "read_notes", "prov")
    DESIGN_REF_FIELD_NUMBER: _ClassVar[int]
    UNIT_NM_FIELD_NUMBER: _ClassVar[int]
    LAYERS_FIELD_NUMBER: _ClassVar[int]
    OUTLINE_FIELD_NUMBER: _ClassVar[int]
    PLACEMENTS_FIELD_NUMBER: _ClassVar[int]
    NETS_FIELD_NUMBER: _ClassVar[int]
    ZONES_FIELD_NUMBER: _ClassVar[int]
    TEXTS_FIELD_NUMBER: _ClassVar[int]
    GRAPHICS_FIELD_NUMBER: _ClassVar[int]
    PADSTACKS_FIELD_NUMBER: _ClassVar[int]
    STACKUP_FIELD_NUMBER: _ClassVar[int]
    UNREAD_MODELS_FIELD_NUMBER: _ClassVar[int]
    READ_NOTES_FIELD_NUMBER: _ClassVar[int]
    PROV_FIELD_NUMBER: _ClassVar[int]
    design_ref: str
    unit_nm: int
    layers: _containers.RepeatedCompositeFieldContainer[BoardLayer]
    outline: BoardOutline
    placements: _containers.RepeatedCompositeFieldContainer[ComponentPlacement]
    nets: _containers.RepeatedCompositeFieldContainer[NetCopper]
    zones: _containers.RepeatedCompositeFieldContainer[Zone]
    texts: _containers.RepeatedCompositeFieldContainer[BoardText]
    graphics: _containers.RepeatedCompositeFieldContainer[BoardGraphic]
    padstacks: _containers.RepeatedCompositeFieldContainer[Padstack]
    stackup: Stackup
    unread_models: _containers.RepeatedCompositeFieldContainer[UnreadModel]
    read_notes: _containers.RepeatedCompositeFieldContainer[ReadNote]
    prov: _geom_pb2.Provenance
    def __init__(self, design_ref: _Optional[str] = ..., unit_nm: _Optional[int] = ..., layers: _Optional[_Iterable[_Union[BoardLayer, _Mapping]]] = ..., outline: _Optional[_Union[BoardOutline, _Mapping]] = ..., placements: _Optional[_Iterable[_Union[ComponentPlacement, _Mapping]]] = ..., nets: _Optional[_Iterable[_Union[NetCopper, _Mapping]]] = ..., zones: _Optional[_Iterable[_Union[Zone, _Mapping]]] = ..., texts: _Optional[_Iterable[_Union[BoardText, _Mapping]]] = ..., graphics: _Optional[_Iterable[_Union[BoardGraphic, _Mapping]]] = ..., padstacks: _Optional[_Iterable[_Union[Padstack, _Mapping]]] = ..., stackup: _Optional[_Union[Stackup, _Mapping]] = ..., unread_models: _Optional[_Iterable[_Union[UnreadModel, _Mapping]]] = ..., read_notes: _Optional[_Iterable[_Union[ReadNote, _Mapping]]] = ..., prov: _Optional[_Union[_geom_pb2.Provenance, _Mapping]] = ...) -> None: ...

class BoardText(_message.Message):
    __slots__ = ("text", "at", "rotation_deg", "height", "layer", "mirror", "justify", "ref_des", "kind", "font", "thickness")
    TEXT_FIELD_NUMBER: _ClassVar[int]
    AT_FIELD_NUMBER: _ClassVar[int]
    ROTATION_DEG_FIELD_NUMBER: _ClassVar[int]
    HEIGHT_FIELD_NUMBER: _ClassVar[int]
    LAYER_FIELD_NUMBER: _ClassVar[int]
    MIRROR_FIELD_NUMBER: _ClassVar[int]
    JUSTIFY_FIELD_NUMBER: _ClassVar[int]
    REF_DES_FIELD_NUMBER: _ClassVar[int]
    KIND_FIELD_NUMBER: _ClassVar[int]
    FONT_FIELD_NUMBER: _ClassVar[int]
    THICKNESS_FIELD_NUMBER: _ClassVar[int]
    text: str
    at: _geom_pb2.Point
    rotation_deg: float
    height: int
    layer: str
    mirror: bool
    justify: str
    ref_des: str
    kind: str
    font: str
    thickness: int
    def __init__(self, text: _Optional[str] = ..., at: _Optional[_Union[_geom_pb2.Point, _Mapping]] = ..., rotation_deg: _Optional[float] = ..., height: _Optional[int] = ..., layer: _Optional[str] = ..., mirror: _Optional[bool] = ..., justify: _Optional[str] = ..., ref_des: _Optional[str] = ..., kind: _Optional[str] = ..., font: _Optional[str] = ..., thickness: _Optional[int] = ...) -> None: ...

class BoardGraphic(_message.Message):
    __slots__ = ("shape", "layer", "ref_des", "width", "holes")
    SHAPE_FIELD_NUMBER: _ClassVar[int]
    LAYER_FIELD_NUMBER: _ClassVar[int]
    REF_DES_FIELD_NUMBER: _ClassVar[int]
    WIDTH_FIELD_NUMBER: _ClassVar[int]
    HOLES_FIELD_NUMBER: _ClassVar[int]
    shape: _geom_pb2.Shape
    layer: str
    ref_des: str
    width: int
    holes: _containers.RepeatedCompositeFieldContainer[_geom_pb2.Polyline]
    def __init__(self, shape: _Optional[_Union[_geom_pb2.Shape, _Mapping]] = ..., layer: _Optional[str] = ..., ref_des: _Optional[str] = ..., width: _Optional[int] = ..., holes: _Optional[_Iterable[_Union[_geom_pb2.Polyline, _Mapping]]] = ...) -> None: ...

class BoardLayer(_message.Message):
    __slots__ = ("number", "name", "kind")
    NUMBER_FIELD_NUMBER: _ClassVar[int]
    NAME_FIELD_NUMBER: _ClassVar[int]
    KIND_FIELD_NUMBER: _ClassVar[int]
    number: int
    name: str
    kind: str
    def __init__(self, number: _Optional[int] = ..., name: _Optional[str] = ..., kind: _Optional[str] = ...) -> None: ...

class Stackup(_message.Message):
    __slots__ = ("layers", "thickness")
    LAYERS_FIELD_NUMBER: _ClassVar[int]
    THICKNESS_FIELD_NUMBER: _ClassVar[int]
    layers: _containers.RepeatedCompositeFieldContainer[StackLayer]
    thickness: int
    def __init__(self, layers: _Optional[_Iterable[_Union[StackLayer, _Mapping]]] = ..., thickness: _Optional[int] = ...) -> None: ...

class StackLayer(_message.Message):
    __slots__ = ("name", "kind", "layer", "thickness", "material", "dielectric_type", "epsilon_r", "loss_tangent", "supplied")
    NAME_FIELD_NUMBER: _ClassVar[int]
    KIND_FIELD_NUMBER: _ClassVar[int]
    LAYER_FIELD_NUMBER: _ClassVar[int]
    THICKNESS_FIELD_NUMBER: _ClassVar[int]
    MATERIAL_FIELD_NUMBER: _ClassVar[int]
    DIELECTRIC_TYPE_FIELD_NUMBER: _ClassVar[int]
    EPSILON_R_FIELD_NUMBER: _ClassVar[int]
    LOSS_TANGENT_FIELD_NUMBER: _ClassVar[int]
    SUPPLIED_FIELD_NUMBER: _ClassVar[int]
    name: str
    kind: str
    layer: str
    thickness: int
    material: str
    dielectric_type: str
    epsilon_r: float
    loss_tangent: float
    supplied: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, name: _Optional[str] = ..., kind: _Optional[str] = ..., layer: _Optional[str] = ..., thickness: _Optional[int] = ..., material: _Optional[str] = ..., dielectric_type: _Optional[str] = ..., epsilon_r: _Optional[float] = ..., loss_tangent: _Optional[float] = ..., supplied: _Optional[_Iterable[str]] = ...) -> None: ...

class BoardOutline(_message.Message):
    __slots__ = ("paths",)
    PATHS_FIELD_NUMBER: _ClassVar[int]
    paths: _containers.RepeatedCompositeFieldContainer[_geom_pb2.Polyline]
    def __init__(self, paths: _Optional[_Iterable[_Union[_geom_pb2.Polyline, _Mapping]]] = ...) -> None: ...

class UnreadModel(_message.Message):
    __slots__ = ("path", "reason", "parts")
    PATH_FIELD_NUMBER: _ClassVar[int]
    REASON_FIELD_NUMBER: _ClassVar[int]
    PARTS_FIELD_NUMBER: _ClassVar[int]
    path: str
    reason: str
    parts: int
    def __init__(self, path: _Optional[str] = ..., reason: _Optional[str] = ..., parts: _Optional[int] = ...) -> None: ...

class ReadNote(_message.Message):
    __slots__ = ("file", "line", "field", "value", "reason")
    FILE_FIELD_NUMBER: _ClassVar[int]
    LINE_FIELD_NUMBER: _ClassVar[int]
    FIELD_FIELD_NUMBER: _ClassVar[int]
    VALUE_FIELD_NUMBER: _ClassVar[int]
    REASON_FIELD_NUMBER: _ClassVar[int]
    file: str
    line: int
    field: str
    value: str
    reason: str
    def __init__(self, file: _Optional[str] = ..., line: _Optional[int] = ..., field: _Optional[str] = ..., value: _Optional[str] = ..., reason: _Optional[str] = ...) -> None: ...

class ComponentPlacement(_message.Message):
    __slots__ = ("ref_des", "at", "rotation_deg", "layer", "pads", "mirror", "height", "model_instances", "openings", "prov")
    REF_DES_FIELD_NUMBER: _ClassVar[int]
    AT_FIELD_NUMBER: _ClassVar[int]
    ROTATION_DEG_FIELD_NUMBER: _ClassVar[int]
    LAYER_FIELD_NUMBER: _ClassVar[int]
    PADS_FIELD_NUMBER: _ClassVar[int]
    MIRROR_FIELD_NUMBER: _ClassVar[int]
    HEIGHT_FIELD_NUMBER: _ClassVar[int]
    MODEL_INSTANCES_FIELD_NUMBER: _ClassVar[int]
    OPENINGS_FIELD_NUMBER: _ClassVar[int]
    PROV_FIELD_NUMBER: _ClassVar[int]
    ref_des: str
    at: _geom_pb2.Point
    rotation_deg: float
    layer: str
    pads: _containers.RepeatedCompositeFieldContainer[Pad]
    mirror: bool
    height: int
    model_instances: _containers.RepeatedCompositeFieldContainer[ModelInstance]
    openings: _containers.RepeatedCompositeFieldContainer[Pad]
    prov: _geom_pb2.Provenance
    def __init__(self, ref_des: _Optional[str] = ..., at: _Optional[_Union[_geom_pb2.Point, _Mapping]] = ..., rotation_deg: _Optional[float] = ..., layer: _Optional[str] = ..., pads: _Optional[_Iterable[_Union[Pad, _Mapping]]] = ..., mirror: _Optional[bool] = ..., height: _Optional[int] = ..., model_instances: _Optional[_Iterable[_Union[ModelInstance, _Mapping]]] = ..., openings: _Optional[_Iterable[_Union[Pad, _Mapping]]] = ..., prov: _Optional[_Union[_geom_pb2.Provenance, _Mapping]] = ...) -> None: ...

class ModelInstance(_message.Message):
    __slots__ = ("mesh", "transform")
    MESH_FIELD_NUMBER: _ClassVar[int]
    TRANSFORM_FIELD_NUMBER: _ClassVar[int]
    mesh: str
    transform: _containers.RepeatedScalarFieldContainer[float]
    def __init__(self, mesh: _Optional[str] = ..., transform: _Optional[_Iterable[float]] = ...) -> None: ...

class ModelMesh(_message.Message):
    __slots__ = ("key", "parts", "source_triangles")
    KEY_FIELD_NUMBER: _ClassVar[int]
    PARTS_FIELD_NUMBER: _ClassVar[int]
    SOURCE_TRIANGLES_FIELD_NUMBER: _ClassVar[int]
    key: str
    parts: _containers.RepeatedCompositeFieldContainer[MeshPart]
    source_triangles: int
    def __init__(self, key: _Optional[str] = ..., parts: _Optional[_Iterable[_Union[MeshPart, _Mapping]]] = ..., source_triangles: _Optional[int] = ...) -> None: ...

class MeshPart(_message.Message):
    __slots__ = ("positions", "indices", "rgba")
    POSITIONS_FIELD_NUMBER: _ClassVar[int]
    INDICES_FIELD_NUMBER: _ClassVar[int]
    RGBA_FIELD_NUMBER: _ClassVar[int]
    positions: _containers.RepeatedScalarFieldContainer[float]
    indices: _containers.RepeatedScalarFieldContainer[int]
    rgba: int
    def __init__(self, positions: _Optional[_Iterable[float]] = ..., indices: _Optional[_Iterable[int]] = ..., rgba: _Optional[int] = ...) -> None: ...

class Pad(_message.Message):
    __slots__ = ("number", "at", "rotation_deg", "size", "shape", "layers", "drill", "net", "padstack", "drill_slot", "chamfer", "round_ratio", "mask_margin", "paste_margin")
    NUMBER_FIELD_NUMBER: _ClassVar[int]
    AT_FIELD_NUMBER: _ClassVar[int]
    ROTATION_DEG_FIELD_NUMBER: _ClassVar[int]
    SIZE_FIELD_NUMBER: _ClassVar[int]
    SHAPE_FIELD_NUMBER: _ClassVar[int]
    LAYERS_FIELD_NUMBER: _ClassVar[int]
    DRILL_FIELD_NUMBER: _ClassVar[int]
    NET_FIELD_NUMBER: _ClassVar[int]
    PADSTACK_FIELD_NUMBER: _ClassVar[int]
    DRILL_SLOT_FIELD_NUMBER: _ClassVar[int]
    CHAMFER_FIELD_NUMBER: _ClassVar[int]
    ROUND_RATIO_FIELD_NUMBER: _ClassVar[int]
    MASK_MARGIN_FIELD_NUMBER: _ClassVar[int]
    PASTE_MARGIN_FIELD_NUMBER: _ClassVar[int]
    number: str
    at: _geom_pb2.Point
    rotation_deg: float
    size: _geom_pb2.Point
    shape: str
    layers: _containers.RepeatedScalarFieldContainer[str]
    drill: int
    net: str
    padstack: str
    drill_slot: DrillSlot
    chamfer: Chamfer
    round_ratio: float
    mask_margin: int
    paste_margin: _geom_pb2.Point
    def __init__(self, number: _Optional[str] = ..., at: _Optional[_Union[_geom_pb2.Point, _Mapping]] = ..., rotation_deg: _Optional[float] = ..., size: _Optional[_Union[_geom_pb2.Point, _Mapping]] = ..., shape: _Optional[str] = ..., layers: _Optional[_Iterable[str]] = ..., drill: _Optional[int] = ..., net: _Optional[str] = ..., padstack: _Optional[str] = ..., drill_slot: _Optional[_Union[DrillSlot, _Mapping]] = ..., chamfer: _Optional[_Union[Chamfer, _Mapping]] = ..., round_ratio: _Optional[float] = ..., mask_margin: _Optional[int] = ..., paste_margin: _Optional[_Union[_geom_pb2.Point, _Mapping]] = ...) -> None: ...

class Chamfer(_message.Message):
    __slots__ = ("ratio", "corners")
    RATIO_FIELD_NUMBER: _ClassVar[int]
    CORNERS_FIELD_NUMBER: _ClassVar[int]
    ratio: float
    corners: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, ratio: _Optional[float] = ..., corners: _Optional[_Iterable[str]] = ...) -> None: ...

class DrillSlot(_message.Message):
    __slots__ = ("length", "rotation_deg")
    LENGTH_FIELD_NUMBER: _ClassVar[int]
    ROTATION_DEG_FIELD_NUMBER: _ClassVar[int]
    length: int
    rotation_deg: float
    def __init__(self, length: _Optional[int] = ..., rotation_deg: _Optional[float] = ...) -> None: ...

class Padstack(_message.Message):
    __slots__ = ("id", "name", "layers")
    ID_FIELD_NUMBER: _ClassVar[int]
    NAME_FIELD_NUMBER: _ClassVar[int]
    LAYERS_FIELD_NUMBER: _ClassVar[int]
    id: str
    name: str
    layers: _containers.RepeatedCompositeFieldContainer[PadstackLayer]
    def __init__(self, id: _Optional[str] = ..., name: _Optional[str] = ..., layers: _Optional[_Iterable[_Union[PadstackLayer, _Mapping]]] = ...) -> None: ...

class PadstackLayer(_message.Message):
    __slots__ = ("layer", "pad", "thermal", "antipad")
    LAYER_FIELD_NUMBER: _ClassVar[int]
    PAD_FIELD_NUMBER: _ClassVar[int]
    THERMAL_FIELD_NUMBER: _ClassVar[int]
    ANTIPAD_FIELD_NUMBER: _ClassVar[int]
    layer: str
    pad: PadShape
    thermal: PadShape
    antipad: PadShape
    def __init__(self, layer: _Optional[str] = ..., pad: _Optional[_Union[PadShape, _Mapping]] = ..., thermal: _Optional[_Union[PadShape, _Mapping]] = ..., antipad: _Optional[_Union[PadShape, _Mapping]] = ...) -> None: ...

class PadShape(_message.Message):
    __slots__ = ("shape", "size", "offset", "outline", "chamfer", "round_ratio")
    SHAPE_FIELD_NUMBER: _ClassVar[int]
    SIZE_FIELD_NUMBER: _ClassVar[int]
    OFFSET_FIELD_NUMBER: _ClassVar[int]
    OUTLINE_FIELD_NUMBER: _ClassVar[int]
    CHAMFER_FIELD_NUMBER: _ClassVar[int]
    ROUND_RATIO_FIELD_NUMBER: _ClassVar[int]
    shape: str
    size: _geom_pb2.Point
    offset: _geom_pb2.Point
    outline: _containers.RepeatedCompositeFieldContainer[_geom_pb2.Point]
    chamfer: Chamfer
    round_ratio: float
    def __init__(self, shape: _Optional[str] = ..., size: _Optional[_Union[_geom_pb2.Point, _Mapping]] = ..., offset: _Optional[_Union[_geom_pb2.Point, _Mapping]] = ..., outline: _Optional[_Iterable[_Union[_geom_pb2.Point, _Mapping]]] = ..., chamfer: _Optional[_Union[Chamfer, _Mapping]] = ..., round_ratio: _Optional[float] = ...) -> None: ...

class NetCopper(_message.Message):
    __slots__ = ("net", "segments", "vias", "shapes")
    NET_FIELD_NUMBER: _ClassVar[int]
    SEGMENTS_FIELD_NUMBER: _ClassVar[int]
    VIAS_FIELD_NUMBER: _ClassVar[int]
    SHAPES_FIELD_NUMBER: _ClassVar[int]
    net: str
    segments: _containers.RepeatedCompositeFieldContainer[TrackSegment]
    vias: _containers.RepeatedCompositeFieldContainer[Via]
    shapes: _containers.RepeatedCompositeFieldContainer[CopperShape]
    def __init__(self, net: _Optional[str] = ..., segments: _Optional[_Iterable[_Union[TrackSegment, _Mapping]]] = ..., vias: _Optional[_Iterable[_Union[Via, _Mapping]]] = ..., shapes: _Optional[_Iterable[_Union[CopperShape, _Mapping]]] = ...) -> None: ...

class CopperShape(_message.Message):
    __slots__ = ("layer", "outline", "holes")
    LAYER_FIELD_NUMBER: _ClassVar[int]
    OUTLINE_FIELD_NUMBER: _ClassVar[int]
    HOLES_FIELD_NUMBER: _ClassVar[int]
    layer: str
    outline: _geom_pb2.Polyline
    holes: _containers.RepeatedCompositeFieldContainer[_geom_pb2.Polyline]
    def __init__(self, layer: _Optional[str] = ..., outline: _Optional[_Union[_geom_pb2.Polyline, _Mapping]] = ..., holes: _Optional[_Iterable[_Union[_geom_pb2.Polyline, _Mapping]]] = ...) -> None: ...

class TrackSegment(_message.Message):
    __slots__ = ("a", "b", "width", "layer", "mid")
    A_FIELD_NUMBER: _ClassVar[int]
    B_FIELD_NUMBER: _ClassVar[int]
    WIDTH_FIELD_NUMBER: _ClassVar[int]
    LAYER_FIELD_NUMBER: _ClassVar[int]
    MID_FIELD_NUMBER: _ClassVar[int]
    a: _geom_pb2.Point
    b: _geom_pb2.Point
    width: int
    layer: str
    mid: _geom_pb2.Point
    def __init__(self, a: _Optional[_Union[_geom_pb2.Point, _Mapping]] = ..., b: _Optional[_Union[_geom_pb2.Point, _Mapping]] = ..., width: _Optional[int] = ..., layer: _Optional[str] = ..., mid: _Optional[_Union[_geom_pb2.Point, _Mapping]] = ...) -> None: ...

class Via(_message.Message):
    __slots__ = ("at", "size", "drill", "layer_from", "layer_to", "padstack", "drill_slot", "mask_layers", "mask_margin")
    AT_FIELD_NUMBER: _ClassVar[int]
    SIZE_FIELD_NUMBER: _ClassVar[int]
    DRILL_FIELD_NUMBER: _ClassVar[int]
    LAYER_FROM_FIELD_NUMBER: _ClassVar[int]
    LAYER_TO_FIELD_NUMBER: _ClassVar[int]
    PADSTACK_FIELD_NUMBER: _ClassVar[int]
    DRILL_SLOT_FIELD_NUMBER: _ClassVar[int]
    MASK_LAYERS_FIELD_NUMBER: _ClassVar[int]
    MASK_MARGIN_FIELD_NUMBER: _ClassVar[int]
    at: _geom_pb2.Point
    size: int
    drill: int
    layer_from: str
    layer_to: str
    padstack: str
    drill_slot: DrillSlot
    mask_layers: _containers.RepeatedScalarFieldContainer[str]
    mask_margin: int
    def __init__(self, at: _Optional[_Union[_geom_pb2.Point, _Mapping]] = ..., size: _Optional[int] = ..., drill: _Optional[int] = ..., layer_from: _Optional[str] = ..., layer_to: _Optional[str] = ..., padstack: _Optional[str] = ..., drill_slot: _Optional[_Union[DrillSlot, _Mapping]] = ..., mask_layers: _Optional[_Iterable[str]] = ..., mask_margin: _Optional[int] = ...) -> None: ...

class Zone(_message.Message):
    __slots__ = ("net", "layer", "outline")
    NET_FIELD_NUMBER: _ClassVar[int]
    LAYER_FIELD_NUMBER: _ClassVar[int]
    OUTLINE_FIELD_NUMBER: _ClassVar[int]
    net: str
    layer: str
    outline: _geom_pb2.Polyline
    def __init__(self, net: _Optional[str] = ..., layer: _Optional[str] = ..., outline: _Optional[_Union[_geom_pb2.Polyline, _Mapping]] = ...) -> None: ...

class AnalysisSegment(_message.Message):
    __slots__ = ("a", "b", "width", "run", "seq")
    A_FIELD_NUMBER: _ClassVar[int]
    B_FIELD_NUMBER: _ClassVar[int]
    WIDTH_FIELD_NUMBER: _ClassVar[int]
    RUN_FIELD_NUMBER: _ClassVar[int]
    SEQ_FIELD_NUMBER: _ClassVar[int]
    a: _geom_pb2.Point
    b: _geom_pb2.Point
    width: int
    run: float
    seq: int
    def __init__(self, a: _Optional[_Union[_geom_pb2.Point, _Mapping]] = ..., b: _Optional[_Union[_geom_pb2.Point, _Mapping]] = ..., width: _Optional[int] = ..., run: _Optional[float] = ..., seq: _Optional[int] = ...) -> None: ...

class AnalysisShape(_message.Message):
    __slots__ = ("shape", "seq")
    SHAPE_FIELD_NUMBER: _ClassVar[int]
    SEQ_FIELD_NUMBER: _ClassVar[int]
    shape: CopperShape
    seq: int
    def __init__(self, shape: _Optional[_Union[CopperShape, _Mapping]] = ..., seq: _Optional[int] = ...) -> None: ...

class LayerNetCopper(_message.Message):
    __slots__ = ("net", "segments", "shapes")
    NET_FIELD_NUMBER: _ClassVar[int]
    SEGMENTS_FIELD_NUMBER: _ClassVar[int]
    SHAPES_FIELD_NUMBER: _ClassVar[int]
    net: str
    segments: _containers.RepeatedCompositeFieldContainer[AnalysisSegment]
    shapes: _containers.RepeatedCompositeFieldContainer[AnalysisShape]
    def __init__(self, net: _Optional[str] = ..., segments: _Optional[_Iterable[_Union[AnalysisSegment, _Mapping]]] = ..., shapes: _Optional[_Iterable[_Union[AnalysisShape, _Mapping]]] = ...) -> None: ...

class BoardLayerCopper(_message.Message):
    __slots__ = ("layer", "nets")
    LAYER_FIELD_NUMBER: _ClassVar[int]
    NETS_FIELD_NUMBER: _ClassVar[int]
    layer: str
    nets: _containers.RepeatedCompositeFieldContainer[LayerNetCopper]
    def __init__(self, layer: _Optional[str] = ..., nets: _Optional[_Iterable[_Union[LayerNetCopper, _Mapping]]] = ...) -> None: ...

class NetVias(_message.Message):
    __slots__ = ("net", "vias")
    NET_FIELD_NUMBER: _ClassVar[int]
    VIAS_FIELD_NUMBER: _ClassVar[int]
    net: str
    vias: _containers.RepeatedCompositeFieldContainer[Via]
    def __init__(self, net: _Optional[str] = ..., vias: _Optional[_Iterable[_Union[Via, _Mapping]]] = ...) -> None: ...

class BoardDrills(_message.Message):
    __slots__ = ("nets",)
    NETS_FIELD_NUMBER: _ClassVar[int]
    nets: _containers.RepeatedCompositeFieldContainer[NetVias]
    def __init__(self, nets: _Optional[_Iterable[_Union[NetVias, _Mapping]]] = ...) -> None: ...

class BoardNetEntry(_message.Message):
    __slots__ = ("net", "layers", "copper")
    NET_FIELD_NUMBER: _ClassVar[int]
    LAYERS_FIELD_NUMBER: _ClassVar[int]
    COPPER_FIELD_NUMBER: _ClassVar[int]
    net: str
    layers: _containers.RepeatedScalarFieldContainer[str]
    copper: bool
    def __init__(self, net: _Optional[str] = ..., layers: _Optional[_Iterable[str]] = ..., copper: _Optional[bool] = ...) -> None: ...

class BoardNetIndex(_message.Message):
    __slots__ = ("nets", "zones", "layers")
    NETS_FIELD_NUMBER: _ClassVar[int]
    ZONES_FIELD_NUMBER: _ClassVar[int]
    LAYERS_FIELD_NUMBER: _ClassVar[int]
    nets: _containers.RepeatedCompositeFieldContainer[BoardNetEntry]
    zones: _containers.RepeatedCompositeFieldContainer[Zone]
    layers: _containers.RepeatedCompositeFieldContainer[BoardLayer]
    def __init__(self, nets: _Optional[_Iterable[_Union[BoardNetEntry, _Mapping]]] = ..., zones: _Optional[_Iterable[_Union[Zone, _Mapping]]] = ..., layers: _Optional[_Iterable[_Union[BoardLayer, _Mapping]]] = ...) -> None: ...

class BoardPlacements(_message.Message):
    __slots__ = ("placements",)
    PLACEMENTS_FIELD_NUMBER: _ClassVar[int]
    placements: _containers.RepeatedCompositeFieldContainer[ComponentPlacement]
    def __init__(self, placements: _Optional[_Iterable[_Union[ComponentPlacement, _Mapping]]] = ...) -> None: ...
