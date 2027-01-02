package version

import "testing"

func TestParse(t *testing.T) {
	for in, want := range map[string]Semver{"1.2.3": {1, 2, 3}, "1.2.3-dev": {1, 2, 3}, "10.0.12+7": {10, 0, 12}} {
		if got, ok := Parse(in); !ok || got != want {
			t.Errorf("Parse(%q) = %v, %v; want %v", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "dev", "1.2", "1.2.3.4", "a.b.c", "1.-2.3", "01.2.3", "1..3"} {
		if _, ok := Parse(in); ok {
			t.Errorf("Parse(%q) accepted", in)
		}
	}
}

func TestLess(t *testing.T) {
	cases := []struct {
		a, b string
		less bool
	}{
		{"1.9.0", "1.10.0", true},
		{"1.10.0", "1.9.0", false},
		{"1.1.0", "1.1.0", false},
		{"1.1.9", "2.0.0", true},
		{"2.0.0", "1.99.99", false},
	}
	for _, c := range cases {
		a, _ := Parse(c.a)
		b, _ := Parse(c.b)
		if a.Less(b) != c.less {
			t.Errorf("%s < %s = %v, want %v", c.a, c.b, !c.less, c.less)
		}
	}
}

func TestMinAndroidParses(t *testing.T) {
	if _, ok := Parse(MinAndroid); !ok {
		t.Fatalf("MinAndroid %q is not MAJOR.MINOR.PATCH", MinAndroid)
	}
}

func TestAPKURL(t *testing.T) {
	defer func(v string) { Current = v }(Current)

	Current = "dev"
	if got := APKURL(); got != "https://github.com/FarizInk/wangku/releases/latest/download/wangku.apk" {
		t.Errorf("dev: %s", got)
	}
	Current = "1.2.0"
	if got := APKURL(); got != "https://github.com/FarizInk/wangku/releases/download/android-v1.2.0/wangku.apk" {
		t.Errorf("1.2.0: %s", got)
	}
}
