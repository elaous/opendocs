# Example plugins

Three real, working plugins for OnDesign's own scripting system (task
#71, `plugin.go`) — plain JavaScript, no build step, each demonstrating
a different slice of the `OnDesign.*` API a plugin runs against inside
its own isolated Worker (see `plugin.go`'s own doc comment for what
that API actually is and why it's the *only* thing a plugin can touch).

## Loading one

1. Open the toolbar's Plugins button.
2. Paste one file's own contents into the text area.
3. Click **Load**.
4. Click the **Run:** button that appears for whatever command that
   plugin registered.

Only one plugin can be loaded at a time — loading a second one
replaces the first (see `plugin.go`'s own `editorPlugin` doc comment
for why that's a deliberate scope limit, not a technical ceiling).

## What each one does

- **`word-stats.js`** — reports word count, character count, and an
  estimated reading time, computed from `OnDesign.getText()` alone.
  The read-only half of the API: doesn't touch the document at all.
- **`straighten-quotes.js`** — normalizes "smart"/curly quotes and
  en/em dashes back to their plain ASCII equivalents throughout the
  document, via a few `OnDesign.findReplace()` calls. Useful before
  pasting a document somewhere that mishandles Unicode punctuation
  (pasted-from-Word text is the usual source of it).
- **`clippy.js`** — task #109's own just-for-fun plugin: a Clippy
  -style helper offering unsolicited (and entirely harmless — it only
  ever logs to the Plugins panel, never edits anything) writing tips
  at the click of a button.

## Writing your own

Every command a plugin exposes is just a top-level async function,
registered by name:

```js
self.myCommand = function () {
  return self.OnDesign.insertText('Hello from a plugin!');
};
self.OnDesign.registerCommand('myCommand', 'Say Hello');
```

The full `OnDesign.*` surface (`plugin.go`'s own `pluginAPIDispatch`
is the authoritative whitelist): `toggleFormat(kind)` (`"bold"`/
`"italic"`/`"underline"`/`"strikethrough"`/`"superscript"`/
`"subscript"`), `transformCase(kind)` (`"upper"`/`"lower"`/`"title"`/
`"sentence"`), `applyStyle(name)`, `insertText(text)`,
`findReplace(oldText, newText)` (returns the replacement count),
`getText()` (returns the document's own plain text), and `log(message)`
(appends a line to the Plugins panel's own output — the one thing a
plugin can safely do purely for its own diagnostic output, with no
effect on the document at all).
