//go:build ignore
// +build ignore

package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
)

func main() {
	// 生成 22x22 单色邮件图标（macOS template icon）
	generateIcon("icons/mail.png", false)
	generateIcon("icons/mail_alert.png", true)
}

func generateIcon(path string, alert bool) {
	size := 22
	img := image.NewNRGBA(image.Rect(0, 0, size, size))

	// 透明背景
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.SetNRGBA(x, y, color.NRGBA{A: 0})
		}
	}

	// 信封主体颜色（灰色，macOS 会根据明暗模式调整）
	c := color.NRGBA{R: 100, G: 100, B: 100, A: 255}

	// 信封轮廓: 矩形 (3,6) 到 (18,16)
	for x := 3; x <= 18; x++ {
		img.SetNRGBA(x, 6, c)  // 上边
		img.SetNRGBA(x, 16, c) // 下边
	}
	for y := 6; y <= 16; y++ {
		img.SetNRGBA(3, y, c)  // 左边
		img.SetNRGBA(18, y, c) // 右边
	}

	// 信封 V 形折线
	for i := 0; i <= 7; i++ {
		img.SetNRGBA(3+i, 6+i, c)
		img.SetNRGBA(18-i, 6+i, c)
	}

	// alert 模式：右上角红色圆点
	if alert {
		dot := color.NRGBA{R: 220, G: 50, B: 50, A: 255}
		cx, cy, r := 18, 5, 3
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if dx*dx+dy*dy <= r*r {
					x, y := cx+dx, cy+dy
					if x >= 0 && x < size && y >= 0 && y < size {
						img.SetNRGBA(x, y, dot)
					}
				}
			}
		}
	}

	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
}
