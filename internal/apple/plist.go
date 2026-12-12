// Package apple reads the signing assets Apple's developer tools hand
// out: provisioning profiles, certificates and App Store Connect keys.
package apple

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Normal provisioning profiles nest only a few containers. Bound recursive
// descent before processing files dropped into the app.
const maxPlistDepth = 64

// decodePlist parses an XML property list into Go values: map[string]any,
// []any, string, int64, float64, bool, time.Time and []byte.
func decodePlist(data []byte) (any, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))

	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("plist: %w", err)
		}

		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "plist" {
			v, err := nextPlistValue(dec, 0)
			if errors.Is(err, errEndOfContainer) {
				err = errors.New("empty")
			}

			if err != nil {
				return nil, fmt.Errorf("plist: %w", err)
			}

			// A plist has exactly one value. Inspect the next element rather
			// than decoding an unexpected second subtree.
			for {
				tok, err := dec.Token()
				if err != nil {
					return nil, fmt.Errorf("plist: %w", err)
				}
				switch tok.(type) {
				case xml.EndElement:
					return v, nil
				case xml.StartElement:
					return nil, errors.New("plist: multiple root values")
				}
			}
		}
	}
}

// errEndOfContainer is nextPlistValue meeting the end of the array or
// dict it was reading in, instead of a value.
var errEndOfContainer = errors.New("end of container")

func nextPlistValue(dec *xml.Decoder, depth int) (any, error) {
	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}

		switch t := tok.(type) {
		case xml.StartElement:
			if depth >= maxPlistDepth {
				return nil, errors.New("too many nested property list values")
			}

			return readPlistValue(dec, t, depth+1)
		case xml.EndElement:
			return nil, errEndOfContainer
		}
	}
}

func readPlistValue(dec *xml.Decoder, se xml.StartElement, depth int) (any, error) {
	switch se.Name.Local {
	case "dict":
		return readPlistDict(dec, depth)
	case "array":
		var out []any

		for {
			v, err := nextPlistValue(dec, depth)
			if errors.Is(err, errEndOfContainer) {
				return out, nil
			}

			if err != nil {
				return nil, err
			}

			out = append(out, v)
		}
	case "true", "false":
		if err := dec.Skip(); err != nil {
			return nil, err
		}

		return se.Name.Local == "true", nil
	}

	var text string
	if err := dec.DecodeElement(&text, &se); err != nil {
		return nil, err
	}

	text = strings.TrimSpace(text)

	switch se.Name.Local {
	case "integer":
		return strconv.ParseInt(text, 10, 64)
	case "real":
		return strconv.ParseFloat(text, 64)
	case "date":
		return time.Parse(time.RFC3339, text)
	case "data":
		return base64.StdEncoding.DecodeString(strings.Join(strings.Fields(text), ""))
	}

	return text, nil
}

func readPlistDict(dec *xml.Decoder, depth int) (map[string]any, error) {
	out := map[string]any{}

	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}

		switch t := tok.(type) {
		case xml.EndElement:
			return out, nil
		case xml.StartElement:
			if t.Name.Local != "key" {
				return nil, fmt.Errorf("plist: expected <key>, got <%s>", t.Name.Local)
			}

			var key string
			if err := dec.DecodeElement(&key, &t); err != nil {
				return nil, err
			}

			v, err := nextPlistValue(dec, depth)
			if errors.Is(err, errEndOfContainer) {
				return nil, fmt.Errorf("key %q has no value", key)
			}

			if err != nil {
				return nil, err
			}

			out[key] = v
		}
	}
}
