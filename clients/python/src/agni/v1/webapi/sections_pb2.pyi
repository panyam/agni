from agni.v1.config import bom_pb2 as _bom_pb2
from agni.v1.config import naming_pb2 as _naming_pb2
from agni.v1.ir import ir_pb2 as _ir_pb2
from agni.v1.webapi import config_pb2 as _config_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class SectionConfig(_message.Message):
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
