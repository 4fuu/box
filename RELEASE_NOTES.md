## QUIC certificates

- New servers now generate a self-signed RSA-4096 QUIC certificate on first start instead of an ECDSA P-256 certificate.
- Existing `quic.pem` files are loaded unchanged. Replacing a certificate changes its pinned fingerprint, so every joined computer must be updated before it can reconnect.
