// @generated
impl serde::Serialize for FieldOptions {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.nullable {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protokit.core.v1.FieldOptions", len)?;
        if self.nullable {
            struct_ser.serialize_field("nullable", &self.nullable)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for FieldOptions {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "nullable",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Nullable,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "nullable" => Ok(GeneratedField::Nullable),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = FieldOptions;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protokit.core.v1.FieldOptions")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<FieldOptions, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut nullable__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Nullable => {
                            if nullable__.is_some() {
                                return Err(serde::de::Error::duplicate_field("nullable"));
                            }
                            nullable__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(FieldOptions {
                    nullable: nullable__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protokit.core.v1.FieldOptions", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for FileOptions {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.value_default {
            len += 1;
        }
        if !self.snake_words.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protokit.core.v1.FileOptions", len)?;
        if self.value_default {
            struct_ser.serialize_field("valueDefault", &self.value_default)?;
        }
        if !self.snake_words.is_empty() {
            struct_ser.serialize_field("snakeWords", &self.snake_words)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for FileOptions {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "value_default",
            "valueDefault",
            "snake_words",
            "snakeWords",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            ValueDefault,
            SnakeWords,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "valueDefault" | "value_default" => Ok(GeneratedField::ValueDefault),
                            "snakeWords" | "snake_words" => Ok(GeneratedField::SnakeWords),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = FileOptions;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protokit.core.v1.FileOptions")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<FileOptions, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut value_default__ = None;
                let mut snake_words__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::ValueDefault => {
                            if value_default__.is_some() {
                                return Err(serde::de::Error::duplicate_field("valueDefault"));
                            }
                            value_default__ = Some(map_.next_value()?);
                        }
                        GeneratedField::SnakeWords => {
                            if snake_words__.is_some() {
                                return Err(serde::de::Error::duplicate_field("snakeWords"));
                            }
                            snake_words__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(FileOptions {
                    value_default: value_default__.unwrap_or_default(),
                    snake_words: snake_words__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protokit.core.v1.FileOptions", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for MessageOptions {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.value.is_some() {
            len += 1;
        }
        if self.keep_unknown {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protokit.core.v1.MessageOptions", len)?;
        if let Some(v) = self.value.as_ref() {
            struct_ser.serialize_field("value", v)?;
        }
        if self.keep_unknown {
            struct_ser.serialize_field("keepUnknown", &self.keep_unknown)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for MessageOptions {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "value",
            "keep_unknown",
            "keepUnknown",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Value,
            KeepUnknown,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "value" => Ok(GeneratedField::Value),
                            "keepUnknown" | "keep_unknown" => Ok(GeneratedField::KeepUnknown),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = MessageOptions;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protokit.core.v1.MessageOptions")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<MessageOptions, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut value__ = None;
                let mut keep_unknown__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Value => {
                            if value__.is_some() {
                                return Err(serde::de::Error::duplicate_field("value"));
                            }
                            value__ = map_.next_value()?;
                        }
                        GeneratedField::KeepUnknown => {
                            if keep_unknown__.is_some() {
                                return Err(serde::de::Error::duplicate_field("keepUnknown"));
                            }
                            keep_unknown__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(MessageOptions {
                    value: value__,
                    keep_unknown: keep_unknown__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protokit.core.v1.MessageOptions", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for OneofOptions {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.flat {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("protokit.core.v1.OneofOptions", len)?;
        if self.flat {
            struct_ser.serialize_field("flat", &self.flat)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for OneofOptions {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "flat",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Flat,
        }
        impl<'de> serde::Deserialize<'de> for GeneratedField {
            fn deserialize<D>(deserializer: D) -> std::result::Result<GeneratedField, D::Error>
            where
                D: serde::Deserializer<'de>,
            {
                struct GeneratedVisitor;

                impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
                    type Value = GeneratedField;

                    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                        write!(formatter, "expected one of: {:?}", &FIELDS)
                    }

                    #[allow(unused_variables)]
                    fn visit_str<E>(self, value: &str) -> std::result::Result<GeneratedField, E>
                    where
                        E: serde::de::Error,
                    {
                        match value {
                            "flat" => Ok(GeneratedField::Flat),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = OneofOptions;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct protokit.core.v1.OneofOptions")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<OneofOptions, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut flat__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Flat => {
                            if flat__.is_some() {
                                return Err(serde::de::Error::duplicate_field("flat"));
                            }
                            flat__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(OneofOptions {
                    flat: flat__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("protokit.core.v1.OneofOptions", FIELDS, GeneratedVisitor)
    }
}
