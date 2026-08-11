package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/dyl0115/listnr/internal/openai"
	"github.com/spf13/cobra"
)

var (
	model    string
	language string
	apiKey   string
	asJSON   bool
)

var rootCmd = &cobra.Command{
	Use:   "listnr [audio file]",
	Short: "Speech-to-text CLI backed by the OpenAI API",
	Long: "listnr transcribes an audio file to text using OpenAI's hosted transcription API.\n" +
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

		result, err := openai.Transcribe(openai.Options{
			AudioPath: audioPath,
			APIKey:    apiKey,
			Model:     model,
			Language:  language,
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
	rootCmd.Flags().StringVarP(&model, "model", "m", envOrDefault("LISTNR_OPENAI_MODEL", "whisper-1"),
		"OpenAI transcription model to use (or set LISTNR_OPENAI_MODEL)")
	rootCmd.Flags().StringVarP(&language, "language", "l", envOrDefault("LISTNR_LANGUAGE", "ko"),
		"language hint for transcription")
	rootCmd.Flags().StringVar(&apiKey, "api-key", os.Getenv("OPENAI_API_KEY"),
		"OpenAI API key (or set OPENAI_API_KEY)")
	rootCmd.Flags().BoolVar(&asJSON, "json", false,
		"print text + timestamped segments as JSON instead of plain text")
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
