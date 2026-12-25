package httpapi

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"strings"
)

func customIcon(data []byte) string {
	cfg, kind, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 2048 || cfg.Height > 2048 {
		return ""
	}
	var src image.Image
	switch kind {
	case "png":
		src, err = png.Decode(bytes.NewReader(data))
	case "jpeg":
		src, err = jpeg.Decode(bytes.NewReader(data))
	default:
		return ""
	}
	if err != nil {
		return ""
	}
	width, height := 32, 32
	if cfg.Width > cfg.Height {
		height = max(1, 32*cfg.Height/cfg.Width)
	} else if cfg.Height > cfg.Width {
		width = max(1, 32*cfg.Width/cfg.Height)
	}
	bounds := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			dst.Set((32-width)/2+x, (32-height)/2+y, src.At(bounds.Min.X+x*cfg.Width/width, bounds.Min.Y+y*cfg.Height/height))
		}
	}
	var out bytes.Buffer
	if png.Encode(&out, dst) != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(out.Bytes())
}

func decodeDeployment(w http.ResponseWriter, r *http.Request, in *installRequest) bool {
	var data []byte
	var err error
	fields := map[string][]byte{}
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		r.Body = http.MaxBytesReader(w, r.Body, 1200000)
		reader, e := r.MultipartReader()
		if e != nil {
			return false
		}
		for {
			part, e := reader.NextPart()
			if e == io.EOF {
				break
			}
			if e != nil {
				return false
			}
			name := part.FormName()
			size, ok := map[string]int64{"config": 65536, "compose": 60000, "icon": 1048576}[name]
			if !ok || fields[name] != nil {
				return false
			}
			b, e := io.ReadAll(io.LimitReader(part, size+1))
			if e != nil || len(b) == 0 || int64(len(b)) > size {
				return false
			}
			fields[name] = b
		}
		data = fields["config"]
	} else {
		data, err = io.ReadAll(http.MaxBytesReader(w, r.Body, 65536))
	}
	if err != nil || json.Unmarshal(data, in) != nil {
		return false
	}
	if len(fields) > 0 && in.AppID != "custom" {
		return false
	}
	if b := fields["compose"]; b != nil {
		if in.Compose != "" {
			return false
		}
		in.Compose = string(b)
	}
	if b := fields["icon"]; b != nil {
		in.icon = customIcon(b)
		if in.icon == "" {
			return false
		}
	}
	return true
}

func (in installRequest) requestHash() string {
	if in.icon == "" {
		return fingerprint(in)
	}
	return fingerprint([]any{in, in.icon})
}
