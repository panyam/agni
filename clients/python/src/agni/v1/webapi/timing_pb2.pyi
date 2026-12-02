from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class RequestTiming(_message.Message):
    __slots__ = ("procedure", "total_micros", "stages", "lookups", "rules", "rules_evaluated", "plans", "tiled_shapes")
    PROCEDURE_FIELD_NUMBER: _ClassVar[int]
    TOTAL_MICROS_FIELD_NUMBER: _ClassVar[int]
    STAGES_FIELD_NUMBER: _ClassVar[int]
    LOOKUPS_FIELD_NUMBER: _ClassVar[int]
    RULES_FIELD_NUMBER: _ClassVar[int]
    RULES_EVALUATED_FIELD_NUMBER: _ClassVar[int]
    PLANS_FIELD_NUMBER: _ClassVar[int]
    TILED_SHAPES_FIELD_NUMBER: _ClassVar[int]
    procedure: str
    total_micros: int
    stages: _containers.RepeatedCompositeFieldContainer[TimedStage]
    lookups: _containers.RepeatedCompositeFieldContainer[CacheLookup]
    rules: _containers.RepeatedCompositeFieldContainer[RuleTiming]
    rules_evaluated: int
    plans: _containers.RepeatedCompositeFieldContainer[QueryPlan]
    tiled_shapes: _containers.RepeatedCompositeFieldContainer[TiledShape]
    def __init__(self, procedure: _Optional[str] = ..., total_micros: _Optional[int] = ..., stages: _Optional[_Iterable[_Union[TimedStage, _Mapping]]] = ..., lookups: _Optional[_Iterable[_Union[CacheLookup, _Mapping]]] = ..., rules: _Optional[_Iterable[_Union[RuleTiming, _Mapping]]] = ..., rules_evaluated: _Optional[int] = ..., plans: _Optional[_Iterable[_Union[QueryPlan, _Mapping]]] = ..., tiled_shapes: _Optional[_Iterable[_Union[TiledShape, _Mapping]]] = ...) -> None: ...

class TimedStage(_message.Message):
    __slots__ = ("name", "start_micros", "micros", "sys_bytes", "heap_bytes")
    NAME_FIELD_NUMBER: _ClassVar[int]
    START_MICROS_FIELD_NUMBER: _ClassVar[int]
    MICROS_FIELD_NUMBER: _ClassVar[int]
    SYS_BYTES_FIELD_NUMBER: _ClassVar[int]
    HEAP_BYTES_FIELD_NUMBER: _ClassVar[int]
    name: str
    start_micros: int
    micros: int
    sys_bytes: int
    heap_bytes: int
    def __init__(self, name: _Optional[str] = ..., start_micros: _Optional[int] = ..., micros: _Optional[int] = ..., sys_bytes: _Optional[int] = ..., heap_bytes: _Optional[int] = ...) -> None: ...

class CacheLookup(_message.Message):
    __slots__ = ("layer", "source")
    LAYER_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    layer: str
    source: str
    def __init__(self, layer: _Optional[str] = ..., source: _Optional[str] = ...) -> None: ...

class RuleTiming(_message.Message):
    __slots__ = ("rule", "micros", "alloc_bytes")
    RULE_FIELD_NUMBER: _ClassVar[int]
    MICROS_FIELD_NUMBER: _ClassVar[int]
    ALLOC_BYTES_FIELD_NUMBER: _ClassVar[int]
    rule: str
    micros: int
    alloc_bytes: int
    def __init__(self, rule: _Optional[str] = ..., micros: _Optional[int] = ..., alloc_bytes: _Optional[int] = ...) -> None: ...

class QueryPlan(_message.Message):
    __slots__ = ("query", "plan")
    QUERY_FIELD_NUMBER: _ClassVar[int]
    PLAN_FIELD_NUMBER: _ClassVar[int]
    query: str
    plan: str
    def __init__(self, query: _Optional[str] = ..., plan: _Optional[str] = ...) -> None: ...

class TiledShape(_message.Message):
    __slots__ = ("layer", "net", "vertices", "holes", "cells", "largest_cell", "uncut", "slit_pairs", "micros")
    LAYER_FIELD_NUMBER: _ClassVar[int]
    NET_FIELD_NUMBER: _ClassVar[int]
    VERTICES_FIELD_NUMBER: _ClassVar[int]
    HOLES_FIELD_NUMBER: _ClassVar[int]
    CELLS_FIELD_NUMBER: _ClassVar[int]
    LARGEST_CELL_FIELD_NUMBER: _ClassVar[int]
    UNCUT_FIELD_NUMBER: _ClassVar[int]
    SLIT_PAIRS_FIELD_NUMBER: _ClassVar[int]
    MICROS_FIELD_NUMBER: _ClassVar[int]
    layer: str
    net: str
    vertices: int
    holes: int
    cells: int
    largest_cell: int
    uncut: int
    slit_pairs: int
    micros: int
    def __init__(self, layer: _Optional[str] = ..., net: _Optional[str] = ..., vertices: _Optional[int] = ..., holes: _Optional[int] = ..., cells: _Optional[int] = ..., largest_cell: _Optional[int] = ..., uncut: _Optional[int] = ..., slit_pairs: _Optional[int] = ..., micros: _Optional[int] = ...) -> None: ...
