// Package opendocs is the OpenDocs domain: a schema-first content
// model for RPG rulebooks/adventures, plus the gox components, store,
// and API/dev-server handlers that render it. The schema below is
// deliberately system-agnostic -- it models what a stat block, roll
// table, or read-aloud box *is* structurally (ordered labeled stats,
// ordered labeled prose, a die and result rows) rather than hard-coding
// any one ruleset's field names (AD&D 2e's AC/THAC0 vs. 5e's AC/DC),
// so a new game system's own house style needs new content, not a
// schema change.
package opendocs

// StatLine is one entry on a stat block's summary line, e.g. {"AC",
// "5"} or {"MV", "12"}. Kept as an ordered slice rather than a map:
// which stats appear and in what order is part of a game system's own
// house style (AD&D 2e's AC/MV/HD/HP/THAC0/AT line isn't 5e's AC/HP/
// Speed line), not something this schema should fix.
type StatLine struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// StatSection is one labeled prose entry within a stat block -- "SA"
// (special attacks), "SD" (special defenses), "SW" (special
// weaknesses), a spell-list level ("1st", "2nd", ...), or any other
// house-defined label. Free-form for the same reason as StatLine.
type StatSection struct {
	Label string `json:"label"`
	Text  string `json:"text"`
}

// StatBlock is one creature or NPC's full combat statistics: a name,
// one or more summary StatLines, and zero or more labeled
// StatSections. This is the "single source of truth" artifact from
// the pitch -- change a value here and every page rendering this
// StatBlock updates, instead of hunting down the same number copied
// into a rulebook, a reference card, and a character sheet.
type StatBlock struct {
	Name  string        `json:"name"`
	Lines []StatLine    `json:"lines"`
	Notes []StatSection `json:"notes"`
}

// RollTableRow is one entry in a RollTable: the roll (a single value
// like "7" or a range like "14-16") and what it produces.
type RollTableRow struct {
	Roll   string `json:"roll"`
	Result string `json:"result"`
}

// RollTable is a random/oracle table -- a "Junk Table" or "Art Across
// Centuries" roll-1d20-consult-the-list structure common to
// procedurally-seeded set dressing and loot.
type RollTable struct {
	Title string         `json:"title"`
	Die   string         `json:"die"` // e.g. "1d20", "1d6"
	Rows  []RollTableRow `json:"rows"`
}

// ReadAloud is boxed narrative text meant to be read to players
// more or less verbatim -- room descriptions, NPC dialogue.
type ReadAloud struct {
	Title      string   `json:"title"`
	Paragraphs []string `json:"paragraphs"`
}

// Section is a plain prose section with a heading -- rules text,
// setting lore, anything that isn't a stat block/table/read-aloud box
// in its own right.
type Section struct {
	Heading    string   `json:"heading"`
	Paragraphs []string `json:"paragraphs"`
}

// Loot lists what's found -- treasure, keys, quest items.
type Loot struct {
	Items []string `json:"items"`
}

// Encounter is a trap, puzzle, hazard, watch, or obstacle: a Kind
// label, a name, zero or more labeled Notes (a trap's "Noticing"/
// "Disable"/"Ignore" entries), and an optional embedded StatBlock for
// encounters that also fight back.
type Encounter struct {
	Kind      string        `json:"kind"` // "Trap", "Puzzle", "Hazard", "Watch", "Obstacle"
	Name      string        `json:"name"`
	Notes     []StatSection `json:"notes,omitempty"`
	StatBlock *StatBlock    `json:"stat_block,omitempty"`
}

// BlockKind discriminates which field of Block is populated.
type BlockKind string

const (
	KindSection   BlockKind = "section"
	KindReadAloud BlockKind = "read_aloud"
	KindStatBlock BlockKind = "stat_block"
	KindRollTable BlockKind = "roll_table"
	KindEncounter BlockKind = "encounter"
	KindLoot      BlockKind = "loot"
)

// Block is one entry in a Chapter's ordered content -- a tagged union
// over the block types above, encoded as a Kind discriminator plus one
// populated pointer field, since Go has no native sum type and this
// shape round-trips through JSON directly (gox's stable `.json`
// resource-import loader decodes straight into a Chapter, no custom
// unmarshaling needed).
type Block struct {
	Kind      BlockKind  `json:"kind"`
	Section   *Section   `json:"section,omitempty"`
	ReadAloud *ReadAloud `json:"read_aloud,omitempty"`
	StatBlock *StatBlock `json:"stat_block,omitempty"`
	RollTable *RollTable `json:"roll_table,omitempty"`
	Encounter *Encounter `json:"encounter,omitempty"`
	Loot      *Loot      `json:"loot,omitempty"`
}

// Chapter is an ordered sequence of Blocks under one title -- one page
// of a rulebook or adventure.
type Chapter struct {
	Title  string  `json:"title"`
	Blocks []Block `json:"blocks"`
}
