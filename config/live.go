package config

import (
	"context"
	"log/slog"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Live publishes complete, validated snapshots. Readers never access Viper.
type Live struct {
	current atomic.Pointer[Settings]
}

func (l *Live) Current() Settings { return *l.current.Load() }

func Open(ctx context.Context, path string) (*Live, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	// Watch the directory so an editor replacing the file does not lose the watch.
	if err := w.Add(filepath.Dir(path)); err != nil {
		w.Close()
		return nil, err
	}
	initial, err := Load(path)
	if err != nil {
		w.Close()
		return nil, err
	}
	l := &Live{}
	l.current.Store(&initial)
	go l.watch(ctx, w, path)
	return l, nil
}

func (l *Live) watch(ctx context.Context, w *fsnotify.Watcher, path string) {
	defer w.Close()
	var changes <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case err, ok := <-w.Errors:
			if !ok {
				return
			}
			slog.Error("Configuration watcher failed", "error", err)
		case event, ok := <-w.Events:
			if !ok {
				return
			}
			if event.Name == path && event.Op&(fsnotify.Create|fsnotify.Write|fsnotify.Rename|fsnotify.Remove) != 0 {
				changes = time.After(75 * time.Millisecond)
			}
		case <-changes:
			changes = nil
			next, err := Load(path)
			if err != nil {
				slog.Error("Configuration rejected; keeping previous settings", "error", err)
				continue
			}
			old := l.Current()
			if next.DatabaseURL != old.DatabaseURL || next.HTTP.Addr != old.HTTP.Addr {
				slog.Warn("Database or HTTP address changed; restart required")
				next.DatabaseURL = old.DatabaseURL
				next.HTTP.Addr = old.HTTP.Addr
			}
			l.current.Store(&next)
			slog.Info("configuration reloaded")
		}
	}
}
