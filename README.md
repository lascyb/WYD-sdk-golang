# WYD-sdk-golang

无忧达 OMS OpenAPI Go 基础 SDK。负责组装公共信封、AES 加解密业务报文并发送请求；各接口业务字段按官方文档自行组织。

协议依据：[无忧达 OMS OpenAPI](https://oms-openapi.wydgroup.com/oms/openapi/zh-cn/index.html)

## 安装

```shell
go get github.com/lascyb/WYD-sdk-golang
```

要求 Go 1.21 及以上，无第三方依赖。

## 快速开始

```go
package main

import (
	"context"
	"log"

	wyd "github.com/lascyb/WYD-sdk-golang"
)

func main() {
	client, err := wyd.NewClient("yourAppId", "yourAppSecretBase64",
		wyd.WithBaseURL(wyd.BaseURLProd),
		wyd.WithSource("YOURSRC"), // 请求方渠道名称，拼音首字母大写
	)
	if err != nil {
		log.Fatal(err)
	}

	var resp map[string]any
	if err := client.Do(context.Background(),
		"/oms/openapi/common/v1/getAllWarehouseByCustomer",
		map[string]any{},
		&resp,
	); err != nil {
		log.Fatal(err)
	}
	log.Println(resp)
}
```

`Client` 可并发使用，建议全局复用一个实例。

## NewClient 与选项

```go
func NewClient(appID, appSecret string, opts ...Option) (*Client, error)
```

`appID`、`appSecret` 在 OMS 客户端右上角个人中心生成。`appSecret` 为 Base64，解码后作为 AES-128 密钥。任一为空时返回 `ErrMissingCredential`。

| 选项 | 说明 | 默认值 |
| --- | --- | --- |
| `WithSource(source)` | 请求方渠道名称（拼音首字母大写） | 无；调用前必须设置 |
| `WithBaseURL(url)` | 网关地址 | `BaseURLProd` |
| `WithHTTPClient(hc)` | 替换底层 `*http.Client` | 超时 30s |
| `WithTimeout(d)` | 请求超时，复制当前 `http.Client` 后修改 | 30s |
| `WithUserAgent(ua)` | User-Agent | `wyd-sdk-golang` |

选项按顺序生效。`WithHTTPClient` 和 `WithTimeout` 同时使用时，把 `WithTimeout` 放在后面。

### 环境域名

| 常量 | 地址 |
| --- | --- |
| `BaseURLProd` | `https://oms-openapi.wydgroup.com` |
| `BaseURLTest` | `https://oms-openapi-test.wydgroup.com` |

## 请求约定

默认所有请求 `Content-Type: application/json`。SDK 自动填充公共参数：

| 字段 | 说明 |
| --- | --- |
| `appId` | 应用编号 |
| `uniqueNo` | 每次请求生成的 UUID |
| `timezoneOffset` | 固定为 `8`（北京时间） |
| `timestamp` | 毫秒时间戳 |
| `source` | `WithSource` 配置的渠道名 |
| `body` | 业务 JSON 经 AES 加密后的 Base64 字符串 |

加解密算法：`Base64Decode(appSecret)` → AES-128-ECB + PKCS7 → Base64。与官方 Java / PHP / JS 示例一致。

同步接口成功时 `code` 为 `"200"`，`data` 为加密 JSON；SDK 会解密后再反序列化到 `Do` 的 `resp`。

本 SDK **不发送** 回调场景使用的 RSA `sign`。

## Do / DoRaw

```go
func (c *Client) Do(ctx context.Context, path string, req, resp any) error
func (c *Client) DoRaw(ctx context.Context, path string, body []byte) ([]byte, error)
```

- `path`：文档中的调用路径，如 `/oms/openapi/stock/v1/warehouseInventory/query`
- `req`：`nil` / `[]byte` / `string` / `json.RawMessage` 或任意可 `json.Marshal` 的值
- `DoRaw` 返回解密后的业务 `data` 字节；无 `data` 时返回 `nil`

未配置 `source` 时返回 `ErrMissingSource`。

## 错误类型

| 错误 | 含义 |
| --- | --- |
| `ErrMissingCredential` | `appId` 或 `appSecret` 为空 |
| `ErrMissingSource` | 未配置 `source` |
| `ErrInvalidSecret` | `appSecret` 无法解码为 16 字节 AES 密钥 |
| `*APIError` | HTTP 非 2xx |
| `*BizError` | 业务 `code != "200"` |

## 常用查询路径示例

| 说明 | path |
| --- | --- |
| 客户所有仓库 | `/oms/openapi/common/v1/getAllWarehouseByCustomer` |
| 客户库存列表 | `/oms/openapi/stock/v1/warehouseInventory/query` |
| 入库订单列表 | `/oms/openapi/inbound/v1/inbound/queryPage` |
| 入库订单详情 | `/oms/openapi/inbound/v1/inbound/query` |

## License

Apache License 2.0
