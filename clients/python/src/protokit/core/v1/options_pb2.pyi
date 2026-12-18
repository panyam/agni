from google.protobuf import descriptor_pb2 as _descriptor_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable
from typing import ClassVar as _ClassVar, Optional as _Optional

DESCRIPTOR: _descriptor.FileDescriptor
FILE_FIELD_NUMBER: _ClassVar[int]
file: _descriptor.FieldDescriptor
MESSAGE_FIELD_NUMBER: _ClassVar[int]
message: _descriptor.FieldDescriptor
FIELD_FIELD_NUMBER: _ClassVar[int]
field: _descriptor.FieldDescriptor
ONEOF_FIELD_NUMBER: _ClassVar[int]
oneof: _descriptor.FieldDescriptor

class FileOptions(_message.Message):
    __slots__ = ("value_default", "snake_words")
    VALUE_DEFAULT_FIELD_NUMBER: _ClassVar[int]
    SNAKE_WORDS_FIELD_NUMBER: _ClassVar[int]
    value_default: bool
    snake_words: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, value_default: _Optional[bool] = ..., snake_words: _Optional[_Iterable[str]] = ...) -> None: ...

class MessageOptions(_message.Message):
    __slots__ = ("value", "keep_unknown")
    VALUE_FIELD_NUMBER: _ClassVar[int]
    KEEP_UNKNOWN_FIELD_NUMBER: _ClassVar[int]
    value: bool
    keep_unknown: bool
    def __init__(self, value: _Optional[bool] = ..., keep_unknown: _Optional[bool] = ...) -> None: ...

class FieldOptions(_message.Message):
    __slots__ = ("nullable",)
    NULLABLE_FIELD_NUMBER: _ClassVar[int]
    nullable: bool
    def __init__(self, nullable: _Optional[bool] = ...) -> None: ...

class OneofOptions(_message.Message):
    __slots__ = ("flat",)
    FLAT_FIELD_NUMBER: _ClassVar[int]
    flat: bool
    def __init__(self, flat: _Optional[bool] = ...) -> None: ...
