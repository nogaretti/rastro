package hypr

import (
	"reflect"
	"testing"
)

func TestParseEvent(t *testing.T) {
	tests := []struct {
		line    string
		want    Event
		wantErr bool
	}{
		{"activewindow>>kitty,titulo", Event{"activewindow", "kitty,titulo"}, false},
		{"submap>>", Event{"submap", ""}, false},
		{"windowtitlev2>>abc,a>>b", Event{"windowtitlev2", "abc,a>>b"}, false},
		{"linha sem separador", Event{}, true},
		{">>sem nome", Event{}, true},
	}

	for _, tt := range tests {
		got, err := ParseEvent(tt.line)
		if (err != nil) != tt.wantErr {
			t.Errorf("ParseEvent(%q) err = %v, wantErr %v", tt.line, err, tt.wantErr)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseEvent(%q) = %+v, want %+v", tt.line, got, tt.want)
		}
	}
}

func TestArgs(t *testing.T) {
	tests := []struct {
		data string
		n    int
		want []string
	}{
		{"kitty,titulo, com virgula", 2, []string{"kitty", "titulo, com virgula"}},
		{"5590a98d,2,firefox,Google, Inc", 4, []string{"5590a98d", "2", "firefox", "Google, Inc"}},
		{"abc", 3, []string{"abc", "", ""}},
		{"", 2, []string{"", ""}},
	}

	for _, tt := range tests {
		got := Event{Name: "x", Data: tt.data}.Args(tt.n)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("Args(%q, %d) = %q, want %q", tt.data, tt.n, got, tt.want)
		}
	}
}
