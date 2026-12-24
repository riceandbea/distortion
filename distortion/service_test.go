package distortion

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func encodedPNG(t *testing.T, width, height int) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var data bytes.Buffer
	if err := png.Encode(&data, img); err != nil {
		t.Fatalf("encode test image: %v", err)
	}
	return data.Bytes()
}

func encodedJPEG(t *testing.T, width, height int) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	var data bytes.Buffer
	if err := jpeg.Encode(&data, img, nil); err != nil {
		t.Fatalf("encode test image: %v", err)
	}
	return data.Bytes()
}

func TestTransformImagePreservesPNGAndPixelatesTinyImages(t *testing.T) {
	result, format, err := TransformImage(encodedPNG(t, 4, 3), "pixelate")
	if err != nil {
		t.Fatalf("TransformImage() error = %v", err)
	}
	if format != "png" {
		t.Fatalf("format = %q, want png", format)
	}

	img, decodedFormat, err := image.Decode(bytes.NewReader(result))
	if err != nil {
		t.Fatalf("decode transformed image: %v", err)
	}
	if decodedFormat != "png" {
		t.Fatalf("decoded format = %q, want png", decodedFormat)
	}
	if got := img.Bounds().Size(); got != (image.Point{X: 1, Y: 1}) {
		t.Fatalf("transformed size = %v, want (1,1)", got)
	}
}

func TestTransformImagePreservesJPEG(t *testing.T) {
	result, format, err := TransformImage(encodedJPEG(t, 4, 3), "stretch")
	if err != nil {
		t.Fatalf("TransformImage() error = %v", err)
	}
	if format != "jpeg" {
		t.Fatalf("format = %q, want jpeg", format)
	}

	img, decodedFormat, err := image.Decode(bytes.NewReader(result))
	if err != nil {
		t.Fatalf("decode transformed image: %v", err)
	}
	if decodedFormat != "jpeg" {
		t.Fatalf("decoded format = %q, want jpeg", decodedFormat)
	}
	if got := img.Bounds().Size(); got != (image.Point{X: 20, Y: 3}) {
		t.Fatalf("transformed size = %v, want (20,3)", got)
	}
}

func TestTransformImageAppliesOverlayTransformations(t *testing.T) {
	for _, transformation := range []string{"jokerize", "chuuify"} {
		t.Run(transformation, func(t *testing.T) {
			result, format, err := TransformImage(encodedPNG(t, 4, 3), transformation)
			if err != nil {
				t.Fatalf("TransformImage() error = %v", err)
			}
			if format != "png" {
				t.Fatalf("format = %q, want png", format)
			}
			if _, _, err := image.Decode(bytes.NewReader(result)); err != nil {
				t.Fatalf("decode transformed image: %v", err)
			}
		})
	}
}

func TestTransformImageRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name           string
		data           []byte
		transformation string
	}{
		{name: "empty image"},
		{name: "malformed image", data: []byte("not an image")},
		{name: "invalid transformation", data: encodedPNG(t, 1, 1), transformation: "unknown"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, _, err := TransformImage(test.data, test.transformation); err == nil {
				t.Fatal("TransformImage() error = nil, want an error")
			}
		})
	}
}
