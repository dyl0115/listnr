// Package transcript defines listnr's stable output schema.
//
// This is intentionally decoupled from whatever speech-to-text engine
// backs it today (the OpenAI API), so callers (dyboard backend, or
// anything else that shells out to listnr) have a contract that doesn't
// change if the engine underneath ever does.
package transcript

// Segment is one chunk of recognized speech with its timing.
type Segment struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Text  string  `json:"text"`
}

// Result is the full transcription output for one audio file.
type Result struct {
	Text     string    `json:"text"`
	Language string    `json:"language"`
	Duration float64   `json:"duration"`
	Segments []Segment `json:"segments"`
}
