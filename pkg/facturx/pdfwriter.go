package facturx

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"golang.org/x/text/encoding/charmap"
)

// pdfWriter is a minimal PDF writer for generating Factur-X invoice PDFs.
// It produces a PDF 1.7 document with text positioned via Type 1 standard fonts,
// and supports embedding files (the factur-x.xml attachment) plus XMP metadata
// required for Factur-X compliance.
//
// IMPORTANT — encoding:
// PDF Type 1 standard fonts (Helvetica, Times, etc.) interpret each byte of the
// text string as a single glyph code. We declare /Encoding /WinAnsiEncoding on
// the font dictionary and convert all UTF-8 strings to CP-1252 (Windows-1252)
// before writing. This covers all accented characters used in EN 16931.
type pdfWriter struct {
	buf      *bytes.Buffer
	objects  []int
	pages    []int
	curPage  int
	pageY    float64
	font     string
	fontSize float64
	stream   bytes.Buffer

	// Factur-X additions: associated files (BG-24-style attachments) and
	// XMP metadata (PDF/A-3 + Factur-X conformance markers).
	embeds   []embeddedFile
	metadata []byte
}

// embeddedFile holds one PDF associated file (Factur-X needs at minimum the
// factur-x.xml attachment with /AFRelationship /Data).
type embeddedFile struct {
	name         string // e.g. "factur-x.xml"
	mimeCode     string // e.g. "text/xml"
	relationship string // "Data" | "Source" | "Alternative" | "Supplement" | "Unspecified"
	description  string // optional human-readable description
	modDate      time.Time
	content      []byte
}

func (w *pdfWriter) init() {
	// PDF header. The 4 high-bit bytes mark the file as binary so naive tools
	// don't treat it as text and corrupt line endings.
	w.buf.WriteString("%PDF-1.7\n%\xE2\xE3\xCF\xD3\n")
}

func (w *pdfWriter) addObject() int {
	n := len(w.objects) + 1
	w.objects = append(w.objects, w.buf.Len())
	fmt.Fprintf(w.buf, "%d 0 obj\n", n)
	return n
}

func (w *pdfWriter) addPage() {
	if w.curPage > 0 {
		w.flushPage()
	}
	w.curPage++
	w.stream.Reset()
	w.pageY = 0
}

func (w *pdfWriter) flushPage() {
	streamBytes := w.stream.Bytes()

	// Stream object
	streamObj := w.addObject()
	fmt.Fprintf(w.buf, "<< /Length %d >>\nstream\n", len(streamBytes))
	w.buf.Write(streamBytes)
	w.buf.WriteString("\nendstream\nendobj\n")

	// Page object — declares Helvetica with WinAnsiEncoding so accents render correctly.
	pageObj := w.addObject()
	fmt.Fprintf(w.buf,
		"<< /Type /Page /MediaBox [0 0 595 842] /Contents %d 0 R "+
			"/Resources << /Font << /F1 << /Type /Font /Subtype /Type1 "+
			"/BaseFont /Helvetica /Encoding /WinAnsiEncoding >> >> >> >>\nendobj\n",
		streamObj)
	w.pages = append(w.pages, pageObj)
}

func (w *pdfWriter) setFont(name string, size float64) {
	w.font = name
	w.fontSize = size
	fmt.Fprintf(&w.stream, "BT /F1 %.1f Tf ET\n", size)
}

func (w *pdfWriter) text(x, y float64, s string) {
	encoded := encodePDFString(s)
	w.stream.WriteString("BT ")
	fmt.Fprintf(&w.stream, "%.1f %.1f Td (", x, 842-y)
	w.stream.Write(encoded)
	w.stream.WriteString(") Tj ET\n")
}

func (w *pdfWriter) textRight(x, y float64, s string) {
	approxWidth := float64(len([]rune(s))) * w.fontSize * 0.5
	w.text(x-approxWidth, y, s)
}

func (w *pdfWriter) line(x1, y1, x2, y2 float64) {
	fmt.Fprintf(&w.stream, "%.1f %.1f m %.1f %.1f l S\n", x1, 842-y1, x2, 842-y2)
}

// embedFile registers a file to be attached to the PDF as an Associated File.
// For Factur-X this is called once with name="factur-x.xml" and relationship="Data".
func (w *pdfWriter) embedFile(ef embeddedFile) {
	w.embeds = append(w.embeds, ef)
}

// setMetadata registers the document-level XMP metadata block. Required for
// PDF/A-3 conformance markers and Factur-X profile declaration.
func (w *pdfWriter) setMetadata(xmp []byte) {
	w.metadata = xmp
}

func (w *pdfWriter) finish() {
	if w.curPage > 0 {
		w.flushPage()
	}

	// Write embedded files: one EmbeddedFile stream + one Filespec per attachment.
	fileSpecRefs := make([]int, 0, len(w.embeds))
	for _, ef := range w.embeds {
		embStreamObj := w.addObject()
		fmt.Fprintf(w.buf, "<< /Type /EmbeddedFile /Subtype /%s /Length %d",
			encodePDFName(ef.mimeCode), len(ef.content))
		if !ef.modDate.IsZero() {
			fmt.Fprintf(w.buf, " /Params << /ModDate (D:%s) /Size %d >>",
				formatPDFDate(ef.modDate), len(ef.content))
		}
		w.buf.WriteString(" >>\nstream\n")
		w.buf.Write(ef.content)
		w.buf.WriteString("\nendstream\nendobj\n")

		fileSpecObj := w.addObject()
		fmt.Fprintf(w.buf,
			"<< /Type /Filespec /F (%s) /UF (%s) /EF << /F %d 0 R /UF %d 0 R >> /AFRelationship /%s",
			ef.name, ef.name, embStreamObj, embStreamObj, ef.relationship)
		if ef.description != "" {
			fmt.Fprintf(w.buf, " /Desc (%s)", ef.description)
		}
		w.buf.WriteString(" >>\nendobj\n")

		fileSpecRefs = append(fileSpecRefs, fileSpecObj)
	}

	// Write XMP metadata stream if any was registered.
	metadataObj := 0
	if len(w.metadata) > 0 {
		metadataObj = w.addObject()
		fmt.Fprintf(w.buf, "<< /Type /Metadata /Subtype /XML /Length %d >>\nstream\n",
			len(w.metadata))
		w.buf.Write(w.metadata)
		w.buf.WriteString("\nendstream\nendobj\n")
	}

	// Names tree for /EmbeddedFiles — older PDF readers (Adobe Reader pre-DC)
	// look up attachments here rather than in /AF. We provide both for max compat.
	namesObj := 0
	if len(fileSpecRefs) > 0 {
		namesObj = w.addObject()
		w.buf.WriteString("<< /Names [")
		for i, ref := range fileSpecRefs {
			if i > 0 {
				w.buf.WriteString(" ")
			}
			fmt.Fprintf(w.buf, "(%s) %d 0 R", w.embeds[i].name, ref)
		}
		w.buf.WriteString("] >>\nendobj\n")
	}

	// Pages object
	pagesObj := w.addObject()
	fmt.Fprintf(w.buf, "<< /Type /Pages /Kids [")
	for i, p := range w.pages {
		if i > 0 {
			w.buf.WriteString(" ")
		}
		fmt.Fprintf(w.buf, "%d 0 R", p)
	}
	fmt.Fprintf(w.buf, "] /Count %d >>\nendobj\n", len(w.pages))

	// Catalog with /AF, /Metadata, /Names /EmbeddedFiles, /MarkInfo, /Lang.
	catalogObj := w.addObject()
	fmt.Fprintf(w.buf, "<< /Type /Catalog /Pages %d 0 R", pagesObj)
	if len(fileSpecRefs) > 0 {
		w.buf.WriteString(" /AF [")
		for i, ref := range fileSpecRefs {
			if i > 0 {
				w.buf.WriteString(" ")
			}
			fmt.Fprintf(w.buf, "%d 0 R", ref)
		}
		w.buf.WriteString("]")
	}
	if metadataObj > 0 {
		fmt.Fprintf(w.buf, " /Metadata %d 0 R", metadataObj)
	}
	if namesObj > 0 {
		fmt.Fprintf(w.buf, " /Names << /EmbeddedFiles %d 0 R >>", namesObj)
	}
	w.buf.WriteString(" /MarkInfo << /Marked true >> /Lang (fr-FR)")
	w.buf.WriteString(" >>\nendobj\n")

	// Xref
	xrefOffset := w.buf.Len()
	fmt.Fprintf(w.buf, "xref\n0 %d\n", len(w.objects)+1)
	fmt.Fprintf(w.buf, "0000000000 65535 f \n")
	for _, off := range w.objects {
		fmt.Fprintf(w.buf, "%010d 00000 n \n", off)
	}

	fmt.Fprintf(w.buf, "trailer << /Size %d /Root %d 0 R >>\n",
		len(w.objects)+1, catalogObj)
	fmt.Fprintf(w.buf, "startxref\n%d\n%%%%EOF\n", xrefOffset)
}

// encodePDFString converts a UTF-8 string to CP-1252 (WinAnsiEncoding) bytes
// and escapes the PDF special characters: '(', ')', '\\'.
//
// Characters absent from CP-1252 (e.g. some Cyrillic / Asian / emoji) are
// replaced by '?' rather than failing — invoices stay readable.
func encodePDFString(s string) []byte {
	enc := charmap.Windows1252.NewEncoder()
	mapped, err := enc.Bytes([]byte(s))
	if err != nil {
		mapped = mapToWinAnsiLossy(s)
	}

	var out bytes.Buffer
	out.Grow(len(mapped))
	for _, b := range mapped {
		switch b {
		case '(', ')', '\\':
			out.WriteByte('\\')
			out.WriteByte(b)
		default:
			out.WriteByte(b)
		}
	}
	return out.Bytes()
}

// mapToWinAnsiLossy is the per-rune fallback used only if the strict encoder
// rejects the input as a whole.
func mapToWinAnsiLossy(s string) []byte {
	enc := charmap.Windows1252.NewEncoder()
	out := make([]byte, 0, len(s))
	for _, r := range s {
		b, err := enc.Bytes([]byte(string(r)))
		if err != nil || len(b) == 0 {
			out = append(out, '?')
			continue
		}
		out = append(out, b...)
	}
	return out
}

// encodePDFName escapes characters that are not allowed in raw PDF name tokens.
// '/' becomes '#2F', whitespace becomes '#20', etc. We use it for MIME types
// like "text/xml" which contain '/'.
func encodePDFName(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, c := range []byte(s) {
		if c == '/' || c == ' ' || c == '#' || c < 0x21 || c > 0x7E {
			fmt.Fprintf(&b, "#%02X", c)
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// formatPDFDate formats t as a PDF date literal: D:YYYYMMDDHHmmSSZ00'00.
func formatPDFDate(t time.Time) string {
	return t.UTC().Format("20060102150405") + "Z00'00"
}
