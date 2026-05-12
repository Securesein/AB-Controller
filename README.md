# AB-Controller

[![CI](https://github.com/Securesein/AB-Controller/actions/workflows/ci.yml/badge.svg)](https://github.com/Securesein/AB-Controller/actions/workflows/ci.yml)

Self-hosted tool for bulk operations and audit logging on Apple Business Manager (ABM). Built for IT administrators managing large Apple device fleets.

The ABM web UI offers no audit trail and makes high-volume work impractical. AB-Controller synchronizes your ABM data into a local PostgreSQL database, provides a fast bulk-search interface, and automatically logs every detected change for compliance purposes.

## Features (v0.1)

- Read-only sync with the Apple Business Manager API
- Bulk serial number lookup (up to 5,000 entries at once)
- Search, filter, and export device data to CSV and XLSX
- Automatic audit log of all detected ABM changes and user actions
- OIDC authentication (Microsoft Entra ID, Okta, Google Workspace, and any standards-compliant provider)
- Role-based access control: viewer, operator, admin
- Single binary — no runtime dependencies beyond PostgreSQL

## Documentation

- [Feature specification](docs/FEATURES.md)
- [Security specification](docs/SECURITY.md)
- [Contributing](CONTRIBUTING.md)
- [Security disclosure](SECURITY.md)

## Installation

> Installation documentation will be added when the first release is available.

## License

Copyright 2026 Sebastiaan Smits. Licensed under the [Apache License, Version 2.0](LICENSE).
