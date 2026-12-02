package upload

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Upload é o porte fiel do uploadToAnonfiles do voidx.py — apesar do nome, o
// Python já usa GoFile:
//
//	GET  https://api.gofile.io/getServer            → {"data":{"server":"..."}}
//	POST https://{server}.gofile.io/uploadFile       multipart campo "file"
//	                                                 → {"data":{"downloadPage":"..."}}
//
// Observação: o Python NÃO checa tamanho (o antigo guard de 100MB do esqueleto
// não existe no voidx.py e foi removido para manter o porte 1:1).
func Upload(ctx context.Context, path string) (string, error) {
	server, err := gofileServer(ctx)
	if err != nil {
		return "", err
	}

	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("file", filepath.Base(path))
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(part, f); err != nil {
		return "", err
	}
	if err := mw.Close(); err != nil {
		return "", err
	}

	url := fmt.Sprintf("https://%s.gofile.io/uploadFile", server)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var parsed struct {
		Data struct {
			DownloadPage string `json:"downloadPage"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", err
	}
	if parsed.Data.DownloadPage == "" {
		return "", errors.New("gofile: downloadPage ausente")
	}
	return parsed.Data.DownloadPage, nil
}

func gofileServer(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.gofile.io/getServer", nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var parsed struct {
		Data struct {
			Server string `json:"server"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", err
	}
	if parsed.Data.Server == "" {
		return "", errors.New("gofile: getServer sem server")
	}
	return parsed.Data.Server, nil
}
