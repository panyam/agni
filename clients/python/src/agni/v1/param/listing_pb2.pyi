from google.protobuf.internal import containers as _containers
from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from collections.abc import Iterable as _Iterable, Mapping as _Mapping
from typing import ClassVar as _ClassVar, Optional as _Optional, Union as _Union

DESCRIPTOR: _descriptor.FileDescriptor

class Datasheet(_message.Message):
    __slots__ = ("pdf", "document", "doc_ir", "content_hash", "vendor", "kind", "pages", "doc_number", "published", "revised", "title", "has_electrical", "source_url", "access", "covers", "variants")
    PDF_FIELD_NUMBER: _ClassVar[int]
    DOCUMENT_FIELD_NUMBER: _ClassVar[int]
    DOC_IR_FIELD_NUMBER: _ClassVar[int]
    CONTENT_HASH_FIELD_NUMBER: _ClassVar[int]
    VENDOR_FIELD_NUMBER: _ClassVar[int]
    KIND_FIELD_NUMBER: _ClassVar[int]
    PAGES_FIELD_NUMBER: _ClassVar[int]
    DOC_NUMBER_FIELD_NUMBER: _ClassVar[int]
    PUBLISHED_FIELD_NUMBER: _ClassVar[int]
    REVISED_FIELD_NUMBER: _ClassVar[int]
    TITLE_FIELD_NUMBER: _ClassVar[int]
    HAS_ELECTRICAL_FIELD_NUMBER: _ClassVar[int]
    SOURCE_URL_FIELD_NUMBER: _ClassVar[int]
    ACCESS_FIELD_NUMBER: _ClassVar[int]
    COVERS_FIELD_NUMBER: _ClassVar[int]
    VARIANTS_FIELD_NUMBER: _ClassVar[int]
    pdf: str
    document: str
    doc_ir: str
    content_hash: str
    vendor: str
    kind: str
    pages: int
    doc_number: str
    published: str
    revised: str
    title: str
    has_electrical: bool
    source_url: str
    access: str
    covers: _containers.RepeatedScalarFieldContainer[str]
    variants: _containers.RepeatedScalarFieldContainer[str]
    def __init__(self, pdf: _Optional[str] = ..., document: _Optional[str] = ..., doc_ir: _Optional[str] = ..., content_hash: _Optional[str] = ..., vendor: _Optional[str] = ..., kind: _Optional[str] = ..., pages: _Optional[int] = ..., doc_number: _Optional[str] = ..., published: _Optional[str] = ..., revised: _Optional[str] = ..., title: _Optional[str] = ..., has_electrical: _Optional[bool] = ..., source_url: _Optional[str] = ..., access: _Optional[str] = ..., covers: _Optional[_Iterable[str]] = ..., variants: _Optional[_Iterable[str]] = ...) -> None: ...

class ListDatasheetsRequest(_message.Message):
    __slots__ = ("variant",)
    VARIANT_FIELD_NUMBER: _ClassVar[int]
    variant: str
    def __init__(self, variant: _Optional[str] = ...) -> None: ...

class ListDatasheetsResponse(_message.Message):
    __slots__ = ("datasheets",)
    DATASHEETS_FIELD_NUMBER: _ClassVar[int]
    datasheets: _containers.RepeatedCompositeFieldContainer[Datasheet]
    def __init__(self, datasheets: _Optional[_Iterable[_Union[Datasheet, _Mapping]]] = ...) -> None: ...

class GetDatasheetRequest(_message.Message):
    __slots__ = ("pdf",)
    PDF_FIELD_NUMBER: _ClassVar[int]
    pdf: str
    def __init__(self, pdf: _Optional[str] = ...) -> None: ...
