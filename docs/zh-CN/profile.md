# Malleable C2 Profile

> **其他语言**: [English](../en/profile.md)

## 概述

Malleable C2 Profile 定义 HTTP 流量的外观，让 C2 流量伪装成正常网站访问。

## Profile 结构

```
http-get {
    client {
        header "User-Agent" "Mozilla/5.0 ...";
        metadata {
            header "Cookie";
            base64;
        }
        uri "/load";
    }
    server {
        output { print; }
    }
}
```

## 支持的编码

| 编码 | 说明 |
|------|------|
| `base64` | 标准 Base64 |
| `base64url` | URL-safe Base64 |
| `netbios` | NetBIOS 编码 |
| `mask` | XOR mask |
| `print` | 直接传输 |

## 相关文档

- [通信协议](protocol.md) — 帧格式
- [Evasion](evasion.md) — 流量规避
