package vast

import (
	"bytes"
	"encoding/xml"
)

// MarshalXML writes XML-encoded parameters back in the form the ad server sent them,
// so the player decodes the same value.
func (a AdParameters) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if !writeAsEscapedText(a.XMLEncoded, a.Parameters) {
		type plain AdParameters
		return e.EncodeElement(plain(a), start)
	}

	return e.EncodeElement(encodedText{XMLEncoded: true, Text: a.Parameters}, start)
}

// MarshalXML writes XML-encoded HTML back in the form the ad server sent it.
func (h HTMLResource) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	if !writeAsEscapedText(h.XMLEncoded, h.HTML) {
		type plain HTMLResource
		return e.EncodeElement(plain(h), start)
	}

	return e.EncodeElement(encodedText{XMLEncoded: true, Text: h.HTML}, start)
}

// writeAsEscapedText reports whether an XML-encoded value is written back as escaped text. encoding/xml can't tell CDATA from escaped text, so the decoded value decides: with
// a '<' it was sent as escaped text; without one it was sent already escaped inside CDATA, and goes
// back as CDATA so it isn't escaped twice.
func writeAsEscapedText(xmlEncoded bool, value []byte) bool {
	return xmlEncoded && bytes.IndexByte(value, '<') >= 0
}

type encodedText struct {
	XMLEncoded bool   `xml:"xmlEncoded,attr,omitempty"`
	Text       []byte `xml:",chardata"`
}

var (
	cdataOpen  = []byte("<![CDATA[")
	cdataClose = []byte("]]>")
	layoutWS   = " \t\r\n"
)

// trimLayout removes indentation: whitespace-only text between tags is dropped, and text next
// to a tag loses its leading/trailing whitespace. CDATA sections lose whitespace at their edges,
// so URLs come out clean while newlines inside scripts are kept. Comments, processing
// instructions and attribute values are copied unchanged.
func trimLayout(b []byte) []byte {
	out := make([]byte, 0, len(b))
	afterCDATA := false

	for i := 0; i < len(b); {
		if b[i] != '<' {
			j := i + bytes.IndexByte(b[i:], '<')
			if j < i {
				j = len(b)
			}

			text := b[i:j]
			if !afterCDATA {
				text = bytes.TrimLeft(text, layoutWS)
			}

			if !bytes.HasPrefix(b[j:], cdataOpen) {
				text = bytes.TrimRight(text, layoutWS)
			}

			out = append(out, text...)
			i, afterCDATA = j, false

			continue
		}

		end, isCDATA := markupEnd(b, i)
		if isCDATA {
			out = appendTrimmedCDATA(out, b[i:end])
		} else {
			out = append(out, b[i:end]...)
		}

		i, afterCDATA = end, isCDATA
	}

	return out
}

// appendTrimmedCDATA appends a CDATA section without the whitespace at the edges of its content.
// An unterminated section is copied unchanged; xml.Unmarshal then reports the error.
func appendTrimmedCDATA(out, section []byte) []byte {
	if len(section) < len(cdataOpen)+len(cdataClose) || !bytes.HasSuffix(section, cdataClose) {
		return append(out, section...)
	}

	content := bytes.Trim(section[len(cdataOpen):len(section)-len(cdataClose)], layoutWS)

	out = append(out, cdataOpen...)
	out = append(out, content...)

	return append(out, cdataClose...)
}

// markupEnd returns the offset just after the markup starting at b[i] == '<'. Unterminated
// markup runs to the end; xml.Unmarshal then reports the error.
func markupEnd(b []byte, i int) (int, bool) {
	rest := b[i:]

	switch {
	case bytes.HasPrefix(rest, cdataOpen):
		return closeAfter(b, i, cdataClose), true
	case bytes.HasPrefix(rest, []byte("<!--")):
		return closeAfter(b, i, []byte("-->")), false
	case bytes.HasPrefix(rest, []byte("<?")):
		return closeAfter(b, i, []byte("?>")), false
	}

	// Tags and declarations: stop at the first '>' outside quotes and brackets.
	var quote byte

	depth := 0

	for j := i + 1; j < len(b); j++ {
		c := b[j]

		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '[':
			depth++
		case c == ']':
			depth--
		case c == '>' && depth <= 0:
			return j + 1, false
		}
	}

	return len(b), false
}

func closeAfter(b []byte, i int, closer []byte) int {
	if k := bytes.Index(b[i:], closer); k >= 0 {
		return i + k + len(closer)
	}

	return len(b)
}
