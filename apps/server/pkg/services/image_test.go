package services_test

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"saika-ranman/server/pkg/services"
	"saika-ranman/server/testutil"
)

var limits = services.ImageLimits{MaxEdge: 100, MaxPixels: 1_000_000, Quality: 85}

func decodeImage(t *testing.T, data []byte) (image.Image, string) {
	t.Helper()
	img, format, err := image.Decode(bytes.NewReader(data))
	require.NoError(t, err)
	return img, format
}

func TestOptimizeImageShrinksToWebPAndKeepsTransparency(t *testing.T) {
	out, err := services.OptimizeImage(testutil.PNG(300, 600), limits)
	require.NoError(t, err)

	img, format := decodeImage(t, out)
	assert.Equal(t, "webp", format)
	assert.Equal(t, image.Pt(50, 100), img.Bounds().Size(), "長辺を上限に収め、縦横比は保つ")
	_, _, _, left := img.At(0, 50).RGBA()
	_, _, _, right := img.At(49, 50).RGBA()
	assert.Less(t, left, uint32(0x4000), "透明に近い側は透明に近いまま")
	assert.Greater(t, right, uint32(0xe000))
}

func TestOptimizeImageKeepsSmallImagesAtTheirSize(t *testing.T) {
	out, err := services.OptimizeImage(testutil.PNG(40, 30), limits)
	require.NoError(t, err)
	img, format := decodeImage(t, out)
	assert.Equal(t, "webp", format)
	assert.Equal(t, image.Pt(40, 30), img.Bounds().Size(), "小さい画像は引き伸ばさない")
}

func TestOptimizeImageReadsJPEGAndWebP(t *testing.T) {
	var jpg bytes.Buffer
	require.NoError(t, jpeg.Encode(&jpg, image.NewRGBA(image.Rect(0, 0, 200, 80)), nil))
	out, err := services.OptimizeImage(jpg.Bytes(), limits)
	require.NoError(t, err)
	img, _ := decodeImage(t, out)
	assert.Equal(t, image.Pt(100, 40), img.Bounds().Size())

	again, err := services.OptimizeImage(out, limits)
	require.NoError(t, err, "WebP も受け付ける")
	img, _ = decodeImage(t, again)
	assert.Equal(t, image.Pt(100, 40), img.Bounds().Size())
}

func TestOptimizeImageTrimsTransparentMargins(t *testing.T) {
	canvas := image.NewNRGBA(image.Rect(0, 0, 400, 300))
	draw.Draw(canvas, image.Rect(100, 50, 160, 250), image.NewUniform(color.NRGBA{R: 200, A: 255}), image.Point{}, draw.Src)
	canvas.SetNRGBA(390, 290, color.NRGBA{A: 2}) // 書き出しで残った、見えないゴミ

	out, err := services.OptimizeImage(testutil.EncodePNG(canvas), limits)
	require.NoError(t, err)
	img, _ := decodeImage(t, out)
	assert.Equal(t, image.Pt(30, 100), img.Bounds().Size(), "絵のある 60x200 だけを残して、上限に収める")

	_, err = services.OptimizeImage(testutil.EncodePNG(image.NewNRGBA(image.Rect(0, 0, 10, 10))), limits)
	assert.ErrorContains(t, err, "image is fully transparent")
}

func TestOptimizeImageRejectsWhatItCannotRead(t *testing.T) {
	for name, content := range map[string]string{
		"html":      "<html><script>alert(1)</script></html>",
		"svg":       `<svg xmlns="http://www.w3.org/2000/svg"></svg>`,
		"gif":       "GIF89a",
		"png magic": "\x89PNG\r\n\x1a\nnot really a png",
		"empty":     "",
	} {
		_, err := services.OptimizeImage([]byte(content), limits)
		assert.ErrorContains(t, err, "unsupported image type", name)
	}
}

func TestOptimizeImageRejectsHugeDimensionsBeforeDecoding(t *testing.T) {
	_, err := services.OptimizeImage(testutil.PNG(1001, 1000), limits)
	assert.ErrorContains(t, err, "image dimensions are too large")
}
