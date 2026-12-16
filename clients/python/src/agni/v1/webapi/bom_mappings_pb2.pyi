import datetime

from agni.v1.config import bom_pb2 as _bom_pb2
from google.protobuf import empty_pb2 as _empty_pb2
from google.protobuf import field_mask_pb2 as _field_mask_pb2
from google.protobuf import timestamp_pb2 as _timestamp_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class BomMapping(_message.Message):
    __slots__ = ("name", "title", "mapping", "hash", "update_time")
    NAME_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    MAPPING_FIELD_NUMBER: _ClassVar[int]
    HASH_FIELD_NUMBER: _ClassVar[int]
    UPDATE_TIME_FIELD_NUMBER: _ClassVar[int]
    name: str
    title: str
    mapping: _bom_pb2.BomMapping
    hash: str
    update_time: _timestamp_pb2.Timestamp
    def __init__(self, name: _Optional[str] = ..., title: _Optional[str] = ..., mapping: _Optional[_Union[_bom_pb2.BomMapping, _Mapping]] = ..., hash: _Optional[str] = ..., update_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class CreateBomMappingRequest(_message.Message):
    __slots__ = ("bom_mapping_id", "bom_mapping")
    BOM_MAPPING_ID_FIELD_NUMBER: _ClassVar[int]
    BOM_MAPPING_FIELD_NUMBER: _ClassVar[int]
    bom_mapping_id: str
    bom_mapping: BomMapping
    def __init__(self, bom_mapping_id: _Optional[str] = ..., bom_mapping: _Optional[_Union[BomMapping, _Mapping]] = ...) -> None: ...

class GetBomMappingRequest(_message.Message):
    __slots__ = ("name", "draft")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    name: str
    draft: str
    def __init__(self, name: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class ListBomMappingsRequest(_message.Message):
    __slots__ = ("page_size", "page_token")
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    page_size: int
    page_token: str
    def __init__(self, page_size: _Optional[int] = ..., page_token: _Optional[str] = ...) -> None: ...

class ListBomMappingsResponse(_message.Message):
    __slots__ = ("bom_mappings", "next_page_token")
    BOM_MAPPINGS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    bom_mappings: _containers.RepeatedCompositeFieldContainer[BomMapping]
    next_page_token: str
    def __init__(self, bom_mappings: _Optional[_Iterable[_Union[BomMapping, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class BatchGetBomMappingsRequest(_message.Message):
    __slots__ = ("names",)
    NAMES_FIELD_NUMBER: _ClassVar[int]
    names: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, names: _Optional[_Iterable[str]] = ...) -> None: ...

class BatchGetBomMappingsResponse(_message.Message):
    __slots__ = ("bom_mappings",)
    BOM_MAPPINGS_FIELD_NUMBER: _ClassVar[int]
    bom_mappings: _containers.RepeatedCompositeFieldContainer[BomMapping]
    def __init__(self, bom_mappings: _Optional[_Iterable[_Union[BomMapping, _Mapping]]] = ...) -> None: ...

class UpdateBomMappingRequest(_message.Message):
    __slots__ = ("bom_mapping", "update_mask", "draft")
    BOM_MAPPING_FIELD_NUMBER: _ClassVar[int]
    UPDATE_MASK_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    bom_mapping: BomMapping
    update_mask: _field_mask_pb2.FieldMask
    draft: str
    def __init__(self, bom_mapping: _Optional[_Union[BomMapping, _Mapping]] = ..., update_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ..., draft: _Optional[str] = ...) -> None: ...

class DeleteBomMappingRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...
