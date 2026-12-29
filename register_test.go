package cursor

import (
	"errors"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/backend"
	"github.com/Herrscherd/herrscher-contracts/plugin"
)

func TestSelfRegisteredAsBackend(t *testing.T) {
	for _, p := range plugin.Default.Backends() {
		if p.Manifest.Kind == "cursor" {
			if p.Backend == nil {
				t.Fatal("registered cursor plugin has a nil backend factory")
			}
			return
		}
	}
	t.Fatal("cursor backend did not self-register into plugin.Default")
}

func TestDeclaresItCannotGate(t *testing.T) {
	for _, p := range plugin.Default.Backends() {
		if p.Manifest.Kind != "cursor" {
			continue
		}
		if p.Manifest.Capabilities.Gate != contracts.GrainNone {
			t.Fatalf("gate = %q, want none", p.Manifest.Capabilities.Gate)
		}
		if p.Manifest.Capabilities.GateWhy == "" {
			t.Fatal("cursor refuses to gate without telling the operator why")
		}
		return
	}
	t.Fatal("cursor backend did not self-register into plugin.Default")
}

func TestManifestDeclaresNoCompactor(t *testing.T) {
	if cursorPlugin(t).Manifest.Capabilities.Compactor {
		t.Fatal("cursor declares Capabilities.Compactor, but it implements no compaction")
	}
}

func TestRespondersDoNotImplementCompactor(t *testing.T) {
	if _, ok := any(&streamResponder{}).(backend.Compactor); ok {
		t.Fatal("streamResponder implements backend.Compactor, but agent offers no compaction a headless caller can drive")
	}
	if _, ok := any(&oneShotResponder{}).(backend.Compactor); ok {
		t.Fatal("oneShotResponder implements backend.Compactor, but agent offers no compaction a headless caller can drive")
	}
}

func cursorPlugin(t *testing.T) plugin.Plugin {
	t.Helper()
	plugins := plugin.Default.Backends()
	for index := range plugins {
		if plugins[index].Manifest.Kind == "cursor" {
			return plugins[index]
		}
	}
	t.Fatal("cursor backend did not self-register into plugin.Default")
	return plugin.Plugin{}
}

func TestManifestDeclaresEverySettingTheFactoryReads(t *testing.T) {
	declared := make(map[string]bool)
	for _, setting := range cursorPlugin(t).Manifest.Config {
		declared[setting.Key] = true
	}
	for _, key := range []string{"cmd", "model", "stream", "dir", "kind", "resume"} {
		if !declared[key] {
			t.Errorf("setting %q is read by the factory but not declared in the manifest", key)
		}
	}
}

func TestStreamSetting(t *testing.T) {
	for _, tc := range []struct {
		name    string
		value   string
		want    bool
		wantErr bool
	}{
		{name: "absent", value: "", want: true},
		{name: "false", value: "false", want: false},
		{name: "zero", value: "0", want: false},
		{name: "off", value: "off", want: false},
		{name: "upper off", value: "OFF", want: false},
		{name: "upper false", value: "FALSE", want: false},
		{name: "padded false", value: " false ", want: false},
		{name: "true", value: "true", want: true},
		{name: "one", value: "1", want: true},
		{name: "garbage", value: "yes-please", wantErr: true},
		{name: "no is not a value", value: "no", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := contracts.PluginConfig{Settings: map[string]string{"stream": tc.value}}
			got, err := streamSetting(cfg)
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidSetting) {
					t.Fatalf("streamSetting(%q) error = %v, want ErrInvalidSetting", tc.value, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("streamSetting(%q): %v", tc.value, err)
			}
			if got != tc.want {
				t.Fatalf("streamSetting(%q) = %v, want %v", tc.value, got, tc.want)
			}
		})
	}
}

func responderKind(engine backend.Backend) string {
	switch engine.(type) {
	case *streamResponder:
		return "stream"
	case *oneShotResponder:
		return "oneshot"
	}
	return "other"
}

func TestRegisteredFactoryReadsSettings(t *testing.T) {
	declaration := cursorPlugin(t)
	for _, tc := range []struct {
		name          string
		settings      map[string]string
		wantResponder string
		wantErr       error
		wantUnknown   bool
	}{
		{name: "default is stream", settings: make(map[string]string), wantResponder: "stream"},
		{name: "stream off is oneshot", settings: map[string]string{"stream": "off"}, wantResponder: "oneshot"},
		{name: "kind wins over stream", settings: map[string]string{"kind": "stream", "stream": "off"}, wantResponder: "stream"},
		{name: "unreadable stream fails", settings: map[string]string{"stream": "garbage"}, wantErr: ErrInvalidSetting},
		{name: "unknown kind fails", settings: map[string]string{"kind": "batch"}, wantErr: ErrInvalidSetting, wantUnknown: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkRegisteredFactory(t, declaration, tc.settings, tc.wantResponder, tc.wantErr, tc.wantUnknown)
		})
	}
}

func checkRegisteredFactory(t *testing.T, declaration plugin.Plugin, settings map[string]string, wantResponder string, wantErr error, wantUnknown bool) {
	t.Helper()
	engine, err := declaration.Backend(t.Context(), contracts.PluginConfig{Settings: settings})
	if wantErr != nil && !errors.Is(err, wantErr) {
		t.Fatalf("factory error = %v, want %v", err, wantErr)
	}
	if wantUnknown {
		if _, ok := errors.AsType[*UnknownBackendKindError](err); !ok {
			t.Fatalf("factory error = %v, want an unknown backend kind error", err)
		}
	}
	if wantErr != nil {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if got := responderKind(engine); got != wantResponder {
		t.Fatalf("responder = %s, want %s", got, wantResponder)
	}
}

func TestRegisteredFactoryRunsTheConfiguredCommand(t *testing.T) {
	stub := writeStubScript(t, `cat > /dev/null
printf '{"type":"result","subtype":"success","result":"from the configured command"}\n'`)
	engine, err := cursorPlugin(t).Backend(t.Context(), contracts.PluginConfig{Settings: map[string]string{
		"cmd":    stub,
		"stream": "off",
	}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := engine.Respond(t.Context(), contracts.Prompt{Content: "hi"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != "from the configured command" {
		t.Fatalf("Respond = %q, want the stub's result", got)
	}
}

func TestRegisteredFactoryThreadsTheResumeSetting(t *testing.T) {
	engine, err := cursorPlugin(t).Backend(t.Context(), contracts.PluginConfig{Settings: map[string]string{
		"resume": "sess-5",
	}})
	if err != nil {
		t.Fatal(err)
	}
	resumable, ok := engine.(backend.ResumeAware)
	if !ok {
		t.Fatalf("backend is %T, want a resume aware backend", engine)
	}
	if got := resumable.ResumeToken(); got != "sess-5" {
		t.Fatalf("ResumeToken = %q, want sess-5", got)
	}
}

func TestManifestDeclaresDisplayIdentity(t *testing.T) {
	for _, p := range plugin.Default.Backends() {
		if p.Manifest.Kind != "cursor" {
			continue
		}
		if p.Manifest.DisplayName != "Cursor" || p.Manifest.Logo != "cursor" {
			t.Fatalf("display identity = %q/%q, want Cursor/cursor", p.Manifest.DisplayName, p.Manifest.Logo)
		}
		return
	}
	t.Fatal("cursor did not self-register into plugin.Default")
}
