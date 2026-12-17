import datetime

from agni.v1.config import naming_pb2 as _naming_pb2
from agni.v1.ir import ir_pb2 as _ir_pb2
from agni.v1.webapi import tables_pb2 as _tables_pb2
from google.protobuf import empty_pb2 as _empty_pb2
from google.protobuf import field_mask_pb2 as _field_mask_pb2
from google.protobuf import timestamp_pb2 as _timestamp_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class LexiconSource(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    LEXICON_SOURCE_UNSPECIFIED: _ClassVar[LexiconSource]
    LEXICON_SOURCE_BUILTIN: _ClassVar[LexiconSource]
    LEXICON_SOURCE_SERVER: _ClassVar[LexiconSource]
    LEXICON_SOURCE_PROJECT: _ClassVar[LexiconSource]
    LEXICON_SOURCE_DESIGN: _ClassVar[LexiconSource]
    LEXICON_SOURCE_REQUEST: _ClassVar[LexiconSource]
    LEXICON_SOURCE_LIBRARY: _ClassVar[LexiconSource]
LEXICON_SOURCE_UNSPECIFIED: LexiconSource
LEXICON_SOURCE_BUILTIN: LexiconSource
LEXICON_SOURCE_SERVER: LexiconSource
LEXICON_SOURCE_PROJECT: LexiconSource
LEXICON_SOURCE_DESIGN: LexiconSource
LEXICON_SOURCE_REQUEST: LexiconSource
LEXICON_SOURCE_LIBRARY: LexiconSource

class LexiconEntry(_message.Message):
    __slots__ = ("vocabulary", "kind", "value", "source", "convention", "replaced")
    VOCABULARY_FIELD_NUMBER: _ClassVar[int]
    KIND_FIELD_NUMBER: _ClassVar[int]
    VALUE_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    CONVENTION_FIELD_NUMBER: _ClassVar[int]
    REPLACED_FIELD_NUMBER: _ClassVar[int]
    vocabulary: str
    kind: str
    value: str
    source: LexiconSource
    convention: str
    replaced: bool
    def __init__(self, vocabulary: _Optional[str] = ..., kind: _Optional[str] = ..., value: _Optional[str] = ..., source: _Optional[_Union[LexiconSource, str]] = ..., convention: _Optional[str] = ..., replaced: _Optional[bool] = ...) -> None: ...

class GetEffectiveLexiconRequest(_message.Message):
    __slots__ = ("snapshot", "candidate", "maker_misses")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    CANDIDATE_FIELD_NUMBER: _ClassVar[int]
    MAKER_MISSES_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    candidate: _naming_pb2.NamingConvention
    maker_misses: bool
    def __init__(self, snapshot: _Optional[str] = ..., candidate: _Optional[_Union[_naming_pb2.NamingConvention, _Mapping]] = ..., maker_misses: _Optional[bool] = ...) -> None: ...

class MakerMiss(_message.Message):
    __slots__ = ("mpn", "part_maker", "datasheet_makers", "ref_des")
    MPN_FIELD_NUMBER: _ClassVar[int]
    PART_MAKER_FIELD_NUMBER: _ClassVar[int]
    DATASHEET_MAKERS_FIELD_NUMBER: _ClassVar[int]
    REF_DES_FIELD_NUMBER: _ClassVar[int]
    mpn: str
    part_maker: str
    datasheet_makers: _containers.RepeatedScalarFieldContainer[str]
    ref_des: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, mpn: _Optional[str] = ..., part_maker: _Optional[str] = ..., datasheet_makers: _Optional[_Iterable[str]] = ..., ref_des: _Optional[_Iterable[str]] = ...) -> None: ...

class GetEffectiveLexiconResponse(_message.Message):
    __slots__ = ("entries", "effective", "convention", "maker_misses")
    ENTRIES_FIELD_NUMBER: _ClassVar[int]
    EFFECTIVE_FIELD_NUMBER: _ClassVar[int]
    CONVENTION_FIELD_NUMBER: _ClassVar[int]
    MAKER_MISSES_FIELD_NUMBER: _ClassVar[int]
    entries: _containers.RepeatedCompositeFieldContainer[LexiconEntry]
    effective: _naming_pb2.NamingLexicon
    convention: _naming_pb2.NamingConvention
    maker_misses: _containers.RepeatedCompositeFieldContainer[MakerMiss]
    def __init__(self, entries: _Optional[_Iterable[_Union[LexiconEntry, _Mapping]]] = ..., effective: _Optional[_Union[_naming_pb2.NamingLexicon, _Mapping]] = ..., convention: _Optional[_Union[_naming_pb2.NamingConvention, _Mapping]] = ..., maker_misses: _Optional[_Iterable[_Union[MakerMiss, _Mapping]]] = ...) -> None: ...

class ExplainNetRequest(_message.Message):
    __slots__ = ("snapshot", "net")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    NET_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    net: str
    def __init__(self, snapshot: _Optional[str] = ..., net: _Optional[str] = ...) -> None: ...

class ExplainNetResponse(_message.Message):
    __slots__ = ("net", "roles", "matches", "claims")
    NET_FIELD_NUMBER: _ClassVar[int]
    ROLES_FIELD_NUMBER: _ClassVar[int]
    MATCHES_FIELD_NUMBER: _ClassVar[int]
    CLAIMS_FIELD_NUMBER: _ClassVar[int]
    net: str
    roles: _containers.RepeatedCompositeFieldContainer[_ir_pb2.NetRole]
    matches: _containers.RepeatedCompositeFieldContainer[LexiconEntry]
    claims: _containers.RepeatedCompositeFieldContainer[_ir_pb2.Property]
    def __init__(self, net: _Optional[str] = ..., roles: _Optional[_Iterable[_Union[_ir_pb2.NetRole, _Mapping]]] = ..., matches: _Optional[_Iterable[_Union[LexiconEntry, _Mapping]]] = ..., claims: _Optional[_Iterable[_Union[_ir_pb2.Property, _Mapping]]] = ...) -> None: ...

class CompareLexiconsRequest(_message.Message):
    __slots__ = ("snapshot", "conventions")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    CONVENTIONS_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    conventions: _naming_pb2.NamingConvention
    def __init__(self, snapshot: _Optional[str] = ..., conventions: _Optional[_Union[_naming_pb2.NamingConvention, _Mapping]] = ...) -> None: ...

class CompareLexiconsResponse(_message.Message):
    __slots__ = ("tables",)
    TABLES_FIELD_NUMBER: _ClassVar[int]
    tables: _containers.RepeatedCompositeFieldContainer[_tables_pb2.Table]
    def __init__(self, tables: _Optional[_Iterable[_Union[_tables_pb2.Table, _Mapping]]] = ...) -> None: ...

class RenderConventionRequest(_message.Message):
    __slots__ = ("conventions",)
    CONVENTIONS_FIELD_NUMBER: _ClassVar[int]
    conventions: _naming_pb2.NamingConvention
    def __init__(self, conventions: _Optional[_Union[_naming_pb2.NamingConvention, _Mapping]] = ...) -> None: ...

class RenderConventionResponse(_message.Message):
    __slots__ = ("content", "content_type", "filename")
    CONTENT_FIELD_NUMBER: _ClassVar[int]
    CONTENT_TYPE_FIELD_NUMBER: _ClassVar[int]
    FILENAME_FIELD_NUMBER: _ClassVar[int]
    content: bytes
    content_type: str
    filename: str
    def __init__(self, content: _Optional[bytes] = ..., content_type: _Optional[str] = ..., filename: _Optional[str] = ...) -> None: ...

class Lexicon(_message.Message):
    __slots__ = ("name", "title", "lexicon", "hash", "update_time")
    NAME_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    LEXICON_FIELD_NUMBER: _ClassVar[int]
    HASH_FIELD_NUMBER: _ClassVar[int]
    UPDATE_TIME_FIELD_NUMBER: _ClassVar[int]
    name: str
    title: str
    lexicon: _naming_pb2.NamingLexicon
    hash: str
    update_time: _timestamp_pb2.Timestamp
    def __init__(self, name: _Optional[str] = ..., title: _Optional[str] = ..., lexicon: _Optional[_Union[_naming_pb2.NamingLexicon, _Mapping]] = ..., hash: _Optional[str] = ..., update_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class CreateLexiconRequest(_message.Message):
    __slots__ = ("lexicon_id", "lexicon")
    LEXICON_ID_FIELD_NUMBER: _ClassVar[int]
    LEXICON_FIELD_NUMBER: _ClassVar[int]
    lexicon_id: str
    lexicon: Lexicon
    def __init__(self, lexicon_id: _Optional[str] = ..., lexicon: _Optional[_Union[Lexicon, _Mapping]] = ...) -> None: ...

class GetLexiconRequest(_message.Message):
    __slots__ = ("name", "draft")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    name: str
    draft: str
    def __init__(self, name: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class ListLexiconsRequest(_message.Message):
    __slots__ = ("page_size", "page_token")
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    page_size: int
    page_token: str
    def __init__(self, page_size: _Optional[int] = ..., page_token: _Optional[str] = ...) -> None: ...

class ListLexiconsResponse(_message.Message):
    __slots__ = ("lexicons", "next_page_token")
    LEXICONS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    lexicons: _containers.RepeatedCompositeFieldContainer[Lexicon]
    next_page_token: str
    def __init__(self, lexicons: _Optional[_Iterable[_Union[Lexicon, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class BatchGetLexiconsRequest(_message.Message):
    __slots__ = ("names",)
    NAMES_FIELD_NUMBER: _ClassVar[int]
    names: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, names: _Optional[_Iterable[str]] = ...) -> None: ...

class BatchGetLexiconsResponse(_message.Message):
    __slots__ = ("lexicons",)
    LEXICONS_FIELD_NUMBER: _ClassVar[int]
    lexicons: _containers.RepeatedCompositeFieldContainer[Lexicon]
    def __init__(self, lexicons: _Optional[_Iterable[_Union[Lexicon, _Mapping]]] = ...) -> None: ...

class UpdateLexiconRequest(_message.Message):
    __slots__ = ("lexicon", "update_mask", "draft")
    LEXICON_FIELD_NUMBER: _ClassVar[int]
    UPDATE_MASK_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    lexicon: Lexicon
    update_mask: _field_mask_pb2.FieldMask
    draft: str
    def __init__(self, lexicon: _Optional[_Union[Lexicon, _Mapping]] = ..., update_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ..., draft: _Optional[str] = ...) -> None: ...

class DeleteLexiconRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class ResetDefaultLexiconRequest(_message.Message):
    __slots__ = ("draft",)
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    draft: str
    def __init__(self, draft: _Optional[str] = ...) -> None: ...

class LexiconAssignment(_message.Message):
    __slots__ = ("name", "assignment")
    NAME_FIELD_NUMBER: _ClassVar[int]
    ASSIGNMENT_FIELD_NUMBER: _ClassVar[int]
    name: str
    assignment: _naming_pb2.Assignment
    def __init__(self, name: _Optional[str] = ..., assignment: _Optional[_Union[_naming_pb2.Assignment, _Mapping]] = ...) -> None: ...

class LexiconKey(_message.Message):
    __slots__ = ("name", "spec")
    NAME_FIELD_NUMBER: _ClassVar[int]
    SPEC_FIELD_NUMBER: _ClassVar[int]
    name: str
    spec: _naming_pb2.KeySpec
    def __init__(self, name: _Optional[str] = ..., spec: _Optional[_Union[_naming_pb2.KeySpec, _Mapping]] = ...) -> None: ...

class ListLexiconAssignmentsRequest(_message.Message):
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

class ListLexiconAssignmentsResponse(_message.Message):
    __slots__ = ("assignments", "next_page_token")
    ASSIGNMENTS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    assignments: _containers.RepeatedCompositeFieldContainer[LexiconAssignment]
    next_page_token: str
    def __init__(self, assignments: _Optional[_Iterable[_Union[LexiconAssignment, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class GetLexiconAssignmentRequest(_message.Message):
    __slots__ = ("name", "draft")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    name: str
    draft: str
    def __init__(self, name: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class ListLexiconKeysRequest(_message.Message):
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

class ListLexiconKeysResponse(_message.Message):
    __slots__ = ("keys", "next_page_token")
    KEYS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    keys: _containers.RepeatedCompositeFieldContainer[LexiconKey]
    next_page_token: str
    def __init__(self, keys: _Optional[_Iterable[_Union[LexiconKey, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class GetLexiconKeyRequest(_message.Message):
    __slots__ = ("name", "draft")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    name: str
    draft: str
    def __init__(self, name: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class BatchGetLexiconAssignmentsRequest(_message.Message):
    __slots__ = ("parent", "names", "draft")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    NAMES_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    parent: str
    names: _containers.RepeatedScalarFieldContainer[str]
    draft: str
    def __init__(self, parent: _Optional[str] = ..., names: _Optional[_Iterable[str]] = ..., draft: _Optional[str] = ...) -> None: ...

class BatchGetLexiconAssignmentsResponse(_message.Message):
    __slots__ = ("assignments",)
    ASSIGNMENTS_FIELD_NUMBER: _ClassVar[int]
    assignments: _containers.RepeatedCompositeFieldContainer[LexiconAssignment]
    def __init__(self, assignments: _Optional[_Iterable[_Union[LexiconAssignment, _Mapping]]] = ...) -> None: ...

class CreateLexiconAssignmentRequest(_message.Message):
    __slots__ = ("parent", "assignment_id", "assignment", "draft")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    ASSIGNMENT_ID_FIELD_NUMBER: _ClassVar[int]
    ASSIGNMENT_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    parent: str
    assignment_id: str
    assignment: LexiconAssignment
    draft: str
    def __init__(self, parent: _Optional[str] = ..., assignment_id: _Optional[str] = ..., assignment: _Optional[_Union[LexiconAssignment, _Mapping]] = ..., draft: _Optional[str] = ...) -> None: ...

class UpdateLexiconAssignmentRequest(_message.Message):
    __slots__ = ("assignment", "update_mask", "draft", "allow_missing")
    ASSIGNMENT_FIELD_NUMBER: _ClassVar[int]
    UPDATE_MASK_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    ALLOW_MISSING_FIELD_NUMBER: _ClassVar[int]
    assignment: LexiconAssignment
    update_mask: _field_mask_pb2.FieldMask
    draft: str
    allow_missing: bool
    def __init__(self, assignment: _Optional[_Union[LexiconAssignment, _Mapping]] = ..., update_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ..., draft: _Optional[str] = ..., allow_missing: _Optional[bool] = ...) -> None: ...

class DeleteLexiconAssignmentRequest(_message.Message):
    __slots__ = ("name", "draft")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    name: str
    draft: str
    def __init__(self, name: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class BatchUpdateLexiconAssignmentsRequest(_message.Message):
    __slots__ = ("parent", "draft", "requests")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    REQUESTS_FIELD_NUMBER: _ClassVar[int]
    parent: str
    draft: str
    requests: _containers.RepeatedCompositeFieldContainer[UpdateLexiconAssignmentRequest]
    def __init__(self, parent: _Optional[str] = ..., draft: _Optional[str] = ..., requests: _Optional[_Iterable[_Union[UpdateLexiconAssignmentRequest, _Mapping]]] = ...) -> None: ...

class BatchUpdateLexiconAssignmentsResponse(_message.Message):
    __slots__ = ("assignments",)
    ASSIGNMENTS_FIELD_NUMBER: _ClassVar[int]
    assignments: _containers.RepeatedCompositeFieldContainer[LexiconAssignment]
    def __init__(self, assignments: _Optional[_Iterable[_Union[LexiconAssignment, _Mapping]]] = ...) -> None: ...

class BatchGetLexiconKeysRequest(_message.Message):
    __slots__ = ("parent", "names", "draft")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    NAMES_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    parent: str
    names: _containers.RepeatedScalarFieldContainer[str]
    draft: str
    def __init__(self, parent: _Optional[str] = ..., names: _Optional[_Iterable[str]] = ..., draft: _Optional[str] = ...) -> None: ...

class BatchGetLexiconKeysResponse(_message.Message):
    __slots__ = ("keys",)
    KEYS_FIELD_NUMBER: _ClassVar[int]
    keys: _containers.RepeatedCompositeFieldContainer[LexiconKey]
    def __init__(self, keys: _Optional[_Iterable[_Union[LexiconKey, _Mapping]]] = ...) -> None: ...

class CreateLexiconKeyRequest(_message.Message):
    __slots__ = ("parent", "key_id", "key", "draft")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    KEY_ID_FIELD_NUMBER: _ClassVar[int]
    KEY_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    parent: str
    key_id: str
    key: LexiconKey
    draft: str
    def __init__(self, parent: _Optional[str] = ..., key_id: _Optional[str] = ..., key: _Optional[_Union[LexiconKey, _Mapping]] = ..., draft: _Optional[str] = ...) -> None: ...

class UpdateLexiconKeyRequest(_message.Message):
    __slots__ = ("key", "update_mask", "draft", "allow_missing")
    KEY_FIELD_NUMBER: _ClassVar[int]
    UPDATE_MASK_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    ALLOW_MISSING_FIELD_NUMBER: _ClassVar[int]
    key: LexiconKey
    update_mask: _field_mask_pb2.FieldMask
    draft: str
    allow_missing: bool
    def __init__(self, key: _Optional[_Union[LexiconKey, _Mapping]] = ..., update_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ..., draft: _Optional[str] = ..., allow_missing: _Optional[bool] = ...) -> None: ...

class DeleteLexiconKeyRequest(_message.Message):
    __slots__ = ("name", "draft")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    name: str
    draft: str
    def __init__(self, name: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class BatchUpdateLexiconKeysRequest(_message.Message):
    __slots__ = ("parent", "draft", "requests")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    REQUESTS_FIELD_NUMBER: _ClassVar[int]
    parent: str
    draft: str
    requests: _containers.RepeatedCompositeFieldContainer[UpdateLexiconKeyRequest]
    def __init__(self, parent: _Optional[str] = ..., draft: _Optional[str] = ..., requests: _Optional[_Iterable[_Union[UpdateLexiconKeyRequest, _Mapping]]] = ...) -> None: ...

class BatchUpdateLexiconKeysResponse(_message.Message):
    __slots__ = ("keys",)
    KEYS_FIELD_NUMBER: _ClassVar[int]
    keys: _containers.RepeatedCompositeFieldContainer[LexiconKey]
    def __init__(self, keys: _Optional[_Iterable[_Union[LexiconKey, _Mapping]]] = ...) -> None: ...
