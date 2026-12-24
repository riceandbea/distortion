package distortion

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
)

func TransformImage(data []byte, transformationName string) ([]byte, string, error) {
	if len(data) == 0 {
		return nil, "", fmt.Errorf("image data is empty")
	}

	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", fmt.Errorf("could not decode image: %w", err)
	}

	if format != "jpeg" && format != "png" {
		return nil, "", fmt.Errorf("%w: %s", errUnsupportedImageFormat, format)
	}

	if format == "jpeg" {
		orientation, err := jpegOrientation(data)
		if err != nil {
			return nil, "", fmt.Errorf("could not read JPEG orientation: %w", err)
		}
		img = orientImage(img, orientation)
	}

	service := NewService()
	transformed, err := service.Transform(img, transformationName)
	if err != nil {
		return nil, "", fmt.Errorf("could not transform image: %w", err)
	}

	var output bytes.Buffer
	if err := service.encodeImage(transformed, format, &output); err != nil {
		return nil, "", fmt.Errorf("could not encode image: %w", err)
	}

	return output.Bytes(), format, nil
}
