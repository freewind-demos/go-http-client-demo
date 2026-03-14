# Go HTTP 客户端 Demo

## 简介

演示 Go 语言中的 HTTP 客户端请求。

## 基本原理

net/http 提供 Client 类型，支持 GET、POST 等方法，自定义请求等。

## 启动和使用

### 环境要求
- Go 1.21+

### 安装和运行

```bash
cd go-http-client-demo
go run main.go
```

## 教程

### GET 请求

```go
client := &http.Client{}
resp, _ := client.Get("https://example.com")
defer resp.Body.Close()
```

### POST 请求

```go
resp, _ := client.PostForm("https://example.com/post",
    url.Values{"name": {"张三"}})
```

### POST JSON

```go
jsonData, _ := json.Marshal(map[string]interface{}{"name": "张三"})
req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
req.Header.Set("Content-Type", "application/json")
resp, _ := client.Do(req)
```

### 自定义 Client

```go
client := &http.Client{
    Timeout: 30 * time.Second,
}
```

### 要点

1. 记得关闭 Response.Body
2. 设置 Timeout 防止挂起
3. Header 需要手动设置
4. 使用 httpbin.org 测试
