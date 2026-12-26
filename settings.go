package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type Settings map[string]json.RawMessage
type Document struct {
	Version  int      `json:"version"`
	Browser  string   `json:"browser"`
	Settings Settings `json:"settings"`
}

func supported(b, k string) bool {
	f, ok := fields[k]
	if b == "firefox" {
		return f.firefox != ""
	}
	return ok && f.chromium && (!f.braveOnly || b == "brave")
}

var languages = regexp.MustCompile("^[a-zA-Z]{1,8}(-[a-zA-Z0-9]{1,8})*(, *[a-zA-Z]{1,8}(-[a-zA-Z0-9]{1,8})*)*$")

func valid(k string, v json.RawMessage) bool {
	switch k {
	case "intl.selected_languages":
		var s string
		return json.Unmarshal(v, &s) == nil && len(s) <= 1024 && languages.MatchString(s)
	case "browser.toolbars.bookmarks.visibility":
		return string(v) == "\"always\"" || string(v) == "\"never\"" || string(v) == "\"newtab\""
	case "bookmark_bar.visibility_state":
		return string(v) == "0" || string(v) == "1" || string(v) == "2"
	case "webkit.webprefs.default_font_size", "webkit.webprefs.default_fixed_font_size":
		n, e := strconv.Atoi(string(v))
		return e == nil && n >= 1 && n <= 96
	}
	return string(v) == "true" || string(v) == "false"
}
func (d Document) validate() error {
	if _, ok := browsers[d.Browser]; !ok || d.Version != 1 || len(d.Settings) == 0 {
		return errors.New(msg("Invalid format or no settings to migrate.", "形式が不正、または移行できる設定がありません"))
	}
	for k, v := range d.Settings {
		if !supported(d.Browser, k) || !valid(k, v) {
			return fmt.Errorf(msg("Unsupported setting or invalid value for %s", "未対応の項目または不正な値 %s"), k)
		}
	}
	return nil
}
func keys(s Settings) []string {
	var list []string
	for k := range s {
		list = append(list, k)
	}
	sort.Strings(list)
	return list
}

// Only decode objects along the selected path. Keep unrelated numbers intact.
func object(raw []byte) (Settings, error) {
	var obj Settings
	if err := json.Unmarshal(raw, &obj); err != nil || obj == nil {
		return nil, errors.New(msg("Invalid preferences JSON object.", "設定のJSONオブジェクトが不正です"))
	}
	return obj, nil
}
func walk(obj Settings, key string, value json.RawMessage) (json.RawMessage, error) {
	head, tail, more := strings.Cut(key, ".")
	if !more {
		if value != nil {
			obj[head] = value
		}
		return obj[head], nil
	}
	child := Settings{}
	if raw, ok := obj[head]; ok {
		var err error
		child, err = object(raw)
		if err != nil {
			return nil, fmt.Errorf("%s %w", key, err)
		}
	} else if value == nil {
		return nil, nil
	}
	result, err := walk(child, tail, value)
	if err == nil && value != nil {
		obj[head], err = json.Marshal(child)
	}
	return result, err
}
func transform(browser string, raw []byte, changes Settings) (Settings, []byte, error) {
	if browser == "firefox" {
		return firefox(raw, changes)
	}
	obj, err := object(raw)
	if err != nil {
		return nil, nil, err
	}
	out := Settings{}
	for k := range fields {
		if !supported(browser, k) {
			continue
		}
		v, err := walk(obj, k, changes[k])
		if err != nil {
			return nil, nil, err
		}
		if v != nil {
			out[k] = v
		}
	}
	if len(changes) == 0 {
		return out, raw, nil
	}
	data, err := json.Marshal(obj)
	return out, data, err
}

var pref = regexp.MustCompile(`^\s*user_pref\(\s*"([^"]+)"\s*,\s*(.*?)\s*\);\s*$`)

func firefox(raw []byte, changes Settings) (Settings, []byte, error) {
	names := map[string]string{}
	for k, f := range fields {
		if f.firefox != "" {
			names[f.firefox] = k
		}
	}
	out := Settings{}
	var buf bytes.Buffer
	nl := "\n"
	if bytes.Contains(raw, []byte("\r\n")) {
		nl = "\r\n"
	}
	for _, line := range bytes.SplitAfter(raw, []byte("\n")) {
		m := pref.FindSubmatch(line)
		if m != nil && names[string(m[1])] != "" {
			k := names[string(m[1])]
			if changes[k] != nil {
				continue
			}
			v := string(m[2])
			switch k {
			case "download.prompt_for_download":
				if v == "true" || v == "false" {
					v = strconv.FormatBool(v == "false")
				}
			case "browser.enable_spellchecking":
				if v == "2" {
					delete(out, k)
					buf.Write(line)
					continue
				}
				if v == "0" || v == "1" {
					v = strconv.FormatBool(v == "1")
				}
			}
			out[k] = json.RawMessage(v)
		}
		buf.Write(line)
	}
	if buf.Len() > 0 && !bytes.HasSuffix(buf.Bytes(), []byte("\n")) {
		buf.WriteString(nl)
	}
	for _, k := range keys(changes) {
		v := string(changes[k])
		switch k {
		case "download.prompt_for_download":
			v = strconv.FormatBool(v == "false")
		case "browser.enable_spellchecking":
			if v == "true" {
				v = "1"
			} else {
				v = "0"
			}
		}
		fmt.Fprintf(&buf, "user_pref(%q, %s);%s", fields[k].firefox, v, nl)
		out[k] = changes[k]
	}
	return out, buf.Bytes(), nil
}
