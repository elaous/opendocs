// imagemeta.go is task #130's own pure logic -- no js/wasm build tag,
// the same "pure logic gets a plain native unit test" split
// config.go's own doc comment describes: a minimal, pure-Go JPEG
// marker-segment walker (walkJPEGSegments) plus just enough EXIF
// (TIFF IFD0) and XMP parsing on top of it to serve two features --
// ParseImageMetadata reads a human description (EXIF ImageDescription
// or XMP dc:description) for the future "import a legend" caption
// feature to auto-populate from, and reports whether the image
// carries GPS location data at all; StripImageMetadata removes the
// EXIF/XMP/Photoshop-IPTC marker segments entirely, the opt-in
// "clean geo data before inserting" step -- images.go's own
// insertImageFile calls it when ed.config.StripImageMetadata is set.
//
// Deliberately not a general-purpose EXIF/XMP/IPTC library: no
// IPTC IIM (Photoshop's own binary metadata format inside the APP13
// segment) field-level parsing -- StripImageMetadata removes that
// whole segment regardless of its contents (the privacy goal only
// needs "is metadata here at all", not "what does it say"), but
// ParseImageMetadata's own Description never reads from it, a
// documented v1 scope cut alongside this file's own JPEG-only reach
// (PNG/WebP/HEIC carry metadata in their own different container
// formats, not covered here).
package model

import (
	"bytes"
	"encoding/binary"
	"regexp"
	"strings"
)

// ImageMetadata is what ParseImageMetadata reads out of an image's
// own embedded EXIF/XMP data.
type ImageMetadata struct {
	// Description is EXIF's own ImageDescription (IFD0 tag 0x010E) if
	// present, else XMP's own dc:description if that's present
	// instead -- "" if neither is. The future "import a legend" half
	// of task #130 (a caption/legend field doesn't exist anywhere in
	// this app yet -- see docs/ROADMAP.md's own entry) will read this
	// to auto-populate a new image's own caption; nothing here writes
	// a caption anywhere yet.
	Description string
	// HasGeoData is true if EXIF's own GPSInfo IFD pointer (IFD0 tag
	// 0x8825) is present -- doesn't decode the GPS coordinates
	// themselves, since nothing here needs the actual location, only
	// whether StripImageMetadata has real privacy-sensitive data to
	// remove.
	HasGeoData bool
}

// jpegSegment describes one marker segment found while walking a
// JPEG byte stream (walkJPEGSegments) -- Start/End are byte offsets
// into the original slice spanning the *entire* segment including its
// own 0xFF marker byte, so StripImageMetadata can cut it out directly
// without recomputing anything.
type jpegSegment struct {
	Marker     byte
	Payload    []byte // segment payload, excluding the 2 length bytes themselves
	Start, End int
}

// walkJPEGSegments calls fn for every marker segment in a JPEG byte
// stream, in order, stopping at SOS (0xDA) -- the entropy-coded scan
// data that follows it has no further marker segments to find (a
// 0xFF byte inside scan data is always followed by 0x00 or an RST
// marker, neither a real segment). A no-op for anything that isn't a
// JPEG at all (no SOI marker) or turns out malformed partway through
// (a truncated/corrupt length bails out rather than looping forever
// or panicking on an out-of-range slice) -- ParseImageMetadata simply
// reports no metadata found in either case, and StripImageMetadata
// returns the input unchanged, the same graceful-degradation posture
// this codebase's own parseConfig/ParseKeyBindings already take for a
// missing/corrupt save.
func walkJPEGSegments(data []byte, fn func(seg jpegSegment)) {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return
	}
	i := 2
	for i+4 <= len(data) {
		if data[i] != 0xFF {
			return
		}
		marker := data[i+1]
		if marker == 0xD8 || marker == 0xD9 || (marker >= 0xD0 && marker <= 0xD7) {
			// SOI/EOI/RST markers carry no length/payload of their own.
			i += 2
			continue
		}
		if marker == 0xDA {
			return
		}
		length := int(binary.BigEndian.Uint16(data[i+2 : i+4]))
		if length < 2 || i+2+length > len(data) {
			return
		}
		seg := jpegSegment{
			Marker:  marker,
			Payload: data[i+4 : i+2+length],
			Start:   i,
			End:     i + 2 + length,
		}
		fn(seg)
		i = seg.End
	}
}

// exifSignature/xmpSignature are the two payloads an APP1 (0xE1)
// segment can carry -- both EXIF and XMP share that one marker,
// distinguished only by which of these two signatures the payload
// actually starts with.
var (
	exifSignature = []byte("Exif\x00\x00")
	xmpSignature  = []byte("http://ns.adobe.com/xap/1.0/\x00")
)

// ParseImageMetadata reads whatever EXIF/XMP metadata data (raw JPEG
// bytes) carries -- see ImageMetadata's own field docs. EXIF's own
// ImageDescription wins over XMP's dc:description if a JPEG somehow
// carries both (EXIF is the more universally-supported half of the
// two, and comes first in file order for every real-world tool this
// was tested against).
func ParseImageMetadata(data []byte) ImageMetadata {
	var meta ImageMetadata
	walkJPEGSegments(data, func(seg jpegSegment) {
		if seg.Marker != 0xE1 {
			return
		}
		if bytes.HasPrefix(seg.Payload, exifSignature) {
			desc, hasGPS := parseEXIF(seg.Payload[len(exifSignature):])
			if desc != "" && meta.Description == "" {
				meta.Description = desc
			}
			if hasGPS {
				meta.HasGeoData = true
			}
		} else if bytes.HasPrefix(seg.Payload, xmpSignature) {
			if desc := parseXMPDescription(seg.Payload[len(xmpSignature):]); desc != "" && meta.Description == "" {
				meta.Description = desc
			}
		}
	})
	return meta
}

// parseEXIF reads IFD0 out of tiff (an EXIF segment's own payload,
// past the "Exif\0\0" signature -- a self-contained TIFF byte stream
// starting with its own byte-order marker) for ImageDescription
// (0x010E) and whether a GPSInfo IFD pointer (0x8825) is present.
// Doesn't walk into the Exif SubIFD or the GPS IFD itself -- IFD0 is
// the only place ImageDescription lives, and 0x8825's mere presence
// in IFD0 is already everything HasGeoData needs to know.
func parseEXIF(tiff []byte) (description string, hasGPS bool) {
	if len(tiff) < 8 {
		return "", false
	}
	var order binary.ByteOrder
	switch {
	case bytes.HasPrefix(tiff, []byte("II")):
		order = binary.LittleEndian
	case bytes.HasPrefix(tiff, []byte("MM")):
		order = binary.BigEndian
	default:
		return "", false
	}
	if order.Uint16(tiff[2:4]) != 0x002A {
		return "", false
	}
	ifd0Offset := int(order.Uint32(tiff[4:8]))
	if ifd0Offset+2 > len(tiff) {
		return "", false
	}
	entryCount := int(order.Uint16(tiff[ifd0Offset : ifd0Offset+2]))
	const entrySize = 12
	base := ifd0Offset + 2
	for i := 0; i < entryCount; i++ {
		off := base + i*entrySize
		if off+entrySize > len(tiff) {
			break
		}
		tag := order.Uint16(tiff[off : off+2])
		typ := order.Uint16(tiff[off+2 : off+4])
		count := order.Uint32(tiff[off+4 : off+8])
		valueField := tiff[off+8 : off+12]
		switch tag {
		case 0x010E: // ImageDescription, ASCII (type 2)
			if typ == 2 {
				description = readEXIFASCII(tiff, order, count, valueField)
			}
		case 0x8825: // GPSInfo IFD pointer
			hasGPS = true
		}
	}
	return description, hasGPS
}

// readEXIFASCII reads a TIFF ASCII-typed field's own string value --
// inline in valueField itself if it fits in the fixed 4 bytes every
// IFD entry reserves (count <= 4, the common case for a short field),
// else valueField holds an offset to read count bytes from
// elsewhere in tiff. TIFF ASCII values are NUL-terminated (the count
// includes that trailing NUL); trimmed here rather than left in the
// returned Go string.
func readEXIFASCII(tiff []byte, order binary.ByteOrder, count uint32, valueField []byte) string {
	n := int(count)
	if n <= 0 {
		return ""
	}
	if n <= 4 {
		return trimNulString(valueField[:min(n, len(valueField))])
	}
	offset := int(order.Uint32(valueField))
	if offset < 0 || offset+n > len(tiff) {
		return ""
	}
	return trimNulString(tiff[offset : offset+n])
}

func trimNulString(b []byte) string {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	return string(b)
}

// xmpDescNestedRe/xmpDescFlatRe match XMP's own dc:description
// value -- Adobe tools nest it in an rdf:Alt/rdf:li pair (the "one
// value per language" shape XMP's own spec uses for any
// LangAlt-typed field), while some other tools write it as a flat
// <dc:description>text</dc:description> with no nesting at all;
// tried in that order (nested first) since a tool that nests also
// still matches the flat pattern's own broader capture otherwise,
// which would capture the nested XML markup itself instead of just
// the text. This is deliberately a small string-pattern reader for
// exactly one XMP field, not a real XML parser -- XMP is embedded,
// self-contained, well-formed UTF-8 XML, and only one value out of
// the whole document is ever needed here.
var (
	xmpDescNestedRe = regexp.MustCompile(`(?s)<dc:description>.*?<rdf:li[^>]*>(.*?)</rdf:li>.*?</dc:description>`)
	xmpDescFlatRe   = regexp.MustCompile(`(?s)<dc:description>(.*?)</dc:description>`)
)

func parseXMPDescription(xmp []byte) string {
	if m := xmpDescNestedRe.FindSubmatch(xmp); m != nil {
		return strings.TrimSpace(string(m[1]))
	}
	if m := xmpDescFlatRe.FindSubmatch(xmp); m != nil {
		return strings.TrimSpace(string(m[1]))
	}
	return ""
}

// StripImageMetadata removes every EXIF (APP1, "Exif\0\0"), XMP
// (APP1, the Adobe namespace signature), and Photoshop/IPTC (APP13,
// 0xED) marker segment from data -- images.go's own insertImageFile
// calls this when the user has opted into "strip metadata before
// inserting" (AppConfig.StripImageMetadata), removing GPS location
// data and any other EXIF/IPTC field a user didn't intend to publish
// (camera serial number, owner name, ...) in one pass, rather than
// parsing out and re-encoding just the sensitive fields -- simpler
// and strictly safer, since nothing worth keeping lives in those
// segments for this app's own purposes (ParseImageMetadata already
// reads the one field -- Description -- anything downstream might
// still want, before this ever runs). A no-op (returns data
// unchanged, not a copy) for a non-JPEG input or one with nothing to
// strip.
func StripImageMetadata(data []byte) []byte {
	var cuts [][2]int
	walkJPEGSegments(data, func(seg jpegSegment) {
		if seg.Marker == 0xE1 || seg.Marker == 0xED {
			cuts = append(cuts, [2]int{seg.Start, seg.End})
		}
	})
	if len(cuts) == 0 {
		return data
	}
	out := make([]byte, 0, len(data))
	prev := 0
	for _, c := range cuts {
		out = append(out, data[prev:c[0]]...)
		prev = c[1]
	}
	return append(out, data[prev:]...)
}
