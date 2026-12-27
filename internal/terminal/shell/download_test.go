package shell

import (
	"context"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/dispatcher"
	"github.com/DevSoft-LK/sorty-cli/internal/command/handlers"
	"github.com/DevSoft-LK/sorty-cli/internal/command/registry"
	"github.com/DevSoft-LK/sorty-cli/internal/storage/sqlite"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func TestDownloadWave(t *testing.T) {
	for phase := 0; phase < 12; phase++ {
		frame := downloadWave(40, phase)
		require.Equal(t, 40, ansi.StringWidth(frame))
		require.NotEqual(t, frame, downloadWave(40, phase+1))
		require.Equal(t, frame, downloadWave(40, phase+12))
		require.Equal(t, []rune(frame)[:39], []rune(downloadWave(40, phase+2))[1:])
	}
}

func TestSimulatedDownload(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("SORTY_REDUCE_MOTION", "")
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "download.db"))
	require.NoError(t, err)
	defer db.Close()
	store, err := sqlite.Initialize(ctx, db)
	require.NoError(t, err)
	reg := registry.New()
	require.NoError(t, handlers.RegisterFilesystem(reg, store))
	d := dispatcher.New(reg)
	for _, bad := range []string{"download", "download a b", "download ../bad", "download https://example.com", "download beach.PNG", "download NUL"} {
		require.Equal(t, command.StatusError, d.Execute(ctx, bad).Status, bad)
	}
	w := newWelcomeModel(NewModel(d))
	model := func() Model { return w.Model.(Model) }
	send := func(msg tea.Msg) { next, _ := w.Update(msg); w = next.(welcomeModel) }
	start := func() {
		m := model()
		m.input.SetValue(`download "My Notes.pdf"`)
		w.Model = m
		send(tea.KeyPressMsg{Code: tea.KeyEnter})
		require.NotNil(t, model().download)
	}
	send(tea.WindowSizeMsg{Width: 80, Height: 24})
	start()
	require.Equal(t, moxyLift, w.moxy.pose())
	old := model().download
	send(tea.KeyPressMsg{Code: tea.KeyEsc})
	require.Equal(t, command.StatusCancelled, model().lastStatus)
	start()
	send(downloadTick{old, 1})
	require.Zero(t, model().progress)
	job := model().download
	for i := 1; i < downloadSteps; i++ {
		send(downloadTick{job, i})
	}
	require.Contains(t, ansi.Strip(w.View().Content), "96%")
	for _, width := range []int{8, 22, 80} {
		send(tea.WindowSizeMsg{Width: width, Height: 24})
		require.Less(t, ansi.StringWidth(model().downloadBar()), width)
	}
	const target = "/Downloads/My Notes.pdf"
	_, err = store.Stat(ctx, target)
	require.Error(t, err)
	send(downloadTick{job, downloadSteps})
	require.Nil(t, model().download)
	require.Equal(t, moxyThumb, w.moxy.pose())
	require.Equal(t, command.StatusSuccess, model().lastStatus)
	require.Contains(t, ansi.Strip(w.View().Content), "100%")
	require.NotContains(t, model().output.Content(), "96%")
	m := model()
	require.True(t, m.input.Focused())
	data, err := store.ReadFile(ctx, target)
	require.NoError(t, err)
	require.Contains(t, string(data), "My Notes.pdf")
	r := d.Execute(ctx, "download late.txt")
	require.NotNil(t, r.Download)
	_, err = store.CreateFile(ctx, "/Downloads/LATE.txt", []byte("keep"))
	require.NoError(t, err)
	require.Equal(t, command.StatusError, r.Download.Finish(ctx).Status)
	data, err = store.ReadFile(ctx, "/Downloads/late.txt")
	require.NoError(t, err)
	require.Equal(t, "keep", string(data))
}
