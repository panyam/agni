import datetime

from agni.v1.config import bom_pb2 as _bom_pb2
from agni.v1.config import naming_pb2 as _naming_pb2
from agni.v1.config import packs_pb2 as _packs_pb2
from agni.v1.ir import ir_pb2 as _ir_pb2
from agni.v1.webapi import config_pb2 as _config_pb2
from agni.v1.webapi import modules_pb2 as _modules_pb2
from agni.v1.webapi import operations_pb2 as _operations_pb2
from agni.v1.webapi import symbol_packs_pb2 as _symbol_packs_pb2
from agni.v1.webapi import tables_pb2 as _tables_pb2
from google.protobuf import empty_pb2 as _empty_pb2
from google.protobuf import field_mask_pb2 as _field_mask_pb2
from google.protobuf import timestamp_pb2 as _timestamp_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class PackDraft(_message.Message):
    __slots__ = ("name", "title", "base_hash", "operations", "owner", "update_time", "stale", "last_try")
    NAME_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    BASE_HASH_FIELD_NUMBER: _ClassVar[int]
    OPERATIONS_FIELD_NUMBER: _ClassVar[int]
    OWNER_FIELD_NUMBER: _ClassVar[int]
    UPDATE_TIME_FIELD_NUMBER: _ClassVar[int]
    STALE_FIELD_NUMBER: _ClassVar[int]
    LAST_TRY_FIELD_NUMBER: _ClassVar[int]
    name: str
    title: str
    base_hash: str
    operations: _containers.RepeatedCompositeFieldContainer[PackOperation]
    owner: str
    update_time: _timestamp_pb2.Timestamp
    stale: bool
    last_try: DraftTry
    def __init__(self, name: _Optional[str] = ..., title: _Optional[str] = ..., base_hash: _Optional[str] = ..., operations: _Optional[_Iterable[_Union[PackOperation, _Mapping]]] = ..., owner: _Optional[str] = ..., update_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., stale: _Optional[bool] = ..., last_try: _Optional[_Union[DraftTry, _Mapping]] = ...) -> None: ...

class PackOperation(_message.Message):
    __slots__ = ("put_assignment", "remove_assignment", "put_key", "remove_key", "put_edge_class", "remove_edge_class", "put_group_kind", "remove_group_kind", "put_assert", "remove_assert", "put_bom_mapping", "put_approved_part", "remove_approved_part", "put_symbol_pack_config", "put_symbol", "remove_symbol", "put_module_config", "put_lexicon_vocab")
    PUT_ASSIGNMENT_FIELD_NUMBER: _ClassVar[int]
    REMOVE_ASSIGNMENT_FIELD_NUMBER: _ClassVar[int]
    PUT_KEY_FIELD_NUMBER: _ClassVar[int]
    REMOVE_KEY_FIELD_NUMBER: _ClassVar[int]
    PUT_EDGE_CLASS_FIELD_NUMBER: _ClassVar[int]
    REMOVE_EDGE_CLASS_FIELD_NUMBER: _ClassVar[int]
    PUT_GROUP_KIND_FIELD_NUMBER: _ClassVar[int]
    REMOVE_GROUP_KIND_FIELD_NUMBER: _ClassVar[int]
    PUT_ASSERT_FIELD_NUMBER: _ClassVar[int]
    REMOVE_ASSERT_FIELD_NUMBER: _ClassVar[int]
    PUT_BOM_MAPPING_FIELD_NUMBER: _ClassVar[int]
    PUT_APPROVED_PART_FIELD_NUMBER: _ClassVar[int]
    REMOVE_APPROVED_PART_FIELD_NUMBER: _ClassVar[int]
    PUT_SYMBOL_PACK_CONFIG_FIELD_NUMBER: _ClassVar[int]
    PUT_SYMBOL_FIELD_NUMBER: _ClassVar[int]
    REMOVE_SYMBOL_FIELD_NUMBER: _ClassVar[int]
    PUT_MODULE_CONFIG_FIELD_NUMBER: _ClassVar[int]
    PUT_LEXICON_VOCAB_FIELD_NUMBER: _ClassVar[int]
    put_assignment: _naming_pb2.Assignment
    remove_assignment: str
    put_key: NamedKey
    remove_key: str
    put_edge_class: NamedEdgeClass
    remove_edge_class: str
    put_group_kind: NamedGroupKind
    remove_group_kind: str
    put_assert: _packs_pb2.Assert
    remove_assert: str
    put_bom_mapping: _bom_pb2.BomMapping
    put_approved_part: _ir_pb2.ApprovedPart
    remove_approved_part: str
    put_symbol_pack_config: _symbol_packs_pb2.SymbolPackConfig
    put_symbol: _symbol_packs_pb2.SymbolFile
    remove_symbol: str
    put_module_config: _modules_pb2.ModuleConfig
    put_lexicon_vocab: _naming_pb2.NamingLexicon
    def __init__(self, put_assignment: _Optional[_Union[_naming_pb2.Assignment, _Mapping]] = ..., remove_assignment: _Optional[str] = ..., put_key: _Optional[_Union[NamedKey, _Mapping]] = ..., remove_key: _Optional[str] = ..., put_edge_class: _Optional[_Union[NamedEdgeClass, _Mapping]] = ..., remove_edge_class: _Optional[str] = ..., put_group_kind: _Optional[_Union[NamedGroupKind, _Mapping]] = ..., remove_group_kind: _Optional[str] = ..., put_assert: _Optional[_Union[_packs_pb2.Assert, _Mapping]] = ..., remove_assert: _Optional[str] = ..., put_bom_mapping: _Optional[_Union[_bom_pb2.BomMapping, _Mapping]] = ..., put_approved_part: _Optional[_Union[_ir_pb2.ApprovedPart, _Mapping]] = ..., remove_approved_part: _Optional[str] = ..., put_symbol_pack_config: _Optional[_Union[_symbol_packs_pb2.SymbolPackConfig, _Mapping]] = ..., put_symbol: _Optional[_Union[_symbol_packs_pb2.SymbolFile, _Mapping]] = ..., remove_symbol: _Optional[str] = ..., put_module_config: _Optional[_Union[_modules_pb2.ModuleConfig, _Mapping]] = ..., put_lexicon_vocab: _Optional[_Union[_naming_pb2.NamingLexicon, _Mapping]] = ...) -> None: ...

class NamedKey(_message.Message):
    __slots__ = ("name", "spec")
    NAME_FIELD_NUMBER: _ClassVar[int]
    SPEC_FIELD_NUMBER: _ClassVar[int]
    name: str
    spec: _naming_pb2.KeySpec
    def __init__(self, name: _Optional[str] = ..., spec: _Optional[_Union[_naming_pb2.KeySpec, _Mapping]] = ...) -> None: ...

class NamedEdgeClass(_message.Message):
    __slots__ = ("name", "edge_class")
    NAME_FIELD_NUMBER: _ClassVar[int]
    EDGE_CLASS_FIELD_NUMBER: _ClassVar[int]
    name: str
    edge_class: _packs_pb2.EdgeClass
    def __init__(self, name: _Optional[str] = ..., edge_class: _Optional[_Union[_packs_pb2.EdgeClass, _Mapping]] = ...) -> None: ...

class NamedGroupKind(_message.Message):
    __slots__ = ("name", "group_kind")
    NAME_FIELD_NUMBER: _ClassVar[int]
    GROUP_KIND_FIELD_NUMBER: _ClassVar[int]
    name: str
    group_kind: _packs_pb2.GroupKind
    def __init__(self, name: _Optional[str] = ..., group_kind: _Optional[_Union[_packs_pb2.GroupKind, _Mapping]] = ...) -> None: ...

class DraftTry(_message.Message):
    __slots__ = ("designs", "base_hash", "try_time", "tables")
    DESIGNS_FIELD_NUMBER: _ClassVar[int]
    BASE_HASH_FIELD_NUMBER: _ClassVar[int]
    TRY_TIME_FIELD_NUMBER: _ClassVar[int]
    TABLES_FIELD_NUMBER: _ClassVar[int]
    designs: _containers.RepeatedScalarFieldContainer[str]
    base_hash: str
    try_time: _timestamp_pb2.Timestamp
    tables: _containers.RepeatedCompositeFieldContainer[_tables_pb2.Table]
    def __init__(self, designs: _Optional[_Iterable[str]] = ..., base_hash: _Optional[str] = ..., try_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., tables: _Optional[_Iterable[_Union[_tables_pb2.Table, _Mapping]]] = ...) -> None: ...

class CreatePackDraftRequest(_message.Message):
    __slots__ = ("parent", "draft_id", "draft")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    DRAFT_ID_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    parent: str
    draft_id: str
    draft: PackDraft
    def __init__(self, parent: _Optional[str] = ..., draft_id: _Optional[str] = ..., draft: _Optional[_Union[PackDraft, _Mapping]] = ...) -> None: ...

class GetPackDraftRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class ListPackDraftsRequest(_message.Message):
    __slots__ = ("parent", "page_size", "page_token")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    parent: str
    page_size: int
    page_token: str
    def __init__(self, parent: _Optional[str] = ..., page_size: _Optional[int] = ..., page_token: _Optional[str] = ...) -> None: ...

class ListPackDraftsResponse(_message.Message):
    __slots__ = ("drafts", "next_page_token")
    DRAFTS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    drafts: _containers.RepeatedCompositeFieldContainer[PackDraft]
    next_page_token: str
    def __init__(self, drafts: _Optional[_Iterable[_Union[PackDraft, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class UpdatePackDraftRequest(_message.Message):
    __slots__ = ("draft", "update_mask")
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    UPDATE_MASK_FIELD_NUMBER: _ClassVar[int]
    draft: PackDraft
    update_mask: _field_mask_pb2.FieldMask
    def __init__(self, draft: _Optional[_Union[PackDraft, _Mapping]] = ..., update_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ...) -> None: ...

class DeletePackDraftRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class TryPackDraftRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class CommitPackDraftRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class RenderPackRequest(_message.Message):
    __slots__ = ("name", "draft")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    name: str
    draft: str
    def __init__(self, name: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class CommitPackDraftResponse(_message.Message):
    __slots__ = ("pack", "hash", "rendered")
    PACK_FIELD_NUMBER: _ClassVar[int]
    HASH_FIELD_NUMBER: _ClassVar[int]
    RENDERED_FIELD_NUMBER: _ClassVar[int]
    pack: str
    hash: str
    rendered: _config_pb2.RenderedPack
    def __init__(self, pack: _Optional[str] = ..., hash: _Optional[str] = ..., rendered: _Optional[_Union[_config_pb2.RenderedPack, _Mapping]] = ...) -> None: ...
