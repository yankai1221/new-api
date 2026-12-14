package ratio_setting

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// 分档价格：在“模型固定价格”里给“模型名-档位”单独填价格，
// 例如 nano-banana-3-2K（每张）、grok-imagine-video-1.5-720p（每秒），
// 该模型的请求就按档位收费。没有填任何档位价格的模型，计费方式不变。
// 模型本身（不带档位后缀）也必须有价格，建议填最低档的价格。

// ImageTiers 图片档位，按 size 的长边归档。
var ImageTiers = []string{"1K", "2K", "4K", "8K"}

// VideoTiers 视频档位，取自请求里的 resolution / video_resolution。
var VideoTiers = []string{"360p", "480p", "540p", "720p", "768p", "1080p", "1440p", "2k", "4k"}

// TierPriceKey 返回某个档位在价格表里的名字。
func TierPriceKey(model, tier string) string {
	return model + "-" + tier
}

// ConfiguredTiers 返回该模型已填价格的档位（按 tiers 的顺序）。
func ConfiguredTiers(model string, tiers []string) []string {
	var out []string
	for _, t := range tiers {
		if _, ok := modelPriceMap.Get(TierPriceKey(model, t)); ok {
			out = append(out, t)
		}
	}
	return out
}

// ImageSizeTier 把图片请求的 size 归到 1K/2K/4K/8K。
// 空或 auto 视为 1K；也接受直接写 1K/2K/4K/8K。
func ImageSizeTier(size string) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(size))
	switch s {
	case "", "auto":
		return "1K", true
	case "1k", "2k", "4k", "8k":
		return strings.ToUpper(s), true
	}
	parts := strings.Split(s, "x")
	if len(parts) != 2 {
		return "", false
	}
	w, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
	h, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err1 != nil || err2 != nil || w <= 0 || h <= 0 {
		return "", false
	}
	long := w
	if h > long {
		long = h
	}
	switch {
	case long <= 1600:
		return "1K", true
	case long <= 3200:
		return "2K", true
	case long <= 6400:
		return "4K", true
	default:
		return "8K", true
	}
}

// NormalizeVideoTier 统一视频分辨率写法：720P → 720p，4K → 4k。
func NormalizeVideoTier(resolution string) string {
	return strings.ToLower(strings.TrimSpace(resolution))
}

// ResolveImageTierPrice 返回图片请求按档位的单价。
// configured=false 表示该模型没配档位价格，调用方按原逻辑计费。
func ResolveImageTierPrice(model, size string) (price float64, tier string, configured bool, err error) {
	available := ConfiguredTiers(model, ImageTiers)
	if len(available) == 0 {
		return 0, "", false, nil
	}
	tier, ok := ImageSizeTier(size)
	if !ok {
		return 0, "", true, fmt.Errorf("无法识别的图片尺寸 size=%q，请使用 宽x高（如 1024x1024）或 1K/2K/4K/8K", size)
	}
	price, ok = modelPriceMap.Get(TierPriceKey(model, tier))
	if !ok {
		return 0, tier, true, fmt.Errorf("模型 %s 不支持 %s 档位（size=%s），可选档位：%s", model, tier, size, strings.Join(available, "、"))
	}
	return price, tier, true, nil
}

// ResolveVideoTierRatio 返回视频请求的分档倍率 = 档位每秒价 / 模型基础价。
// configured=false 表示该模型没配档位价格，调用方按原逻辑计费。
func ResolveVideoTierRatio(model, resolution string, seconds int) (ratio float64, tier string, configured bool, err error) {
	available := ConfiguredTiers(model, VideoTiers)
	if len(available) == 0 {
		return 0, "", false, nil
	}
	if seconds <= 0 {
		return 0, "", true, fmt.Errorf("模型 %s 按秒计费，请传时长 duration_seconds（或 seconds、duration）", model)
	}
	tier = NormalizeVideoTier(resolution)
	if tier == "" {
		return 0, "", true, fmt.Errorf("模型 %s 按分辨率计费，请传 resolution（或 video_resolution），可选：%s", model, strings.Join(available, "、"))
	}
	price, ok := modelPriceMap.Get(TierPriceKey(model, tier))
	if !ok {
		return 0, tier, true, fmt.Errorf("模型 %s 不支持分辨率 %s，可选：%s", model, resolution, strings.Join(available, "、"))
	}
	base, ok := GetModelPrice(model, false)
	if !ok || base <= 0 {
		return 0, tier, true, fmt.Errorf("模型 %s 本身未设置价格，请管理员在模型价格里给它填一个大于 0 的价格（建议填最低档）", model)
	}
	// 四舍五入去掉浮点误差（如 0.3/0.1=2.9999999…），避免后面取整少扣 1 点额度
	return math.Round(price/base*1e9) / 1e9, tier, true, nil
}
