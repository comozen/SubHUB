package danmaku

import (
	"bytes"
	"fmt"
	"strings"
)

// XMLSerializer converts normalized DanmakuItem list to B站 XML format.
type XMLSerializer struct{}

// Serialize writes the danmaku as B站 XML bytes.
func (x *XMLSerializer) Serialize(d *Danmaku) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8"?><i>`)
	for _, item := range d.Items {
		progress := float64(item.Progress) / 1000.0
		p := fmt.Sprintf("%0.2f,%d,%d,%d,%d,%d,%s,%s,%d",
			progress, item.Mode, item.FontSize, item.Color,
			item.Created, item.Pool, item.Author, item.ID, item.SourWeight)
		escaped := xmlEscape(item.Content)
		buf.WriteString(fmt.Sprintf(`<d p="%s">%s</d>`, p, escaped))
	}
	buf.WriteString(`</i>`)
	return buf.Bytes(), nil
}

func xmlEscape(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '&':
			b.WriteString("&amp;")
		case '"':
			b.WriteString("&quot;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}