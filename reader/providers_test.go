package reader

import "testing"

func TestProviderLinks(t *testing.T) {
	for link, expected := range map[string]string{
		"https://chatgpt.com/s/cx_0123456789abcdef0123456789abcdef":                              "Codex",
		"https://chatgpt.com/s/cx_0123456789abcdef0123456789abcdef?no_universal_links=1":         "Codex",
		"https://chatgpt.com/s/cx_0123456789abcdef0123456789abcdef?no_universal_links=1&token=x": "",
		"https://chatgpt.com/s/cx_wrong":                                                         "",
		"https://chatgpt.com/codex/tasks/123456":                                                 "",
		"https://share.gemini.google/AbcDeFgHij":                                                 "Gemini",
		"https://gemini.google.com/share/abcdef123456":                                           "Gemini",
		"https://chatgpt.com/share/12345678-1234-1234-1234-123456789abc":                         "ChatGPT",
		"https://claude.ai/share/12345678-1234-1234-1234-123456789abc":                           "Claude",
		"https://cursor.com/s/abc123":                                                            "Cursor",
		"https://cursor.com/dashboard/shared-chats?shareId=abc123":                               "",
		"https://v0.app/sample/chat/hello-world":                                                 "v0",
		"https://www.perplexity.ai/session/12345678-1234-1234-1234-123456789abc":                 "Perplexity",
		"https://grok.com/share/abc123456789":                                                    "Grok",
		"https://claude.ai/chat/12345678-1234-1234-1234-123456789abc":                            "",
		"https://example.lovable.app/":                                                           "",
		"https://replit.com/join/abc":                                                            "",
		"https://bolt.new/":                                                                      "",
		"https://cursor.com/s/abc123?key=private":                                                "",
		"https://gemini.google.com.example.org/share/abcdef123456":                               "",
	} {
		if got := providerName(link); got != expected {
			t.Errorf("%s matched %q, want %q", link, got, expected)
		}
	}
}

func TestModelTags(t *testing.T) {
	seen := map[string]bool{}
	for _, name := range Models {
		if name == "" || seen[name] {
			t.Fatalf("invalid or duplicate tag %q", name)
		}
		seen[name] = true
	}
	for _, name := range []string{"GPT-5", "Claude Sonnet 4.6", "Gemini 3 Pro", "Composer", "v0"} {
		if !seen[name] {
			t.Errorf("missing tag %q", name)
		}
	}
}
