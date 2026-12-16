package handlers

import (
	"context"
	"testing"

	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/plugins/registry"
)

type fakeInfoClient struct{ name string }

func (f *fakeInfoClient) Name() string                       { return f.name }
func (f *fakeInfoClient) DisplayName() string                { return f.name }
func (f *fakeInfoClient) ConfigSchema() map[string]any       { return nil }
func (f *fakeInfoClient) Test(context.Context, []byte) error { return nil }
func (f *fakeInfoClient) Add(context.Context, []byte, *domain.Payload, domain.AddOptions) error {
	return nil
}

type fakeSelectingClient struct{ fakeInfoClient }

func (f *fakeSelectingClient) Files(context.Context, []byte, string) ([]domain.ClientFile, error) {
	return nil, nil
}
func (f *fakeSelectingClient) SkipFiles(context.Context, []byte, string, []int) error { return nil }
func (f *fakeSelectingClient) Start(context.Context, []byte, string) error            { return nil }

type fakeRenamingClient struct{ fakeSelectingClient }

func (f *fakeRenamingClient) RenameRoot(context.Context, []byte, string, string, string) error {
	return nil
}
func (f *fakeRenamingClient) Recheck(context.Context, []byte, string) error { return nil }
func (f *fakeRenamingClient) Stop(context.Context, []byte, string) error    { return nil }
func (f *fakeRenamingClient) DiskState(context.Context, []byte, string) (registry.DiskState, error) {
	return registry.DiskState{}, nil
}

// Renaming needs the client's file list too, so a client without file
// selection does not support it (issue #225).
func TestListClientInfos_SupportsRename(t *testing.T) {
	infos := listClientInfos([]registry.Client{
		&fakeRenamingClient{fakeSelectingClient{fakeInfoClient{name: "renaming"}}},
		&fakeSelectingClient{fakeInfoClient{name: "selecting"}},
		&fakeInfoClient{name: "plain"},
	})
	for i, want := range []bool{true, false, false} {
		if infos[i]["supports_rename"] != want {
			t.Errorf("%s: supports_rename = %v, want %v", infos[i]["name"], infos[i]["supports_rename"], want)
		}
	}
}

type fakeTitlingClient struct{ fakeInfoClient }

func (*fakeTitlingClient) TitlesOnAdd() {}

func TestListClientInfos_SupportsTitle(t *testing.T) {
	infos := listClientInfos([]registry.Client{
		&fakeTitlingClient{fakeInfoClient{name: "titling"}},
		&fakeInfoClient{name: "plain"},
	})
	if infos[0]["supports_title"] != true || infos[1]["supports_title"] != false {
		t.Errorf("supports_title = %v, %v; want true, false", infos[0]["supports_title"], infos[1]["supports_title"])
	}
}

func TestListClientInfos_SupportsFileSelection(t *testing.T) {
	infos := listClientInfos([]registry.Client{
		&fakeSelectingClient{fakeInfoClient{name: "selecting"}},
		&fakeInfoClient{name: "plain"},
	})
	if infos[0]["supports_file_selection"] != true {
		t.Errorf("selecting client: supports_file_selection = %v, want true", infos[0]["supports_file_selection"])
	}
	if infos[1]["supports_file_selection"] != false {
		t.Errorf("plain client: supports_file_selection = %v, want false", infos[1]["supports_file_selection"])
	}
	if infos[0]["name"] != "selecting" || infos[0]["display_name"] != "selecting" {
		t.Errorf("name fields = %v, want the plugin's names kept", infos[0])
	}
}
