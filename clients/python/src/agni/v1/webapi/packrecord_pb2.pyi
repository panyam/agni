import datetime

from agni.v1.webapi import config_pb2 as _config_pb2
from agni.v1.webapi import designs_pb2 as _designs_pb2
from agni.v1.webapi import snapshot_pb2 as _snapshot_pb2
from google.protobuf import timestamp_pb2 as _timestamp_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class PackRecord(_message.Message):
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
    config: _config_pb2.AnalysisConfig
    files: _containers.RepeatedCompositeFieldContainer[_snapshot_pb2.SnapshotFile]
    uri: str
    hash: str
    update_time: _timestamp_pb2.Timestamp
    source: _designs_pb2.ArtifactSource
    def __init__(self, name: _Optional[str] = ..., title: _Optional[str] = ..., config: _Optional[_Union[_config_pb2.AnalysisConfig, _Mapping]] = ..., files: _Optional[_Iterable[_Union[_snapshot_pb2.SnapshotFile, _Mapping]]] = ..., uri: _Optional[str] = ..., hash: _Optional[str] = ..., update_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ..., source: _Optional[_Union[_designs_pb2.ArtifactSource, _Mapping]] = ...) -> None: ...
