from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class EdgeClass(_message.Message):
    __slots__ = ("part", "through_rails", "paired_pins", "stop_at")
    class StopAtEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    PART_FIELD_NUMBER: _ClassVar[int]
    THROUGH_RAILS_FIELD_NUMBER: _ClassVar[int]
    PAIRED_PINS_FIELD_NUMBER: _ClassVar[int]
    STOP_AT_FIELD_NUMBER: _ClassVar[int]
    part: PartFilter
    through_rails: bool
    paired_pins: bool
    stop_at: _containers.ScalarMap[str, str]
    def __init__(self, part: _Optional[_Union[PartFilter, _Mapping]] = ..., through_rails: _Optional[bool] = ..., paired_pins: _Optional[bool] = ..., stop_at: _Optional[_Mapping[str, str]] = ...) -> None: ...

class PartFilter(_message.Message):
    __slots__ = ("not_class", "max_connected_pins", "properties")
    class PropertiesEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    CLASS_FIELD_NUMBER: _ClassVar[int]
    NOT_CLASS_FIELD_NUMBER: _ClassVar[int]
    MAX_CONNECTED_PINS_FIELD_NUMBER: _ClassVar[int]
    PROPERTIES_FIELD_NUMBER: _ClassVar[int]
    not_class: _containers.RepeatedScalarFieldContainer[str]
    max_connected_pins: int
    properties: _containers.ScalarMap[str, str]
    def __init__(self, not_class: _Optional[_Iterable[str]] = ..., max_connected_pins: _Optional[int] = ..., properties: _Optional[_Mapping[str, str]] = ..., **kwargs) -> None: ...

class GroupKind(_message.Message):
    __slots__ = ("key", "role", "roles", "links")
    KEY_FIELD_NUMBER: _ClassVar[int]
    ROLE_FIELD_NUMBER: _ClassVar[int]
    ROLES_FIELD_NUMBER: _ClassVar[int]
    LINKS_FIELD_NUMBER: _ClassVar[int]
    key: str
    role: str
    roles: _containers.RepeatedScalarFieldContainer[str]
    links: GroupLink
    def __init__(self, key: _Optional[str] = ..., role: _Optional[str] = ..., roles: _Optional[_Iterable[str]] = ..., links: _Optional[_Union[GroupLink, _Mapping]] = ...) -> None: ...

class GroupLink(_message.Message):
    __slots__ = ("attaches", "through")
    ATTACHES_FIELD_NUMBER: _ClassVar[int]
    THROUGH_FIELD_NUMBER: _ClassVar[int]
    attaches: str
    through: str
    def __init__(self, attaches: _Optional[str] = ..., through: _Optional[str] = ...) -> None: ...

class Assert(_message.Message):
    __slots__ = ("name", "template", "params")
    NAME_FIELD_NUMBER: _ClassVar[int]
    TEMPLATE_FIELD_NUMBER: _ClassVar[int]
    PARAMS_FIELD_NUMBER: _ClassVar[int]
    name: str
    template: str
    params: AssertParams
    def __init__(self, name: _Optional[str] = ..., template: _Optional[str] = ..., params: _Optional[_Union[AssertParams, _Mapping]] = ...) -> None: ...

class AssertParams(_message.Message):
    __slots__ = ("kind", "roles", "host", "high", "low", "clamp", "to", "count")
    KIND_FIELD_NUMBER: _ClassVar[int]
    ROLES_FIELD_NUMBER: _ClassVar[int]
    HOST_FIELD_NUMBER: _ClassVar[int]
    HIGH_FIELD_NUMBER: _ClassVar[int]
    LOW_FIELD_NUMBER: _ClassVar[int]
    CLAMP_FIELD_NUMBER: _ClassVar[int]
    TO_FIELD_NUMBER: _ClassVar[int]
    COUNT_FIELD_NUMBER: _ClassVar[int]
    kind: str
    roles: _containers.RepeatedScalarFieldContainer[str]
    host: str
    high: str
    low: str
    clamp: str
    to: str
    count: int
    def __init__(self, kind: _Optional[str] = ..., roles: _Optional[_Iterable[str]] = ..., host: _Optional[str] = ..., high: _Optional[str] = ..., low: _Optional[str] = ..., clamp: _Optional[str] = ..., to: _Optional[str] = ..., count: _Optional[int] = ...) -> None: ...
