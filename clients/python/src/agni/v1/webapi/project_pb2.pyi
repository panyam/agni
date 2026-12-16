import datetime

from agni.v1.webapi import config_pb2 as _config_pb2
from google.protobuf import field_mask_pb2 as _field_mask_pb2
from google.protobuf import empty_pb2 as _empty_pb2
from google.protobuf import timestamp_pb2 as _timestamp_pb2
from agni.v1.webapi import read_config_pb2 as _read_config_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class RelatedKind(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    RELATED_KIND_UNSPECIFIED: _ClassVar[RelatedKind]
    RELATED_KIND_INCORPORATES: _ClassVar[RelatedKind]
    RELATED_KIND_VARIANT_OF: _ClassVar[RelatedKind]

class SourceChange(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    SOURCE_CHANGE_UNSPECIFIED: _ClassVar[SourceChange]
    SOURCE_CHANGE_SYNC: _ClassVar[SourceChange]
    SOURCE_CHANGE_MARK: _ClassVar[SourceChange]
RELATED_KIND_UNSPECIFIED: RelatedKind
RELATED_KIND_INCORPORATES: RelatedKind
RELATED_KIND_VARIANT_OF: RelatedKind
SOURCE_CHANGE_UNSPECIFIED: SourceChange
SOURCE_CHANGE_SYNC: SourceChange
SOURCE_CHANGE_MARK: SourceChange

class Project(_message.Message):
    __slots__ = ("name", "title", "uri", "config", "default_rule_sets", "default_libraries", "read_config", "check_config")
    NAME_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    URI_FIELD_NUMBER: _ClassVar[int]
    CONFIG_FIELD_NUMBER: _ClassVar[int]
    DEFAULT_RULE_SETS_FIELD_NUMBER: _ClassVar[int]
    DEFAULT_LIBRARIES_FIELD_NUMBER: _ClassVar[int]
    READ_CONFIG_FIELD_NUMBER: _ClassVar[int]
    CHECK_CONFIG_FIELD_NUMBER: _ClassVar[int]
    name: str
    title: str
    uri: str
    config: _config_pb2.AnalysisConfig
    default_rule_sets: _containers.RepeatedScalarFieldContainer[str]
    default_libraries: _containers.RepeatedScalarFieldContainer[str]
    read_config: _read_config_pb2.ReadConfig
    check_config: _read_config_pb2.CheckConfig
    def __init__(self, name: _Optional[str] = ..., title: _Optional[str] = ..., uri: _Optional[str] = ..., config: _Optional[_Union[_config_pb2.AnalysisConfig, _Mapping]] = ..., default_rule_sets: _Optional[_Iterable[str]] = ..., default_libraries: _Optional[_Iterable[str]] = ..., read_config: _Optional[_Union[_read_config_pb2.ReadConfig, _Mapping]] = ..., check_config: _Optional[_Union[_read_config_pb2.CheckConfig, _Mapping]] = ...) -> None: ...

class Design(_message.Message):
    __slots__ = ("name", "title", "uri", "entry_uri", "companion_uris", "bom_uri", "config", "series", "revision", "predecessor", "related", "archived", "archive_time", "removed_predecessor", "removed_related", "libraries_update_time", "flatten_hierarchy", "update_time", "artifacts", "read_only", "libraries", "access_sources", "on_source_change", "routing_key", "ship_report", "freeze_time", "pinned_rule_sets", "read_config", "check_config")
    NAME_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    URI_FIELD_NUMBER: _ClassVar[int]
    ENTRY_URI_FIELD_NUMBER: _ClassVar[int]
    COMPANION_URIS_FIELD_NUMBER: _ClassVar[int]
    BOM_URI_FIELD_NUMBER: _ClassVar[int]
    CONFIG_FIELD_NUMBER: _ClassVar[int]
    SERIES_FIELD_NUMBER: _ClassVar[int]
    REVISION_FIELD_NUMBER: _ClassVar[int]
    PREDECESSOR_FIELD_NUMBER: _ClassVar[int]
    RELATED_FIELD_NUMBER: _ClassVar[int]
    ARCHIVED_FIELD_NUMBER: _ClassVar[int]
    ARCHIVE_TIME_FIELD_NUMBER: _ClassVar[int]
    REMOVED_PREDECESSOR_FIELD_NUMBER: _ClassVar[int]
    REMOVED_RELATED_FIELD_NUMBER: _ClassVar[int]
    LIBRARIES_UPDATE_TIME_FIELD_NUMBER: _ClassVar[int]
    FLATTEN_HIERARCHY_FIELD_NUMBER: _ClassVar[int]
    UPDATE_TIME_FIELD_NUMBER: _ClassVar[int]
    ARTIFACTS_FIELD_NUMBER: _ClassVar[int]
    READ_ONLY_FIELD_NUMBER: _ClassVar[int]
    LIBRARIES_FIELD_NUMBER: _ClassVar[int]
    ACCESS_SOURCES_FIELD_NUMBER: _ClassVar[int]
    ON_SOURCE_CHANGE_FIELD_NUMBER: _ClassVar[int]
    ROUTING_KEY_FIELD_NUMBER: _ClassVar[int]
    SHIP_REPORT_FIELD_NUMBER: _ClassVar[int]
    FREEZE_TIME_FIELD_NUMBER: _ClassVar[int]
    PINNED_RULE_SETS_FIELD_NUMBER: _ClassVar[int]
    READ_CONFIG_FIELD_NUMBER: _ClassVar[int]
    CHECK_CONFIG_FIELD_NUMBER: _ClassVar[int]
    name: str
    title: str
    uri: str
    entry_uri: str
    companion_uris: _containers.RepeatedScalarFieldContainer[str]
    bom_uri: str
    config: _config_pb2.AnalysisConfig
    series: str
    revision: int
    predecessor: str
    related: _containers.RepeatedCompositeFieldContainer[RelatedDesign]
    archived: bool
    archive_time: _timestamp_pb2.Timestamp
    removed_predecessor: RemovedDesign
    removed_related: _containers.RepeatedCompositeFieldContainer[RemovedDesign]
    libraries_update_time: _timestamp_pb2.Timestamp
    flatten_hierarchy: bool
    update_time: _timestamp_pb2.Timestamp
    artifacts: _containers.RepeatedScalarFieldContainer[str]
    read_only: bool
    libraries: _containers.RepeatedScalarFieldContainer[str]
    access_sources: _containers.RepeatedScalarFieldContainer[str]
    on_source_change: SourceChange
    routing_key: str
    ship_report: str
    freeze_time: _timestamp_pb2.Timestamp
    pinned_rule_sets: _containers.RepeatedScalarFieldContainer[str]
    read_config: _read_config_pb2.ReadConfig
    check_config: _read_config_pb2.CheckConfig
    def __init__(self, name: _Optional[str] = ..., title: _Optional[str] = ..., uri: _Optional[str] = ..., entry_uri: _Optional[str] = ..., companion_uris: _Optional[_Iterable[str]] = ..., bom_uri: _Optional[str] = ..., config: _Optional[_Union[_config_pb2.AnalysisConfig, _Mapping]] = ..., series: _Optional[str] = ..., revision: _Optional[int] = ..., predecessor: _Optional[str] = ..., related: _Optional[_Iterable[_Union[RelatedDesign, _Mapping]]] = ..., archived: _Optional[bool] = ..., archive_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., removed_predecessor: _Optional[_Union[RemovedDesign, _Mapping]] = ..., removed_related: _Optional[_Iterable[_Union[RemovedDesign, _Mapping]]] = ..., libraries_update_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., flatten_hierarchy: _Optional[bool] = ..., update_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., artifacts: _Optional[_Iterable[str]] = ..., read_only: _Optional[bool] = ..., libraries: _Optional[_Iterable[str]] = ..., access_sources: _Optional[_Iterable[str]] = ..., on_source_change: _Optional[_Union[SourceChange, str]] = ..., routing_key: _Optional[str] = ..., ship_report: _Optional[str] = ..., freeze_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., pinned_rule_sets: _Optional[_Iterable[str]] = ..., read_config: _Optional[_Union[_read_config_pb2.ReadConfig, _Mapping]] = ..., check_config: _Optional[_Union[_read_config_pb2.CheckConfig, _Mapping]] = ...) -> None: ...

class RelatedDesign(_message.Message):
    __slots__ = ("design", "kind")
    DESIGN_FIELD_NUMBER: _ClassVar[int]
    KIND_FIELD_NUMBER: _ClassVar[int]
    design: str
    kind: RelatedKind
    def __init__(self, design: _Optional[str] = ..., kind: _Optional[_Union[RelatedKind, str]] = ...) -> None: ...

class RemovedDesign(_message.Message):
    __slots__ = ("design", "title", "content_hash", "kind", "remove_time")
    DESIGN_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    CONTENT_HASH_FIELD_NUMBER: _ClassVar[int]
    KIND_FIELD_NUMBER: _ClassVar[int]
    REMOVE_TIME_FIELD_NUMBER: _ClassVar[int]
    design: str
    title: str
    content_hash: str
    kind: RelatedKind
    remove_time: _timestamp_pb2.Timestamp
    def __init__(self, design: _Optional[str] = ..., title: _Optional[str] = ..., content_hash: _Optional[str] = ..., kind: _Optional[_Union[RelatedKind, str]] = ..., remove_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class Series(_message.Message):
    __slots__ = ("name", "title", "project", "latest_revision", "update_time", "archived")
    NAME_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    PROJECT_FIELD_NUMBER: _ClassVar[int]
    LATEST_REVISION_FIELD_NUMBER: _ClassVar[int]
    UPDATE_TIME_FIELD_NUMBER: _ClassVar[int]
    ARCHIVED_FIELD_NUMBER: _ClassVar[int]
    name: str
    title: str
    project: str
    latest_revision: int
    update_time: _timestamp_pb2.Timestamp
    archived: bool
    def __init__(self, name: _Optional[str] = ..., title: _Optional[str] = ..., project: _Optional[str] = ..., latest_revision: _Optional[int] = ..., update_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., archived: _Optional[bool] = ...) -> None: ...

class CreateSeriesRequest(_message.Message):
    __slots__ = ("series_id", "series")
    SERIES_ID_FIELD_NUMBER: _ClassVar[int]
    SERIES_FIELD_NUMBER: _ClassVar[int]
    series_id: str
    series: Series
    def __init__(self, series_id: _Optional[str] = ..., series: _Optional[_Union[Series, _Mapping]] = ...) -> None: ...

class GetSeriesRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class ListSeriesRequest(_message.Message):
    __slots__ = ("page_size", "page_token", "filter", "show_archived")
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    FILTER_FIELD_NUMBER: _ClassVar[int]
    SHOW_ARCHIVED_FIELD_NUMBER: _ClassVar[int]
    page_size: int
    page_token: str
    filter: str
    show_archived: bool
    def __init__(self, page_size: _Optional[int] = ..., page_token: _Optional[str] = ..., filter: _Optional[str] = ..., show_archived: _Optional[bool] = ...) -> None: ...

class ListSeriesResponse(_message.Message):
    __slots__ = ("series", "next_page_token")
    SERIES_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    series: _containers.RepeatedCompositeFieldContainer[Series]
    next_page_token: str
    def __init__(self, series: _Optional[_Iterable[_Union[Series, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class UpdateSeriesRequest(_message.Message):
    __slots__ = ("series", "update_mask")
    SERIES_FIELD_NUMBER: _ClassVar[int]
    UPDATE_MASK_FIELD_NUMBER: _ClassVar[int]
    series: Series
    update_mask: _field_mask_pb2.FieldMask
    def __init__(self, series: _Optional[_Union[Series, _Mapping]] = ..., update_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ...) -> None: ...

class DeleteSeriesRequest(_message.Message):
    __slots__ = ("name", "force")
    NAME_FIELD_NUMBER: _ClassVar[int]
    FORCE_FIELD_NUMBER: _ClassVar[int]
    name: str
    force: bool
    def __init__(self, name: _Optional[str] = ..., force: _Optional[bool] = ...) -> None: ...

class GetProjectRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class ListProjectsRequest(_message.Message):
    __slots__ = ("page_size", "page_token", "filter")
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    FILTER_FIELD_NUMBER: _ClassVar[int]
    page_size: int
    page_token: str
    filter: str
    def __init__(self, page_size: _Optional[int] = ..., page_token: _Optional[str] = ..., filter: _Optional[str] = ...) -> None: ...

class ListProjectsResponse(_message.Message):
    __slots__ = ("projects", "next_page_token")
    PROJECTS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    projects: _containers.RepeatedCompositeFieldContainer[Project]
    next_page_token: str
    def __init__(self, projects: _Optional[_Iterable[_Union[Project, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class CreateProjectRequest(_message.Message):
    __slots__ = ("project_id", "project")
    PROJECT_ID_FIELD_NUMBER: _ClassVar[int]
    PROJECT_FIELD_NUMBER: _ClassVar[int]
    project_id: str
    project: Project
    def __init__(self, project_id: _Optional[str] = ..., project: _Optional[_Union[Project, _Mapping]] = ...) -> None: ...

class UpdateProjectRequest(_message.Message):
    __slots__ = ("project", "update_mask")
    PROJECT_FIELD_NUMBER: _ClassVar[int]
    UPDATE_MASK_FIELD_NUMBER: _ClassVar[int]
    project: Project
    update_mask: _field_mask_pb2.FieldMask
    def __init__(self, project: _Optional[_Union[Project, _Mapping]] = ..., update_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ...) -> None: ...

class DeleteProjectRequest(_message.Message):
    __slots__ = ("name", "force")
    NAME_FIELD_NUMBER: _ClassVar[int]
    FORCE_FIELD_NUMBER: _ClassVar[int]
    name: str
    force: bool
    def __init__(self, name: _Optional[str] = ..., force: _Optional[bool] = ...) -> None: ...

class ResolveDesignRequest(_message.Message):
    __slots__ = ("uri",)
    URI_FIELD_NUMBER: _ClassVar[int]
    uri: str
    def __init__(self, uri: _Optional[str] = ...) -> None: ...

class ResolveDesignResponse(_message.Message):
    __slots__ = ("design", "project")
    DESIGN_FIELD_NUMBER: _ClassVar[int]
    PROJECT_FIELD_NUMBER: _ClassVar[int]
    design: Design
    project: Project
    def __init__(self, design: _Optional[_Union[Design, _Mapping]] = ..., project: _Optional[_Union[Project, _Mapping]] = ...) -> None: ...
