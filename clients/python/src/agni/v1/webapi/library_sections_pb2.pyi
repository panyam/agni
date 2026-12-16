from agni.v1.config import bom_pb2 as _bom_pb2
from agni.v1.webapi import libraries_pb2 as _libraries_pb2
from google.protobuf import empty_pb2 as _empty_pb2
from google.protobuf import field_mask_pb2 as _field_mask_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class LibraryBomMapping(_message.Message):
    __slots__ = ("name", "mapping")
    NAME_FIELD_NUMBER: _ClassVar[int]
    MAPPING_FIELD_NUMBER: _ClassVar[int]
    name: str
    mapping: _bom_pb2.BomMapping
    def __init__(self, name: _Optional[str] = ..., mapping: _Optional[_Union[_bom_pb2.BomMapping, _Mapping]] = ...) -> None: ...

class GetBomMappingRequest(_message.Message):
    __slots__ = ("name", "draft")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    name: str
    draft: str
    def __init__(self, name: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class BatchGetBomMappingsRequest(_message.Message):
    __slots__ = ("names",)
    NAMES_FIELD_NUMBER: _ClassVar[int]
    names: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, names: _Optional[_Iterable[str]] = ...) -> None: ...

class BatchGetBomMappingsResponse(_message.Message):
    __slots__ = ("bom_mappings",)
    BOM_MAPPINGS_FIELD_NUMBER: _ClassVar[int]
    bom_mappings: _containers.RepeatedCompositeFieldContainer[LibraryBomMapping]
    def __init__(self, bom_mappings: _Optional[_Iterable[_Union[LibraryBomMapping, _Mapping]]] = ...) -> None: ...

class UpdateBomMappingRequest(_message.Message):
    __slots__ = ("bom_mapping", "update_mask", "draft")
    BOM_MAPPING_FIELD_NUMBER: _ClassVar[int]
    UPDATE_MASK_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    bom_mapping: LibraryBomMapping
    update_mask: _field_mask_pb2.FieldMask
    draft: str
    def __init__(self, bom_mapping: _Optional[_Union[LibraryBomMapping, _Mapping]] = ..., update_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ..., draft: _Optional[str] = ...) -> None: ...

class BatchGetLibraryAssignmentsRequest(_message.Message):
    __slots__ = ("parent", "names", "draft")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    NAMES_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    parent: str
    names: _containers.RepeatedScalarFieldContainer[str]
    draft: str
    def __init__(self, parent: _Optional[str] = ..., names: _Optional[_Iterable[str]] = ..., draft: _Optional[str] = ...) -> None: ...

class BatchGetLibraryAssignmentsResponse(_message.Message):
    __slots__ = ("assignments",)
    ASSIGNMENTS_FIELD_NUMBER: _ClassVar[int]
    assignments: _containers.RepeatedCompositeFieldContainer[_libraries_pb2.LibraryAssignment]
    def __init__(self, assignments: _Optional[_Iterable[_Union[_libraries_pb2.LibraryAssignment, _Mapping]]] = ...) -> None: ...

class CreateLibraryAssignmentRequest(_message.Message):
    __slots__ = ("parent", "assignment_id", "assignment", "draft")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    ASSIGNMENT_ID_FIELD_NUMBER: _ClassVar[int]
    ASSIGNMENT_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    parent: str
    assignment_id: str
    assignment: _libraries_pb2.LibraryAssignment
    draft: str
    def __init__(self, parent: _Optional[str] = ..., assignment_id: _Optional[str] = ..., assignment: _Optional[_Union[_libraries_pb2.LibraryAssignment, _Mapping]] = ..., draft: _Optional[str] = ...) -> None: ...

class UpdateLibraryAssignmentRequest(_message.Message):
    __slots__ = ("assignment", "update_mask", "draft", "allow_missing")
    ASSIGNMENT_FIELD_NUMBER: _ClassVar[int]
    UPDATE_MASK_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    ALLOW_MISSING_FIELD_NUMBER: _ClassVar[int]
    assignment: _libraries_pb2.LibraryAssignment
    update_mask: _field_mask_pb2.FieldMask
    draft: str
    allow_missing: bool
    def __init__(self, assignment: _Optional[_Union[_libraries_pb2.LibraryAssignment, _Mapping]] = ..., update_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ..., draft: _Optional[str] = ..., allow_missing: _Optional[bool] = ...) -> None: ...

class DeleteLibraryAssignmentRequest(_message.Message):
    __slots__ = ("name", "draft")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    name: str
    draft: str
    def __init__(self, name: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class BatchUpdateLibraryAssignmentsRequest(_message.Message):
    __slots__ = ("parent", "draft", "requests")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    REQUESTS_FIELD_NUMBER: _ClassVar[int]
    parent: str
    draft: str
    requests: _containers.RepeatedCompositeFieldContainer[UpdateLibraryAssignmentRequest]
    def __init__(self, parent: _Optional[str] = ..., draft: _Optional[str] = ..., requests: _Optional[_Iterable[_Union[UpdateLibraryAssignmentRequest, _Mapping]]] = ...) -> None: ...

class BatchUpdateLibraryAssignmentsResponse(_message.Message):
    __slots__ = ("assignments",)
    ASSIGNMENTS_FIELD_NUMBER: _ClassVar[int]
    assignments: _containers.RepeatedCompositeFieldContainer[_libraries_pb2.LibraryAssignment]
    def __init__(self, assignments: _Optional[_Iterable[_Union[_libraries_pb2.LibraryAssignment, _Mapping]]] = ...) -> None: ...

class BatchGetLibraryKeysRequest(_message.Message):
    __slots__ = ("parent", "names", "draft")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    NAMES_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    parent: str
    names: _containers.RepeatedScalarFieldContainer[str]
    draft: str
    def __init__(self, parent: _Optional[str] = ..., names: _Optional[_Iterable[str]] = ..., draft: _Optional[str] = ...) -> None: ...

class BatchGetLibraryKeysResponse(_message.Message):
    __slots__ = ("keys",)
    KEYS_FIELD_NUMBER: _ClassVar[int]
    keys: _containers.RepeatedCompositeFieldContainer[_libraries_pb2.LibraryKey]
    def __init__(self, keys: _Optional[_Iterable[_Union[_libraries_pb2.LibraryKey, _Mapping]]] = ...) -> None: ...

class CreateLibraryKeyRequest(_message.Message):
    __slots__ = ("parent", "key_id", "key", "draft")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    KEY_ID_FIELD_NUMBER: _ClassVar[int]
    KEY_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    parent: str
    key_id: str
    key: _libraries_pb2.LibraryKey
    draft: str
    def __init__(self, parent: _Optional[str] = ..., key_id: _Optional[str] = ..., key: _Optional[_Union[_libraries_pb2.LibraryKey, _Mapping]] = ..., draft: _Optional[str] = ...) -> None: ...

class UpdateLibraryKeyRequest(_message.Message):
    __slots__ = ("key", "update_mask", "draft", "allow_missing")
    KEY_FIELD_NUMBER: _ClassVar[int]
    UPDATE_MASK_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    ALLOW_MISSING_FIELD_NUMBER: _ClassVar[int]
    key: _libraries_pb2.LibraryKey
    update_mask: _field_mask_pb2.FieldMask
    draft: str
    allow_missing: bool
    def __init__(self, key: _Optional[_Union[_libraries_pb2.LibraryKey, _Mapping]] = ..., update_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ..., draft: _Optional[str] = ..., allow_missing: _Optional[bool] = ...) -> None: ...

class DeleteLibraryKeyRequest(_message.Message):
    __slots__ = ("name", "draft")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    name: str
    draft: str
    def __init__(self, name: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class BatchUpdateLibraryKeysRequest(_message.Message):
    __slots__ = ("parent", "draft", "requests")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    REQUESTS_FIELD_NUMBER: _ClassVar[int]
    parent: str
    draft: str
    requests: _containers.RepeatedCompositeFieldContainer[UpdateLibraryKeyRequest]
    def __init__(self, parent: _Optional[str] = ..., draft: _Optional[str] = ..., requests: _Optional[_Iterable[_Union[UpdateLibraryKeyRequest, _Mapping]]] = ...) -> None: ...

class BatchUpdateLibraryKeysResponse(_message.Message):
    __slots__ = ("keys",)
    KEYS_FIELD_NUMBER: _ClassVar[int]
    keys: _containers.RepeatedCompositeFieldContainer[_libraries_pb2.LibraryKey]
    def __init__(self, keys: _Optional[_Iterable[_Union[_libraries_pb2.LibraryKey, _Mapping]]] = ...) -> None: ...
