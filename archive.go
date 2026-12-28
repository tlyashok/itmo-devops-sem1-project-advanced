package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"net/http"
	"path"
	"strings"
)

const maxUpload = 32 << 20
const maxCSV = 64 << 20

func readLimited(r io.Reader, limit int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, errors.New("file too large")
	}
	return b, nil
}

func payload(r *http.Request) ([]byte, error) {
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		f, _, err := r.FormFile("file")
		if err != nil {
			return nil, err
		}
		defer f.Close()
		return readLimited(f, maxUpload)
	}
	return readLimited(r.Body, maxUpload)
}

// Read just one regular CSV into memory. Archive paths are never used as disk paths.
func unpack(data []byte, kind string) ([]byte, error) {
	var result []byte
	accept := func(r io.Reader) error {
		if result != nil {
			return errors.New("multiple CSV files")
		}
		b, err := readLimited(r, maxCSV)
		if err != nil {
			return err
		}
		result = b
		return nil
	}
	isCSV := func(name string) bool {
		return strings.EqualFold(path.Ext(name), ".csv") && !strings.HasPrefix(path.Base(name), "._")
	}
	switch kind {
	case "", "zip":
		z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, err
		}
		for _, f := range z.File {
			if !f.Mode().IsRegular() || !isCSV(f.Name) {
				continue
			}
			rd, err := f.Open()
			if err != nil {
				return nil, err
			}
			err = accept(rd)
			rd.Close()
			if err != nil {
				return nil, err
			}
		}
	case "tar":
		tr := tar.NewReader(bytes.NewReader(data))
		for {
			h, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, err
			}
			if h.Typeflag == tar.TypeReg && isCSV(h.Name) {
				if err := accept(tr); err != nil {
					return nil, err
				}
			}
		}
	default:
		return nil, errors.New("expected type=zip or type=tar")
	}
	if len(result) == 0 {
		return nil, errors.New("missing CSV")
	}
	return result, nil
}
