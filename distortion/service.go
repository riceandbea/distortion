package distortion

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"

	"distortion/assets"

	"github.com/nfnt/resize"
)

type transformation struct{}

type Service struct {
	transformation
}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Transform(img image.Image, transformationName string) (image.Image, error) {
	if img == nil || img.Bounds().Empty() {
		return nil, fmt.Errorf("invalid image")
	}

	switch newTransformationType(transformationName) {
	case stretch:
		img = s.stretch(img, imageSize{width: img.Bounds().Dx() * 5, height: img.Bounds().Dy()})

	case pixelate:
		img = s.pixelate(img, 15)

	case jokerize:
		var err error
		img, err = s.jokerize(img)
		if err != nil {
			return nil, err
		}

	case chuuify:
		var err error
		img, err = s.chuuify(img)
		if err != nil {
			return nil, err
		}

	default:
		return nil, errInvalidTransformationType
	}

	return img, nil
}

func (s *Service) pixelate(img image.Image, pixelSize int) image.Image {
	width := img.Bounds().Dx() / pixelSize
	height := img.Bounds().Dy() / pixelSize

	if width < 1 {
		width = 1
	}

	if height < 1 {
		height = 1
	}

	return resize.Resize(uint(width), uint(height), img, resize.NearestNeighbor)
}

func (s *Service) stretch(img image.Image, size imageSize) image.Image {
	return resize.Resize(uint(size.width), uint(size.height), img, resize.Lanczos3)
}

func (s *Service) jokerize(img image.Image) (image.Image, error) {
	jokerImg, err := loadImage("transform/joker.png")
	if err != nil {
		return nil, err
	}

	jokerizedImg, err := combineImages(img, jokerImg, "vertical")
	if err != nil {
		return nil, err
	}

	return jokerizedImg, nil
}

func (s *Service) chuuify(img image.Image) (image.Image, error) {
	chuuImg, err := loadImage("transform/chuu.png")
	if err != nil {
		return nil, err
	}

	chuuifiedImg, err := combineImages(img, chuuImg, "vertical")
	if err != nil {
		return nil, err
	}

	return chuuifiedImg, nil
}

func (s *Service) encodeImage(img image.Image, format string, buffer *bytes.Buffer) error {
	switch format {
	case "png":
		return png.Encode(buffer, img)

	case "jpeg", "jpg":
		return jpeg.Encode(buffer, img, nil)

	default:
		return errUnsupportedImageFormat
	}
}

func combineImages(originalImage image.Image, overlayImage image.Image, orientation string) (image.Image, error) {
	var combinedImage *image.RGBA

	switch orientation {
	case "vertical":
		combinedImage = combineVertically(originalImage, overlayImage)

	case "horizontal":
		combinedImage = combineHorizontally(originalImage, overlayImage)

	default:
		return nil, errInvalidOrientation
	}

	return combinedImage, nil
}

func combineVertically(originalImage image.Image, overlayImage image.Image) *image.RGBA {
	bounds := originalImage.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	overlayWidth := width / 2

	if overlayWidth < 1 {
		overlayWidth = 1
	}

	overlayImage = resize.Resize(uint(overlayWidth), uint(height), overlayImage, resize.Lanczos3)
	combinedImage := image.NewRGBA(image.Rect(0, 0, width, height))

	for x := width / 2; x < width; x++ {
		for y := 0; y < height; y++ {
			combinedImage.Set(x, y, originalImage.At(bounds.Min.X+x, bounds.Min.Y+y))
		}
	}

	for x := 0; x < width/2; x++ {
		for y := 0; y < height; y++ {
			combinedImage.Set(x, y, overlayImage.At(x, y))
		}
	}

	return combinedImage
}

func combineHorizontally(originalImage image.Image, overlayImage image.Image) *image.RGBA {
	bounds := originalImage.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	overlayHeight := height / 2

	if overlayHeight < 1 {
		overlayHeight = 1
	}

	overlayImage = resize.Resize(uint(width), uint(overlayHeight), overlayImage, resize.Lanczos3)
	combinedImage := image.NewRGBA(image.Rect(0, 0, width, height))

	for x := 0; x < width; x++ {
		for y := height / 2; y < height; y++ {
			combinedImage.Set(x, y, originalImage.At(bounds.Min.X+x, bounds.Min.Y+y))
		}
	}

	for x := 0; x < width; x++ {
		for y := 0; y < height/2; y++ {
			combinedImage.Set(x, y, overlayImage.At(x, y))
		}
	}

	return combinedImage
}

func loadImage(path string) (image.Image, error) {
	data, err := assets.Files.ReadFile(path)
	if err != nil {
		return nil, err
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	return img, nil
}
