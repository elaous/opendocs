//go:build js && wasm

package main

import (
	"context"
	"errors"
	"sync"
	"syscall/js"

	"github.com/elaous/gojiberry/components"
	"github.com/elaous/gojiberry/docstore"
	"github.com/elaous/gojiberry/saver"
	"github.com/elaous/xango"
)

type folderUI struct {
	deps   folderDeps
	folder folderState // the folder on this computer, a save target
}

type folderDeps struct {
	Saver func() *saver.Session
}

func newFolderUI(deps folderDeps) *folderUI { return &folderUI{deps: deps} }

// folderKey is where the chosen folder's handle is remembered in IndexedDB.
const folderKey = "showcase"

// folderState is the "Folder on this computer" target: the browser lets the page write a folder
// the person chose, and may ask for a click to allow it again after a restart.
type folderState struct {
	mu      sync.Mutex
	state   string // components.FolderNone, FolderReady or FolderReconnect
	name    string
	adapter *docstore.FileSystemAdapter
	gen     int // bumped by every choice the person makes, so a slower restore knows it is stale
}

func (f *folderState) get() (state, name string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.state == "" {
		return components.FolderNone, ""
	}
	return f.state, f.name
}

// bump records that the person has decided something about the folder, and returns the new
// generation.
func (f *folderState) bump() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.gen++
	return f.gen
}

// lapseAdapter is the folder as the saver sees it: when the browser refuses access (the
// permission lapsed mid-session) the folder is taken out of use and the picker offers Reconnect.
type lapseAdapter struct {
	*docstore.FileSystemAdapter
	lapsed func(error)
}

func (l lapseAdapter) check(err error) error {
	if errors.Is(err, docstore.ErrPermission) {
		l.lapsed(err)
	}
	return err
}

func (l lapseAdapter) Save(ctx context.Context, id string, data []byte) error {
	return l.check(l.FileSystemAdapter.Save(ctx, id, data))
}

func (l lapseAdapter) SaveIf(ctx context.Context, id string, data []byte, prev string) error {
	return l.check(l.FileSystemAdapter.SaveIf(ctx, id, data, prev))
}

func (l lapseAdapter) Load(ctx context.Context, id string) (docstore.Document, error) {
	d, err := l.FileSystemAdapter.Load(ctx, id)
	return d, l.check(err)
}

func (l lapseAdapter) List(ctx context.Context) ([]docstore.Meta, error) {
	m, err := l.FileSystemAdapter.List(ctx)
	return m, l.check(err)
}

func (l lapseAdapter) Delete(ctx context.Context, id string) error {
	return l.check(l.FileSystemAdapter.Delete(ctx, id))
}

func (fu *folderUI) folderTarget(a *docstore.FileSystemAdapter) saver.Target {
	return saver.Target{Name: "folder", Label: "Folder: " + a.Name(), Adapter: lapseAdapter{a, func(error) { fu.folderLapsed(a) }}}
}

// folderLapsed is called when the folder refuses a read or write: it stops being a target
// (the document stays where it is) and the picker shows Reconnect folder.
func (fu *folderUI) folderLapsed(a *docstore.FileSystemAdapter) {
	fu.folder.mu.Lock()
	if fu.folder.adapter != a || fu.folder.state != components.FolderReady {
		fu.folder.mu.Unlock()
		return
	}
	fu.folder.state = components.FolderReconnect
	fu.folder.gen++
	fu.folder.mu.Unlock()
	// Not on the goroutine of the operation that failed, which holds the session's lock.
	fu.deps.Saver().Pending.Run(func(ctx context.Context) error {
		// The folder stops being a target even if switching to the browser fails; the error
		// is still surfaced.
		var err error
		if t, _ := fu.deps.Saver().Where(); t == "folder" {
			err = fu.deps.Saver().SetTarget(ctx, "browser")
		}
		fu.deps.Saver().Saver.RemoveTarget("folder")
		return err
	})
}

// useFolder makes the folder a target of the saver and selects it. The folder is Ready only
// once the saver has accepted it.
func (fu *folderUI) useFolder(ctx context.Context, a *docstore.FileSystemAdapter) error {
	fu.deps.Saver().Saver.AddTarget(fu.folderTarget(a))
	if err := fu.deps.Saver().SetTarget(ctx, "folder"); err != nil {
		fu.deps.Saver().Saver.RemoveTarget("folder")
		return err
	}
	fu.folder.mu.Lock()
	fu.folder.state, fu.folder.name, fu.folder.adapter = components.FolderReady, a.Name(), a
	fu.folder.mu.Unlock()
	return nil
}

const lastTargetKey = "showcase:last-target"

// rememberTarget keeps the target in use, so a later visit can go back to the folder.
func rememberTarget(name string) {
	defer func() { _ = recover() }()
	js.Global().Get("localStorage").Call("setItem", lastTargetKey, name)
}

func lastTarget() (name string) {
	defer func() {
		if recover() != nil {
			name = ""
		}
	}()
	v := js.Global().Get("localStorage").Call("getItem", lastTargetKey)
	if v.IsNull() || v.IsUndefined() {
		return ""
	}
	return v.String()
}

// restoreFolder looks for the folder chosen in an earlier visit: if the browser still allows
// it, it is a target again (and the one in use if it was when the page was last closed); if it
// wants a click, the picker offers "Reconnect folder". If the person chooses, reconnects or
// stops using a folder before this finishes, what it found is dropped.
func (fu *folderUI) restoreFolder() {
	if !docstore.FileSystemSupported() {
		return
	}
	gen := fu.folder.bump()
	wasFolder := lastTarget() == "folder"
	go func() {
		ctx := context.Background()
		a, ok, err := docstore.RestoreFolder(ctx, folderKey)
		if err != nil || !ok {
			return
		}
		granted := a.Permission(ctx) == "granted"
		fu.folder.mu.Lock()
		if fu.folder.gen != gen {
			fu.folder.mu.Unlock()
			return
		}
		fu.folder.name, fu.folder.adapter = a.Name(), a
		if granted {
			fu.folder.state = components.FolderReady
			fu.deps.Saver().Saver.AddTarget(fu.folderTarget(a))
		} else {
			fu.folder.state = components.FolderReconnect
		}
		fu.folder.mu.Unlock()
		if granted && wasFolder {
			fu.deps.Saver().Pending.Run(func(ctx context.Context) error {
				fu.folder.mu.Lock()
				stale := fu.folder.gen != gen
				fu.folder.mu.Unlock()
				if stale {
					return nil
				}
				return fu.deps.Saver().SetTarget(ctx, "folder")
			})
		}
		if fu.deps.Saver().OnChange != nil {
			fu.deps.Saver().OnChange()
		}
	}()
}

func (fu *folderUI) chooseFolder() {
	fu.folder.bump()
	fu.deps.Saver().Pending.Run(func(ctx context.Context) error {
		a, err := docstore.PickFolder(ctx)
		if errors.Is(err, docstore.ErrPickCancelled) {
			return nil
		}
		if err != nil {
			return err
		}
		fu.folder.bump()
		// A folder that cannot be remembered still works for this visit.
		if err := a.Remember(ctx, folderKey); err != nil {
			js.Global().Get("console").Call("warn", "the folder will not be remembered: "+err.Error())
		}
		if err := fu.useFolder(ctx, a); err != nil {
			return err
		}
		return fu.deps.Saver().Refresh(ctx)
	})
}

func (fu *folderUI) reconnectFolder() {
	fu.folder.bump()
	fu.deps.Saver().Pending.Run(func(ctx context.Context) error {
		fu.folder.mu.Lock()
		a := fu.folder.adapter
		fu.folder.mu.Unlock()
		if a == nil {
			return nil
		}
		granted, err := a.Request(ctx)
		if err != nil {
			return err
		}
		if !granted {
			return errors.New("the browser did not allow the folder")
		}
		if err := fu.useFolder(ctx, a); err != nil {
			return err
		}
		return fu.deps.Saver().Refresh(ctx)
	})
}

func (fu *folderUI) forgetFolder() {
	fu.folder.bump()
	fu.deps.Saver().Pending.Run(func(ctx context.Context) error {
		// Forgetting goes ahead even if switching to the browser fails; the error is still
		// surfaced.
		var setErr error
		if t, _ := fu.deps.Saver().Where(); t == "folder" {
			setErr = fu.deps.Saver().SetTarget(ctx, "browser")
		}
		fu.deps.Saver().Saver.RemoveTarget("folder")
		_ = docstore.ForgetFolder(ctx, folderKey)
		fu.folder.mu.Lock()
		fu.folder.state, fu.folder.name, fu.folder.adapter = components.FolderNone, "", nil
		fu.folder.mu.Unlock()
		if err := fu.deps.Saver().Refresh(ctx); err != nil && setErr == nil {
			return err
		}
		return setErr
	})
}

// folderPanel is the folder control above the save form.
func (fu *folderUI) folderPanel() xango.Node {
	state, name := fu.folder.get()
	return components.FolderPicker(components.FolderPickerProps{
		Supported: docstore.FileSystemSupported(), State: state, Name: name,
		OnChoose: fu.chooseFolder, OnReconnect: fu.reconnectFolder, OnForget: fu.forgetFolder,
		Disabled: fu.deps.Saver().Pending.Busy(),
	})
}
