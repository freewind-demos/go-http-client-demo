package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// 演示 Go 语言的 HTTP 客户端

// 响应结构
type Response struct {
	StatusCode int
	Header     http.Header
	Body       string
}

// GET 请求
func doGet(client *http.Client, targetURL string) (*Response, error) {
	resp, err := client.Get(targetURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return &Response{
		StatusCode: resp.StatusCode,
		Header:     resp.Header,
		Body:       string(body),
	}, nil
}

// POST 请求（表单）
func doPostForm(client *http.Client, targetURL string, data url.Values) (*Response, error) {
	resp, err := client.PostForm(targetURL, data)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return &Response{
		StatusCode: resp.StatusCode,
		Body:       string(body),
	}, nil
}

// POST 请求（JSON）
func doPostJSON(client *http.Client, targetURL string, jsonData interface{}) (*Response, error) {
	// 序列化 JSON
	jsonBytes, err := json.Marshal(jsonData)
	if err != nil {
		return nil, err
	}

	// 创建请求
	req, err := http.NewRequest("POST", targetURL, bytes.NewBuffer(jsonBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return &Response{
		StatusCode: resp.StatusCode,
		Header:     resp.Header,
		Body:       string(body),
	}, nil
}

// 自定义请求
func doRequest(client *http.Client, method, targetURL string, body []byte) (*Response, error) {
	req, err := http.NewRequest(method, targetURL, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	// 设置请求头
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Go HTTP Client Demo")

	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return &Response{
		StatusCode: resp.StatusCode,
		Header:     resp.Header,
		Body:       string(respBody),
	}, nil
}

func main() {
	// 创建自定义客户端
	client := &http.Client{
		Timeout: 30 * time.Second,
		// 可以设置Transport自定义传输层
		// Transport: &http.Transport{
		// 	MaxIdleConns: 100,
		// },
	}

	// ========== GET 请求 ==========
	fmt.Println("=== GET 请求 ===")

	// 使用 httpbin.org 测试
	resp, err := doGet(client, "https://httpbin.org/get")
	if err != nil {
		log.Printf("请求失败: %v\n", err)
	} else {
		fmt.Printf("状态码: %d\n", resp.StatusCode)
		fmt.Printf("响应内容: %s\n", resp.Body[:min(200, len(resp.Body))])
	}

	// ========== POST 表单 ==========
	fmt.Println("\n=== POST 表单 ===")

	formData := url.Values{}
	formData.Set("name", "张三")
	formData.Set("age", "25")

	resp, err = doPostForm(client, "https://httpbin.org/post", formData)
	if err != nil {
		log.Printf("请求失败: %v\n", err)
	} else {
		fmt.Printf("状态码: %d\n", resp.StatusCode)
	}

	// ========== POST JSON ==========
	fmt.Println("\n=== POST JSON ===")

	jsonData := map[string]interface{}{
		"name": "李四",
		"age":  30,
		"city": "北京",
	}

	resp, err = doPostJSON(client, "https://httpbin.org/post", jsonData)
	if err != nil {
		log.Printf("请求失败: %v\n", err)
	} else {
		fmt.Printf("状态码: %d\n", resp.StatusCode)
	}

	// ========== 自定义请求 ==========
	fmt.Println("\n=== 自定义请求 ===")

	resp, err = doRequest(client, "PUT", "https://httpbin.org/put", []byte(`{"key":"value"}`))
	if err != nil {
		log.Printf("请求失败: %v\n", err)
	} else {
		fmt.Printf("状态码: %d\n", resp.StatusCode)
	}

	// ========== 错误处理示例 ==========
	fmt.Println("\n=== 错误处理 ===")

	// 404 错误
	resp, _ = doGet(client, "https://httpbin.org/status/404")
	if resp != nil {
		fmt.Printf("404 响应码: %d\n", resp.StatusCode)
	}

	// 超时示例
	timeoutClient := &http.Client{Timeout: 1 * time.Millisecond}
	_, err = doGet(timeoutClient, "https://httpbin.org/delay/5")
	if err != nil {
		fmt.Printf("超时错误: %v\n", err)
	}

	// ========== URL 构建 ==========
	fmt.Println("\n=== URL 构建 ===")

	baseURL, _ := url.Parse("https://httpbin.org")
	baseURL.Path += "/get"

	query := baseURL.Query()
	query.Set("name", "张三")
	query.Set("age", "25")
	baseURL.RawQuery = query.Encode()

	fmt.Printf("构建的 URL: %s\n", baseURL.String())

	// ========== 字符串处理 ==========
	fmt.Println("\n=== 字符串处理 ===")

	str := "  Hello, World!  "
	fmt.Printf("原字符串: '%s'\n", strings.TrimSpace(str))
	fmt.Printf("转大写: %s\n", strings.ToUpper(str))
	fmt.Printf("包含检查: %v\n", strings.Contains(str, "World"))
	fmt.Printf("分割: %v\n", strings.Split("a,b,c", ","))
	fmt.Printf("替换: %s\n", strings.ReplaceAll("foo bar foo", "foo", "baz"))
}
