package policy

import "testing"

func TestWithoutQueryParam(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"https://a.example/d/x?token=s3&name=Ann", "https://a.example/d/x?name=Ann"},
		{"https://a.example/d/x?name=Ann&token=s3#top", "https://a.example/d/x?name=Ann#top"},
		{"https://a.example/d/x?token=s3", "https://a.example/d/x"},
		{"https://a.example//d/x?token=s3&hub=%2Fcollab", "https://a.example//d/x?hub=%2Fcollab"},
		{"https://a.example/d/x?tokens=1&x=token", "https://a.example/d/x?tokens=1&x=token"},
		{"https://a.example/d/x?to%6Ben=s3&a=1", "https://a.example/d/x?a=1"},
		{"https://a.example/d/x", "https://a.example/d/x"},
	} {
		if got := WithoutQueryParam(c.in, "token"); got != c.want {
			t.Errorf("WithoutQueryParam(%q) = %q; want %q", c.in, got, c.want)
		}
	}
}
