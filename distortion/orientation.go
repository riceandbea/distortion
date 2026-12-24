package distortion

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
)

var errMalformedExifOrientation = errors.New("malformed EXIF orientation metadata")

func jpegOrientation(data []byte) (int, error) {
	if len(data) < 4 || data[0] != 0xff || data[1] != 0xd8 {
		return 0, errors.New("invalid JPEG header")
	}

	for offset := 2; offset < len(data); {
		if data[offset] != 0xff {
			return 0, errors.New("malformed JPEG marker sequence")
		}

		for offset < len(data) && data[offset] == 0xff {
			offset++
		}

		if offset >= len(data) {
			return 0, errors.New("incomplete JPEG marker")
		}

		marker := data[offset]
		offset++

		if marker == 0xda || marker == 0xd9 {
			return 1, nil
		}

		if marker == 0x01 || marker >= 0xd0 && marker <= 0xd8 {
			continue
		}

		if offset+2 > len(data) {
			return 0, errors.New("incomplete JPEG segment length")
		}

		segmentLength := int(binary.BigEndian.Uint16(data[offset : offset+2]))
		if segmentLength < 2 || offset+segmentLength > len(data) {
			return 0, errors.New("invalid JPEG segment length")
		}

		payload := data[offset+2 : offset+segmentLength]
		if marker == 0xe1 && bytes.HasPrefix(payload, []byte("Exif\x00\x00")) {
			return parseTIFFOrientation(payload[6:])
		}

		offset += segmentLength
	}

	return 1, nil
}

func parseTIFFOrientation(data []byte) (int, error) {
	if len(data) < 8 {
		return 0, errMalformedExifOrientation
	}

	var order binary.ByteOrder

	switch string(data[:2]) {
	case "II":
		order = binary.LittleEndian

	case "MM":
		order = binary.BigEndian

	default:
		return 0, errMalformedExifOrientation
	}

	if order.Uint16(data[2:4]) != 42 {
		return 0, errMalformedExifOrientation
	}

	ifdOffset := uint64(order.Uint32(data[4:8]))
	if ifdOffset+2 > uint64(len(data)) {
		return 0, errMalformedExifOrientation
	}

	entryCount := uint64(order.Uint16(data[ifdOffset : ifdOffset+2]))
	entriesOffset := ifdOffset + 2
	for i := uint64(0); i < entryCount; i++ {
		entryOffset := entriesOffset + i*12
		if entryOffset+12 > uint64(len(data)) {
			return 0, errMalformedExifOrientation
		}

		entry := data[entryOffset : entryOffset+12]
		if order.Uint16(entry[0:2]) != 0x0112 {
			continue
		}

		valueType := order.Uint16(entry[2:4])
		valueCount := order.Uint32(entry[4:8])
		if valueType != 3 || valueCount == 0 {
			return 0, errMalformedExifOrientation
		}

		valueOffset := entryOffset + 8
		if uint64(valueCount)*2 > 4 {
			valueOffset = uint64(order.Uint32(entry[8:12]))
		}
		if valueOffset+2 > uint64(len(data)) {
			return 0, errMalformedExifOrientation
		}

		orientation := int(order.Uint16(data[valueOffset : valueOffset+2]))
		if orientation < 1 || orientation > 8 {
			return 0, errMalformedExifOrientation
		}
		return orientation, nil
	}

	return 1, nil
}

func orientImage(img image.Image, orientation int) image.Image {
	if orientation < 2 || orientation > 8 {
		return img
	}

	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	outputWidth, outputHeight := width, height
	if orientation >= 5 {
		outputWidth, outputHeight = height, width
	}

	output := image.NewRGBA(image.Rect(0, 0, outputWidth, outputHeight))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			destinationX, destinationY := x, y
			switch orientation {
			case 2:
				destinationX = width - 1 - x

			case 3:
				destinationX, destinationY = width-1-x, height-1-y

			case 4:
				destinationY = height - 1 - y

			case 5:
				destinationX, destinationY = y, x

			case 6:
				destinationX, destinationY = height-1-y, x

			case 7:
				destinationX, destinationY = height-1-y, width-1-x

			case 8:
				destinationX, destinationY = y, width-1-x
			}

			output.Set(destinationX, destinationY, img.At(bounds.Min.X+x, bounds.Min.Y+y))
		}
	}

	return output
}
