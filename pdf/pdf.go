// Package pdf writes a one-page, text-only PDF: enough for a printable report
// card without pulling in a PDF library.
package pdf

import (
	"bytes"
	"fmt"
)

type Document struct {
	content bytes.Buffer
}

func (d *Document) Text(x, y, size int, bold bool, text string) *Document {
	font := "F1"
	if bold {
		font = "F2"
	}
	fmt.Fprintf(&d.content, "BT /%s %d Tf %d %d Td (", font, size, x, y)
	d.content.Write(encode(text))
	d.content.WriteString(") Tj ET\n")

	return d
}

func (d *Document) Line(x1, y, x2 int) *Document {
	fmt.Fprintf(&d.content, "0.5 w %d %d m %d %d l S\n", x1, y, x2, y)

	return d
}

func (d *Document) Render() []byte {
	font := func(name string) []byte {
		return fmt.Appendf(nil, "<< /Type /Font /Subtype /Type1 /BaseFont /%s /Encoding /WinAnsiEncoding >>", name)
	}
	contents := fmt.Appendf(nil, "<< /Length %d >>\nstream\n", d.content.Len())
	contents = append(contents, d.content.Bytes()...)
	contents = append(contents, "endstream"...)

	objects := [][]byte{
		[]byte("<< /Type /Catalog /Pages 2 0 R >>"),
		[]byte("<< /Type /Pages /Kids [3 0 R] /Count 1 >>"),
		[]byte("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 4 0 R /F2 5 0 R >> >> /Contents 6 0 R >>"),
		font("Helvetica"),
		font("Helvetica-Bold"),
		contents,
	}

	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects))
	for i, object := range objects {
		offsets[i] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n", i+1)
		out.Write(object)
		out.WriteString("\nendobj\n")
	}

	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)

	return out.Bytes()
}

// encode writes text as WinAnsi bytes, escaping the delimiters a name could
// use to break out of the string.
func encode(text string) []byte {
	out := make([]byte, 0, len(text))
	for _, c := range text {
		switch {
		case c == '(' || c == ')' || c == '\\':
			out = append(out, '\\', byte(c))
		case c >= ' ' && c <= '~', c >= 0xa0 && c <= 0xff:
			out = append(out, byte(c))
		default:
			out = append(out, '?')
		}
	}

	return out
}
