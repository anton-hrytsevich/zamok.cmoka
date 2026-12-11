// Package policy defines the TOML policy model for
// authorization grants and endpoint configuration.
package policy

// ---------- policy.toml ----------

type Policy struct {
	ReleaseEpoch int       `toml:"release_epoch"`
	Bindings     []Binding `toml:"binding"`
}

type Binding struct {
	UID     uint32   `toml:"uid"`
	Service string   `toml:"service"`
	Allow   []Allow  `toml:"allow"`
	Deny    []string `toml:"deny"`
}

type Allow struct {
	Operation string `toml:"operation"`
	SecretID  string `toml:"secret_id,omitempty"`
}

// ---------- endpoints.toml ----------

type EndpointConfig struct {
	ID                  string `toml:"id"`
	Address             string `toml:"address"`
	Port                int    `toml:"port"`
	TLS                 bool   `toml:"tls"`
	ExpectedFingerprint string `toml:"expected_fingerprint,omitempty"`
}

type Endpoints struct {
	Endpoint []EndpointConfig `toml:"endpoint"`
}
