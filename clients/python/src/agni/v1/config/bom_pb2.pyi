from google.protobuf import descriptor as _descriptor
from google.protobuf import message as _message
from typing import ClassVar as _ClassVar, Optional as _Optional

DESCRIPTOR: _descriptor.FileDescriptor

class BomMapping(_message.Message):
    __slots__ = ("ref_des_column", "mpn_column", "manufacturer_column", "quantity_column", "ref_des_separators", "expand_ranges", "part_number_column")
    REF_DES_COLUMN_FIELD_NUMBER: _ClassVar[int]
    MPN_COLUMN_FIELD_NUMBER: _ClassVar[int]
    MANUFACTURER_COLUMN_FIELD_NUMBER: _ClassVar[int]
    QUANTITY_COLUMN_FIELD_NUMBER: _ClassVar[int]
    REF_DES_SEPARATORS_FIELD_NUMBER: _ClassVar[int]
    EXPAND_RANGES_FIELD_NUMBER: _ClassVar[int]
    PART_NUMBER_COLUMN_FIELD_NUMBER: _ClassVar[int]
    ref_des_column: str
    mpn_column: str
    manufacturer_column: str
    quantity_column: str
    ref_des_separators: str
    expand_ranges: bool
    part_number_column: str
    def __init__(self, ref_des_column: _Optional[str] = ..., mpn_column: _Optional[str] = ..., manufacturer_column: _Optional[str] = ..., quantity_column: _Optional[str] = ..., ref_des_separators: _Optional[str] = ..., expand_ranges: _Optional[bool] = ..., part_number_column: _Optional[str] = ...) -> None: ...
