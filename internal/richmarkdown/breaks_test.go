// SPDX-License-Identifier: Apache-2.0
package richmarkdown

import "testing"

func TestKeepLineBreaks(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		// HTML for the classic parse_mode, as a chatbot writes it for a bot.
		{"classic html", "📊 <b>TELAS</b>\n<i>Guía</i>\n\n<blockquote>🧵 <b>Nylon</b> | 💰\n🎯 <b>Uso:</b> Leggings\n☁️ Suave</blockquote>\n\n<blockquote>Dos</blockquote>",
			"📊 <b>TELAS</b><br><i>Guía</i>\n\n<blockquote>🧵 <b>Nylon</b> | 💰<br>🎯 <b>Uso:</b> Leggings<br>☁️ Suave</blockquote>\n\n<blockquote>Dos</blockquote>"},
		{"quote tags on their own lines", "Тема\n<blockquote expandable>\nраз\nдва\n</blockquote>\nпосле", "Тема\n<blockquote expandable>\nраз<br>два\n</blockquote>\nпосле"},
		{"plain text", "Введение\nПервый абзац.\n\nОсновная часть\nВторой.", "Введение<br>Первый абзац.\n\nОсновная часть<br>Второй."},
		{"typographic bullets", "Итого:\n• раз\n• два", "Итого:<br>• раз<br>• два"},
		{"bold across lines", "<b>раз\nдва</b>\nтри", "<b>раз<br>два</b><br>три"},
		{"indent of a continuation is dropped", "раз\n    два", "раз<br>два"},
		{"tag split over lines", "<a\nhref=\"https://t.me\">раз</a>\nдва", "<a\nhref=\"https://t.me\">раз</a><br>два"},

		// Markdown, where a newline may be the width of an editor.
		{"heading", "# Тема\nраз\nдва", "# Тема\nраз\nдва"},
		{"bullet", "раз\nдва\n\n- пункт", "раз\nдва\n\n- пункт"},
		{"pipe table", "раз\nдва\n\n| a | b |\n|---|---|", "раз\nдва\n\n| a | b |\n|---|---|"},
		{"table without outer pipes", "a | b\n--- | ---\n1 | 2", "a | b\n--- | ---\n1 | 2"},
		{"layout html", "<p>раз\nдва</p>\n<ul>\n<li>три</li>\n</ul>", "<p>раз\nдва</p>\n<ul>\n<li>три</li>\n</ul>"},
		{"explicit br", "раз<br/>\nдва", "раз<br/>\nдва"},

		// Markdown inside code says nothing about the text around it.
		{"comment in a code block", "раз\nдва\n```python\n# шаг\nx = 1\n```\nтри\nчетыре", "раз<br>два\n```python\n# шаг\nx = 1\n```\nтри<br>четыре"},
		{"layout tag in a code span", "тег `<div>` тут\nи тут", "тег `<div>` тут<br>и тут"},
		{"code span over lines", "`a\nb`\nв", "`a\nb`<br>в"},
		{"stray backtick", "5` тут\nраз\n\nдва ` три\nчетыре", "5` тут<br>раз\n\nдва ` три<br>четыре"},
		{"pre element", "раз\n<pre>a\n\nb</pre>\nдва\nтри", "раз\n<pre>a\n\nb</pre>\nдва<br>три"},
		{"code element", "раз\n<code>a\nb</code>\nдва", "раз<br><code>a\nb</code><br>два"},
		{"unclosed fence", "раз\nдва\n```\na\nb", "раз<br>два\n```\na\nb"},
		{"indented code", "раз\n\n    a\n    b\n\nдва\nтри", "раз\n\n    a\n    b\n\nдва<br>три"},

		{"display formula", "Где:\n$$FV=PV$$\nраз\nдва", "Где:\n$$FV=PV$$\nраз<br>два"},
		{"display formula over lines", "Где:\n$$\na\n=b\n$$\nраз", "Где:\n$$\na\n=b\n$$\nраз"},

		{"numbered list", "План:\n1. раз\n2. два\nещё\n3. три", "План:\n1. раз\n2. два<br>ещё\n3. три"},
		{"number that opens no list", "Итог\n2. два\n\n2026. Год\nраз", "Итог<br>2. два\n\n2026. Год<br>раз"},
		{"quoted lines", "до\n> раз\n> два\n> \n> три\nпосле", "до\n> раз<br>два\n> \n> три\n\nпосле"},
		{"fence in a quote", "> раз\n> ```\n> a\n> b\n> ```\n> два", "> раз\n> ```\n> a\n> b\n> ```\n> два"},
		{"rule and underline", "раз\n---\nдва\nтри", "раз\n---\nдва<br>три"},
		{"footnote", "раз[^1]\n[^1]: сноска", "раз[^1]\n[^1]: сноска"},
		{"hard break", "раз\\\nдва", "раз\\\nдва"},
		{"one line", "раз", "раз"},
		{"edge newlines", "\nраз\n", "\nраз\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := KeepLineBreaks(tc.source); got != tc.want {
				t.Fatalf("\ngot  %q\nwant %q", got, tc.want)
			}
		})
	}
}

// The fallback for a source Telegram rejects drops <br>, so a rejected break
// costs the line layout and not the reply.
func TestNormalizeFallbackUndoesLineBreaks(t *testing.T) {
	const source = "раз\nдва"
	if got := NormalizeFallback(KeepLineBreaks(source)); got != source {
		t.Fatalf("got %q want %q", got, source)
	}
}

func FuzzKeepLineBreaks(f *testing.F) {
	for _, seed := range []string{"a\nb", "> a\n```\n<pre\n$$", "`a\n\n`b\n\\", "<a\nb>\n1. x\n---"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		if len(maskLiterals(source)) != len(source) {
			t.Fatal("mask changed the length")
		}
		KeepLineBreaks(source)
	})
}
