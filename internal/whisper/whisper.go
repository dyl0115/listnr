// Package whisper shells out to a whisper.cpp binary (whisper-cli / main)
// to transcribe audio, and parses its timestamped stdout output into
// listnr's own transcript.Result schema.
//
// Parsing stdout rather than whisper.cpp's JSON export is deliberate:
// the JSON schema has changed across whisper.cpp releases, while the
// "[hh:mm:ss.mmm --> hh:mm:ss.mmm]  text" line format has stayed stable
// for a long time.
package whisper

import (
	"bufio"
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/dyl0115/listnr/internal/transcript"
)

// Options configures a single transcription run.
type Options struct {
	AudioPath  string
	ModelPath  string
	Language   string
	WhisperBin string
}

var lineRe = regexp.MustCompile(
	`^\[(\d\d):(\d\d):(\d\d)\.(\d\d\d) --> (\d\d):(\d\d):(\d\d)\.(\d\d\d)\]\s*(.*)$`,
)

// Transcribe runs the configured whisper.cpp binary against AudioPath and
// returns the parsed result.
func Transcribe(opts Options) (*transcript.Result, error) {
	if opts.ModelPath == "" {
		return nil, fmt.Errorf("no whisper model configured (pass --model or set LISTNR_MODEL_PATH)")
	}
	if opts.WhisperBin == "" {
		opts.WhisperBin = "whisper-cli"
	}

	if _, err := exec.LookPath(opts.WhisperBin); err != nil {
		return nil, fmt.Errorf("%q not found on PATH (install whisper.cpp, or point --whisper-bin at it): %w", opts.WhisperBin, err)
	}

	args := []string{
		"-m", opts.ModelPath,
		"-f", opts.AudioPath,
		"-l", opts.Language,
	}

	cmd := exec.Command(opts.WhisperBin, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s failed: %w\n%s", opts.WhisperBin, err, stderr.String())
	}

	return parseOutput(stdout.String(), opts.Language)
}

func parseOutput(output, language string) (*transcript.Result, error) {
	scanner := bufio.NewScanner(strings.NewReader(output))
	segments := []transcript.Segment{}
	textParts := make([]string, 0)
	var lastEnd float64

	for scanner.Scan() {
		m := lineRe.FindStringSubmatch(scanner.Text())
		if m == nil {
			continue
		}
		start := toSeconds(m[1], m[2], m[3], m[4])
		end := toSeconds(m[5], m[6], m[7], m[8])
		text := strings.TrimSpace(m[9])
		if text == "" {
			continue
		}
		segments = append(segments, transcript.Segment{Start: start, End: end, Text: text})
		textParts = append(textParts, text)
		lastEnd = end
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(segments) == 0 {
		return nil, fmt.Errorf("no transcript segments found in whisper.cpp output; is the audio silent or the binary misbehaving?")
	}

	return &transcript.Result{
		Text:     strings.Join(textParts, " "),
		Language: language,
		Duration: lastEnd,
		Segments: segments,
	}, nil
}

func toSeconds(h, m, s, ms string) float64 {
	hh, _ := strconv.Atoi(h)
	mm, _ := strconv.Atoi(m)
	ss, _ := strconv.Atoi(s)
	mmm, _ := strconv.Atoi(ms)
	return float64(hh*3600+mm*60+ss) + float64(mmm)/1000.0
}
