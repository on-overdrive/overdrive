package terminals

import "testing"

func TestAnswersTheColorQueries(t *testing.T) {
	colors := Colors{Foreground: "#e6e6e6", Background: "#18181b"}
	cases := []struct {
		name   string
		chunks []string
		want   string
	}{
		{"background with ST", []string{"before\x1b]11;?\x1b\\after"}, "\x1b]11;rgb:1818/1818/1b1b\x1b\\"},
		{"foreground with BEL", []string{"\x1b]10;?\x07"}, "\x1b]10;rgb:e6e6/e6e6/e6e6\x07"},
		{"split across chunks", []string{"text\x1b]1", "1;?\x07"}, "\x1b]11;rgb:1818/1818/1b1b\x07"},
		{"answered once", []string{"\x1b]11;?\x07", "more output"}, "\x1b]11;rgb:1818/1818/1b1b\x07"},
		{"both queries", []string{"\x1b]10;?\x07\x1b]11;?\x07"}, "\x1b]10;rgb:e6e6/e6e6/e6e6\x07\x1b]11;rgb:1818/1818/1b1b\x07"},
		{"a color set, not asked", []string{"\x1b]11;#000000\x07"}, ""},
		{"other sequences", []string{"\x1b]133;A\x07\x1b[31mred"}, ""},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var answerer colorAnswerer
			got := ""
			for _, chunk := range testCase.chunks {
				got += string(answerer.answers([]byte(chunk), colors))
			}
			if got != testCase.want {
				t.Fatalf("answers = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestParsesTheColorsOfTheTheme(t *testing.T) {
	cases := []struct {
		color            string
		red, green, blue uint8
		ok               bool
	}{
		{"#18181b", 0x18, 0x18, 0x1b, true},
		{"#fff", 0xff, 0xff, 0xff, true},
		{"#11223344", 0x11, 0x22, 0x33, true},
		{"rgba(0, 0, 0, 0.5)", 0, 0, 0, false},
	}
	for _, testCase := range cases {
		red, green, blue, ok := parseHexColor(testCase.color)
		if ok != testCase.ok || red != testCase.red || green != testCase.green || blue != testCase.blue {
			t.Errorf("%s = %d %d %d %v", testCase.color, red, green, blue, ok)
		}
	}
}
