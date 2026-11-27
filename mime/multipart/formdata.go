package multipart

import (
	"github.com/anton2920/gofa/bytes"
	"github.com/anton2920/gofa/context"
	"github.com/anton2920/gofa/net/url"
	"github.com/anton2920/gofa/strings"
	"github.com/anton2920/gofa/trace/trace_"
)

func ParseFormData(ctx *context.Context, contentType string, vs *url.Values, files *Files, body []byte) bool {
	t := trace_.Begin("")

	if !strings.StartsWith(contentType, "multipart/form-data") {
		trace_.End(t)
		return ctx.Err.New().S("expected 'multipart/form-data' Content-Type, got ").Q(contentType).OK()
	}

	key, boundary, ok := strings.Cut(contentType, "=")
	if (!ok) || (len(key)-len("boundary") <= 0) || (key[len(key)-len("boundary"):] != "boundary") {
		trace_.End(t)
		return ctx.Err.New().S("expected boundary in Content-Type, got '").S(key[len(key)-len("boundary"):]).S(":").S(boundary).S("'").OK()
	}

	form := bytes.AsString(body)
	var pos int
	for {
		/* Parsing boundary. */
		lineEnd := strings.FindChar(form[pos:], '\r')
		if lineEnd == 0 {
			break
		}
		if lineEnd == -1 {
			trace_.End(t)
			return ctx.Err.New().S("expected new line after boundary").OK()
		}
		if strings.Trim(form[pos:pos+lineEnd], "-") != strings.Trim(boundary, "-") {
			trace_.End(t)
			return ctx.Err.New().S("expected boundary got ").Q(form[pos : pos+lineEnd]).OK()
		}
		if form[pos+lineEnd-2:pos+lineEnd] == "--" {
			break
		}
		pos += lineEnd + len("\r\n")

		/* Parsing headers. */
		var name, filename, contentType string
		var isFile bool

		for {
			lineEnd := strings.FindChar(form[pos:], '\r')
			if lineEnd == -1 {
				trace_.End(t)
				return ctx.Err.New().S("expected new line after header").OK()
			} else if lineEnd == 0 {
				pos += len("\r\n")
				break
			}

			header := form[pos : pos+lineEnd]

			key, value, ok := strings.Cut(header, ":")
			if !ok {
				trace_.End(t)
				return ctx.Err.New().S("invalid header").OK()
			}
			value = strings.TrimSpace(value)

			switch key {
			case "Content-Disposition":
				if !strings.StartsWith(value, "form-data;") {
					trace_.End(t)
					return ctx.Err.New().S("expected 'form-data', got ").Q(value).OK()
				}

				leftover := value[len("form-data;"):]
				for len(leftover) > 0 {
					var pair string

					pair, leftover, _ = strings.Cut(leftover, ";")
					if len(pair) == 0 {
						trace_.End(t)
						return ctx.Err.New().S("expected header value, got nothing").OK()
					}

					key, value, ok := strings.Cut(pair, "=")
					if !ok {
						trace_.End(t)
						return ctx.Err.New().S("expected key=value, got ").Q(pair).OK()
					}
					value = strings.Trim(value, `"`)

					switch strings.TrimSpace(key) {
					case "name":
						name = value
					case "filename":
						filename = value
						isFile = true
					}
				}
			case "Content-Type":
				contentType = strings.Trim(value, `"`)
			}

			pos += len(header) + len("\r\n")
		}

		/* Parsing value. */
		nextBoundary := strings.FindSubstring(form[pos:], boundary)
		if nextBoundary == -1 {
			trace_.End(t)
			return ctx.Err.New().S("expected boundary after value").OK()
		}
		lineEnd = strings.FindCharReverse(form[pos:pos+nextBoundary], '\r')
		if lineEnd == -1 {
			trace_.End(t)
			return ctx.Err.New().S("expected new line after value").OK()
		}
		value := form[pos : pos+lineEnd]
		if len(name) > 0 {
			if isFile {
				files.Add(name, File{filename, contentType, strings.AsBytes(value)})
			} else {
				vs.Add(name, value)
			}
		}
		pos += lineEnd + len("\r\n")
	}

	trace_.End(t)
	return true
}
