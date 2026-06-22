package client

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/zixuan-eb/shopee-sdk-go/config"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"time"
)

type APIClient struct {
	Cfg    *config.Configuration
	client *http.Client
}

func NewAPIClient(cfg *config.Configuration) *APIClient {
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: 60 * time.Second, // 稍微延长超时时间，Shopee 有时较慢
		}
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	// 针对高并发优化连接池
	transport.MaxIdleConns = 100
	transport.MaxIdleConnsPerHost = 10
	transport.IdleConnTimeout = 90 * time.Second

	if cfg.EnableProxy && cfg.ProxyUrl != "" {
		if proxyURL, err := url.Parse(cfg.ProxyUrl); err == nil {
			transport.Proxy = http.ProxyURL(proxyURL)
		}
	}

	if cfg.EnableLog {
		httpClient.Transport = &LoggingTransport{
			Base:   transport,
			Logger: cfg.Logger,
		}
	} else {
		httpClient.Transport = transport
	}

	return &APIClient{
		Cfg:    cfg,
		client: httpClient,
	}
}

// parseQueryParams 将 struct 转换为 URL Query 参数
func (c *APIClient) parseQueryParams(body interface{}, params *url.Values) {
	if body == nil {
		return
	}
	b, err := json.Marshal(body)
	if err != nil {
		return
	}
	var m map[string]interface{}
	decoder := json.NewDecoder(bytes.NewReader(b))
	decoder.UseNumber()
	if err := decoder.Decode(&m); err != nil {
		return
	}
	for k, val := range m {
		if val == nil {
			continue
		}
		v := reflect.ValueOf(val)
		if v.Kind() == reflect.Slice || v.Kind() == reflect.Array {
			for i := 0; i < v.Len(); i++ {
				item := v.Index(i).Interface()
				if jn, ok := item.(json.Number); ok {
					params.Add(k, jn.String())
				} else {
					params.Add(k, fmt.Sprintf("%v", item))
				}
			}
		} else {
			if jn, ok := val.(json.Number); ok {
				params.Set(k, jn.String())
			} else {
				params.Set(k, fmt.Sprintf("%v", val))
			}
		}
	}
}

// sign 生成 Shopee API 签名
func (c *APIClient) sign(path string, timestamp int64, accessToken string, id string) string {
	baseString := fmt.Sprintf("%s%s%d", c.Cfg.PartnerID, path, timestamp)
	if accessToken != "" {
		baseString += accessToken
	}
	if id != "" {
		baseString += id
	}

	h := hmac.New(sha256.New, []byte(c.Cfg.PartnerKey))
	h.Write([]byte(baseString))
	return hex.EncodeToString(h.Sum(nil))
}

func (c *APIClient) Call(
	ctx context.Context,
	path string,
	method string,
	body interface{},
	v interface{},
) (*http.Response, error) {
	timestamp := time.Now().Unix()

	var accessToken, id string
	isPublicApi := path == "/api/v2/auth/token/get" || path == "/api/v2/auth/access_token/get"

	if !isPublicApi {
		accessToken = c.Cfg.GetContextAccessToken(ctx)
		id = c.Cfg.GetContextShopID(ctx)
	}

	sign := c.sign(path, timestamp, accessToken, id)

	queryParams := url.Values{}
	queryParams.Set("partner_id", c.Cfg.PartnerID)
	queryParams.Set("timestamp", strconv.FormatInt(timestamp, 10))
	queryParams.Set("sign", sign)
	if accessToken != "" {
		queryParams.Set("access_token", accessToken)
	}
	if id != "" {
		queryParams.Set("shop_id", id)
	}

	var reqBody io.Reader
	if method == http.MethodGet {
		c.parseQueryParams(body, &queryParams)
	} else if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewReader(b)
	}

	baseURL := c.Cfg.BaseURL
	if c.Cfg.IsSandbox {
		baseURL = config.BaseURLSandbox
	}

	fullURL := fmt.Sprintf("%s%s?%s", baseURL, path, queryParams.Encode())
	req, err := http.NewRequestWithContext(ctx, method, fullURL, reqBody)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.Cfg.UserAgent)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp, err
	}

	if v != nil {
		if err := json.Unmarshal(bodyBytes, v); err != nil {
			return resp, err
		}
		// 检查 Shopee 业务错误
		if rv := reflect.ValueOf(v); rv.Kind() == reflect.Ptr {
			elem := rv.Elem()
			if elem.Kind() == reflect.Struct {
				errorField := elem.FieldByName("Error")
				messageField := elem.FieldByName("Message")
				if errorField.IsValid() && errorField.Kind() == reflect.String && errorField.String() != "" {
					msg := ""
					if messageField.IsValid() && messageField.Kind() == reflect.String {
						msg = messageField.String()
					}
					return resp, fmt.Errorf("shopee api error: %s (message: %s)", errorField.String(), msg)
				}
			}
		}
	}

	return resp, nil
}
