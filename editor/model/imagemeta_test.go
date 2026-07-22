package model

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// buildTIFFWithIFD0 builds a minimal little-endian TIFF byte stream
// (the payload an "Exif\0\0" signature is followed by) with a single
// IFD0 holding, optionally, an ImageDescription (ASCII) entry and/or
// a GPSInfo IFD pointer entry -- exactly the two fields parseEXIF
// itself reads, nothing else a real photo's IFD0 would also carry
// (Make/Model/Orientation/...), since nothing here needs them.
func buildTIFFWithIFD0(description string, includeGPS bool) []byte {
	order := binary.LittleEndian
	type entry struct {
		tag, typ     uint16
		count        uint32
		inlineOrData []byte // 4 bytes if it fits inline, else the out-of-line data appended after the IFD
	}
	var built []entry
	if description != "" {
		data := append([]byte(description), 0) // NUL-terminated, TIFF ASCII convention
		built = append(built, entry{tag: 0x010E, typ: 2, count: uint32(len(data)), inlineOrData: data})
	}
	if includeGPS {
		built = append(built, entry{tag: 0x8825, typ: 4, count: 1, inlineOrData: []byte{0, 0, 0, 0}})
	}

	const ifd0Offset = 8
	ifdBytesLen := 2 + len(built)*12 + 4
	outOfLineStart := ifd0Offset + ifdBytesLen

	buf := make([]byte, outOfLineStart)
	copy(buf[0:2], "II")
	order.PutUint16(buf[2:4], 0x002A)
	order.PutUint32(buf[4:8], ifd0Offset)
	order.PutUint16(buf[ifd0Offset:ifd0Offset+2], uint16(len(built)))

	cursor := outOfLineStart
	var outOfLine []byte
	for i, e := range built {
		off := ifd0Offset + 2 + i*12
		order.PutUint16(buf[off:off+2], e.tag)
		order.PutUint16(buf[off+2:off+4], e.typ)
		order.PutUint32(buf[off+4:off+8], e.count)
		if len(e.inlineOrData) <= 4 {
			copy(buf[off+8:off+12], e.inlineOrData)
		} else {
			order.PutUint32(buf[off+8:off+12], uint32(cursor))
			outOfLine = append(outOfLine, e.inlineOrData...)
			cursor += len(e.inlineOrData)
		}
	}
	// next-IFD offset (0, none)
	nextOff := ifd0Offset + 2 + len(built)*12
	order.PutUint32(buf[nextOff:nextOff+4], 0)

	return append(buf, outOfLine...)
}

// jpegSeg builds one marker segment's own raw bytes (marker byte,
// 2-byte big-endian length, payload) for buildTestJPEG.
func jpegSeg(marker byte, payload []byte) []byte {
	out := []byte{0xFF, marker, 0, 0}
	binary.BigEndian.PutUint16(out[2:4], uint16(len(payload)+2))
	return append(out, payload...)
}

// buildTestJPEG assembles SOI + segs (in order) + a minimal SOS
// marker + arbitrary "scan data" bytes + EOI -- enough structure for
// walkJPEGSegments to find every one of segs, stop at SOS the same
// way a real decoder's own marker walk would, and leave whatever
// follows (fake pixel data) completely alone.
func buildTestJPEG(segs ...[]byte) []byte {
	out := []byte{0xFF, 0xD8} // SOI
	for _, s := range segs {
		out = append(out, s...)
	}
	out = append(out, jpegSeg(0xDA, []byte{0})...) // minimal SOS
	out = append(out, []byte("fake-scan-data")...)
	out = append(out, 0xFF, 0xD9) // EOI
	return out
}

func TestParseImageMetadataReadsEXIFDescriptionAndGPSFlag(t *testing.T) {
	tiff := buildTIFFWithIFD0("A test photo", true)
	exifPayload := append(append([]byte{}, exifSignature...), tiff...)
	jpeg := buildTestJPEG(jpegSeg(0xE1, exifPayload))

	meta := ParseImageMetadata(jpeg)
	if meta.Description != "A test photo" {
		t.Fatalf("Description = %q, want %q", meta.Description, "A test photo")
	}
	if !meta.HasGeoData {
		t.Fatalf("HasGeoData = false, want true (GPSInfo tag was present)")
	}
}

func TestParseImageMetadataNoGPSTagMeansNoGeoData(t *testing.T) {
	tiff := buildTIFFWithIFD0("no location here", false)
	exifPayload := append(append([]byte{}, exifSignature...), tiff...)
	jpeg := buildTestJPEG(jpegSeg(0xE1, exifPayload))

	meta := ParseImageMetadata(jpeg)
	if meta.Description != "no location here" {
		t.Fatalf("Description = %q, want %q", meta.Description, "no location here")
	}
	if meta.HasGeoData {
		t.Fatalf("HasGeoData = true, want false (no GPSInfo tag present)")
	}
}

func TestParseImageMetadataFallsBackToXMPDescription(t *testing.T) {
	xmpXML := `<x:xmpmeta><rdf:RDF><rdf:Description><dc:description><rdf:Alt><rdf:li xml:lang="x-default">from XMP</rdf:li></rdf:Alt></dc:description></rdf:Description></rdf:RDF></x:xmpmeta>`
	xmpPayload := append(append([]byte{}, xmpSignature...), []byte(xmpXML)...)
	jpeg := buildTestJPEG(jpegSeg(0xE1, xmpPayload))

	meta := ParseImageMetadata(jpeg)
	if meta.Description != "from XMP" {
		t.Fatalf("Description = %q, want %q (nested rdf:Alt/rdf:li form)", meta.Description, "from XMP")
	}
}

func TestParseImageMetadataXMPFlatDescriptionForm(t *testing.T) {
	xmpXML := `<x:xmpmeta><dc:description>flat form</dc:description></x:xmpmeta>`
	xmpPayload := append(append([]byte{}, xmpSignature...), []byte(xmpXML)...)
	jpeg := buildTestJPEG(jpegSeg(0xE1, xmpPayload))

	meta := ParseImageMetadata(jpeg)
	if meta.Description != "flat form" {
		t.Fatalf("Description = %q, want %q (flat form)", meta.Description, "flat form")
	}
}

func TestParseImageMetadataEXIFDescriptionWinsOverXMP(t *testing.T) {
	tiff := buildTIFFWithIFD0("from EXIF", false)
	exifPayload := append(append([]byte{}, exifSignature...), tiff...)
	xmpXML := `<dc:description>from XMP</dc:description>`
	xmpPayload := append(append([]byte{}, xmpSignature...), []byte(xmpXML)...)
	jpeg := buildTestJPEG(jpegSeg(0xE1, exifPayload), jpegSeg(0xE1, xmpPayload))

	meta := ParseImageMetadata(jpeg)
	if meta.Description != "from EXIF" {
		t.Fatalf("Description = %q, want %q (EXIF should win when both are present)", meta.Description, "from EXIF")
	}
}

func TestParseImageMetadataNonJPEGReturnsEmpty(t *testing.T) {
	png := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}
	meta := ParseImageMetadata(png)
	if meta.Description != "" || meta.HasGeoData {
		t.Fatalf("ParseImageMetadata(png-signature-bytes) = %+v, want zero value", meta)
	}
}

func TestStripImageMetadataRemovesEXIFAndIPTCButKeepsEverythingElse(t *testing.T) {
	tiff := buildTIFFWithIFD0("strip me", true)
	exifPayload := append(append([]byte{}, exifSignature...), tiff...)
	iptcPayload := []byte("Photoshop 3.0\x00fake IPTC data here")
	jpeg := buildTestJPEG(
		jpegSeg(0xE0, []byte("JFIF\x00\x01\x01\x00\x00\x01\x00\x01\x00\x00")), // APP0/JFIF -- should survive
		jpegSeg(0xE1, exifPayload), // EXIF -- should be stripped
		jpegSeg(0xED, iptcPayload), // Photoshop/IPTC -- should be stripped
	)

	stripped := StripImageMetadata(jpeg)

	if bytes.Contains(stripped, []byte("strip me")) {
		t.Fatalf("stripped JPEG still contains the EXIF ImageDescription text")
	}
	if bytes.Contains(stripped, []byte("fake IPTC data")) {
		t.Fatalf("stripped JPEG still contains the Photoshop/IPTC payload")
	}
	if !bytes.Contains(stripped, []byte("JFIF")) {
		t.Fatalf("stripped JPEG lost its own APP0/JFIF segment, which StripImageMetadata should leave alone")
	}
	if !bytes.Contains(stripped, []byte("fake-scan-data")) {
		t.Fatalf("stripped JPEG lost its own scan data, which StripImageMetadata should never touch")
	}
	if !bytes.HasPrefix(stripped, []byte{0xFF, 0xD8}) || !bytes.HasSuffix(stripped, []byte{0xFF, 0xD9}) {
		t.Fatalf("stripped JPEG should still start with SOI and end with EOI")
	}

	// Re-parsing the stripped bytes should report no metadata at all.
	meta := ParseImageMetadata(stripped)
	if meta.Description != "" || meta.HasGeoData {
		t.Fatalf("ParseImageMetadata(stripped) = %+v, want zero value", meta)
	}
}

func TestStripImageMetadataNoMetadataReturnsInputUnchanged(t *testing.T) {
	jpeg := buildTestJPEG(jpegSeg(0xE0, []byte("JFIF\x00\x01\x01\x00\x00\x01\x00\x01\x00\x00")))
	stripped := StripImageMetadata(jpeg)
	if !bytes.Equal(stripped, jpeg) {
		t.Fatalf("StripImageMetadata changed a JPEG with nothing to strip")
	}
}

func TestStripImageMetadataNonJPEGReturnsInputUnchanged(t *testing.T) {
	data := []byte("not a jpeg at all")
	stripped := StripImageMetadata(data)
	if !bytes.Equal(stripped, data) {
		t.Fatalf("StripImageMetadata changed non-JPEG input")
	}
}
