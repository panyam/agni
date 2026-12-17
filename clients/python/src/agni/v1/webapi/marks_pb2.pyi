import datetime

from agni.v1.checks import checks_pb2 as _checks_pb2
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

class MarkStatus(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    MARK_STATUS_UNSPECIFIED: _ClassVar[MarkStatus]
    MARK_STATUS_OPEN: _ClassVar[MarkStatus]
    MARK_STATUS_RESOLVED: _ClassVar[MarkStatus]

class MarkScope(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    MARK_SCOPE_UNSPECIFIED: _ClassVar[MarkScope]
    MARK_SCOPE_TEAM: _ClassVar[MarkScope]
    MARK_SCOPE_PERSONAL: _ClassVar[MarkScope]

class MarkReading(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    MARK_READING_UNSPECIFIED: _ClassVar[MarkReading]
    MARK_READING_UNCHANGED: _ClassVar[MarkReading]
    MARK_READING_CHANGED: _ClassVar[MarkReading]
    MARK_READING_MISSING: _ClassVar[MarkReading]
MARK_STATUS_UNSPECIFIED: MarkStatus
MARK_STATUS_OPEN: MarkStatus
MARK_STATUS_RESOLVED: MarkStatus
MARK_SCOPE_UNSPECIFIED: MarkScope
MARK_SCOPE_TEAM: MarkScope
MARK_SCOPE_PERSONAL: MarkScope
MARK_READING_UNSPECIFIED: MarkReading
MARK_READING_UNCHANGED: MarkReading
MARK_READING_CHANGED: MarkReading
MARK_READING_MISSING: MarkReading

class Mark(_message.Message):
    __slots__ = ("name", "design", "series", "anchor", "note", "status", "scope", "acknowledgement", "author", "create_time", "update_time", "recorded", "reading", "reading_reason", "list")
    class RecordedEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    NAME_FIELD_NUMBER: _ClassVar[int]
    DESIGN_FIELD_NUMBER: _ClassVar[int]
    SERIES_FIELD_NUMBER: _ClassVar[int]
    ANCHOR_FIELD_NUMBER: _ClassVar[int]
    NOTE_FIELD_NUMBER: _ClassVar[int]
    STATUS_FIELD_NUMBER: _ClassVar[int]
    SCOPE_FIELD_NUMBER: _ClassVar[int]
    ACKNOWLEDGEMENT_FIELD_NUMBER: _ClassVar[int]
    AUTHOR_FIELD_NUMBER: _ClassVar[int]
    CREATE_TIME_FIELD_NUMBER: _ClassVar[int]
    UPDATE_TIME_FIELD_NUMBER: _ClassVar[int]
    RECORDED_FIELD_NUMBER: _ClassVar[int]
    READING_FIELD_NUMBER: _ClassVar[int]
    READING_REASON_FIELD_NUMBER: _ClassVar[int]
    LIST_FIELD_NUMBER: _ClassVar[int]
    name: str
    design: str
    series: str
    anchor: MarkAnchor
    note: str
    status: MarkStatus
    scope: MarkScope
    acknowledgement: Acknowledgement
    author: str
    create_time: _timestamp_pb2.Timestamp
    update_time: _timestamp_pb2.Timestamp
    recorded: _containers.ScalarMap[str, str]
    reading: MarkReading
    reading_reason: str
    list: str
    def __init__(self, name: _Optional[str] = ..., design: _Optional[str] = ..., series: _Optional[str] = ..., anchor: _Optional[_Union[MarkAnchor, _Mapping]] = ..., note: _Optional[str] = ..., status: _Optional[_Union[MarkStatus, str]] = ..., scope: _Optional[_Union[MarkScope, str]] = ..., acknowledgement: _Optional[_Union[Acknowledgement, _Mapping]] = ..., author: _Optional[str] = ..., create_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., update_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., recorded: _Optional[_Mapping[str, str]] = ..., reading: _Optional[_Union[MarkReading, str]] = ..., reading_reason: _Optional[str] = ..., list: _Optional[str] = ...) -> None: ...

class MarkAnchor(_message.Message):
    __slots__ = ("component", "pin", "net", "finding")
    COMPONENT_FIELD_NUMBER: _ClassVar[int]
    PIN_FIELD_NUMBER: _ClassVar[int]
    NET_FIELD_NUMBER: _ClassVar[int]
    FINDING_FIELD_NUMBER: _ClassVar[int]
    component: str
    pin: MarkPin
    net: str
    finding: MarkFinding
    def __init__(self, component: _Optional[str] = ..., pin: _Optional[_Union[MarkPin, _Mapping]] = ..., net: _Optional[str] = ..., finding: _Optional[_Union[MarkFinding, _Mapping]] = ...) -> None: ...

class MarkPin(_message.Message):
    __slots__ = ("ref", "pin")
    REF_FIELD_NUMBER: _ClassVar[int]
    PIN_FIELD_NUMBER: _ClassVar[int]
    ref: str
    pin: str
    def __init__(self, ref: _Optional[str] = ..., pin: _Optional[str] = ...) -> None: ...

class MarkFinding(_message.Message):
    __slots__ = ("verdict_id", "rule", "subject")
    VERDICT_ID_FIELD_NUMBER: _ClassVar[int]
    RULE_FIELD_NUMBER: _ClassVar[int]
    SUBJECT_FIELD_NUMBER: _ClassVar[int]
    verdict_id: str
    rule: str
    subject: _checks_pb2.Subject
    def __init__(self, verdict_id: _Optional[str] = ..., rule: _Optional[str] = ..., subject: _Optional[_Union[_checks_pb2.Subject, _Mapping]] = ...) -> None: ...

class Acknowledgement(_message.Message):
    __slots__ = ("reason",)
    REASON_FIELD_NUMBER: _ClassVar[int]
    reason: str
    def __init__(self, reason: _Optional[str] = ...) -> None: ...

class ListMarksRequest(_message.Message):
    __slots__ = ("snapshot",)
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    def __init__(self, snapshot: _Optional[str] = ...) -> None: ...

class ListMarksResponse(_message.Message):
    __slots__ = ("marks",)
    MARKS_FIELD_NUMBER: _ClassVar[int]
    marks: _containers.RepeatedCompositeFieldContainer[Mark]
    def __init__(self, marks: _Optional[_Iterable[_Union[Mark, _Mapping]]] = ...) -> None: ...

class GetMarkRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class CreateMarkRequest(_message.Message):
    __slots__ = ("snapshot", "mark")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    MARK_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    mark: Mark
    def __init__(self, snapshot: _Optional[str] = ..., mark: _Optional[_Union[Mark, _Mapping]] = ...) -> None: ...

class UpdateMarkRequest(_message.Message):
    __slots__ = ("mark", "update_mask")
    MARK_FIELD_NUMBER: _ClassVar[int]
    UPDATE_MASK_FIELD_NUMBER: _ClassVar[int]
    mark: Mark
    update_mask: _field_mask_pb2.FieldMask
    def __init__(self, mark: _Optional[_Union[Mark, _Mapping]] = ..., update_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ...) -> None: ...

class DeleteMarkRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class BatchCreateMarksRequest(_message.Message):
    __slots__ = ("snapshot", "marks")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    MARKS_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    marks: _containers.RepeatedCompositeFieldContainer[Mark]
    def __init__(self, snapshot: _Optional[str] = ..., marks: _Optional[_Iterable[_Union[Mark, _Mapping]]] = ...) -> None: ...

class BatchCreateMarksResponse(_message.Message):
    __slots__ = ("marks", "not_found")
    MARKS_FIELD_NUMBER: _ClassVar[int]
    NOT_FOUND_FIELD_NUMBER: _ClassVar[int]
    marks: _containers.RepeatedCompositeFieldContainer[Mark]
    not_found: _containers.RepeatedScalarFieldContainer[int]
    def __init__(self, marks: _Optional[_Iterable[_Union[Mark, _Mapping]]] = ..., not_found: _Optional[_Iterable[int]] = ...) -> None: ...

class RenameMarkListRequest(_message.Message):
    __slots__ = ("snapshot", "list", "new_list")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    LIST_FIELD_NUMBER: _ClassVar[int]
    NEW_LIST_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    list: str
    new_list: str
    def __init__(self, snapshot: _Optional[str] = ..., list: _Optional[str] = ..., new_list: _Optional[str] = ...) -> None: ...

class RenameMarkListResponse(_message.Message):
    __slots__ = ("moved",)
    MOVED_FIELD_NUMBER: _ClassVar[int]
    moved: int
    def __init__(self, moved: _Optional[int] = ...) -> None: ...

class DeleteMarkListRequest(_message.Message):
    __slots__ = ("snapshot", "list")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    LIST_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    list: str
    def __init__(self, snapshot: _Optional[str] = ..., list: _Optional[str] = ...) -> None: ...

class DeleteMarkListResponse(_message.Message):
    __slots__ = ("deleted",)
    DELETED_FIELD_NUMBER: _ClassVar[int]
    deleted: int
    def __init__(self, deleted: _Optional[int] = ...) -> None: ...
