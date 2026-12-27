package organization

import (
	"context"
	"errors"
	"testing"

	fs "github.com/DevSoft-LK/sorty-cli/internal/filesystem"
	"github.com/stretchr/testify/require"
)

func TestCategoryRules(t *testing.T) {
	for name, want := range map[string]string{
		".jpg": "Other", "README": "Other", "data.bin": "Other",
		"photo.JPEG": "Images", "Field Notes.PDF": "Documents",
		"song.FlAc": "Audio", "movie.webm": "Videos", "demo.tar.gz": "Archives", "main.go": "Code",
	} {
		require.Equal(t, want, Category(name), name)
	}
}

type previewStore struct {
	fs.Store
	failAt string
}

var errLookup = errors.New("lookup unavailable")

func (s previewStore) Stat(_ context.Context, name string) (fs.Node, error) {
	if name == s.failAt {
		return fs.Node{}, errLookup
	}
	if name == "/Audio" {
		return fs.Node{Name: "audio", Kind: fs.KindDirectory}, nil
	}
	if name == "/Audio/song.mp3" {
		return fs.Node{Name: "Song.MP3", Kind: fs.KindFile}, nil
	}
	return fs.Node{}, fs.NewError(fs.ErrNotFound, "lookup", name, "missing")
}

func TestPreviewRequiresCompleteLookups(t *testing.T) {
	nodes := []fs.Node{
		{Name: "audio", Kind: fs.KindDirectory},
		{Name: "song.mp3", Kind: fs.KindFile, Size: 12},
		{Name: "report.pdf", Kind: fs.KindFile, Size: 8},
	}
	require.Equal(t, &Details{Files: 2, Folders: 1, Bytes: 20, Groups: []Group{{"Audio", 1}, {"Documents", 1}}}, Inspect(nodes))
	plan, err := Preview(context.Background(), previewStore{}, "/", nodes)
	require.NoError(t, err)
	require.Equal(t, []Destination{
		{Name: "audio", Files: []Proposal{{Name: "song.mp3", Conflict: true}}},
		{Name: "Documents", New: true, Files: []Proposal{{Name: "report.pdf"}}},
	}, plan)
	for _, failAt := range []string{"/Audio", "/Audio/song.mp3", "/Documents"} {
		plan, err = Preview(context.Background(), previewStore{failAt: failAt}, "/", nodes)
		require.ErrorIs(t, err, errLookup)
		require.Nil(t, plan)
	}
}
