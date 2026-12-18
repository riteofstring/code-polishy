package gaterun

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestIdentityDigestBindsCommandAndEnvironmentInputs(t *testing.T) {
	input := testIdentityInput([]CommandSpec{testCommand(OrdinaryTest, "unit", "FOO")})
	input.Environment = []EnvironmentInput{{Name: "FOO", Value: "top-secret", Present: true}}
	identity, err := NewIdentity(input)
	if err != nil {
		t.Fatal(err)
	}
	digest, err := identity.Digest()
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(identity)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "top-secret") || !strings.Contains(string(encoded), ContentSHA256([]byte("top-secret"))) {
		t.Fatalf("identity exposes or omits environment fingerprint: %s", encoded)
	}
	cases := []struct {
		name   string
		mutate func(*IdentityInput)
	}{
		{name: "candidate", mutate: func(value *IdentityInput) { value.Candidate = strings.Repeat("c", 40) }},
		{name: "configuration", mutate: func(value *IdentityInput) { value.ConfigurationSHA256 = strings.Repeat("d", 64) }},
		{name: "Python reachability", mutate: func(value *IdentityInput) { value.PythonReachabilitySHA256 = strings.Repeat("a", 64) }},
		{name: "Git evidence", mutate: func(value *IdentityInput) { value.GitEvidenceSHA256 = strings.Repeat("e", 64) }},
		{name: "policy validity", mutate: func(value *IdentityInput) { value.PolicyValiditySHA256 = strings.Repeat("f", 64) }},
		{name: "environment", mutate: func(value *IdentityInput) { value.Environment[0].Value = "other" }},
		{name: "command", mutate: func(value *IdentityInput) { value.Commands[0].Argv = []string{"tool", "changed"} }},
		{name: "provider root", mutate: func(value *IdentityInput) { value.Commands[0].Root = "/sealed/pack" }},
		{name: "provider request", mutate: func(value *IdentityInput) { value.Commands[0].InputSHA256 = ContentSHA256([]byte("request")) }},
		{name: "category", mutate: func(value *IdentityInput) { value.Commands[0].Category = Check }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			changed := cloneIdentityInput(input)
			test.mutate(&changed)
			updated, err := NewIdentity(changed)
			if err != nil {
				t.Fatal(err)
			}
			updatedDigest, err := updated.Digest()
			if err != nil {
				t.Fatal(err)
			}
			if updatedDigest == digest {
				t.Fatalf("%s did not change the identity digest", test.name)
			}
		})
	}
}

func TestIdentityRequiresExactDeclaredEnvironmentValues(t *testing.T) {
	input := testIdentityInput([]CommandSpec{testCommand(OrdinaryTest, "unit", "FOO")})
	for _, environment := range [][]EnvironmentInput{
		nil,
		{{Name: "EXTRA", Value: "value", Present: true}},
		{{Name: "FOO", Value: "value", Present: true}, {Name: "FOO", Value: "other", Present: true}},
		{{Name: "FOO", Value: "value", Present: false}},
	} {
		input.Environment = environment
		if _, err := NewIdentity(input); err == nil {
			t.Fatalf("NewIdentity accepted environment %+v", environment)
		}
	}
}

func TestIdentityBindsAmbientEnvironmentSeparately(t *testing.T) {
	input := testIdentityInput([]CommandSpec{testCommand(OrdinaryTest, "unit", "FOO")})
	input.Environment = []EnvironmentInput{{Name: "FOO", Value: "declared", Present: true}}
	input.AmbientEnvironment = []EnvironmentInput{{Name: "PATH", Value: "/managed/bin", Present: true}}
	identity, err := NewIdentity(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(identity.Environment) != 1 || identity.Environment[0].Name != "FOO" || len(identity.AmbientEnvironment) != 1 || identity.AmbientEnvironment[0].Name != "PATH" {
		t.Fatalf("identity environment separation = %+v", identity)
	}
	baseline, err := identity.Digest()
	if err != nil {
		t.Fatal(err)
	}
	changed := cloneIdentityInput(input)
	changed.AmbientEnvironment[0].Value = "/other/bin"
	updated, err := NewIdentity(changed)
	if err != nil {
		t.Fatal(err)
	}
	digest, err := updated.Digest()
	if err != nil {
		t.Fatal(err)
	}
	if digest == baseline {
		t.Fatal("ambient environment did not change the identity digest")
	}
	for _, invalid := range [][]EnvironmentInput{
		{{Name: "PATH", Value: "one", Present: true}, {Name: "PATH", Value: "two", Present: true}},
		{{Name: "PATH", Value: "value", Present: false}},
	} {
		changed := cloneIdentityInput(input)
		changed.AmbientEnvironment = invalid
		if _, err := NewIdentity(changed); err == nil {
			t.Fatalf("NewIdentity accepted ambient environment %+v", invalid)
		}
	}
}

func testIdentityInput(commands []CommandSpec) IdentityInput {
	return IdentityInput{
		Gate: MergeGate, RequestedBase: "origin/main", ExactBase: strings.Repeat("a", 40), Candidate: strings.Repeat("b", 40),
		PolicyLevel: "recommended", Release: ReleaseIdentity{Version: "0.19.0", Digest: strings.Repeat("e", 64)},
		ConfigurationSHA256: strings.Repeat("f", 64), Platform: Platform{OS: "linux", Arch: "amd64"}, Commands: cloneCommands(commands),
		Environment: []EnvironmentInput{},
	}
}

func testCommand(category CommandCategory, name string, environment ...string) CommandSpec {
	return CommandSpec{
		Category: category, Scope: "module", Cost: "quick", Name: name, Argv: []string{"tool", name}, Cwd: ".",
		Provides: []string{}, Paths: []string{}, Modules: []string{"gaterun"}, RunOn: []string{"recommended"},
		Environment: append([]string{}, environment...), ExclusiveResources: []string{}, TimeoutSeconds: 60, PassFilePaths: []string{},
	}
}

func cloneIdentityInput(input IdentityInput) IdentityInput {
	input.Commands = cloneCommands(input.Commands)
	input.Environment = append([]EnvironmentInput{}, input.Environment...)
	input.AmbientEnvironment = append([]EnvironmentInput{}, input.AmbientEnvironment...)
	return input
}
