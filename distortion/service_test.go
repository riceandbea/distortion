package distortion

import (
	"bytes"
	"encoding/binary"
	"fmt"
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

func TestTransformImageAppliesJPEGExifOrientation(t *testing.T) {
	data := withJPEGExifOrientation(t, encodedJPEG(t, 2, 3), 6, binary.LittleEndian)

	for _, transformation := range []string{"jokerize", "chuuify"} {
		t.Run(transformation, func(t *testing.T) {
			result, _, err := TransformImage(data, transformation)
			if err != nil {
				t.Fatalf("TransformImage() error = %v", err)
			}

			img, _, err := image.Decode(bytes.NewReader(result))
			if err != nil {
				t.Fatalf("decode transformed image: %v", err)
			}
			if got, want := img.Bounds().Size(), (image.Point{X: 3, Y: 2}); got != want {
				t.Fatalf("transformed size = %v, want %v", got, want)
			}
		})
	}
}

func TestJPEGOrientationReadsExifByteOrders(t *testing.T) {
	tests := []struct {
		name        string
		orientation int
		byteOrder   binary.ByteOrder
	}{
		{name: "little endian", orientation: 6, byteOrder: binary.LittleEndian},
		{name: "big endian", orientation: 8, byteOrder: binary.BigEndian},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := withJPEGExifOrientation(t, encodedJPEG(t, 2, 3), test.orientation, test.byteOrder)
			got, err := jpegOrientation(data)
			if err != nil {
				t.Fatalf("jpegOrientation() error = %v", err)
			}
			if got != test.orientation {
				t.Fatalf("jpegOrientation() = %d, want %d", got, test.orientation)
			}
		})
	}
}

func TestTransformImageRejectsMalformedJPEGExifOrientation(t *testing.T) {
	data := withJPEGExifOrientation(t, encodedJPEG(t, 2, 3), 9, binary.LittleEndian)
	if _, _, err := TransformImage(data, "stretch"); err == nil {
		t.Fatal("TransformImage() error = nil, want invalid EXIF orientation error")
	}
}

func TestOrientImageAppliesAllExifOrientations(t *testing.T) {
	source := image.NewRGBA(image.Rect(5, 7, 8, 9))
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			source.Set(x+5, y+7, color.RGBA{R: uint8(y*3 + x), A: 255})
		}
	}

	tests := []struct {
		orientation int
		rows        [][]uint8
	}{
		{orientation: 1, rows: [][]uint8{{0, 1, 2}, {3, 4, 5}}},
		{orientation: 2, rows: [][]uint8{{2, 1, 0}, {5, 4, 3}}},
		{orientation: 3, rows: [][]uint8{{5, 4, 3}, {2, 1, 0}}},
		{orientation: 4, rows: [][]uint8{{3, 4, 5}, {0, 1, 2}}},
		{orientation: 5, rows: [][]uint8{{0, 3}, {1, 4}, {2, 5}}},
		{orientation: 6, rows: [][]uint8{{3, 0}, {4, 1}, {5, 2}}},
		{orientation: 7, rows: [][]uint8{{5, 2}, {4, 1}, {3, 0}}},
		{orientation: 8, rows: [][]uint8{{2, 5}, {1, 4}, {0, 3}}},
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("orientation_%d", test.orientation), func(t *testing.T) {
			got := orientImage(source, test.orientation)
			if got.Bounds().Dx() != len(test.rows[0]) || got.Bounds().Dy() != len(test.rows) {
				t.Fatalf("oriented size = %v, want (%d,%d)", got.Bounds().Size(), len(test.rows[0]), len(test.rows))
			}
			for y, row := range test.rows {
				for x, want := range row {
					point := got.Bounds().Min.Add(image.Pt(x, y))
					if got := color.RGBAModel.Convert(got.At(point.X, point.Y)).(color.RGBA).R; got != want {
						t.Errorf("pixel (%d,%d) = %d, want %d", x, y, got, want)
					}
				}
			}
		})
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

func withJPEGExifOrientation(t *testing.T, jpegData []byte, orientation int, order binary.ByteOrder) []byte {
	t.Helper()

	tiff := make([]byte, 26)
	if order == binary.LittleEndian {
		copy(tiff[:2], "II")
	} else {
		copy(tiff[:2], "MM")
	}
	order.PutUint16(tiff[2:4], 42)
	order.PutUint32(tiff[4:8], 8)
	order.PutUint16(tiff[8:10], 1)
	order.PutUint16(tiff[10:12], 0x0112)
	order.PutUint16(tiff[12:14], 3)
	order.PutUint32(tiff[14:18], 1)
	order.PutUint16(tiff[18:20], uint16(orientation))

	payload := append([]byte("Exif\x00\x00"), tiff...)
	segmentLength := len(payload) + 2
	if segmentLength > 0xffff {
		t.Fatal("EXIF segment too large")
	}

	data := make([]byte, 0, len(jpegData)+len(payload)+4)
	data = append(data, jpegData[:2]...)
	data = append(data, 0xff, 0xe1, byte(segmentLength>>8), byte(segmentLength))
	data = append(data, payload...)
	data = append(data, jpegData[2:]...)
	return data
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
