from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable
from typing import ClassVar as _ClassVar, Optional as _Optional

DESCRIPTOR: _descriptor.FileDescriptor

class ReadConfig(_message.Message):
    __slots__ = ("lexicon", "bom_mapping", "part_list", "symbol_packs")
    LEXICON_FIELD_NUMBER: _ClassVar[int]
    BOM_MAPPING_FIELD_NUMBER: _ClassVar[int]
    PART_LIST_FIELD_NUMBER: _ClassVar[int]
    SYMBOL_PACKS_FIELD_NUMBER: _ClassVar[int]
    lexicon: str
    bom_mapping: str
    part_list: str
    symbol_packs: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, lexicon: _Optional[str] = ..., bom_mapping: _Optional[str] = ..., part_list: _Optional[str] = ..., symbol_packs: _Optional[_Iterable[str]] = ...) -> None: ...

class CheckConfig(_message.Message):
    __slots__ = ("rule_sets", "modules")
    RULE_SETS_FIELD_NUMBER: _ClassVar[int]
    MODULES_FIELD_NUMBER: _ClassVar[int]
    rule_sets: _containers.RepeatedScalarFieldContainer[str]
    modules: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, rule_sets: _Optional[_Iterable[str]] = ..., modules: _Optional[_Iterable[str]] = ...) -> None: ...
