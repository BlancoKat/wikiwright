package parser

import (
	"html"
	"regexp"
	"strconv"
	"strings"
)

// safeHTMLAttrs turns a wikitext or HTML attribute string into a safe
// attribute list for a table element. Event handlers, URLs, and unknown
// attributes are dropped. The result is either empty or starts with a space.
func safeHTMLAttrs(raw, tag string) string {
	class := ""
	var styles []string
	extra := map[string]string{}
	for _, kv := range scanAttrs(raw) {
		k, v := kv[0], kv[1]
		switch k {
		case "class":
			if c := sanitizeClass(v); c != "" {
				if class == "" {
					class = c
				} else {
					class = sanitizeClass(class + " " + c)
				}
			}
		case "style":
			if s := sanitizeStyle(v); s != "" {
				styles = append(styles, s)
			}
		default:
			if clean, ok := cleanPresentational(tag, k, v); ok {
				extra[k] = clean
			}
		}
	}
	if tag == "table" {
		if b, ok := extra["border"]; ok && b != "0" {
			class = addClass(class, "wikiwright-bordered")
		}
	}
	var b strings.Builder
	if class != "" {
		b.WriteString(` class="`)
		b.WriteString(html.EscapeString(class))
		b.WriteString(`"`)
	}
	if len(styles) > 0 {
		b.WriteString(` style="`)
		b.WriteString(html.EscapeString(strings.Join(styles, "; ")))
		b.WriteString(`"`)
	}
	for _, k := range []string{
		"border", "cellpadding", "cellspacing", "colspan", "rowspan",
		"align", "valign", "width", "height", "scope", "abbr", "bgcolor", "summary",
	} {
		if v, ok := extra[k]; ok {
			b.WriteByte(' ')
			b.WriteString(k)
			b.WriteString(`="`)
			b.WriteString(html.EscapeString(v))
			b.WriteString(`"`)
		}
	}
	return b.String()
}

func addClass(class, token string) string {
	if class == "" {
		return token
	}
	if strings.Contains(" "+class+" ", " "+token+" ") {
		return class
	}
	return class + " " + token
}

func scanAttrs(s string) [][2]string {
	var out [][2]string
	i := 0
	for i < len(s) {
		for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r' || s[i] == '/') {
			i++
		}
		if i >= len(s) {
			break
		}
		if !isNameStart(s[i]) {
			for i < len(s) && s[i] != ' ' && s[i] != '\t' && s[i] != '\n' && s[i] != '\r' {
				i++
			}
			continue
		}
		start := i
		i++
		for i < len(s) && (isNameChar(s[i]) || s[i] == '-' || s[i] == ':') {
			i++
		}
		key := strings.ToLower(s[start:i])
		for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
			i++
		}
		if i >= len(s) || s[i] != '=' {
			continue
		}
		i++
		for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
			i++
		}
		if i >= len(s) {
			break
		}
		var val string
		if s[i] == '"' || s[i] == '\'' {
			q := s[i]
			i++
			vstart := i
			for i < len(s) && s[i] != q {
				i++
			}
			val = s[vstart:i]
			if i < len(s) {
				i++
			}
		} else {
			vstart := i
			for i < len(s) && s[i] != ' ' && s[i] != '\t' && s[i] != '\n' && s[i] != '\r' && s[i] != '>' {
				i++
			}
			val = s[vstart:i]
		}
		out = append(out, [2]string{key, val})
	}
	return out
}

var classTokenRe = regexp.MustCompile(`^[A-Za-z_][-A-Za-z0-9_]*$`)

func sanitizeClass(s string) string {
	var out []string
	seen := map[string]bool{}
	for _, tok := range strings.Fields(s) {
		if len(out) >= 24 || len(tok) > 64 || !classTokenRe.MatchString(tok) || seen[tok] {
			continue
		}
		seen[tok] = true
		out = append(out, tok)
	}
	return strings.Join(out, " ")
}

func stylePropOK(p string) bool {
	switch p {
	case "color", "background", "background-color",
		"text-align", "vertical-align",
		"font-weight", "font-style", "font-size", "white-space", "line-height",
		"width", "min-width", "max-width", "height", "min-height", "max-height",
		"padding", "padding-left", "padding-right", "padding-top", "padding-bottom",
		"margin", "margin-left", "margin-right", "margin-top", "margin-bottom",
		"border", "border-width", "border-style", "border-color",
		"border-left", "border-right", "border-top", "border-bottom",
		"border-collapse", "border-spacing", "caption-side",
		"word-break", "overflow-wrap":
		return true
	default:
		return false
	}
}

func sanitizeStyle(s string) string {
	var out []string
	for _, part := range strings.Split(s, ";") {
		if len(out) >= 32 {
			break
		}
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		colon := strings.IndexByte(part, ':')
		if colon <= 0 {
			continue
		}
		prop := strings.ToLower(strings.TrimSpace(part[:colon]))
		if !stylePropOK(prop) {
			continue
		}
		val := strings.Join(strings.Fields(part[colon+1:]), " ")
		if !styleValueOK(val) {
			continue
		}
		out = append(out, prop+": "+val)
	}
	return strings.Join(out, "; ")
}

func styleValueOK(v string) bool {
	if v == "" || len(v) > 160 {
		return false
	}
	low := strings.ToLower(v)
	for _, bad := range []string{
		"url", "expression", "javascript", "import", "binding", "behavior",
		"image-set", "image(", "var(", "attr(", "\\", "@", "/*", "*/", "charset",
	} {
		if strings.Contains(low, bad) {
			return false
		}
	}
	depth := 0
	for _, r := range v {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '#' || r == '%' || r == ',' || r == '.' || r == '+' || r == '-' || r == ' ' || r == '(' || r == ')' || r == '/' || r == '!':
		default:
			return false
		}
		switch r {
		case '(':
			depth++
			if depth > 2 {
				return false
			}
		case ')':
			depth--
			if depth < 0 {
				return false
			}
		}
	}
	return depth == 0
}

func cleanPresentational(tag, key, val string) (string, bool) {
	switch key {
	case "colspan", "rowspan":
		if tag != "td" && tag != "th" {
			return "", false
		}
		n, ok := cleanInt(val, 2, 1000)
		if !ok {
			return "", false
		}
		return n, true
	case "border":
		if tag != "table" {
			return "", false
		}
		return cleanInt(val, 0, 20)
	case "cellpadding", "cellspacing":
		if tag != "table" {
			return "", false
		}
		return cleanInt(val, 0, 40)
	case "align":
		if tag == "caption" {
			return oneOf(val, "left", "center", "right", "top", "bottom")
		}
		return oneOf(val, "left", "center", "right", "justify")
	case "valign":
		if tag == "table" || tag == "caption" {
			return "", false
		}
		return oneOf(val, "top", "middle", "bottom", "baseline")
	case "width":
		if tag != "table" && tag != "td" && tag != "th" {
			return "", false
		}
		return cleanLength(val)
	case "height":
		if tag != "td" && tag != "th" {
			return "", false
		}
		return cleanLength(val)
	case "scope":
		if tag != "th" && tag != "td" {
			return "", false
		}
		return oneOf(val, "row", "col", "rowgroup", "colgroup")
	case "abbr":
		if tag != "th" && tag != "td" {
			return "", false
		}
		v := strings.TrimSpace(val)
		if v == "" || len(v) > 200 || strings.ContainsAny(v, "\n\r") {
			return "", false
		}
		return v, true
	case "bgcolor":
		return cleanColor(val)
	case "summary":
		if tag != "table" {
			return "", false
		}
		v := strings.TrimSpace(val)
		if v == "" || len(v) > 300 || strings.ContainsAny(v, "\n\r") {
			return "", false
		}
		return v, true
	default:
		return "", false
	}
}

func cleanInt(v string, min, max int) (string, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n < min || n > max {
		return "", false
	}
	return strconv.Itoa(n), true
}

var lengthRe = regexp.MustCompile(`^(?i)\d+(?:\.\d+)?(?:px|em|rem|%)?$`)

func cleanLength(v string) (string, bool) {
	v = strings.TrimSpace(v)
	if !lengthRe.MatchString(v) || len(v) > 16 {
		return "", false
	}
	return v, true
}

func oneOf(v string, allowed ...string) (string, bool) {
	v = strings.ToLower(strings.TrimSpace(v))
	for _, a := range allowed {
		if v == a {
			return v, true
		}
	}
	return "", false
}

var hexColorRe = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)

var namedColors = map[string]bool{
	"black": true, "white": true, "silver": true, "gray": true, "grey": true,
	"red": true, "maroon": true, "yellow": true, "olive": true, "lime": true,
	"green": true, "aqua": true, "teal": true, "blue": true, "navy": true,
	"fuchsia": true, "purple": true, "orange": true, "transparent": true,
	"lightgrey": true, "lightgray": true, "darkgray": true, "darkgrey": true,
	"whitesmoke": true, "gainsboro": true,
}

func cleanColor(v string) (string, bool) {
	v = strings.TrimSpace(v)
	if hexColorRe.MatchString(v) {
		return strings.ToLower(v), true
	}
	low := strings.ToLower(v)
	if namedColors[low] {
		return low, true
	}
	return "", false
}
