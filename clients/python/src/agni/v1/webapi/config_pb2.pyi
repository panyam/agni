from agni.v1.checks import checks_pb2 as _checks_pb2
from agni.v1.config import bom_pb2 as _bom_pb2
from agni.v1.config import intent_pb2 as _intent_pb2
from agni.v1.config import naming_pb2 as _naming_pb2
from agni.v1.config import packs_pb2 as _packs_pb2
from agni.v1.ir import ir_pb2 as _ir_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class AnalysisConfig(_message.Message):
    __slots__ = ("conventions", "profile_uris", "param_uris", "datasheet_uris", "checklists", "intent", "extends", "symbol_path_uris", "library_uris", "query_set_uris", "rule_uris", "library_modules", "library_docs", "bom", "edge_classes", "group_kinds", "asserts", "approved_parts")
    class LibraryDocsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    class EdgeClassesEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: _packs_pb2.EdgeClass
        def __init__(self, key: _Optional[str] = ..., value: _Optional[_Union[_packs_pb2.EdgeClass, _Mapping]] = ...) -> None: ...
    class GroupKindsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: _packs_pb2.GroupKind
        def __init__(self, key: _Optional[str] = ..., value: _Optional[_Union[_packs_pb2.GroupKind, _Mapping]] = ...) -> None: ...
    CONVENTIONS_FIELD_NUMBER: _ClassVar[int]
    PROFILE_URIS_FIELD_NUMBER: _ClassVar[int]
    PARAM_URIS_FIELD_NUMBER: _ClassVar[int]
    DATASHEET_URIS_FIELD_NUMBER: _ClassVar[int]
    CHECKLISTS_FIELD_NUMBER: _ClassVar[int]
    INTENT_FIELD_NUMBER: _ClassVar[int]
    EXTENDS_FIELD_NUMBER: _ClassVar[int]
    SYMBOL_PATH_URIS_FIELD_NUMBER: _ClassVar[int]
    LIBRARY_URIS_FIELD_NUMBER: _ClassVar[int]
    QUERY_SET_URIS_FIELD_NUMBER: _ClassVar[int]
    RULE_URIS_FIELD_NUMBER: _ClassVar[int]
    LIBRARY_MODULES_FIELD_NUMBER: _ClassVar[int]
    LIBRARY_DOCS_FIELD_NUMBER: _ClassVar[int]
    BOM_FIELD_NUMBER: _ClassVar[int]
    EDGE_CLASSES_FIELD_NUMBER: _ClassVar[int]
    GROUP_KINDS_FIELD_NUMBER: _ClassVar[int]
    ASSERTS_FIELD_NUMBER: _ClassVar[int]
    APPROVED_PARTS_FIELD_NUMBER: _ClassVar[int]
    conventions: _naming_pb2.NamingConvention
    profile_uris: _containers.RepeatedScalarFieldContainer[str]
    param_uris: _containers.RepeatedScalarFieldContainer[str]
    datasheet_uris: _containers.RepeatedScalarFieldContainer[str]
    checklists: _containers.RepeatedCompositeFieldContainer[NamedChecklist]
    intent: _intent_pb2.DesignIntent
    extends: str
    symbol_path_uris: _containers.RepeatedScalarFieldContainer[str]
    library_uris: _containers.RepeatedScalarFieldContainer[str]
    query_set_uris: _containers.RepeatedScalarFieldContainer[str]
    rule_uris: _containers.RepeatedScalarFieldContainer[str]
    library_modules: _containers.RepeatedCompositeFieldContainer[LibraryModule]
    library_docs: _containers.ScalarMap[str, str]
    bom: _bom_pb2.BomMapping
    edge_classes: _containers.MessageMap[str, _packs_pb2.EdgeClass]
    group_kinds: _containers.MessageMap[str, _packs_pb2.GroupKind]
    asserts: _containers.RepeatedCompositeFieldContainer[_packs_pb2.Assert]
    approved_parts: _containers.RepeatedCompositeFieldContainer[_ir_pb2.ApprovedPart]
    def __init__(self, conventions: _Optional[_Union[_naming_pb2.NamingConvention, _Mapping]] = ..., profile_uris: _Optional[_Iterable[str]] = ..., param_uris: _Optional[_Iterable[str]] = ..., datasheet_uris: _Optional[_Iterable[str]] = ..., checklists: _Optional[_Iterable[_Union[NamedChecklist, _Mapping]]] = ..., intent: _Optional[_Union[_intent_pb2.DesignIntent, _Mapping]] = ..., extends: _Optional[str] = ..., symbol_path_uris: _Optional[_Iterable[str]] = ..., library_uris: _Optional[_Iterable[str]] = ..., query_set_uris: _Optional[_Iterable[str]] = ..., rule_uris: _Optional[_Iterable[str]] = ..., library_modules: _Optional[_Iterable[_Union[LibraryModule, _Mapping]]] = ..., library_docs: _Optional[_Mapping[str, str]] = ..., bom: _Optional[_Union[_bom_pb2.BomMapping, _Mapping]] = ..., edge_classes: _Optional[_Mapping[str, _packs_pb2.EdgeClass]] = ..., group_kinds: _Optional[_Mapping[str, _packs_pb2.GroupKind]] = ..., asserts: _Optional[_Iterable[_Union[_packs_pb2.Assert, _Mapping]]] = ..., approved_parts: _Optional[_Iterable[_Union[_ir_pb2.ApprovedPart, _Mapping]]] = ...) -> None: ...

class NamedChecklist(_message.Message):
    __slots__ = ("name", "manifest", "items_dir_uri")
    NAME_FIELD_NUMBER: _ClassVar[int]
    MANIFEST_FIELD_NUMBER: _ClassVar[int]
    ITEMS_DIR_URI_FIELD_NUMBER: _ClassVar[int]
    name: str
    manifest: _checks_pb2.ReviewManifest
    items_dir_uri: str
    def __init__(self, name: _Optional[str] = ..., manifest: _Optional[_Union[_checks_pb2.ReviewManifest, _Mapping]] = ..., items_dir_uri: _Optional[str] = ...) -> None: ...

class LibraryModule(_message.Message):
    __slots__ = ("path", "language", "text", "source")
    PATH_FIELD_NUMBER: _ClassVar[int]
    LANGUAGE_FIELD_NUMBER: _ClassVar[int]
    TEXT_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    path: str
    language: str
    text: str
    source: str
    def __init__(self, path: _Optional[str] = ..., language: _Optional[str] = ..., text: _Optional[str] = ..., source: _Optional[str] = ...) -> None: ...

class OverlayConfig(_message.Message):
    __slots__ = ("config", "ignore_project")
    CONFIG_FIELD_NUMBER: _ClassVar[int]
    IGNORE_PROJECT_FIELD_NUMBER: _ClassVar[int]
    config: AnalysisConfig
    ignore_project: bool
    def __init__(self, config: _Optional[_Union[AnalysisConfig, _Mapping]] = ..., ignore_project: _Optional[bool] = ...) -> None: ...

class RenderedPack(_message.Message):
    __slots__ = ("content", "content_type", "filename")
    CONTENT_FIELD_NUMBER: _ClassVar[int]
    CONTENT_TYPE_FIELD_NUMBER: _ClassVar[int]
    FILENAME_FIELD_NUMBER: _ClassVar[int]
    content: bytes
    content_type: str
    filename: str
    def __init__(self, content: _Optional[bytes] = ..., content_type: _Optional[str] = ..., filename: _Optional[str] = ...) -> None: ...
