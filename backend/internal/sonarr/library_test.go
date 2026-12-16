package sonarr

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/artyomsv/marauder/backend/internal/crypto"
	"github.com/artyomsv/marauder/backend/internal/domain"
)

type fakeLibraryInstances struct {
	list []domain.SonarrInstance
	err  error
}

func (f fakeLibraryInstances) ListEnabled(context.Context, *crypto.MasterKey) ([]domain.SonarrInstance, error) {
	return f.list, f.err
}

// libraryServer answers /series like Sonarr: all series, or the one asked for.
func libraryServer(t *testing.T, list ...*Series) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v3/parse" {
			_ = json.NewEncoder(w).Encode(ParseResult{Series: list[0], Episode: &ParsedEpisode{SeasonNumber: 4, EpisodeNumbers: []int{1, 2, 3}}})
			return
		}
		_ = json.NewEncoder(w).Encode(list)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func testLibrary(admin uuid.UUID, list ...domain.SonarrInstance) *Library {
	return NewLibrary(zerolog.Nop(), nil, fakeLibraryInstances{list: list}, fakeAdmin{id: admin})
}

func TestLibrary_List_OnlyOwnInstances(t *testing.T) {
	user, stranger := uuid.New(), uuid.New()
	srv := libraryServer(t, testSeries(1, 100, "test b"), testSeries(2, 200, "TEST A"), testSeries(3, 0, "no TVDB id"))
	down := httptest.NewServer(http.NotFoundHandler())
	down.Close()
	mine, broken := baseInstance(srv.URL, user), baseInstance(down.URL, user)
	noOwner, noKey := baseInstance(srv.URL, user), baseInstance(srv.URL, user)
	noOwner.OwnerUserID, noKey.APIKey = nil, ""
	lib := testLibrary(stranger, mine, baseInstance(srv.URL, stranger), broken, noOwner, noKey)

	got, err := lib.List(context.Background(), user)
	if err != nil || len(got) != 2 {
		t.Fatalf("List = %+v, %v; want my two instances", got, err)
	}
	if got[0].InstanceID != mine.ID || got[0].Unreachable || len(got[0].Series) != 2 ||
		got[0].Series[0].Title != "TEST A" || got[0].Series[1].Title != "test b" {
		t.Errorf("first = %+v, want both series by title", got[0])
	}
	if got[1].InstanceID != broken.ID || !got[1].Unreachable {
		t.Errorf("second = %+v, want it marked unreachable", got[1])
	}

	// An instance without an owner belongs to the first admin.
	if got, err := lib.List(context.Background(), stranger); err != nil || len(got) != 2 || got[1].InstanceID != noOwner.ID {
		t.Errorf("the first admin sees %+v, %v", got, err)
	}
	if _, err := NewLibrary(zerolog.Nop(), nil, fakeLibraryInstances{err: errors.New("db down")}, fakeAdmin{}).List(context.Background(), user); err == nil {
		t.Error("a failed read looks like an empty list")
	}
}

func TestLibrary_Find(t *testing.T) {
	user := uuid.New()
	srv := libraryServer(t, testSeries(7, 700, "TEST Show"))
	mine, foreign := baseInstance(srv.URL, user), baseInstance(srv.URL, uuid.New())
	lib := testLibrary(uuid.New(), mine, foreign)
	for name, tc := range map[string]struct {
		instance uuid.UUID
		tvdbID   int
		want     error
	}{
		"found":              {mine.ID, 700, nil},
		"another user's":     {foreign.ID, 700, ErrUnknownInstance},
		"unknown instance":   {uuid.New(), 700, ErrUnknownInstance},
		"not in the library": {mine.ID, 701, ErrUnknownSeries},
	} {
		series, err := lib.Find(context.Background(), user, tc.instance, tc.tvdbID)
		if !errors.Is(err, tc.want) || (err == nil && series.ID != 7) {
			t.Errorf("%s: %+v, %v; want %v", name, series, err, tc.want)
		}
	}
}

func TestLibrary_Preview(t *testing.T) {
	user := uuid.New()
	show := testSeries(7, 700, "TEST Show")
	show.SeriesType = "standard" // the only numbering that gets a name
	srv := libraryServer(t, show)
	mine := baseInstance(srv.URL, user)
	lib := testLibrary(uuid.New(), mine)
	series, got, err := lib.Preview(context.Background(), user, mine.ID, 700, TitleRequest{
		ClientCanName: true, Files: []domain.TorrentFile{{Path: "S04E01.mkv"}, {Path: "S04E03.mkv"}},
	})
	if err != nil || series.TVDBID != 700 {
		t.Fatalf("Preview = %+v, %v", series, err)
	}
	if got.Result != TitleSet || got.Title != "TEST Show S04E01-E03" || got.Numbering != "S04E01-E03" || !got.Gaps {
		t.Errorf("preview = %+v", got)
	}
	if _, _, err := lib.Preview(context.Background(), user, uuid.New(), 700, TitleRequest{}); !errors.Is(err, ErrUnknownInstance) {
		t.Errorf("unknown instance: %v", err)
	}
}

// A failure of our own storage must not look like a Sonarr outage.
func TestLibrary_OwnFailureIsNotSonarrs(t *testing.T) {
	down := errors.New("db down")
	lib := NewLibrary(zerolog.Nop(), nil, fakeLibraryInstances{err: down}, fakeAdmin{})
	if _, err := lib.Find(context.Background(), uuid.New(), uuid.New(), 700); !errors.Is(err, ErrInstances) || !errors.Is(err, down) {
		t.Errorf("Find: %v, want ErrInstances with its cause", err)
	}

	noOwner := baseInstance("http://127.0.0.1:1", uuid.New())
	noOwner.OwnerUserID = nil
	lib = NewLibrary(zerolog.Nop(), nil, fakeLibraryInstances{list: []domain.SonarrInstance{noOwner}}, failingAdmin{down})
	if _, err := lib.List(context.Background(), uuid.New()); !errors.Is(err, ErrInstances) {
		t.Errorf("List without a known owner: %v, want ErrInstances", err)
	}
}

type failingAdmin struct{ err error }

func (f failingAdmin) GetInitialAdmin(context.Context) (*domain.User, error) { return nil, f.err }
