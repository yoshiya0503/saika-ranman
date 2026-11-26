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

// OptimizeImage は PNG / JPEG / WebP を、まわりの透明な余白を落とし、長辺が MaxEdge に収まる WebP にする。透過は残る。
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

	// 立ち絵はキャンバスごと書き出されていて、まわりに透明な余白が広いことが多い。余白は絵の大きさを狂わせるので落とす
	visible := visibleBounds(src)
	if visible.Empty() {
		return nil, validation.Errorf("image is fully transparent")
	}
	width, height := fit(visible.Dx(), visible.Dy(), limits.MaxEdge)
	if visible != src.Bounds() || width != visible.Dx() {
		dst := image.NewNRGBA(image.Rect(0, 0, width, height))
		draw.CatmullRom.Scale(dst, dst.Bounds(), src, visible, draw.Src, nil)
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

// これ以下のアルファは見えないものとして余白に数える (書き出しで残った、ごく薄いゴミを拾わない)。
const invisibleAlpha = 0x0800

// visibleBounds は、透明でない画素を囲む最小の矩形を返す。全部が透明なら空の矩形。
func visibleBounds(img image.Image) image.Rectangle {
	if opaque, ok := img.(interface{ Opaque() bool }); ok && opaque.Opaque() {
		return img.Bounds()
	}
	alpha := alphaAt(img)
	bounds := img.Bounds()
	visible := image.Rectangle{}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		left, right := -1, -1
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if alpha(x, y) > invisibleAlpha {
				left = x
				break
			}
		}
		if left < 0 {
			continue
		}
		for x := bounds.Max.X - 1; x >= left; x-- {
			if alpha(x, y) > invisibleAlpha {
				right = x
				break
			}
		}
		visible = visible.Union(image.Rect(left, y, right+1, y+1))
	}
	return visible
}

// alphaAt は (x, y) のアルファ (0〜0xffff) を返す関数。よくある形式は、画素を color.Color に包まずに読む。
func alphaAt(img image.Image) func(x, y int) uint32 {
	switch img := img.(type) {
	case *image.NRGBA:
		return func(x, y int) uint32 { return uint32(img.Pix[img.PixOffset(x, y)+3]) * 0x101 }
	case *image.RGBA:
		return func(x, y int) uint32 { return uint32(img.Pix[img.PixOffset(x, y)+3]) * 0x101 }
	case *image.NRGBA64:
		return func(x, y int) uint32 {
			i := img.PixOffset(x, y)
			return uint32(img.Pix[i+6])<<8 | uint32(img.Pix[i+7])
		}
	default:
		return func(x, y int) uint32 {
			_, _, _, a := img.At(x, y).RGBA()
			return a
		}
	}
}
