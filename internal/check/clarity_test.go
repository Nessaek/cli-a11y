package check

import (
	"strings"
	"testing"
)

// The old rule took any line starting with a dash as proof of an options
// section, so a help with no headings at all passed while git, whose headings
// are phrased in its own words, failed. These cases pin the inversion shut.

func TestHeadingsAreFoundByShapeNotSpelling(t *testing.T) {
	cases := []struct {
		name string
		help string
		want []string
	}{
		{
			name: "a wall of flags has no headings",
			help: "usage: wall [flags]\n\n--alpha\n--beta\n--gamma\n",
			want: nil,
		},
		{
			name: "the conventional shape",
			help: "Usage: foo [options]\n\nOptions:\n  --bar    do bar\n",
			want: []string{"Options:"},
		},
		{
			name: "git's own words count",
			help: "usage: git [-v] <command>\n\nstart a working area\n   clone      Clone a repository\n   init       Create an empty repository\n\nwork on the change\n   add        Add file contents\n",
			want: []string{"start a working area", "work on the change"},
		},
		{
			name: "a localised heading counts",
			help: "Utilisation : prog [options]\n\nOptions :\n  --aide    affiche l'aide\n",
			want: []string{"Options :"},
		},
		{
			name: "prose with nothing under it is not a heading",
			help: "usage: foo [opts]\n\nfoo does a thing. Pass --bar to bar it, or --baz to baz it instead.\n",
			want: nil,
		},
		{
			name: "a blank line between heading and content is allowed",
			help: "Usage: foo [options]\n\nCommands\n\n  build    build it\n",
			want: []string{"Commands"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := headings(c.help)
			if strings.Join(got, "|") != strings.Join(c.want, "|") {
				t.Errorf("headings:\n got %q\nwant %q", got, c.want)
			}
		})
	}
}

func TestSynopsisIsRecognisedWithoutTheWordUsage(t *testing.T) {
	cases := []struct {
		name string
		help string
		want bool
	}{
		{"the English word", "Usage: foo [options]\n", true},
		{"synopsis, as man pages say", "SYNOPSIS\n  foo [options]\n", true},
		{"localised, but shaped like one", "Utilisation : prog [options] <chemin>\n", true},
		{"no placeholders and no word", "foo bar baz\nsome prose about nothing\n", false},
		{"placeholders too far down to be a synopsis", strings.Repeat("prose\n", 20) + "foo [options]\n", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := synopsis(c.help); got != c.want {
				t.Errorf("synopsis = %v, want %v", got, c.want)
			}
		})
	}
}
