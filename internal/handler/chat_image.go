// 通过 OneBot 获取 OpenQQ 已接收的图片并检查实际格式
package handler

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"

	"github.com/helantianshen/openqq-zerobot/internal/letta"

	zero "github.com/wdvxdr1123/ZeroBot"
)

// OpenQQ 的 get_image 只为不超过 16 MiB 的本地图片提供 Base64
const maxImageBytes = 16 << 20

// groupImage 使用事件提供的图片标识向 OpenQQ 读取图片正文
func groupImage(ctx *zero.Ctx, file string) (letta.Image, error) {
	if file == "" {
		return letta.Image{}, errors.New("OpenQQ 未提供图片标识")
	}
	response := ctx.CallAction("get_image", zero.Params{"file": file})
	if response.Status != "ok" {
		return letta.Image{}, fmt.Errorf("OpenQQ get_image 失败，retcode=%d", response.RetCode)
	}
	return decodeGroupImage(response.Data.Get("base64").String())
}

func decodeGroupImage(encoded string) (letta.Image, error) {
	if encoded == "" {
		return letta.Image{}, errors.New("OpenQQ 未返回图片正文")
	}
	if len(encoded) > base64.StdEncoding.EncodedLen(maxImageBytes) {
		return letta.Image{}, errors.New("图片超过大小限制")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return letta.Image{}, fmt.Errorf("解码 OpenQQ 图片：%w", err)
	}
	if len(data) > maxImageBytes {
		return letta.Image{}, errors.New("图片超过大小限制")
	}

	mediaType := http.DetectContentType(data)
	switch mediaType {
	case "image/png", "image/jpeg", "image/webp":
		return letta.Image{MediaType: mediaType, Data: data}, nil
	default:
		return letta.Image{}, fmt.Errorf("不支持的图片类型 %s", mediaType)
	}
}
