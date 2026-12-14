package charset

import "testing"

func TestDecode(t *testing.T) {
	for _, c := range []struct {
		in             []byte
		name, fallback string
		want           string
	}{
		{[]byte{0x8f, 0xe0, 0xa8, 0xa2, 0xa5, 0xe2}, "CP866", "", "Привет"},
		{[]byte{0x8f, 0xe0, 0xa8, 0xa2, 0xa5, 0xe2}, "", "CP866", "Привет"},
		{[]byte("plain"), "", "CP866", "plain"},
		{[]byte("Привет"), "NOSUCH", "CP866", "Привет"}, // valid UTF-8
		{[]byte{0xf0, 0xd2, 0xc9}, "KOI8-R", "", "При"},
		{[]byte{0xe9}, "", "", "é"}, // no fallback: Latin-1
		// IBMPC is the writer's DOS codepage: the reader's, if DOS.
		{[]byte{0x8f, 0xe0, 0xa8, 0xa2, 0xa5, 0xe2}, "IBMPC", "CP866", "Привет"},
		{[]byte{0x8f, 0xe0, 0xa8, 0xa2, 0xa5, 0xe2}, "IBMPC 2", "+7_FIDO", "Привет"},
		{[]byte{0x82}, "IBMPC", "CP850", "é"},
		{[]byte{0x82}, "IBMPC", "CP1251", "é"}, // not DOS: CP437
		{[]byte{0x82}, "IBMPC", "", "é"},
	} {
		if got := Decode(c.in, c.name, c.fallback); got != c.want {
			t.Errorf("Decode(%x, %q, %q) = %q, want %q", c.in, c.name, c.fallback, got, c.want)
		}
	}
}

func TestResolve(t *testing.T) {
	for _, c := range [][3]string{
		{"IBMPC", "CP866", "CP866"},
		{"ibmpc", "+7_FIDO", "+7_FIDO"},
		{"IBMPC", "CP1251", "IBMPC"},
		{"IBMPC", "", "IBMPC"},
		{"KOI8-R", "CP866", "KOI8-R"},
		{"", "CP866", ""},
	} {
		if got := Resolve(c[0], c[1]); got != c[2] {
			t.Errorf("Resolve(%q, %q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
	e, _ := For(Resolve("IBMPC", "CP866"))
	if out, chrs := e.Encode("Тема"); chrs != "CP866 2" || string(out[0]) != "\x92\xa5\xac\xa0" {
		t.Errorf("IBMPC area written as %q %q", out, chrs)
	}
}

func TestEncode(t *testing.T) {
	e, ok := For("+7_FIDO")
	if !ok {
		t.Fatal("+7_FIDO unknown")
	}
	out, chrs := e.Encode("Тема", "ok")
	if chrs != "CP866 2" || string(out[0]) != "\x92\xa5\xac\xa0" || string(out[1]) != "ok" {
		t.Errorf("%q %q", out, chrs)
	}
	if _, chrs := e.Encode("only ascii"); chrs != "" {
		t.Errorf("ascii: %q", chrs)
	}
	// CP866 has no '€': everything goes as UTF-8.
	out, chrs = e.Encode("Тема", "5 €")
	if chrs != "UTF-8 4" || string(out[0]) != "Тема" {
		t.Errorf("fallback: %q %q", out, chrs)
	}
	if _, ok := For("EBCDIC"); ok || Known("EBCDIC") {
		t.Error("EBCDIC known")
	}
	if Ident("cp866 2") != "CP866" || Ident("") != "" {
		t.Error("Ident")
	}
}
