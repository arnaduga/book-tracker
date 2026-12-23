-- In-flight OIDC logins (authorization code + PKCE): the verifier and nonce never leave the server.
CREATE TABLE login_states (
    state       TEXT PRIMARY KEY,
    verifier    TEXT NOT NULL,
    nonce       TEXT NOT NULL,
    expires_at  TEXT NOT NULL
);
