//go:build js && wasm

// background.go is the browser-side half of task #82's per-page
// background image manager (#background-panel, background.go):
// the mode picker, the "Add Image" file picker (the same hidden-
// <input type=file> trick toolbar-insert-image already uses), and a
// live thumbnail list with a per-image Remove button, the same shape
// comment.go's own renderComments gives the comments sidebar.
package editor

import "github.com/elaous/gojiberry/domrt/browser"

// wireBackgroundPanel wires the toolbar's Background button, the
// panel's own close control, the mode picker, and the Add Image file
// picker.
func (ed *editor) wireBackgroundPanel() {
	ed.on("toolbar-background", "click", ed.openBackgroundPanel)
	ed.on("background-close", "click", func() {
		ed.element("background-panel").ClassListAdd("hidden")
	})
	ed.on("background-mode", "change", func() {
		ed.setBackgroundMode(ed.element("background-mode").GetValue())
	})
	backgroundInput := ed.element("background-file-input")
	ed.on("background-add", "click", func() {
		backgroundInput.Click()
	})
	ed.on("background-file-input", "change", func() {
		files := backgroundInput.AsInput().Files()
		if len(files) == 0 {
			return
		}
		ed.addBackgroundImageFile(browser.WrapFile(files[0]))
		backgroundInput.SetValue("") // so re-picking the same file fires change again
	})
}

// openBackgroundPanel loads #background-panel's own mode picker fresh
// from ed.doc (never show a stale value, the same rule every other
// panel's own open function follows) and renders the image list, then
// shows it.
func (ed *editor) openBackgroundPanel() {
	ed.element("background-mode").SetValue(ed.doc.BackgroundMode)
	releaseJSFuncs(ed.backgroundListFuncs)
	ed.backgroundListFuncs = nil
	ed.renderBackgroundImages()
	ed.element("background-panel").ClassListRemove("hidden")
}

// renderBackgroundImages rebuilds #background-list from scratch
// against ed.doc.BackgroundImages -- an empty-state message with
// nothing to list, the same posture renderOutline/renderComments'
// own empty states take. Each entry is a small thumbnail (an <img>
// pointed straight at the same data: URL the document itself stores,
// no decode/caching layer needed for a static list like this one) and
// its own Remove button.
//
// Deliberately does not release backgroundListFuncs itself: removeBtn's
// own handler below calls this synchronously from inside its own
// still-executing click -- see documentmanager.go's
// closeDocManagerMenu doc comment for the same hazard in more detail.
// openBackgroundPanel/addBackgroundImageFile release before their own
// (safe, non-reentrant -- the latter from inside its own goroutine)
// calls here instead.
func (ed *editor) renderBackgroundImages() {
	list := ed.element("background-list")
	list.SetInnerHTML("")
	if len(ed.doc.BackgroundImages) == 0 {
		empty := ed.document.CreateElement("div")
		empty.SetTextContent("No background images yet")
		empty.ClassListAdd("outline-empty")
		list.AppendChild(empty)
		return
	}
	for i, src := range ed.doc.BackgroundImages {
		i := i
		item := ed.document.CreateElement("div")
		item.ClassListAdd("background-item")

		thumbEl := ed.document.CreateElement("img")
		thumb := thumbEl.AsImage()
		thumb.SetSrc(src)
		thumbEl.ClassListAdd("background-thumb")
		item.AppendChild(thumbEl)

		removeBtn := ed.document.CreateElement("button")
		removeBtn.SetTextContent("Remove")
		removeBtn.SetAttribute("title", "Remove this background image")
		removeFn := jsFuncOf(func() {
			ed.doc.RemoveBackgroundImage(i)
			ed.renderBackgroundImages()
			ed.redraw()
			ed.save()
		})
		removeBtn.AddEventListener("click", removeFn)
		ed.backgroundListFuncs = append(ed.backgroundListFuncs, removeFn)
		item.AppendChild(removeBtn)

		list.AppendChild(item)
	}
}

// addBackgroundImageFile decodes file into a data URL and appends it to
// ed.doc.BackgroundImages -- the same off-main-goroutine ReadAsDataURL
// round trip insertImageFile's own doc comment explains, minus that
// function's natural-dimensions/BlockMeta bookkeeping: a background
// image is only ever drawn via coverFit against the page rect, so
// nothing here needs to know its size ahead of time.
func (ed *editor) addBackgroundImageFile(file browser.File) {
	go func() {
		src, err := file.ReadAsDataURL()
		if err != nil {
			return
		}
		ed.doc.AddBackgroundImage(src)
		// Safe here (unlike the removeBtn handler renderBackgroundImages'
		// own doc comment covers): this goroutine only resumes after
		// ReadAsDataURL's own await yields past whatever click started
		// it, so it's never nested inside one of backgroundListFuncs'
		// own still-executing callbacks.
		releaseJSFuncs(ed.backgroundListFuncs)
		ed.backgroundListFuncs = nil
		ed.renderBackgroundImages()
		ed.redraw()
		ed.save()
	}()
}

// setBackgroundMode applies #background-mode's own picked value to the
// document and redraws -- the change handler's entire job, same shape
// toolbar-float/toolbar-wrap's own change handlers already have.
func (ed *editor) setBackgroundMode(mode string) {
	ed.doc.SetBackgroundMode(mode)
	ed.redraw()
	ed.save()
}
