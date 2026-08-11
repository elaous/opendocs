package opendocs

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed seed/seed_chapter.json
var seedChapterJSON []byte

// LoadSeedChapter decodes the bundled Elven Dreams excerpt
// (seed/seed_chapter.json) -- a real adventure draft transcribed
// verbatim into this schema, exercising every Block kind: Section,
// ReadAloud, StatBlock, Encounter (Danger/Hazard/Watch/Puzzle/Trap/
// Obstacle), Loot, and RollTable.
func LoadSeedChapter() (*Chapter, error) {
	var chapter Chapter
	if err := json.Unmarshal(seedChapterJSON, &chapter); err != nil {
		return nil, fmt.Errorf("opendocs: decoding seed chapter: %w", err)
	}
	return &chapter, nil
}
