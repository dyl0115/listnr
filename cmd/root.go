package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/dyl0115/listnr/internal/whisper"
	"github.com/spf13/cobra"
)

var (
	modelPath  string
	language   string
	whisperBin string
	asJSON     bool
)

var rootCmd = &cobra.Command{
	Use:   "listnr [audio file]",
	Short: "Local speech-to-text CLI",
	Long: "listnr transcribes an audio file to text using a local Whisper model (via whisper.cpp).\n" +
		"It prints plain text by default; pass --json for text + timestamped segments,\n" +
		"which is the contract other tools (e.g. a dyboard automation) can rely on.",
	Args:          cobra.ExactArgs(1),
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		audioPath := args[0]
		if _, err := os.Stat(audioPath); err != nil {
			return fmt.Errorf("audio file not found: %s", audioPath)
		}

		result, err := whisper.Transcribe(whisper.Options{
			AudioPath:  audioPath,
			ModelPath:  modelPath,
			Language:   language,
			WhisperBin: whisperBin,
		})
		if err != nil {
			return err
		}

		if asJSON {
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent("", "  ")
			enc.SetEscapeHTML(false)
			return enc.Encode(result)
		}

		fmt.Fprintln(cmd.OutOrStdout(), result.Text)
		return nil
	},
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.Flags().StringVarP(&modelPath, "model", "m", envOrDefault("LISTNR_MODEL_PATH", ""),
		"path to a whisper.cpp GGML model file (or set LISTNR_MODEL_PATH)")
	rootCmd.Flags().StringVarP(&language, "language", "l", envOrDefault("LISTNR_LANGUAGE", "ko"),
		"language hint for transcription")
	rootCmd.Flags().StringVar(&whisperBin, "whisper-bin", envOrDefault("LISTNR_WHISPER_BIN", "whisper-cli"),
		"whisper.cpp binary to invoke")
	rootCmd.Flags().BoolVar(&asJSON, "json", false,
		"print text + timestamped segments as JSON instead of plain text")
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
