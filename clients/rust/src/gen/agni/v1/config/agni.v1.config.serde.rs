// @generated
impl serde::Serialize for Assert {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.name.is_empty() {
            len += 1;
        }
        if !self.template.is_empty() {
            len += 1;
        }
        if self.params.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.Assert", len)?;
        if !self.name.is_empty() {
            struct_ser.serialize_field("name", &self.name)?;
        }
        if !self.template.is_empty() {
            struct_ser.serialize_field("template", &self.template)?;
        }
        if let Some(v) = self.params.as_ref() {
            struct_ser.serialize_field("params", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Assert {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "name",
            "template",
            "params",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Name,
            Template,
            Params,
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
                            "name" => Ok(GeneratedField::Name),
                            "template" => Ok(GeneratedField::Template),
                            "params" => Ok(GeneratedField::Params),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Assert;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.Assert")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Assert, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut name__ = None;
                let mut template__ = None;
                let mut params__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Name => {
                            if name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("name"));
                            }
                            name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Template => {
                            if template__.is_some() {
                                return Err(serde::de::Error::duplicate_field("template"));
                            }
                            template__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Params => {
                            if params__.is_some() {
                                return Err(serde::de::Error::duplicate_field("params"));
                            }
                            params__ = map_.next_value()?;
                        }
                    }
                }
                Ok(Assert {
                    name: name__.unwrap_or_default(),
                    template: template__.unwrap_or_default(),
                    params: params__,
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.Assert", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for AssertParams {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.kind.is_empty() {
            len += 1;
        }
        if !self.roles.is_empty() {
            len += 1;
        }
        if !self.host.is_empty() {
            len += 1;
        }
        if !self.high.is_empty() {
            len += 1;
        }
        if !self.low.is_empty() {
            len += 1;
        }
        if !self.clamp.is_empty() {
            len += 1;
        }
        if !self.to.is_empty() {
            len += 1;
        }
        if self.count != 0 {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.AssertParams", len)?;
        if !self.kind.is_empty() {
            struct_ser.serialize_field("kind", &self.kind)?;
        }
        if !self.roles.is_empty() {
            struct_ser.serialize_field("roles", &self.roles)?;
        }
        if !self.host.is_empty() {
            struct_ser.serialize_field("host", &self.host)?;
        }
        if !self.high.is_empty() {
            struct_ser.serialize_field("high", &self.high)?;
        }
        if !self.low.is_empty() {
            struct_ser.serialize_field("low", &self.low)?;
        }
        if !self.clamp.is_empty() {
            struct_ser.serialize_field("clamp", &self.clamp)?;
        }
        if !self.to.is_empty() {
            struct_ser.serialize_field("to", &self.to)?;
        }
        if self.count != 0 {
            struct_ser.serialize_field("count", &self.count)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for AssertParams {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "kind",
            "roles",
            "host",
            "high",
            "low",
            "clamp",
            "to",
            "count",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Kind,
            Roles,
            Host,
            High,
            Low,
            Clamp,
            To,
            Count,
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
                            "kind" => Ok(GeneratedField::Kind),
                            "roles" => Ok(GeneratedField::Roles),
                            "host" => Ok(GeneratedField::Host),
                            "high" => Ok(GeneratedField::High),
                            "low" => Ok(GeneratedField::Low),
                            "clamp" => Ok(GeneratedField::Clamp),
                            "to" => Ok(GeneratedField::To),
                            "count" => Ok(GeneratedField::Count),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = AssertParams;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.AssertParams")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<AssertParams, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut kind__ = None;
                let mut roles__ = None;
                let mut host__ = None;
                let mut high__ = None;
                let mut low__ = None;
                let mut clamp__ = None;
                let mut to__ = None;
                let mut count__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Kind => {
                            if kind__.is_some() {
                                return Err(serde::de::Error::duplicate_field("kind"));
                            }
                            kind__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Roles => {
                            if roles__.is_some() {
                                return Err(serde::de::Error::duplicate_field("roles"));
                            }
                            roles__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Host => {
                            if host__.is_some() {
                                return Err(serde::de::Error::duplicate_field("host"));
                            }
                            host__ = Some(map_.next_value()?);
                        }
                        GeneratedField::High => {
                            if high__.is_some() {
                                return Err(serde::de::Error::duplicate_field("high"));
                            }
                            high__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Low => {
                            if low__.is_some() {
                                return Err(serde::de::Error::duplicate_field("low"));
                            }
                            low__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Clamp => {
                            if clamp__.is_some() {
                                return Err(serde::de::Error::duplicate_field("clamp"));
                            }
                            clamp__ = Some(map_.next_value()?);
                        }
                        GeneratedField::To => {
                            if to__.is_some() {
                                return Err(serde::de::Error::duplicate_field("to"));
                            }
                            to__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Count => {
                            if count__.is_some() {
                                return Err(serde::de::Error::duplicate_field("count"));
                            }
                            count__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                    }
                }
                Ok(AssertParams {
                    kind: kind__.unwrap_or_default(),
                    roles: roles__.unwrap_or_default(),
                    host: host__.unwrap_or_default(),
                    high: high__.unwrap_or_default(),
                    low: low__.unwrap_or_default(),
                    clamp: clamp__.unwrap_or_default(),
                    to: to__.unwrap_or_default(),
                    count: count__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.AssertParams", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for Assignment {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.name.is_empty() {
            len += 1;
        }
        if !self.applies_to.is_empty() {
            len += 1;
        }
        if !self.r#match.is_empty() {
            len += 1;
        }
        if !self.exclude.is_empty() {
            len += 1;
        }
        if !self.name_is.is_empty() {
            len += 1;
        }
        if !self.sets.is_empty() {
            len += 1;
        }
        if !self.overrides.is_empty() {
            len += 1;
        }
        if self.tokens {
            len += 1;
        }
        if self.pin.is_some() {
            len += 1;
        }
        if !self.yields_to.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.Assignment", len)?;
        if !self.name.is_empty() {
            struct_ser.serialize_field("name", &self.name)?;
        }
        if !self.applies_to.is_empty() {
            struct_ser.serialize_field("appliesTo", &self.applies_to)?;
        }
        if !self.r#match.is_empty() {
            struct_ser.serialize_field("match", &self.r#match)?;
        }
        if !self.exclude.is_empty() {
            struct_ser.serialize_field("exclude", &self.exclude)?;
        }
        if !self.name_is.is_empty() {
            struct_ser.serialize_field("nameIs", &self.name_is)?;
        }
        if !self.sets.is_empty() {
            struct_ser.serialize_field("sets", &self.sets)?;
        }
        if !self.overrides.is_empty() {
            struct_ser.serialize_field("overrides", &self.overrides)?;
        }
        if self.tokens {
            struct_ser.serialize_field("tokens", &self.tokens)?;
        }
        if let Some(v) = self.pin.as_ref() {
            struct_ser.serialize_field("pin", v)?;
        }
        if !self.yields_to.is_empty() {
            struct_ser.serialize_field("yieldsTo", &self.yields_to)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for Assignment {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "name",
            "applies_to",
            "appliesTo",
            "match",
            "exclude",
            "name_is",
            "nameIs",
            "sets",
            "overrides",
            "tokens",
            "pin",
            "yields_to",
            "yieldsTo",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Name,
            AppliesTo,
            Match,
            Exclude,
            NameIs,
            Sets,
            Overrides,
            Tokens,
            Pin,
            YieldsTo,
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
                            "name" => Ok(GeneratedField::Name),
                            "appliesTo" | "applies_to" => Ok(GeneratedField::AppliesTo),
                            "match" => Ok(GeneratedField::Match),
                            "exclude" => Ok(GeneratedField::Exclude),
                            "nameIs" | "name_is" => Ok(GeneratedField::NameIs),
                            "sets" => Ok(GeneratedField::Sets),
                            "overrides" => Ok(GeneratedField::Overrides),
                            "tokens" => Ok(GeneratedField::Tokens),
                            "pin" => Ok(GeneratedField::Pin),
                            "yieldsTo" | "yields_to" => Ok(GeneratedField::YieldsTo),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = Assignment;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.Assignment")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<Assignment, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut name__ = None;
                let mut applies_to__ = None;
                let mut r#match__ = None;
                let mut exclude__ = None;
                let mut name_is__ = None;
                let mut sets__ = None;
                let mut overrides__ = None;
                let mut tokens__ = None;
                let mut pin__ = None;
                let mut yields_to__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Name => {
                            if name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("name"));
                            }
                            name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::AppliesTo => {
                            if applies_to__.is_some() {
                                return Err(serde::de::Error::duplicate_field("appliesTo"));
                            }
                            applies_to__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Match => {
                            if r#match__.is_some() {
                                return Err(serde::de::Error::duplicate_field("match"));
                            }
                            r#match__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Exclude => {
                            if exclude__.is_some() {
                                return Err(serde::de::Error::duplicate_field("exclude"));
                            }
                            exclude__ = Some(map_.next_value()?);
                        }
                        GeneratedField::NameIs => {
                            if name_is__.is_some() {
                                return Err(serde::de::Error::duplicate_field("nameIs"));
                            }
                            name_is__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Sets => {
                            if sets__.is_some() {
                                return Err(serde::de::Error::duplicate_field("sets"));
                            }
                            sets__ = Some(
                                map_.next_value::<std::collections::HashMap<_, _>>()?
                            );
                        }
                        GeneratedField::Overrides => {
                            if overrides__.is_some() {
                                return Err(serde::de::Error::duplicate_field("overrides"));
                            }
                            overrides__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Tokens => {
                            if tokens__.is_some() {
                                return Err(serde::de::Error::duplicate_field("tokens"));
                            }
                            tokens__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Pin => {
                            if pin__.is_some() {
                                return Err(serde::de::Error::duplicate_field("pin"));
                            }
                            pin__ = map_.next_value()?;
                        }
                        GeneratedField::YieldsTo => {
                            if yields_to__.is_some() {
                                return Err(serde::de::Error::duplicate_field("yieldsTo"));
                            }
                            yields_to__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(Assignment {
                    name: name__.unwrap_or_default(),
                    applies_to: applies_to__.unwrap_or_default(),
                    r#match: r#match__.unwrap_or_default(),
                    exclude: exclude__.unwrap_or_default(),
                    name_is: name_is__.unwrap_or_default(),
                    sets: sets__.unwrap_or_default(),
                    overrides: overrides__.unwrap_or_default(),
                    tokens: tokens__.unwrap_or_default(),
                    pin: pin__,
                    yields_to: yields_to__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.Assignment", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for AttributeKeys {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.keys.is_empty() {
            len += 1;
        }
        if self.replace {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.AttributeKeys", len)?;
        if !self.keys.is_empty() {
            struct_ser.serialize_field("keys", &self.keys)?;
        }
        if self.replace {
            struct_ser.serialize_field("replace", &self.replace)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for AttributeKeys {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "keys",
            "replace",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Keys,
            Replace,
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
                            "keys" => Ok(GeneratedField::Keys),
                            "replace" => Ok(GeneratedField::Replace),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = AttributeKeys;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.AttributeKeys")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<AttributeKeys, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut keys__ = None;
                let mut replace__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Keys => {
                            if keys__.is_some() {
                                return Err(serde::de::Error::duplicate_field("keys"));
                            }
                            keys__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Replace => {
                            if replace__.is_some() {
                                return Err(serde::de::Error::duplicate_field("replace"));
                            }
                            replace__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(AttributeKeys {
                    keys: keys__.unwrap_or_default(),
                    replace: replace__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.AttributeKeys", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for AttributeVocab {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.mpn.is_some() {
            len += 1;
        }
        if self.value.is_some() {
            len += 1;
        }
        if self.dnp.is_some() {
            len += 1;
        }
        if self.dnp_values.is_some() {
            len += 1;
        }
        if self.manufacturer.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.AttributeVocab", len)?;
        if let Some(v) = self.mpn.as_ref() {
            struct_ser.serialize_field("mpn", v)?;
        }
        if let Some(v) = self.value.as_ref() {
            struct_ser.serialize_field("value", v)?;
        }
        if let Some(v) = self.dnp.as_ref() {
            struct_ser.serialize_field("dnp", v)?;
        }
        if let Some(v) = self.dnp_values.as_ref() {
            struct_ser.serialize_field("dnpValues", v)?;
        }
        if let Some(v) = self.manufacturer.as_ref() {
            struct_ser.serialize_field("manufacturer", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for AttributeVocab {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "mpn",
            "value",
            "dnp",
            "dnp_values",
            "dnpValues",
            "manufacturer",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Mpn,
            Value,
            Dnp,
            DnpValues,
            Manufacturer,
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
                            "mpn" => Ok(GeneratedField::Mpn),
                            "value" => Ok(GeneratedField::Value),
                            "dnp" => Ok(GeneratedField::Dnp),
                            "dnpValues" | "dnp_values" => Ok(GeneratedField::DnpValues),
                            "manufacturer" => Ok(GeneratedField::Manufacturer),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = AttributeVocab;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.AttributeVocab")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<AttributeVocab, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut mpn__ = None;
                let mut value__ = None;
                let mut dnp__ = None;
                let mut dnp_values__ = None;
                let mut manufacturer__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Mpn => {
                            if mpn__.is_some() {
                                return Err(serde::de::Error::duplicate_field("mpn"));
                            }
                            mpn__ = map_.next_value()?;
                        }
                        GeneratedField::Value => {
                            if value__.is_some() {
                                return Err(serde::de::Error::duplicate_field("value"));
                            }
                            value__ = map_.next_value()?;
                        }
                        GeneratedField::Dnp => {
                            if dnp__.is_some() {
                                return Err(serde::de::Error::duplicate_field("dnp"));
                            }
                            dnp__ = map_.next_value()?;
                        }
                        GeneratedField::DnpValues => {
                            if dnp_values__.is_some() {
                                return Err(serde::de::Error::duplicate_field("dnpValues"));
                            }
                            dnp_values__ = map_.next_value()?;
                        }
                        GeneratedField::Manufacturer => {
                            if manufacturer__.is_some() {
                                return Err(serde::de::Error::duplicate_field("manufacturer"));
                            }
                            manufacturer__ = map_.next_value()?;
                        }
                    }
                }
                Ok(AttributeVocab {
                    mpn: mpn__,
                    value: value__,
                    dnp: dnp__,
                    dnp_values: dnp_values__,
                    manufacturer: manufacturer__,
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.AttributeVocab", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for BomMapping {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.ref_des_column.is_empty() {
            len += 1;
        }
        if !self.mpn_column.is_empty() {
            len += 1;
        }
        if !self.manufacturer_column.is_empty() {
            len += 1;
        }
        if !self.quantity_column.is_empty() {
            len += 1;
        }
        if !self.ref_des_separators.is_empty() {
            len += 1;
        }
        if self.expand_ranges {
            len += 1;
        }
        if !self.part_number_column.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.BomMapping", len)?;
        if !self.ref_des_column.is_empty() {
            struct_ser.serialize_field("refDesColumn", &self.ref_des_column)?;
        }
        if !self.mpn_column.is_empty() {
            struct_ser.serialize_field("mpnColumn", &self.mpn_column)?;
        }
        if !self.manufacturer_column.is_empty() {
            struct_ser.serialize_field("manufacturerColumn", &self.manufacturer_column)?;
        }
        if !self.quantity_column.is_empty() {
            struct_ser.serialize_field("quantityColumn", &self.quantity_column)?;
        }
        if !self.ref_des_separators.is_empty() {
            struct_ser.serialize_field("refDesSeparators", &self.ref_des_separators)?;
        }
        if self.expand_ranges {
            struct_ser.serialize_field("expandRanges", &self.expand_ranges)?;
        }
        if !self.part_number_column.is_empty() {
            struct_ser.serialize_field("partNumberColumn", &self.part_number_column)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for BomMapping {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "ref_des_column",
            "refDesColumn",
            "mpn_column",
            "mpnColumn",
            "manufacturer_column",
            "manufacturerColumn",
            "quantity_column",
            "quantityColumn",
            "ref_des_separators",
            "refDesSeparators",
            "expand_ranges",
            "expandRanges",
            "part_number_column",
            "partNumberColumn",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            RefDesColumn,
            MpnColumn,
            ManufacturerColumn,
            QuantityColumn,
            RefDesSeparators,
            ExpandRanges,
            PartNumberColumn,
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
                            "refDesColumn" | "ref_des_column" => Ok(GeneratedField::RefDesColumn),
                            "mpnColumn" | "mpn_column" => Ok(GeneratedField::MpnColumn),
                            "manufacturerColumn" | "manufacturer_column" => Ok(GeneratedField::ManufacturerColumn),
                            "quantityColumn" | "quantity_column" => Ok(GeneratedField::QuantityColumn),
                            "refDesSeparators" | "ref_des_separators" => Ok(GeneratedField::RefDesSeparators),
                            "expandRanges" | "expand_ranges" => Ok(GeneratedField::ExpandRanges),
                            "partNumberColumn" | "part_number_column" => Ok(GeneratedField::PartNumberColumn),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = BomMapping;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.BomMapping")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<BomMapping, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut ref_des_column__ = None;
                let mut mpn_column__ = None;
                let mut manufacturer_column__ = None;
                let mut quantity_column__ = None;
                let mut ref_des_separators__ = None;
                let mut expand_ranges__ = None;
                let mut part_number_column__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::RefDesColumn => {
                            if ref_des_column__.is_some() {
                                return Err(serde::de::Error::duplicate_field("refDesColumn"));
                            }
                            ref_des_column__ = Some(map_.next_value()?);
                        }
                        GeneratedField::MpnColumn => {
                            if mpn_column__.is_some() {
                                return Err(serde::de::Error::duplicate_field("mpnColumn"));
                            }
                            mpn_column__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ManufacturerColumn => {
                            if manufacturer_column__.is_some() {
                                return Err(serde::de::Error::duplicate_field("manufacturerColumn"));
                            }
                            manufacturer_column__ = Some(map_.next_value()?);
                        }
                        GeneratedField::QuantityColumn => {
                            if quantity_column__.is_some() {
                                return Err(serde::de::Error::duplicate_field("quantityColumn"));
                            }
                            quantity_column__ = Some(map_.next_value()?);
                        }
                        GeneratedField::RefDesSeparators => {
                            if ref_des_separators__.is_some() {
                                return Err(serde::de::Error::duplicate_field("refDesSeparators"));
                            }
                            ref_des_separators__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ExpandRanges => {
                            if expand_ranges__.is_some() {
                                return Err(serde::de::Error::duplicate_field("expandRanges"));
                            }
                            expand_ranges__ = Some(map_.next_value()?);
                        }
                        GeneratedField::PartNumberColumn => {
                            if part_number_column__.is_some() {
                                return Err(serde::de::Error::duplicate_field("partNumberColumn"));
                            }
                            part_number_column__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(BomMapping {
                    ref_des_column: ref_des_column__.unwrap_or_default(),
                    mpn_column: mpn_column__.unwrap_or_default(),
                    manufacturer_column: manufacturer_column__.unwrap_or_default(),
                    quantity_column: quantity_column__.unwrap_or_default(),
                    ref_des_separators: ref_des_separators__.unwrap_or_default(),
                    expand_ranges: expand_ranges__.unwrap_or_default(),
                    part_number_column: part_number_column__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.BomMapping", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ClassVocab {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.patterns.is_empty() {
            len += 1;
        }
        if self.replace {
            len += 1;
        }
        if !self.prefixes.is_empty() {
            len += 1;
        }
        if !self.families.is_empty() {
            len += 1;
        }
        if !self.exclude_prefixes.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.ClassVocab", len)?;
        if !self.patterns.is_empty() {
            struct_ser.serialize_field("patterns", &self.patterns)?;
        }
        if self.replace {
            struct_ser.serialize_field("replace", &self.replace)?;
        }
        if !self.prefixes.is_empty() {
            struct_ser.serialize_field("prefixes", &self.prefixes)?;
        }
        if !self.families.is_empty() {
            struct_ser.serialize_field("families", &self.families)?;
        }
        if !self.exclude_prefixes.is_empty() {
            struct_ser.serialize_field("excludePrefixes", &self.exclude_prefixes)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ClassVocab {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "patterns",
            "replace",
            "prefixes",
            "families",
            "exclude_prefixes",
            "excludePrefixes",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Patterns,
            Replace,
            Prefixes,
            Families,
            ExcludePrefixes,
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
                            "patterns" => Ok(GeneratedField::Patterns),
                            "replace" => Ok(GeneratedField::Replace),
                            "prefixes" => Ok(GeneratedField::Prefixes),
                            "families" => Ok(GeneratedField::Families),
                            "excludePrefixes" | "exclude_prefixes" => Ok(GeneratedField::ExcludePrefixes),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ClassVocab;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.ClassVocab")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ClassVocab, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut patterns__ = None;
                let mut replace__ = None;
                let mut prefixes__ = None;
                let mut families__ = None;
                let mut exclude_prefixes__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Patterns => {
                            if patterns__.is_some() {
                                return Err(serde::de::Error::duplicate_field("patterns"));
                            }
                            patterns__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Replace => {
                            if replace__.is_some() {
                                return Err(serde::de::Error::duplicate_field("replace"));
                            }
                            replace__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Prefixes => {
                            if prefixes__.is_some() {
                                return Err(serde::de::Error::duplicate_field("prefixes"));
                            }
                            prefixes__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Families => {
                            if families__.is_some() {
                                return Err(serde::de::Error::duplicate_field("families"));
                            }
                            families__ = Some(map_.next_value()?);
                        }
                        GeneratedField::ExcludePrefixes => {
                            if exclude_prefixes__.is_some() {
                                return Err(serde::de::Error::duplicate_field("excludePrefixes"));
                            }
                            exclude_prefixes__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ClassVocab {
                    patterns: patterns__.unwrap_or_default(),
                    replace: replace__.unwrap_or_default(),
                    prefixes: prefixes__.unwrap_or_default(),
                    families: families__.unwrap_or_default(),
                    exclude_prefixes: exclude_prefixes__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.ClassVocab", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for ComponentIntent {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.exposure.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.ComponentIntent", len)?;
        if !self.exposure.is_empty() {
            struct_ser.serialize_field("exposure", &self.exposure)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for ComponentIntent {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "exposure",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Exposure,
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
                            "exposure" => Ok(GeneratedField::Exposure),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = ComponentIntent;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.ComponentIntent")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<ComponentIntent, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut exposure__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Exposure => {
                            if exposure__.is_some() {
                                return Err(serde::de::Error::duplicate_field("exposure"));
                            }
                            exposure__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(ComponentIntent {
                    exposure: exposure__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.ComponentIntent", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for DesignIntent {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.modules.is_empty() {
            len += 1;
        }
        if !self.nets.is_empty() {
            len += 1;
        }
        if !self.sequences.is_empty() {
            len += 1;
        }
        if !self.strap_groups.is_empty() {
            len += 1;
        }
        if !self.io_map.is_empty() {
            len += 1;
        }
        if self.margin_factor != 0. {
            len += 1;
        }
        if !self.components.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.DesignIntent", len)?;
        if !self.modules.is_empty() {
            struct_ser.serialize_field("modules", &self.modules)?;
        }
        if !self.nets.is_empty() {
            struct_ser.serialize_field("nets", &self.nets)?;
        }
        if !self.sequences.is_empty() {
            struct_ser.serialize_field("sequences", &self.sequences)?;
        }
        if !self.strap_groups.is_empty() {
            struct_ser.serialize_field("strapGroups", &self.strap_groups)?;
        }
        if !self.io_map.is_empty() {
            struct_ser.serialize_field("ioMap", &self.io_map)?;
        }
        if self.margin_factor != 0. {
            struct_ser.serialize_field("marginFactor", &self.margin_factor)?;
        }
        if !self.components.is_empty() {
            struct_ser.serialize_field("components", &self.components)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for DesignIntent {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "modules",
            "nets",
            "sequences",
            "strap_groups",
            "strapGroups",
            "io_map",
            "ioMap",
            "margin_factor",
            "marginFactor",
            "components",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Modules,
            Nets,
            Sequences,
            StrapGroups,
            IoMap,
            MarginFactor,
            Components,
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
                            "modules" => Ok(GeneratedField::Modules),
                            "nets" => Ok(GeneratedField::Nets),
                            "sequences" => Ok(GeneratedField::Sequences),
                            "strapGroups" | "strap_groups" => Ok(GeneratedField::StrapGroups),
                            "ioMap" | "io_map" => Ok(GeneratedField::IoMap),
                            "marginFactor" | "margin_factor" => Ok(GeneratedField::MarginFactor),
                            "components" => Ok(GeneratedField::Components),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = DesignIntent;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.DesignIntent")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<DesignIntent, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut modules__ = None;
                let mut nets__ = None;
                let mut sequences__ = None;
                let mut strap_groups__ = None;
                let mut io_map__ = None;
                let mut margin_factor__ = None;
                let mut components__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Modules => {
                            if modules__.is_some() {
                                return Err(serde::de::Error::duplicate_field("modules"));
                            }
                            modules__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Nets => {
                            if nets__.is_some() {
                                return Err(serde::de::Error::duplicate_field("nets"));
                            }
                            nets__ = Some(
                                map_.next_value::<std::collections::HashMap<_, _>>()?
                            );
                        }
                        GeneratedField::Sequences => {
                            if sequences__.is_some() {
                                return Err(serde::de::Error::duplicate_field("sequences"));
                            }
                            sequences__ = Some(map_.next_value()?);
                        }
                        GeneratedField::StrapGroups => {
                            if strap_groups__.is_some() {
                                return Err(serde::de::Error::duplicate_field("strapGroups"));
                            }
                            strap_groups__ = Some(map_.next_value()?);
                        }
                        GeneratedField::IoMap => {
                            if io_map__.is_some() {
                                return Err(serde::de::Error::duplicate_field("ioMap"));
                            }
                            io_map__ = Some(map_.next_value()?);
                        }
                        GeneratedField::MarginFactor => {
                            if margin_factor__.is_some() {
                                return Err(serde::de::Error::duplicate_field("marginFactor"));
                            }
                            margin_factor__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Components => {
                            if components__.is_some() {
                                return Err(serde::de::Error::duplicate_field("components"));
                            }
                            components__ = Some(
                                map_.next_value::<std::collections::HashMap<_, _>>()?
                            );
                        }
                    }
                }
                Ok(DesignIntent {
                    modules: modules__.unwrap_or_default(),
                    nets: nets__.unwrap_or_default(),
                    sequences: sequences__.unwrap_or_default(),
                    strap_groups: strap_groups__.unwrap_or_default(),
                    io_map: io_map__.unwrap_or_default(),
                    margin_factor: margin_factor__.unwrap_or_default(),
                    components: components__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.DesignIntent", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for DiffPairVocab {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.pairs.is_empty() {
            len += 1;
        }
        if self.replace {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.DiffPairVocab", len)?;
        if !self.pairs.is_empty() {
            struct_ser.serialize_field("pairs", &self.pairs)?;
        }
        if self.replace {
            struct_ser.serialize_field("replace", &self.replace)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for DiffPairVocab {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "pairs",
            "replace",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Pairs,
            Replace,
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
                            "pairs" => Ok(GeneratedField::Pairs),
                            "replace" => Ok(GeneratedField::Replace),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = DiffPairVocab;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.DiffPairVocab")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<DiffPairVocab, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut pairs__ = None;
                let mut replace__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Pairs => {
                            if pairs__.is_some() {
                                return Err(serde::de::Error::duplicate_field("pairs"));
                            }
                            pairs__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Replace => {
                            if replace__.is_some() {
                                return Err(serde::de::Error::duplicate_field("replace"));
                            }
                            replace__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(DiffPairVocab {
                    pairs: pairs__.unwrap_or_default(),
                    replace: replace__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.DiffPairVocab", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for DiffSuffix {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.positive.is_empty() {
            len += 1;
        }
        if !self.negative.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.DiffSuffix", len)?;
        if !self.positive.is_empty() {
            struct_ser.serialize_field("positive", &self.positive)?;
        }
        if !self.negative.is_empty() {
            struct_ser.serialize_field("negative", &self.negative)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for DiffSuffix {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "positive",
            "negative",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Positive,
            Negative,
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
                            "positive" => Ok(GeneratedField::Positive),
                            "negative" => Ok(GeneratedField::Negative),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = DiffSuffix;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.DiffSuffix")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<DiffSuffix, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut positive__ = None;
                let mut negative__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Positive => {
                            if positive__.is_some() {
                                return Err(serde::de::Error::duplicate_field("positive"));
                            }
                            positive__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Negative => {
                            if negative__.is_some() {
                                return Err(serde::de::Error::duplicate_field("negative"));
                            }
                            negative__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(DiffSuffix {
                    positive: positive__.unwrap_or_default(),
                    negative: negative__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.DiffSuffix", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for EdgeClass {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.part.is_some() {
            len += 1;
        }
        if self.through_rails {
            len += 1;
        }
        if self.paired_pins {
            len += 1;
        }
        if !self.stop_at.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.EdgeClass", len)?;
        if let Some(v) = self.part.as_ref() {
            struct_ser.serialize_field("part", v)?;
        }
        if self.through_rails {
            struct_ser.serialize_field("throughRails", &self.through_rails)?;
        }
        if self.paired_pins {
            struct_ser.serialize_field("pairedPins", &self.paired_pins)?;
        }
        if !self.stop_at.is_empty() {
            struct_ser.serialize_field("stopAt", &self.stop_at)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for EdgeClass {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "part",
            "through_rails",
            "throughRails",
            "paired_pins",
            "pairedPins",
            "stop_at",
            "stopAt",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Part,
            ThroughRails,
            PairedPins,
            StopAt,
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
                            "part" => Ok(GeneratedField::Part),
                            "throughRails" | "through_rails" => Ok(GeneratedField::ThroughRails),
                            "pairedPins" | "paired_pins" => Ok(GeneratedField::PairedPins),
                            "stopAt" | "stop_at" => Ok(GeneratedField::StopAt),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = EdgeClass;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.EdgeClass")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<EdgeClass, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut part__ = None;
                let mut through_rails__ = None;
                let mut paired_pins__ = None;
                let mut stop_at__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Part => {
                            if part__.is_some() {
                                return Err(serde::de::Error::duplicate_field("part"));
                            }
                            part__ = map_.next_value()?;
                        }
                        GeneratedField::ThroughRails => {
                            if through_rails__.is_some() {
                                return Err(serde::de::Error::duplicate_field("throughRails"));
                            }
                            through_rails__ = Some(map_.next_value()?);
                        }
                        GeneratedField::PairedPins => {
                            if paired_pins__.is_some() {
                                return Err(serde::de::Error::duplicate_field("pairedPins"));
                            }
                            paired_pins__ = Some(map_.next_value()?);
                        }
                        GeneratedField::StopAt => {
                            if stop_at__.is_some() {
                                return Err(serde::de::Error::duplicate_field("stopAt"));
                            }
                            stop_at__ = Some(
                                map_.next_value::<std::collections::HashMap<_, _>>()?
                            );
                        }
                    }
                }
                Ok(EdgeClass {
                    part: part__,
                    through_rails: through_rails__.unwrap_or_default(),
                    paired_pins: paired_pins__.unwrap_or_default(),
                    stop_at: stop_at__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.EdgeClass", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for GroupKind {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.key.is_empty() {
            len += 1;
        }
        if !self.role.is_empty() {
            len += 1;
        }
        if !self.roles.is_empty() {
            len += 1;
        }
        if self.links.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.GroupKind", len)?;
        if !self.key.is_empty() {
            struct_ser.serialize_field("key", &self.key)?;
        }
        if !self.role.is_empty() {
            struct_ser.serialize_field("role", &self.role)?;
        }
        if !self.roles.is_empty() {
            struct_ser.serialize_field("roles", &self.roles)?;
        }
        if let Some(v) = self.links.as_ref() {
            struct_ser.serialize_field("links", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for GroupKind {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "key",
            "role",
            "roles",
            "links",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Key,
            Role,
            Roles,
            Links,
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
                            "key" => Ok(GeneratedField::Key),
                            "role" => Ok(GeneratedField::Role),
                            "roles" => Ok(GeneratedField::Roles),
                            "links" => Ok(GeneratedField::Links),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = GroupKind;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.GroupKind")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<GroupKind, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut key__ = None;
                let mut role__ = None;
                let mut roles__ = None;
                let mut links__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Key => {
                            if key__.is_some() {
                                return Err(serde::de::Error::duplicate_field("key"));
                            }
                            key__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Role => {
                            if role__.is_some() {
                                return Err(serde::de::Error::duplicate_field("role"));
                            }
                            role__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Roles => {
                            if roles__.is_some() {
                                return Err(serde::de::Error::duplicate_field("roles"));
                            }
                            roles__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Links => {
                            if links__.is_some() {
                                return Err(serde::de::Error::duplicate_field("links"));
                            }
                            links__ = map_.next_value()?;
                        }
                    }
                }
                Ok(GroupKind {
                    key: key__.unwrap_or_default(),
                    role: role__.unwrap_or_default(),
                    roles: roles__.unwrap_or_default(),
                    links: links__,
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.GroupKind", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for GroupLink {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.attaches.is_empty() {
            len += 1;
        }
        if !self.through.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.GroupLink", len)?;
        if !self.attaches.is_empty() {
            struct_ser.serialize_field("attaches", &self.attaches)?;
        }
        if !self.through.is_empty() {
            struct_ser.serialize_field("through", &self.through)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for GroupLink {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "attaches",
            "through",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Attaches,
            Through,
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
                            "attaches" => Ok(GeneratedField::Attaches),
                            "through" => Ok(GeneratedField::Through),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = GroupLink;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.GroupLink")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<GroupLink, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut attaches__ = None;
                let mut through__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Attaches => {
                            if attaches__.is_some() {
                                return Err(serde::de::Error::duplicate_field("attaches"));
                            }
                            attaches__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Through => {
                            if through__.is_some() {
                                return Err(serde::de::Error::duplicate_field("through"));
                            }
                            through__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(GroupLink {
                    attaches: attaches__.unwrap_or_default(),
                    through: through__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.GroupLink", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for IntentModule {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.name.is_empty() {
            len += 1;
        }
        if !self.class.is_empty() {
            len += 1;
        }
        if !self.mpn.is_empty() {
            len += 1;
        }
        if self.count != 0 {
            len += 1;
        }
        if !self.nets.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.IntentModule", len)?;
        if !self.name.is_empty() {
            struct_ser.serialize_field("name", &self.name)?;
        }
        if !self.class.is_empty() {
            struct_ser.serialize_field("class", &self.class)?;
        }
        if !self.mpn.is_empty() {
            struct_ser.serialize_field("mpn", &self.mpn)?;
        }
        if self.count != 0 {
            struct_ser.serialize_field("count", &self.count)?;
        }
        if !self.nets.is_empty() {
            struct_ser.serialize_field("nets", &self.nets)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for IntentModule {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "name",
            "class",
            "mpn",
            "count",
            "nets",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Name,
            Class,
            Mpn,
            Count,
            Nets,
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
                            "name" => Ok(GeneratedField::Name),
                            "class" => Ok(GeneratedField::Class),
                            "mpn" => Ok(GeneratedField::Mpn),
                            "count" => Ok(GeneratedField::Count),
                            "nets" => Ok(GeneratedField::Nets),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = IntentModule;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.IntentModule")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<IntentModule, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut name__ = None;
                let mut class__ = None;
                let mut mpn__ = None;
                let mut count__ = None;
                let mut nets__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Name => {
                            if name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("name"));
                            }
                            name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Class => {
                            if class__.is_some() {
                                return Err(serde::de::Error::duplicate_field("class"));
                            }
                            class__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Mpn => {
                            if mpn__.is_some() {
                                return Err(serde::de::Error::duplicate_field("mpn"));
                            }
                            mpn__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Count => {
                            if count__.is_some() {
                                return Err(serde::de::Error::duplicate_field("count"));
                            }
                            count__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Nets => {
                            if nets__.is_some() {
                                return Err(serde::de::Error::duplicate_field("nets"));
                            }
                            nets__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(IntentModule {
                    name: name__.unwrap_or_default(),
                    class: class__.unwrap_or_default(),
                    mpn: mpn__.unwrap_or_default(),
                    count: count__.unwrap_or_default(),
                    nets: nets__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.IntentModule", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for KeySpec {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.r#type.is_empty() {
            len += 1;
        }
        if !self.values.is_empty() {
            len += 1;
        }
        if self.tolerance.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.KeySpec", len)?;
        if !self.r#type.is_empty() {
            struct_ser.serialize_field("type", &self.r#type)?;
        }
        if !self.values.is_empty() {
            struct_ser.serialize_field("values", &self.values)?;
        }
        if let Some(v) = self.tolerance.as_ref() {
            struct_ser.serialize_field("tolerance", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for KeySpec {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "type",
            "values",
            "tolerance",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Type,
            Values,
            Tolerance,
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
                            "type" => Ok(GeneratedField::Type),
                            "values" => Ok(GeneratedField::Values),
                            "tolerance" => Ok(GeneratedField::Tolerance),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = KeySpec;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.KeySpec")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<KeySpec, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut r#type__ = None;
                let mut values__ = None;
                let mut tolerance__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Type => {
                            if r#type__.is_some() {
                                return Err(serde::de::Error::duplicate_field("type"));
                            }
                            r#type__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Values => {
                            if values__.is_some() {
                                return Err(serde::de::Error::duplicate_field("values"));
                            }
                            values__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Tolerance => {
                            if tolerance__.is_some() {
                                return Err(serde::de::Error::duplicate_field("tolerance"));
                            }
                            tolerance__ = 
                                map_.next_value::<::std::option::Option<::pbjson::private::NumberDeserialize<_>>>()?.map(|x| x.0)
                            ;
                        }
                    }
                }
                Ok(KeySpec {
                    r#type: r#type__.unwrap_or_default(),
                    values: values__.unwrap_or_default(),
                    tolerance: tolerance__,
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.KeySpec", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for NamingConvention {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.name.is_empty() {
            len += 1;
        }
        if self.lexicon.is_some() {
            len += 1;
        }
        if !self.rules.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.NamingConvention", len)?;
        if !self.name.is_empty() {
            struct_ser.serialize_field("name", &self.name)?;
        }
        if let Some(v) = self.lexicon.as_ref() {
            struct_ser.serialize_field("lexicon", v)?;
        }
        if !self.rules.is_empty() {
            struct_ser.serialize_field("rules", &self.rules)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for NamingConvention {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "name",
            "lexicon",
            "rules",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Name,
            Lexicon,
            Rules,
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
                            "name" => Ok(GeneratedField::Name),
                            "lexicon" => Ok(GeneratedField::Lexicon),
                            "rules" => Ok(GeneratedField::Rules),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = NamingConvention;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.NamingConvention")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<NamingConvention, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut name__ = None;
                let mut lexicon__ = None;
                let mut rules__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Name => {
                            if name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("name"));
                            }
                            name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Lexicon => {
                            if lexicon__.is_some() {
                                return Err(serde::de::Error::duplicate_field("lexicon"));
                            }
                            lexicon__ = map_.next_value()?;
                        }
                        GeneratedField::Rules => {
                            if rules__.is_some() {
                                return Err(serde::de::Error::duplicate_field("rules"));
                            }
                            rules__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(NamingConvention {
                    name: name__.unwrap_or_default(),
                    lexicon: lexicon__,
                    rules: rules__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.NamingConvention", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for NamingLexicon {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.net.is_some() {
            len += 1;
        }
        if self.pin.is_some() {
            len += 1;
        }
        if !self.class.is_empty() {
            len += 1;
        }
        if !self.value_unit.is_empty() {
            len += 1;
        }
        if self.attribute.is_some() {
            len += 1;
        }
        if !self.assign.is_empty() {
            len += 1;
        }
        if !self.keys.is_empty() {
            len += 1;
        }
        if !self.manufacturer.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.NamingLexicon", len)?;
        if let Some(v) = self.net.as_ref() {
            struct_ser.serialize_field("net", v)?;
        }
        if let Some(v) = self.pin.as_ref() {
            struct_ser.serialize_field("pin", v)?;
        }
        if !self.class.is_empty() {
            struct_ser.serialize_field("class", &self.class)?;
        }
        if !self.value_unit.is_empty() {
            struct_ser.serialize_field("valueUnit", &self.value_unit)?;
        }
        if let Some(v) = self.attribute.as_ref() {
            struct_ser.serialize_field("attribute", v)?;
        }
        if !self.assign.is_empty() {
            struct_ser.serialize_field("assign", &self.assign)?;
        }
        if !self.keys.is_empty() {
            struct_ser.serialize_field("keys", &self.keys)?;
        }
        if !self.manufacturer.is_empty() {
            struct_ser.serialize_field("manufacturer", &self.manufacturer)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for NamingLexicon {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "net",
            "pin",
            "class",
            "value_unit",
            "valueUnit",
            "attribute",
            "assign",
            "keys",
            "manufacturer",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Net,
            Pin,
            Class,
            ValueUnit,
            Attribute,
            Assign,
            Keys,
            Manufacturer,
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
                            "net" => Ok(GeneratedField::Net),
                            "pin" => Ok(GeneratedField::Pin),
                            "class" => Ok(GeneratedField::Class),
                            "valueUnit" | "value_unit" => Ok(GeneratedField::ValueUnit),
                            "attribute" => Ok(GeneratedField::Attribute),
                            "assign" => Ok(GeneratedField::Assign),
                            "keys" => Ok(GeneratedField::Keys),
                            "manufacturer" => Ok(GeneratedField::Manufacturer),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = NamingLexicon;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.NamingLexicon")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<NamingLexicon, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut net__ = None;
                let mut pin__ = None;
                let mut class__ = None;
                let mut value_unit__ = None;
                let mut attribute__ = None;
                let mut assign__ = None;
                let mut keys__ = None;
                let mut manufacturer__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Net => {
                            if net__.is_some() {
                                return Err(serde::de::Error::duplicate_field("net"));
                            }
                            net__ = map_.next_value()?;
                        }
                        GeneratedField::Pin => {
                            if pin__.is_some() {
                                return Err(serde::de::Error::duplicate_field("pin"));
                            }
                            pin__ = map_.next_value()?;
                        }
                        GeneratedField::Class => {
                            if class__.is_some() {
                                return Err(serde::de::Error::duplicate_field("class"));
                            }
                            class__ = Some(
                                map_.next_value::<std::collections::HashMap<_, _>>()?
                            );
                        }
                        GeneratedField::ValueUnit => {
                            if value_unit__.is_some() {
                                return Err(serde::de::Error::duplicate_field("valueUnit"));
                            }
                            value_unit__ = Some(
                                map_.next_value::<std::collections::HashMap<_, _>>()?
                            );
                        }
                        GeneratedField::Attribute => {
                            if attribute__.is_some() {
                                return Err(serde::de::Error::duplicate_field("attribute"));
                            }
                            attribute__ = map_.next_value()?;
                        }
                        GeneratedField::Assign => {
                            if assign__.is_some() {
                                return Err(serde::de::Error::duplicate_field("assign"));
                            }
                            assign__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Keys => {
                            if keys__.is_some() {
                                return Err(serde::de::Error::duplicate_field("keys"));
                            }
                            keys__ = Some(
                                map_.next_value::<std::collections::HashMap<_, _>>()?
                            );
                        }
                        GeneratedField::Manufacturer => {
                            if manufacturer__.is_some() {
                                return Err(serde::de::Error::duplicate_field("manufacturer"));
                            }
                            manufacturer__ = Some(
                                map_.next_value::<std::collections::HashMap<_, _>>()?
                            );
                        }
                    }
                }
                Ok(NamingLexicon {
                    net: net__,
                    pin: pin__,
                    class: class__.unwrap_or_default(),
                    value_unit: value_unit__.unwrap_or_default(),
                    attribute: attribute__,
                    assign: assign__.unwrap_or_default(),
                    keys: keys__.unwrap_or_default(),
                    manufacturer: manufacturer__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.NamingLexicon", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for NamingRule {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.name.is_empty() {
            len += 1;
        }
        if !self.severity.is_empty() {
            len += 1;
        }
        if !self.why.is_empty() {
            len += 1;
        }
        if !self.allow.is_empty() {
            len += 1;
        }
        if !self.exempt.is_empty() {
            len += 1;
        }
        if self.match_full {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.NamingRule", len)?;
        if !self.name.is_empty() {
            struct_ser.serialize_field("name", &self.name)?;
        }
        if !self.severity.is_empty() {
            struct_ser.serialize_field("severity", &self.severity)?;
        }
        if !self.why.is_empty() {
            struct_ser.serialize_field("why", &self.why)?;
        }
        if !self.allow.is_empty() {
            struct_ser.serialize_field("allow", &self.allow)?;
        }
        if !self.exempt.is_empty() {
            struct_ser.serialize_field("exempt", &self.exempt)?;
        }
        if self.match_full {
            struct_ser.serialize_field("matchFull", &self.match_full)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for NamingRule {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "name",
            "severity",
            "why",
            "allow",
            "exempt",
            "match_full",
            "matchFull",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Name,
            Severity,
            Why,
            Allow,
            Exempt,
            MatchFull,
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
                            "name" => Ok(GeneratedField::Name),
                            "severity" => Ok(GeneratedField::Severity),
                            "why" => Ok(GeneratedField::Why),
                            "allow" => Ok(GeneratedField::Allow),
                            "exempt" => Ok(GeneratedField::Exempt),
                            "matchFull" | "match_full" => Ok(GeneratedField::MatchFull),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = NamingRule;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.NamingRule")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<NamingRule, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut name__ = None;
                let mut severity__ = None;
                let mut why__ = None;
                let mut allow__ = None;
                let mut exempt__ = None;
                let mut match_full__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Name => {
                            if name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("name"));
                            }
                            name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Severity => {
                            if severity__.is_some() {
                                return Err(serde::de::Error::duplicate_field("severity"));
                            }
                            severity__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Why => {
                            if why__.is_some() {
                                return Err(serde::de::Error::duplicate_field("why"));
                            }
                            why__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Allow => {
                            if allow__.is_some() {
                                return Err(serde::de::Error::duplicate_field("allow"));
                            }
                            allow__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Exempt => {
                            if exempt__.is_some() {
                                return Err(serde::de::Error::duplicate_field("exempt"));
                            }
                            exempt__ = Some(map_.next_value()?);
                        }
                        GeneratedField::MatchFull => {
                            if match_full__.is_some() {
                                return Err(serde::de::Error::duplicate_field("matchFull"));
                            }
                            match_full__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(NamingRule {
                    name: name__.unwrap_or_default(),
                    severity: severity__.unwrap_or_default(),
                    why: why__.unwrap_or_default(),
                    allow: allow__.unwrap_or_default(),
                    exempt: exempt__.unwrap_or_default(),
                    match_full: match_full__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.NamingRule", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for NetIntent {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.nominal.is_some() {
            len += 1;
        }
        if !self.domain.is_empty() {
            len += 1;
        }
        if self.peak.is_some() {
            len += 1;
        }
        if !self.protect.is_empty() {
            len += 1;
        }
        if !self.reset.is_empty() {
            len += 1;
        }
        if !self.strap.is_empty() {
            len += 1;
        }
        if self.min_ohms != 0. {
            len += 1;
        }
        if self.max_ohms != 0. {
            len += 1;
        }
        if self.ac_coupled {
            len += 1;
        }
        if self.pull_up_reach_hops != 0 {
            len += 1;
        }
        if self.select.is_some() {
            len += 1;
        }
        if self.min.is_some() {
            len += 1;
        }
        if self.max.is_some() {
            len += 1;
        }
        if self.tolerance.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.NetIntent", len)?;
        if let Some(v) = self.nominal.as_ref() {
            struct_ser.serialize_field("nominal", v)?;
        }
        if !self.domain.is_empty() {
            struct_ser.serialize_field("domain", &self.domain)?;
        }
        if let Some(v) = self.peak.as_ref() {
            struct_ser.serialize_field("peak", v)?;
        }
        if !self.protect.is_empty() {
            struct_ser.serialize_field("protect", &self.protect)?;
        }
        if !self.reset.is_empty() {
            struct_ser.serialize_field("reset", &self.reset)?;
        }
        if !self.strap.is_empty() {
            struct_ser.serialize_field("strap", &self.strap)?;
        }
        if self.min_ohms != 0. {
            struct_ser.serialize_field("minOhms", &self.min_ohms)?;
        }
        if self.max_ohms != 0. {
            struct_ser.serialize_field("maxOhms", &self.max_ohms)?;
        }
        if self.ac_coupled {
            struct_ser.serialize_field("acCoupled", &self.ac_coupled)?;
        }
        if self.pull_up_reach_hops != 0 {
            struct_ser.serialize_field("pullUpReachHops", &self.pull_up_reach_hops)?;
        }
        if let Some(v) = self.select.as_ref() {
            struct_ser.serialize_field("select", v)?;
        }
        if let Some(v) = self.min.as_ref() {
            struct_ser.serialize_field("min", v)?;
        }
        if let Some(v) = self.max.as_ref() {
            struct_ser.serialize_field("max", v)?;
        }
        if let Some(v) = self.tolerance.as_ref() {
            struct_ser.serialize_field("tolerance", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for NetIntent {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "nominal",
            "domain",
            "peak",
            "protect",
            "reset",
            "strap",
            "min_ohms",
            "minOhms",
            "max_ohms",
            "maxOhms",
            "ac_coupled",
            "acCoupled",
            "pull_up_reach_hops",
            "pullUpReachHops",
            "select",
            "min",
            "max",
            "tolerance",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Nominal,
            Domain,
            Peak,
            Protect,
            Reset,
            Strap,
            MinOhms,
            MaxOhms,
            AcCoupled,
            PullUpReachHops,
            Select,
            Min,
            Max,
            Tolerance,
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
                            "nominal" => Ok(GeneratedField::Nominal),
                            "domain" => Ok(GeneratedField::Domain),
                            "peak" => Ok(GeneratedField::Peak),
                            "protect" => Ok(GeneratedField::Protect),
                            "reset" => Ok(GeneratedField::Reset),
                            "strap" => Ok(GeneratedField::Strap),
                            "minOhms" | "min_ohms" => Ok(GeneratedField::MinOhms),
                            "maxOhms" | "max_ohms" => Ok(GeneratedField::MaxOhms),
                            "acCoupled" | "ac_coupled" => Ok(GeneratedField::AcCoupled),
                            "pullUpReachHops" | "pull_up_reach_hops" => Ok(GeneratedField::PullUpReachHops),
                            "select" => Ok(GeneratedField::Select),
                            "min" => Ok(GeneratedField::Min),
                            "max" => Ok(GeneratedField::Max),
                            "tolerance" => Ok(GeneratedField::Tolerance),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = NetIntent;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.NetIntent")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<NetIntent, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut nominal__ = None;
                let mut domain__ = None;
                let mut peak__ = None;
                let mut protect__ = None;
                let mut reset__ = None;
                let mut strap__ = None;
                let mut min_ohms__ = None;
                let mut max_ohms__ = None;
                let mut ac_coupled__ = None;
                let mut pull_up_reach_hops__ = None;
                let mut select__ = None;
                let mut min__ = None;
                let mut max__ = None;
                let mut tolerance__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Nominal => {
                            if nominal__.is_some() {
                                return Err(serde::de::Error::duplicate_field("nominal"));
                            }
                            nominal__ = 
                                map_.next_value::<::std::option::Option<::pbjson::private::NumberDeserialize<_>>>()?.map(|x| x.0)
                            ;
                        }
                        GeneratedField::Domain => {
                            if domain__.is_some() {
                                return Err(serde::de::Error::duplicate_field("domain"));
                            }
                            domain__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Peak => {
                            if peak__.is_some() {
                                return Err(serde::de::Error::duplicate_field("peak"));
                            }
                            peak__ = 
                                map_.next_value::<::std::option::Option<::pbjson::private::NumberDeserialize<_>>>()?.map(|x| x.0)
                            ;
                        }
                        GeneratedField::Protect => {
                            if protect__.is_some() {
                                return Err(serde::de::Error::duplicate_field("protect"));
                            }
                            protect__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Reset => {
                            if reset__.is_some() {
                                return Err(serde::de::Error::duplicate_field("reset"));
                            }
                            reset__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Strap => {
                            if strap__.is_some() {
                                return Err(serde::de::Error::duplicate_field("strap"));
                            }
                            strap__ = Some(map_.next_value()?);
                        }
                        GeneratedField::MinOhms => {
                            if min_ohms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("minOhms"));
                            }
                            min_ohms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::MaxOhms => {
                            if max_ohms__.is_some() {
                                return Err(serde::de::Error::duplicate_field("maxOhms"));
                            }
                            max_ohms__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::AcCoupled => {
                            if ac_coupled__.is_some() {
                                return Err(serde::de::Error::duplicate_field("acCoupled"));
                            }
                            ac_coupled__ = Some(map_.next_value()?);
                        }
                        GeneratedField::PullUpReachHops => {
                            if pull_up_reach_hops__.is_some() {
                                return Err(serde::de::Error::duplicate_field("pullUpReachHops"));
                            }
                            pull_up_reach_hops__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Select => {
                            if select__.is_some() {
                                return Err(serde::de::Error::duplicate_field("select"));
                            }
                            select__ = map_.next_value()?;
                        }
                        GeneratedField::Min => {
                            if min__.is_some() {
                                return Err(serde::de::Error::duplicate_field("min"));
                            }
                            min__ = 
                                map_.next_value::<::std::option::Option<::pbjson::private::NumberDeserialize<_>>>()?.map(|x| x.0)
                            ;
                        }
                        GeneratedField::Max => {
                            if max__.is_some() {
                                return Err(serde::de::Error::duplicate_field("max"));
                            }
                            max__ = 
                                map_.next_value::<::std::option::Option<::pbjson::private::NumberDeserialize<_>>>()?.map(|x| x.0)
                            ;
                        }
                        GeneratedField::Tolerance => {
                            if tolerance__.is_some() {
                                return Err(serde::de::Error::duplicate_field("tolerance"));
                            }
                            tolerance__ = 
                                map_.next_value::<::std::option::Option<::pbjson::private::NumberDeserialize<_>>>()?.map(|x| x.0)
                            ;
                        }
                    }
                }
                Ok(NetIntent {
                    nominal: nominal__,
                    domain: domain__.unwrap_or_default(),
                    peak: peak__,
                    protect: protect__.unwrap_or_default(),
                    reset: reset__.unwrap_or_default(),
                    strap: strap__.unwrap_or_default(),
                    min_ohms: min_ohms__.unwrap_or_default(),
                    max_ohms: max_ohms__.unwrap_or_default(),
                    ac_coupled: ac_coupled__.unwrap_or_default(),
                    pull_up_reach_hops: pull_up_reach_hops__.unwrap_or_default(),
                    select: select__,
                    min: min__,
                    max: max__,
                    tolerance: tolerance__,
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.NetIntent", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for NetNameVocab {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.rail.is_some() {
            len += 1;
        }
        if self.ground.is_some() {
            len += 1;
        }
        if self.feedback.is_some() {
            len += 1;
        }
        if self.switching.is_some() {
            len += 1;
        }
        if self.control.is_some() {
            len += 1;
        }
        if self.gate_drive.is_some() {
            len += 1;
        }
        if self.i2c.is_some() {
            len += 1;
        }
        if self.infer_rail_from_supply_pins.is_some() {
            len += 1;
        }
        if self.no_connect.is_some() {
            len += 1;
        }
        if self.diff_pair.is_some() {
            len += 1;
        }
        if self.voltage.is_some() {
            len += 1;
        }
        if self.negative_rail.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.NetNameVocab", len)?;
        if let Some(v) = self.rail.as_ref() {
            struct_ser.serialize_field("rail", v)?;
        }
        if let Some(v) = self.ground.as_ref() {
            struct_ser.serialize_field("ground", v)?;
        }
        if let Some(v) = self.feedback.as_ref() {
            struct_ser.serialize_field("feedback", v)?;
        }
        if let Some(v) = self.switching.as_ref() {
            struct_ser.serialize_field("switching", v)?;
        }
        if let Some(v) = self.control.as_ref() {
            struct_ser.serialize_field("control", v)?;
        }
        if let Some(v) = self.gate_drive.as_ref() {
            struct_ser.serialize_field("gateDrive", v)?;
        }
        if let Some(v) = self.i2c.as_ref() {
            struct_ser.serialize_field("i2c", v)?;
        }
        if let Some(v) = self.infer_rail_from_supply_pins.as_ref() {
            struct_ser.serialize_field("inferRailFromSupplyPins", v)?;
        }
        if let Some(v) = self.no_connect.as_ref() {
            struct_ser.serialize_field("noConnect", v)?;
        }
        if let Some(v) = self.diff_pair.as_ref() {
            struct_ser.serialize_field("diffPair", v)?;
        }
        if let Some(v) = self.voltage.as_ref() {
            struct_ser.serialize_field("voltage", v)?;
        }
        if let Some(v) = self.negative_rail.as_ref() {
            struct_ser.serialize_field("negativeRail", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for NetNameVocab {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "rail",
            "ground",
            "feedback",
            "switching",
            "control",
            "gate_drive",
            "gateDrive",
            "i2c",
            "infer_rail_from_supply_pins",
            "inferRailFromSupplyPins",
            "no_connect",
            "noConnect",
            "diff_pair",
            "diffPair",
            "voltage",
            "negative_rail",
            "negativeRail",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Rail,
            Ground,
            Feedback,
            Switching,
            Control,
            GateDrive,
            I2c,
            InferRailFromSupplyPins,
            NoConnect,
            DiffPair,
            Voltage,
            NegativeRail,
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
                            "rail" => Ok(GeneratedField::Rail),
                            "ground" => Ok(GeneratedField::Ground),
                            "feedback" => Ok(GeneratedField::Feedback),
                            "switching" => Ok(GeneratedField::Switching),
                            "control" => Ok(GeneratedField::Control),
                            "gateDrive" | "gate_drive" => Ok(GeneratedField::GateDrive),
                            "i2c" => Ok(GeneratedField::I2c),
                            "inferRailFromSupplyPins" | "infer_rail_from_supply_pins" => Ok(GeneratedField::InferRailFromSupplyPins),
                            "noConnect" | "no_connect" => Ok(GeneratedField::NoConnect),
                            "diffPair" | "diff_pair" => Ok(GeneratedField::DiffPair),
                            "voltage" => Ok(GeneratedField::Voltage),
                            "negativeRail" | "negative_rail" => Ok(GeneratedField::NegativeRail),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = NetNameVocab;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.NetNameVocab")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<NetNameVocab, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut rail__ = None;
                let mut ground__ = None;
                let mut feedback__ = None;
                let mut switching__ = None;
                let mut control__ = None;
                let mut gate_drive__ = None;
                let mut i2c__ = None;
                let mut infer_rail_from_supply_pins__ = None;
                let mut no_connect__ = None;
                let mut diff_pair__ = None;
                let mut voltage__ = None;
                let mut negative_rail__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Rail => {
                            if rail__.is_some() {
                                return Err(serde::de::Error::duplicate_field("rail"));
                            }
                            rail__ = map_.next_value()?;
                        }
                        GeneratedField::Ground => {
                            if ground__.is_some() {
                                return Err(serde::de::Error::duplicate_field("ground"));
                            }
                            ground__ = map_.next_value()?;
                        }
                        GeneratedField::Feedback => {
                            if feedback__.is_some() {
                                return Err(serde::de::Error::duplicate_field("feedback"));
                            }
                            feedback__ = map_.next_value()?;
                        }
                        GeneratedField::Switching => {
                            if switching__.is_some() {
                                return Err(serde::de::Error::duplicate_field("switching"));
                            }
                            switching__ = map_.next_value()?;
                        }
                        GeneratedField::Control => {
                            if control__.is_some() {
                                return Err(serde::de::Error::duplicate_field("control"));
                            }
                            control__ = map_.next_value()?;
                        }
                        GeneratedField::GateDrive => {
                            if gate_drive__.is_some() {
                                return Err(serde::de::Error::duplicate_field("gateDrive"));
                            }
                            gate_drive__ = map_.next_value()?;
                        }
                        GeneratedField::I2c => {
                            if i2c__.is_some() {
                                return Err(serde::de::Error::duplicate_field("i2c"));
                            }
                            i2c__ = map_.next_value()?;
                        }
                        GeneratedField::InferRailFromSupplyPins => {
                            if infer_rail_from_supply_pins__.is_some() {
                                return Err(serde::de::Error::duplicate_field("inferRailFromSupplyPins"));
                            }
                            infer_rail_from_supply_pins__ = map_.next_value()?;
                        }
                        GeneratedField::NoConnect => {
                            if no_connect__.is_some() {
                                return Err(serde::de::Error::duplicate_field("noConnect"));
                            }
                            no_connect__ = map_.next_value()?;
                        }
                        GeneratedField::DiffPair => {
                            if diff_pair__.is_some() {
                                return Err(serde::de::Error::duplicate_field("diffPair"));
                            }
                            diff_pair__ = map_.next_value()?;
                        }
                        GeneratedField::Voltage => {
                            if voltage__.is_some() {
                                return Err(serde::de::Error::duplicate_field("voltage"));
                            }
                            voltage__ = map_.next_value()?;
                        }
                        GeneratedField::NegativeRail => {
                            if negative_rail__.is_some() {
                                return Err(serde::de::Error::duplicate_field("negativeRail"));
                            }
                            negative_rail__ = map_.next_value()?;
                        }
                    }
                }
                Ok(NetNameVocab {
                    rail: rail__,
                    ground: ground__,
                    feedback: feedback__,
                    switching: switching__,
                    control: control__,
                    gate_drive: gate_drive__,
                    i2c: i2c__,
                    infer_rail_from_supply_pins: infer_rail_from_supply_pins__,
                    no_connect: no_connect__,
                    diff_pair: diff_pair__,
                    voltage: voltage__,
                    negative_rail: negative_rail__,
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.NetNameVocab", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for NetSelector {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.pin.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.NetSelector", len)?;
        if !self.pin.is_empty() {
            struct_ser.serialize_field("pin", &self.pin)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for NetSelector {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "pin",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Pin,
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
                            "pin" => Ok(GeneratedField::Pin),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = NetSelector;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.NetSelector")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<NetSelector, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut pin__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Pin => {
                            if pin__.is_some() {
                                return Err(serde::de::Error::duplicate_field("pin"));
                            }
                            pin__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(NetSelector {
                    pin: pin__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.NetSelector", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for PartFilter {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.class.is_empty() {
            len += 1;
        }
        if !self.not_class.is_empty() {
            len += 1;
        }
        if self.max_connected_pins != 0 {
            len += 1;
        }
        if !self.properties.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.PartFilter", len)?;
        if !self.class.is_empty() {
            struct_ser.serialize_field("class", &self.class)?;
        }
        if !self.not_class.is_empty() {
            struct_ser.serialize_field("notClass", &self.not_class)?;
        }
        if self.max_connected_pins != 0 {
            struct_ser.serialize_field("maxConnectedPins", &self.max_connected_pins)?;
        }
        if !self.properties.is_empty() {
            struct_ser.serialize_field("properties", &self.properties)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for PartFilter {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "class",
            "not_class",
            "notClass",
            "max_connected_pins",
            "maxConnectedPins",
            "properties",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Class,
            NotClass,
            MaxConnectedPins,
            Properties,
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
                            "class" => Ok(GeneratedField::Class),
                            "notClass" | "not_class" => Ok(GeneratedField::NotClass),
                            "maxConnectedPins" | "max_connected_pins" => Ok(GeneratedField::MaxConnectedPins),
                            "properties" => Ok(GeneratedField::Properties),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = PartFilter;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.PartFilter")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<PartFilter, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut class__ = None;
                let mut not_class__ = None;
                let mut max_connected_pins__ = None;
                let mut properties__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Class => {
                            if class__.is_some() {
                                return Err(serde::de::Error::duplicate_field("class"));
                            }
                            class__ = Some(map_.next_value()?);
                        }
                        GeneratedField::NotClass => {
                            if not_class__.is_some() {
                                return Err(serde::de::Error::duplicate_field("notClass"));
                            }
                            not_class__ = Some(map_.next_value()?);
                        }
                        GeneratedField::MaxConnectedPins => {
                            if max_connected_pins__.is_some() {
                                return Err(serde::de::Error::duplicate_field("maxConnectedPins"));
                            }
                            max_connected_pins__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Properties => {
                            if properties__.is_some() {
                                return Err(serde::de::Error::duplicate_field("properties"));
                            }
                            properties__ = Some(
                                map_.next_value::<std::collections::HashMap<_, _>>()?
                            );
                        }
                    }
                }
                Ok(PartFilter {
                    class: class__.unwrap_or_default(),
                    not_class: not_class__.unwrap_or_default(),
                    max_connected_pins: max_connected_pins__.unwrap_or_default(),
                    properties: properties__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.PartFilter", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for PinAssignment {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.net.is_empty() {
            len += 1;
        }
        if !self.device.is_empty() {
            len += 1;
        }
        if !self.pin.is_empty() {
            len += 1;
        }
        if !self.function.is_empty() {
            len += 1;
        }
        if self.to.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.PinAssignment", len)?;
        if !self.net.is_empty() {
            struct_ser.serialize_field("net", &self.net)?;
        }
        if !self.device.is_empty() {
            struct_ser.serialize_field("device", &self.device)?;
        }
        if !self.pin.is_empty() {
            struct_ser.serialize_field("pin", &self.pin)?;
        }
        if !self.function.is_empty() {
            struct_ser.serialize_field("function", &self.function)?;
        }
        if let Some(v) = self.to.as_ref() {
            struct_ser.serialize_field("to", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for PinAssignment {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "net",
            "device",
            "pin",
            "function",
            "to",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Net,
            Device,
            Pin,
            Function,
            To,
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
                            "net" => Ok(GeneratedField::Net),
                            "device" => Ok(GeneratedField::Device),
                            "pin" => Ok(GeneratedField::Pin),
                            "function" => Ok(GeneratedField::Function),
                            "to" => Ok(GeneratedField::To),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = PinAssignment;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.PinAssignment")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<PinAssignment, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut net__ = None;
                let mut device__ = None;
                let mut pin__ = None;
                let mut function__ = None;
                let mut to__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Net => {
                            if net__.is_some() {
                                return Err(serde::de::Error::duplicate_field("net"));
                            }
                            net__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Device => {
                            if device__.is_some() {
                                return Err(serde::de::Error::duplicate_field("device"));
                            }
                            device__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Pin => {
                            if pin__.is_some() {
                                return Err(serde::de::Error::duplicate_field("pin"));
                            }
                            pin__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Function => {
                            if function__.is_some() {
                                return Err(serde::de::Error::duplicate_field("function"));
                            }
                            function__ = Some(map_.next_value()?);
                        }
                        GeneratedField::To => {
                            if to__.is_some() {
                                return Err(serde::de::Error::duplicate_field("to"));
                            }
                            to__ = map_.next_value()?;
                        }
                    }
                }
                Ok(PinAssignment {
                    net: net__.unwrap_or_default(),
                    device: device__.unwrap_or_default(),
                    pin: pin__.unwrap_or_default(),
                    function: function__.unwrap_or_default(),
                    to: to__,
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.PinAssignment", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for PinEndpoint {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.device.is_empty() {
            len += 1;
        }
        if !self.pin.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.PinEndpoint", len)?;
        if !self.device.is_empty() {
            struct_ser.serialize_field("device", &self.device)?;
        }
        if !self.pin.is_empty() {
            struct_ser.serialize_field("pin", &self.pin)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for PinEndpoint {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "device",
            "pin",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Device,
            Pin,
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
                            "device" => Ok(GeneratedField::Device),
                            "pin" => Ok(GeneratedField::Pin),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = PinEndpoint;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.PinEndpoint")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<PinEndpoint, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut device__ = None;
                let mut pin__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Device => {
                            if device__.is_some() {
                                return Err(serde::de::Error::duplicate_field("device"));
                            }
                            device__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Pin => {
                            if pin__.is_some() {
                                return Err(serde::de::Error::duplicate_field("pin"));
                            }
                            pin__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(PinEndpoint {
                    device: device__.unwrap_or_default(),
                    pin: pin__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.PinEndpoint", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for PinNameVocab {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if self.supply.is_some() {
            len += 1;
        }
        if self.gate.is_some() {
            len += 1;
        }
        if self.source.is_some() {
            len += 1;
        }
        if self.drain.is_some() {
            len += 1;
        }
        if self.exposed_pad.is_some() {
            len += 1;
        }
        if self.anode.is_some() {
            len += 1;
        }
        if self.cathode.is_some() {
            len += 1;
        }
        if self.feedback.is_some() {
            len += 1;
        }
        if self.switching.is_some() {
            len += 1;
        }
        if self.through_pair.is_some() {
            len += 1;
        }
        if self.cable_supply.is_some() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.PinNameVocab", len)?;
        if let Some(v) = self.supply.as_ref() {
            struct_ser.serialize_field("supply", v)?;
        }
        if let Some(v) = self.gate.as_ref() {
            struct_ser.serialize_field("gate", v)?;
        }
        if let Some(v) = self.source.as_ref() {
            struct_ser.serialize_field("source", v)?;
        }
        if let Some(v) = self.drain.as_ref() {
            struct_ser.serialize_field("drain", v)?;
        }
        if let Some(v) = self.exposed_pad.as_ref() {
            struct_ser.serialize_field("exposedPad", v)?;
        }
        if let Some(v) = self.anode.as_ref() {
            struct_ser.serialize_field("anode", v)?;
        }
        if let Some(v) = self.cathode.as_ref() {
            struct_ser.serialize_field("cathode", v)?;
        }
        if let Some(v) = self.feedback.as_ref() {
            struct_ser.serialize_field("feedback", v)?;
        }
        if let Some(v) = self.switching.as_ref() {
            struct_ser.serialize_field("switching", v)?;
        }
        if let Some(v) = self.through_pair.as_ref() {
            struct_ser.serialize_field("throughPair", v)?;
        }
        if let Some(v) = self.cable_supply.as_ref() {
            struct_ser.serialize_field("cableSupply", v)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for PinNameVocab {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "supply",
            "gate",
            "source",
            "drain",
            "exposed_pad",
            "exposedPad",
            "anode",
            "cathode",
            "feedback",
            "switching",
            "through_pair",
            "throughPair",
            "cable_supply",
            "cableSupply",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Supply,
            Gate,
            Source,
            Drain,
            ExposedPad,
            Anode,
            Cathode,
            Feedback,
            Switching,
            ThroughPair,
            CableSupply,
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
                            "supply" => Ok(GeneratedField::Supply),
                            "gate" => Ok(GeneratedField::Gate),
                            "source" => Ok(GeneratedField::Source),
                            "drain" => Ok(GeneratedField::Drain),
                            "exposedPad" | "exposed_pad" => Ok(GeneratedField::ExposedPad),
                            "anode" => Ok(GeneratedField::Anode),
                            "cathode" => Ok(GeneratedField::Cathode),
                            "feedback" => Ok(GeneratedField::Feedback),
                            "switching" => Ok(GeneratedField::Switching),
                            "throughPair" | "through_pair" => Ok(GeneratedField::ThroughPair),
                            "cableSupply" | "cable_supply" => Ok(GeneratedField::CableSupply),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = PinNameVocab;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.PinNameVocab")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<PinNameVocab, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut supply__ = None;
                let mut gate__ = None;
                let mut source__ = None;
                let mut drain__ = None;
                let mut exposed_pad__ = None;
                let mut anode__ = None;
                let mut cathode__ = None;
                let mut feedback__ = None;
                let mut switching__ = None;
                let mut through_pair__ = None;
                let mut cable_supply__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Supply => {
                            if supply__.is_some() {
                                return Err(serde::de::Error::duplicate_field("supply"));
                            }
                            supply__ = map_.next_value()?;
                        }
                        GeneratedField::Gate => {
                            if gate__.is_some() {
                                return Err(serde::de::Error::duplicate_field("gate"));
                            }
                            gate__ = map_.next_value()?;
                        }
                        GeneratedField::Source => {
                            if source__.is_some() {
                                return Err(serde::de::Error::duplicate_field("source"));
                            }
                            source__ = map_.next_value()?;
                        }
                        GeneratedField::Drain => {
                            if drain__.is_some() {
                                return Err(serde::de::Error::duplicate_field("drain"));
                            }
                            drain__ = map_.next_value()?;
                        }
                        GeneratedField::ExposedPad => {
                            if exposed_pad__.is_some() {
                                return Err(serde::de::Error::duplicate_field("exposedPad"));
                            }
                            exposed_pad__ = map_.next_value()?;
                        }
                        GeneratedField::Anode => {
                            if anode__.is_some() {
                                return Err(serde::de::Error::duplicate_field("anode"));
                            }
                            anode__ = map_.next_value()?;
                        }
                        GeneratedField::Cathode => {
                            if cathode__.is_some() {
                                return Err(serde::de::Error::duplicate_field("cathode"));
                            }
                            cathode__ = map_.next_value()?;
                        }
                        GeneratedField::Feedback => {
                            if feedback__.is_some() {
                                return Err(serde::de::Error::duplicate_field("feedback"));
                            }
                            feedback__ = map_.next_value()?;
                        }
                        GeneratedField::Switching => {
                            if switching__.is_some() {
                                return Err(serde::de::Error::duplicate_field("switching"));
                            }
                            switching__ = map_.next_value()?;
                        }
                        GeneratedField::ThroughPair => {
                            if through_pair__.is_some() {
                                return Err(serde::de::Error::duplicate_field("throughPair"));
                            }
                            through_pair__ = map_.next_value()?;
                        }
                        GeneratedField::CableSupply => {
                            if cable_supply__.is_some() {
                                return Err(serde::de::Error::duplicate_field("cableSupply"));
                            }
                            cable_supply__ = map_.next_value()?;
                        }
                    }
                }
                Ok(PinNameVocab {
                    supply: supply__,
                    gate: gate__,
                    source: source__,
                    drain: drain__,
                    exposed_pad: exposed_pad__,
                    anode: anode__,
                    cathode: cathode__,
                    feedback: feedback__,
                    switching: switching__,
                    through_pair: through_pair__,
                    cable_supply: cable_supply__,
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.PinNameVocab", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for PinPair {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.a.is_empty() {
            len += 1;
        }
        if !self.b.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.PinPair", len)?;
        if !self.a.is_empty() {
            struct_ser.serialize_field("a", &self.a)?;
        }
        if !self.b.is_empty() {
            struct_ser.serialize_field("b", &self.b)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for PinPair {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "a",
            "b",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            A,
            B,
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
                            "a" => Ok(GeneratedField::A),
                            "b" => Ok(GeneratedField::B),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = PinPair;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.PinPair")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<PinPair, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut a__ = None;
                let mut b__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::A => {
                            if a__.is_some() {
                                return Err(serde::de::Error::duplicate_field("a"));
                            }
                            a__ = Some(map_.next_value()?);
                        }
                        GeneratedField::B => {
                            if b__.is_some() {
                                return Err(serde::de::Error::duplicate_field("b"));
                            }
                            b__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(PinPair {
                    a: a__.unwrap_or_default(),
                    b: b__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.PinPair", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for PinPairVocab {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.pairs.is_empty() {
            len += 1;
        }
        if self.replace {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.PinPairVocab", len)?;
        if !self.pairs.is_empty() {
            struct_ser.serialize_field("pairs", &self.pairs)?;
        }
        if self.replace {
            struct_ser.serialize_field("replace", &self.replace)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for PinPairVocab {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "pairs",
            "replace",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Pairs,
            Replace,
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
                            "pairs" => Ok(GeneratedField::Pairs),
                            "replace" => Ok(GeneratedField::Replace),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = PinPairVocab;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.PinPairVocab")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<PinPairVocab, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut pairs__ = None;
                let mut replace__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Pairs => {
                            if pairs__.is_some() {
                                return Err(serde::de::Error::duplicate_field("pairs"));
                            }
                            pairs__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Replace => {
                            if replace__.is_some() {
                                return Err(serde::de::Error::duplicate_field("replace"));
                            }
                            replace__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(PinPairVocab {
                    pairs: pairs__.unwrap_or_default(),
                    replace: replace__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.PinPairVocab", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for PinSelect {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.part.is_empty() {
            len += 1;
        }
        if !self.pin.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.PinSelect", len)?;
        if !self.part.is_empty() {
            struct_ser.serialize_field("part", &self.part)?;
        }
        if !self.pin.is_empty() {
            struct_ser.serialize_field("pin", &self.pin)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for PinSelect {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "part",
            "pin",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Part,
            Pin,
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
                            "part" => Ok(GeneratedField::Part),
                            "pin" => Ok(GeneratedField::Pin),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = PinSelect;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.PinSelect")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<PinSelect, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut part__ = None;
                let mut pin__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Part => {
                            if part__.is_some() {
                                return Err(serde::de::Error::duplicate_field("part"));
                            }
                            part__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Pin => {
                            if pin__.is_some() {
                                return Err(serde::de::Error::duplicate_field("pin"));
                            }
                            pin__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(PinSelect {
                    part: part__.unwrap_or_default(),
                    pin: pin__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.PinSelect", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for PowerSequence {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.name.is_empty() {
            len += 1;
        }
        if !self.relation.is_empty() {
            len += 1;
        }
        if !self.order.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.PowerSequence", len)?;
        if !self.name.is_empty() {
            struct_ser.serialize_field("name", &self.name)?;
        }
        if !self.relation.is_empty() {
            struct_ser.serialize_field("relation", &self.relation)?;
        }
        if !self.order.is_empty() {
            struct_ser.serialize_field("order", &self.order)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for PowerSequence {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "name",
            "relation",
            "order",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Name,
            Relation,
            Order,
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
                            "name" => Ok(GeneratedField::Name),
                            "relation" => Ok(GeneratedField::Relation),
                            "order" => Ok(GeneratedField::Order),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = PowerSequence;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.PowerSequence")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<PowerSequence, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut name__ = None;
                let mut relation__ = None;
                let mut order__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Name => {
                            if name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("name"));
                            }
                            name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Relation => {
                            if relation__.is_some() {
                                return Err(serde::de::Error::duplicate_field("relation"));
                            }
                            relation__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Order => {
                            if order__.is_some() {
                                return Err(serde::de::Error::duplicate_field("order"));
                            }
                            order__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(PowerSequence {
                    name: name__.unwrap_or_default(),
                    relation: relation__.unwrap_or_default(),
                    order: order__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.PowerSequence", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for SequenceStage {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.rail.is_empty() {
            len += 1;
        }
        if !self.good.is_empty() {
            len += 1;
        }
        if !self.enable.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.SequenceStage", len)?;
        if !self.rail.is_empty() {
            struct_ser.serialize_field("rail", &self.rail)?;
        }
        if !self.good.is_empty() {
            struct_ser.serialize_field("good", &self.good)?;
        }
        if !self.enable.is_empty() {
            struct_ser.serialize_field("enable", &self.enable)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for SequenceStage {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "rail",
            "good",
            "enable",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Rail,
            Good,
            Enable,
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
                            "rail" => Ok(GeneratedField::Rail),
                            "good" => Ok(GeneratedField::Good),
                            "enable" => Ok(GeneratedField::Enable),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = SequenceStage;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.SequenceStage")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<SequenceStage, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut rail__ = None;
                let mut good__ = None;
                let mut enable__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Rail => {
                            if rail__.is_some() {
                                return Err(serde::de::Error::duplicate_field("rail"));
                            }
                            rail__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Good => {
                            if good__.is_some() {
                                return Err(serde::de::Error::duplicate_field("good"));
                            }
                            good__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Enable => {
                            if enable__.is_some() {
                                return Err(serde::de::Error::duplicate_field("enable"));
                            }
                            enable__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(SequenceStage {
                    rail: rail__.unwrap_or_default(),
                    good: good__.unwrap_or_default(),
                    enable: enable__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.SequenceStage", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for StrapGroup {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.name.is_empty() {
            len += 1;
        }
        if !self.device.is_empty() {
            len += 1;
        }
        if !self.nets.is_empty() {
            len += 1;
        }
        if self.value != 0 {
            len += 1;
        }
        if !self.bus.is_empty() {
            len += 1;
        }
        if !self.default.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.StrapGroup", len)?;
        if !self.name.is_empty() {
            struct_ser.serialize_field("name", &self.name)?;
        }
        if !self.device.is_empty() {
            struct_ser.serialize_field("device", &self.device)?;
        }
        if !self.nets.is_empty() {
            struct_ser.serialize_field("nets", &self.nets)?;
        }
        if self.value != 0 {
            struct_ser.serialize_field("value", &self.value)?;
        }
        if !self.bus.is_empty() {
            struct_ser.serialize_field("bus", &self.bus)?;
        }
        if !self.default.is_empty() {
            struct_ser.serialize_field("default", &self.default)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for StrapGroup {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "name",
            "device",
            "nets",
            "value",
            "bus",
            "default",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Name,
            Device,
            Nets,
            Value,
            Bus,
            Default,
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
                            "name" => Ok(GeneratedField::Name),
                            "device" => Ok(GeneratedField::Device),
                            "nets" => Ok(GeneratedField::Nets),
                            "value" => Ok(GeneratedField::Value),
                            "bus" => Ok(GeneratedField::Bus),
                            "default" => Ok(GeneratedField::Default),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = StrapGroup;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.StrapGroup")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<StrapGroup, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut name__ = None;
                let mut device__ = None;
                let mut nets__ = None;
                let mut value__ = None;
                let mut bus__ = None;
                let mut default__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Name => {
                            if name__.is_some() {
                                return Err(serde::de::Error::duplicate_field("name"));
                            }
                            name__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Device => {
                            if device__.is_some() {
                                return Err(serde::de::Error::duplicate_field("device"));
                            }
                            device__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Nets => {
                            if nets__.is_some() {
                                return Err(serde::de::Error::duplicate_field("nets"));
                            }
                            nets__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Value => {
                            if value__.is_some() {
                                return Err(serde::de::Error::duplicate_field("value"));
                            }
                            value__ = 
                                Some(map_.next_value::<::pbjson::private::NumberDeserialize<_>>()?.0)
                            ;
                        }
                        GeneratedField::Bus => {
                            if bus__.is_some() {
                                return Err(serde::de::Error::duplicate_field("bus"));
                            }
                            bus__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Default => {
                            if default__.is_some() {
                                return Err(serde::de::Error::duplicate_field("default"));
                            }
                            default__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(StrapGroup {
                    name: name__.unwrap_or_default(),
                    device: device__.unwrap_or_default(),
                    nets: nets__.unwrap_or_default(),
                    value: value__.unwrap_or_default(),
                    bus: bus__.unwrap_or_default(),
                    default: default__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.StrapGroup", FIELDS, GeneratedVisitor)
    }
}
impl serde::Serialize for VocabPatterns {
    #[allow(deprecated)]
    fn serialize<S>(&self, serializer: S) -> std::result::Result<S::Ok, S::Error>
    where
        S: serde::Serializer,
    {
        use serde::ser::SerializeStruct;
        let mut len = 0;
        if !self.patterns.is_empty() {
            len += 1;
        }
        if self.replace {
            len += 1;
        }
        if !self.exclude.is_empty() {
            len += 1;
        }
        let mut struct_ser = serializer.serialize_struct("agni.v1.config.VocabPatterns", len)?;
        if !self.patterns.is_empty() {
            struct_ser.serialize_field("patterns", &self.patterns)?;
        }
        if self.replace {
            struct_ser.serialize_field("replace", &self.replace)?;
        }
        if !self.exclude.is_empty() {
            struct_ser.serialize_field("exclude", &self.exclude)?;
        }
        struct_ser.end()
    }
}
impl<'de> serde::Deserialize<'de> for VocabPatterns {
    #[allow(deprecated)]
    fn deserialize<D>(deserializer: D) -> std::result::Result<Self, D::Error>
    where
        D: serde::Deserializer<'de>,
    {
        const FIELDS: &[&str] = &[
            "patterns",
            "replace",
            "exclude",
        ];

        #[allow(clippy::enum_variant_names)]
        enum GeneratedField {
            Patterns,
            Replace,
            Exclude,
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
                            "patterns" => Ok(GeneratedField::Patterns),
                            "replace" => Ok(GeneratedField::Replace),
                            "exclude" => Ok(GeneratedField::Exclude),
                            _ => Err(serde::de::Error::unknown_field(value, FIELDS)),
                        }
                    }
                }
                deserializer.deserialize_identifier(GeneratedVisitor)
            }
        }
        struct GeneratedVisitor;
        impl<'de> serde::de::Visitor<'de> for GeneratedVisitor {
            type Value = VocabPatterns;

            fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
                formatter.write_str("struct agni.v1.config.VocabPatterns")
            }

            fn visit_map<V>(self, mut map_: V) -> std::result::Result<VocabPatterns, V::Error>
                where
                    V: serde::de::MapAccess<'de>,
            {
                let mut patterns__ = None;
                let mut replace__ = None;
                let mut exclude__ = None;
                while let Some(k) = map_.next_key()? {
                    match k {
                        GeneratedField::Patterns => {
                            if patterns__.is_some() {
                                return Err(serde::de::Error::duplicate_field("patterns"));
                            }
                            patterns__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Replace => {
                            if replace__.is_some() {
                                return Err(serde::de::Error::duplicate_field("replace"));
                            }
                            replace__ = Some(map_.next_value()?);
                        }
                        GeneratedField::Exclude => {
                            if exclude__.is_some() {
                                return Err(serde::de::Error::duplicate_field("exclude"));
                            }
                            exclude__ = Some(map_.next_value()?);
                        }
                    }
                }
                Ok(VocabPatterns {
                    patterns: patterns__.unwrap_or_default(),
                    replace: replace__.unwrap_or_default(),
                    exclude: exclude__.unwrap_or_default(),
                })
            }
        }
        deserializer.deserialize_struct("agni.v1.config.VocabPatterns", FIELDS, GeneratedVisitor)
    }
}
