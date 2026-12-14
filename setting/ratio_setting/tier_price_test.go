package ratio_setting

import "testing"

func TestImageSizeTier(t *testing.T) {
	cases := map[string]string{
		"": "1K", "auto": "1K", "1024x1024": "1K", "1376x768": "1K", "1536x1024": "1K",
		"2048x2048": "2K", "2752x1536": "2K", "1536x2752": "2K",
		"4096x4096": "4K", "5504x3072": "4K",
		"8192x8192": "8K", "10880x6120": "8K", "2k": "2K", "4K": "4K",
	}
	for in, want := range cases {
		got, ok := ImageSizeTier(in)
		if !ok || got != want {
			t.Errorf("%q => %q %v, want %q", in, got, ok, want)
		}
	}
	for _, bad := range []string{"big", "1024", "axb", "0x100"} {
		if _, ok := ImageSizeTier(bad); ok {
			t.Errorf("%q should be invalid", bad)
		}
	}
}

func TestResolveTierPrices(t *testing.T) {
	if err := UpdateModelPriceByJSONString(`{"nb3":0.2,"nb3-1K":0.2,"nb3-2K":0.3,"nb3-8K":1.2,"flat":0.5,"vid":0.1,"vid-480p":0.1,"vid-1080p":0.3,"vid0":0,"vid0-720p":1}`); err != nil {
		t.Fatal(err)
	}
	if p, tier, ok, err := ResolveImageTierPrice("nb3", "2752x1536"); err != nil || !ok || p != 0.3 || tier != "2K" {
		t.Errorf("nb3 2K: %v %v %v %v", p, tier, ok, err)
	}
	if _, _, ok, err := ResolveImageTierPrice("nb3", "4096x4096"); err == nil || !ok {
		t.Errorf("nb3 4K should be rejected: %v %v", ok, err)
	}
	if _, _, ok, err := ResolveImageTierPrice("flat", "8192x8192"); ok || err != nil {
		t.Errorf("flat model must be untouched: %v %v", ok, err)
	}
	if r, tier, ok, err := ResolveVideoTierRatio("vid", "1080P", 5); err != nil || !ok || tier != "1080p" || r < 2.99 || r > 3.01 {
		t.Errorf("vid 1080p: %v %v %v %v", r, tier, ok, err)
	}
	for _, c := range []struct {
		res string
		sec int
	}{{"", 5}, {"720p", 5}, {"480p", 0}} {
		if _, _, ok, err := ResolveVideoTierRatio("vid", c.res, c.sec); err == nil || !ok {
			t.Errorf("vid %v should be rejected", c)
		}
	}
	if _, _, ok, err := ResolveVideoTierRatio("vid0", "720p", 5); err == nil || !ok {
		t.Errorf("zero base price should be rejected: %v", err)
	}
	if _, _, ok, err := ResolveVideoTierRatio("flat", "", 0); ok || err != nil {
		t.Errorf("flat video untouched: %v %v", ok, err)
	}
}
