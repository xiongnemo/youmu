# Malleable C2 Profile

## 概述

Malleable C2 Profile 是一种 DSL（领域特定语言），用于定义 HTTP 流量的外观。通过 Profile，可以让 C2 流量伪装成正常网站访问。

## Profile 结构

```
http-get {
    client {
        header "User-Agent" "Mozilla/5.0 ...";
        header "Accept" "*/*";
        metadata {
            header "Cookie";
            base64;
            prepend "session=";
        }
        uri "/load";
    }
    server {
        header "Content-Type" "application/octet-stream";
        output {
            print;
        }
    }
}

http-post {
    client {
        header "Content-Type" "application/octet-stream";
        output {
            print;
        }
        uri "/submit.php";
    }
    server {
        output {
            print;
        }
    }
}
```

## 支持的指令

### http-get / http-post

| 指令 | 说明 |
|------|------|
| `uri` | URI 路径 |
| `header` | HTTP 头 |
| `metadata` | metadata 放置位置 |
| `output` | 输出放置位置 |

### metadata 块

| 指令 | 说明 |
|------|------|
| `header "name"` | 放入指定 header |
| `parameter "name"` | 放入指定参数 |
| `cookie "name"` | 放入指定 cookie |
| `uri-append` | 追加到 URI |
| `print` | 直接放入 body |
| `base64` | Base64 编码 |
| `base64url` | URL-safe Base64 |
| `netbios` | NetBIOS 编码 |
| `netbiosu` | NetBIOS 大写编码 |
| `mask` | XOR mask |
| `prepend "str"` | 前缀 |
| `append "str"` | 后缀 |

## 默认 Profile

```
http-get:
  URI: /load
  Metadata: Cookie session=base64
  User-Agent: Chrome/120

http-post:
  URI: /submit.php
  Output: print (直接放入 body)
  Content-Type: application/octet-stream
```

## 使用

```go
// 解析 profile
profile, err := profile.Parse(profileData)

// 或使用默认 profile
profile := profile.DefaultProfile()

// 创建变换引擎
transform := profile.NewTransform(profile)

// 变换请求
transform.TransformGetRequest(req, metadata)

// 变换响应
data, err := transform.TransformGetResponse(body)
```

## 参考

- [CS Malleable C2 文档](https://hstechdocs.helpsystems.com/manuals/cobaltstrike/current/userguide/content/topics/malleable-c2_main.htm)
- [Malleable C2 Profiles](https://github.com/Cobalt-Strike/Malleable-C2-Profiles)
- [goMalleable](https://github.com/D00Movenok/goMalleable)
