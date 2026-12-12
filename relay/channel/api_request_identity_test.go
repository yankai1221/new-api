package channel

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func newIdentityTestContext(t *testing.T) *gin.Context {
	t.Helper()
	gin.SetMode(gin.TestMode)
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/videos", nil)
	return ctx
}

func TestProcessHeaderOverride_IdentityPlaceholders(t *testing.T) {
	t.Parallel()
	ctx := newIdentityTestContext(t)

	info := &relaycommon.RelayInfo{
		UserId:     5419,
		TokenId:    77,
		UsingGroup: "GPT codex",
		ChannelMeta: &relaycommon.ChannelMeta{
			ApiKey: "sk-channel",
			HeadersOverride: map[string]any{
				"X-ZM-User-Id":  "{user_id}",
				"X-ZM-Token-Id": "{token_id}",
				"X-ZM-Group":    "{group}",
				"X-ZM-Combined": "u={user_id};t={token_id};k={api_key}",
			},
		},
	}

	headers, err := processHeaderOverride(info, ctx)
	require.NoError(t, err)
	require.Equal(t, "5419", headers["x-zm-user-id"])
	require.Equal(t, "77", headers["x-zm-token-id"])
	require.Equal(t, "GPT codex", headers["x-zm-group"])
	require.Equal(t, "u=5419;t=77;k=sk-channel", headers["x-zm-combined"])
}

// 客户端通过 {client_header:...} 取回的内容不能被当作模板再替换，
// 否则客户端发 "{user_id}" 之类的值就能拿到别的含义。
func TestProcessHeaderOverride_IdentityPlaceholdersNotAppliedToClientHeader(t *testing.T) {
	t.Parallel()
	ctx := newIdentityTestContext(t)
	ctx.Request.Header.Set("X-Client-Value", "{user_id}")

	info := &relaycommon.RelayInfo{
		UserId: 5419,
		ChannelMeta: &relaycommon.ChannelMeta{
			HeadersOverride: map[string]any{
				"X-Echo": "{client_header:X-Client-Value}",
			},
		},
	}

	headers, err := processHeaderOverride(info, ctx)
	require.NoError(t, err)
	require.Equal(t, "{user_id}", headers["x-echo"])
}

// 没有配置 Header Override 的渠道：结果为空，现有渠道行为不变。
func TestProcessHeaderOverride_NoOverrideIsEmpty(t *testing.T) {
	t.Parallel()
	ctx := newIdentityTestContext(t)
	ctx.Request.Header.Set("X-ZM-User-Id", "1")

	info := &relaycommon.RelayInfo{
		UserId:      5419,
		ChannelMeta: &relaycommon.ChannelMeta{},
	}

	headers, err := processHeaderOverride(info, ctx)
	require.NoError(t, err)
	require.Empty(t, headers)
}

// fakeTaskAdaptor 只实现 DoTaskApiRequest 用到的方法。
type fakeTaskAdaptor struct {
	TaskAdaptor
	url string
}

func (a *fakeTaskAdaptor) BuildRequestURL(info *relaycommon.RelayInfo) (string, error) {
	return a.url, nil
}

func (a *fakeTaskAdaptor) BuildRequestHeader(c *gin.Context, req *http.Request, info *relaycommon.RelayInfo) error {
	req.Header.Set("Authorization", "Bearer sk-channel")
	req.Header.Set("Content-Type", "application/json")
	return nil
}

func runTaskRequest(t *testing.T, headersOverride map[string]any, clientHeaders map[string]string) http.Header {
	t.Helper()
	if service.GetHttpClient() == nil {
		service.InitHttpClient()
	}
	var got http.Header
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Clone()
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	ctx := newIdentityTestContext(t)
	for k, v := range clientHeaders {
		ctx.Request.Header.Set(k, v)
	}
	info := &relaycommon.RelayInfo{
		UserId:      5419,
		TokenId:     77,
		UsingGroup:  "商家进阶",
		ChannelMeta: &relaycommon.ChannelMeta{HeadersOverride: headersOverride},
	}

	resp, err := DoTaskApiRequest(&fakeTaskAdaptor{url: upstream.URL + "/v1/videos"}, ctx, info, bytes.NewReader([]byte(`{}`)))
	require.NoError(t, err)
	_ = resp.Body.Close()
	return got
}

func TestDoTaskApiRequest_AppliesIdentityHeaderOverride(t *testing.T) {
	got := runTaskRequest(t,
		map[string]any{"X-ZM-User-Id": "{user_id}", "X-ZM-Token-Id": "{token_id}"},
		map[string]string{"X-ZM-User-Id": "999"}, // 客户端伪造的值不能透传
	)
	require.Equal(t, "5419", got.Get("X-ZM-User-Id"))
	require.Equal(t, "77", got.Get("X-ZM-Token-Id"))
	require.Equal(t, "Bearer sk-channel", got.Get("Authorization"))
}

func TestDoTaskApiRequest_NoOverrideKeepsAdaptorHeadersOnly(t *testing.T) {
	got := runTaskRequest(t, nil, map[string]string{"X-ZM-User-Id": "999", "X-Other": "x"})
	require.Empty(t, got.Get("X-ZM-User-Id"))
	require.Empty(t, got.Get("X-Other"))
	require.Equal(t, "Bearer sk-channel", got.Get("Authorization"))
}
