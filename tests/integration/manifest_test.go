// Manifest fixture tests (#36): ops-probes.json is the
// shared manifest fixture. It must declare this repo and
// validate against schema/ops-probes.schema.json.
package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// opsManifestRepo is the repo name the manifest must declare.
const opsManifestRepo = "zamok.cmoka"

// manifestTopKeys are the only allowed manifest top-level keys
// (schema: additionalProperties false).
var manifestTopKeys = []string{"schemaVersion", "repo", "probes", "instructions"}

func TestFixture_OpsProbesManifest(t *testing.T) {
	t.Parallel()

	root := filepath.Join("..", "..")
	data, err := os.ReadFile(filepath.Join(root, "ops-probes.json"))
	if err != nil {
		t.Fatal(err)
	}
	schemaData, err := os.ReadFile(
		filepath.Join(root, "schema", "ops-probes.schema.json"))
	if err != nil {
		t.Fatal(err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("manifest JSON: %v", err)
	}
	var schema map[string]any
	if err := json.Unmarshal(schemaData, &schema); err != nil {
		t.Fatalf("schema JSON: %v", err)
	}

	// No unknown top-level keys.
	for key := range raw {
		if !slices.Contains(manifestTopKeys, key) {
			t.Fatalf("unknown manifest key %q", key)
		}
	}

	props := schema["properties"].(map[string]any)

	// schemaVersion must be inside the schema enum.
	var version int
	if err := json.Unmarshal(raw["schemaVersion"], &version); err != nil {
		t.Fatalf("schemaVersion: %v", err)
	}
	versionEnum := toFloats(props["schemaVersion"].(map[string]any)["enum"])
	if !slices.Contains(versionEnum, float64(version)) {
		t.Fatalf("schemaVersion %d not in enum %v", version, versionEnum)
	}

	// repo must name this repo and match the schema pattern.
	var repo string
	if err := json.Unmarshal(raw["repo"], &repo); err != nil {
		t.Fatalf("repo: %v", err)
	}
	if repo != opsManifestRepo {
		t.Fatalf("manifest repo %q, want %q (#36)", repo, opsManifestRepo)
	}
	repoPattern := props["repo"].(map[string]any)["pattern"].(string)
	if !regexp.MustCompile(repoPattern).MatchString(repo) {
		t.Fatalf("repo %q fails schema pattern %s", repo, repoPattern)
	}

	// probes: required and non-empty.
	probesProp := props["probes"].(map[string]any)
	minItems := int(probesProp["minItems"].(float64))
	var probes []map[string]any
	if err := json.Unmarshal(raw["probes"], &probes); err != nil {
		t.Fatalf("probes: %v", err)
	}
	if len(probes) < minItems {
		t.Fatalf("probes count %d, want >= %d", len(probes), minItems)
	}

	defs := schema["$defs"].(map[string]any)
	probe := defs["probe"].(map[string]any)
	probeProps := probe["properties"].(map[string]any)
	idPattern := defs["probeId"].(map[string]any)["pattern"].(string)
	cmdPattern := probeProps["command"].(map[string]any)["pattern"].(string)
	hostEnum := toStrings(probeProps["host"].(map[string]any)["enum"])
	artifactsProp := probeProps["artifacts"].(map[string]any)
	items := artifactsProp["items"].(map[string]any)
	artifactPattern := items["pattern"].(string)
	timeout := probeProps["timeout"].(map[string]any)
	minTimeout := timeout["minimum"].(float64)
	maxTimeout := timeout["maximum"].(float64)

	for i, p := range probes {
		for _, key := range toStrings(probe["required"]) {
			if _, ok := p[key]; !ok {
				t.Fatalf("probe %d: missing required key %q", i, key)
			}
		}
		id := p["id"].(string)
		if !regexp.MustCompile(idPattern).MatchString(id) {
			t.Fatalf("probe %d: id %q fails schema pattern", i, id)
		}
		cmd := p["command"].(string)
		if !regexp.MustCompile(cmdPattern).MatchString(cmd) {
			t.Fatalf("probe %d: command %q fails schema pattern", i, cmd)
		}
		if !slices.Contains(hostEnum, p["host"].(string)) {
			t.Fatalf("probe %d: host %v not in enum", i, p["host"])
		}
		probeTimeout := p["timeout"].(float64)
		if probeTimeout < minTimeout || probeTimeout > maxTimeout {
			t.Fatalf("probe %d: timeout %v out of range", i, probeTimeout)
		}
		for _, artifact := range toStrings(p["artifacts"]) {
			if !regexp.MustCompile(artifactPattern).MatchString(artifact) {
				t.Fatalf("probe %d: artifact %q fails schema pattern", i, artifact)
			}
			if strings.Contains(artifact, "..") {
				t.Fatalf("probe %d: artifact %q escapes tmp/ops", i, artifact)
			}
		}
	}

	// oneOf: version 2 forbids instructions, version 3 requires them.
	_, hasInstructions := raw["instructions"]
	if version == 2 && hasInstructions {
		t.Fatal("schemaVersion 2 must not carry instructions")
	}
	if version == 3 && !hasInstructions {
		t.Fatal("schemaVersion 3 must carry instructions")
	}
}

func toFloats(v any) []float64 {
	src := v.([]any)
	out := make([]float64, 0, len(src))
	for _, x := range src {
		out = append(out, x.(float64))
	}
	return out
}

func toStrings(v any) []string {
	src := v.([]any)
	out := make([]string, 0, len(src))
	for _, x := range src {
		out = append(out, x.(string))
	}
	return out
}
