package utility

import (
	"bytes"
	"io"
	"net/http"
	"time"
)

func HttpSendWithPost(url string, data []byte, timeout int64) (HttpResponse, error) {
	return HttpSend(url, data, "POST", timeout)
}

func HttpSend(url string, data []byte, method string, timeout int64) (HttpResponse, error) {
	req, err := http.NewRequest(method, url, bytes.NewBuffer(data))
	if err != nil {
		var zero HttpResponse
		return zero, err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		var zero HttpResponse
		return zero, err
	}
	defer resp.Body.Close() // 务必关闭 Body 以释放连接

	// 5. 处理响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		var zero HttpResponse
		return zero, err
	}

	return HttpResponse{
		StatusCode: resp.StatusCode,
		Body:       body,
	}, nil
}

type HttpResponse struct {
	StatusCode int
	Body       []byte
}
