// bulletlistmodel.go holds nested-bullet-list logic -- per-level
// indent/symbol resolution plus IncreaseBulletLevel/DecreaseBulletLevel
// -- with no js/wasm build tag, the same "pure logic gets a plain
// native unit test" split undomodel.go's own doc comment establishes
// for undo.go. bulletlist.go (wasm-only) is the Bullet List Editor
// panel wiring on top: reading/writing document.BulletSymbols and
// wiring Tab/Shift+Tab.
package editor

// builtinBulletSymbols is the glyph a nested bullet level cycles
// through with no custom document override of its own: a solid
// bullet, then a hollow one, then a small square -- the same
// three-glyph rotation real word processors use for a plain nested
// list. Level 0 never actually reaches this table (see
// bulletSymbolForLevel); it's only [1] onward that ever does, with
// level 4 wrapping back around to [1] via modulo rather than running
// off the end.
var builtinBulletSymbols = []string{"•", "◦", "▪"}

// bulletLevelIndentPx is the extra gutter indent one nesting level
// adds (gutterIndentFor, layoutmodel.go), matching indentStepPx's own
// 20px paragraph-indent step so a nested bullet visually steps in by
// the same amount a manual Indent button click would.
const bulletLevelIndentPx = 20.0

// maxBulletLevel caps how deep IncreaseBulletLevel will nest a bullet
// item -- Word/Docs' own nesting is unbounded in principle but never
// meaningfully used past a handful of levels; capping avoids an
// unbounded indent marching a list off the right edge of the page.
const maxBulletLevel = 8

// bulletSymbolForLevel resolves level's own glyph: d's own
// BulletSymbols[level] first, when the document has one (a non-empty
// entry, since the Bullet List Editor's own "clear to default" action
// leaves an empty string rather than shortening the slice --
// bulletlist.go's own doc comment). Level 0 with no override falls
// back to cfg's own DefaultBulletSymbol (the task-73 settings-panel
// value), so changing that app-wide default still affects a document
// that's never touched the Bullet List Editor; level 1+ falls back to
// builtinBulletSymbols instead, cycling via modulo (len-1, since index
// 0 of that table is never used -- see its own doc comment) so an
// 8th-deep level reuses the hollow bullet rather than indexing out of
// range.
func bulletSymbolForLevel(d *document, cfg appConfig, level int) string {
	if level < len(d.BulletSymbols) && d.BulletSymbols[level] != "" {
		return d.BulletSymbols[level]
	}
	if level == 0 {
		return effectiveBulletSymbol(cfg)
	}
	return builtinBulletSymbols[1+(level-1)%(len(builtinBulletSymbols)-1)]
}

// IncreaseBulletLevel/DecreaseBulletLevel step every spanned block's
// own nesting Level by one -- Tab/Shift+Tab while the cursor is inside
// a bullet item (or a selection spans several), clamped to
// [0, maxBulletLevel]. Blocks the span touches that aren't
// BlockBulletItem are silently skipped rather than erroring: Level is
// meaningless for any other Kind (BlockMeta's own doc comment), and a
// selection spanning a bullet item alongside an ordinary paragraph
// should only ever affect the item.
func (d *document) IncreaseBulletLevel() {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		if d.Blocks[li].Kind != BlockBulletItem {
			continue
		}
		if d.Blocks[li].Level < maxBulletLevel {
			d.Blocks[li].Level++
		}
	}
}

func (d *document) DecreaseBulletLevel() {
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		if d.Blocks[li].Kind != BlockBulletItem {
			continue
		}
		if d.Blocks[li].Level > 0 {
			d.Blocks[li].Level--
		}
	}
}
