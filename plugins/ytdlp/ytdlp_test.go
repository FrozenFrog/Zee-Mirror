package ytdlp

import (
	"slices"
	"strings"
	"testing"

	"zee-mirror/internal/domain"
)

func TestYoutubeReferer(t *testing.T) {
	youtube := []string{"https://youtu.be/DKqoqfoLqNQ?si=x", "https://www.youtube.com/watch?v=1", "https://m.youtube.com/shorts/1", "https://music.youtube.com/watch?v=1"}
	other := []string{"https://x.com/yess_bi/status/2108211995975766207", "https://www.tiktok.com/@a/video/1", "https://notyoutube.com/a", "::bad"}
	for _, u := range youtube {
		if len(youtubeReferer(u)) == 0 {
			t.Errorf("%s: expected the YouTube Referer", u)
		}
	}
	for _, u := range other {
		if got := youtubeReferer(u); got != nil {
			t.Errorf("%s: unexpected headers %v", u, got)
		}
	}
}

func TestVideoHeight(t *testing.T) {
	for in, want := range map[string]string{
		"1080p": "1080", "720": "720", "4K": "2160", "8k": "4320",
		"best": "", "": "", "audio": "", "abc": "",
	} {
		if got := videoHeight(in); got != want {
			t.Errorf("videoHeight(%q) = %q; want %q", in, got, want)
		}
	}
}

func argAfter(args []string, flag string) string {
	if i := slices.Index(args, flag); i >= 0 && i+1 < len(args) {
		return args[i+1]
	}
	return ""
}

func TestBuildYTDLPArgs(t *testing.T) {
	e := &Engine{ConfigDir: t.TempDir()}
	const url = "https://youtube.com/watch?v=1"

	args := e.buildYTDLPArgs(&domain.Task{URL: url, Quality: "1080p"}, "/out")
	if got := argAfter(args, "-f"); !strings.Contains(got, "height<=?1080]") {
		t.Errorf("1080p format = %q; want a 1080 height limit", got)
	}

	args = e.buildYTDLPArgs(&domain.Task{URL: url, Quality: "best"}, "/out")
	if slices.Contains(args, "-f") {
		t.Errorf("best quality should not pass -f: %v", args)
	}

	args = e.buildYTDLPArgs(&domain.Task{URL: url, Quality: "audio"}, "/out")
	if !slices.Contains(args, "-x") || argAfter(args, "--audio-format") != "mp3" || slices.Contains(args, "--merge-output-format") {
		t.Errorf("audio args = %v", args)
	}

	args = e.buildYTDLPArgs(&domain.Task{URL: url, Quality: "audio:opus", FileName: "Song.mp3"}, "/out")
	if argAfter(args, "--audio-format") != "opus" {
		t.Errorf("audio:opus format = %q", argAfter(args, "--audio-format"))
	}
	if got := argAfter(args, "-o"); got != "/out/Song.%(ext)s" {
		t.Errorf("output = %q; want the extension left to yt-dlp", got)
	}
}
