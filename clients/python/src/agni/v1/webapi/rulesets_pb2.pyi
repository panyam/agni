import datetime

from agni.v1.config import naming_pb2 as _naming_pb2
from agni.v1.config import packs_pb2 as _packs_pb2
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

class RuleSetConfig(_message.Message):
    __slots__ = ("rule_uris", "query_set_uris", "profile_uris", "param_uris", "checklists", "naming_namespace", "naming_rules", "edge_classes", "group_kinds", "asserts", "datasheet_uris")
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
    RULE_URIS_FIELD_NUMBER: _ClassVar[int]
    QUERY_SET_URIS_FIELD_NUMBER: _ClassVar[int]
    PROFILE_URIS_FIELD_NUMBER: _ClassVar[int]
    PARAM_URIS_FIELD_NUMBER: _ClassVar[int]
    CHECKLISTS_FIELD_NUMBER: _ClassVar[int]
    NAMING_NAMESPACE_FIELD_NUMBER: _ClassVar[int]
    NAMING_RULES_FIELD_NUMBER: _ClassVar[int]
    EDGE_CLASSES_FIELD_NUMBER: _ClassVar[int]
    GROUP_KINDS_FIELD_NUMBER: _ClassVar[int]
    ASSERTS_FIELD_NUMBER: _ClassVar[int]
    DATASHEET_URIS_FIELD_NUMBER: _ClassVar[int]
    rule_uris: _containers.RepeatedScalarFieldContainer[str]
    query_set_uris: _containers.RepeatedScalarFieldContainer[str]
    profile_uris: _containers.RepeatedScalarFieldContainer[str]
    param_uris: _containers.RepeatedScalarFieldContainer[str]
    checklists: _containers.RepeatedCompositeFieldContainer[_config_pb2.NamedChecklist]
    naming_namespace: str
    naming_rules: _containers.RepeatedCompositeFieldContainer[_naming_pb2.NamingRule]
    edge_classes: _containers.MessageMap[str, _packs_pb2.EdgeClass]
    group_kinds: _containers.MessageMap[str, _packs_pb2.GroupKind]
    asserts: _containers.RepeatedCompositeFieldContainer[_packs_pb2.Assert]
    datasheet_uris: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, rule_uris: _Optional[_Iterable[str]] = ..., query_set_uris: _Optional[_Iterable[str]] = ..., profile_uris: _Optional[_Iterable[str]] = ..., param_uris: _Optional[_Iterable[str]] = ..., checklists: _Optional[_Iterable[_Union[_config_pb2.NamedChecklist, _Mapping]]] = ..., naming_namespace: _Optional[str] = ..., naming_rules: _Optional[_Iterable[_Union[_naming_pb2.NamingRule, _Mapping]]] = ..., edge_classes: _Optional[_Mapping[str, _packs_pb2.EdgeClass]] = ..., group_kinds: _Optional[_Mapping[str, _packs_pb2.GroupKind]] = ..., asserts: _Optional[_Iterable[_Union[_packs_pb2.Assert, _Mapping]]] = ..., datasheet_uris: _Optional[_Iterable[str]] = ...) -> None: ...

class RuleSet(_message.Message):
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
    config: RuleSetConfig
    files: _containers.RepeatedCompositeFieldContainer[_snapshot_pb2.SnapshotFile]
    uri: str
    hash: str
    update_time: _timestamp_pb2.Timestamp
    source: _designs_pb2.ArtifactSource
    def __init__(self, name: _Optional[str] = ..., title: _Optional[str] = ..., config: _Optional[_Union[RuleSetConfig, _Mapping]] = ..., files: _Optional[_Iterable[_Union[_snapshot_pb2.SnapshotFile, _Mapping]]] = ..., uri: _Optional[str] = ..., hash: _Optional[str] = ..., update_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., source: _Optional[_Union[_designs_pb2.ArtifactSource, _Mapping]] = ...) -> None: ...

class CreateRuleSetRequest(_message.Message):
    __slots__ = ("rule_set_id", "rule_set")
    RULE_SET_ID_FIELD_NUMBER: _ClassVar[int]
    RULE_SET_FIELD_NUMBER: _ClassVar[int]
    rule_set_id: str
    rule_set: RuleSet
    def __init__(self, rule_set_id: _Optional[str] = ..., rule_set: _Optional[_Union[RuleSet, _Mapping]] = ...) -> None: ...

class GetRuleSetRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class ListRuleSetsRequest(_message.Message):
    __slots__ = ("page_size", "page_token", "filter")
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    FILTER_FIELD_NUMBER: _ClassVar[int]
    page_size: int
    page_token: str
    filter: str
    def __init__(self, page_size: _Optional[int] = ..., page_token: _Optional[str] = ..., filter: _Optional[str] = ...) -> None: ...

class ListRuleSetsResponse(_message.Message):
    __slots__ = ("rule_sets", "next_page_token")
    RULE_SETS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    rule_sets: _containers.RepeatedCompositeFieldContainer[RuleSet]
    next_page_token: str
    def __init__(self, rule_sets: _Optional[_Iterable[_Union[RuleSet, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class UpdateRuleSetRequest(_message.Message):
    __slots__ = ("rule_set", "update_mask")
    RULE_SET_FIELD_NUMBER: _ClassVar[int]
    UPDATE_MASK_FIELD_NUMBER: _ClassVar[int]
    rule_set: RuleSet
    update_mask: _field_mask_pb2.FieldMask
    def __init__(self, rule_set: _Optional[_Union[RuleSet, _Mapping]] = ..., update_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ...) -> None: ...

class DeleteRuleSetRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class ImportRuleSetFilesRequest(_message.Message):
    __slots__ = ("rule_set_id", "files", "title")
    RULE_SET_ID_FIELD_NUMBER: _ClassVar[int]
    FILES_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    rule_set_id: str
    files: _containers.RepeatedCompositeFieldContainer[_snapshot_pb2.SnapshotFile]
    title: str
    def __init__(self, rule_set_id: _Optional[str] = ..., files: _Optional[_Iterable[_Union[_snapshot_pb2.SnapshotFile, _Mapping]]] = ..., title: _Optional[str] = ...) -> None: ...

class LinkRuleSetRequest(_message.Message):
    __slots__ = ("rule_set_id", "source", "title")
    RULE_SET_ID_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    rule_set_id: str
    source: _designs_pb2.ArtifactSource
    title: str
    def __init__(self, rule_set_id: _Optional[str] = ..., source: _Optional[_Union[_designs_pb2.ArtifactSource, _Mapping]] = ..., title: _Optional[str] = ...) -> None: ...

class UnlinkRuleSetRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class SyncRuleSetRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class SyncRuleSetResponse(_message.Message):
    __slots__ = ("rule_set", "from_version", "to_version", "changed")
    RULE_SET_FIELD_NUMBER: _ClassVar[int]
    FROM_VERSION_FIELD_NUMBER: _ClassVar[int]
    TO_VERSION_FIELD_NUMBER: _ClassVar[int]
    CHANGED_FIELD_NUMBER: _ClassVar[int]
    rule_set: RuleSet
    from_version: str
    to_version: str
    changed: bool
    def __init__(self, rule_set: _Optional[_Union[RuleSet, _Mapping]] = ..., from_version: _Optional[str] = ..., to_version: _Optional[str] = ..., changed: _Optional[bool] = ...) -> None: ...

class ListRuleSetPartsRequest(_message.Message):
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

class GetRuleSetPartRequest(_message.Message):
    __slots__ = ("name", "draft")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DRAFT_FIELD_NUMBER: _ClassVar[int]
    name: str
    draft: str
    def __init__(self, name: _Optional[str] = ..., draft: _Optional[str] = ...) -> None: ...

class RuleSetEdgeClass(_message.Message):
    __slots__ = ("name", "edge_class")
    NAME_FIELD_NUMBER: _ClassVar[int]
    EDGE_CLASS_FIELD_NUMBER: _ClassVar[int]
    name: str
    edge_class: _packs_pb2.EdgeClass
    def __init__(self, name: _Optional[str] = ..., edge_class: _Optional[_Union[_packs_pb2.EdgeClass, _Mapping]] = ...) -> None: ...

class RuleSetGroupKind(_message.Message):
    __slots__ = ("name", "group_kind")
    NAME_FIELD_NUMBER: _ClassVar[int]
    GROUP_KIND_FIELD_NUMBER: _ClassVar[int]
    name: str
    group_kind: _packs_pb2.GroupKind
    def __init__(self, name: _Optional[str] = ..., group_kind: _Optional[_Union[_packs_pb2.GroupKind, _Mapping]] = ...) -> None: ...

class RuleSetAssert(_message.Message):
    __slots__ = ("name", "assertion")
    NAME_FIELD_NUMBER: _ClassVar[int]
    ASSERTION_FIELD_NUMBER: _ClassVar[int]
    name: str
    assertion: _packs_pb2.Assert
    def __init__(self, name: _Optional[str] = ..., assertion: _Optional[_Union[_packs_pb2.Assert, _Mapping]] = ...) -> None: ...

class ListRuleSetEdgeClassesResponse(_message.Message):
    __slots__ = ("edge_classes", "next_page_token")
    EDGE_CLASSES_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    edge_classes: _containers.RepeatedCompositeFieldContainer[RuleSetEdgeClass]
    next_page_token: str
    def __init__(self, edge_classes: _Optional[_Iterable[_Union[RuleSetEdgeClass, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class ListRuleSetGroupKindsResponse(_message.Message):
    __slots__ = ("group_kinds", "next_page_token")
    GROUP_KINDS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    group_kinds: _containers.RepeatedCompositeFieldContainer[RuleSetGroupKind]
    next_page_token: str
    def __init__(self, group_kinds: _Optional[_Iterable[_Union[RuleSetGroupKind, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class ListRuleSetAssertsResponse(_message.Message):
    __slots__ = ("asserts", "next_page_token")
    ASSERTS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    asserts: _containers.RepeatedCompositeFieldContainer[RuleSetAssert]
    next_page_token: str
    def __init__(self, asserts: _Optional[_Iterable[_Union[RuleSetAssert, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class RenderRuleSetRequest(_message.Message):
    __slots__ = ("name", "config", "title")
    NAME_FIELD_NUMBER: _ClassVar[int]
    CONFIG_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    name: str
    config: RuleSetConfig
    title: str
    def __init__(self, name: _Optional[str] = ..., config: _Optional[_Union[RuleSetConfig, _Mapping]] = ..., title: _Optional[str] = ...) -> None: ...
