package storage

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

type S3Storage struct {
	bucket      string
	region      string
	accessKey   string
	secretKey   string
	endpoint    string
	usePathStyle bool
}

type S3Config struct {
	Bucket      string
	Region      string
	AccessKey   string
	SecretKey   string
	Endpoint    string
	UsePathStyle bool
}

func NewS3Storage(cfg S3Config) *S3Storage {
	if cfg.Endpoint == "" {
		cfg.Endpoint = fmt.Sprintf("s3.%s.amazonaws.com", cfg.Region)
	}
	return &S3Storage{
		bucket:       cfg.Bucket,
		region:       cfg.Region,
		accessKey:    cfg.AccessKey,
		secretKey:    cfg.SecretKey,
		endpoint:     cfg.Endpoint,
		usePathStyle: cfg.UsePathStyle,
	}
}

func (s *S3Storage) Upload(key string, reader io.Reader, contentType string) error {
	body, err := io.ReadAll(reader)
	if err != nil {
		return err
	}

	url := s.getURL(key)
	req, err := http.NewRequest("PUT", url, bytes.NewReader(body))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Date", time.Now().UTC().Format(http.TimeFormat))
	s.signRequest(req)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("S3 upload failed with status %d", resp.StatusCode)
	}
	return nil
}

func (s *S3Storage) Download(key string) (io.ReadCloser, error) {
	url := s.getURL(key)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Date", time.Now().UTC().Format(http.TimeFormat))
	s.signRequest(req)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		resp.Body.Close()
		return nil, fmt.Errorf("S3 download failed with status %d", resp.StatusCode)
	}

	return resp.Body, nil
}

func (s *S3Storage) Delete(key string) error {
	url := s.getURL(key)
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("Date", time.Now().UTC().Format(http.TimeFormat))
	s.signRequest(req)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("S3 delete failed with status %d", resp.StatusCode)
	}
	return nil
}

func (s *S3Storage) List(prefix string) ([]string, error) {
	url := fmt.Sprintf("%s?prefix=%s", s.getURL(""), prefix)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Date", time.Now().UTC().Format(http.TimeFormat))
	s.signRequest(req)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("S3 list failed with status %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var files []string
	parts := strings.Split(string(body), "<Key>")
	for _, part := range parts[1:] {
		end := strings.Index(part, "</Key>")
		if end > 0 {
			files = append(files, part[:end])
		}
	}

	return files, nil
}

func (s *S3Storage) GetURL(key string) (string, error) {
	if s.usePathStyle {
		return fmt.Sprintf("https://%s/%s/%s", s.endpoint, s.bucket, key), nil
	}
	return fmt.Sprintf("https://%s.%s/%s", s.bucket, s.endpoint, key), nil
}

func (s *S3Storage) getURL(key string) string {
	if s.usePathStyle {
		return fmt.Sprintf("https://%s/%s/%s", s.endpoint, s.bucket, key)
	}
	return fmt.Sprintf("https://%s.%s/%s", s.bucket, s.endpoint, key)
}

func (s *S3Storage) signRequest(req *http.Request) {
	date := req.Header.Get("Date")
	stringToSign := fmt.Sprintf("%s\n\n\n%s\n/%s/%s",
		req.Method, date, s.bucket, req.URL.Path)

	hasher := hmac.New(sha256.New, []byte(s.secretKey))
	hasher.Write([]byte(stringToSign))
	signature := hex.EncodeToString(hasher.Sum(nil))

	authHeader := fmt.Sprintf("AWS %s:%s", s.accessKey, signature)
	req.Header.Set("Authorization", authHeader)
}

func (s *S3Storage) canonicalQueryString(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%s", k, params[k]))
	}
	return strings.Join(parts, "&")
}
