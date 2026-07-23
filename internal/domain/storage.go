package domain

import "io"

type FileStorage interface {
	Upload(key string, reader io.Reader, contentType string) error
	Download(key string) (io.ReadCloser, error)
	Delete(key string) error
	List(prefix string) ([]string, error)
	GetURL(key string) (string, error)
}

type FileMetadata struct {
	Key         string `json:"key"`
	Size        int64  `json:"size"`
	ContentType string `json:"content_type"`
	URL         string `json:"url,omitempty"`
}
