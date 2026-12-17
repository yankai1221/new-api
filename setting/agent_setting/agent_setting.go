// Package agent_setting 代理（白标加盟）相关的系统设置：建站服务费、缴费说明、进货折扣档位。
package agent_setting

import (
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/QuantumNous/new-api/common"
)

// MinDiscount 进货折扣下限（6 折）。档位里填更低的折扣会保存失败。
const MinDiscount = 0.6

// PurchaseTier 进货折扣档位：单笔进货金额 >= MinAmount 时享受 Discount 折扣（0.8 表示 8 折）。
type PurchaseTier struct {
	MinAmount float64 `json:"min_amount"`
	Discount  float64 `json:"discount"`
}

var (
	mu sync.RWMutex

	// feeAmount 建站服务费（元），仅用于展示和开通时默认填写的金额
	feeAmount = 1098.0
	// paymentNotice 缴费说明，展示在“成为代理”和“进货”页面
	paymentNotice = "请联系客服缴费，确认收款后由管理员开通。"
	// contactQrcode 客服微信二维码图片地址，为空时不显示“联系客服”按钮
	contactQrcode = ""
	// contactTip 二维码下方的提示文字
	contactTip = "扫码添加客服微信，备注“代理”"
	// tiers 按 MinAmount 升序
	tiers = []PurchaseTier{
		{MinAmount: 500, Discount: 0.9},
		{MinAmount: 2000, Discount: 0.8},
		{MinAmount: 5000, Discount: 0.7},
		{MinAmount: 10000, Discount: 0.6},
	}
)

// 选项键名
const (
	OptionFeeAmount      = "AgentFeeAmount"
	OptionPaymentNotice  = "AgentPaymentNotice"
	OptionPurchaseTiers  = "AgentPurchaseTiers"
	OptionContactQrcode  = "AgentContactQrcode"
	OptionContactTip     = "AgentContactTip"
	maxPaymentNoticeSize = 2000
	maxContactQrcodeSize = 2000
	// 后台直接上传的二维码以 data:image/...;base64 存储，限制约 400KB
	maxContactQrcodeDataSize = 400 * 1024
	maxContactTipSize        = 200
)

func FeeAmount() float64 {
	mu.RLock()
	defer mu.RUnlock()
	return feeAmount
}

func PaymentNotice() string {
	mu.RLock()
	defer mu.RUnlock()
	return paymentNotice
}

func ContactQrcode() string {
	mu.RLock()
	defer mu.RUnlock()
	return contactQrcode
}

func ContactTip() string {
	mu.RLock()
	defer mu.RUnlock()
	return contactTip
}

// Tiers 返回档位副本（升序）
func Tiers() []PurchaseTier {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]PurchaseTier, len(tiers))
	copy(out, tiers)
	return out
}

// FeeAmountString / TiersJSON 供选项表初始化使用
func FeeAmountString() string {
	return strconv.FormatFloat(FeeAmount(), 'f', -1, 64)
}

func TiersJSON() string {
	b, _ := common.Marshal(Tiers())
	return string(b)
}

// ParseFeeAmount 校验建站服务费
func ParseFeeAmount(s string) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0, errors.New("建站服务费必须是不小于 0 的数字")
	}
	return v, nil
}

// ParseTiers 校验并解析档位 JSON：至少一档；金额 > 0 且不重复；折扣在 [0.6, 1]；
// 金额越高折扣不能越高（不能出现“买得多反而更贵”）。返回按金额升序的档位。
func ParseTiers(s string) ([]PurchaseTier, error) {
	var list []PurchaseTier
	if err := common.UnmarshalJsonStr(strings.TrimSpace(s), &list); err != nil {
		return nil, errors.New("进货档位格式错误：" + err.Error())
	}
	if len(list) == 0 {
		return nil, errors.New("进货档位至少需要一档")
	}
	if len(list) > 20 {
		return nil, errors.New("进货档位最多 20 档")
	}
	for i, t := range list {
		if math.IsNaN(t.MinAmount) || math.IsInf(t.MinAmount, 0) || t.MinAmount <= 0 {
			return nil, fmt.Errorf("第 %d 档的进货金额必须大于 0", i+1)
		}
		if math.IsNaN(t.Discount) || t.Discount < MinDiscount-1e-9 || t.Discount > 1 {
			return nil, fmt.Errorf("第 %d 档的折扣必须在 %.1f 到 1 之间（%.1f 表示 %g 折）", i+1, MinDiscount, MinDiscount, MinDiscount*10)
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].MinAmount < list[j].MinAmount })
	for i := 1; i < len(list); i++ {
		if list[i].MinAmount == list[i-1].MinAmount {
			return nil, fmt.Errorf("进货金额 %g 重复", list[i].MinAmount)
		}
		if list[i].Discount > list[i-1].Discount {
			return nil, fmt.Errorf("进货金额越高折扣应越低：%g 元的折扣 %g 高于 %g 元的折扣 %g",
				list[i].MinAmount, list[i].Discount, list[i-1].MinAmount, list[i-1].Discount)
		}
	}
	return list, nil
}

// ValidatePaymentNotice 校验缴费说明长度
func ValidatePaymentNotice(s string) error {
	if len([]rune(s)) > maxPaymentNoticeSize {
		return fmt.Errorf("缴费说明不能超过 %d 字", maxPaymentNoticeSize)
	}
	return nil
}

// ValidateContactQrcode 二维码：可为空；可以是后台上传的 png/jpeg/gif/webp 图片（data URL），
// 或 http(s) 图片地址，或站内以 / 开头的路径
func ValidateContactQrcode(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	if strings.HasPrefix(s, "data:") {
		if len(s) > maxContactQrcodeDataSize {
			return errors.New("二维码图片太大，请压缩到 300KB 以内")
		}
		for _, prefix := range []string{"data:image/png;base64,", "data:image/jpeg;base64,", "data:image/jpg;base64,", "data:image/gif;base64,", "data:image/webp;base64,"} {
			if strings.HasPrefix(s, prefix) {
				if _, err := base64.StdEncoding.DecodeString(s[len(prefix):]); err != nil {
					return errors.New("二维码图片数据损坏，请重新上传")
				}
				return nil
			}
		}
		return errors.New("二维码图片只支持 png、jpg、gif、webp 格式")
	}
	if len(s) > maxContactQrcodeSize {
		return fmt.Errorf("二维码图片地址不能超过 %d 个字符", maxContactQrcodeSize)
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "http://") ||
		(strings.HasPrefix(s, "/") && !strings.HasPrefix(s, "//")) {
		if strings.ContainsAny(s, " \"'<>") {
			return errors.New("二维码图片地址不能包含空格、引号或尖括号")
		}
		return nil
	}
	return errors.New("二维码图片地址必须以 https:// 或 http:// 开头")
}

// ValidateContactTip 校验二维码提示文字长度
func ValidateContactTip(s string) error {
	if len([]rune(s)) > maxContactTipSize {
		return fmt.Errorf("二维码提示文字不能超过 %d 字", maxContactTipSize)
	}
	return nil
}

// Apply 由选项表加载/更新时调用。校验失败返回错误且不修改当前值。
func Apply(key, value string) error {
	switch key {
	case OptionFeeAmount:
		v, err := ParseFeeAmount(value)
		if err != nil {
			return err
		}
		mu.Lock()
		feeAmount = v
		mu.Unlock()
	case OptionPaymentNotice:
		if err := ValidatePaymentNotice(value); err != nil {
			return err
		}
		mu.Lock()
		paymentNotice = value
		mu.Unlock()
	case OptionPurchaseTiers:
		list, err := ParseTiers(value)
		if err != nil {
			return err
		}
		mu.Lock()
		tiers = list
		mu.Unlock()
	case OptionContactQrcode:
		if err := ValidateContactQrcode(value); err != nil {
			return err
		}
		mu.Lock()
		contactQrcode = strings.TrimSpace(value)
		mu.Unlock()
	case OptionContactTip:
		if err := ValidateContactTip(value); err != nil {
			return err
		}
		mu.Lock()
		contactTip = value
		mu.Unlock()
	}
	return nil
}

// Validate 只校验不修改，供保存设置前调用
func Validate(key, value string) error {
	switch key {
	case OptionFeeAmount:
		_, err := ParseFeeAmount(value)
		return err
	case OptionPaymentNotice:
		return ValidatePaymentNotice(value)
	case OptionPurchaseTiers:
		_, err := ParseTiers(value)
		return err
	case OptionContactQrcode:
		return ValidateContactQrcode(value)
	case OptionContactTip:
		return ValidateContactTip(value)
	}
	return nil
}

// MinPurchaseAmount 最低进货金额 = 最低一档的金额
func MinPurchaseAmount() float64 {
	t := Tiers()
	if len(t) == 0 {
		return 0
	}
	return t[0].MinAmount
}

// ResolveDiscount 按单笔进货金额匹配档位，返回折扣；低于最低档返回 ok=false。
func ResolveDiscount(amount float64) (discount float64, ok bool) {
	t := Tiers()
	discount = 0
	for _, tier := range t {
		if amount+1e-9 >= tier.MinAmount {
			discount = tier.Discount
			ok = true
		}
	}
	return discount, ok
}

// ValidateDiscount 校验管理员手动指定的折扣
func ValidateDiscount(d float64) error {
	if math.IsNaN(d) || d < MinDiscount-1e-9 || d > 1 {
		return fmt.Errorf("折扣必须在 %.1f 到 1 之间", MinDiscount)
	}
	return nil
}

// QuotaForPurchase 计算进货到账额度：金额 ÷ 充值价格(元/每单位) ÷ 折扣 × 每单位额度。
// price 为系统“充值价格”（Price），quotaPerUnit 为 QuotaPerUnit。
// 到账金额先四舍五入到 0.01 个单位（如 500 元 9 折 = 555.56 美元），
// 避免出现 555.5555… 这种界面显示不全、扣减时“差一点不够”的零头。
func QuotaForPurchase(amount, discount, price, quotaPerUnit float64) (int64, error) {
	if amount <= 0 {
		return 0, errors.New("进货金额必须大于 0")
	}
	if err := ValidateDiscount(discount); err != nil {
		return 0, err
	}
	if price <= 0 || quotaPerUnit <= 0 {
		return 0, errors.New("系统充值价格或单位额度未配置")
	}
	units := math.Round(amount/price/discount*100) / 100
	q := math.Round(units * quotaPerUnit)
	if q <= 0 || q > float64(math.MaxInt32)*1000 {
		return 0, errors.New("进货金额超出范围")
	}
	return int64(q), nil
}
