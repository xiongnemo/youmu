# 加密协议

> **其他语言**: [English](../en/crypto.md)

## 概述

Youmu 使用混合加密方案：RSA 保护密钥交换，AES 保护数据传输，HMAC 保护完整性。

## 密钥派生

```
Youmu 启动时：
  生成 16 字节 random global_key
  SHA256(global_key) → [前 16 字节 = HMAC key] [后 16 字节 = AES key]
```

## 首次上线（RSA 加密）

```
Youmu → Server:
  RSA_PUB(16B global_key + metadata) → Base64 → HTTP Cookie

Server 解密：
  RSA_PRIV(cookie) → 提取 global_key → 派生 AES/HMAC key
```

## 后续通信（AES 加密）

```
发送方：
  plaintext = [4B counter][4B data_len+4][4B reply_type][data]
  ciphertext = AES-CBC(plaintext, key, iv="abcdefghijklmnop")
  frame = [4B send_len][ciphertext][16B HMAC-SHA256(ciphertext)]

接收方：
  验证 HMAC → AES-CBC 解密 → 解析 [counter][data_len][reply_type][data]
```

## Metadata 格式（CS 4.1+ 兼容）

```
[2B magic=0xBEEF]
[4B meta_len]
[16B global_key]
[2B charset_ansi]
[2B charset_oem]
[4B beacon_id]
[4B pid]
[2B port]
[1B flags]           // bit0=x64, bit1=high_integrity, bit2=wow64
[1B os_major]
[1B os_minor]
[2B os_build]
[4B ptr_func]        // Smart Inject (0 if not available)
[4B ptr_gmh]
[4B ptr_gpa]
[4B internal_ip]     // IPv4, little-endian
[NTS computer\tuser\tprocess]
```

## 编码器

Metadata 和任务数据支持 6 种编码：

| 编码 | 说明 | 用途 |
|------|------|------|
| Base64 | 标准 Base64 | 默认编码 |
| Base64URL | URL-safe Base64 | HTTP 参数 |
| NetBIOS | 每字节拆成两个 nibble + 'A' | DNS/NetBIOS 通道 |
| NetBIOSU | NetBIOS 大写 | 变体 |
| Mask | 4 字节 XOR mask | 混淆 |
| Hex | 十六进制 | 调试 |

## 相关文档

- [架构设计](architecture.md) — 整体架构
- [通信协议](protocol.md) — 二进制帧格式
- [构建指南](building.md) — 编译时配置注入
