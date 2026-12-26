package main

import (
	"os"
	"strings"
)

var japanese = detectJapanese(systemJapanese)

func detectJapanese(fallback func() bool) bool {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANGUAGE", "LANG"} {
		value := strings.TrimSpace(os.Getenv(key))
		if value == "" {
			continue
		}
		lang, _, _ := strings.Cut(value, ":")
		return isJapanese(lang)
	}
	return fallback()
}

func isJapanese(locale string) bool {
	if i := strings.IndexAny(locale, "-_.@"); i >= 0 {
		locale = locale[:i]
	}
	return strings.EqualFold(locale, "ja")
}

func msg(en, ja string) string {
	if japanese {
		return ja
	}
	return en
}

func usage() string {
	return msg("Usage", "使い方") + "\n" +
		"  browser-settings list BROWSER\n" +
		"  browser-settings export BROWSER FILE [--profile DIR]\n" +
		"  browser-settings import BROWSER FILE [--profile DIR] [--apply]\n" +
		"BROWSER = brave, chrome, edge, chromium, vivaldi, firefox\n" +
		msg("Imports preview changes by default. Use --apply to save them.",
			"インポートは既定で差分のみ表示します。保存するには --apply を指定してください。")
}
