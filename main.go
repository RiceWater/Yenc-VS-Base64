package main

import (
	"bytes"
	b64 "encoding/base64"
	"fmt"
	"log"

	"image"
	"image/jpeg"
	"os"

	"github.com/go-newsgroups/yenc"
)

func main() {
	// Get image
	imgBytes, err := os.ReadFile("./image.jpg")
	if err != nil {
		log.Fatal(err.Error())
	}
	fmt.Println(len(imgBytes))

	// Export as txt using base64 to compare against yenc
	base64Image := b64.StdEncoding.EncodeToString(imgBytes)
	os.WriteFile("./baase64-4.txt", []byte(base64Image), 0644)

	// Export as txt using yenc  to compare against base64
	encodedImg := yenc.Encode("./encodedImage.jpg", imgBytes, 128)
	os.WriteFile("yenc.txt", encodedImg, 0644)

	// Decode yenc.txt
	yencEncodedBytes, _ := os.ReadFile("./yenc.txt")
	part, _ := yenc.Decode(yencEncodedBytes)

	// Export decoded bytes from yenc.txt to image; recreating the encoded image
	file, _ := os.Create("decodedImage.jpg")
	var reader = bytes.NewReader(part.Data)
	imageImage, _, _ := image.Decode(reader)
	jpeg.Encode(file, imageImage, &jpeg.Options{Quality: 85}) // 85 < X leads to larger size
}
