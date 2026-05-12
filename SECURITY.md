# Security Policy

## Supported versions

Only the latest release of AB-Controller receives security fixes.

## Reporting a vulnerability

**Do not report security vulnerabilities through public GitHub issues.**

Please report vulnerabilities by emailing: **security@[placeholder — to be configured]**

Include as much of the following as possible:

- Description of the vulnerability and its potential impact
- Steps to reproduce or proof-of-concept
- Affected versions
- Any suggested mitigations

## Response timeline

| Milestone | Target |
|---|---|
| Acknowledgement | Within 72 hours |
| Triage and severity assessment | Within 7 days |
| Fix and coordinated disclosure | Depends on severity and complexity |

We follow coordinated disclosure. We ask that you give us reasonable time to address the issue before any public disclosure.

## Scope

In scope:

- Authentication and session handling
- Authorization and access control bypasses
- Injection vulnerabilities (SQL, command, template)
- Credential or secret exposure
- Audit log tampering
- Any vulnerability that could allow unauthorized access to ABM credentials or device data

Out of scope:

- Vulnerabilities in third-party dependencies (report those upstream; we track them via `govulncheck`)
- Issues requiring physical access to the server
- Social engineering

## GitHub Security Advisories

We use [GitHub Security Advisories](https://github.com/Securesein/AB-Controller/security/advisories) to manage and disclose vulnerabilities after they are fixed.

## Attribution

We will credit reporters in the security advisory unless they prefer to remain anonymous.
