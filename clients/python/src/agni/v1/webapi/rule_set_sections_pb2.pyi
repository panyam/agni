from agni.v1.webapi import rulesets_pb2 as _rulesets_pb2
from google.protobuf import empty_pb2 as _empty_pb2
from google.protobuf import field_mask_pb2 as _field_mask_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class BatchGetRuleSetPartsRequest(_message.Message):
    __slots__ = ("parent", "names", "draft")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    NAMES_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    parent: str
    names: _containers.RepeatedScalarFieldContainer[str]
    draft: str
    def __init__(self, parent: _Optional[str] = ..., names: _Optional[_Iterable[str]] = ..., draft: _Optional[str] = ...) -> None: ...

class DeleteRuleSetPartRequest(_message.Message):
    __slots__ = ("name", "draft")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    name: str
    draft: str
    def __init__(self, name: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class CreateRuleSetEdgeClassRequest(_message.Message):
    __slots__ = ("parent", "edge_class_id", "edge_class", "draft")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    EDGE_CLASS_ID_FIELD_NUMBER: _ClassVar[int]
    EDGE_CLASS_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    parent: str
    edge_class_id: str
    edge_class: _rulesets_pb2.RuleSetEdgeClass
    draft: str
    def __init__(self, parent: _Optional[str] = ..., edge_class_id: _Optional[str] = ..., edge_class: _Optional[_Union[_rulesets_pb2.RuleSetEdgeClass, _Mapping]] = ..., draft: _Optional[str] = ...) -> None: ...

class UpdateRuleSetEdgeClassRequest(_message.Message):
    __slots__ = ("edge_class", "update_mask", "draft", "allow_missing")
    EDGE_CLASS_FIELD_NUMBER: _ClassVar[int]
    UPDATE_MASK_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    ALLOW_MISSING_FIELD_NUMBER: _ClassVar[int]
    edge_class: _rulesets_pb2.RuleSetEdgeClass
    update_mask: _field_mask_pb2.FieldMask
    draft: str
    allow_missing: bool
    def __init__(self, edge_class: _Optional[_Union[_rulesets_pb2.RuleSetEdgeClass, _Mapping]] = ..., update_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ..., draft: _Optional[str] = ..., allow_missing: _Optional[bool] = ...) -> None: ...

class BatchUpdateRuleSetEdgeClassesRequest(_message.Message):
    __slots__ = ("parent", "draft", "requests")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    REQUESTS_FIELD_NUMBER: _ClassVar[int]
    parent: str
    draft: str
    requests: _containers.RepeatedCompositeFieldContainer[UpdateRuleSetEdgeClassRequest]
    def __init__(self, parent: _Optional[str] = ..., draft: _Optional[str] = ..., requests: _Optional[_Iterable[_Union[UpdateRuleSetEdgeClassRequest, _Mapping]]] = ...) -> None: ...

class CreateRuleSetGroupKindRequest(_message.Message):
    __slots__ = ("parent", "group_kind_id", "group_kind", "draft")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    GROUP_KIND_ID_FIELD_NUMBER: _ClassVar[int]
    GROUP_KIND_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    parent: str
    group_kind_id: str
    group_kind: _rulesets_pb2.RuleSetGroupKind
    draft: str
    def __init__(self, parent: _Optional[str] = ..., group_kind_id: _Optional[str] = ..., group_kind: _Optional[_Union[_rulesets_pb2.RuleSetGroupKind, _Mapping]] = ..., draft: _Optional[str] = ...) -> None: ...

class UpdateRuleSetGroupKindRequest(_message.Message):
    __slots__ = ("group_kind", "update_mask", "draft", "allow_missing")
    GROUP_KIND_FIELD_NUMBER: _ClassVar[int]
    UPDATE_MASK_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    ALLOW_MISSING_FIELD_NUMBER: _ClassVar[int]
    group_kind: _rulesets_pb2.RuleSetGroupKind
    update_mask: _field_mask_pb2.FieldMask
    draft: str
    allow_missing: bool
    def __init__(self, group_kind: _Optional[_Union[_rulesets_pb2.RuleSetGroupKind, _Mapping]] = ..., update_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ..., draft: _Optional[str] = ..., allow_missing: _Optional[bool] = ...) -> None: ...

class BatchUpdateRuleSetGroupKindsRequest(_message.Message):
    __slots__ = ("parent", "draft", "requests")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    REQUESTS_FIELD_NUMBER: _ClassVar[int]
    parent: str
    draft: str
    requests: _containers.RepeatedCompositeFieldContainer[UpdateRuleSetGroupKindRequest]
    def __init__(self, parent: _Optional[str] = ..., draft: _Optional[str] = ..., requests: _Optional[_Iterable[_Union[UpdateRuleSetGroupKindRequest, _Mapping]]] = ...) -> None: ...

class CreateRuleSetAssertRequest(_message.Message):
    __slots__ = ("parent", "assert_id", "assertion", "draft")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    ASSERT_ID_FIELD_NUMBER: _ClassVar[int]
    ASSERTION_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    parent: str
    assert_id: str
    assertion: _rulesets_pb2.RuleSetAssert
    draft: str
    def __init__(self, parent: _Optional[str] = ..., assert_id: _Optional[str] = ..., assertion: _Optional[_Union[_rulesets_pb2.RuleSetAssert, _Mapping]] = ..., draft: _Optional[str] = ...) -> None: ...

class UpdateRuleSetAssertRequest(_message.Message):
    __slots__ = ("assertion", "update_mask", "draft", "allow_missing")
    ASSERTION_FIELD_NUMBER: _ClassVar[int]
    UPDATE_MASK_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    ALLOW_MISSING_FIELD_NUMBER: _ClassVar[int]
    assertion: _rulesets_pb2.RuleSetAssert
    update_mask: _field_mask_pb2.FieldMask
    draft: str
    allow_missing: bool
    def __init__(self, assertion: _Optional[_Union[_rulesets_pb2.RuleSetAssert, _Mapping]] = ..., update_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ..., draft: _Optional[str] = ..., allow_missing: _Optional[bool] = ...) -> None: ...

class BatchUpdateRuleSetAssertsRequest(_message.Message):
    __slots__ = ("parent", "draft", "requests")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    REQUESTS_FIELD_NUMBER: _ClassVar[int]
    parent: str
    draft: str
    requests: _containers.RepeatedCompositeFieldContainer[UpdateRuleSetAssertRequest]
    def __init__(self, parent: _Optional[str] = ..., draft: _Optional[str] = ..., requests: _Optional[_Iterable[_Union[UpdateRuleSetAssertRequest, _Mapping]]] = ...) -> None: ...
