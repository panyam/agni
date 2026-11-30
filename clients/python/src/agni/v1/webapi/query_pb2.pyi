from agni.v1.checks import checks_pb2 as _checks_pb2
from agni.v1.webapi import config_pb2 as _config_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class RunQueryRequest(_message.Message):
    __slots__ = ("snapshot", "query", "work_budget", "bindings", "omit_locations", "limit", "witnesses")
    class BindingsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: QueryValue
        def __init__(self, key: _Optional[str] = ..., value: _Optional[_Union[QueryValue, _Mapping]] = ...) -> None: ...
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    QUERY_FIELD_NUMBER: _ClassVar[int]
    WORK_BUDGET_FIELD_NUMBER: _ClassVar[int]
    BINDINGS_FIELD_NUMBER: _ClassVar[int]
    OMIT_LOCATIONS_FIELD_NUMBER: _ClassVar[int]
    LIMIT_FIELD_NUMBER: _ClassVar[int]
    WITNESSES_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    query: str
    work_budget: int
    bindings: _containers.MessageMap[str, QueryValue]
    omit_locations: bool
    limit: int
    witnesses: bool
    def __init__(self, snapshot: _Optional[str] = ..., query: _Optional[str] = ..., work_budget: _Optional[int] = ..., bindings: _Optional[_Mapping[str, QueryValue]] = ..., omit_locations: _Optional[bool] = ..., limit: _Optional[int] = ..., witnesses: _Optional[bool] = ...) -> None: ...

class QueryRow(_message.Message):
    __slots__ = ("cells", "cell_kinds", "cell_refs", "cell_entity", "cite_index", "cell_why", "witnesses")
    CELLS_FIELD_NUMBER: _ClassVar[int]
    CELL_KINDS_FIELD_NUMBER: _ClassVar[int]
    CELL_REFS_FIELD_NUMBER: _ClassVar[int]
    CELL_ENTITY_FIELD_NUMBER: _ClassVar[int]
    CITE_INDEX_FIELD_NUMBER: _ClassVar[int]
    CELL_WHY_FIELD_NUMBER: _ClassVar[int]
    WITNESSES_FIELD_NUMBER: _ClassVar[int]
    cells: _containers.RepeatedScalarFieldContainer[str]
    cell_kinds: _containers.RepeatedScalarFieldContainer[str]
    cell_refs: _containers.RepeatedScalarFieldContainer[str]
    cell_entity: _containers.RepeatedScalarFieldContainer[int]
    cite_index: _containers.RepeatedScalarFieldContainer[int]
    cell_why: _containers.RepeatedScalarFieldContainer[str]
    witnesses: _containers.RepeatedCompositeFieldContainer[QueryWitness]
    def __init__(self, cells: _Optional[_Iterable[str]] = ..., cell_kinds: _Optional[_Iterable[str]] = ..., cell_refs: _Optional[_Iterable[str]] = ..., cell_entity: _Optional[_Iterable[int]] = ..., cite_index: _Optional[_Iterable[int]] = ..., cell_why: _Optional[_Iterable[str]] = ..., witnesses: _Optional[_Iterable[_Union[QueryWitness, _Mapping]]] = ...) -> None: ...

class QueryWitness(_message.Message):
    __slots__ = ("relation", "values", "value_entity", "rule", "negated", "cite_index", "children")
    RELATION_FIELD_NUMBER: _ClassVar[int]
    VALUES_FIELD_NUMBER: _ClassVar[int]
    VALUE_ENTITY_FIELD_NUMBER: _ClassVar[int]
    RULE_FIELD_NUMBER: _ClassVar[int]
    NEGATED_FIELD_NUMBER: _ClassVar[int]
    CITE_INDEX_FIELD_NUMBER: _ClassVar[int]
    CHILDREN_FIELD_NUMBER: _ClassVar[int]
    relation: str
    values: _containers.RepeatedScalarFieldContainer[str]
    value_entity: _containers.RepeatedScalarFieldContainer[int]
    rule: str
    negated: bool
    cite_index: _containers.RepeatedScalarFieldContainer[int]
    children: _containers.RepeatedCompositeFieldContainer[QueryWitness]
    def __init__(self, relation: _Optional[str] = ..., values: _Optional[_Iterable[str]] = ..., value_entity: _Optional[_Iterable[int]] = ..., rule: _Optional[str] = ..., negated: _Optional[bool] = ..., cite_index: _Optional[_Iterable[int]] = ..., children: _Optional[_Iterable[_Union[QueryWitness, _Mapping]]] = ...) -> None: ...

class AnswerEntity(_message.Message):
    __slots__ = ("kind", "ref", "pin", "sheet_ids", "reason")
    KIND_FIELD_NUMBER: _ClassVar[int]
    REF_FIELD_NUMBER: _ClassVar[int]
    PIN_FIELD_NUMBER: _ClassVar[int]
    SHEET_IDS_FIELD_NUMBER: _ClassVar[int]
    REASON_FIELD_NUMBER: _ClassVar[int]
    kind: str
    ref: str
    pin: str
    sheet_ids: _containers.RepeatedScalarFieldContainer[str]
    reason: _checks_pb2.LocateReason
    def __init__(self, kind: _Optional[str] = ..., ref: _Optional[str] = ..., pin: _Optional[str] = ..., sheet_ids: _Optional[_Iterable[str]] = ..., reason: _Optional[_Union[_checks_pb2.LocateReason, str]] = ...) -> None: ...

class RunQueryResponse(_message.Message):
    __slots__ = ("columns", "rows", "column_kinds", "query", "source", "work", "bindings", "entities", "sources", "total", "warnings")
    class BindingsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: QueryValue
        def __init__(self, key: _Optional[str] = ..., value: _Optional[_Union[QueryValue, _Mapping]] = ...) -> None: ...
    COLUMNS_FIELD_NUMBER: _ClassVar[int]
    ROWS_FIELD_NUMBER: _ClassVar[int]
    COLUMN_KINDS_FIELD_NUMBER: _ClassVar[int]
    QUERY_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    WORK_FIELD_NUMBER: _ClassVar[int]
    BINDINGS_FIELD_NUMBER: _ClassVar[int]
    ENTITIES_FIELD_NUMBER: _ClassVar[int]
    SOURCES_FIELD_NUMBER: _ClassVar[int]
    TOTAL_FIELD_NUMBER: _ClassVar[int]
    WARNINGS_FIELD_NUMBER: _ClassVar[int]
    columns: _containers.RepeatedScalarFieldContainer[str]
    rows: _containers.RepeatedCompositeFieldContainer[QueryRow]
    column_kinds: _containers.RepeatedScalarFieldContainer[str]
    query: str
    source: str
    work: int
    bindings: _containers.MessageMap[str, QueryValue]
    entities: _containers.RepeatedCompositeFieldContainer[AnswerEntity]
    sources: _containers.RepeatedScalarFieldContainer[str]
    total: int
    warnings: _containers.RepeatedCompositeFieldContainer[QueryWarning]
    def __init__(self, columns: _Optional[_Iterable[str]] = ..., rows: _Optional[_Iterable[_Union[QueryRow, _Mapping]]] = ..., column_kinds: _Optional[_Iterable[str]] = ..., query: _Optional[str] = ..., source: _Optional[str] = ..., work: _Optional[int] = ..., bindings: _Optional[_Mapping[str, QueryValue]] = ..., entities: _Optional[_Iterable[_Union[AnswerEntity, _Mapping]]] = ..., sources: _Optional[_Iterable[str]] = ..., total: _Optional[int] = ..., warnings: _Optional[_Iterable[_Union[QueryWarning, _Mapping]]] = ...) -> None: ...

class QueryWarning(_message.Message):
    __slots__ = ("rule", "message")
    RULE_FIELD_NUMBER: _ClassVar[int]
    MESSAGE_FIELD_NUMBER: _ClassVar[int]
    rule: str
    message: str
    def __init__(self, rule: _Optional[str] = ..., message: _Optional[str] = ...) -> None: ...

class QueryValue(_message.Message):
    __slots__ = ("text", "number", "list")
    TEXT_FIELD_NUMBER: _ClassVar[int]
    NUMBER_FIELD_NUMBER: _ClassVar[int]
    LIST_FIELD_NUMBER: _ClassVar[int]
    text: str
    number: float
    list: QueryValueList
    def __init__(self, text: _Optional[str] = ..., number: _Optional[float] = ..., list: _Optional[_Union[QueryValueList, _Mapping]] = ...) -> None: ...

class QueryValueList(_message.Message):
    __slots__ = ("values",)
    VALUES_FIELD_NUMBER: _ClassVar[int]
    values: _containers.RepeatedCompositeFieldContainer[QueryValue]
    def __init__(self, values: _Optional[_Iterable[_Union[QueryValue, _Mapping]]] = ...) -> None: ...

class ListRelationsRequest(_message.Message):
    __slots__ = ("snapshot", "overlay", "path")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    OVERLAY_FIELD_NUMBER: _ClassVar[int]
    PATH_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    overlay: _config_pb2.OverlayConfig
    path: str
    def __init__(self, snapshot: _Optional[str] = ..., overlay: _Optional[_Union[_config_pb2.OverlayConfig, _Mapping]] = ..., path: _Optional[str] = ...) -> None: ...

class RelationInfo(_message.Message):
    __slots__ = ("name", "args", "summary", "kind", "detail", "signature", "definition")
    NAME_FIELD_NUMBER: _ClassVar[int]
    ARGS_FIELD_NUMBER: _ClassVar[int]
    SUMMARY_FIELD_NUMBER: _ClassVar[int]
    KIND_FIELD_NUMBER: _ClassVar[int]
    DETAIL_FIELD_NUMBER: _ClassVar[int]
    SIGNATURE_FIELD_NUMBER: _ClassVar[int]
    DEFINITION_FIELD_NUMBER: _ClassVar[int]
    name: str
    args: _containers.RepeatedScalarFieldContainer[str]
    summary: str
    kind: str
    detail: str
    signature: str
    definition: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, name: _Optional[str] = ..., args: _Optional[_Iterable[str]] = ..., summary: _Optional[str] = ..., kind: _Optional[str] = ..., detail: _Optional[str] = ..., signature: _Optional[str] = ..., definition: _Optional[_Iterable[str]] = ...) -> None: ...

class RelationEntry(_message.Message):
    __slots__ = ("path", "entry_kind", "signature", "doc", "detail", "module", "definition", "inferred", "members", "args")
    PATH_FIELD_NUMBER: _ClassVar[int]
    ENTRY_KIND_FIELD_NUMBER: _ClassVar[int]
    SIGNATURE_FIELD_NUMBER: _ClassVar[int]
    DOC_FIELD_NUMBER: _ClassVar[int]
    DETAIL_FIELD_NUMBER: _ClassVar[int]
    MODULE_FIELD_NUMBER: _ClassVar[int]
    DEFINITION_FIELD_NUMBER: _ClassVar[int]
    INFERRED_FIELD_NUMBER: _ClassVar[int]
    MEMBERS_FIELD_NUMBER: _ClassVar[int]
    ARGS_FIELD_NUMBER: _ClassVar[int]
    path: str
    entry_kind: str
    signature: str
    doc: str
    detail: str
    module: str
    definition: _containers.RepeatedScalarFieldContainer[str]
    inferred: _containers.RepeatedScalarFieldContainer[str]
    members: _containers.RepeatedCompositeFieldContainer[RelationEntry]
    args: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, path: _Optional[str] = ..., entry_kind: _Optional[str] = ..., signature: _Optional[str] = ..., doc: _Optional[str] = ..., detail: _Optional[str] = ..., module: _Optional[str] = ..., definition: _Optional[_Iterable[str]] = ..., inferred: _Optional[_Iterable[str]] = ..., members: _Optional[_Iterable[_Union[RelationEntry, _Mapping]]] = ..., args: _Optional[_Iterable[str]] = ...) -> None: ...

class ExampleQuery(_message.Message):
    __slots__ = ("label", "query", "teaches")
    LABEL_FIELD_NUMBER: _ClassVar[int]
    QUERY_FIELD_NUMBER: _ClassVar[int]
    TEACHES_FIELD_NUMBER: _ClassVar[int]
    label: str
    query: str
    teaches: str
    def __init__(self, label: _Optional[str] = ..., query: _Optional[str] = ..., teaches: _Optional[str] = ...) -> None: ...

class EntityQuery(_message.Message):
    __slots__ = ("kind", "query", "teaches", "binds", "label")
    KIND_FIELD_NUMBER: _ClassVar[int]
    QUERY_FIELD_NUMBER: _ClassVar[int]
    TEACHES_FIELD_NUMBER: _ClassVar[int]
    BINDS_FIELD_NUMBER: _ClassVar[int]
    LABEL_FIELD_NUMBER: _ClassVar[int]
    kind: str
    query: str
    teaches: str
    binds: _containers.RepeatedScalarFieldContainer[str]
    label: str
    def __init__(self, kind: _Optional[str] = ..., query: _Optional[str] = ..., teaches: _Optional[str] = ..., binds: _Optional[_Iterable[str]] = ..., label: _Optional[str] = ...) -> None: ...

class SearchQuery(_message.Message):
    __slots__ = ("query", "teaches", "bind", "pattern")
    QUERY_FIELD_NUMBER: _ClassVar[int]
    TEACHES_FIELD_NUMBER: _ClassVar[int]
    BIND_FIELD_NUMBER: _ClassVar[int]
    PATTERN_FIELD_NUMBER: _ClassVar[int]
    query: str
    teaches: str
    bind: str
    pattern: str
    def __init__(self, query: _Optional[str] = ..., teaches: _Optional[str] = ..., bind: _Optional[str] = ..., pattern: _Optional[str] = ...) -> None: ...

class ListRelationsResponse(_message.Message):
    __slots__ = ("relations", "examples", "entity_queries", "search_query", "entry")
    RELATIONS_FIELD_NUMBER: _ClassVar[int]
    EXAMPLES_FIELD_NUMBER: _ClassVar[int]
    ENTITY_QUERIES_FIELD_NUMBER: _ClassVar[int]
    SEARCH_QUERY_FIELD_NUMBER: _ClassVar[int]
    ENTRY_FIELD_NUMBER: _ClassVar[int]
    relations: _containers.RepeatedCompositeFieldContainer[RelationInfo]
    examples: _containers.RepeatedCompositeFieldContainer[ExampleQuery]
    entity_queries: _containers.RepeatedCompositeFieldContainer[EntityQuery]
    search_query: SearchQuery
    entry: RelationEntry
    def __init__(self, relations: _Optional[_Iterable[_Union[RelationInfo, _Mapping]]] = ..., examples: _Optional[_Iterable[_Union[ExampleQuery, _Mapping]]] = ..., entity_queries: _Optional[_Iterable[_Union[EntityQuery, _Mapping]]] = ..., search_query: _Optional[_Union[SearchQuery, _Mapping]] = ..., entry: _Optional[_Union[RelationEntry, _Mapping]] = ...) -> None: ...

class QuerySet(_message.Message):
    __slots__ = ("title", "preamble", "queries")
    TITLE_FIELD_NUMBER: _ClassVar[int]
    PREAMBLE_FIELD_NUMBER: _ClassVar[int]
    QUERIES_FIELD_NUMBER: _ClassVar[int]
    title: str
    preamble: str
    queries: _containers.RepeatedCompositeFieldContainer[NamedQuery]
    def __init__(self, title: _Optional[str] = ..., preamble: _Optional[str] = ..., queries: _Optional[_Iterable[_Union[NamedQuery, _Mapping]]] = ...) -> None: ...

class NamedQuery(_message.Message):
    __slots__ = ("name", "query", "description", "bindings")
    class BindingsEntry(_message.Message):
        __slots__ = ("key", "value")
        KEY_FIELD_NUMBER: _ClassVar[int]
        VALUE_FIELD_NUMBER: _ClassVar[int]
        key: str
        value: QueryValue
        def __init__(self, key: _Optional[str] = ..., value: _Optional[_Union[QueryValue, _Mapping]] = ...) -> None: ...
    NAME_FIELD_NUMBER: _ClassVar[int]
    QUERY_FIELD_NUMBER: _ClassVar[int]
    DESCRIPTION_FIELD_NUMBER: _ClassVar[int]
    BINDINGS_FIELD_NUMBER: _ClassVar[int]
    name: str
    query: str
    description: str
    bindings: _containers.MessageMap[str, QueryValue]
    def __init__(self, name: _Optional[str] = ..., query: _Optional[str] = ..., description: _Optional[str] = ..., bindings: _Optional[_Mapping[str, QueryValue]] = ...) -> None: ...

class RunQueriesRequest(_message.Message):
    __slots__ = ("snapshot", "set", "work_budget", "omit_locations", "witnesses")
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    SET_FIELD_NUMBER: _ClassVar[int]
    WORK_BUDGET_FIELD_NUMBER: _ClassVar[int]
    OMIT_LOCATIONS_FIELD_NUMBER: _ClassVar[int]
    WITNESSES_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    set: QuerySet
    work_budget: int
    omit_locations: bool
    witnesses: bool
    def __init__(self, snapshot: _Optional[str] = ..., set: _Optional[_Union[QuerySet, _Mapping]] = ..., work_budget: _Optional[int] = ..., omit_locations: _Optional[bool] = ..., witnesses: _Optional[bool] = ...) -> None: ...

class RunQueriesResponse(_message.Message):
    __slots__ = ("title", "preamble", "source", "results")
    TITLE_FIELD_NUMBER: _ClassVar[int]
    PREAMBLE_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    RESULTS_FIELD_NUMBER: _ClassVar[int]
    title: str
    preamble: str
    source: str
    results: _containers.RepeatedCompositeFieldContainer[NamedQueryResult]
    def __init__(self, title: _Optional[str] = ..., preamble: _Optional[str] = ..., source: _Optional[str] = ..., results: _Optional[_Iterable[_Union[NamedQueryResult, _Mapping]]] = ...) -> None: ...

class NamedQueryResult(_message.Message):
    __slots__ = ("name", "description", "result", "error", "error_at")
    NAME_FIELD_NUMBER: _ClassVar[int]
    DESCRIPTION_FIELD_NUMBER: _ClassVar[int]
    RESULT_FIELD_NUMBER: _ClassVar[int]
    ERROR_FIELD_NUMBER: _ClassVar[int]
    ERROR_AT_FIELD_NUMBER: _ClassVar[int]
    name: str
    description: str
    result: RunQueryResponse
    error: str
    error_at: TextPosition
    def __init__(self, name: _Optional[str] = ..., description: _Optional[str] = ..., result: _Optional[_Union[RunQueryResponse, _Mapping]] = ..., error: _Optional[str] = ..., error_at: _Optional[_Union[TextPosition, _Mapping]] = ...) -> None: ...

class TextPosition(_message.Message):
    __slots__ = ("offset", "line", "column", "caret")
    OFFSET_FIELD_NUMBER: _ClassVar[int]
    LINE_FIELD_NUMBER: _ClassVar[int]
    COLUMN_FIELD_NUMBER: _ClassVar[int]
    CARET_FIELD_NUMBER: _ClassVar[int]
    offset: int
    line: int
    column: int
    caret: str
    def __init__(self, offset: _Optional[int] = ..., line: _Optional[int] = ..., column: _Optional[int] = ..., caret: _Optional[str] = ...) -> None: ...

class ListQuerySetsRequest(_message.Message):
    __slots__ = ("snapshot",)
    SNAPSHOT_FIELD_NUMBER: _ClassVar[int]
    snapshot: str
    def __init__(self, snapshot: _Optional[str] = ...) -> None: ...

class ListQuerySetsResponse(_message.Message):
    __slots__ = ("project", "query_sets")
    PROJECT_FIELD_NUMBER: _ClassVar[int]
    QUERY_SETS_FIELD_NUMBER: _ClassVar[int]
    project: str
    query_sets: _containers.RepeatedCompositeFieldContainer[NamedQuerySet]
    def __init__(self, project: _Optional[str] = ..., query_sets: _Optional[_Iterable[_Union[NamedQuerySet, _Mapping]]] = ...) -> None: ...

class NamedQuerySet(_message.Message):
    __slots__ = ("name", "set", "source")
    NAME_FIELD_NUMBER: _ClassVar[int]
    SET_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    name: str
    set: QuerySet
    source: str
    def __init__(self, name: _Optional[str] = ..., set: _Optional[_Union[QuerySet, _Mapping]] = ..., source: _Optional[str] = ...) -> None: ...

class ParseQuerySetRequest(_message.Message):
    __slots__ = ("text",)
    TEXT_FIELD_NUMBER: _ClassVar[int]
    text: str
    def __init__(self, text: _Optional[str] = ...) -> None: ...

class ParseQuerySetResponse(_message.Message):
    __slots__ = ("set",)
    SET_FIELD_NUMBER: _ClassVar[int]
    set: QuerySet
    def __init__(self, set: _Optional[_Union[QuerySet, _Mapping]] = ...) -> None: ...
