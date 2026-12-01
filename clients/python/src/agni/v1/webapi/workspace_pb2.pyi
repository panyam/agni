import datetime

from google.protobuf import timestamp_pb2 as _timestamp_pb2
from agni.v1.webapi import project_pb2 as _project_pb2
from google.protobuf.internal import containers as _containers
from google.protobuf.internal import enum_type_wrapper as _enum_type_wrapper
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class MountKind(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    MOUNT_KIND_UNSPECIFIED: _ClassVar[MountKind]
    MOUNT_KIND_FILE: _ClassVar[MountKind]
    MOUNT_KIND_UPLOADS: _ClassVar[MountKind]
    MOUNT_KIND_GITHUB: _ClassVar[MountKind]
    MOUNT_KIND_S3: _ClassVar[MountKind]
    MOUNT_KIND_GCS: _ClassVar[MountKind]
    MOUNT_KIND_MSGRAPH: _ClassVar[MountKind]
    MOUNT_KIND_AZBLOB: _ClassVar[MountKind]

class FileKind(int, metaclass=_enum_type_wrapper.EnumTypeWrapper):
    __slots__ = ()
    FILE_KIND_UNSPECIFIED: _ClassVar[FileKind]
    FILE_KIND_DESIGN: _ClassVar[FileKind]
    FILE_KIND_DATASHEET: _ClassVar[FileKind]
MOUNT_KIND_UNSPECIFIED: MountKind
MOUNT_KIND_FILE: MountKind
MOUNT_KIND_UPLOADS: MountKind
MOUNT_KIND_GITHUB: MountKind
MOUNT_KIND_S3: MountKind
MOUNT_KIND_GCS: MountKind
MOUNT_KIND_MSGRAPH: MountKind
MOUNT_KIND_AZBLOB: MountKind
FILE_KIND_UNSPECIFIED: FileKind
FILE_KIND_DESIGN: FileKind
FILE_KIND_DATASHEET: FileKind

class WriteMountFilesRequest(_message.Message):
    __slots__ = ("uri", "files", "delete", "message")
    URI_FIELD_NUMBER: _ClassVar[int]
    FILES_FIELD_NUMBER: _ClassVar[int]
    DELETE_FIELD_NUMBER: _ClassVar[int]
    MESSAGE_FIELD_NUMBER: _ClassVar[int]
    uri: str
    files: _containers.RepeatedCompositeFieldContainer[MountFileWrite]
    delete: _containers.RepeatedScalarFieldContainer[str]
    message: str
    def __init__(self, uri: _Optional[str] = ..., files: _Optional[_Iterable[_Union[MountFileWrite, _Mapping]]] = ..., delete: _Optional[_Iterable[str]] = ..., message: _Optional[str] = ...) -> None: ...

class MountFileWrite(_message.Message):
    __slots__ = ("path", "content", "sha256", "if_match", "if_absent")
    PATH_FIELD_NUMBER: _ClassVar[int]
    CONTENT_FIELD_NUMBER: _ClassVar[int]
    SHA256_FIELD_NUMBER: _ClassVar[int]
    IF_MATCH_FIELD_NUMBER: _ClassVar[int]
    IF_ABSENT_FIELD_NUMBER: _ClassVar[int]
    path: str
    content: bytes
    sha256: str
    if_match: str
    if_absent: bool
    def __init__(self, path: _Optional[str] = ..., content: _Optional[bytes] = ..., sha256: _Optional[str] = ..., if_match: _Optional[str] = ..., if_absent: _Optional[bool] = ...) -> None: ...

class WriteMountFilesResponse(_message.Message):
    __slots__ = ("written", "deleted", "designs")
    WRITTEN_FIELD_NUMBER: _ClassVar[int]
    DELETED_FIELD_NUMBER: _ClassVar[int]
    DESIGNS_FIELD_NUMBER: _ClassVar[int]
    written: _containers.RepeatedScalarFieldContainer[str]
    deleted: _containers.RepeatedScalarFieldContainer[str]
    designs: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, written: _Optional[_Iterable[str]] = ..., deleted: _Optional[_Iterable[str]] = ..., designs: _Optional[_Iterable[str]] = ...) -> None: ...

class StatMountFilesRequest(_message.Message):
    __slots__ = ("uri", "paths")
    URI_FIELD_NUMBER: _ClassVar[int]
    PATHS_FIELD_NUMBER: _ClassVar[int]
    uri: str
    paths: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, uri: _Optional[str] = ..., paths: _Optional[_Iterable[str]] = ...) -> None: ...

class StatMountFilesResponse(_message.Message):
    __slots__ = ("files", "max_bytes")
    FILES_FIELD_NUMBER: _ClassVar[int]
    MAX_BYTES_FIELD_NUMBER: _ClassVar[int]
    files: _containers.RepeatedCompositeFieldContainer[MountFileVersion]
    max_bytes: int
    def __init__(self, files: _Optional[_Iterable[_Union[MountFileVersion, _Mapping]]] = ..., max_bytes: _Optional[int] = ...) -> None: ...

class MountFileVersion(_message.Message):
    __slots__ = ("path", "version")
    PATH_FIELD_NUMBER: _ClassVar[int]
    VERSION_FIELD_NUMBER: _ClassVar[int]
    path: str
    version: str
    def __init__(self, path: _Optional[str] = ..., version: _Optional[str] = ...) -> None: ...

class ListMountWritesRequest(_message.Message):
    __slots__ = ("mount",)
    MOUNT_FIELD_NUMBER: _ClassVar[int]
    mount: str
    def __init__(self, mount: _Optional[str] = ...) -> None: ...

class MountWrite(_message.Message):
    __slots__ = ("mount", "subject", "time", "written", "deleted", "designs", "message")
    MOUNT_FIELD_NUMBER: _ClassVar[int]
    SUBJECT_FIELD_NUMBER: _ClassVar[int]
    TIME_FIELD_NUMBER: _ClassVar[int]
    WRITTEN_FIELD_NUMBER: _ClassVar[int]
    DELETED_FIELD_NUMBER: _ClassVar[int]
    DESIGNS_FIELD_NUMBER: _ClassVar[int]
    MESSAGE_FIELD_NUMBER: _ClassVar[int]
    mount: str
    subject: str
    time: str
    written: _containers.RepeatedScalarFieldContainer[str]
    deleted: _containers.RepeatedScalarFieldContainer[str]
    designs: _containers.RepeatedScalarFieldContainer[str]
    message: str
    def __init__(self, mount: _Optional[str] = ..., subject: _Optional[str] = ..., time: _Optional[str] = ..., written: _Optional[_Iterable[str]] = ..., deleted: _Optional[_Iterable[str]] = ..., designs: _Optional[_Iterable[str]] = ..., message: _Optional[str] = ...) -> None: ...

class ListMountWritesResponse(_message.Message):
    __slots__ = ("writes",)
    WRITES_FIELD_NUMBER: _ClassVar[int]
    writes: _containers.RepeatedCompositeFieldContainer[MountWrite]
    def __init__(self, writes: _Optional[_Iterable[_Union[MountWrite, _Mapping]]] = ...) -> None: ...

class Mount(_message.Message):
    __slots__ = ("name", "root", "uri", "kind", "source", "ref", "commit", "fixed", "writable", "connection", "source_hidden", "can_publish")
    NAME_FIELD_NUMBER: _ClassVar[int]
    ROOT_FIELD_NUMBER: _ClassVar[int]
    URI_FIELD_NUMBER: _ClassVar[int]
    KIND_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    REF_FIELD_NUMBER: _ClassVar[int]
    COMMIT_FIELD_NUMBER: _ClassVar[int]
    FIXED_FIELD_NUMBER: _ClassVar[int]
    WRITABLE_FIELD_NUMBER: _ClassVar[int]
    CONNECTION_FIELD_NUMBER: _ClassVar[int]
    SOURCE_HIDDEN_FIELD_NUMBER: _ClassVar[int]
    CAN_PUBLISH_FIELD_NUMBER: _ClassVar[int]
    name: str
    root: str
    uri: str
    kind: MountKind
    source: str
    ref: str
    commit: str
    fixed: bool
    writable: bool
    connection: str
    source_hidden: bool
    can_publish: bool
    def __init__(self, name: _Optional[str] = ..., root: _Optional[str] = ..., uri: _Optional[str] = ..., kind: _Optional[_Union[MountKind, str]] = ..., source: _Optional[str] = ..., ref: _Optional[str] = ..., commit: _Optional[str] = ..., fixed: _Optional[bool] = ..., writable: _Optional[bool] = ..., connection: _Optional[str] = ..., source_hidden: _Optional[bool] = ..., can_publish: _Optional[bool] = ...) -> None: ...

class CreateMountRequest(_message.Message):
    __slots__ = ("name", "source", "ref", "connection")
    NAME_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    REF_FIELD_NUMBER: _ClassVar[int]
    CONNECTION_FIELD_NUMBER: _ClassVar[int]
    name: str
    source: str
    ref: str
    connection: str
    def __init__(self, name: _Optional[str] = ..., source: _Optional[str] = ..., ref: _Optional[str] = ..., connection: _Optional[str] = ...) -> None: ...

class DeleteMountRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class DeleteMountResponse(_message.Message):
    __slots__ = ()
    def __init__(self) -> None: ...

class CreateMountWebhookRequest(_message.Message):
    __slots__ = ("name", "url")
    NAME_FIELD_NUMBER: _ClassVar[int]
    URL_FIELD_NUMBER: _ClassVar[int]
    name: str
    url: str
    def __init__(self, name: _Optional[str] = ..., url: _Optional[str] = ...) -> None: ...

class MountWebhook(_message.Message):
    __slots__ = ("mount", "source", "id", "url", "events", "created", "subscription_id", "expire_time")
    MOUNT_FIELD_NUMBER: _ClassVar[int]
    SOURCE_FIELD_NUMBER: _ClassVar[int]
    ID_FIELD_NUMBER: _ClassVar[int]
    URL_FIELD_NUMBER: _ClassVar[int]
    EVENTS_FIELD_NUMBER: _ClassVar[int]
    CREATED_FIELD_NUMBER: _ClassVar[int]
    SUBSCRIPTION_ID_FIELD_NUMBER: _ClassVar[int]
    EXPIRE_TIME_FIELD_NUMBER: _ClassVar[int]
    mount: str
    source: str
    id: int
    url: str
    events: _containers.RepeatedScalarFieldContainer[str]
    created: bool
    subscription_id: str
    expire_time: _timestamp_pb2.Timestamp
    def __init__(self, mount: _Optional[str] = ..., source: _Optional[str] = ..., id: _Optional[int] = ..., url: _Optional[str] = ..., events: _Optional[_Iterable[str]] = ..., created: _Optional[bool] = ..., subscription_id: _Optional[str] = ..., expire_time: _Optional[_Union[datetime.datetime, _timestamp_pb2.Timestamp, _Mapping]] = ...) -> None: ...

class GetMountRequest(_message.Message):
    __slots__ = ("name",)
    NAME_FIELD_NUMBER: _ClassVar[int]
    name: str
    def __init__(self, name: _Optional[str] = ...) -> None: ...

class ListMountsRequest(_message.Message):
    __slots__ = ("opens",)
    OPENS_FIELD_NUMBER: _ClassVar[int]
    opens: _containers.RepeatedScalarFieldContainer[FileKind]
    def __init__(self, opens: _Optional[_Iterable[_Union[FileKind, str]]] = ...) -> None: ...

class ListMountsResponse(_message.Message):
    __slots__ = ("mounts", "pruned_mounts", "can_create_mounts", "sign_in_url")
    MOUNTS_FIELD_NUMBER: _ClassVar[int]
    PRUNED_MOUNTS_FIELD_NUMBER: _ClassVar[int]
    CAN_CREATE_MOUNTS_FIELD_NUMBER: _ClassVar[int]
    SIGN_IN_URL_FIELD_NUMBER: _ClassVar[int]
    mounts: _containers.RepeatedCompositeFieldContainer[Mount]
    pruned_mounts: int
    can_create_mounts: bool
    sign_in_url: str
    def __init__(self, mounts: _Optional[_Iterable[_Union[Mount, _Mapping]]] = ..., pruned_mounts: _Optional[int] = ..., can_create_mounts: _Optional[bool] = ..., sign_in_url: _Optional[str] = ...) -> None: ...

class DirEntry(_message.Message):
    __slots__ = ("name", "is_dir", "format", "uri", "kind", "board_uri")
    NAME_FIELD_NUMBER: _ClassVar[int]
    IS_DIR_FIELD_NUMBER: _ClassVar[int]
    FORMAT_FIELD_NUMBER: _ClassVar[int]
    URI_FIELD_NUMBER: _ClassVar[int]
    KIND_FIELD_NUMBER: _ClassVar[int]
    BOARD_URI_FIELD_NUMBER: _ClassVar[int]
    name: str
    is_dir: bool
    format: str
    uri: str
    kind: FileKind
    board_uri: str
    def __init__(self, name: _Optional[str] = ..., is_dir: _Optional[bool] = ..., format: _Optional[str] = ..., uri: _Optional[str] = ..., kind: _Optional[_Union[FileKind, str]] = ..., board_uri: _Optional[str] = ...) -> None: ...

class ListDirRequest(_message.Message):
    __slots__ = ("uri", "opens", "mark_boards")
    URI_FIELD_NUMBER: _ClassVar[int]
    OPENS_FIELD_NUMBER: _ClassVar[int]
    MARK_BOARDS_FIELD_NUMBER: _ClassVar[int]
    uri: str
    opens: _containers.RepeatedScalarFieldContainer[FileKind]
    mark_boards: bool
    def __init__(self, uri: _Optional[str] = ..., opens: _Optional[_Iterable[_Union[FileKind, str]]] = ..., mark_boards: _Optional[bool] = ...) -> None: ...

class ListDirResponse(_message.Message):
    __slots__ = ("entries",)
    ENTRIES_FIELD_NUMBER: _ClassVar[int]
    entries: _containers.RepeatedCompositeFieldContainer[DirEntry]
    def __init__(self, entries: _Optional[_Iterable[_Union[DirEntry, _Mapping]]] = ...) -> None: ...

class ListDesignFilesRequest(_message.Message):
    __slots__ = ("uri",)
    URI_FIELD_NUMBER: _ClassVar[int]
    uri: str
    def __init__(self, uri: _Optional[str] = ...) -> None: ...

class ListDesignFilesResponse(_message.Message):
    __slots__ = ("mount", "files", "total_size", "over_cap", "max_bytes")
    MOUNT_FIELD_NUMBER: _ClassVar[int]
    FILES_FIELD_NUMBER: _ClassVar[int]
    TOTAL_SIZE_FIELD_NUMBER: _ClassVar[int]
    OVER_CAP_FIELD_NUMBER: _ClassVar[int]
    MAX_BYTES_FIELD_NUMBER: _ClassVar[int]
    mount: str
    files: _containers.RepeatedCompositeFieldContainer[DesignFile]
    total_size: int
    over_cap: bool
    max_bytes: int
    def __init__(self, mount: _Optional[str] = ..., files: _Optional[_Iterable[_Union[DesignFile, _Mapping]]] = ..., total_size: _Optional[int] = ..., over_cap: _Optional[bool] = ..., max_bytes: _Optional[int] = ...) -> None: ...

class DesignFile(_message.Message):
    __slots__ = ("path", "size", "sha256", "board")
    PATH_FIELD_NUMBER: _ClassVar[int]
    SIZE_FIELD_NUMBER: _ClassVar[int]
    SHA256_FIELD_NUMBER: _ClassVar[int]
    BOARD_FIELD_NUMBER: _ClassVar[int]
    path: str
    size: int
    sha256: str
    board: bool
    def __init__(self, path: _Optional[str] = ..., size: _Optional[int] = ..., sha256: _Optional[str] = ..., board: _Optional[bool] = ...) -> None: ...

class DeclareCompanionRequest(_message.Message):
    __slots__ = ("design_uri", "companion_uri")
    DESIGN_URI_FIELD_NUMBER: _ClassVar[int]
    COMPANION_URI_FIELD_NUMBER: _ClassVar[int]
    design_uri: str
    companion_uri: str
    def __init__(self, design_uri: _Optional[str] = ..., companion_uri: _Optional[str] = ...) -> None: ...

class DeclareCompanionResponse(_message.Message):
    __slots__ = ("descriptor_uri", "design_yaml", "existed", "changed")
    DESCRIPTOR_URI_FIELD_NUMBER: _ClassVar[int]
    DESIGN_YAML_FIELD_NUMBER: _ClassVar[int]
    EXISTED_FIELD_NUMBER: _ClassVar[int]
    CHANGED_FIELD_NUMBER: _ClassVar[int]
    descriptor_uri: str
    design_yaml: str
    existed: bool
    changed: bool
    def __init__(self, descriptor_uri: _Optional[str] = ..., design_yaml: _Optional[str] = ..., existed: _Optional[bool] = ..., changed: _Optional[bool] = ...) -> None: ...

class ProposeDesignsRequest(_message.Message):
    __slots__ = ("uri",)
    URI_FIELD_NUMBER: _ClassVar[int]
    uri: str
    def __init__(self, uri: _Optional[str] = ...) -> None: ...

class ProposeDesignsResponse(_message.Message):
    __slots__ = ("designs", "unread", "support")
    DESIGNS_FIELD_NUMBER: _ClassVar[int]
    UNREAD_FIELD_NUMBER: _ClassVar[int]
    SUPPORT_FIELD_NUMBER: _ClassVar[int]
    designs: _containers.RepeatedCompositeFieldContainer[ProposedDesign]
    unread: _containers.RepeatedCompositeFieldContainer[UnreadFile]
    support: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, designs: _Optional[_Iterable[_Union[ProposedDesign, _Mapping]]] = ..., unread: _Optional[_Iterable[_Union[UnreadFile, _Mapping]]] = ..., support: _Optional[_Iterable[str]] = ...) -> None: ...

class ProposedDesign(_message.Message):
    __slots__ = ("folder", "design", "design_yaml", "files", "note", "declared")
    FOLDER_FIELD_NUMBER: _ClassVar[int]
    DESIGN_FIELD_NUMBER: _ClassVar[int]
    DESIGN_YAML_FIELD_NUMBER: _ClassVar[int]
    FILES_FIELD_NUMBER: _ClassVar[int]
    NOTE_FIELD_NUMBER: _ClassVar[int]
    DECLARED_FIELD_NUMBER: _ClassVar[int]
    folder: str
    design: _project_pb2.Design
    design_yaml: str
    files: _containers.RepeatedScalarFieldContainer[str]
    note: str
    declared: bool
    def __init__(self, folder: _Optional[str] = ..., design: _Optional[_Union[_project_pb2.Design, _Mapping]] = ..., design_yaml: _Optional[str] = ..., files: _Optional[_Iterable[str]] = ..., note: _Optional[str] = ..., declared: _Optional[bool] = ...) -> None: ...

class UnreadFile(_message.Message):
    __slots__ = ("path", "reason")
    PATH_FIELD_NUMBER: _ClassVar[int]
    REASON_FIELD_NUMBER: _ClassVar[int]
    path: str
    reason: str
    def __init__(self, path: _Optional[str] = ..., reason: _Optional[str] = ...) -> None: ...
