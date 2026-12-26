package main

var browsers = map[string]struct {
	desktop, linux string
	processes      []string
}{
	"chrome":   {"Google/Chrome", "google-chrome", []string{"chrome", "Google Chrome", "google-chrome"}},
	"edge":     {"Microsoft/Edge", "microsoft-edge", []string{"msedge", "Microsoft Edge", "microsoft-edge"}},
	"chromium": {"Chromium", "chromium", []string{"chrome", "chromium", "Chromium", "chromium-browser"}},
	"vivaldi":  {"Vivaldi", "vivaldi", []string{"vivaldi", "Vivaldi", "vivaldi-bin"}},
	"firefox":  {"Firefox", "firefox", []string{"firefox", "firefox-bin", "Firefox"}},
	"brave":    {"BraveSoftware/Brave-Browser", "BraveSoftware/Brave-Browser", []string{"brave", "Brave Browser", "brave-browser"}},
}
var fields = map[string]struct {
	chromium, braveOnly bool
	firefox             string
}{
	"brave.tabs.vertical_tabs_collapsed":          {true, true, ""},
	"browser.enable_spellchecking":                {true, false, "layout.spellcheckDefault"},
	"bookmark_bar.show_on_all_tabs":               {true, false, ""},
	"bookmark_bar.visibility_state":               {true, true, ""},
	"brave.tabs.vertical_tabs_enabled":            {true, true, ""},
	"enable_do_not_track":                         {true, false, "privacy.donottrackheader.enabled"},
	"brave.new_tab_page.show_rewards":             {true, true, ""},
	"brave.shields.stats_badge_visible":           {true, true, ""},
	"brave.omnibox.commander_suggestions_enabled": {true, true, ""},
	"browser.tabs.loadInBackground":               {false, false, "browser.tabs.loadInBackground"},
	"browser.toolbars.bookmarks.visibility":       {false, false, "browser.toolbars.bookmarks.visibility"},
	"brave.enable_window_closing_confirm":         {true, true, ""},
	"brave.new_tab_page.show_brave_news":          {true, true, ""},
	"webkit.webprefs.default_fixed_font_size":     {true, false, ""},
	"webkit.webprefs.default_font_size":           {true, false, ""},
	"brave.show_bookmarks_button":                 {true, true, ""},
	"browser.tabs.warnOnClose":                    {false, false, "browser.tabs.warnOnClose"},
	"download.prompt_for_download":                {true, false, "browser.download.useDownloadDir"},
	"brave.shields.advanced_view_enabled":         {true, true, ""},
	"brave.omnibox.history_suggestions_enabled":   {true, true, ""},
	"brave.show_side_panel_button":                {true, true, ""},
	"browser.newtabpage.enabled":                  {false, false, "browser.newtabpage.enabled"},
	"search.suggest_enabled":                      {true, false, "browser.search.suggest.enabled"},
	"brave.location_bar_is_wide":                  {true, true, ""},
	"brave.new_tab_page.show_background_image":    {true, true, ""},
	"intl.selected_languages":                     {true, false, "intl.accept_languages"},
	"brave.new_tab_page.show_stats":               {true, true, ""},
	"browser.ctrl_tab_mru":                        {true, false, ""},
	"browser.show_home_button":                    {true, false, ""},
	"browser.tabs.insertAfterCurrent":             {false, false, "browser.tabs.insertAfterCurrent"},
	"translate.enabled":                           {true, false, ""},
	"brave.new_tab_page.show_brave_vpn":           {true, true, ""},
	"browser.compactmode.show":                    {false, false, "browser.compactmode.show"},
}
