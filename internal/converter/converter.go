package converter

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"math"
	"os"

	_ "image/gif"

	"github.com/chai2010/webp"
	"github.com/disintegration/imaging"
)

type Options struct {
	Format    string
	MaxSize   int64
	MaxWidth  int
	MaxHeight int
	Quality   int
}

type Result struct {
	OutputPath string
	Size       int64
	Width      int
	Height     int
	Quality    int
}

func Convert(inputPath, outputPath string, opts Options) (*Result, error) {
	img, err := openImage(inputPath)
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", inputPath, err)
	}

	img = fitDimensions(img, opts.MaxWidth, opts.MaxHeight)

	var data []byte
	quality := opts.Quality

	switch {
	case opts.MaxSize > 0 && opts.Format != "png":
		data, quality, err = encodeToFit(img, opts.Format, opts.Quality, opts.MaxSize)
	case opts.MaxSize > 0 && opts.Format == "png":
		data, err = encode(img, "png", 0)
		if err == nil && int64(len(data)) > opts.MaxSize {
			data, img, err = shrinkPNG(img, opts.MaxSize)
		}
		quality = 0
	default:
		data, err = encode(img, opts.Format, opts.Quality)
	}
	if err != nil {
		return nil, err
	}

	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return nil, fmt.Errorf("write %s: %w", outputPath, err)
	}

	bounds := img.Bounds()
	return &Result{
		OutputPath: outputPath,
		Size:       int64(len(data)),
		Width:      bounds.Dx(),
		Height:     bounds.Dy(),
		Quality:    quality,
	}, nil
}

func openImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	return img, err
}

func fitDimensions(img image.Image, maxW, maxH int) image.Image {
	if maxW == 0 && maxH == 0 {
		return img
	}
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	if (maxW == 0 || w <= maxW) && (maxH == 0 || h <= maxH) {
		return img
	}

	scale := 1.0
	if maxW > 0 && w > maxW {
		scale = math.Min(scale, float64(maxW)/float64(w))
	}
	if maxH > 0 && h > maxH {
		scale = math.Min(scale, float64(maxH)/float64(h))
	}
	return imaging.Resize(img, int(float64(w)*scale), int(float64(h)*scale), imaging.Lanczos)
}

func encode(img image.Image, format string, quality int) ([]byte, error) {
	var buf bytes.Buffer
	switch format {
	case "webp":
		err := webp.Encode(&buf, img, &webp.Options{Quality: float32(quality)})
		return buf.Bytes(), err
	case "jpeg", "jpg":
		err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality})
		return buf.Bytes(), err
	case "png":
		err := png.Encode(&buf, img)
		return buf.Bytes(), err
	default:
		return nil, fmt.Errorf("unsupported format: %s", format)
	}
}

// encodeToFit binary-searches quality to meet the size constraint.
// If quality alone is insufficient, it progressively shrinks dimensions.
func encodeToFit(img image.Image, format string, maxQuality int, maxSize int64) ([]byte, int, error) {
	data, err := encode(img, format, maxQuality)
	if err != nil {
		return nil, 0, err
	}
	if int64(len(data)) <= maxSize {
		return data, maxQuality, nil
	}

	best, bestQ := searchQuality(img, format, maxQuality, maxSize)
	if best != nil {
		return best, bestQ, nil
	}

	// Quality alone isn't enough -- progressively shrink dimensions
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	for scale := 0.9; scale >= 0.1; scale -= 0.1 {
		resized := imaging.Resize(img, int(float64(w)*scale), int(float64(h)*scale), imaging.Lanczos)
		b, q := searchQuality(resized, format, maxQuality, maxSize)
		if b != nil {
			return b, q, nil
		}
	}

	return nil, 0, fmt.Errorf("cannot fit within %s even at minimum quality and 10%% dimensions", formatSize(maxSize))
}

func searchQuality(img image.Image, format string, maxQuality int, maxSize int64) ([]byte, int) {
	lo, hi := 1, maxQuality
	var best []byte
	bestQ := 0

	for lo <= hi {
		mid := (lo + hi) / 2
		data, err := encode(img, format, mid)
		if err != nil {
			return nil, 0
		}
		if int64(len(data)) <= maxSize {
			best = data
			bestQ = mid
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return best, bestQ
}

func shrinkPNG(img image.Image, maxSize int64) ([]byte, image.Image, error) {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	for scale := 0.9; scale >= 0.1; scale -= 0.1 {
		resized := imaging.Resize(img, int(float64(w)*scale), int(float64(h)*scale), imaging.Lanczos)
		data, err := encode(resized, "png", 0)
		if err != nil {
			return nil, nil, err
		}
		if int64(len(data)) <= maxSize {
			return data, resized, nil
		}
	}
	return nil, nil, fmt.Errorf("PNG cannot fit within %s even at 10%% dimensions; consider webp or jpeg", formatSize(maxSize))
}

func formatSize(b int64) string {
	if b < 1024 {
		return fmt.Sprintf("%d B", b)
	}
	if b < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(b)/1024)
	}
	return fmt.Sprintf("%.2f MB", float64(b)/(1024*1024))
}
