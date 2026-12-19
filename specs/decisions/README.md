# Architecture Decision Records

Short, immutable records of decisions with lasting consequences.
Numbered `NNNN-kebab-title.md`; never edit a decision after acceptance — supersede it.

| ADR | Title | Status |
|-----|-------|--------|
| [0001](0001-modular-schema-owning-exporter.md) | omnistat is a modular, schema-owning exporter, not a blueprint client | accepted |
| [0002](0002-bind-via-attribute-side-patch.md) | Bind existing attributes with attribute-side PATCH | accepted |
| [0003](0003-additive-only-api-interface.md) | The core's API interface has no destructive methods | accepted |
| [0004](0004-identity-derivation.md) | Host identity is HMAC-SHA256 of the OS machine id under a fixed key | accepted |
| [0005](0005-core-owns-the-clock.md) | The core owns the clock; providers are on-demand collect functions | accepted |
| [0006](0006-rate-providers-keep-their-previous-reading.md) | Rate providers keep their previous reading and prime themselves | accepted |
| [0007](0007-platform-gating-declares-schema-everywhere.md) | Platform support is declared per attribute; the schema is declared everywhere | accepted |
| [0008](0008-gopsutil-as-the-host-reading-source.md) | Host readings come from gopsutil, not from hand-written per-OS sources | accepted |
| [0009](0009-host-readings-live-in-one-core-package.md) | Host readings live in one core package | accepted |
| [0010](0010-windows-is-a-supported-platform.md) | Windows is a supported platform | accepted |
| [0011](0011-windows-service-security-model.md) | The Windows service's security model | accepted |
| [0012](0012-linux-service-security-model.md) | The Linux service's security model | accepted |
| [0013](0013-self-upgrade-trust-model.md) | Where `omnistat upgrade` gets a binary, and what it trusts | accepted |
| [0014](0014-entities-are-identified-by-external-key.md) | Entities are identified by the platform's external key; modules may own entities | accepted |
| [0015](0015-providers-may-query-a-local-information-service.md) | A provider may query a local information service | accepted |
| [0016](0016-the-shared-omnismith-layer-lives-in-go-kit.md) | The shared Omnismith layer lives in go-kit | accepted |

Start from `../templates/adr.md`.
