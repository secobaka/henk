package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/secobaka/henk/internal/converter"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "henk <input>",
		Short: "Morph and shrink images to fit upload constraints",
		Example: `  henk photo.png -f webp -s 2mb
  henk photo.jpg -f webp -s 1mb -o output.webp
  henk photo.png -f jpeg -s 500kb --max-width 1920`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			return run(cmd, args)
		},
		SilenceUsage: true,
	}

	rootCmd.Flags().StringP("format", "f", "", "output format (webp, jpeg, png)")
	rootCmd.Flags().StringP("max-size", "s", "", "maximum file size (e.g. 2mb, 500kb)")
	rootCmd.Flags().StringP("output", "o", "", "output file path")
	rootCmd.Flags().Int("max-width", 0, "maximum width in pixels")
	rootCmd.Flags().Int("max-height", 0, "maximum height in pixels")
	rootCmd.Flags().IntP("quality", "q", 95, "initial quality 1-100 (lossy formats)")


	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func run(cmd *cobra.Command, args []string) error {
	input := args[0]

	format, _ := cmd.Flags().GetString("format")
	if format == "" {
		return fmt.Errorf("required flag \"format\" not set")
	}
	maxSizeStr, _ := cmd.Flags().GetString("max-size")
	output, _ := cmd.Flags().GetString("output")
	maxWidth, _ := cmd.Flags().GetInt("max-width")
	maxHeight, _ := cmd.Flags().GetInt("max-height")
	quality, _ := cmd.Flags().GetInt("quality")

	if _, err := os.Stat(input); err != nil {
		return fmt.Errorf("input file not found: %s", input)
	}

	var maxBytes int64
	if maxSizeStr != "" {
		v, err := parseSize(maxSizeStr)
		if err != nil {
			return fmt.Errorf("invalid --max-size: %w", err)
		}
		maxBytes = v
	}

	if output == "" {
		ext := "." + format
		if format == "jpeg" {
			ext = ".jpg"
		}
		base := strings.TrimSuffix(input, filepath.Ext(input))
		output = base + ext
		if output == input {
			output = base + "_converted" + ext
		}
	}

	opts := converter.Options{
		Format:    format,
		MaxSize:   maxBytes,
		MaxWidth:  maxWidth,
		MaxHeight: maxHeight,
		Quality:   quality,
	}

	result, err := converter.Convert(input, output, opts)
	if err != nil {
		return err
	}

	fmt.Printf("%s -> %s\n", input, result.OutputPath)
	fmt.Printf("  Format:     %s\n", format)
	fmt.Printf("  Size:       %s", formatBytes(result.Size))
	if opts.MaxSize > 0 {
		fmt.Printf(" (limit: %s)", formatBytes(opts.MaxSize))
	}
	fmt.Println()
	fmt.Printf("  Dimensions: %dx%d\n", result.Width, result.Height)
	if format != "png" {
		fmt.Printf("  Quality:    %d\n", result.Quality)
	}

	return nil
}

func parseSize(s string) (int64, error) {
	re := regexp.MustCompile(`(?i)^(\d+(?:\.\d+)?)\s*(kb|mb|gb)$`)
	matches := re.FindStringSubmatch(s)
	if matches == nil {
		return 0, fmt.Errorf("expected format like '2mb' or '500kb', got %q", s)
	}

	val, err := strconv.ParseFloat(matches[1], 64)
	if err != nil {
		return 0, err
	}

	switch strings.ToLower(matches[2]) {
	case "kb":
		return int64(val * 1024), nil
	case "mb":
		return int64(val * 1024 * 1024), nil
	case "gb":
		return int64(val * 1024 * 1024 * 1024), nil
	}
	return 0, fmt.Errorf("unknown unit: %s", matches[2])
}

func formatBytes(b int64) string {
	if b < 1024 {
		return fmt.Sprintf("%d B", b)
	}
	if b < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(b)/1024)
	}
	return fmt.Sprintf("%.2f MB", float64(b)/(1024*1024))
}
