package sources

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Device is private native state. Neither the service admission code nor the
// per-account bearer token is included in the WebView boot or replies.
type Device struct {
	URL     string `json:"url"`
	Code    string `json:"code"`
	Session string `json:"session,omitempty"`
}

var opaque = regexp.MustCompile(`^[A-Za-z0-9_-]{32,128}$`)
var admission = regexp.MustCompile(`^[A-Za-z0-9_-]{24,128}$`)

func ValidateDeviceURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if len(raw) > 250 {
		return "", errors.New("服务地址太长")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Opaque != "" || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") || u.RawPath != "" {
		return "", errors.New("请输入只含 HTTPS 域名的间奏服务地址")
	}
	host := strings.ToLower(u.Hostname())
	if ip := net.ParseIP(host); ip == nil && (!strings.Contains(host, ".") || strings.HasSuffix(host, ".")) {
		return "", errors.New("间奏服务地址应使用可信域名")
	}
	return "https://" + u.Host, nil
}

func (d Device) Valid() bool {
	u, err := ValidateDeviceURL(d.URL)
	return err == nil && u == d.URL && admission.MatchString(d.Code) && (d.Session == "" || opaque.MatchString(d.Session))
}

func LoadDevice(file string) Device {
	var d Device
	f, err := os.Open(file)
	if err != nil {
		return d
	}
	defer f.Close()
	if err = json.NewDecoder(io.LimitReader(f, 2048)).Decode(&d); err != nil || !d.Valid() {
		return Device{}
	}
	return d
}
func SaveDevice(file string, d Device) error {
	if file == "" {
		return errors.New("本设备无法保存连接设置")
	}
	dir := filepath.Dir(file)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if d.URL == "" {
		err := os.Remove(file)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if !d.Valid() {
		return errors.New("服务地址或接入码无效")
	}
	f, err := os.CreateTemp(dir, ".connection-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = json.NewEncoder(f).Encode(d); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), file)
}

func (d Device) Call(ctx context.Context, m Call) (Reply, error) {
	var out Reply
	if !d.Valid() {
		return out, errors.New("请先在设置中配置可信的间奏服务")
	}
	b, err := json.Marshal(m)
	if err != nil {
		return out, errors.New("请求格式无效")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.URL+"/v1/connect", bytes.NewReader(b))
	if err != nil {
		return out, errors.New("服务地址无效")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Interlude-Access", d.Code)
	if d.Session != "" {
		req.Header.Set("Authorization", "Bearer "+d.Session)
	}
	c := &http.Client{Timeout: 13 * time.Second, CheckRedirect: noRedirect}
	res, err := c.Do(req)
	if err != nil {
		return out, errors.New("暂时连不上间奏服务，请检查网络与地址")
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusUnauthorized {
		return out, errors.New("服务接入码已失效或不正确")
	}
	if res.StatusCode == http.StatusTooManyRequests {
		return out, errors.New("操作过于频繁，请稍后重试")
	}
	if res.StatusCode != http.StatusOK {
		return out, errors.New("间奏服务暂不可用，请稍后重试")
	}
	if err = json.NewDecoder(io.LimitReader(res.Body, 700<<10)).Decode(&out); err != nil {
		return Reply{}, errors.New("服务响应格式不正确")
	}
	if out.Session != "" && !opaque.MatchString(out.Session) {
		return Reply{}, errors.New("服务返回了无效的会话")
	}
	return out, nil
}

func ValidAuthURL(s string) bool {
	if len(s) > 768 {
		return false
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || u.Host != u.Hostname() {
		return false
	}
	switch u.Host {
	case "music.163.com", "y.music.163.com", "m.music.163.com", "163cn.tv":
		return true
	default:
		return false
	}
}
