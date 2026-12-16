import datetime

from agni.v1.config import bom_pb2 as _bom_pb2
from agni.v1.config import naming_pb2 as _naming_pb2
from agni.v1.ir import ir_pb2 as _ir_pb2
from agni.v1.webapi import config_pb2 as _config_pb2
from agni.v1.webapi import designs_pb2 as _designs_pb2
from agni.v1.webapi import snapshot_pb2 as _snapshot_pb2
from google.protobuf import empty_pb2 as _empty_pb2
from google.protobuf import field_mask_pb2 as _field_mask_pb2
from google.protobuf import timestamp_pb2 as _timestamp_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class LibraryConfig(_message.Message):
    __slots__ = ("symbol_path_uris", "library_uris", "library_modules", "library_docs", "bom", "lexicon", "approved_parts")
    class LibraryDocsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    SYMBOL_PATH_URIS_FIELD_NUMBER: _ClassVar[int]
    LIBRARY_URIS_FIELD_NUMBER: _ClassVar[int]
    LIBRARY_MODULES_FIELD_NUMBER: _ClassVar[int]
    LIBRARY_DOCS_FIELD_NUMBER: _ClassVar[int]
    BOM_FIELD_NUMBER: _ClassVar[int]
    LEXICON_FIELD_NUMBER: _ClassVar[int]
    APPROVED_PARTS_FIELD_NUMBER: _ClassVar[int]
    symbol_path_uris: _containers.RepeatedScalarFieldContainer[str]
    library_uris: _containers.RepeatedScalarFieldContainer[str]
    library_modules: _containers.RepeatedCompositeFieldContainer[_config_pb2.LibraryModule]
    library_docs: _containers.ScalarMap[str, str]
    bom: _bom_pb2.BomMapping
    lexicon: _naming_pb2.NamingLexicon
    approved_parts: _containers.RepeatedCompositeFieldContainer[_ir_pb2.ApprovedPart]
    def __init__(self, symbol_path_uris: _Optional[_Iterable[str]] = ..., library_uris: _Optional[_Iterable[str]] = ..., library_modules: _Optional[_Iterable[_Union[_config_pb2.LibraryModule, _Mapping]]] = ..., library_docs: _Optional[_Mapping[str, str]] = ..., bom: _Optional[_Union[_bom_pb2.BomMapping, _Mapping]] = ..., lexicon: _Optional[_Union[_naming_pb2.NamingLexicon, _Mapping]] = ..., approved_parts: _Optional[_Iterable[_Union[_ir_pb2.ApprovedPart, _Mapping]]] = ...) -> None: ...

class Library(_message.Message):
    __slots__ = ("name", "title", "config", "files", "uri", "hash", "update_time", "source")
    NAME_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    CONFIG_FIELD_NUMBER: _ClassVar[int]
    FILES_FIELD_NUMBER: _ClassVar[int]
    URI_FIELD_NUMBER: _ClassVar[int]
    HASH_FIELD_NUMBER: _ClassVar[int]
    UPDATE_TIME_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    name: str
    title: str
    config: LibraryConfig
    files: _containers.RepeatedCompositeFieldContainer[_snapshot_pb2.SnapshotFile]
    uri: str
    hash: str
    update_time: _timestamp_pb2.Timestamp
    source: _designs_pb2.ArtifactSource
    def __init__(self, name: _Optional[str] = ..., title: _Optional[str] = ..., config: _Optional[_Union[LibraryConfig, _Mapping]] = ..., files: _Optional[_Iterable[_Union[_snapshot_pb2.SnapshotFile, _Mapping]]] = ..., uri: _Optional[str] = ..., hash: _Optional[str] = ..., update_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., source: _Optional[_Union[_designs_pb2.ArtifactSource, _Mapping]] = ...) -> None: ...

class CreateLibraryRequest(_message.Message):
    __slots__ = ("library_id", "library")
    LIBRARY_ID_FIELD_NUMBER: _ClassVar[int]
    LIBRARY_FIELD_NUMBER: _ClassVar[int]
    library_id: str
    library: Library
    def __init__(self, library_id: _Optional[str] = ..., library: _Optional[_Union[Library, _Mapping]] = ...) -> None: ...

class GetLibraryRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class ListLibrariesRequest(_message.Message):
    __slots__ = ("page_size", "page_token", "filter")
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    FILTER_FIELD_NUMBER: _ClassVar[int]
    page_size: int
    page_token: str
    filter: str
    def __init__(self, page_size: _Optional[int] = ..., page_token: _Optional[str] = ..., filter: _Optional[str] = ...) -> None: ...

class ListLibrariesResponse(_message.Message):
    __slots__ = ("libraries", "next_page_token")
    LIBRARIES_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    libraries: _containers.RepeatedCompositeFieldContainer[Library]
    next_page_token: str
    def __init__(self, libraries: _Optional[_Iterable[_Union[Library, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class UpdateLibraryRequest(_message.Message):
    __slots__ = ("library", "update_mask")
    LIBRARY_FIELD_NUMBER: _ClassVar[int]
    UPDATE_MASK_FIELD_NUMBER: _ClassVar[int]
    library: Library
    update_mask: _field_mask_pb2.FieldMask
    def __init__(self, library: _Optional[_Union[Library, _Mapping]] = ..., update_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ...) -> None: ...

class DeleteLibraryRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class ImportLibraryFilesRequest(_message.Message):
    __slots__ = ("library_id", "files", "title")
    LIBRARY_ID_FIELD_NUMBER: _ClassVar[int]
    FILES_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    library_id: str
    files: _containers.RepeatedCompositeFieldContainer[_snapshot_pb2.SnapshotFile]
    title: str
    def __init__(self, library_id: _Optional[str] = ..., files: _Optional[_Iterable[_Union[_snapshot_pb2.SnapshotFile, _Mapping]]] = ..., title: _Optional[str] = ...) -> None: ...

class LinkLibraryRequest(_message.Message):
    __slots__ = ("library_id", "source", "title")
    LIBRARY_ID_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    library_id: str
    source: _designs_pb2.ArtifactSource
    title: str
    def __init__(self, library_id: _Optional[str] = ..., source: _Optional[_Union[_designs_pb2.ArtifactSource, _Mapping]] = ..., title: _Optional[str] = ...) -> None: ...

class UnlinkLibraryRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class SyncLibraryRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class SyncLibraryResponse(_message.Message):
    __slots__ = ("library", "from_version", "to_version", "changed")
    LIBRARY_FIELD_NUMBER: _ClassVar[int]
    FROM_VERSION_FIELD_NUMBER: _ClassVar[int]
    TO_VERSION_FIELD_NUMBER: _ClassVar[int]
    CHANGED_FIELD_NUMBER: _ClassVar[int]
    library: Library
    from_version: str
    to_version: str
    changed: bool
    def __init__(self, library: _Optional[_Union[Library, _Mapping]] = ..., from_version: _Optional[str] = ..., to_version: _Optional[str] = ..., changed: _Optional[bool] = ...) -> None: ...

class LibraryAssignment(_message.Message):
    __slots__ = ("name", "assignment")
    NAME_FIELD_NUMBER: _ClassVar[int]
    ASSIGNMENT_FIELD_NUMBER: _ClassVar[int]
    name: str
    assignment: _naming_pb2.Assignment
    def __init__(self, name: _Optional[str] = ..., assignment: _Optional[_Union[_naming_pb2.Assignment, _Mapping]] = ...) -> None: ...

class LibraryKey(_message.Message):
    __slots__ = ("name", "spec")
    NAME_FIELD_NUMBER: _ClassVar[int]
    SPEC_FIELD_NUMBER: _ClassVar[int]
    name: str
    spec: _naming_pb2.KeySpec
    def __init__(self, name: _Optional[str] = ..., spec: _Optional[_Union[_naming_pb2.KeySpec, _Mapping]] = ...) -> None: ...

class ListLibraryAssignmentsRequest(_message.Message):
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

class ListLibraryAssignmentsResponse(_message.Message):
    __slots__ = ("assignments", "next_page_token")
    ASSIGNMENTS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    assignments: _containers.RepeatedCompositeFieldContainer[LibraryAssignment]
    next_page_token: str
    def __init__(self, assignments: _Optional[_Iterable[_Union[LibraryAssignment, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class GetLibraryAssignmentRequest(_message.Message):
    __slots__ = ("name", "draft")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    name: str
    draft: str
    def __init__(self, name: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class ListLibraryKeysRequest(_message.Message):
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

class ListLibraryKeysResponse(_message.Message):
    __slots__ = ("keys", "next_page_token")
    KEYS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    keys: _containers.RepeatedCompositeFieldContainer[LibraryKey]
    next_page_token: str
    def __init__(self, keys: _Optional[_Iterable[_Union[LibraryKey, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class GetLibraryKeyRequest(_message.Message):
    __slots__ = ("name", "draft")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    name: str
    draft: str
    def __init__(self, name: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class RenderLibraryRequest(_message.Message):
    __slots__ = ("name", "config", "title")
    NAME_FIELD_NUMBER: _ClassVar[int]
    CONFIG_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    name: str
    config: LibraryConfig
    title: str
    def __init__(self, name: _Optional[str] = ..., config: _Optional[_Union[LibraryConfig, _Mapping]] = ..., title: _Optional[str] = ...) -> None: ...
