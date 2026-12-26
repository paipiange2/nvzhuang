package tryon

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"strings"
)

// OpenAI 官方多图编辑接口及兼容网关。
type OpenAIImages struct {
	apiKey  string
	baseURL string
	model   string
	name    string
	client  *http.Client
}

// NewOpenAIImages 从配置创建适配器
func NewOpenAIImages(cfg *ModelConfig) *OpenAIImages {
	return &OpenAIImages{
		apiKey:  cfg.APIKey,
		baseURL: strings.TrimRight(cfg.BaseURL, "/"),
		model:   cfg.Model,
		name:    cfg.Name,
		client:  newModelHTTPClient(cfg.ClientProvided),
	}
}

func (o *OpenAIImages) Name() string { return o.name }

type gptImageRequest struct {
	Model   string   `json:"model"`
	Prompt  string   `json:"prompt,omitempty"`
	Image   []string `json:"image,omitempty"`
	Size    string   `json:"size,omitempty"`
	Quality string   `json:"quality,omitempty"`
	N       int      `json:"n,omitempty"`
}

// gptImageResponse OpenAI Images API 响应
type gptImageResponse struct {
	Data  []gptImageData `json:"data"`
	Error *gptAPIError   `json:"error,omitempty"`
}

type gptImageData struct {
	B64JSON string `json:"b64_json"`
	URL     string `json:"url"`
}

type gptAPIError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    string `json:"code"`
}

// 官方图片编辑接口通过多个 image[] 文件接收参考图，不需要额外请求视觉模型。
func (o *OpenAIImages) editRequest(ctx context.Context, person, garment, prompt, size string) (*http.Request, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for key, value := range map[string]string{"model": o.model, "prompt": prompt, "size": normalizeOpenAISize(size), "quality": "high"} {
		if err := writer.WriteField(key, value); err != nil {
			return nil, err
		}
	}
	for i, value := range []string{person, garment} {
		mime, encoded := providerReferenceParts(value)
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="image[]"; filename="reference-%d.%s"`, i, strings.TrimPrefix(mime, "image/")))
		h.Set("Content-Type", mime)
		part, err := writer.CreatePart(h)
		if err != nil {
			return nil, err
		}
		if _, err := io.Copy(part, base64.NewDecoder(base64.StdEncoding, strings.NewReader(encoded))); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.baseURL+"/images/edits", &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req, nil
}

func (o *OpenAIImages) Generate(ctx context.Context, personB64, garmentB64, prompt, size string) (string, error) {
	if o.apiKey == "" {
		return "", fmt.Errorf("模型 %s 未配置 API Key", o.name)
	}

	var req *http.Request
	var err error
	if o.baseURL == "https://api.openai.com/v1" {
		req, err = o.editRequest(ctx, personB64, garmentB64, prompt, size)
	} else {
		// 自建多图网关使用 JSON 格式的参考图数组。
		body, marshalErr := json.Marshal(gptImageRequest{
			Model: o.model, Prompt: prompt, Size: normalizeOpenAISize(size), Quality: "high",
			Image: []string{providerReferenceURL(personB64), providerReferenceURL(garmentB64)},
		})
		if marshalErr != nil {
			return "", marshalErr
		}
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, o.baseURL+"/images/generations", bytes.NewReader(body))
		if err == nil {
			req.Header.Set("Content-Type", "application/json")
		}
	}
	if err != nil {
		return "", fmt.Errorf("模型服务请求创建失败")
	}
	req.Header.Set("Authorization", "Bearer "+o.apiKey)

	resp, err := o.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("无法连接模型服务")
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("图像 API 错误 (status %d)", resp.StatusCode)
	}

	var result gptImageResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", err
	}
	if result.Error != nil {
		return "", fmt.Errorf("图像 API 错误")
	}
	if len(result.Data) == 0 {
		return "", fmt.Errorf("图像 API 未返回图片")
	}
	// 优先 b64_json，其次 url（部分服务商返回 URL）
	if result.Data[0].B64JSON != "" {
		return result.Data[0].B64JSON, nil
	}
	if result.Data[0].URL != "" {
		return o.downloadImage(ctx, result.Data[0].URL)
	}
	return "", fmt.Errorf("图像 API 返回格式无法解析")
}

// downloadImage 下载 URL 图片并转 base64（部分服务商只返回 URL）
func (o *OpenAIImages) downloadImage(ctx context.Context, url string) (string, error) {
	if !sameProviderURL(o.baseURL, url) {
		return "", fmt.Errorf("不允许跨站下载结果图片")
	}
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("结果图片地址无效")
	}
	resp, err := o.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("无法下载模型结果图片")
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

// providerReferenceParts preserves the MIME of a validated reference. Older
// code calling a provider with raw base64 continues to get the PNG default.
func providerReferenceParts(s string) (mime, data string) {
	data = ensureBase64(s)
	header, _, _ := strings.Cut(s, ",")
	switch header {
	case "data:image/jpeg;base64":
		return "image/jpeg", data
	case "data:image/webp;base64":
		return "image/webp", data
	default:
		return "image/png", data
	}
}

func providerReferenceURL(s string) string {
	mime, data := providerReferenceParts(s)
	return "data:" + mime + ";base64," + data
}

// ensureBase64 兼容：如果传入的是 data URL，去掉前缀
func ensureBase64(s string) string {
	if len(s) > 22 && s[:5] == "data:" {
		if idx := bytes.IndexByte([]byte(s), ','); idx >= 0 {
			return s[idx+1:]
		}
	}
	return s
}

// decodeB64 辅助：校验 base64 合法性
func decodeB64(s string) error {
	s = ensureBase64(s)
	_, err := base64.StdEncoding.DecodeString(s)
	return err
}

// truncate 截断字符串，避免错误信息过长
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// normalizeOpenAISize 归一化尺寸。换装默认竖版 1024x1536（2:3）。
// GPT-Image 支持 1024x1024 / 1536x1024 / 1024x1536 / auto。
func normalizeOpenAISize(size string) string {
	switch size {
	case "1024x1024", "1536x1024", "1024x1536", "auto":
		return size
	case "", "1024x1792", "1792x1024":
		return "1024x1536"
	default:
		return "1024x1536"
	}
}

// osGetenv 读取环境变量
func osGetenv(name string) string { return os.Getenv(name) }

// encodeB64 字节转标准 base64
func encodeB64(data []byte) string { return base64.StdEncoding.EncodeToString(data) }
