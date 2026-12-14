from agni.v1.param import param_pb2 as _param_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class ListPartSpecsRequest(_message.Message):
    __slots__ = ("page_size", "page_token")
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    page_size: int
    page_token: str
    def __init__(self, page_size: _Optional[int] = ..., page_token: _Optional[str] = ...) -> None: ...

class ListPartSpecsResponse(_message.Message):
    __slots__ = ("specs", "next_page_token", "generation")
    SPECS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    GENERATION_FIELD_NUMBER: _ClassVar[int]
    specs: _containers.RepeatedCompositeFieldContainer[_param_pb2.PartSpec]
    next_page_token: str
    generation: int
    def __init__(self, specs: _Optional[_Iterable[_Union[_param_pb2.PartSpec, _Mapping]]] = ..., next_page_token: _Optional[str] = ..., generation: _Optional[int] = ...) -> None: ...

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
    __slots__ = ("mpn", "symbol", "source", "document", "manufacturer")
    MPN_FIELD_NUMBER: _ClassVar[int]
    SYMBOL_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    DOCUMENT_FIELD_NUMBER: _ClassVar[int]
    MANUFACTURER_FIELD_NUMBER: _ClassVar[int]
    mpn: str
    symbol: str
    source: _param_pb2.ResolutionSource
    document: str
    manufacturer: str
    def __init__(self, mpn: _Optional[str] = ..., symbol: _Optional[str] = ..., source: _Optional[_Union[_param_pb2.ResolutionSource, str]] = ..., document: _Optional[str] = ..., manufacturer: _Optional[str] = ...) -> None: ...
