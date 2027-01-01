package richtext

import "testing"

func TestStrip(t *testing.T) {
	for in, want := range map[string]string{
		"<color=orange>Name</color>":        "Name",
		"<b><color=#ff0000>X</color></b>":   "X",
		"<COLOR=Red>A</Color><i>B</I>":      "AB",
		"<size=20>Big</size> <sup>up</sup>": "Big up",
		"<sub>low</sub><u>u</u><s>s</s>":    "lowus",
		"<#00ff00>Green":                    "Green",
		`<color="blue">Quoted</color>`:      "Quoted",
		"One <b></b> Two":                   "One Two",

		// Cut off or never closed.
		"<color=orang":                   "",
		"<color=orange Name":             "Name",
		"<color=orange Name</color>":     "Name",
		"Name <color=#ff":                "Name",
		"<b>Bold":                        "Bold",
		"<color=red>Name</color":         "Name",
		"<b><color=#ff0000>X</color></b": "X",

		// Not markup.
		"":              "",
		"Plain  Name":   "Plain  Name",
		"I <3 Frets":    "I <3 Frets",
		"a < b > c":     "a < b > c",
		"<Intro> Song":  "<Intro> Song",
		"<br> stays":    "<br> stays",
		"<bass> solo":   "<bass> solo",
		"夜明け <b>太字</b>": "夜明け 太字",
	} {
		if got := Strip(in); got != want {
			t.Errorf("Strip(%q) = %q, want %q", in, got, want)
		}
	}
}
