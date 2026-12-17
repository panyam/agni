from agni.v1.checks import checks_pb2 as _checks_pb2
from agni.v1.config import naming_pb2 as _naming_pb2
from agni.v1.ir import ir_pb2 as _ir_pb2
from agni.v1.webapi import tables_pb2 as _tables_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class ClaimLayer(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    CLAIM_LAYER_UNSPECIFIED: _ClassVar[ClaimLayer]
    CLAIM_LAYER_BUILTIN: _ClassVar[ClaimLayer]
    CLAIM_LAYER_SERVER: _ClassVar[ClaimLayer]
    CLAIM_LAYER_LEXICON: _ClassVar[ClaimLayer]
    CLAIM_LAYER_PROJECT: _ClassVar[ClaimLayer]
    CLAIM_LAYER_DESIGN: _ClassVar[ClaimLayer]
    CLAIM_LAYER_REQUEST: _ClassVar[ClaimLayer]
    CLAIM_LAYER_INTENT: _ClassVar[ClaimLayer]
    CLAIM_LAYER_DATASHEET: _ClassVar[ClaimLayer]
    CLAIM_LAYER_FORMAT: _ClassVar[ClaimLayer]
    CLAIM_LAYER_INFERRED: _ClassVar[ClaimLayer]
CLAIM_LAYER_UNSPECIFIED: ClaimLayer
CLAIM_LAYER_BUILTIN: ClaimLayer
CLAIM_LAYER_SERVER: ClaimLayer
CLAIM_LAYER_LEXICON: ClaimLayer
CLAIM_LAYER_PROJECT: ClaimLayer
CLAIM_LAYER_DESIGN: ClaimLayer
CLAIM_LAYER_REQUEST: ClaimLayer
CLAIM_LAYER_INTENT: ClaimLayer
CLAIM_LAYER_DATASHEET: ClaimLayer
CLAIM_LAYER_FORMAT: ClaimLayer
CLAIM_LAYER_INFERRED: ClaimLayer

class Claim(_message.Message):
    __slots__ = ("property", "layer", "layer_name", "counts", "assignment")
    PROPERTY_FIELD_NUMBER: _ClassVar[int]
    LAYER_FIELD_NUMBER: _ClassVar[int]
    LAYER_NAME_FIELD_NUMBER: _ClassVar[int]
    COUNTS_FIELD_NUMBER: _ClassVar[int]
    ASSIGNMENT_FIELD_NUMBER: _ClassVar[int]
    property: _ir_pb2.Property
    layer: ClaimLayer
    layer_name: str
    counts: bool
    assignment: str
    def __init__(self, property: _Optional[_Union[_ir_pb2.Property, _Mapping]] = ..., layer: _Optional[_Union[ClaimLayer, str]] = ..., layer_name: _Optional[str] = ..., counts: _Optional[bool] = ..., assignment: _Optional[str] = ...) -> None: ...

class ClaimAgreement(_message.Message):
    __slots__ = ("key", "agrees", "kinds", "producers", "first", "second", "statement")
    KEY_FIELD_NUMBER: _ClassVar[int]
    AGREES_FIELD_NUMBER: _ClassVar[int]
    KINDS_FIELD_NUMBER: _ClassVar[int]
    PRODUCERS_FIELD_NUMBER: _ClassVar[int]
    FIRST_FIELD_NUMBER: _ClassVar[int]
    SECOND_FIELD_NUMBER: _ClassVar[int]
    STATEMENT_FIELD_NUMBER: _ClassVar[int]
    key: str
    agrees: bool
    kinds: int
    producers: _containers.RepeatedScalarFieldContainer[str]
    first: str
    second: str
    statement: str
    def __init__(self, key: _Optional[str] = ..., agrees: _Optional[bool] = ..., kinds: _Optional[int] = ..., producers: _Optional[_Iterable[str]] = ..., first: _Optional[str] = ..., second: _Optional[str] = ..., statement: _Optional[str] = ...) -> None: ...

class ExplainEntityRequest(_message.Message):
    __slots__ = ("snapshot", "subject")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    SUBJECT_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    subject: _checks_pb2.Subject
    def __init__(self, snapshot: _Optional[str] = ..., subject: _Optional[_Union[_checks_pb2.Subject, _Mapping]] = ...) -> None: ...

class ExplainEntityResponse(_message.Message):
    __slots__ = ("subject", "claims", "agreements", "roles")
    SUBJECT_FIELD_NUMBER: _ClassVar[int]
    CLAIMS_FIELD_NUMBER: _ClassVar[int]
    AGREEMENTS_FIELD_NUMBER: _ClassVar[int]
    ROLES_FIELD_NUMBER: _ClassVar[int]
    subject: _checks_pb2.Subject
    claims: _containers.RepeatedCompositeFieldContainer[Claim]
    agreements: _containers.RepeatedCompositeFieldContainer[ClaimAgreement]
    roles: _containers.RepeatedCompositeFieldContainer[_ir_pb2.NetRole]
    def __init__(self, subject: _Optional[_Union[_checks_pb2.Subject, _Mapping]] = ..., claims: _Optional[_Iterable[_Union[Claim, _Mapping]]] = ..., agreements: _Optional[_Iterable[_Union[ClaimAgreement, _Mapping]]] = ..., roles: _Optional[_Iterable[_Union[_ir_pb2.NetRole, _Mapping]]] = ...) -> None: ...

class ListClaimsRequest(_message.Message):
    __slots__ = ("snapshot", "filter", "page_size", "page_token")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    FILTER_FIELD_NUMBER: _ClassVar[int]
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    filter: str
    page_size: int
    page_token: str
    def __init__(self, snapshot: _Optional[str] = ..., filter: _Optional[str] = ..., page_size: _Optional[int] = ..., page_token: _Optional[str] = ...) -> None: ...

class ListClaimsResponse(_message.Message):
    __slots__ = ("claims", "next_page_token", "total_size")
    CLAIMS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    TOTAL_SIZE_FIELD_NUMBER: _ClassVar[int]
    claims: _tables_pb2.Table
    next_page_token: str
    total_size: int
    def __init__(self, claims: _Optional[_Union[_tables_pb2.Table, _Mapping]] = ..., next_page_token: _Optional[str] = ..., total_size: _Optional[int] = ...) -> None: ...

class AssignmentOperation(_message.Message):
    __slots__ = ("put", "remove")
    PUT_FIELD_NUMBER: _ClassVar[int]
    REMOVE_FIELD_NUMBER: _ClassVar[int]
    put: _naming_pb2.Assignment
    remove: str
    def __init__(self, put: _Optional[_Union[_naming_pb2.Assignment, _Mapping]] = ..., remove: _Optional[str] = ...) -> None: ...

class CompareAssignmentsRequest(_message.Message):
    __slots__ = ("snapshots", "operations")
    SNAPSHOTS_FIELD_NUMBER: _ClassVar[int]
    OPERATIONS_FIELD_NUMBER: _ClassVar[int]
    snapshots: _containers.RepeatedScalarFieldContainer[str]
    operations: _containers.RepeatedCompositeFieldContainer[AssignmentOperation]
    def __init__(self, snapshots: _Optional[_Iterable[str]] = ..., operations: _Optional[_Iterable[_Union[AssignmentOperation, _Mapping]]] = ...) -> None: ...

class CompareAssignmentsResponse(_message.Message):
    __slots__ = ("tables",)
    TABLES_FIELD_NUMBER: _ClassVar[int]
    tables: _containers.RepeatedCompositeFieldContainer[_tables_pb2.Table]
    def __init__(self, tables: _Optional[_Iterable[_Union[_tables_pb2.Table, _Mapping]]] = ...) -> None: ...

class GetAssignmentRequest(_message.Message):
    __slots__ = ("snapshot", "assignment")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    ASSIGNMENT_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    assignment: str
    def __init__(self, snapshot: _Optional[str] = ..., assignment: _Optional[str] = ...) -> None: ...

class ListAssignmentsRequest(_message.Message):
    __slots__ = ("snapshot",)
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    def __init__(self, snapshot: _Optional[str] = ...) -> None: ...

class ListAssignmentsResponse(_message.Message):
    __slots__ = ("assignments",)
    ASSIGNMENTS_FIELD_NUMBER: _ClassVar[int]
    assignments: _containers.RepeatedCompositeFieldContainer[EffectiveAssignment]
    def __init__(self, assignments: _Optional[_Iterable[_Union[EffectiveAssignment, _Mapping]]] = ...) -> None: ...

class EffectiveAssignment(_message.Message):
    __slots__ = ("assignment", "layer", "layer_name", "lexicon", "patterns")
    ASSIGNMENT_FIELD_NUMBER: _ClassVar[int]
    LAYER_FIELD_NUMBER: _ClassVar[int]
    LAYER_NAME_FIELD_NUMBER: _ClassVar[int]
    LEXICON_FIELD_NUMBER: _ClassVar[int]
    PATTERNS_FIELD_NUMBER: _ClassVar[int]
    assignment: _naming_pb2.Assignment
    layer: ClaimLayer
    layer_name: str
    lexicon: str
    patterns: _containers.RepeatedCompositeFieldContainer[AssignmentPattern]
    def __init__(self, assignment: _Optional[_Union[_naming_pb2.Assignment, _Mapping]] = ..., layer: _Optional[_Union[ClaimLayer, str]] = ..., layer_name: _Optional[str] = ..., lexicon: _Optional[str] = ..., patterns: _Optional[_Iterable[_Union[AssignmentPattern, _Mapping]]] = ...) -> None: ...

class AssignmentPattern(_message.Message):
    __slots__ = ("pattern", "layer")
    PATTERN_FIELD_NUMBER: _ClassVar[int]
    LAYER_FIELD_NUMBER: _ClassVar[int]
    pattern: str
    layer: ClaimLayer
    def __init__(self, pattern: _Optional[str] = ..., layer: _Optional[_Union[ClaimLayer, str]] = ...) -> None: ...

class ListLensKeysRequest(_message.Message):
    __slots__ = ("snapshot",)
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    def __init__(self, snapshot: _Optional[str] = ...) -> None: ...

class ListLensKeysResponse(_message.Message):
    __slots__ = ("keys",)
    KEYS_FIELD_NUMBER: _ClassVar[int]
    keys: _containers.RepeatedCompositeFieldContainer[LensKey]
    def __init__(self, keys: _Optional[_Iterable[_Union[LensKey, _Mapping]]] = ...) -> None: ...

class LensKey(_message.Message):
    __slots__ = ("key", "nets", "values")
    KEY_FIELD_NUMBER: _ClassVar[int]
    NETS_FIELD_NUMBER: _ClassVar[int]
    VALUES_FIELD_NUMBER: _ClassVar[int]
    key: str
    nets: int
    values: int
    def __init__(self, key: _Optional[str] = ..., nets: _Optional[int] = ..., values: _Optional[int] = ...) -> None: ...

class ListKeyValuesRequest(_message.Message):
    __slots__ = ("snapshot", "key")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    KEY_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    key: str
    def __init__(self, snapshot: _Optional[str] = ..., key: _Optional[str] = ...) -> None: ...

class ListKeyValuesResponse(_message.Message):
    __slots__ = ("nets",)
    NETS_FIELD_NUMBER: _ClassVar[int]
    nets: _containers.RepeatedCompositeFieldContainer[NetValue]
    def __init__(self, nets: _Optional[_Iterable[_Union[NetValue, _Mapping]]] = ...) -> None: ...

class NetValue(_message.Message):
    __slots__ = ("net", "value", "disagrees")
    NET_FIELD_NUMBER: _ClassVar[int]
    VALUE_FIELD_NUMBER: _ClassVar[int]
    DISAGREES_FIELD_NUMBER: _ClassVar[int]
    net: str
    value: str
    disagrees: bool
    def __init__(self, net: _Optional[str] = ..., value: _Optional[str] = ..., disagrees: _Optional[bool] = ...) -> None: ...
