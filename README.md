# yEnc vs Base64

A small R&D project comparing **yEnc** and **Base64** for encoding binary images into text.

## Why

Base64 is the usual go-to for turning an image into a string (data URIs, JSON payloads, etc.). The problem: Base64 carries a **~33% size overhead** because it maps every 3 bytes onto 4 ASCII characters.

Looking for something leaner, I ran into [**yEnc**](https://en.wikipedia.org/wiki/YEnc), an encoding born in the Usenet world that only adds a **~1–2% overhead**. After running the two side by side against a real image, yEnc consistently produces a noticeably smaller text output, and the image round-trips back to its original form.

## The Catch

yEnc is **not UTF-8 safe**. It emits bytes across the full 0–255 range, so the output is not clean text in a UTF-8 pipeline. That limits where you can drop it in. But, the range is perfect for images.

It fits when **both ends agree on the encoding** and UTF-8 isn't in the way. Example: you want to push an image through a form/field that only accepts text (no file upload). Encode client-side with yEnc, and the **server decodes with yEnc** to reconstruct the image, smaller payload than Base64 for the same picture.

## What This Does

`main.go`:

1. Reads `image.jpg` from disk and prints its byte size.
2. Encodes it with **Base64** → `baase64-4.txt`.
3. Encodes it with **yEnc** → `yenc.txt`.
4. Decodes `yenc.txt` back to bytes and re-encodes to a JPEG → `decodedImage.jpg`, proving the round-trip.

Compare the sizes of `baase64-4.txt` vs `yenc.txt` to see the difference.

> Note: the JPEG re-encode uses `Quality: 85`. Any more than thatwill produce a *larger* file.

## Run

```bash
go mod download
go run main.go
```

Then check the output files:

```bash
ls -la baase64-4.txt yenc.txt decodedImage.jpg
```

## Dependencies

- Go 1.26+
- [`github.com/go-newsgroups/yenc`](https://github.com/go-newsgroups/yenc)

## Findings

| Encoding | Overhead | UTF-8 safe | Use case |
|----------|----------|------------|----------|
| Base64   | ~33%     | Yes        | General text pipelines, data URIs, JSON |
| yEnc     | ~1–2%    | No         | Both ends control the encoding; smaller payloads through text-only channels |

**In conclusion:** yEnc wins on size and Base64 wins on compatibility. 

> Special Note: even the yEnc `.txt` is still bigger than just zipping the image. 😄 So, just zip if you can. This comparison is only interesting when you're stuck sending text
