# Security Policy

## Supported Versions

We provide security patches and vulnerability mitigations for active release branches:

| Version | Supported          | Security Updates |
| ------- | ------------------ | ---------------- |
| 2.x.x   | :white_check_mark: | Immediate SLA    |
| 1.x.x   | :white_check_mark: | Critical only    |
| < 1.0.0 | :x:                | Deprecated       |

---

## Reporting a Vulnerability

The ProMentor team takes the security of our platform, user mentorship data, and payment information seriously. If you discover a vulnerability, please report it via private disclosure rather than creating a public issue.

### Disclosure Channels
- **Email**: `security@promentor.io`
- **PGP Key**: Fingerprint `9D2A 5B4F 88C1 3E70 2A19 46B2 7C9F 112E 3B4A 89D0`
- **Security Advisory Portal**: GitHub Security Advisories for `promentor/promentor`

### Response SLAs
- **Acknowledgment**: Within **24 hours**
- **Initial Triage & Severity Assessment**: Within **72 hours**
- **Critical CVE Remediation & Patch**: Within **7 business days**
- **Coordinated Public Disclosure**: Within **30 to 90 days** following patch deployment

---

## Security Architecture & Controls

### 1. Authentication & Authorization
- **JWT (JSON Web Tokens)**: Signed with HMAC-SHA256 / RSA-256 with strict expiration, refresh rotation, and revocation blacklists stored in Redis.
- **Password Hashing**: Dual-layer salting with Argon2id / bcrypt.
- **Role-Based Access Control (RBAC)**: Fine-grained permissions distinguishing Admin, Mentor, Student, and Guest roles enforced at the HTTP handler layer.

### 2. Data Protection & Encryption
- **Data in Transit**: Enforced TLS 1.3 across all HTTP endpoints and WebSocket connections.
- **Data at Rest**: Sensitive fields (PII, tokens) encrypted using AES-256-GCM.
- **Database Safety**: Parameterized queries via GORM to strictly eliminate SQL injection vulnerabilities.

### 3. API Security & Rate Limiting
- **Rate Limiting**: Sliding window rate limits via Redis middleware on authentication and booking endpoints.
- **CORS Policies**: Explicit origin whitelisting in production environments.
- **CSRF & Security Headers**: Strict Content-Security-Policy (CSP), X-Frame-Options, X-Content-Type-Options, and HSTS.

### 4. Backup & Disaster Recovery
- Automated cryptographic snapshots (`make backup`) with secure storage and integrity validation (`make restore`).

---

## Vulnerability Bounty Program
We welcome independent security researchers. Valid vulnerabilities reported responsibly may be eligible for recognition in our Security Hall of Fame.
