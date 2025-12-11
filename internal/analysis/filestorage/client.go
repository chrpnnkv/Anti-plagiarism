package filestorage

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type HTTPFileStorageClient struct {
	baseURL string
	http    *http.Client
}

func NewHTTPFileStorageClient(baseURL string) *HTTPFileStorageClient {
	return &HTTPFileStorageClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *HTTPFileStorageClient) GetFileContent(ctx context.Context, fileID string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/files/"+fileID, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("filestorage returned %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}
