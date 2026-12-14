from agni.v1.param import param_pb2 as _param_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class ResolutionSource(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    RESOLUTION_SOURCE_UNSPECIFIED: _ClassVar[ResolutionSource]
    RESOLUTION_SOURCE_CACHE: _ClassVar[ResolutionSource]
    RESOLUTION_SOURCE_RECIPE: _ClassVar[ResolutionSource]
    RESOLUTION_SOURCE_NEEDS_PERSON: _ClassVar[ResolutionSource]
    RESOLUTION_SOURCE_UNRESOLVED: _ClassVar[ResolutionSource]
RESOLUTION_SOURCE_UNSPECIFIED: ResolutionSource
RESOLUTION_SOURCE_CACHE: ResolutionSource
RESOLUTION_SOURCE_RECIPE: ResolutionSource
RESOLUTION_SOURCE_NEEDS_PERSON: ResolutionSource
RESOLUTION_SOURCE_UNRESOLVED: ResolutionSource

class BatchGetPartSpecsRequest(_message.Message):
    __slots__ = ("mpns",)
    MPNS_FIELD_NUMBER: _ClassVar[int]
    mpns: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, mpns: _Optional[_Iterable[str]] = ...) -> None: ...

class BatchGetPartSpecsResponse(_message.Message):
    __slots__ = ("specs", "generation")
    SPECS_FIELD_NUMBER: _ClassVar[int]
    GENERATION_FIELD_NUMBER: _ClassVar[int]
    specs: _containers.RepeatedCompositeFieldContainer[_param_pb2.PartSpec]
    generation: int
    def __init__(self, specs: _Optional[_Iterable[_Union[_param_pb2.PartSpec, _Mapping]]] = ..., generation: _Optional[int] = ...) -> None: ...

class GetGenerationRequest(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class GetGenerationResponse(_message.Message):
    __slots__ = ("generation",)
    GENERATION_FIELD_NUMBER: _ClassVar[int]
    generation: int
    def __init__(self, generation: _Optional[int] = ...) -> None: ...

class ResolvePartSpecsRequest(_message.Message):
    __slots__ = ("mpns", "symbols")
    MPNS_FIELD_NUMBER: _ClassVar[int]
    SYMBOLS_FIELD_NUMBER: _ClassVar[int]
    mpns: _containers.RepeatedScalarFieldContainer[str]
    symbols: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, mpns: _Optional[_Iterable[str]] = ..., symbols: _Optional[_Iterable[str]] = ...) -> None: ...

class ResolvePartSpecsResponse(_message.Message):
    __slots__ = ("specs", "generation", "resolutions")
    SPECS_FIELD_NUMBER: _ClassVar[int]
    GENERATION_FIELD_NUMBER: _ClassVar[int]
    RESOLUTIONS_FIELD_NUMBER: _ClassVar[int]
    specs: _containers.RepeatedCompositeFieldContainer[_param_pb2.PartSpec]
    generation: int
    resolutions: _containers.RepeatedCompositeFieldContainer[Resolution]
    def __init__(self, specs: _Optional[_Iterable[_Union[_param_pb2.PartSpec, _Mapping]]] = ..., generation: _Optional[int] = ..., resolutions: _Optional[_Iterable[_Union[Resolution, _Mapping]]] = ...) -> None: ...

class Resolution(_message.Message):
    __slots__ = ("mpn", "symbol", "source", "document")
    MPN_FIELD_NUMBER: _ClassVar[int]
    SYMBOL_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    DOCUMENT_FIELD_NUMBER: _ClassVar[int]
    mpn: str
    symbol: str
    source: ResolutionSource
    document: str
    def __init__(self, mpn: _Optional[str] = ..., symbol: _Optional[str] = ..., source: _Optional[_Union[ResolutionSource, str]] = ..., document: _Optional[str] = ...) -> None: ...
