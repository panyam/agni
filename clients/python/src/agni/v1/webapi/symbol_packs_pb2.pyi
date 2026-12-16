import datetime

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

class SymbolPackConfig(_message.Message):
    __slots__ = ("folder",)
    FOLDER_FIELD_NUMBER: _ClassVar[int]
    folder: str
    def __init__(self, folder: _Optional[str] = ...) -> None: ...

class SymbolPack(_message.Message):
    __slots__ = ("name", "title", "config", "files", "hash", "update_time")
    NAME_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    CONFIG_FIELD_NUMBER: _ClassVar[int]
    FILES_FIELD_NUMBER: _ClassVar[int]
    HASH_FIELD_NUMBER: _ClassVar[int]
    UPDATE_TIME_FIELD_NUMBER: _ClassVar[int]
    name: str
    title: str
    config: SymbolPackConfig
    files: _containers.RepeatedCompositeFieldContainer[_snapshot_pb2.SnapshotFile]
    hash: str
    update_time: _timestamp_pb2.Timestamp
    def __init__(self, name: _Optional[str] = ..., title: _Optional[str] = ..., config: _Optional[_Union[SymbolPackConfig, _Mapping]] = ..., files: _Optional[_Iterable[_Union[_snapshot_pb2.SnapshotFile, _Mapping]]] = ..., hash: _Optional[str] = ..., update_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class Symbol(_message.Message):
    __slots__ = ("name", "key", "file", "content")
    NAME_FIELD_NUMBER: _ClassVar[int]
    KEY_FIELD_NUMBER: _ClassVar[int]
    FILE_FIELD_NUMBER: _ClassVar[int]
    CONTENT_FIELD_NUMBER: _ClassVar[int]
    name: str
    key: str
    file: str
    content: bytes
    def __init__(self, name: _Optional[str] = ..., key: _Optional[str] = ..., file: _Optional[str] = ..., content: _Optional[bytes] = ...) -> None: ...

class CreateSymbolPackRequest(_message.Message):
    __slots__ = ("symbol_pack_id", "symbol_pack")
    SYMBOL_PACK_ID_FIELD_NUMBER: _ClassVar[int]
    SYMBOL_PACK_FIELD_NUMBER: _ClassVar[int]
    symbol_pack_id: str
    symbol_pack: SymbolPack
    def __init__(self, symbol_pack_id: _Optional[str] = ..., symbol_pack: _Optional[_Union[SymbolPack, _Mapping]] = ...) -> None: ...

class GetSymbolPackRequest(_message.Message):
    __slots__ = ("name", "draft")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    name: str
    draft: str
    def __init__(self, name: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class ListSymbolPacksRequest(_message.Message):
    __slots__ = ("page_size", "page_token")
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    page_size: int
    page_token: str
    def __init__(self, page_size: _Optional[int] = ..., page_token: _Optional[str] = ...) -> None: ...

class ListSymbolPacksResponse(_message.Message):
    __slots__ = ("symbol_packs", "next_page_token")
    SYMBOL_PACKS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    symbol_packs: _containers.RepeatedCompositeFieldContainer[SymbolPack]
    next_page_token: str
    def __init__(self, symbol_packs: _Optional[_Iterable[_Union[SymbolPack, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class BatchGetSymbolPacksRequest(_message.Message):
    __slots__ = ("names",)
    NAMES_FIELD_NUMBER: _ClassVar[int]
    names: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, names: _Optional[_Iterable[str]] = ...) -> None: ...

class BatchGetSymbolPacksResponse(_message.Message):
    __slots__ = ("symbol_packs",)
    SYMBOL_PACKS_FIELD_NUMBER: _ClassVar[int]
    symbol_packs: _containers.RepeatedCompositeFieldContainer[SymbolPack]
    def __init__(self, symbol_packs: _Optional[_Iterable[_Union[SymbolPack, _Mapping]]] = ...) -> None: ...

class UpdateSymbolPackRequest(_message.Message):
    __slots__ = ("symbol_pack", "update_mask", "draft")
    SYMBOL_PACK_FIELD_NUMBER: _ClassVar[int]
    UPDATE_MASK_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    symbol_pack: SymbolPack
    update_mask: _field_mask_pb2.FieldMask
    draft: str
    def __init__(self, symbol_pack: _Optional[_Union[SymbolPack, _Mapping]] = ..., update_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ..., draft: _Optional[str] = ...) -> None: ...

class DeleteSymbolPackRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class ImportSymbolPackFilesRequest(_message.Message):
    __slots__ = ("symbol_pack_id", "title", "files")
    SYMBOL_PACK_ID_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    FILES_FIELD_NUMBER: _ClassVar[int]
    symbol_pack_id: str
    title: str
    files: _containers.RepeatedCompositeFieldContainer[_snapshot_pb2.SnapshotFile]
    def __init__(self, symbol_pack_id: _Optional[str] = ..., title: _Optional[str] = ..., files: _Optional[_Iterable[_Union[_snapshot_pb2.SnapshotFile, _Mapping]]] = ...) -> None: ...

class GetSymbolRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class BatchGetSymbolsRequest(_message.Message):
    __slots__ = ("parent", "keys")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    KEYS_FIELD_NUMBER: _ClassVar[int]
    parent: str
    keys: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, parent: _Optional[str] = ..., keys: _Optional[_Iterable[str]] = ...) -> None: ...

class BatchGetSymbolsResponse(_message.Message):
    __slots__ = ("symbols", "missing")
    SYMBOLS_FIELD_NUMBER: _ClassVar[int]
    MISSING_FIELD_NUMBER: _ClassVar[int]
    symbols: _containers.RepeatedCompositeFieldContainer[Symbol]
    missing: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, symbols: _Optional[_Iterable[_Union[Symbol, _Mapping]]] = ..., missing: _Optional[_Iterable[str]] = ...) -> None: ...

class ListSymbolsRequest(_message.Message):
    __slots__ = ("parent", "page_size", "page_token")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    parent: str
    page_size: int
    page_token: str
    def __init__(self, parent: _Optional[str] = ..., page_size: _Optional[int] = ..., page_token: _Optional[str] = ...) -> None: ...

class ListSymbolsResponse(_message.Message):
    __slots__ = ("symbols", "next_page_token")
    SYMBOLS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    symbols: _containers.RepeatedCompositeFieldContainer[Symbol]
    next_page_token: str
    def __init__(self, symbols: _Optional[_Iterable[_Union[Symbol, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class CreateSymbolRequest(_message.Message):
    __slots__ = ("parent", "symbol", "draft")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    SYMBOL_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    parent: str
    symbol: Symbol
    draft: str
    def __init__(self, parent: _Optional[str] = ..., symbol: _Optional[_Union[Symbol, _Mapping]] = ..., draft: _Optional[str] = ...) -> None: ...

class UpdateSymbolRequest(_message.Message):
    __slots__ = ("symbol", "draft", "allow_missing")
    SYMBOL_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    ALLOW_MISSING_FIELD_NUMBER: _ClassVar[int]
    symbol: Symbol
    draft: str
    allow_missing: bool
    def __init__(self, symbol: _Optional[_Union[Symbol, _Mapping]] = ..., draft: _Optional[str] = ..., allow_missing: _Optional[bool] = ...) -> None: ...

class DeleteSymbolRequest(_message.Message):
    __slots__ = ("name", "draft")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    name: str
    draft: str
    def __init__(self, name: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class BatchUpdateSymbolsRequest(_message.Message):
    __slots__ = ("parent", "draft", "requests")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    REQUESTS_FIELD_NUMBER: _ClassVar[int]
    parent: str
    draft: str
    requests: _containers.RepeatedCompositeFieldContainer[UpdateSymbolRequest]
    def __init__(self, parent: _Optional[str] = ..., draft: _Optional[str] = ..., requests: _Optional[_Iterable[_Union[UpdateSymbolRequest, _Mapping]]] = ...) -> None: ...

class BatchUpdateSymbolsResponse(_message.Message):
    __slots__ = ("symbols",)
    SYMBOLS_FIELD_NUMBER: _ClassVar[int]
    symbols: _containers.RepeatedCompositeFieldContainer[Symbol]
    def __init__(self, symbols: _Optional[_Iterable[_Union[Symbol, _Mapping]]] = ...) -> None: ...

class SymbolFile(_message.Message):
    __slots__ = ("key", "content")
    KEY_FIELD_NUMBER: _ClassVar[int]
    CONTENT_FIELD_NUMBER: _ClassVar[int]
    key: str
    content: bytes
    def __init__(self, key: _Optional[str] = ..., content: _Optional[bytes] = ...) -> None: ...
