## SSH host keys

- The box server now uses an RSA-4096 SSH host key and negotiates `rsa-sha2-512` instead of Ed25519. Existing servers create and switch to the RSA key on the next start, so replace the old `ssh-ed25519` entry in `known_hosts` before connecting.
- Computer agents prefer an sshd RSA host key of at least 3072 bits and negotiate `rsa-sha2-512`; Ed25519 remains the fallback when no usable RSA host key is configured.
