package video

import (
	"image"
	"image/color"
)

// RGB565ToRGBA converts a GBA frame buffer (RGB565 format) to an RGBA image
// GBA uses 16-bit color: 5 bits red, 6 bits green, 5 bits blue
func RGB565ToRGBA(pixels []byte, width, height int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			pixelIdx := (y*width + x) * 2

			// Read 16-bit RGB565 value (little-endian)
			rgb565 := uint16(pixels[pixelIdx]) | (uint16(pixels[pixelIdx+1]) << 8)

			// Extract components (GBA stores as BGR, not RGB)
			// Bits 0-4: Blue (5 bits)
			// Bits 5-10: Green (6 bits)
			// Bits 11-15: Red (5 bits)
			r := uint8((rgb565 >> 10) & 0x1F)
			g := uint8((rgb565 >> 5) & 0x1F)
			b := uint8(rgb565 & 0x1F)

			// Scale from 5/6-bit to 8-bit
			// For 5-bit: multiply by 255/31 ≈ 8.23, so (x << 3) | (x >> 2)
			// For 6-bit green: multiply by 255/63 ≈ 4.05, so (x << 2) | (x >> 4)
			r8 := (r << 3) | (r >> 2)
			g8 := (g << 3) | (g >> 2)
			b8 := (b << 3) | (b >> 2)

			img.SetRGBA(x, y, color.RGBA{R: r8, G: g8, B: b8, A: 255})
		}
	}

	return img
}

// Scale2x implements the Scale2x pixel art scaling algorithm
// Doubles the image size while preserving sharp edges
func Scale2x(src *image.RGBA) *image.RGBA {
	bounds := src.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	dst := image.NewRGBA(image.Rect(0, 0, width*2, height*2))

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			c := src.RGBAAt(x, y)

			// Get neighboring pixels
			var n, w, e, s color.RGBA

			if y > 0 {
				n = src.RGBAAt(x, y-1)
			} else {
				n = c
			}

			if y < height-1 {
				s = src.RGBAAt(x, y+1)
			} else {
				s = c
			}

			if x > 0 {
				w = src.RGBAAt(x-1, y)
			} else {
				w = c
			}

			if x < width-1 {
				e = src.RGBAAt(x+1, y)
			} else {
				e = c
			}

			// Scale2x algorithm
			var e0, e1, e2, e3 color.RGBA

			if w == n && w != s && n != e {
				e0 = n
			} else {
				e0 = c
			}

			if n == e && n != w && e != s {
				e1 = n
			} else {
				e1 = c
			}

			if w == s && w != n && s != e {
				e2 = s
			} else {
				e2 = c
			}

			if s == e && s != w && e != n {
				e3 = s
			} else {
				e3 = c
			}

			// Write 2x2 block
			dst.SetRGBA(x*2, y*2, e0)
			dst.SetRGBA(x*2+1, y*2, e1)
			dst.SetRGBA(x*2, y*2+1, e2)
			dst.SetRGBA(x*2+1, y*2+1, e3)
		}
	}

	return dst
}

// ScaleNearest performs simple nearest-neighbor scaling
func ScaleNearest(src *image.RGBA, scale int) *image.RGBA {
	bounds := src.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	dst := image.NewRGBA(image.Rect(0, 0, width*scale, height*scale))

	for y := 0; y < height*scale; y++ {
		for x := 0; x < width*scale; x++ {
			srcX := x / scale
			srcY := y / scale
			dst.Set(x, y, src.At(srcX, srcY))
		}
	}

	return dst
}
