package model

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
)

func testChannel(id int, priority int64, weight uint) *Channel {
	return &Channel{Id: id, Priority: &priority, Weight: &weight, Status: common.ChannelStatusEnabled}
}

// 模拟线上：54 优先级 3，45 优先级 2，同在 "GPT codex" 分组。
func setupExcludingMemoryCache(t *testing.T) {
	t.Helper()
	oldEnabled := common.MemoryCacheEnabled
	channelSyncLock.Lock()
	oldG2M, oldIDM := group2model2channels, channelsIDM
	group2model2channels = map[string]map[string][]int{
		"GPT codex": {"gpt-6.3-astra": {45, 54}},
	}
	channelsIDM = map[int]*Channel{54: testChannel(54, 3, 3), 45: testChannel(45, 2, 2)}
	channelSyncLock.Unlock()
	common.MemoryCacheEnabled = true
	t.Cleanup(func() {
		channelSyncLock.Lock()
		group2model2channels, channelsIDM = oldG2M, oldIDM
		channelSyncLock.Unlock()
		common.MemoryCacheEnabled = oldEnabled
	})
}

func TestGetRandomSatisfiedChannelExcludingMemory(t *testing.T) {
	setupExcludingMemoryCache(t)

	cases := []struct {
		name     string
		excluded map[int]bool
		want     int
	}{
		{"亲和到 45 且 45 失败，回到最高优先级 54", map[int]bool{45: true}, 54},
		{"亲和到 54 且 54 失败，降到 45", map[int]bool{54: true}, 45},
		{"没有排除时选最高优先级", map[int]bool{}, 54},
		{"都失败过返回空", map[int]bool{45: true, 54: true}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for i := 0; i < 20; i++ {
				ch, err := GetRandomSatisfiedChannelExcluding("GPT codex", "gpt-6.3-astra", tc.excluded)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				got := 0
				if ch != nil {
					got = ch.Id
				}
				if got != tc.want {
					t.Fatalf("got channel %d, want %d", got, tc.want)
				}
			}
		})
	}

	// 原来的按序号选优先级逻辑不变：retry=1 仍是第二档。
	ch, err := GetRandomSatisfiedChannel("GPT codex", "gpt-6.3-astra", 1)
	if err != nil || ch == nil || ch.Id != 45 {
		t.Fatalf("GetRandomSatisfiedChannel retry=1 = %v, %v; want 45", ch, err)
	}
}

func TestGetRandomSatisfiedChannelExcludingDB(t *testing.T) {
	oldEnabled := common.MemoryCacheEnabled
	common.MemoryCacheEnabled = false
	initCol()
	if err := DB.AutoMigrate(&Ability{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	t.Cleanup(func() {
		common.MemoryCacheEnabled = oldEnabled
		DB.Exec("DELETE FROM abilities")
		DB.Exec("DELETE FROM channels")
	})

	for _, ch := range []*Channel{testChannel(54, 3, 3), testChannel(45, 2, 2), testChannel(46, 2, 0)} {
		ch.Name = "c"
		ch.Group = "GPT codex"
		ch.Models = "gpt-6.3-astra"
		if err := DB.Create(ch).Error; err != nil {
			t.Fatalf("create channel: %v", err)
		}
		if err := ch.AddAbilities(nil); err != nil {
			t.Fatalf("add abilities: %v", err)
		}
	}

	pick := func(excluded map[int]bool) int {
		ch, err := GetRandomSatisfiedChannelExcluding("GPT codex", "gpt-6.3-astra", excluded)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ch == nil {
			return 0
		}
		return ch.Id
	}

	for i := 0; i < 20; i++ {
		if got := pick(map[int]bool{45: true}); got != 54 {
			t.Fatalf("excluded 45: got %d, want 54", got)
		}
		if got := pick(map[int]bool{54: true}); got != 45 && got != 46 {
			t.Fatalf("excluded 54: got %d, want 45 or 46", got)
		}
		if got := pick(map[int]bool{54: true, 45: true}); got != 46 {
			t.Fatalf("excluded 54,45: got %d, want 46", got)
		}
	}
	if got := pick(map[int]bool{54: true, 45: true, 46: true}); got != 0 {
		t.Fatalf("all excluded: got %d, want 0", got)
	}
}
