package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/tc-hib/winres"
	"golang.org/x/image/draw"
)

func writeSetupAssets(markPath, logoPath, output string) error {
	mark, err := readPNG(markPath)
	if err != nil {
		return err
	}
	logo, err := readPNG(logoPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(output, 0755); err != nil {
		return err
	}
	symbol := centerImage(mark, 580, 580, 580)
	icon, err := winres.NewIconFromResizedImage(symbol, iconSizes)
	if err != nil {
		return err
	}
	iconFile, err := os.Create(filepath.Join(output, "railkeeper.ico"))
	if err != nil {
		return err
	}
	err = icon.SaveICO(iconFile)
	if closeErr := iconFile.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err := savePNG(filepath.Join(output, "railkeeper-symbol.png"), symbol); err != nil {
		return err
	}
	return savePNG(filepath.Join(output, "railkeeper-wizard.png"), centerImage(logo, 656, 1256, 520))
}

func centerImage(source image.Image, width, height, imageWidth int) image.Image {
	canvas := image.NewNRGBA(image.Rect(0, 0, width, height))
	sourceBounds := source.Bounds()
	imageHeight := sourceBounds.Dy() * imageWidth / sourceBounds.Dx()
	x, y := (width-imageWidth)/2, (height-imageHeight)/2
	draw.CatmullRom.Scale(canvas, image.Rect(x, y, x+imageWidth, y+imageHeight), source, sourceBounds, draw.Src, nil)
	return canvas
}

func readPNG(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	return png.Decode(file)
}

func savePNG(path string, value image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(file, value); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}
