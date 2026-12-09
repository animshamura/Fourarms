# Security notes
- The JWT is stored in sessionStorage. XSS on the origin could read it; serve with a strict CSP (see frontend/nginx.conf). Moving to httpOnly cookies plus CSRF protection is a recommended hardening step.
- No MFA, refresh tokens, password reset, email verification or account lockout yet.
- Not independently security-reviewed. No compliance claims are made.
- The rate limiter is in-memory and per-instance.
