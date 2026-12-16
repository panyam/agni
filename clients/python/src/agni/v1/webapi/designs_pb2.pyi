import datetime

from agni.v1.checks import checks_pb2 as _checks_pb2
from agni.v1.webapi import checks_pb2 as _checks_pb2_1
from agni.v1.webapi import design_view_pb2 as _design_view_pb2
from agni.v1.webapi import project_pb2 as _project_pb2
from agni.v1.webapi import snapshot_pb2 as _snapshot_pb2
from google.protobuf import empty_pb2 as _empty_pb2
from google.protobuf import field_mask_pb2 as _field_mask_pb2
from google.protobuf import timestamp_pb2 as _timestamp_pb2
from agni.v1.webapi import read_config_pb2 as _read_config_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class DesignRevisionSource(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    DESIGN_REVISION_SOURCE_UNSPECIFIED: _ClassVar[DesignRevisionSource]
    DESIGN_REVISION_SOURCE_TAGS: _ClassVar[DesignRevisionSource]
    DESIGN_REVISION_SOURCE_COMMITS: _ClassVar[DesignRevisionSource]

class ReportView(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    REPORT_VIEW_UNSPECIFIED: _ClassVar[ReportView]
    REPORT_VIEW_BASIC: _ClassVar[ReportView]
    REPORT_VIEW_FULL: _ClassVar[ReportView]

class OnExists(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    ON_EXISTS_UNSPECIFIED: _ClassVar[OnExists]
    ON_EXISTS_FAIL: _ClassVar[OnExists]
    ON_EXISTS_SKIP: _ClassVar[OnExists]
    ON_EXISTS_UPDATE: _ClassVar[OnExists]

class AddOutcome(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    ADD_OUTCOME_UNSPECIFIED: _ClassVar[AddOutcome]
    ADD_OUTCOME_ADDED: _ClassVar[AddOutcome]
    ADD_OUTCOME_UPDATED: _ClassVar[AddOutcome]
    ADD_OUTCOME_UNCHANGED: _ClassVar[AddOutcome]
    ADD_OUTCOME_SKIPPED: _ClassVar[AddOutcome]
    ADD_OUTCOME_REFUSED: _ClassVar[AddOutcome]

class ArtifactType(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    ARTIFACT_TYPE_UNSPECIFIED: _ClassVar[ArtifactType]
    ARTIFACT_TYPE_NETLIST: _ClassVar[ArtifactType]
    ARTIFACT_TYPE_SCHEMATIC: _ClassVar[ArtifactType]
    ARTIFACT_TYPE_BOARD: _ClassVar[ArtifactType]
    ARTIFACT_TYPE_OTHER: _ClassVar[ArtifactType]
    ARTIFACT_TYPE_SYMBOLS: _ClassVar[ArtifactType]
    ARTIFACT_TYPE_PARAMS: _ClassVar[ArtifactType]
    ARTIFACT_TYPE_BOM: _ClassVar[ArtifactType]

class PartsState(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    PARTS_STATE_UNSPECIFIED: _ClassVar[PartsState]
    PARTS_STATE_BUILDING: _ClassVar[PartsState]
    PARTS_STATE_DONE: _ClassVar[PartsState]
    PARTS_STATE_FAILED: _ClassVar[PartsState]
DESIGN_REVISION_SOURCE_UNSPECIFIED: DesignRevisionSource
DESIGN_REVISION_SOURCE_TAGS: DesignRevisionSource
DESIGN_REVISION_SOURCE_COMMITS: DesignRevisionSource
REPORT_VIEW_UNSPECIFIED: ReportView
REPORT_VIEW_BASIC: ReportView
REPORT_VIEW_FULL: ReportView
ON_EXISTS_UNSPECIFIED: OnExists
ON_EXISTS_FAIL: OnExists
ON_EXISTS_SKIP: OnExists
ON_EXISTS_UPDATE: OnExists
ADD_OUTCOME_UNSPECIFIED: AddOutcome
ADD_OUTCOME_ADDED: AddOutcome
ADD_OUTCOME_UPDATED: AddOutcome
ADD_OUTCOME_UNCHANGED: AddOutcome
ADD_OUTCOME_SKIPPED: AddOutcome
ADD_OUTCOME_REFUSED: AddOutcome
ARTIFACT_TYPE_UNSPECIFIED: ArtifactType
ARTIFACT_TYPE_NETLIST: ArtifactType
ARTIFACT_TYPE_SCHEMATIC: ArtifactType
ARTIFACT_TYPE_BOARD: ArtifactType
ARTIFACT_TYPE_OTHER: ArtifactType
ARTIFACT_TYPE_SYMBOLS: ArtifactType
ARTIFACT_TYPE_PARAMS: ArtifactType
ARTIFACT_TYPE_BOM: ArtifactType
PARTS_STATE_UNSPECIFIED: PartsState
PARTS_STATE_BUILDING: PartsState
PARTS_STATE_DONE: PartsState
PARTS_STATE_FAILED: PartsState

class Report(_message.Message):
    __slots__ = ("name", "project", "design_hash", "results", "create_time", "design_changed", "finding_count", "source_versions", "revision", "libraries", "library_hashes", "libraries_changed", "library_versions", "rule_sets", "rule_set_hashes", "rule_sets_changed", "rule_set_versions", "read_config")
    class SourceVersionsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    class LibraryVersionsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    class RuleSetVersionsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    NAME_FIELD_NUMBER: _ClassVar[int]
    PROJECT_FIELD_NUMBER: _ClassVar[int]
    DESIGN_HASH_FIELD_NUMBER: _ClassVar[int]
    RESULTS_FIELD_NUMBER: _ClassVar[int]
    CREATE_TIME_FIELD_NUMBER: _ClassVar[int]
    DESIGN_CHANGED_FIELD_NUMBER: _ClassVar[int]
    FINDING_COUNT_FIELD_NUMBER: _ClassVar[int]
    SOURCE_VERSIONS_FIELD_NUMBER: _ClassVar[int]
    REVISION_FIELD_NUMBER: _ClassVar[int]
    LIBRARIES_FIELD_NUMBER: _ClassVar[int]
    LIBRARY_HASHES_FIELD_NUMBER: _ClassVar[int]
    LIBRARIES_CHANGED_FIELD_NUMBER: _ClassVar[int]
    LIBRARY_VERSIONS_FIELD_NUMBER: _ClassVar[int]
    RULE_SETS_FIELD_NUMBER: _ClassVar[int]
    RULE_SET_HASHES_FIELD_NUMBER: _ClassVar[int]
    RULE_SETS_CHANGED_FIELD_NUMBER: _ClassVar[int]
    RULE_SET_VERSIONS_FIELD_NUMBER: _ClassVar[int]
    READ_CONFIG_FIELD_NUMBER: _ClassVar[int]
    name: str
    project: str
    design_hash: str
    results: _checks_pb2_1.CheckDesignResponse
    create_time: _timestamp_pb2.Timestamp
    design_changed: bool
    finding_count: int
    source_versions: _containers.ScalarMap[str, str]
    revision: str
    libraries: _containers.RepeatedScalarFieldContainer[str]
    library_hashes: _containers.RepeatedScalarFieldContainer[str]
    libraries_changed: _containers.RepeatedScalarFieldContainer[str]
    library_versions: _containers.ScalarMap[str, str]
    rule_sets: _containers.RepeatedScalarFieldContainer[str]
    rule_set_hashes: _containers.RepeatedScalarFieldContainer[str]
    rule_sets_changed: _containers.RepeatedScalarFieldContainer[str]
    rule_set_versions: _containers.ScalarMap[str, str]
    read_config: _read_config_pb2.ReadConfig
    def __init__(self, name: _Optional[str] = ..., project: _Optional[str] = ..., design_hash: _Optional[str] = ..., results: _Optional[_Union[_checks_pb2_1.CheckDesignResponse, _Mapping]] = ..., create_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., design_changed: _Optional[bool] = ..., finding_count: _Optional[int] = ..., source_versions: _Optional[_Mapping[str, str]] = ..., revision: _Optional[str] = ..., libraries: _Optional[_Iterable[str]] = ..., library_hashes: _Optional[_Iterable[str]] = ..., libraries_changed: _Optional[_Iterable[str]] = ..., library_versions: _Optional[_Mapping[str, str]] = ..., rule_sets: _Optional[_Iterable[str]] = ..., rule_set_hashes: _Optional[_Iterable[str]] = ..., rule_sets_changed: _Optional[_Iterable[str]] = ..., rule_set_versions: _Optional[_Mapping[str, str]] = ..., read_config: _Optional[_Union[_read_config_pb2.ReadConfig, _Mapping]] = ...) -> None: ...

class DesignRevision(_message.Message):
    __slots__ = ("name", "revision_id", "refs", "source_versions", "create_time", "current", "commit_time", "message", "imports")
    class SourceVersionsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: str
        def __init__(self, key: _Optional[str] = ..., value: _Optional[str] = ...) -> None: ...
    NAME_FIELD_NUMBER: _ClassVar[int]
    REVISION_ID_FIELD_NUMBER: _ClassVar[int]
    REFS_FIELD_NUMBER: _ClassVar[int]
    SOURCE_VERSIONS_FIELD_NUMBER: _ClassVar[int]
    CREATE_TIME_FIELD_NUMBER: _ClassVar[int]
    CURRENT_FIELD_NUMBER: _ClassVar[int]
    COMMIT_TIME_FIELD_NUMBER: _ClassVar[int]
    MESSAGE_FIELD_NUMBER: _ClassVar[int]
    IMPORTS_FIELD_NUMBER: _ClassVar[int]
    name: str
    revision_id: str
    refs: _containers.RepeatedScalarFieldContainer[str]
    source_versions: _containers.ScalarMap[str, str]
    create_time: _timestamp_pb2.Timestamp
    current: bool
    commit_time: _timestamp_pb2.Timestamp
    message: str
    imports: _containers.RepeatedCompositeFieldContainer[ArtifactImport]
    def __init__(self, name: _Optional[str] = ..., revision_id: _Optional[str] = ..., refs: _Optional[_Iterable[str]] = ..., source_versions: _Optional[_Mapping[str, str]] = ..., create_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., current: _Optional[bool] = ..., commit_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., message: _Optional[str] = ..., imports: _Optional[_Iterable[_Union[ArtifactImport, _Mapping]]] = ...) -> None: ...

class ListDesignRevisionsRequest(_message.Message):
    __slots__ = ("parent", "page_size", "page_token", "source", "branch")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    BRANCH_FIELD_NUMBER: _ClassVar[int]
    parent: str
    page_size: int
    page_token: str
    source: DesignRevisionSource
    branch: str
    def __init__(self, parent: _Optional[str] = ..., page_size: _Optional[int] = ..., page_token: _Optional[str] = ..., source: _Optional[_Union[DesignRevisionSource, str]] = ..., branch: _Optional[str] = ...) -> None: ...

class ListDesignRevisionsResponse(_message.Message):
    __slots__ = ("revisions", "next_page_token")
    REVISIONS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    revisions: _containers.RepeatedCompositeFieldContainer[DesignRevision]
    next_page_token: str
    def __init__(self, revisions: _Optional[_Iterable[_Union[DesignRevision, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class ListDatasheetWorkRequest(_message.Message):
    __slots__ = ("all_revisions", "page_size", "page_token")
    ALL_REVISIONS_FIELD_NUMBER: _ClassVar[int]
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    all_revisions: bool
    page_size: int
    page_token: str
    def __init__(self, all_revisions: _Optional[bool] = ..., page_size: _Optional[int] = ..., page_token: _Optional[str] = ...) -> None: ...

class ListDatasheetWorkResponse(_message.Message):
    __slots__ = ("items", "next_page_token")
    ITEMS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    items: _containers.RepeatedCompositeFieldContainer[DatasheetWorkItem]
    next_page_token: str
    def __init__(self, items: _Optional[_Iterable[_Union[DatasheetWorkItem, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class DatasheetWorkItem(_message.Message):
    __slots__ = ("mpn", "manufacturer", "spec_absent", "part_maker", "datasheet_makers", "symbols", "blocked", "designs")
    MPN_FIELD_NUMBER: _ClassVar[int]
    MANUFACTURER_FIELD_NUMBER: _ClassVar[int]
    SPEC_ABSENT_FIELD_NUMBER: _ClassVar[int]
    PART_MAKER_FIELD_NUMBER: _ClassVar[int]
    DATASHEET_MAKERS_FIELD_NUMBER: _ClassVar[int]
    SYMBOLS_FIELD_NUMBER: _ClassVar[int]
    BLOCKED_FIELD_NUMBER: _ClassVar[int]
    DESIGNS_FIELD_NUMBER: _ClassVar[int]
    mpn: str
    manufacturer: str
    spec_absent: bool
    part_maker: str
    datasheet_makers: _containers.RepeatedScalarFieldContainer[str]
    symbols: _containers.RepeatedScalarFieldContainer[str]
    blocked: _containers.RepeatedScalarFieldContainer[str]
    designs: _containers.RepeatedCompositeFieldContainer[DatasheetWorkDesign]
    def __init__(self, mpn: _Optional[str] = ..., manufacturer: _Optional[str] = ..., spec_absent: _Optional[bool] = ..., part_maker: _Optional[str] = ..., datasheet_makers: _Optional[_Iterable[str]] = ..., symbols: _Optional[_Iterable[str]] = ..., blocked: _Optional[_Iterable[str]] = ..., designs: _Optional[_Iterable[_Union[DatasheetWorkDesign, _Mapping]]] = ...) -> None: ...

class DatasheetWorkDesign(_message.Message):
    __slots__ = ("name", "title", "series", "revision")
    NAME_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    SERIES_FIELD_NUMBER: _ClassVar[int]
    REVISION_FIELD_NUMBER: _ClassVar[int]
    name: str
    title: str
    series: str
    revision: int
    def __init__(self, name: _Optional[str] = ..., title: _Optional[str] = ..., series: _Optional[str] = ..., revision: _Optional[int] = ...) -> None: ...

class CreateReportRequest(_message.Message):
    __slots__ = ("parent", "report_id", "report", "project", "ignore_default_rule_sets")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    REPORT_ID_FIELD_NUMBER: _ClassVar[int]
    REPORT_FIELD_NUMBER: _ClassVar[int]
    PROJECT_FIELD_NUMBER: _ClassVar[int]
    IGNORE_DEFAULT_RULE_SETS_FIELD_NUMBER: _ClassVar[int]
    parent: str
    report_id: str
    report: Report
    project: str
    ignore_default_rule_sets: bool
    def __init__(self, parent: _Optional[str] = ..., report_id: _Optional[str] = ..., report: _Optional[_Union[Report, _Mapping]] = ..., project: _Optional[str] = ..., ignore_default_rule_sets: _Optional[bool] = ...) -> None: ...

class GetReportRequest(_message.Message):
    __slots__ = ("name", "view")
    NAME_FIELD_NUMBER: _ClassVar[int]
    VIEW_FIELD_NUMBER: _ClassVar[int]
    name: str
    view: ReportView
    def __init__(self, name: _Optional[str] = ..., view: _Optional[_Union[ReportView, str]] = ...) -> None: ...

class ListReportsRequest(_message.Message):
    __slots__ = ("parent", "page_size", "page_token", "filter", "view")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    FILTER_FIELD_NUMBER: _ClassVar[int]
    VIEW_FIELD_NUMBER: _ClassVar[int]
    parent: str
    page_size: int
    page_token: str
    filter: str
    view: ReportView
    def __init__(self, parent: _Optional[str] = ..., page_size: _Optional[int] = ..., page_token: _Optional[str] = ..., filter: _Optional[str] = ..., view: _Optional[_Union[ReportView, str]] = ...) -> None: ...

class ListReportsResponse(_message.Message):
    __slots__ = ("reports", "next_page_token")
    REPORTS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    reports: _containers.RepeatedCompositeFieldContainer[Report]
    next_page_token: str
    def __init__(self, reports: _Optional[_Iterable[_Union[Report, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class DeleteReportRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class CreateDesignRequest(_message.Message):
    __slots__ = ("design_id", "design")
    DESIGN_ID_FIELD_NUMBER: _ClassVar[int]
    DESIGN_FIELD_NUMBER: _ClassVar[int]
    design_id: str
    design: _project_pb2.Design
    def __init__(self, design_id: _Optional[str] = ..., design: _Optional[_Union[_project_pb2.Design, _Mapping]] = ...) -> None: ...

class GetDesignRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class ListDesignsRequest(_message.Message):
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

class ListDesignsResponse(_message.Message):
    __slots__ = ("designs", "next_page_token", "unreachable")
    DESIGNS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    UNREACHABLE_FIELD_NUMBER: _ClassVar[int]
    designs: _containers.RepeatedCompositeFieldContainer[_project_pb2.Design]
    next_page_token: str
    unreachable: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, designs: _Optional[_Iterable[_Union[_project_pb2.Design, _Mapping]]] = ..., next_page_token: _Optional[str] = ..., unreachable: _Optional[_Iterable[str]] = ...) -> None: ...

class UpdateDesignRequest(_message.Message):
    __slots__ = ("design", "update_mask")
    DESIGN_FIELD_NUMBER: _ClassVar[int]
    UPDATE_MASK_FIELD_NUMBER: _ClassVar[int]
    design: _project_pb2.Design
    update_mask: _field_mask_pb2.FieldMask
    def __init__(self, design: _Optional[_Union[_project_pb2.Design, _Mapping]] = ..., update_mask: _Optional[_Union[_field_mask_pb2.FieldMask, _Mapping]] = ...) -> None: ...

class DeleteDesignRequest(_message.Message):
    __slots__ = ("name", "force")
    NAME_FIELD_NUMBER: _ClassVar[int]
    FORCE_FIELD_NUMBER: _ClassVar[int]
    name: str
    force: bool
    def __init__(self, name: _Optional[str] = ..., force: _Optional[bool] = ...) -> None: ...

class Artifact(_message.Message):
    __slots__ = ("name", "files", "type", "entry", "update_time", "source")
    NAME_FIELD_NUMBER: _ClassVar[int]
    FILES_FIELD_NUMBER: _ClassVar[int]
    TYPE_FIELD_NUMBER: _ClassVar[int]
    ENTRY_FIELD_NUMBER: _ClassVar[int]
    UPDATE_TIME_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    name: str
    files: _containers.RepeatedCompositeFieldContainer[_snapshot_pb2.SnapshotFile]
    type: ArtifactType
    entry: str
    update_time: _timestamp_pb2.Timestamp
    source: ArtifactSource
    def __init__(self, name: _Optional[str] = ..., files: _Optional[_Iterable[_Union[_snapshot_pb2.SnapshotFile, _Mapping]]] = ..., type: _Optional[_Union[ArtifactType, str]] = ..., entry: _Optional[str] = ..., update_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., source: _Optional[_Union[ArtifactSource, _Mapping]] = ...) -> None: ...

class ArtifactSource(_message.Message):
    __slots__ = ("mount", "path", "ref", "follow", "version", "read_time", "read_hash", "access_source", "newer_version", "newer_time", "companion_of", "imported")
    MOUNT_FIELD_NUMBER: _ClassVar[int]
    PATH_FIELD_NUMBER: _ClassVar[int]
    REF_FIELD_NUMBER: _ClassVar[int]
    FOLLOW_FIELD_NUMBER: _ClassVar[int]
    VERSION_FIELD_NUMBER: _ClassVar[int]
    READ_TIME_FIELD_NUMBER: _ClassVar[int]
    READ_HASH_FIELD_NUMBER: _ClassVar[int]
    ACCESS_SOURCE_FIELD_NUMBER: _ClassVar[int]
    NEWER_VERSION_FIELD_NUMBER: _ClassVar[int]
    NEWER_TIME_FIELD_NUMBER: _ClassVar[int]
    COMPANION_OF_FIELD_NUMBER: _ClassVar[int]
    IMPORTED_FIELD_NUMBER: _ClassVar[int]
    mount: str
    path: str
    ref: str
    follow: bool
    version: str
    read_time: _timestamp_pb2.Timestamp
    read_hash: str
    access_source: str
    newer_version: str
    newer_time: _timestamp_pb2.Timestamp
    companion_of: str
    imported: ArtifactImport
    def __init__(self, mount: _Optional[str] = ..., path: _Optional[str] = ..., ref: _Optional[str] = ..., follow: _Optional[bool] = ..., version: _Optional[str] = ..., read_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., read_hash: _Optional[str] = ..., access_source: _Optional[str] = ..., newer_version: _Optional[str] = ..., newer_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., companion_of: _Optional[str] = ..., imported: _Optional[_Union[ArtifactImport, _Mapping]] = ...) -> None: ...

class AddDesignsRequest(_message.Message):
    __slots__ = ("uri", "designs", "validate_only", "no_symbol_copy", "on_exists", "allow_partial")
    URI_FIELD_NUMBER: _ClassVar[int]
    DESIGNS_FIELD_NUMBER: _ClassVar[int]
    VALIDATE_ONLY_FIELD_NUMBER: _ClassVar[int]
    NO_SYMBOL_COPY_FIELD_NUMBER: _ClassVar[int]
    ON_EXISTS_FIELD_NUMBER: _ClassVar[int]
    ALLOW_PARTIAL_FIELD_NUMBER: _ClassVar[int]
    uri: str
    designs: _containers.RepeatedCompositeFieldContainer[DesignToAdd]
    validate_only: bool
    no_symbol_copy: bool
    on_exists: OnExists
    allow_partial: bool
    def __init__(self, uri: _Optional[str] = ..., designs: _Optional[_Iterable[_Union[DesignToAdd, _Mapping]]] = ..., validate_only: _Optional[bool] = ..., no_symbol_copy: _Optional[bool] = ..., on_exists: _Optional[_Union[OnExists, str]] = ..., allow_partial: _Optional[bool] = ...) -> None: ...

class AddResult(_message.Message):
    __slots__ = ("folder", "entry", "design", "outcome", "reason")
    FOLDER_FIELD_NUMBER: _ClassVar[int]
    ENTRY_FIELD_NUMBER: _ClassVar[int]
    DESIGN_FIELD_NUMBER: _ClassVar[int]
    OUTCOME_FIELD_NUMBER: _ClassVar[int]
    REASON_FIELD_NUMBER: _ClassVar[int]
    folder: str
    entry: str
    design: str
    outcome: AddOutcome
    reason: str
    def __init__(self, folder: _Optional[str] = ..., entry: _Optional[str] = ..., design: _Optional[str] = ..., outcome: _Optional[_Union[AddOutcome, str]] = ..., reason: _Optional[str] = ...) -> None: ...

class DesignToAdd(_message.Message):
    __slots__ = ("folder", "design_id", "title", "series", "entry")
    FOLDER_FIELD_NUMBER: _ClassVar[int]
    DESIGN_ID_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    SERIES_FIELD_NUMBER: _ClassVar[int]
    ENTRY_FIELD_NUMBER: _ClassVar[int]
    folder: str
    design_id: str
    title: str
    series: str
    entry: str
    def __init__(self, folder: _Optional[str] = ..., design_id: _Optional[str] = ..., title: _Optional[str] = ..., series: _Optional[str] = ..., entry: _Optional[str] = ...) -> None: ...

class AddDesignsResponse(_message.Message):
    __slots__ = ("designs", "uncopied_symbols", "results", "operations")
    DESIGNS_FIELD_NUMBER: _ClassVar[int]
    UNCOPIED_SYMBOLS_FIELD_NUMBER: _ClassVar[int]
    RESULTS_FIELD_NUMBER: _ClassVar[int]
    OPERATIONS_FIELD_NUMBER: _ClassVar[int]
    designs: _containers.RepeatedCompositeFieldContainer[_project_pb2.Design]
    uncopied_symbols: _containers.RepeatedScalarFieldContainer[str]
    results: _containers.RepeatedCompositeFieldContainer[AddResult]
    operations: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, designs: _Optional[_Iterable[_Union[_project_pb2.Design, _Mapping]]] = ..., uncopied_symbols: _Optional[_Iterable[str]] = ..., results: _Optional[_Iterable[_Union[AddResult, _Mapping]]] = ..., operations: _Optional[_Iterable[str]] = ...) -> None: ...

class ImportDesignRequest(_message.Message):
    __slots__ = ("design_id", "source", "ref", "folder", "entry")
    DESIGN_ID_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    REF_FIELD_NUMBER: _ClassVar[int]
    FOLDER_FIELD_NUMBER: _ClassVar[int]
    ENTRY_FIELD_NUMBER: _ClassVar[int]
    design_id: str
    source: str
    ref: str
    folder: str
    entry: str
    def __init__(self, design_id: _Optional[str] = ..., source: _Optional[str] = ..., ref: _Optional[str] = ..., folder: _Optional[str] = ..., entry: _Optional[str] = ...) -> None: ...

class ImportDesignResponse(_message.Message):
    __slots__ = ("design", "revision", "outcome", "operation")
    DESIGN_FIELD_NUMBER: _ClassVar[int]
    REVISION_FIELD_NUMBER: _ClassVar[int]
    OUTCOME_FIELD_NUMBER: _ClassVar[int]
    OPERATION_FIELD_NUMBER: _ClassVar[int]
    design: _project_pb2.Design
    revision: DesignRevision
    outcome: AddOutcome
    operation: str
    def __init__(self, design: _Optional[_Union[_project_pb2.Design, _Mapping]] = ..., revision: _Optional[_Union[DesignRevision, _Mapping]] = ..., outcome: _Optional[_Union[AddOutcome, str]] = ..., operation: _Optional[str] = ...) -> None: ...

class ArtifactImport(_message.Message):
    __slots__ = ("source", "ref", "commit", "importer", "import_time")
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    REF_FIELD_NUMBER: _ClassVar[int]
    COMMIT_FIELD_NUMBER: _ClassVar[int]
    IMPORTER_FIELD_NUMBER: _ClassVar[int]
    IMPORT_TIME_FIELD_NUMBER: _ClassVar[int]
    source: str
    ref: str
    commit: str
    importer: str
    import_time: _timestamp_pb2.Timestamp
    def __init__(self, source: _Optional[str] = ..., ref: _Optional[str] = ..., commit: _Optional[str] = ..., importer: _Optional[str] = ..., import_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class ConnectGitHub(_message.Message):
    __slots__ = ("source", "url")
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    URL_FIELD_NUMBER: _ClassVar[int]
    source: str
    url: str
    def __init__(self, source: _Optional[str] = ..., url: _Optional[str] = ...) -> None: ...

class GetArtifactRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class ListArtifactsRequest(_message.Message):
    __slots__ = ("parent", "page_size", "page_token")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    parent: str
    page_size: int
    page_token: str
    def __init__(self, parent: _Optional[str] = ..., page_size: _Optional[int] = ..., page_token: _Optional[str] = ...) -> None: ...

class ListArtifactsResponse(_message.Message):
    __slots__ = ("artifacts", "next_page_token")
    ARTIFACTS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    artifacts: _containers.RepeatedCompositeFieldContainer[Artifact]
    next_page_token: str
    def __init__(self, artifacts: _Optional[_Iterable[_Union[Artifact, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class UpdateArtifactRequest(_message.Message):
    __slots__ = ("artifact", "allow_missing", "expect_type", "wait_prepared")
    ARTIFACT_FIELD_NUMBER: _ClassVar[int]
    ALLOW_MISSING_FIELD_NUMBER: _ClassVar[int]
    EXPECT_TYPE_FIELD_NUMBER: _ClassVar[int]
    WAIT_PREPARED_FIELD_NUMBER: _ClassVar[int]
    artifact: Artifact
    allow_missing: bool
    expect_type: ArtifactType
    wait_prepared: bool
    def __init__(self, artifact: _Optional[_Union[Artifact, _Mapping]] = ..., allow_missing: _Optional[bool] = ..., expect_type: _Optional[_Union[ArtifactType, str]] = ..., wait_prepared: _Optional[bool] = ...) -> None: ...

class BatchUpdateArtifactsRequest(_message.Message):
    __slots__ = ("parent", "requests", "wait_prepared")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    REQUESTS_FIELD_NUMBER: _ClassVar[int]
    WAIT_PREPARED_FIELD_NUMBER: _ClassVar[int]
    parent: str
    requests: _containers.RepeatedCompositeFieldContainer[UpdateArtifactRequest]
    wait_prepared: bool
    def __init__(self, parent: _Optional[str] = ..., requests: _Optional[_Iterable[_Union[UpdateArtifactRequest, _Mapping]]] = ..., wait_prepared: _Optional[bool] = ...) -> None: ...

class BatchUpdateArtifactsResponse(_message.Message):
    __slots__ = ("artifacts", "operation")
    ARTIFACTS_FIELD_NUMBER: _ClassVar[int]
    OPERATION_FIELD_NUMBER: _ClassVar[int]
    artifacts: _containers.RepeatedCompositeFieldContainer[Artifact]
    operation: str
    def __init__(self, artifacts: _Optional[_Iterable[_Union[Artifact, _Mapping]]] = ..., operation: _Optional[str] = ...) -> None: ...

class DeleteArtifactRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class LinkArtifactRequest(_message.Message):
    __slots__ = ("name", "source", "allow_missing")
    NAME_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    ALLOW_MISSING_FIELD_NUMBER: _ClassVar[int]
    name: str
    source: ArtifactSource
    allow_missing: bool
    def __init__(self, name: _Optional[str] = ..., source: _Optional[_Union[ArtifactSource, _Mapping]] = ..., allow_missing: _Optional[bool] = ...) -> None: ...

class UnlinkArtifactRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class SyncDesignRequest(_message.Message):
    __slots__ = ("name", "artifacts", "validate_only")
    NAME_FIELD_NUMBER: _ClassVar[int]
    ARTIFACTS_FIELD_NUMBER: _ClassVar[int]
    VALIDATE_ONLY_FIELD_NUMBER: _ClassVar[int]
    name: str
    artifacts: _containers.RepeatedScalarFieldContainer[str]
    validate_only: bool
    def __init__(self, name: _Optional[str] = ..., artifacts: _Optional[_Iterable[str]] = ..., validate_only: _Optional[bool] = ...) -> None: ...

class SyncDesignResponse(_message.Message):
    __slots__ = ("artifacts", "operation")
    ARTIFACTS_FIELD_NUMBER: _ClassVar[int]
    OPERATION_FIELD_NUMBER: _ClassVar[int]
    artifacts: _containers.RepeatedCompositeFieldContainer[ArtifactSync]
    operation: str
    def __init__(self, artifacts: _Optional[_Iterable[_Union[ArtifactSync, _Mapping]]] = ..., operation: _Optional[str] = ...) -> None: ...

class ArtifactSync(_message.Message):
    __slots__ = ("artifact", "from_version", "to_version", "changed", "files_fetched", "bytes_fetched")
    ARTIFACT_FIELD_NUMBER: _ClassVar[int]
    FROM_VERSION_FIELD_NUMBER: _ClassVar[int]
    TO_VERSION_FIELD_NUMBER: _ClassVar[int]
    CHANGED_FIELD_NUMBER: _ClassVar[int]
    FILES_FETCHED_FIELD_NUMBER: _ClassVar[int]
    BYTES_FETCHED_FIELD_NUMBER: _ClassVar[int]
    artifact: str
    from_version: str
    to_version: str
    changed: bool
    files_fetched: int
    bytes_fetched: int
    def __init__(self, artifact: _Optional[str] = ..., from_version: _Optional[str] = ..., to_version: _Optional[str] = ..., changed: _Optional[bool] = ..., files_fetched: _Optional[int] = ..., bytes_fetched: _Optional[int] = ...) -> None: ...

class ImportDesignFilesRequest(_message.Message):
    __slots__ = ("parent", "files", "wait_prepared")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    FILES_FIELD_NUMBER: _ClassVar[int]
    WAIT_PREPARED_FIELD_NUMBER: _ClassVar[int]
    parent: str
    files: _containers.RepeatedCompositeFieldContainer[_snapshot_pb2.SnapshotFile]
    wait_prepared: bool
    def __init__(self, parent: _Optional[str] = ..., files: _Optional[_Iterable[_Union[_snapshot_pb2.SnapshotFile, _Mapping]]] = ..., wait_prepared: _Optional[bool] = ...) -> None: ...

class ImportDesignFilesResponse(_message.Message):
    __slots__ = ("artifacts", "unread", "manifest", "operation", "extends_left_out")
    ARTIFACTS_FIELD_NUMBER: _ClassVar[int]
    UNREAD_FIELD_NUMBER: _ClassVar[int]
    MANIFEST_FIELD_NUMBER: _ClassVar[int]
    OPERATION_FIELD_NUMBER: _ClassVar[int]
    EXTENDS_LEFT_OUT_FIELD_NUMBER: _ClassVar[int]
    artifacts: _containers.RepeatedCompositeFieldContainer[Artifact]
    unread: _containers.RepeatedScalarFieldContainer[str]
    manifest: PartsManifest
    operation: str
    extends_left_out: str
    def __init__(self, artifacts: _Optional[_Iterable[_Union[Artifact, _Mapping]]] = ..., unread: _Optional[_Iterable[str]] = ..., manifest: _Optional[_Union[PartsManifest, _Mapping]] = ..., operation: _Optional[str] = ..., extends_left_out: _Optional[str] = ...) -> None: ...

class GetPartsManifestRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class PartsManifest(_message.Message):
    __slots__ = ("name", "entries", "update_time", "generation", "parts", "operation")
    NAME_FIELD_NUMBER: _ClassVar[int]
    ENTRIES_FIELD_NUMBER: _ClassVar[int]
    UPDATE_TIME_FIELD_NUMBER: _ClassVar[int]
    GENERATION_FIELD_NUMBER: _ClassVar[int]
    PARTS_FIELD_NUMBER: _ClassVar[int]
    OPERATION_FIELD_NUMBER: _ClassVar[int]
    name: str
    entries: _containers.RepeatedCompositeFieldContainer[PartsEntry]
    update_time: _timestamp_pb2.Timestamp
    generation: int
    parts: _containers.RepeatedCompositeFieldContainer[PartName]
    operation: str
    def __init__(self, name: _Optional[str] = ..., entries: _Optional[_Iterable[_Union[PartsEntry, _Mapping]]] = ..., update_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., generation: _Optional[int] = ..., parts: _Optional[_Iterable[_Union[PartName, _Mapping]]] = ..., operation: _Optional[str] = ...) -> None: ...

class PartName(_message.Message):
    __slots__ = ("part", "producer", "variant", "item", "create_time", "update_time", "ref")
    PART_FIELD_NUMBER: _ClassVar[int]
    PRODUCER_FIELD_NUMBER: _ClassVar[int]
    VARIANT_FIELD_NUMBER: _ClassVar[int]
    ITEM_FIELD_NUMBER: _ClassVar[int]
    CREATE_TIME_FIELD_NUMBER: _ClassVar[int]
    UPDATE_TIME_FIELD_NUMBER: _ClassVar[int]
    REF_FIELD_NUMBER: _ClassVar[int]
    part: str
    producer: str
    variant: str
    item: str
    create_time: _timestamp_pb2.Timestamp
    update_time: _timestamp_pb2.Timestamp
    ref: _design_view_pb2.PartRef
    def __init__(self, part: _Optional[str] = ..., producer: _Optional[str] = ..., variant: _Optional[str] = ..., item: _Optional[str] = ..., create_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., update_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., ref: _Optional[_Union[_design_view_pb2.PartRef, _Mapping]] = ...) -> None: ...

class ListPartsRequest(_message.Message):
    __slots__ = ("parent", "page_size", "page_token")
    PARENT_FIELD_NUMBER: _ClassVar[int]
    PAGE_SIZE_FIELD_NUMBER: _ClassVar[int]
    PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    parent: str
    page_size: int
    page_token: str
    def __init__(self, parent: _Optional[str] = ..., page_size: _Optional[int] = ..., page_token: _Optional[str] = ...) -> None: ...

class ListPartsResponse(_message.Message):
    __slots__ = ("parts", "next_page_token")
    PARTS_FIELD_NUMBER: _ClassVar[int]
    NEXT_PAGE_TOKEN_FIELD_NUMBER: _ClassVar[int]
    parts: _containers.RepeatedCompositeFieldContainer[Part]
    next_page_token: str
    def __init__(self, parts: _Optional[_Iterable[_Union[Part, _Mapping]]] = ..., next_page_token: _Optional[str] = ...) -> None: ...

class GetPartRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class Part(_message.Message):
    __slots__ = ("name", "producer", "variant", "item", "ref", "raw_uri", "etag", "create_time", "update_time")
    NAME_FIELD_NUMBER: _ClassVar[int]
    PRODUCER_FIELD_NUMBER: _ClassVar[int]
    VARIANT_FIELD_NUMBER: _ClassVar[int]
    ITEM_FIELD_NUMBER: _ClassVar[int]
    REF_FIELD_NUMBER: _ClassVar[int]
    RAW_URI_FIELD_NUMBER: _ClassVar[int]
    ETAG_FIELD_NUMBER: _ClassVar[int]
    CREATE_TIME_FIELD_NUMBER: _ClassVar[int]
    UPDATE_TIME_FIELD_NUMBER: _ClassVar[int]
    name: str
    producer: str
    variant: str
    item: str
    ref: _design_view_pb2.PartRef
    raw_uri: str
    etag: str
    create_time: _timestamp_pb2.Timestamp
    update_time: _timestamp_pb2.Timestamp
    def __init__(self, name: _Optional[str] = ..., producer: _Optional[str] = ..., variant: _Optional[str] = ..., item: _Optional[str] = ..., ref: _Optional[_Union[_design_view_pb2.PartRef, _Mapping]] = ..., raw_uri: _Optional[str] = ..., etag: _Optional[str] = ..., create_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., update_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class PartsEntry(_message.Message):
    __slots__ = ("producer", "variant", "version", "inputs", "state", "catalog", "parts", "built", "took_ms", "building")
    PRODUCER_FIELD_NUMBER: _ClassVar[int]
    VARIANT_FIELD_NUMBER: _ClassVar[int]
    VERSION_FIELD_NUMBER: _ClassVar[int]
    INPUTS_FIELD_NUMBER: _ClassVar[int]
    STATE_FIELD_NUMBER: _ClassVar[int]
    CATALOG_FIELD_NUMBER: _ClassVar[int]
    PARTS_FIELD_NUMBER: _ClassVar[int]
    BUILT_FIELD_NUMBER: _ClassVar[int]
    TOOK_MS_FIELD_NUMBER: _ClassVar[int]
    BUILDING_FIELD_NUMBER: _ClassVar[int]
    producer: str
    variant: str
    version: str
    inputs: str
    state: PartsState
    catalog: _design_view_pb2.PartRef
    parts: int
    built: _timestamp_pb2.Timestamp
    took_ms: int
    building: PartsBuild
    def __init__(self, producer: _Optional[str] = ..., variant: _Optional[str] = ..., version: _Optional[str] = ..., inputs: _Optional[str] = ..., state: _Optional[_Union[PartsState, str]] = ..., catalog: _Optional[_Union[_design_view_pb2.PartRef, _Mapping]] = ..., parts: _Optional[int] = ..., built: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., took_ms: _Optional[int] = ..., building: _Optional[_Union[PartsBuild, _Mapping]] = ...) -> None: ...

class PartsBuild(_message.Message):
    __slots__ = ("inputs", "version", "state", "started", "error")
    INPUTS_FIELD_NUMBER: _ClassVar[int]
    VERSION_FIELD_NUMBER: _ClassVar[int]
    STATE_FIELD_NUMBER: _ClassVar[int]
    STARTED_FIELD_NUMBER: _ClassVar[int]
    ERROR_FIELD_NUMBER: _ClassVar[int]
    inputs: str
    version: str
    state: PartsState
    started: _timestamp_pb2.Timestamp
    error: str
    def __init__(self, inputs: _Optional[str] = ..., version: _Optional[str] = ..., state: _Optional[_Union[PartsState, str]] = ..., started: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., error: _Optional[str] = ...) -> None: ...

class FreezeDesignRequest(_message.Message):
    __slots__ = ("name", "report", "rule_sets", "pin_rule_sets")
    NAME_FIELD_NUMBER: _ClassVar[int]
    REPORT_FIELD_NUMBER: _ClassVar[int]
    RULE_SETS_FIELD_NUMBER: _ClassVar[int]
    PIN_RULE_SETS_FIELD_NUMBER: _ClassVar[int]
    name: str
    report: str
    rule_sets: _containers.RepeatedScalarFieldContainer[str]
    pin_rule_sets: bool
    def __init__(self, name: _Optional[str] = ..., report: _Optional[str] = ..., rule_sets: _Optional[_Iterable[str]] = ..., pin_rule_sets: _Optional[bool] = ...) -> None: ...

class GetShipDeltaRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class ShipDelta(_message.Message):
    __slots__ = ("ship_report", "rule_set_changes", "new_findings", "resolved_findings", "summary")
    SHIP_REPORT_FIELD_NUMBER: _ClassVar[int]
    RULE_SET_CHANGES_FIELD_NUMBER: _ClassVar[int]
    NEW_FINDINGS_FIELD_NUMBER: _ClassVar[int]
    RESOLVED_FINDINGS_FIELD_NUMBER: _ClassVar[int]
    SUMMARY_FIELD_NUMBER: _ClassVar[int]
    ship_report: str
    rule_set_changes: _containers.RepeatedCompositeFieldContainer[RuleSetChange]
    new_findings: _containers.RepeatedCompositeFieldContainer[ShipFinding]
    resolved_findings: _containers.RepeatedCompositeFieldContainer[_checks_pb2.Finding]
    summary: str
    def __init__(self, ship_report: _Optional[str] = ..., rule_set_changes: _Optional[_Iterable[_Union[RuleSetChange, _Mapping]]] = ..., new_findings: _Optional[_Iterable[_Union[ShipFinding, _Mapping]]] = ..., resolved_findings: _Optional[_Iterable[_Union[_checks_pb2.Finding, _Mapping]]] = ..., summary: _Optional[str] = ...) -> None: ...

class RuleSetChange(_message.Message):
    __slots__ = ("rule_set", "shipped_version", "current_version")
    RULE_SET_FIELD_NUMBER: _ClassVar[int]
    SHIPPED_VERSION_FIELD_NUMBER: _ClassVar[int]
    CURRENT_VERSION_FIELD_NUMBER: _ClassVar[int]
    rule_set: str
    shipped_version: str
    current_version: str
    def __init__(self, rule_set: _Optional[str] = ..., shipped_version: _Optional[str] = ..., current_version: _Optional[str] = ...) -> None: ...

class ShipFinding(_message.Message):
    __slots__ = ("finding", "rule_sets")
    FINDING_FIELD_NUMBER: _ClassVar[int]
    RULE_SETS_FIELD_NUMBER: _ClassVar[int]
    finding: _checks_pb2.Finding
    rule_sets: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, finding: _Optional[_Union[_checks_pb2.Finding, _Mapping]] = ..., rule_sets: _Optional[_Iterable[str]] = ...) -> None: ...
