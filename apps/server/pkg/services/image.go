package services

import (
	"bytes"
	"image"
	_ "image/jpeg" // image.Decode に JPEG を読ませる
	_ "image/png"  // image.Decode に PNG を読ませる

	"github.com/gen2brain/webp"
	"golang.org/x/image/draw"

	"saika-ranman/server/pkg/fiberx/validation"
)

// ImageLimits はアップロードされた画像の扱い。
type ImageLimits struct {
	// 保存する画像の長辺の上限 (px)。これより大きい画像は縮める。
	MaxEdge int
	// 受け付ける画像の画素数の上限。展開するとメモリを食い尽くす画像を、展開する前に断る。
	MaxPixels int
	// WebP の品質 (0〜100)。
	Quality int
}

// OptimizeImage は PNG / JPEG / WebP を、長辺が MaxEdge に収まる WebP にする。透過は残る。
// 画像として読めないものと、大きすぎるものは validation のエラーにする。
func OptimizeImage(data []byte, limits ImageLimits) ([]byte, error) {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, validation.Errorf("unsupported image type")
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width*config.Height > limits.MaxPixels {
		return nil, validation.Errorf("image dimensions are too large")
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, validation.Errorf("unsupported image type")
	}

	if width, height := fit(config.Width, config.Height, limits.MaxEdge); width != config.Width {
		dst := image.NewNRGBA(image.Rect(0, 0, width, height))
		draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
		src = dst
	}

	var out bytes.Buffer
	if err := webp.Encode(&out, src, webp.Options{Quality: limits.Quality, Method: webp.DefaultMethod}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// fit は縦横比を保ったまま、長辺を maxEdge に収めた大きさを返す。収まっていればそのまま。
func fit(width, height, maxEdge int) (int, int) {
	longer := max(width, height)
	if longer <= maxEdge {
		return width, height
	}
	return max(1, width*maxEdge/longer), max(1, height*maxEdge/longer)
}
