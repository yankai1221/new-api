package agent_setting

import "testing"

func TestParseTiers(t *testing.T) {
	ok := `[{"min_amount":2000,"discount":0.8},{"min_amount":500,"discount":0.9},{"min_amount":10000,"discount":0.6}]`
	list, err := ParseTiers(ok)
	if err != nil || len(list) != 3 || list[0].MinAmount != 500 || list[2].Discount != 0.6 {
		t.Fatalf("ParseTiers ok: %v %v", list, err)
	}
	bad := []string{
		`[]`,
		`not json`,
		`[{"min_amount":500,"discount":0.5}]`, // 低于 6 折
		`[{"min_amount":500,"discount":1.2}]`, // 高于 1
		`[{"min_amount":0,"discount":0.9}]`,   // 金额为 0
		`[{"min_amount":500,"discount":0.9},{"min_amount":500,"discount":0.8}]`,  // 金额重复
		`[{"min_amount":500,"discount":0.8},{"min_amount":2000,"discount":0.9}]`, // 买多反而贵
	}
	for _, s := range bad {
		if _, err := ParseTiers(s); err == nil {
			t.Errorf("ParseTiers(%s) 应失败", s)
		}
	}
}

func TestResolveDiscountAndQuota(t *testing.T) {
	if err := Apply(OptionPurchaseTiers, `[{"min_amount":500,"discount":0.9},{"min_amount":2000,"discount":0.8},{"min_amount":10000,"discount":0.6}]`); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		amount float64
		want   float64
		ok     bool
	}{{499.99, 0, false}, {500, 0.9, true}, {1999, 0.9, true}, {2000, 0.8, true}, {50000, 0.6, true}}
	for _, c := range cases {
		d, ok := ResolveDiscount(c.amount)
		if ok != c.ok || d != c.want {
			t.Errorf("ResolveDiscount(%v)=%v,%v want %v,%v", c.amount, d, ok, c.want, c.ok)
		}
	}
	// 2000 元 8 折，价格 1 元/单位，每单位 500000 额度 → 2500 单位
	q, err := QuotaForPurchase(2000, 0.8, 1, 500000)
	if err != nil || q != 2500*500000 {
		t.Fatalf("QuotaForPurchase=%v %v", q, err)
	}
	if q, _ := QuotaForPurchase(500, 0.9, 1, 500000); q != 277780000 {
		t.Fatalf("500 元 9 折应到账 555.56 单位（277780000），实际 %d", q)
	}
	if _, err := QuotaForPurchase(2000, 0.5, 1, 500000); err == nil {
		t.Fatal("低于 6 折应失败")
	}
	// 非法值不改变当前设置
	if err := Apply(OptionPurchaseTiers, `[{"min_amount":1,"discount":0.1}]`); err == nil {
		t.Fatal("非法档位应失败")
	}
	if MinPurchaseAmount() != 500 {
		t.Fatal("非法档位不应覆盖原设置")
	}
}

func TestValidateContactQrcode(t *testing.T) {
	ok := []string{"", "  ", "https://res.cloudinary.com/x/qr.png", "http://a.com/q.jpg", "/qr.png", "data:image/png;base64,iVBORw0KGgo="}
	for _, s := range ok {
		if err := ValidateContactQrcode(s); err != nil {
			t.Errorf("%q 应通过: %v", s, err)
		}
	}
	bad := []string{"javascript:alert(1)", "//evil.com/q.png", "data:image/png;base64,xx", "qr.png", "https://a.com/q.png\" onerror=\"x", "https://a.com/<q>.png", "data:image/svg+xml;base64,PHN2Zz4=", "data:image/png;base64,@@@"}
	for _, s := range bad {
		if err := ValidateContactQrcode(s); err == nil {
			t.Errorf("%q 应被拒绝", s)
		}
	}
	if err := Apply(OptionContactQrcode, " https://a.com/q.png "); err != nil || ContactQrcode() != "https://a.com/q.png" {
		t.Fatalf("Apply 失败: %v %q", err, ContactQrcode())
	}
	if err := Apply(OptionContactQrcode, "javascript:x"); err == nil || ContactQrcode() != "https://a.com/q.png" {
		t.Fatal("非法地址不应覆盖原值")
	}
	_ = Apply(OptionContactQrcode, "")
}
