package main

import (
	"encoding/json"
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
	return ok && f.chromium && (!f.braveOnly || b == "brave")
}

var languages = regexp.MustCompile("^[a-zA-Z]{1,8}(-[a-zA-Z0-9]{1,8})*(, *[a-zA-Z]{1,8}(-[a-zA-Z0-9]{1,8})*)*$")

func valid(k string, v json.RawMessage) bool {
	switch k {
	case "intl.selected_languages":
		var s string
		return json.Unmarshal(v, &s) == nil && len(s) <= 1024 && languages.MatchString(s)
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
		return fmt.Errorf("形式が不正、または移行できる設定がありません")
	}
	for k, v := range d.Settings {
		if !supported(d.Browser, k) || !valid(k, v) {
			return fmt.Errorf("未対応の項目または不正な値 %s", k)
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
		return nil, fmt.Errorf("設定のJSONオブジェクトが不正です")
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
