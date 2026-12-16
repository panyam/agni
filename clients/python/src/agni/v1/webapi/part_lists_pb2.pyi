import datetime

from agni.v1.ir import ir_pb2 as _ir_pb2
from google.protobuf import empty_pb2 as _empty_pb2
from google.protobuf import field_mask_pb2 as _field_mask_pb2
from google.protobuf import timestamp_pb2 as _timestamp_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class PartList(_message.Message):
    __slots__ = ("name", "title", "hash", "update_time")
    NAME_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    HASH_FIELD_NUMBER: _ClassVar[int]
    UPDATE_TIME_FIELD_NUMBER: _ClassVar[int]
    name: str
    title: str
    hash: str
    update_time: _timestamp_pb2.Timestamp
    def __init__(self, name: _Optional[str] = ..., title: _Optional[str] = ..., hash: _Optional[str] = ..., update_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class CreatePartListRequest(_message.Message):
    __slots__ = ("part_list_id", "part_list", "parts")
    PART_LIST_ID_FIELD_NUMBER: _ClassVar[int]
    PART_LIST_FIELD_NUMBER: _ClassVar[int]
    PARTS_FIELD_NUMBER: _ClassVar[int]
    part_list_id: str
    part_list: PartList
    parts: _containers.RepeatedCompositeFieldContainer[_ir_pb2.ApprovedPart]
    def __init__(self, part_list_id: _Optional[str] = ..., part_list: _Optional[_Union[PartList, _Mapping]] = ..., parts: _Optional[_Iterable[_Union[_ir_pb2.ApprovedPart, _Mapping]]] = ...) -> None: ...

class GetPartListRequest(_message.Message):
    __slots__ = ("name", "draft")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    name: str
    draft: str
    def __init__(self, name: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class ListPartListsRequest(_message.Message):
    __slots__ = ("page_size", "page_token")
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    page_size: int
    page_token: str
    def __init__(self, page_size: _Optional[int] = ..., page_token: _Optional[str] = ...) -> None: ...

class ListPartListsResponse(_message.Message):
    __slots__ = ("part_lists", "next_page_token")
    PART_LISTS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    part_lists: _containers.RepeatedCompositeFieldContainer[PartList]
    next_page_token: str
    def __init__(self, part_lists: _Optional[_Iterable[_Union[PartList, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class BatchGetPartListsRequest(_message.Message):
    __slots__ = ("names",)
    NAMES_FIELD_NUMBER: _ClassVar[int]
    names: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, names: _Optional[_Iterable[str]] = ...) -> None: ...

class BatchGetPartListsResponse(_message.Message):
    __slots__ = ("part_lists",)
    PART_LISTS_FIELD_NUMBER: _ClassVar[int]
    part_lists: _containers.RepeatedCompositeFieldContainer[PartList]
    def __init__(self, part_lists: _Optional[_Iterable[_Union[PartList, _Mapping]]] = ...) -> None: ...

class DeletePartListRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class ApprovedPart(_message.Message):
    __slots__ = ("name", "part")
    NAME_FIELD_NUMBER: _ClassVar[int]
    PART_FIELD_NUMBER: _ClassVar[int]
    name: str
    part: _ir_pb2.ApprovedPart
    def __init__(self, name: _Optional[str] = ..., part: _Optional[_Union[_ir_pb2.ApprovedPart, _Mapping]] = ...) -> None: ...

class GetApprovedPartRequest(_message.Message):
    __slots__ = ("name", "draft")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    name: str
    draft: str
    def __init__(self, name: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class ListApprovedPartsRequest(_message.Message):
    __slots__ = ("parent", "page_size", "page_token", "draft")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    parent: str
    page_size: int
    page_token: str
    draft: str
    def __init__(self, parent: _Optional[str] = ..., page_size: _Optional[int] = ..., page_token: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class ListApprovedPartsResponse(_message.Message):
    __slots__ = ("approved_parts", "next_page_token")
    APPROVED_PARTS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    approved_parts: _containers.RepeatedCompositeFieldContainer[ApprovedPart]
    next_page_token: str
    def __init__(self, approved_parts: _Optional[_Iterable[_Union[ApprovedPart, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class BatchGetApprovedPartsRequest(_message.Message):
    __slots__ = ("parent", "names", "draft")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    NAMES_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    parent: str
    names: _containers.RepeatedScalarFieldContainer[str]
    draft: str
    def __init__(self, parent: _Optional[str] = ..., names: _Optional[_Iterable[str]] = ..., draft: _Optional[str] = ...) -> None: ...

class BatchGetApprovedPartsResponse(_message.Message):
    __slots__ = ("approved_parts",)
    APPROVED_PARTS_FIELD_NUMBER: _ClassVar[int]
    approved_parts: _containers.RepeatedCompositeFieldContainer[ApprovedPart]
    def __init__(self, approved_parts: _Optional[_Iterable[_Union[ApprovedPart, _Mapping]]] = ...) -> None: ...

class CreateApprovedPartRequest(_message.Message):
    __slots__ = ("parent", "approved_part_id", "approved_part", "draft")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    APPROVED_PART_ID_FIELD_NUMBER: _ClassVar[int]
    APPROVED_PART_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    parent: str
    approved_part_id: str
    approved_part: ApprovedPart
    draft: str
    def __init__(self, parent: _Optional[str] = ..., approved_part_id: _Optional[str] = ..., approved_part: _Optional[_Union[ApprovedPart, _Mapping]] = ..., draft: _Optional[str] = ...) -> None: ...

class UpdateApprovedPartRequest(_message.Message):
    __slots__ = ("approved_part", "update_mask", "draft", "allow_missing")
    APPROVED_PART_FIELD_NUMBER: _ClassVar[int]
    UPDATE_MASK_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    ALLOW_MISSING_FIELD_NUMBER: _ClassVar[int]
    approved_part: ApprovedPart
    update_mask: _field_mask_pb2.FieldMask
    draft: str
    allow_missing: bool
    def __init__(self, approved_part: _Optional[_Union[ApprovedPart, _Mapping]] = ..., update_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ..., draft: _Optional[str] = ..., allow_missing: _Optional[bool] = ...) -> None: ...

class DeleteApprovedPartRequest(_message.Message):
    __slots__ = ("name", "draft")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    name: str
    draft: str
    def __init__(self, name: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class BatchUpdateApprovedPartsRequest(_message.Message):
    __slots__ = ("parent", "draft", "requests")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    REQUESTS_FIELD_NUMBER: _ClassVar[int]
    parent: str
    draft: str
    requests: _containers.RepeatedCompositeFieldContainer[UpdateApprovedPartRequest]
    def __init__(self, parent: _Optional[str] = ..., draft: _Optional[str] = ..., requests: _Optional[_Iterable[_Union[UpdateApprovedPartRequest, _Mapping]]] = ...) -> None: ...

class BatchUpdateApprovedPartsResponse(_message.Message):
    __slots__ = ("approved_parts",)
    APPROVED_PARTS_FIELD_NUMBER: _ClassVar[int]
    approved_parts: _containers.RepeatedCompositeFieldContainer[ApprovedPart]
    def __init__(self, approved_parts: _Optional[_Iterable[_Union[ApprovedPart, _Mapping]]] = ...) -> None: ...
