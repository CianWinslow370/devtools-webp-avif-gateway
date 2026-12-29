package convert

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type Request struct {
	Filename string `json:"filename"`
	Format   string `json:"format"`
	Image    []byte `json:"image"`
}

type Result struct {
	Format string `json:"format"`
	Key    string `json:"key"`
}

type Client struct {
	baseURL string
	key     string
	http    *http.Client
}

func NewClient(baseURL, key string) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), key: key, http: &http.Client{Timeout: 30 * time.Second}}
}

func (c *Client) Convert(r Request) (Result, error) {
	format, err := OutputFormat(r.Format)
	if err != nil {
		return Result{}, err
	}
	objectKey := "devtools/" + strings.TrimSuffix(r.Filename, "."+extension(r.Filename)) + "." + format
	image, err := c.call("POST", "/v1/image/upload", map[string]any{
		"file": base64.StdEncoding.EncodeToString(r.Image), "filename": r.Filename,
	})
	if err != nil {
		return Result{}, err
	}
	imageID, err := valueString(image, "id")
	if err != nil {
		return Result{}, err
	}
	// image.resize is the release-format decision and storage write.
	_, resizeErr := c.call("POST", "/v1/image/resize", map[string]any{
		"image": imageID, "width": 0, "height": 0, "fit": "inside", "enlarge": false,
		"format": format, "store": objectKey,
	})
	if resizeErr != nil {
		return Result{}, resizeErr
	}
	return Result{Format: format, Key: objectKey}, nil
}

func OutputFormat(input string) (string, error) {
	switch strings.ToLower(input) {
	case "webp":
		return "webp", nil
	case "avif":
		return "avif", nil
	default:
		return "", fmt.Errorf("format must be webp or avif")
	}
}

func extension(name string) string {
	parts := strings.Split(name, ".")
	if len(parts) < 2 {
		return "input"
	}
	return parts[len(parts)-1]
}

func (c *Client) EnsureBucket(name string) error {
	_, err := c.call("POST", "/v1/storage/bucket/create", map[string]any{"name": name})
	return err
}

func (c *Client) call(method, path string, body any) (map[string]any, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(method, c.baseURL+path, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var envelope struct {
		OK    bool           `json:"ok"`
		Data  map[string]any `json:"data"`
		Error map[string]any `json:"error"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&envelope); err != nil {
		return nil, err
	}
	if !envelope.OK {
		return nil, fmt.Errorf("infrai request rejected: %v", envelope.Error)
	}
	return envelope.Data, nil
}

func valueString(data map[string]any, field string) (string, error) {
	value, ok := data[field].(string)
	if !ok || value == "" {
		return "", fmt.Errorf("response data missing %s", field)
	}
	return value, nil
}

func RunFromEnvironment(r Request) (Result, error) {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		return Result{}, fmt.Errorf("INFRAI_API_KEY is required")
	}
	c := NewClient("https://api.infrai.cc", key)
	if err := c.EnsureBucket(os.Getenv("INFRAI_BUCKET")); err != nil {
		return Result{}, err
	}
	return c.Convert(r)
}
